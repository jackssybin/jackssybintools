package httpapi

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"tools.jackssybin.cn/tools/internal/admin"
	"tools.jackssybin.cn/tools/internal/auth"
	"tools.jackssybin.cn/tools/internal/config"
	"tools.jackssybin.cn/tools/internal/database"
	"tools.jackssybin.cn/tools/internal/wechat"
)

func TestBrowserPairingAndSessionHTTPFlow(t *testing.T) {
	server, authStore, db := newAuthHTTPTestServer(t)
	created := authHTTPRequest(t, server, http.MethodPost, "/api/auth/pairings", `{"resource":"life"}`, nil, http.StatusCreated)
	var pairingPayload struct {
		Pairing auth.Pairing `json:"pairing"`
	}
	decodeResourceResponse(t, created, &pairingPayload)
	browserCookie := findAuthCookie(created.Result().Cookies(), browserCookieName)
	if browserCookie == nil || pairingPayload.Pairing.Code == "" {
		t.Fatal("pairing did not issue a code and browser cookie")
	}
	if err := db.WithWriteTx(context.Background(), func(tx *sql.Tx) error {
		return authStore.PairWithCodeTx(context.Background(), tx, authStore.SubjectHash("app", "openid"), pairingPayload.Pairing.Code)
	}); err != nil {
		t.Fatal(err)
	}
	polled := authHTTPRequest(t, server, http.MethodGet, "/api/auth/pairings/"+idString(pairingPayload.Pairing.ID), "", []*http.Cookie{browserCookie}, http.StatusOK)
	userCookie := findAuthCookie(polled.Result().Cookies(), userCookieName)
	if userCookie == nil {
		t.Fatal("polling did not establish a user session")
	}
	session := authHTTPRequest(t, server, http.MethodGet, "/api/auth/session", "", []*http.Cookie{userCookie}, http.StatusOK)
	var sessionPayload struct {
		Authenticated bool `json:"authenticated"`
	}
	decodeResourceResponse(t, session, &sessionPayload)
	if !sessionPayload.Authenticated {
		t.Fatal("session cookie was not accepted")
	}
	crossOrigin := httptest.NewRequest(http.MethodPost, "/api/auth/pairings", bytes.NewBufferString(`{"resource":"life"}`))
	crossOrigin.Header.Set("Origin", "https://attacker.example")
	crossOriginResponse := httptest.NewRecorder()
	server.ServeHTTP(crossOriginResponse, crossOrigin)
	if crossOriginResponse.Code != http.StatusForbidden {
		t.Fatalf("cross-origin status = %d", crossOriginResponse.Code)
	}
}

func TestTicketGETDoesNotConsumeAndPOSTConsumesOnce(t *testing.T) {
	server, authStore, db := newAuthHTTPTestServer(t)
	var ticket auth.Ticket
	if err := db.WithWriteTx(context.Background(), func(tx *sql.Tx) error {
		var err error
		ticket, err = authStore.CreateTicketTx(context.Background(), tx, authStore.SubjectHash("app", "openid"), "生活")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	authHTTPRequest(t, server, http.MethodGet, "/auth/ticket/"+ticket.Token, "", nil, http.StatusOK)
	var status string
	if err := db.SQL.QueryRowContext(context.Background(), "SELECT status FROM one_time_tickets").Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "active" {
		t.Fatal("GET prefetch consumed the ticket")
	}
	body, _ := json.Marshal(ticketRequest{Token: ticket.Token})
	authHTTPRequest(t, server, http.MethodPost, "/api/auth/ticket", string(body), nil, http.StatusOK)
	authHTTPRequest(t, server, http.MethodPost, "/api/auth/ticket", string(body), nil, http.StatusUnauthorized)
}

func newAuthHTTPTestServer(t *testing.T) (*Server, *auth.Store, *database.DB) {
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
	authStore, err := auth.NewStore(db, "test-identity-secret-with-32-characters", "test-code-secret-with-at-least-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	wechatService, err := wechat.New(authStore, db, wechat.Config{Enabled: false, BaseURL: "http://tools.test"}, "test-receipt-encryption-secret-with-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	adminStore := admin.NewStore(db, "test-secret-that-is-at-least-32-characters")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	server := New(config.Config{StaticDir: t.TempDir(), PublicBaseURL: "http://tools.test"}, db, adminStore, logger)
	server.SetWeChat(wechatService)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = db.SQL.ExecContext(ctx, `INSERT INTO resources(
		slug, resource_type, title, detail, status, download_policy, resource_keyword,
		source_name, source_url, license_name, license_url, created_at, updated_at
	) VALUES ('life', 'book', '人生指南', '详情', 'published', 'wechat', '生活', 'source', 'https://example.com', 'CC BY 4.0', 'https://example.com/license', ?, ?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	return server, authStore, db
}

func authHTTPRequest(t *testing.T, server *Server, method, path, body string, cookies []*http.Cookie, expected int) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != expected {
		t.Fatalf("%s %s = %d, want %d: %s", method, path, response.Code, expected, response.Body.String())
	}
	return response
}

func findAuthCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, cookie := range cookies {
		if cookie.Name == name {
			return cookie
		}
	}
	return nil
}
