package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"tools.jackssybin.cn/tools/internal/admin"
	"tools.jackssybin.cn/tools/internal/config"
	"tools.jackssybin.cn/tools/internal/database"
)

func TestAdminHTTPFlow(t *testing.T) {
	server := newTestServer(t)
	health := httptest.NewRequest(http.MethodGet, "/api/health/ready", nil)
	healthResponse := httptest.NewRecorder()
	server.ServeHTTP(healthResponse, health)
	if healthResponse.Code != http.StatusOK {
		t.Fatalf("health status = %d", healthResponse.Code)
	}

	loginBody := bytes.NewBufferString(`{"username":"admin","password":"correct-horse-battery-staple"}`)
	login := httptest.NewRequest(http.MethodPost, "/api/admin/login", loginBody)
	login.Header.Set("Content-Type", "application/json")
	loginResponse := httptest.NewRecorder()
	server.ServeHTTP(loginResponse, login)
	if loginResponse.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", loginResponse.Code, loginResponse.Body.String())
	}
	var sessionCookie, csrfCookie *http.Cookie
	for _, cookie := range loginResponse.Result().Cookies() {
		switch cookie.Name {
		case sessionCookieName:
			sessionCookie = cookie
		case csrfCookieName:
			csrfCookie = cookie
		}
	}
	if sessionCookie == nil || !sessionCookie.HttpOnly || csrfCookie == nil {
		t.Fatal("login did not issue expected cookies")
	}

	me := httptest.NewRequest(http.MethodGet, "/api/admin/me", nil)
	me.AddCookie(sessionCookie)
	meResponse := httptest.NewRecorder()
	server.ServeHTTP(meResponse, me)
	if meResponse.Code != http.StatusOK {
		t.Fatalf("me status = %d", meResponse.Code)
	}

	audit := httptest.NewRequest(http.MethodGet, "/api/admin/audit", nil)
	audit.AddCookie(sessionCookie)
	auditResponse := httptest.NewRecorder()
	server.ServeHTTP(auditResponse, audit)
	if auditResponse.Code != http.StatusOK {
		t.Fatalf("audit status = %d", auditResponse.Code)
	}
	var auditPayload struct {
		Entries []admin.AuditEntry `json:"entries"`
	}
	if err := json.Unmarshal(auditResponse.Body.Bytes(), &auditPayload); err != nil {
		t.Fatal(err)
	}
	if len(auditPayload.Entries) < 2 {
		t.Fatalf("audit entries = %d", len(auditPayload.Entries))
	}

	logoutWithoutCSRF := httptest.NewRequest(http.MethodPost, "/api/admin/logout", nil)
	logoutWithoutCSRF.AddCookie(sessionCookie)
	logoutWithoutCSRFResponse := httptest.NewRecorder()
	server.ServeHTTP(logoutWithoutCSRFResponse, logoutWithoutCSRF)
	if logoutWithoutCSRFResponse.Code != http.StatusForbidden {
		t.Fatalf("logout without CSRF status = %d", logoutWithoutCSRFResponse.Code)
	}

	logout := httptest.NewRequest(http.MethodPost, "/api/admin/logout", nil)
	logout.AddCookie(sessionCookie)
	logout.AddCookie(csrfCookie)
	logout.Header.Set("X-CSRF-Token", csrfCookie.Value)
	logoutResponse := httptest.NewRecorder()
	server.ServeHTTP(logoutResponse, logout)
	if logoutResponse.Code != http.StatusOK {
		t.Fatalf("logout status = %d", logoutResponse.Code)
	}
}

func TestStaticPageDoesNotRequireAdminSession(t *testing.T) {
	server := newTestServer(t)
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("static status = %d", response.Code)
	}
	contents, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(contents, []byte("日拱资料馆")) {
		t.Fatal("static page content missing")
	}
}

func newTestServer(t *testing.T) *Server {
	t.Helper()
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "tools.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	store := admin.NewStore(db, "test-secret-that-is-at-least-32-characters")
	if _, err := store.BootstrapAdmin(ctx, "admin", "correct-horse-battery-staple"); err != nil {
		t.Fatal(err)
	}
	staticDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(staticDir, "index.html"), []byte("<html>日拱资料馆</html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{StaticDir: staticDir, CookieSecure: false, CodeSecret: "test-code-secret-with-at-least-32-characters"}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(cfg, db, store, logger)
}
