package delivery

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"tools.jackssybin.cn/tools/internal/analytics"
	"tools.jackssybin.cn/tools/internal/auth"
	"tools.jackssybin.cn/tools/internal/database"
	"tools.jackssybin.cn/tools/internal/resource"
)

func TestProtectedFileGrantIsBoundAndSingleUse(t *testing.T) {
	ctx := context.Background()
	service, resourceStore, item, sessionToken := newDeliveryTestService(t)
	if _, err := service.Issue(ctx, "", "life", "file", 0, analytics.Attribution{}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("issue without session error = %v", err)
	}
	grant, err := service.Issue(ctx, sessionToken, "life", "file", 0, analytics.Attribution{Entry: "blog", Channel: "article_20261122_papermorph"})
	if err != nil {
		t.Fatal(err)
	}
	token := grantToken(t, grant)
	if _, err := service.ExchangeFile(ctx, token, ""); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("exchange without session error = %v", err)
	}
	file, err := service.ExchangeFile(ctx, token, sessionToken)
	if err != nil {
		t.Fatal(err)
	}
	if file.DisplayName != "guide.md" || file.StorageKey == "" {
		t.Fatalf("unexpected file: %+v", file)
	}
	for _, eventName := range []string{"download_authorized", "download_result"} {
		var entry, channel string
		if err := service.db.SQL.QueryRowContext(ctx, "SELECT entry, channel FROM analytics_events WHERE event_name = ?", eventName).Scan(&entry, &channel); err != nil {
			t.Fatal(err)
		}
		if entry != "blog" || channel != "article_20261122_papermorph" {
			t.Fatalf("%s lost attribution: %s / %s", eventName, entry, channel)
		}
	}
	if _, err := service.ExchangeFile(ctx, token, sessionToken); !errors.Is(err, ErrInvalidGrant) {
		t.Fatalf("second exchange error = %v", err)
	}
	second, err := service.Issue(ctx, sessionToken, "life", "file", 0, analytics.Attribution{})
	if err != nil {
		t.Fatal(err)
	}
	if err := resourceStore.SetStatus(ctx, item.ID, "offline", nil, "test-offline"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ExchangeFile(ctx, grantToken(t, second), sessionToken); !errors.Is(err, ErrInvalidGrant) {
		t.Fatalf("offline resource exchange error = %v", err)
	}
}

func TestCloudGrantAndDirectReplyResolution(t *testing.T) {
	ctx := context.Background()
	service, _, _, sessionToken := newDeliveryTestService(t)
	grant, err := service.Issue(ctx, sessionToken, "life", "cloud_drive", 0, analytics.Attribution{})
	if err != nil {
		t.Fatal(err)
	}
	token := grantToken(t, grant)
	cloud, err := service.OpenCloud(ctx, token, sessionToken)
	if err != nil {
		t.Fatal(err)
	}
	if cloud.Config.ShareURL != "https://pan.baidu.com/s/private-share" || cloud.Config.ExtractionCode != "secret-code" {
		t.Fatalf("unexpected cloud config: %+v", cloud.Config)
	}
	if _, err := service.OpenCloud(ctx, token, sessionToken); err != nil {
		t.Fatalf("cloud grant should remain usable before expiry: %v", err)
	}
	platform, shareURL, code, found, err := service.ResolveDirectCloud(ctx, "生活")
	if err != nil || !found || platform == "" || shareURL == "" || code == "" {
		t.Fatalf("direct resolution = %q %q %q %t %v", platform, shareURL, code, found, err)
	}
	if _, _, _, found, err := service.ResolveDirectCloud(ctx, "其他"); err != nil || found {
		t.Fatalf("unknown keyword found = %t, err = %v", found, err)
	}
}

func TestPublicFileDoesNotRequireSession(t *testing.T) {
	ctx := context.Background()
	service, resourceStore, item, _ := newDeliveryTestService(t)
	current, err := resourceStore.Get(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	input := resourceInputForTest()
	input.DownloadPolicy = "public"
	input.CategoryIDs = current.CategoryIDs
	if _, err := resourceStore.Update(ctx, item.ID, input, nil, "test-public"); err != nil {
		t.Fatal(err)
	}
	grant, err := service.Issue(ctx, "", "life", "file", 0, analytics.Attribution{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ExchangeFile(ctx, grantToken(t, grant), ""); err != nil {
		t.Fatal(err)
	}
}

func newDeliveryTestService(t *testing.T) (*Service, *resource.Store, resource.Resource, string) {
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
	resourceStore, err := resource.NewStore(db, filepath.Join(t.TempDir(), "files"), "test-encryption-secret-with-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	category, err := resourceStore.CreateCategory(ctx, "生活指南", "life-guide")
	if err != nil {
		t.Fatal(err)
	}
	input := resourceInputForTest()
	input.CategoryIDs = []int64{category.ID}
	item, err := resourceStore.Create(ctx, input, nil, "test-create")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resourceStore.AddFile(ctx, item.ID, "guide.md", "md", strings.NewReader("book contents"), nil, "test-file"); err != nil {
		t.Fatal(err)
	}
	if err := resourceStore.ConfigureCloudDrive(ctx, item.ID, resource.CloudDriveInput{
		Platform: "百度网盘", ShareURL: "https://pan.baidu.com/s/private-share", ExtractionCode: "secret-code", ReplyMode: "direct", Channel: "test",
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
	service, err := New(db, authStore, resourceStore, "test-code-secret-with-at-least-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	return service, resourceStore, item, session.SessionToken
}

func resourceInputForTest() resource.Input {
	return resource.Input{
		Slug: "life", Type: "book", Title: "人生指南", Detail: "详情", CoverURL: "/assets/life-cover.svg",
		DownloadPolicy: "wechat", Keyword: "生活", VersionLabel: "v1", SourceName: "source",
		SourceURL: "https://example.com", LicenseName: "CC BY 4.0", LicenseURL: "https://example.com/license",
	}
}

func grantToken(t *testing.T, grant Grant) string {
	t.Helper()
	parts := strings.Split(strings.Trim(grant.URL, "/"), "/")
	if len(parts) != 4 {
		t.Fatalf("unexpected grant URL: %s", grant.URL)
	}
	return parts[2]
}
