package admin

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"tools.jackssybin.cn/tools/internal/database"
)

func TestAdminLifecycle(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "tools.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	store := NewStore(db, "test-secret-that-is-at-least-32-characters")
	created, err := store.BootstrapAdmin(ctx, "admin", "correct-horse-battery-staple")
	if err != nil || !created {
		t.Fatalf("bootstrap = %v, %v", created, err)
	}
	user, err := store.Authenticate(ctx, "ADMIN", "correct-horse-battery-staple")
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	credentials, err := store.CreateSession(ctx, user, "test-request")
	if err != nil {
		t.Fatal(err)
	}
	session, err := store.LookupSession(ctx, credentials.Token)
	if err != nil {
		t.Fatal(err)
	}
	if !store.ValidCSRF(session, credentials.CSRFToken) {
		t.Fatal("CSRF token should be valid")
	}
	if store.ValidCSRF(session, "wrong-token") {
		t.Fatal("wrong CSRF token should be rejected")
	}
	if err := store.DeleteSession(ctx, session, "test-request"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.LookupSession(ctx, credentials.Token); err != ErrInvalidSession {
		t.Fatalf("deleted session lookup error = %v", err)
	}
	entries, err := store.ListAudit(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("audit entries = %d, want bootstrap/login/logout", len(entries))
	}
}

func TestExpiredSessionIsRejected(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "tools.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	store := NewStore(db, "test-secret-that-is-at-least-32-characters")
	current := time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC)
	store.now = func() time.Time { return current }
	if _, err := store.BootstrapAdmin(ctx, "admin", "correct-horse-battery-staple"); err != nil {
		t.Fatal(err)
	}
	user, err := store.Authenticate(ctx, "admin", "correct-horse-battery-staple")
	if err != nil {
		t.Fatal(err)
	}
	credentials, err := store.CreateSession(ctx, user, "test-request")
	if err != nil {
		t.Fatal(err)
	}
	current = current.Add(SessionDuration + time.Second)
	if _, err := store.LookupSession(ctx, credentials.Token); err != ErrInvalidSession {
		t.Fatalf("expired session lookup error = %v", err)
	}
}

func TestResetPasswordRevokesSessions(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "tools.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	store := NewStore(db, "test-secret-that-is-at-least-32-characters")
	if _, err := store.BootstrapAdmin(ctx, "admin", "correct-horse-battery-staple"); err != nil {
		t.Fatal(err)
	}
	user, err := store.Authenticate(ctx, "admin", "correct-horse-battery-staple")
	if err != nil {
		t.Fatal(err)
	}
	credentials, err := store.CreateSession(ctx, user, "test-request")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ResetPassword(ctx, "ADMIN", "new-correct-horse-battery-staple"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Authenticate(ctx, "admin", "correct-horse-battery-staple"); err != ErrInvalidCredentials {
		t.Fatalf("old password error = %v", err)
	}
	if _, err := store.Authenticate(ctx, "admin", "new-correct-horse-battery-staple"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.LookupSession(ctx, credentials.Token); err != ErrInvalidSession {
		t.Fatalf("old session error = %v", err)
	}
	if err := store.ResetPassword(ctx, "missing", "new-correct-horse-battery-staple"); err != ErrInvalidCredentials {
		t.Fatalf("missing user error = %v", err)
	}
}
