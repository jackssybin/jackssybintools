package resource

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"tools.jackssybin.cn/tools/internal/database"
)

func TestResourceLifecycleAndPublicSnapshot(t *testing.T) {
	ctx := context.Background()
	store, db := newTestStore(t, "test-encryption-secret-with-32-characters")
	category, err := store.CreateCategory(ctx, "生活指南", "life-guide")
	if err != nil {
		t.Fatal(err)
	}
	tag, err := store.CreateTag(ctx, "决策", "decision")
	if err != nil {
		t.Fatal(err)
	}
	item, err := store.Create(ctx, validInput(category.ID, tag.ID), nil, "test-create")
	if err != nil {
		t.Fatal(err)
	}
	if item.Status != "draft" || item.CurrentVersion == nil {
		t.Fatalf("unexpected resource: %+v", item)
	}
	if _, err := store.AddFile(ctx, item.ID, "指南.epub", "epub", strings.NewReader("book-contents"), nil, "test-file"); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		var storageKey string
		if err := db.SQL.QueryRowContext(ctx, "SELECT storage_key FROM resource_files").Scan(&storageKey); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(filepath.Join(store.filesDir, storageKey))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o640 {
			t.Fatalf("private file mode = %o, want 640", info.Mode().Perm())
		}
	}
	cloudInput := CloudDriveInput{
		Platform: "百度网盘", ShareURL: "https://pan.baidu.com/s/private-share?pwd=secret",
		ExtractionCode: "secret-code", Channel: "test-channel",
	}
	if err := store.ConfigureCloudDrive(ctx, item.ID, cloudInput, nil, "test-cloud"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetStatus(ctx, item.ID, "published", nil, "test-publish"); err != nil {
		t.Fatal(err)
	}
	snapshot, err := store.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Resources) != 1 {
		t.Fatalf("published resources = %d", len(snapshot.Resources))
	}
	public := snapshot.Resources[0]
	if public.CurrentVersion == nil || len(public.CurrentVersion.Files) != 1 || public.CurrentVersion.CloudDrive == nil {
		t.Fatalf("delivery metadata missing: %+v", public.CurrentVersion)
	}
	if public.CurrentVersion.CloudDrive.ShareURLHost != "pan.baidu.com" || !public.CurrentVersion.CloudDrive.HasExtractionCode {
		t.Fatalf("unexpected cloud metadata: %+v", public.CurrentVersion.CloudDrive)
	}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"private-share", "secret-code"} {
		if strings.Contains(string(encoded), secret) {
			t.Fatalf("public snapshot contains private value %q: %s", secret, encoded)
		}
	}
	var storageKey string
	if err := db.SQL.QueryRowContext(ctx, "SELECT storage_key FROM resource_files").Scan(&storageKey); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), storageKey) {
		t.Fatal("public snapshot contains a private storage key")
	}
	var ciphertext string
	if err := db.SQL.QueryRowContext(ctx, "SELECT share_url_ciphertext FROM cloud_drive_configs").Scan(&ciphertext); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(ciphertext, "private-share") {
		t.Fatal("cloud URL stored in plaintext")
	}
}

func TestPublishValidationAndKeywordConflict(t *testing.T) {
	ctx := context.Background()
	store, _ := newTestStore(t, "")
	category, err := store.CreateCategory(ctx, "资料", "documents")
	if err != nil {
		t.Fatal(err)
	}
	input := validInput(category.ID)
	item, err := store.Create(ctx, input, nil, "test-create")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetStatus(ctx, item.ID, "published", nil, "test-invalid"); err == nil {
		t.Fatal("resource without a delivery must not publish")
	}
	input.Slug = "second"
	if _, err := store.Create(ctx, input, nil, "test-conflict"); err == nil {
		t.Fatal("duplicate keyword must be rejected")
	}
}

func newTestStore(t *testing.T, encryptionSecret string) (*Store, *database.DB) {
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
	store, err := NewStore(db, filepath.Join(t.TempDir(), "files"), encryptionSecret)
	if err != nil {
		t.Fatal(err)
	}
	return store, db
}

func validInput(categoryID int64, tagIDs ...int64) Input {
	return Input{
		Slug: "life", Type: "book", Title: "高性价比人生指南", Summary: "生活决策清单",
		Detail: "保留来源和许可的公开指南。", CoverURL: "/assets/life-cover.svg",
		DownloadPolicy: "wechat", Keyword: "生活", VersionLabel: "v1",
		SourceName: "HowToLiveBetter", SourceURL: "https://github.com/eternity4719/HowToLiveBetter",
		LicenseName: "CC BY 4.0", LicenseURL: "https://creativecommons.org/licenses/by/4.0/",
		CategoryIDs: []int64{categoryID}, TagIDs: tagIDs,
	}
}
