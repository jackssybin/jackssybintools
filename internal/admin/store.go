package admin

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"tools.jackssybin.cn/tools/internal/database"
)

const SessionDuration = 8 * time.Hour

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidSession     = errors.New("invalid session")
)

type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Status   string `json:"-"`
}

type Session struct {
	TokenHash string
	CSRFHash  string
	User      User
	ExpiresAt time.Time
}

type Credentials struct {
	Token     string
	CSRFToken string
	ExpiresAt time.Time
}

type AuditEntry struct {
	ID          int64           `json:"id"`
	AdminUserID *int64          `json:"adminUserId"`
	Action      string          `json:"action"`
	ObjectType  string          `json:"objectType"`
	ObjectID    string          `json:"objectId"`
	Summary     json.RawMessage `json:"summary"`
	RequestID   string          `json:"requestId"`
	CreatedAt   string          `json:"createdAt"`
}

type Store struct {
	db          *database.DB
	secret      []byte
	now         func() time.Time
	passwordSem chan struct{}
}

func NewStore(db *database.DB, sessionSecret string) *Store {
	return &Store{db: db, secret: []byte(sessionSecret), now: time.Now, passwordSem: make(chan struct{}, 2)}
}

func (s *Store) AdminCount(ctx context.Context) (int, error) {
	var count int
	err := s.db.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_users").Scan(&count)
	return count, err
}

func (s *Store) BootstrapAdmin(ctx context.Context, username, password string) (bool, error) {
	count, err := s.AdminCount(ctx)
	if err != nil {
		return false, err
	}
	if count > 0 {
		return false, nil
	}
	passwordHash, err := HashPassword(password)
	if err != nil {
		return false, err
	}
	now := s.timestamp()
	err = s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var currentCount int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_users").Scan(&currentCount); err != nil {
			return err
		}
		if currentCount > 0 {
			return nil
		}
		result, err := tx.ExecContext(ctx, `INSERT INTO admin_users
			(username, password_hash, role, status, created_at, updated_at)
			VALUES (?, ?, 'admin', 'active', ?, ?)`, username, passwordHash, now, now)
		if err != nil {
			return err
		}
		userID, err := result.LastInsertId()
		if err != nil {
			return err
		}
		return insertAudit(ctx, tx, &userID, "admin.bootstrap", "admin_user", fmt.Sprintf("%d", userID), map[string]any{"username": username}, "system", now)
	})
	return true, err
}

func (s *Store) ResetPassword(ctx context.Context, username, password string) error {
	username = strings.TrimSpace(username)
	if username == "" {
		return fmt.Errorf("username is required")
	}
	passwordHash, err := HashPassword(password)
	if err != nil {
		return err
	}
	return s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var userID int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM admin_users WHERE username = ? COLLATE NOCASE AND status = 'active'", username).Scan(&userID); err == sql.ErrNoRows {
			return ErrInvalidCredentials
		} else if err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, "UPDATE admin_users SET password_hash = ?, updated_at = ? WHERE id = ?", passwordHash, s.timestamp(), userID)
		if err != nil {
			return err
		}
		if affected, err := result.RowsAffected(); err != nil || affected != 1 {
			return fmt.Errorf("admin password was not updated")
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM admin_sessions WHERE admin_user_id = ?", userID); err != nil {
			return err
		}
		return insertAudit(ctx, tx, &userID, "admin.password_reset", "admin_user", fmt.Sprintf("%d", userID), map[string]any{"username": username}, "local-reset", s.timestamp())
	})
}

func (s *Store) Authenticate(ctx context.Context, username, password string) (User, error) {
	var user User
	var passwordHash string
	err := s.db.SQL.QueryRowContext(ctx, `SELECT id, username, password_hash, role, status
		FROM admin_users WHERE username = ? COLLATE NOCASE`, username).Scan(
		&user.ID, &user.Username, &passwordHash, &user.Role, &user.Status)
	if err == sql.ErrNoRows {
		return User{}, ErrInvalidCredentials
	}
	if err != nil {
		return User{}, err
	}
	select {
	case s.passwordSem <- struct{}{}:
		defer func() { <-s.passwordSem }()
	case <-ctx.Done():
		return User{}, ctx.Err()
	}
	valid, err := VerifyPassword(passwordHash, password)
	if err != nil || !valid || user.Status != "active" {
		return User{}, ErrInvalidCredentials
	}
	return user, nil
}

func (s *Store) CreateSession(ctx context.Context, user User, requestID string) (Credentials, error) {
	token, err := randomToken()
	if err != nil {
		return Credentials{}, err
	}
	csrfToken, err := randomToken()
	if err != nil {
		return Credentials{}, err
	}
	now := s.now().UTC()
	credentials := Credentials{Token: token, CSRFToken: csrfToken, ExpiresAt: now.Add(SessionDuration)}
	err = s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM admin_sessions WHERE expires_at <= ?", s.timestamp()); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO admin_sessions
			(token_hash, csrf_hash, admin_user_id, created_at, last_used_at, expires_at)
			VALUES (?, ?, ?, ?, ?, ?)`, s.hash(token), s.hash(csrfToken), user.ID,
			s.timestamp(), s.timestamp(), credentials.ExpiresAt.Format(time.RFC3339Nano)); err != nil {
			return err
		}
		return insertAudit(ctx, tx, &user.ID, "admin.login.succeeded", "admin_session", "", map[string]any{"username": user.Username}, requestID, s.timestamp())
	})
	return credentials, err
}

func (s *Store) LookupSession(ctx context.Context, token string) (Session, error) {
	tokenHash := s.hash(token)
	var session Session
	var expiresAt string
	err := s.db.SQL.QueryRowContext(ctx, `SELECT
		s.token_hash, s.csrf_hash, s.expires_at,
		u.id, u.username, u.role, u.status
		FROM admin_sessions s
		JOIN admin_users u ON u.id = s.admin_user_id
		WHERE s.token_hash = ? AND s.expires_at > ? AND u.status = 'active'`, tokenHash, s.timestamp()).Scan(
		&session.TokenHash, &session.CSRFHash, &expiresAt,
		&session.User.ID, &session.User.Username, &session.User.Role, &session.User.Status)
	if err == sql.ErrNoRows {
		return Session{}, ErrInvalidSession
	}
	if err != nil {
		return Session{}, err
	}
	session.ExpiresAt, err = time.Parse(time.RFC3339Nano, expiresAt)
	if err != nil {
		return Session{}, fmt.Errorf("parse session expiry: %w", err)
	}
	return session, nil
}

func (s *Store) DeleteSession(ctx context.Context, session Session, requestID string) error {
	return s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM admin_sessions WHERE token_hash = ?", session.TokenHash); err != nil {
			return err
		}
		return insertAudit(ctx, tx, &session.User.ID, "admin.logout", "admin_session", "", map[string]any{"username": session.User.Username}, requestID, s.timestamp())
	})
}

func (s *Store) RecordLoginFailure(ctx context.Context, username, requestID string) error {
	return s.RecordAudit(ctx, nil, "admin.login.failed", "admin_user", "", map[string]any{"username": username}, requestID)
}

func (s *Store) RecordAudit(ctx context.Context, userID *int64, action, objectType, objectID string, summary map[string]any, requestID string) error {
	return s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		return insertAudit(ctx, tx, userID, action, objectType, objectID, summary, requestID, s.timestamp())
	})
}

func (s *Store) ListAudit(ctx context.Context, limit int) ([]AuditEntry, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	rows, err := s.db.SQL.QueryContext(ctx, `SELECT id, admin_user_id, action, object_type,
		object_id, summary_json, request_id, created_at
		FROM admin_audit_logs ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := make([]AuditEntry, 0)
	for rows.Next() {
		var entry AuditEntry
		var summary string
		if err := rows.Scan(&entry.ID, &entry.AdminUserID, &entry.Action, &entry.ObjectType,
			&entry.ObjectID, &summary, &entry.RequestID, &entry.CreatedAt); err != nil {
			return nil, err
		}
		entry.Summary = json.RawMessage(summary)
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

func (s *Store) ValidCSRF(session Session, token string) bool {
	if token == "" {
		return false
	}
	expected := s.hash(token)
	return subtle.ConstantTimeCompare([]byte(expected), []byte(session.CSRFHash)) == 1
}

func (s *Store) hash(value string) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *Store) timestamp() string {
	return s.now().UTC().Format(time.RFC3339Nano)
}

func randomToken() (string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("generate secure token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

func insertAudit(ctx context.Context, tx *sql.Tx, userID *int64, action, objectType, objectID string, summary map[string]any, requestID, now string) error {
	if summary == nil {
		summary = map[string]any{}
	}
	encoded, err := json.Marshal(summary)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs
		(admin_user_id, action, object_type, object_id, summary_json, request_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, userID, action, objectType, objectID, string(encoded), requestID, now)
	return err
}

func NormalizeUsername(value string) string {
	return strings.TrimSpace(value)
}
