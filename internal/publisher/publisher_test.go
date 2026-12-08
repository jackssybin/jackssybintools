package publisher

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"tools.jackssybin.cn/tools/internal/book"
	"tools.jackssybin.cn/tools/internal/database"
	"tools.jackssybin.cn/tools/internal/resource"
)

const testCommit = "e2605d3e2242bd6216c9255192b8a8957a08c55a"

func TestPublishBookAndPreservePreviousOutputOnFailure(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "tools.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	repository := makeRepository(t)
	imported, err := book.Import(ctx, db, repository, testCommit)
	if err != nil {
		t.Fatal(err)
	}
	store, err := resource.NewStore(db, filepath.Join(t.TempDir(), "private-files"), "test-encryption-secret-with-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.AddFile(ctx, imported.ResourceID, "指南.md", "md", strings.NewReader("contents"), nil, "test-file"); err != nil {
		t.Fatal(err)
	}
	if err := store.ConfigureCloudDrive(ctx, imported.ResourceID, resource.CloudDriveInput{
		Platform: "百度网盘", ShareURL: "https://pan.baidu.com/s/private-share", ExtractionCode: "secret-code",
	}, nil, "test-cloud"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetStatus(ctx, imported.ResourceID, "published", nil, "test-publish"); err != nil {
		t.Fatal(err)
	}
	category, err := store.CreateCategory(ctx, "测试分类", "test-category")
	if err != nil {
		t.Fatal(err)
	}
	guide, err := store.Create(ctx, resource.Input{
		Slug: "guide", Type: "document", Title: "测试专题", Summary: "专题摘要", Detail: "专题详情",
		CoverURL: "/assets/guide.svg", Keyword: "测试专题", SourceName: "测试来源",
		SourceURL: "https://example.com/source", LicenseName: "MIT", LicenseURL: "https://example.com/license",
		CategoryIDs: []int64{category.ID},
	}, nil, "test-resource")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.AddFile(ctx, guide.ID, "专题.md", "md", strings.NewReader("topic"), nil, "test-file"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetStatus(ctx, guide.ID, "published", nil, "test-publish"); err != nil {
		t.Fatal(err)
	}
	assets := t.TempDir()
	writeFixture(t, filepath.Join(assets, "index.html"), "source placeholder")
	writeFixture(t, filepath.Join(assets, "admin", "index.html"), "admin")
	writeFixture(t, filepath.Join(assets, "styles.css"), "body{}")
	writeFixture(t, filepath.Join(assets, "assets", "site.js"), "const search = true;")
	writeFixture(t, filepath.Join(assets, "llms.txt"), "# 日拱资料馆\n- [测试专题](https://tools.jackssybin.cn/topics/guide/): 专题摘要\n")
	writeFixture(t, filepath.Join(assets, "topics", "guide", "index.html"), "topic")
	writeFixture(t, filepath.Join(assets, "topics", "guide", "search.json"), `{"title":"测试专题","text":"独特专题检索词"}`)
	writeFixture(t, filepath.Join(assets, "topics", "guide", "meta.json"), `{"versionDate":"2026-11-25"}`)
	output := filepath.Join(t.TempDir(), "public")
	publisher, err := New(store, db, assets, output, "https://tools.jackssybin.cn")
	if err != nil {
		t.Fatal(err)
	}
	if err := publisher.Publish(ctx, "test", &imported.ResourceID); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"index.html", "resources/life/index.html", "life/index.html", "life/chapters/01-first/index.html",
		"life/download/index.html", "search-index.json", "sitemap.xml", "admin/index.html",
		"about.html", "llms.txt", "resources/guide/index.html", "topics/guide/index.html", "topics/index.html",
	} {
		if info, err := os.Stat(filepath.Join(output, filepath.FromSlash(name))); err != nil || info.Size() == 0 {
			t.Fatalf("missing output %s: %v", name, err)
		}
	}
	chapter, err := os.ReadFile(filepath.Join(output, "life", "chapters", "01-first", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(chapter), "测试条目") || strings.Contains(string(chapter), "<script>") {
		t.Fatalf("unexpected chapter output: %s", chapter)
	}
	home, err := os.ReadFile(filepath.Join(output, "index.html"))
	if err != nil || !strings.Contains(string(home), `href="https://jackssybin.cn/topics/open-source-review.html"`) || !strings.Contains(string(home), "开源工具落地资料与原创工作流模板") {
		t.Fatalf("home page does not contain the new positioning and review link: %v", err)
	}
	about, err := os.ReadFile(filepath.Join(output, "about.html"))
	if err != nil || !strings.Contains(string(about), "日拱资料馆是日拱一卒（jackssybin）旗下资料站") ||
		!strings.Contains(string(about), `href="https://jackssybin.cn/about.html"`) ||
		!strings.Contains(string(about), `<link rel="canonical" href="https://tools.jackssybin.cn/about.html">`) ||
		!strings.Contains(string(about), `<title>关于日拱资料馆｜日拱资料馆</title>`) {
		t.Fatalf("about page does not describe and link the two sites: %v", err)
	}
	detail, err := os.ReadFile(filepath.Join(output, "resources", "guide", "index.html"))
	if err != nil || !strings.Contains(string(detail), `href="/topics/guide/"`) || !strings.Contains(string(detail), `<link rel="canonical" href="https://tools.jackssybin.cn/topics/guide/">`) {
		t.Fatalf("resource detail does not link to topic: %v", err)
	}
	sitemap, err := os.ReadFile(filepath.Join(output, "sitemap.xml"))
	if err != nil || !strings.Contains(string(sitemap), "https://tools.jackssybin.cn/topics/guide/") || strings.Contains(string(sitemap), "https://tools.jackssybin.cn/resources/guide/") || !strings.Contains(string(sitemap), "<lastmod>2026-11-25</lastmod>") || !strings.Contains(string(sitemap), "https://tools.jackssybin.cn/about.html") {
		t.Fatalf("sitemap does not contain topic: %v", err)
	}
	topics, err := os.ReadFile(filepath.Join(output, "topics", "index.html"))
	if err != nil || !strings.Contains(string(topics), `href="/topics/guide/"`) {
		t.Fatalf("topic index does not contain guide: %v", err)
	}
	robots, err := os.ReadFile(filepath.Join(output, "robots.txt"))
	if err != nil || !strings.Contains(string(robots), "Disallow: /search-index.json") || !strings.Contains(string(robots), "Disallow: /admin/") {
		t.Fatalf("robots does not exclude internal endpoints: %v", err)
	}
	search, err := os.ReadFile(filepath.Join(output, "search-index.json"))
	if err != nil || !strings.Contains(string(search), "独特专题检索词") || !strings.Contains(string(search), `"/topics/guide/"`) {
		t.Fatalf("search index does not contain topic: %v", err)
	}
	var storageKey string
	if err := db.SQL.QueryRowContext(ctx, "SELECT storage_key FROM resource_files").Scan(&storageKey); err != nil {
		t.Fatal(err)
	}
	err = filepath.WalkDir(output, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, secret := range []string{"private-share", "secret-code", storageKey} {
			if strings.Contains(string(contents), secret) {
				t.Fatalf("public file %s contains %q", path, secret)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(filepath.Join(output, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	publisher.assetsDir = filepath.Join(assets, "missing")
	if err := publisher.Publish(ctx, "test-failure", &imported.ResourceID); err == nil {
		t.Fatal("expected generation failure")
	}
	afterFailure, err := os.ReadFile(filepath.Join(output, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if string(afterFailure) != string(original) {
		t.Fatal("failed publish changed the previous output")
	}
	var failedJobs int
	if err := db.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM static_publish_jobs WHERE status = 'failed'").Scan(&failedJobs); err != nil {
		t.Fatal(err)
	}
	if failedJobs != 1 {
		t.Fatalf("failed jobs = %d", failedJobs)
	}
}

func TestRenderSitemapEncodesChineseAndUsesContentDates(t *testing.T) {
	assets := t.TempDir()
	writeFixture(t, filepath.Join(assets, "topics", "guide", "index.html"), "topic")
	writeFixture(t, filepath.Join(assets, "topics", "guide", "meta.json"), `{"versionDate":"2026-11-25"}`)
	publisher := &Publisher{baseURL: "https://tools.jackssybin.cn", assetsDir: assets}
	snapshot := resource.Snapshot{Resources: []resource.Resource{
		{Slug: "guide", UpdatedAt: "2026-11-24T08:00:00Z"},
		{Slug: "life", UpdatedAt: "2026-11-20T08:00:00Z"},
	}}
	contents, err := publisher.renderSitemap(snapshot, &Book{Chapters: []Chapter{{Slug: "01-不要早死"}}})
	if err != nil {
		t.Fatal(err)
	}
	sitemap := string(contents)
	if !strings.Contains(sitemap, "/life/chapters/01-%E4%B8%8D%E8%A6%81%E6%97%A9%E6%AD%BB/") || strings.Contains(sitemap, "01-不要早死") {
		t.Fatalf("sitemap URL is not percent encoded: %s", sitemap)
	}
	if strings.Contains(sitemap, "/resources/guide/") || strings.Count(sitemap, "/topics/guide/") != 1 {
		t.Fatalf("sitemap contains duplicate resource and topic URLs: %s", sitemap)
	}
	if !strings.Contains(sitemap, "<loc>https://tools.jackssybin.cn/topics/guide/</loc><lastmod>2026-11-25</lastmod>") || !strings.Contains(sitemap, "<loc>https://tools.jackssybin.cn/life/</loc><lastmod>2026-11-20</lastmod>") {
		t.Fatalf("sitemap does not use content dates: %s", sitemap)
	}
}

func TestSymlinkSwitchKeepsStableOutputPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows uses the directory-switch fallback")
	}
	output := filepath.Join(t.TempDir(), "public")
	publisher := &Publisher{outputDir: output}
	first := filepath.Join(t.TempDir(), "release-one")
	if err := os.MkdirAll(first, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(first, "index.html"), []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	backup, err := publisher.switchDirectory(first)
	if err != nil || backup != "" {
		t.Fatalf("first switch backup = %q, err = %v", backup, err)
	}
	info, err := os.Lstat(output)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("output is not a symlink: %v", err)
	}
	second := filepath.Join(t.TempDir(), "release-two")
	if err := os.MkdirAll(second, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(second, "index.html"), []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	backup, err = publisher.switchDirectory(second)
	if err != nil || backup != first {
		t.Fatalf("second switch backup = %q, want %q, err = %v", backup, first, err)
	}
	contents, err := os.ReadFile(filepath.Join(output, "index.html"))
	if err != nil || string(contents) != "two" {
		t.Fatalf("output = %q, err = %v", contents, err)
	}
}

func makeRepository(t *testing.T) string {
	t.Helper()
	repository := t.TempDir()
	writeFixture(t, filepath.Join(repository, "LICENSE"), "Attribution 4.0 International")
	writeFixture(t, filepath.Join(repository, "LICENSE-CODE"), "MIT License")
	writeFixture(t, filepath.Join(repository, "README.md"), "# Demo\n## 目录\n[第一章](book/01-first.md)\n## 正文\n")
	writeFixture(t, filepath.Join(repository, "book", "01-first.md"), `[← 回总目录](../README.md)
# 1. 第一章

章节介绍。

### 1. 测试条目
- 成本：不花钱。
- 收益：得到结果。
- 证据等级：A
- 来源：<https://example.com>
`)
	return repository
}

func writeFixture(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}
