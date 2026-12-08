package httpapi

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"tools.jackssybin.cn/tools/internal/admin"
	"tools.jackssybin.cn/tools/internal/auth"
	"tools.jackssybin.cn/tools/internal/config"
	"tools.jackssybin.cn/tools/internal/database"
	"tools.jackssybin.cn/tools/internal/delivery"
	"tools.jackssybin.cn/tools/internal/resource"
	"tools.jackssybin.cn/tools/internal/wechat"
)

func TestFileAndCloudDeliveryHTTP(t *testing.T) {
	server, sessionToken := newDeliveryHTTPTestServer(t)
	cookie := &http.Cookie{Name: userCookieName, Value: sessionToken}
	authHTTPRequest(t, server, http.MethodPost, "/api/deliveries", `{"resource":"life","kind":"file"}`, nil, http.StatusUnauthorized)
	created := authHTTPRequest(t, server, http.MethodPost, "/api/deliveries", `{"resource":"life","kind":"file"}`, []*http.Cookie{cookie}, http.StatusCreated)
	var payload struct {
		Delivery delivery.Grant `json:"delivery"`
	}
	decodeResourceResponse(t, created, &payload)
	downloaded := authHTTPRequest(t, server, http.MethodGet, payload.Delivery.URL, "", []*http.Cookie{cookie}, http.StatusOK)
	if downloaded.Body.String() != "book contents" || !strings.Contains(downloaded.Header().Get("Content-Disposition"), "guide.md") {
		t.Fatalf("unexpected download: %q, headers = %+v", downloaded.Body.String(), downloaded.Header())
	}
	authHTTPRequest(t, server, http.MethodGet, payload.Delivery.URL, "", []*http.Cookie{cookie}, http.StatusGone)
	cloudCreated := authHTTPRequest(t, server, http.MethodPost, "/api/deliveries", `{"resource":"life","kind":"cloud_drive"}`, []*http.Cookie{cookie}, http.StatusCreated)
	decodeResourceResponse(t, cloudCreated, &payload)
	cloudPage := authHTTPRequest(t, server, http.MethodGet, payload.Delivery.URL, "", []*http.Cookie{cookie}, http.StatusOK)
	if !strings.Contains(cloudPage.Body.String(), "https://pan.baidu.com/s/private-share") || !strings.Contains(cloudPage.Body.String(), "secret-code") {
		t.Fatalf("cloud delivery missing configuration: %s", cloudPage.Body.String())
	}
}

func TestProductionFileUsesNginxInternalRedirect(t *testing.T) {
	server, sessionToken := newDeliveryHTTPTestServer(t)
	server.cfg.Environment = "production"
	cookie := &http.Cookie{Name: userCookieName, Value: sessionToken}
	created := authHTTPRequest(t, server, http.MethodPost, "/api/deliveries", `{"resource":"life","kind":"file"}`, []*http.Cookie{cookie}, http.StatusCreated)
	var payload struct {
		Delivery delivery.Grant `json:"delivery"`
	}
	decodeResourceResponse(t, created, &payload)
	response := authHTTPRequest(t, server, http.MethodGet, payload.Delivery.URL, "", []*http.Cookie{cookie}, http.StatusOK)
	if !strings.HasPrefix(response.Header().Get("X-Accel-Redirect"), "/protected/") || response.Body.Len() != 0 {
		t.Fatalf("unexpected production response: %+v, %q", response.Header(), response.Body.String())
	}
}

func TestSensitiveTokenPathsAreRedacted(t *testing.T) {
	for _, path := range []string{"/auth/ticket/raw-secret", "/api/deliveries/raw-secret/file"} {
		if strings.Contains(redactedLogPath(path), "raw-secret") {
			t.Fatalf("path was not redacted: %s", redactedLogPath(path))
		}
	}
}

func newDeliveryHTTPTestServer(t *testing.T) (*Server, string) {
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
	filesDir := filepath.Join(t.TempDir(), "files")
	resourceStore, err := resource.NewStore(db, filesDir, "test-encryption-secret-with-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	category, err := resourceStore.CreateCategory(ctx, "生活指南", "life-guide")
	if err != nil {
		t.Fatal(err)
	}
	item, err := resourceStore.Create(ctx, resource.Input{
		Slug: "life", Type: "book", Title: "人生指南", Detail: "详情", CoverURL: "/assets/life-cover.svg",
		DownloadPolicy: "wechat", Keyword: "生活", VersionLabel: "v1", SourceName: "source",
		SourceURL: "https://example.com", LicenseName: "CC BY 4.0", LicenseURL: "https://example.com/license",
		CategoryIDs: []int64{category.ID},
	}, nil, "test-create")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resourceStore.AddFile(ctx, item.ID, "guide.md", "md", strings.NewReader("book contents"), nil, "test-file"); err != nil {
		t.Fatal(err)
	}
	if err := resourceStore.ConfigureCloudDrive(ctx, item.ID, resource.CloudDriveInput{
		Platform: "百度网盘", ShareURL: "https://pan.baidu.com/s/private-share", ExtractionCode: "secret-code",
	}, nil, "test-cloud"); err != nil {
		t.Fatal(err)
	}
	if err := resourceStore.SetStatus(ctx, item.ID, "published", nil, "test-publish"); err != nil {
		t.Fatal(err)
	}
	authStore, err := auth.NewStore(db, "test-identity-secret-with-32-characters", "test-code-secret-with-at-least-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	var code string
	if err := db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var err error
		code, err = authStore.CreateManualCodeTx(ctx, tx, authStore.SubjectHash("app", "user"))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	session, err := authStore.RedeemManual(ctx, "", code)
	if err != nil {
		t.Fatal(err)
	}
	wechatService, err := wechat.New(authStore, db, wechat.Config{Enabled: false}, "test-receipt-encryption-secret-with-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	deliveryService, err := delivery.New(db, authStore, resourceStore, "test-code-secret-with-at-least-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Config{StaticDir: t.TempDir(), FilesDir: filesDir, Environment: "test", PublicBaseURL: "http://tools.test", CodeSecret: "test-code-secret-with-at-least-32-characters"}
	server := New(cfg, db, admin.NewStore(db, "test-secret-that-is-at-least-32-characters"), logger)
	server.SetWeChat(wechatService)
	server.SetDelivery(deliveryService)
	return server, session.SessionToken
}
