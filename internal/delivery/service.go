package delivery

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"tools.jackssybin.cn/tools/internal/analytics"
	"tools.jackssybin.cn/tools/internal/auth"
	"tools.jackssybin.cn/tools/internal/database"
	"tools.jackssybin.cn/tools/internal/resource"
)

const (
	FileGrantDuration  = time.Minute
	CloudGrantDuration = 30 * time.Minute
)

var (
	ErrUnauthorized = errors.New("delivery session required")
	ErrInvalidGrant = errors.New("delivery grant is invalid or expired")
	ErrUnavailable  = errors.New("delivery is unavailable")
)

type Service struct {
	db        *database.DB
	auth      *auth.Store
	resources *resource.Store
	secret    []byte
	now       func() time.Time
}

type Grant struct {
	Kind      string    `json:"kind"`
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type File struct {
	ID          int64
	StorageKey  string
	DisplayName string
	Format      string
}

type Cloud struct {
	ResourceID int64
	Config     resource.CloudDriveInput
}

func New(db *database.DB, authStore *auth.Store, resourceStore *resource.Store, codeSecret string) (*Service, error) {
	if len(codeSecret) < 32 {
		return nil, fmt.Errorf("delivery code secret must contain at least 32 characters")
	}
	return &Service{db: db, auth: authStore, resources: resourceStore, secret: []byte(codeSecret), now: time.Now}, nil
}

func (s *Service) Issue(ctx context.Context, sessionToken, resourceSlug, kind string, fileID int64, attribution analytics.Attribution) (Grant, error) {
	attribution, err := analytics.NewAttribution(attribution.Entry, attribution.Channel)
	if err != nil {
		return Grant{}, err
	}
	var userID *int64
	if sessionToken != "" {
		if session, err := s.auth.LookupSession(ctx, sessionToken); err == nil {
			userID = &session.UserID
		}
	}
	now := s.now().UTC()
	token, err := auth.RandomToken()
	if err != nil {
		return Grant{}, err
	}
	grant := Grant{Kind: kind}
	err = s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var resourceID int64
		var policy, storedSlug string
		if err := tx.QueryRowContext(ctx, "SELECT id, slug, download_policy FROM resources WHERE slug = ? AND status = 'published' AND download_policy != 'paused'", resourceSlug).Scan(&resourceID, &storedSlug, &policy); err != nil {
			if err == sql.ErrNoRows {
				return ErrUnavailable
			}
			return err
		}
		if policy == "wechat" && userID == nil {
			return ErrUnauthorized
		}
		channel := ""
		if fileID > 0 || grant.Kind == "" || grant.Kind == "file" {
			var id int64
			query := `SELECT f.id FROM resources r JOIN resource_versions v ON v.id = r.current_version_id
				JOIN resource_deliveries d ON d.version_id = v.id AND d.kind = 'file' AND d.status = 'active'
				JOIN resource_files f ON f.delivery_id = d.id AND f.status = 'active'
				WHERE r.id = ?`
			args := []any{resourceID}
			if fileID > 0 {
				query += " AND f.id = ?"
				args = append(args, fileID)
			}
			query += " ORDER BY f.id LIMIT 1"
			if err := tx.QueryRowContext(ctx, query, args...).Scan(&id); err != nil {
				if err == sql.ErrNoRows && grant.Kind == "" {
					grant.Kind = "cloud_drive"
				} else if err == sql.ErrNoRows {
					return ErrUnavailable
				} else {
					return err
				}
			} else {
				fileID = id
				grant.Kind = "file"
			}
		}
		if grant.Kind == "cloud_drive" {
			if err := tx.QueryRowContext(ctx, `SELECT c.channel FROM resources r JOIN resource_versions v ON v.id = r.current_version_id
				JOIN resource_deliveries d ON d.version_id = v.id AND d.kind = 'cloud_drive' AND d.status = 'active'
				JOIN cloud_drive_configs c ON c.delivery_id = d.id AND c.status = 'active' WHERE r.id = ?`, resourceID).Scan(&channel); err != nil {
				if err == sql.ErrNoRows {
					return ErrUnavailable
				}
				return err
			}
			fileID = 0
		}
		if grant.Kind != "file" && grant.Kind != "cloud_drive" {
			return ErrUnavailable
		}
		duration := FileGrantDuration
		if grant.Kind == "cloud_drive" {
			duration = CloudGrantDuration
		}
		grant.ExpiresAt = now.Add(duration)
		var insertedID int64
		inserted, err := tx.ExecContext(ctx, `INSERT INTO delivery_grants
			(token_hash, kind, resource_id, file_id, user_id, channel, entry, attribution_channel, status, expires_at, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'active', ?, ?)`, s.hash(token), grant.Kind, resourceID, nullableID(fileID), userID, channel,
			attribution.Entry, attribution.Channel, grant.ExpiresAt.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano))
		if err != nil {
			return err
		}
		insertedID, err = inserted.LastInsertId()
		if err != nil {
			return err
		}
		grant.URL = "/api/deliveries/" + token + "/" + map[string]string{"file": "file", "cloud_drive": "cloud"}[grant.Kind]
		if err := insertLogTx(ctx, tx, insertedID, resourceID, userID, grant.Kind, "authorized", "ok", channel, now); err != nil {
			return err
		}
		return analytics.InsertTx(ctx, tx, analytics.Event{
			Name: "download_authorized", ResourceID: resourceID, ResourceSlug: storedSlug, Entry: attribution.Entry, Channel: attribution.Channel,
			VisitorHash: analytics.VisitorHash(s.secret, sessionToken),
		}, now)
	})
	return grant, err
}

func (s *Service) ExchangeFile(ctx context.Context, token, sessionToken string) (File, error) {
	now := s.now().UTC()
	var file File
	var resourceSlug string
	var attribution analytics.Attribution
	err := s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var grantID, resourceID int64
		var userID *int64
		var channel string
		err := tx.QueryRowContext(ctx, `SELECT g.id, g.resource_id, r.slug, g.user_id, g.channel, g.entry, g.attribution_channel, f.id, f.storage_key, f.display_name, f.format
			FROM delivery_grants g JOIN resources r ON r.id = g.resource_id AND r.status = 'published' AND r.download_policy != 'paused'
			JOIN resource_files f ON f.id = g.file_id AND f.status = 'active'
			JOIN resource_deliveries d ON d.id = f.delivery_id AND d.status = 'active'
			JOIN resource_versions v ON v.id = d.version_id AND v.id = r.current_version_id
			WHERE g.token_hash = ? AND g.kind = 'file' AND g.status = 'active' AND g.expires_at > ?`, s.hash(token), now.Format(time.RFC3339Nano)).Scan(
			&grantID, &resourceID, &resourceSlug, &userID, &channel, &attribution.Entry, &attribution.Channel, &file.ID, &file.StorageKey, &file.DisplayName, &file.Format)
		if err == sql.ErrNoRows {
			return ErrInvalidGrant
		}
		if err != nil {
			return err
		}
		if err := s.checkUser(ctx, tx, userID, sessionToken); err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, "UPDATE delivery_grants SET status = 'used', consumed_at = ? WHERE id = ? AND status = 'active'", now.Format(time.RFC3339Nano), grantID)
		if err != nil {
			return err
		}
		if affected, err := result.RowsAffected(); err != nil || affected != 1 {
			return ErrInvalidGrant
		}
		if err := insertLogTx(ctx, tx, grantID, resourceID, userID, "file", "response_started", "ok", channel, now); err != nil {
			return err
		}
		return analytics.InsertTx(ctx, tx, analytics.Event{
			Name: "download_result", ResourceID: resourceID, ResourceSlug: resourceSlug, Entry: attribution.Entry, Channel: attribution.Channel,
			VisitorHash: analytics.VisitorHash(s.secret, sessionToken),
		}, now)
	})
	return file, err
}

func (s *Service) OpenCloud(ctx context.Context, token, sessionToken string) (Cloud, error) {
	now := s.now().UTC()
	var cloud Cloud
	var userID *int64
	var grantID int64
	var channel string
	var resourceSlug string
	var attribution analytics.Attribution
	err := s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, `SELECT g.id, g.resource_id, r.slug, g.user_id, g.channel, g.entry, g.attribution_channel FROM delivery_grants g
			JOIN resources r ON r.id = g.resource_id AND r.status = 'published' AND r.download_policy != 'paused'
			WHERE g.token_hash = ? AND g.kind = 'cloud_drive' AND g.status = 'active' AND g.expires_at > ?`, s.hash(token), now.Format(time.RFC3339Nano)).Scan(
			&grantID, &cloud.ResourceID, &resourceSlug, &userID, &channel, &attribution.Entry, &attribution.Channel)
		if err == sql.ErrNoRows {
			return ErrInvalidGrant
		}
		if err != nil {
			return err
		}
		if err := s.checkUser(ctx, tx, userID, sessionToken); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE delivery_grants SET last_used_at = ? WHERE id = ?", now.Format(time.RFC3339Nano), grantID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return Cloud{}, err
	}
	cloud.Config, err = s.resources.ResolveCloudDrive(ctx, cloud.ResourceID)
	if err != nil {
		return Cloud{}, err
	}
	err = s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		if err := insertLogTx(ctx, tx, grantID, cloud.ResourceID, userID, "cloud_drive", "opened", "ok", channel, now); err != nil {
			return err
		}
		return analytics.InsertTx(ctx, tx, analytics.Event{
			Name: "cloud_link_click", ResourceID: cloud.ResourceID, ResourceSlug: resourceSlug, Entry: attribution.Entry, Channel: attribution.Channel,
			VisitorHash: analytics.VisitorHash(s.secret, sessionToken),
		}, now)
	})
	return cloud, err
}

func (s *Service) ResolveDirectCloud(ctx context.Context, keyword string) (string, string, string, bool, error) {
	var resourceID int64
	err := s.db.SQL.QueryRowContext(ctx, `SELECT r.id FROM resources r JOIN resource_versions v ON v.id = r.current_version_id
		JOIN resource_deliveries d ON d.version_id = v.id AND d.kind = 'cloud_drive' AND d.status = 'active' AND d.reply_mode = 'direct'
		JOIN cloud_drive_configs c ON c.delivery_id = d.id AND c.status = 'active'
		WHERE r.resource_keyword = ? COLLATE NOCASE AND r.status = 'published' AND r.download_policy != 'paused'`, keyword).Scan(&resourceID)
	if err == sql.ErrNoRows {
		return "", "", "", false, nil
	}
	if err != nil {
		return "", "", "", false, err
	}
	config, err := s.resources.ResolveCloudDrive(ctx, resourceID)
	if err != nil {
		return "", "", "", false, err
	}
	return config.Platform, config.ShareURL, config.ExtractionCode, true, nil
}

func (s *Service) checkUser(ctx context.Context, tx *sql.Tx, userID *int64, sessionToken string) error {
	if userID == nil {
		return nil
	}
	if err := s.auth.ValidateSessionTx(ctx, tx, sessionToken, *userID); err != nil {
		return ErrUnauthorized
	}
	return nil
}

func (s *Service) hash(token string) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte("delivery"))
	mac.Write([]byte{0})
	mac.Write([]byte(token))
	return hex.EncodeToString(mac.Sum(nil))
}

func nullableID(id int64) any {
	if id <= 0 {
		return nil
	}
	return id
}

func insertLogTx(ctx context.Context, tx *sql.Tx, grantID, resourceID int64, userID *int64, kind, action, result, channel string, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO delivery_logs(grant_id, resource_id, user_id, kind, action, result, channel, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, grantID, resourceID, userID, kind, action, result, channel, now.Format(time.RFC3339Nano))
	return err
}
