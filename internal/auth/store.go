package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"tools.jackssybin.cn/tools/internal/analytics"
	"tools.jackssybin.cn/tools/internal/database"
)

const (
	PairingDuration = 10 * time.Minute
	TicketDuration  = 10 * time.Minute
	SessionDuration = 30 * 24 * time.Hour
)

var (
	ErrNotFound            = errors.New("authentication object not found")
	ErrInvalidCode         = errors.New("invalid or expired code")
	ErrInvalidTicket       = errors.New("invalid or expired ticket")
	ErrRateLimited         = errors.New("too many attempts")
	ErrResourceUnavailable = errors.New("resource is not available")
)

type Store struct {
	db             *database.DB
	identitySecret []byte
	codeSecret     []byte
	now            func() time.Time
}

type Pairing struct {
	ID           int64     `json:"id"`
	Code         string    `json:"code,omitempty"`
	Status       string    `json:"status"`
	ResourceSlug string    `json:"resourceSlug"`
	ReturnPath   string    `json:"returnPath"`
	ExpiresAt    time.Time `json:"expiresAt"`
	BrowserToken string    `json:"-"`
	SessionToken string    `json:"-"`
}

type Result struct {
	Status       string    `json:"status"`
	ResourceSlug string    `json:"resourceSlug,omitempty"`
	ReturnPath   string    `json:"returnPath"`
	ExpiresAt    time.Time `json:"expiresAt"`
	SessionToken string    `json:"-"`
	BrowserToken string    `json:"-"`
}

type Session struct {
	UserID    int64
	ExpiresAt time.Time
}

func NewStore(db *database.DB, identitySecret, codeSecret string) (*Store, error) {
	if len(identitySecret) < 32 || len(codeSecret) < 32 {
		return nil, fmt.Errorf("identity and code secrets must contain at least 32 characters")
	}
	return &Store{db: db, identitySecret: []byte(identitySecret), codeSecret: []byte(codeSecret), now: time.Now}, nil
}

func (s *Store) CreatePairing(ctx context.Context, browserToken, resourceSlug string, attribution analytics.Attribution) (Pairing, error) {
	attribution, err := analytics.NewAttribution(attribution.Entry, attribution.Channel)
	if err != nil {
		return Pairing{}, err
	}
	if browserToken == "" {
		var err error
		browserToken, err = RandomToken()
		if err != nil {
			return Pairing{}, err
		}
	}
	code, err := randomCode()
	if err != nil {
		return Pairing{}, err
	}
	now := s.now().UTC()
	result := Pairing{Code: code, Status: "waiting", ResourceSlug: resourceSlug, ReturnPath: "/download/" + resourceSlug + "/", ExpiresAt: now.Add(PairingDuration), BrowserToken: browserToken}
	err = s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var resourceID int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM resources WHERE slug = ? AND status = 'published' AND download_policy != 'paused'", resourceSlug).Scan(&resourceID); err != nil {
			if err == sql.ErrNoRows {
				return ErrResourceUnavailable
			}
			return err
		}
		browserID, err := s.ensureBrowserTx(ctx, tx, browserToken, now)
		if err != nil {
			return err
		}
		var recent int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM pairing_intents WHERE browser_state_id = ? AND created_at >= ?", browserID, now.Add(-time.Minute).Format(time.RFC3339Nano)).Scan(&recent); err != nil {
			return err
		}
		if recent >= 10 {
			return ErrRateLimited
		}
		inserted, err := tx.ExecContext(ctx, `INSERT INTO pairing_intents
			(browser_state_id, resource_id, code_hash, status, expires_at, entry, channel, created_at)
			VALUES (?, ?, ?, 'waiting', ?, ?, ?, ?)`, browserID, resourceID, s.hash("pairing", code), result.ExpiresAt.Format(time.RFC3339Nano), attribution.Entry, attribution.Channel, now.Format(time.RFC3339Nano))
		if err != nil {
			return err
		}
		result.ID, err = inserted.LastInsertId()
		if err != nil {
			return err
		}
		return analytics.InsertTx(ctx, tx, analytics.Event{
			Name: "wechat_pair_start", ResourceID: resourceID, ResourceSlug: resourceSlug, Entry: attribution.Entry, Channel: attribution.Channel,
			VisitorHash: analytics.VisitorHash(s.codeSecret, browserToken),
		}, now)
	})
	return result, err
}

func (s *Store) PollPairing(ctx context.Context, id int64, browserToken string) (Pairing, error) {
	now := s.now().UTC()
	var result Pairing
	err := s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var expires string
		err := tx.QueryRowContext(ctx, `SELECT p.status, p.expires_at, r.slug FROM pairing_intents p
			JOIN browser_states b ON b.id = p.browser_state_id JOIN resources r ON r.id = p.resource_id
			WHERE p.id = ? AND b.state_hash = ?`, id, s.hash("browser", browserToken)).Scan(&result.Status, &expires, &result.ResourceSlug)
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		result.ID = id
		result.ReturnPath = "/download/" + result.ResourceSlug + "/"
		result.ExpiresAt, err = time.Parse(time.RFC3339Nano, expires)
		if err != nil {
			return err
		}
		if result.Status == "waiting" && !result.ExpiresAt.After(now) {
			result.Status = "expired"
			_, err := tx.ExecContext(ctx, "UPDATE pairing_intents SET status = 'expired' WHERE id = ?", id)
			return err
		}
		if result.Status != "paired" && result.Status != "logged_in" {
			return nil
		}
		firstLogin := result.Status == "paired"
		var userID int64
		if err := tx.QueryRowContext(ctx, "SELECT user_id FROM pairing_intents WHERE id = ?", id).Scan(&userID); err != nil {
			return err
		}
		token, expiresAt, err := s.createSessionTx(ctx, tx, userID, now)
		if err != nil {
			return err
		}
		result.SessionToken = token
		result.ExpiresAt = expiresAt
		result.Status = "logged_in"
		if !firstLogin {
			return nil
		}
		if _, err = tx.ExecContext(ctx, "UPDATE pairing_intents SET status = 'logged_in', logged_in_at = ? WHERE id = ? AND status = 'paired'", now.Format(time.RFC3339Nano), id); err != nil {
			return err
		}
		var resourceID int64
		var attribution analytics.Attribution
		if err := tx.QueryRowContext(ctx, "SELECT resource_id, entry, channel FROM pairing_intents WHERE id = ?", id).Scan(&resourceID, &attribution.Entry, &attribution.Channel); err != nil {
			return err
		}
		return analytics.InsertTx(ctx, tx, analytics.Event{
			Name: "login", ResourceID: resourceID, ResourceSlug: result.ResourceSlug, Entry: attribution.Entry, Channel: attribution.Channel,
			VisitorHash: analytics.VisitorHash(s.codeSecret, browserToken),
		}, now)
	})
	return result, err
}

func (s *Store) PairWithCodeTx(ctx context.Context, tx *sql.Tx, subjectHash, code string) error {
	now := s.now().UTC()
	var pairingID, resourceID int64
	var resourceSlug string
	var attribution analytics.Attribution
	err := tx.QueryRowContext(ctx, `SELECT p.id, p.resource_id, r.slug, p.entry, p.channel FROM pairing_intents p
		JOIN resources r ON r.id = p.resource_id
		WHERE p.code_hash = ? AND p.status = 'waiting' AND p.expires_at > ?`, s.hash("pairing", code), now.Format(time.RFC3339Nano)).Scan(&pairingID, &resourceID, &resourceSlug, &attribution.Entry, &attribution.Channel)
	if err == sql.ErrNoRows {
		return ErrInvalidCode
	}
	if err != nil {
		return err
	}
	userID, err := s.ensureIdentityTx(ctx, tx, subjectHash, now)
	if err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `UPDATE pairing_intents SET user_id = ?, status = 'paired', paired_at = ?
		WHERE id = ? AND status = 'waiting'`, userID, now.Format(time.RFC3339Nano), pairingID)
	if err != nil {
		return err
	}
	if affected, err := result.RowsAffected(); err != nil || affected != 1 {
		return ErrInvalidCode
	}
	return analytics.InsertTx(ctx, tx, analytics.Event{
		Name: "wechat_pair_success", ResourceID: resourceID, ResourceSlug: resourceSlug, Entry: attribution.Entry, Channel: attribution.Channel, VisitorHash: subjectHash,
	}, now)
}

func (s *Store) CreateManualCodeTx(ctx context.Context, tx *sql.Tx, subjectHash string) (string, error) {
	now := s.now().UTC()
	userID, err := s.ensureIdentityTx(ctx, tx, subjectHash, now)
	if err != nil {
		return "", err
	}
	var recent int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM manual_codes WHERE user_id = ? AND created_at >= ?", userID, now.Add(-time.Minute).Format(time.RFC3339Nano)).Scan(&recent); err != nil {
		return "", err
	}
	if recent >= 3 {
		return "", ErrRateLimited
	}
	code, err := randomCode()
	if err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE manual_codes SET status = 'expired' WHERE user_id = ? AND status = 'active'", userID); err != nil {
		return "", err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO manual_codes(user_id, code_hash, status, expires_at, created_at)
		VALUES (?, ?, 'active', ?, ?)`, userID, s.hash("manual", code), now.Add(PairingDuration).Format(time.RFC3339Nano), now.Format(time.RFC3339Nano))
	return code, err
}

func (s *Store) RedeemManual(ctx context.Context, browserToken, code string) (Result, error) {
	if browserToken == "" {
		var err error
		browserToken, err = RandomToken()
		if err != nil {
			return Result{}, err
		}
	}
	now := s.now().UTC()
	result := Result{ReturnPath: "/resources/", BrowserToken: browserToken}
	err := s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		browserID, err := s.ensureBrowserTx(ctx, tx, browserToken, now)
		if err != nil {
			return err
		}
		var lockedUntil *string
		if err := tx.QueryRowContext(ctx, "SELECT manual_locked_until FROM browser_states WHERE id = ?", browserID).Scan(&lockedUntil); err != nil {
			return err
		}
		if lockedUntil != nil {
			locked, err := time.Parse(time.RFC3339Nano, *lockedUntil)
			if err != nil {
				return err
			}
			if locked.After(now) {
				result.Status = "blocked"
				return nil
			}
		}
		var codeID, userID int64
		var expires string
		err = tx.QueryRowContext(ctx, `SELECT id, user_id, expires_at FROM manual_codes
			WHERE code_hash = ? AND status = 'active'`, s.hash("manual", strings.TrimSpace(code))).Scan(&codeID, &userID, &expires)
		valid := err == nil
		if err != nil && err != sql.ErrNoRows {
			return err
		}
		if valid {
			expiresAt, parseErr := time.Parse(time.RFC3339Nano, expires)
			if parseErr != nil {
				return parseErr
			}
			valid = expiresAt.After(now)
			if !valid {
				if _, err := tx.ExecContext(ctx, "UPDATE manual_codes SET status = 'expired' WHERE id = ?", codeID); err != nil {
					return err
				}
			}
		}
		if !valid {
			_, err := tx.ExecContext(ctx, `UPDATE browser_states SET manual_failures = manual_failures + 1,
				manual_locked_until = CASE WHEN manual_failures + 1 >= 5 THEN ? ELSE manual_locked_until END WHERE id = ?`,
				now.Add(10*time.Minute).Format(time.RFC3339Nano), browserID)
			result.Status = "invalid"
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE manual_codes SET status = 'used', used_at = ? WHERE id = ?", now.Format(time.RFC3339Nano), codeID); err != nil {
			return err
		}
		token, expiresAt, err := s.createSessionTx(ctx, tx, userID, now)
		if err != nil {
			return err
		}
		result.Status = "logged_in"
		result.SessionToken = token
		result.ExpiresAt = expiresAt
		if _, err = tx.ExecContext(ctx, "UPDATE browser_states SET manual_failures = 0, manual_locked_until = NULL WHERE id = ?", browserID); err != nil {
			return err
		}
		return analytics.InsertTx(ctx, tx, analytics.Event{
			Name: "login", Entry: "manual", VisitorHash: analytics.VisitorHash(s.codeSecret, browserToken),
		}, now)
	})
	if err != nil {
		return Result{}, err
	}
	if result.Status != "logged_in" {
		return result, ErrInvalidCode
	}
	return result, nil
}
