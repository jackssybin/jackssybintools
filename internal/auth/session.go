package auth

import (
	"context"
	"database/sql"
	"time"

	"tools.jackssybin.cn/tools/internal/analytics"
)

type Ticket struct {
	Token         string
	ResourceSlug  string
	ResourceTitle string
	ReturnPath    string
	ExpiresAt     time.Time
}

func (s *Store) CreateTicketTx(ctx context.Context, tx *sql.Tx, subjectHash, keyword string) (Ticket, error) {
	now := s.now().UTC()
	var resourceID int64
	var ticket Ticket
	if err := tx.QueryRowContext(ctx, `SELECT id, slug, title FROM resources
		WHERE resource_keyword = ? COLLATE NOCASE AND status = 'published' AND download_policy != 'paused'`, keyword).Scan(&resourceID, &ticket.ResourceSlug, &ticket.ResourceTitle); err != nil {
		if err == sql.ErrNoRows {
			return Ticket{}, ErrResourceUnavailable
		}
		return Ticket{}, err
	}
	userID, err := s.ensureIdentityTx(ctx, tx, subjectHash, now)
	if err != nil {
		return Ticket{}, err
	}
	var recent int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM one_time_tickets WHERE user_id = ? AND created_at >= ?", userID, now.Add(-time.Minute).Format(time.RFC3339Nano)).Scan(&recent); err != nil {
		return Ticket{}, err
	}
	if recent >= 10 {
		return Ticket{}, ErrRateLimited
	}
	ticket.Token, err = RandomToken()
	if err != nil {
		return Ticket{}, err
	}
	ticket.ReturnPath = "/download/" + ticket.ResourceSlug + "/"
	ticket.ExpiresAt = now.Add(TicketDuration)
	_, err = tx.ExecContext(ctx, `INSERT INTO one_time_tickets
		(ticket_hash, user_id, resource_id, return_path, status, expires_at, created_at)
		VALUES (?, ?, ?, ?, 'active', ?, ?)`, s.hash("ticket", ticket.Token), userID, resourceID,
		ticket.ReturnPath, ticket.ExpiresAt.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano))
	return ticket, err
}

func (s *Store) RedeemTicket(ctx context.Context, rawTicket, currentSessionToken string) (Result, error) {
	var current Session
	hasCurrent := false
	if currentSessionToken != "" {
		if session, err := s.LookupSession(ctx, currentSessionToken); err == nil {
			current = session
			hasCurrent = true
		}
	}
	now := s.now().UTC()
	result := Result{}
	err := s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var ticketID, ticketUserID, resourceID int64
		var expires string
		err := tx.QueryRowContext(ctx, `SELECT id, user_id, resource_id, return_path, expires_at FROM one_time_tickets
			WHERE ticket_hash = ? AND status = 'active'`, s.hash("ticket", rawTicket)).Scan(
			&ticketID, &ticketUserID, &resourceID, &result.ReturnPath, &expires)
		if err == sql.ErrNoRows {
			return ErrInvalidTicket
		}
		if err != nil {
			return err
		}
		expiresAt, err := time.Parse(time.RFC3339Nano, expires)
		if err != nil {
			return err
		}
		if !expiresAt.After(now) {
			if _, err := tx.ExecContext(ctx, "UPDATE one_time_tickets SET status = 'expired' WHERE id = ?", ticketID); err != nil {
				return err
			}
			return ErrInvalidTicket
		}
		if err := tx.QueryRowContext(ctx, "SELECT slug FROM resources WHERE id = ?", resourceID).Scan(&result.ResourceSlug); err != nil {
			return err
		}
		update, err := tx.ExecContext(ctx, "UPDATE one_time_tickets SET status = 'used', consumed_at = ? WHERE id = ? AND status = 'active'", now.Format(time.RFC3339Nano), ticketID)
		if err != nil {
			return err
		}
		if affected, err := update.RowsAffected(); err != nil || affected != 1 {
			return ErrInvalidTicket
		}
		if hasCurrent {
			result.ExpiresAt = current.ExpiresAt
		} else {
			token, sessionExpires, err := s.createSessionTx(ctx, tx, ticketUserID, now)
			if err != nil {
				return err
			}
			result.SessionToken = token
			result.ExpiresAt = sessionExpires
			if err := analytics.InsertTx(ctx, tx, analytics.Event{
				Name: "login", ResourceID: resourceID, ResourceSlug: result.ResourceSlug, Entry: "wechat",
				VisitorHash: analytics.VisitorHash(s.codeSecret, rawTicket),
			}, now); err != nil {
				return err
			}
		}
		result.Status = "logged_in"
		return analytics.InsertTx(ctx, tx, analytics.Event{
			Name: "wechat_link_open", ResourceID: resourceID, ResourceSlug: result.ResourceSlug, Entry: "wechat",
			VisitorHash: analytics.VisitorHash(s.codeSecret, rawTicket),
		}, now)
	})
	return result, err
}

func (s *Store) LookupSession(ctx context.Context, token string) (Session, error) {
	if token == "" {
		return Session{}, ErrNotFound
	}
	var session Session
	var expires string
	err := s.db.SQL.QueryRowContext(ctx, `SELECT s.user_id, s.expires_at FROM user_sessions s
		JOIN visitor_users u ON u.id = s.user_id AND u.status = 'active'
		WHERE s.token_hash = ? AND s.expires_at > ?`, s.hash("session", token), s.now().UTC().Format(time.RFC3339Nano)).Scan(&session.UserID, &expires)
	if err == sql.ErrNoRows {
		return Session{}, ErrNotFound
	}
	if err != nil {
		return Session{}, err
	}
	session.ExpiresAt, err = time.Parse(time.RFC3339Nano, expires)
	if err != nil {
		return Session{}, err
	}
	_, err = s.db.SQL.ExecContext(ctx, "UPDATE user_sessions SET last_used_at = ? WHERE token_hash = ?", s.now().UTC().Format(time.RFC3339Nano), s.hash("session", token))
	return session, err
}

func (s *Store) DeleteSession(ctx context.Context, token string) error {
	_, err := s.db.SQL.ExecContext(ctx, "DELETE FROM user_sessions WHERE token_hash = ?", s.hash("session", token))
	return err
}

func (s *Store) ValidateSessionTx(ctx context.Context, tx *sql.Tx, token string, userID int64) error {
	var exists int
	err := tx.QueryRowContext(ctx, `SELECT 1 FROM user_sessions s JOIN visitor_users u ON u.id = s.user_id AND u.status = 'active'
		WHERE s.token_hash = ? AND s.user_id = ? AND s.expires_at > ?`, s.hash("session", token), userID, s.now().UTC().Format(time.RFC3339Nano)).Scan(&exists)
	if err == sql.ErrNoRows {
		return ErrNotFound
	}
	return err
}

func (s *Store) ensureBrowserTx(ctx context.Context, tx *sql.Tx, token string, now time.Time) (int64, error) {
	hash := s.hash("browser", token)
	timestamp := now.Format(time.RFC3339Nano)
	if _, err := tx.ExecContext(ctx, `INSERT INTO browser_states(state_hash, created_at, last_used_at) VALUES (?, ?, ?)
		ON CONFLICT(state_hash) DO UPDATE SET last_used_at = excluded.last_used_at`, hash, timestamp, timestamp); err != nil {
		return 0, err
	}
	var id int64
	if err := tx.QueryRowContext(ctx, "SELECT id FROM browser_states WHERE state_hash = ?", hash).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func (s *Store) ensureIdentityTx(ctx context.Context, tx *sql.Tx, subjectHash string, now time.Time) (int64, error) {
	var userID int64
	err := tx.QueryRowContext(ctx, "SELECT user_id FROM wechat_identities WHERE subject_hash = ?", subjectHash).Scan(&userID)
	if err == nil {
		if _, err := tx.ExecContext(ctx, "UPDATE wechat_identities SET last_message_at = ? WHERE subject_hash = ?", now.Format(time.RFC3339Nano), subjectHash); err != nil {
			return 0, err
		}
		return userID, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	timestamp := now.Format(time.RFC3339Nano)
	user, err := tx.ExecContext(ctx, "INSERT INTO visitor_users(status, created_at) VALUES ('active', ?)", timestamp)
	if err != nil {
		return 0, err
	}
	userID, err = user.LastInsertId()
	if err != nil {
		return 0, err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO wechat_identities(user_id, subject_hash, created_at, last_message_at) VALUES (?, ?, ?, ?)", userID, subjectHash, timestamp, timestamp)
	return userID, err
}

func (s *Store) createSessionTx(ctx context.Context, tx *sql.Tx, userID int64, now time.Time) (string, time.Time, error) {
	token, err := RandomToken()
	if err != nil {
		return "", time.Time{}, err
	}
	expiresAt := now.Add(SessionDuration)
	timestamp := now.Format(time.RFC3339Nano)
	if _, err := tx.ExecContext(ctx, `INSERT INTO user_sessions(token_hash, user_id, expires_at, created_at, last_used_at)
		VALUES (?, ?, ?, ?, ?)`, s.hash("session", token), userID, expiresAt.Format(time.RFC3339Nano), timestamp, timestamp); err != nil {
		return "", time.Time{}, err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE visitor_users SET last_login_at = ? WHERE id = ?", timestamp, userID); err != nil {
		return "", time.Time{}, err
	}
	return token, expiresAt, nil
}
