package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"tools.jackssybin.cn/tools/internal/admin"
	"tools.jackssybin.cn/tools/internal/config"
	"tools.jackssybin.cn/tools/internal/database"
	"tools.jackssybin.cn/tools/internal/resource"
)

type apiPublisher struct{}

func (apiPublisher) Publish(context.Context, string, *int64) error { return nil }

func TestResourceAdminAPIFlow(t *testing.T) {
	server := newResourceTestServer(t)
	sessionCookie, csrfCookie := loginResourceTest(t, server)
	category := resourceRequest(t, server, http.MethodPost, "/api/admin/categories", map[string]any{
		"name": "生活指南", "slug": "life-guide",
	}, sessionCookie, csrfCookie, http.StatusCreated)
	var categoryPayload struct {
		Taxonomy resource.Taxonomy `json:"taxonomy"`
	}
	decodeResourceResponse(t, category, &categoryPayload)
	input := resource.Input{
		Slug: "life", Type: "book", Title: "高性价比人生指南", Summary: "生活决策清单",
		Detail: "公开指南", CoverURL: "/assets/life-cover.svg", DownloadPolicy: "wechat",
		Keyword: "生活", VersionLabel: "v1", SourceName: "HowToLiveBetter",
		SourceURL: "https://github.com/eternity4719/HowToLiveBetter", LicenseName: "CC BY 4.0",
		LicenseURL: "https://creativecommons.org/licenses/by/4.0/", CategoryIDs: []int64{categoryPayload.Taxonomy.ID},
	}
	created := resourceRequest(t, server, http.MethodPost, "/api/admin/resources", input, sessionCookie, csrfCookie, http.StatusCreated)
	var createdPayload struct {
		Resource resource.Resource `json:"resource"`
	}
	decodeResourceResponse(t, created, &createdPayload)
	id := createdPayload.Resource.ID

	var uploadBody bytes.Buffer
	multipartWriter := multipart.NewWriter(&uploadBody)
	fileWriter, err := multipartWriter.CreateFormFile("file", "guide.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fileWriter.Write([]byte("markdown contents")); err != nil {
		t.Fatal(err)
	}
	if err := multipartWriter.Close(); err != nil {
		t.Fatal(err)
	}
	upload := httptest.NewRequest(http.MethodPost, "/api/admin/resources/"+idString(id)+"/files", &uploadBody)
	upload.Header.Set("Content-Type", multipartWriter.FormDataContentType())
	upload.AddCookie(sessionCookie)
	upload.AddCookie(csrfCookie)
	upload.Header.Set("X-CSRF-Token", csrfCookie.Value)
	uploadResponse := httptest.NewRecorder()
	server.ServeHTTP(uploadResponse, upload)
	if uploadResponse.Code != http.StatusCreated {
		t.Fatalf("upload status = %d, body = %s", uploadResponse.Code, uploadResponse.Body.String())
	}
	resourceRequest(t, server, http.MethodPut, "/api/admin/resources/"+idString(id)+"/cloud-drive", resource.CloudDriveInput{
		Platform: "百度网盘", ShareURL: "https://pan.baidu.com/s/private-share", ExtractionCode: "code",
	}, sessionCookie, csrfCookie, http.StatusOK)
	published := resourceRequest(t, server, http.MethodPost, "/api/admin/resources/"+idString(id)+"/publish", nil, sessionCookie, csrfCookie, http.StatusOK)
	var publishedPayload struct {
		Resource resource.Resource `json:"resource"`
	}
	decodeResourceResponse(t, published, &publishedPayload)
	if publishedPayload.Resource.Status != "published" {
		t.Fatalf("status = %q", publishedPayload.Resource.Status)
	}
	resourceRequest(t, server, http.MethodGet, "/api/admin/resources", nil, sessionCookie, nil, http.StatusOK)
	resourceRequest(t, server, http.MethodPost, "/api/admin/resources/"+idString(id)+"/offline", nil, sessionCookie, csrfCookie, http.StatusOK)
	withoutCSRF := httptest.NewRequest(http.MethodPost, "/api/admin/categories", bytes.NewBufferString(`{"name":"无权限","slug":"denied"}`))
	withoutCSRF.AddCookie(sessionCookie)
	withoutCSRFResponse := httptest.NewRecorder()
	server.ServeHTTP(withoutCSRFResponse, withoutCSRF)
	if withoutCSRFResponse.Code != http.StatusForbidden {
		t.Fatalf("request without CSRF = %d", withoutCSRFResponse.Code)
	}
}

func TestShareImportPreview(t *testing.T) {
	server := newResourceTestServer(t)
	sessionCookie, csrfCookie := loginResourceTest(t, server)
	category := resourceRequest(t, server, http.MethodPost, "/api/admin/categories", map[string]any{
		"name": "创业资料", "slug": "business",
	}, sessionCookie, csrfCookie, http.StatusCreated)
	var categoryPayload struct {
		Taxonomy resource.Taxonomy `json:"taxonomy"`
	}
	decodeResourceResponse(t, category, &categoryPayload)
	shareText := "【银河餐饮】比尔盖南：99套小吃配方+创业落地指南\nhttps://www.alipan.com/s/CEeKFrenNvs\n提取码: md4t"
	preview := resourceRequest(t, server, http.MethodPost, "/api/admin/share-import/preview", map[string]string{
		"shareText": shareText,
	}, sessionCookie, csrfCookie, http.StatusOK)
	var previewPayload struct {
		Input        resource.Input           `json:"input"`
		CloudDrive   resource.CloudDriveInput `json:"cloudDrive"`
		CategoryName string                   `json:"categoryName"`
	}
	decodeResourceResponse(t, preview, &previewPayload)
	if previewPayload.Input.Title != "比尔盖南：99套小吃配方+创业落地指南" || previewPayload.CloudDrive.ExtractionCode != "md4t" {
		t.Fatalf("unexpected preview: %+v", previewPayload)
	}
	if len(previewPayload.Input.CategoryIDs) != 1 || previewPayload.Input.CategoryIDs[0] != categoryPayload.Taxonomy.ID || previewPayload.CategoryName != "创业资料" {
		t.Fatalf("category not assigned: %+v", previewPayload)
	}
	resourceRequest(t, server, http.MethodPost, "/api/admin/resources", previewPayload.Input, sessionCookie, csrfCookie, http.StatusCreated)
	second := resourceRequest(t, server, http.MethodPost, "/api/admin/share-import/preview", map[string]string{
		"shareText": shareText,
	}, sessionCookie, csrfCookie, http.StatusOK)
	var secondPayload struct {
		Input resource.Input `json:"input"`
	}
	decodeResourceResponse(t, second, &secondPayload)
	if secondPayload.Input.Slug != "alipan-ceekfrennvs-2" || secondPayload.Input.Keyword != "比尔盖南-2" {
		t.Fatalf("duplicate identifiers not resolved: %+v", secondPayload.Input)
	}
}

func newResourceTestServer(t *testing.T) *Server {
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
	adminStore := admin.NewStore(db, "test-secret-that-is-at-least-32-characters")
	if _, err := adminStore.BootstrapAdmin(ctx, "admin", "correct-horse-battery-staple"); err != nil {
		t.Fatal(err)
	}
	resourceStore, err := resource.NewStore(db, filepath.Join(t.TempDir(), "files"), "test-encryption-secret-with-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	service := resource.NewService(resourceStore)
	service.SetPublisher(apiPublisher{})
	staticDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(staticDir, "index.html"), []byte("static"), 0o600); err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(config.Config{StaticDir: staticDir}, db, adminStore, logger, service)
}

func loginResourceTest(t *testing.T, server *Server) (*http.Cookie, *http.Cookie) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/admin/login", bytes.NewBufferString(`{"username":"admin","password":"correct-horse-battery-staple"}`))
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("login = %d: %s", response.Code, response.Body.String())
	}
	var session, csrf *http.Cookie
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == sessionCookieName {
			session = cookie
		}
		if cookie.Name == csrfCookieName {
			csrf = cookie
		}
	}
	return session, csrf
}

func resourceRequest(t *testing.T, server *Server, method, path string, payload any, session, csrf *http.Cookie, expected int) *httptest.ResponseRecorder {
	t.Helper()
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, path, body)
	if session != nil {
		request.AddCookie(session)
	}
	if csrf != nil {
		request.AddCookie(csrf)
		request.Header.Set("X-CSRF-Token", csrf.Value)
	}
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != expected {
		t.Fatalf("%s %s = %d, want %d: %s", method, path, response.Code, expected, response.Body.String())
	}
	return response
}

func decodeResourceResponse(t *testing.T, response *httptest.ResponseRecorder, destination any) {
	t.Helper()
	if err := json.Unmarshal(response.Body.Bytes(), destination); err != nil {
		t.Fatal(err)
	}
}

func idString(id int64) string {
	return strconv.FormatInt(id, 10)
}
