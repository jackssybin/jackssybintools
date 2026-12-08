package main

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"tools.jackssybin.cn/tools/internal/database"
	"tools.jackssybin.cn/tools/internal/resource"
)

func TestImportTopicCreatesExplicitVersionsAndIsIdempotent(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "tools.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	filesDirectory := filepath.Join(t.TempDir(), "private-files")
	store, err := resource.NewStore(db, filesDirectory, "")
	if err != nil {
		t.Fatal(err)
	}
	contentDirectory := filepath.Join(t.TempDir(), "content")
	manifestPath := filepath.Join(contentDirectory, "manifest.json")
	pdfDirectory := filepath.Join(t.TempDir(), "pdf")
	item := topic{
		Slug: "guide", Type: "document", Title: "测试专题 v1", Keyword: "测试专题",
		CategoryName: "测试分类", CategorySlug: "test-category", Summary: "v1 摘要",
		Detail: "v1 详情", SourceName: "测试来源", SourceURL: "https://example.com/source",
		LicenseName: "MIT", LicenseURL: "https://example.com/license",
		ChangeNote: "v1 原始说明", VersionLabel: "v1",
	}
	writeTopicFiles(t, contentDirectory, pdfDirectory, item.Slug, "markdown-v1", "pdf-v1")

	first, err := importTopic(ctx, store, item, manifestPath, pdfDirectory, true)
	if err != nil {
		t.Fatal(err)
	}
	if first.Version != "v1" || first.Status != "published" || !reflect.DeepEqual(first.Files, []string{"md:added", "pdf:added"}) {
		t.Fatalf("unexpected first import: %+v", first)
	}
	repeated, err := importTopic(ctx, store, item, manifestPath, pdfDirectory, true)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(repeated.Files, []string{"md:unchanged", "pdf:unchanged"}) {
		t.Fatalf("repeated import was not idempotent: %+v", repeated)
	}
	before, err := store.Get(ctx, first.ResourceID)
	if err != nil {
		t.Fatal(err)
	}
	oldVersionID := *before.CurrentVersionID
	oldMarkdownSHA, err := fileSHA256(filepath.Join(contentDirectory, item.Slug, "index.md"))
	if err != nil {
		t.Fatal(err)
	}

	item.Title = "测试专题 v2"
	item.Summary = "v2 摘要"
	item.Detail = "v2 详情"
	item.ChangeNote = "v2 表格版本"
	item.VersionLabel = "v2"
	writeTopicFiles(t, contentDirectory, pdfDirectory, item.Slug, "markdown-v2", "pdf-v2")
	second, err := importTopic(ctx, store, item, manifestPath, pdfDirectory, true)
	if err != nil {
		t.Fatal(err)
	}
	if second.Version != "v2" || !reflect.DeepEqual(second.Files, []string{"md:added", "pdf:added"}) {
		t.Fatalf("unexpected second version import: %+v", second)
	}
	current, err := store.Get(ctx, first.ResourceID)
	if err != nil {
		t.Fatal(err)
	}
	if current.Title != item.Title || current.CurrentVersion.Label != "v2" || len(current.CurrentVersion.Files) != 2 {
		t.Fatalf("new current version is incomplete: %+v", current)
	}
	assertImportRowCounts(t, db, ctx, 2, 4)

	var oldLabel, oldChangeNote, oldStorageKey, oldSHA string
	if err := db.SQL.QueryRowContext(ctx, `SELECT v.version_label, v.change_note, f.storage_key, f.sha256
		FROM resource_versions v
		JOIN resource_deliveries d ON d.version_id = v.id AND d.kind = 'file'
		JOIN resource_files f ON f.delivery_id = d.id AND f.format = 'md'
		WHERE v.id = ?`, oldVersionID).Scan(&oldLabel, &oldChangeNote, &oldStorageKey, &oldSHA); err != nil {
		t.Fatal(err)
	}
	if oldLabel != "v1" || oldChangeNote != "v1 原始说明" || oldSHA != oldMarkdownSHA {
		t.Fatalf("previous version metadata changed: label=%q note=%q sha=%q", oldLabel, oldChangeNote, oldSHA)
	}
	oldContents, err := os.ReadFile(filepath.Join(filesDirectory, oldStorageKey))
	if err != nil || string(oldContents) != "markdown-v1" {
		t.Fatalf("previous version file changed: %q, %v", oldContents, err)
	}

	secondRepeated, err := importTopic(ctx, store, item, manifestPath, pdfDirectory, true)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(secondRepeated.Files, []string{"md:unchanged", "pdf:unchanged"}) {
		t.Fatalf("second version repeated import was not idempotent: %+v", secondRepeated)
	}
	assertImportRowCounts(t, db, ctx, 2, 4)

	if err := os.WriteFile(filepath.Join(contentDirectory, item.Slug, "index.md"), []byte("unreviewed-change"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := importTopic(ctx, store, item, manifestPath, pdfDirectory, true); err == nil || !strings.Contains(err.Error(), "different checksum") {
		t.Fatalf("same-version content change was not rejected: %v", err)
	}
	assertImportRowCounts(t, db, ctx, 2, 4)
	categoryID := current.CategoryIDs[0]
	if _, err := store.CreateVersion(ctx, current.ID, topicInput(item, categoryID, item.VersionLabel), nil, "test-same-version"); err == nil || !strings.Contains(err.Error(), "already current") {
		t.Fatalf("duplicate current version was not rejected: %v", err)
	}
}

func writeTopicFiles(t *testing.T, contentDirectory, pdfDirectory, slug, markdown, pdf string) {
	t.Helper()
	topicDirectory := filepath.Join(contentDirectory, slug)
	if err := os.MkdirAll(topicDirectory, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(pdfDirectory, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(topicDirectory, "index.md"), []byte(markdown), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pdfDirectory, slug+".pdf"), []byte(pdf), 0o600); err != nil {
		t.Fatal(err)
	}
}

func assertImportRowCounts(t *testing.T, db *database.DB, ctx context.Context, versions, files int) {
	t.Helper()
	var versionCount, fileCount int
	if err := db.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM resource_versions").Scan(&versionCount); err != nil {
		t.Fatal(err)
	}
	if err := db.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM resource_files").Scan(&fileCount); err != nil {
		t.Fatal(err)
	}
	if versionCount != versions || fileCount != files {
		t.Fatalf("row counts = versions %d, files %d; want %d, %d", versionCount, fileCount, versions, files)
	}
}
