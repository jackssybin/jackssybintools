package book

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tools.jackssybin.cn/tools/internal/database"
)

func TestImportFixture(t *testing.T) {
	repository := t.TempDir()
	writeFixture(t, filepath.Join(repository, "LICENSE"), "Attribution 4.0 International")
	writeFixture(t, filepath.Join(repository, "LICENSE-CODE"), "MIT License")
	writeFixture(t, filepath.Join(repository, "README.md"), "# Demo\n## 目录\n[第一章](book/01-first.md)\n## 正文\n")
	writeFixture(t, filepath.Join(repository, "book", "01-first.md"), `[← 回总目录](../README.md)
# 1. 第一章

章节介绍。

### 1. 测试条目
<!-- 成本标签: 钱=0 -->
- 成本：不花钱。
- 收益：得到可验证的结果。
- 证据等级：A
- 来源：<https://example.com>
- 备注：<script>alert(1)</script>保留说明。
`)
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "tools.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	commit := "e2605d3e2242bd6216c9255192b8a8957a08c55a"
	result, err := Import(ctx, db, repository, commit)
	if err != nil {
		t.Fatal(err)
	}
	if result.ChapterCount != 1 || result.ItemCount != 1 || result.Existing {
		t.Fatalf("unexpected result: %+v", result)
	}
	var html string
	if err := db.SQL.QueryRowContext(ctx, "SELECT content_html FROM book_items").Scan(&html); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(html, "<script>") || !strings.Contains(html, "证据等级") {
		t.Fatalf("unexpected rendered HTML: %s", html)
	}
	var intro string
	if err := db.SQL.QueryRowContext(ctx, "SELECT intro_html FROM book_chapters").Scan(&intro); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(intro, "<h1") || strings.Contains(intro, "README.md") {
		t.Fatalf("unexpected chapter intro: %s", intro)
	}
	repeated, err := Import(ctx, db, repository, commit)
	if err != nil || !repeated.Existing {
		t.Fatalf("repeat import = %+v, %v", repeated, err)
	}
	var versions int
	if err := db.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM resource_versions").Scan(&versions); err != nil {
		t.Fatal(err)
	}
	if versions != 1 {
		t.Fatalf("versions = %d", versions)
	}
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
