package book

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"tools.jackssybin.cn/tools/internal/database"
)

const RepositoryURL = "https://github.com/eternity4719/HowToLiveBetter"

type Result struct {
	ResourceID   int64  `json:"resourceId"`
	VersionID    int64  `json:"versionId"`
	ImportID     int64  `json:"importId"`
	Commit       string `json:"commit"`
	ChapterCount int    `json:"chapterCount"`
	ItemCount    int    `json:"itemCount"`
	Existing     bool   `json:"existing"`
	Markdown     []byte `json:"-"`
}

type chapter struct {
	Slug      string
	Title     string
	Path      string
	IntroMD   string
	IntroHTML string
	Items     []item
}

type item struct {
	Key      string
	Title    string
	Position int
	Cost     string
	Benefit  string
	Evidence string
	Notes    string
	Source   string
	RawMD    string
	HTML     string
	Search   string
}

type prepared struct {
	commit    string
	license   string
	chapters  []chapter
	combined  []byte
	itemCount int
}

func Import(ctx context.Context, db *database.DB, repositoryDir, expectedCommit string) (Result, error) {
	content, err := prepare(ctx, repositoryDir, expectedCommit)
	if err != nil {
		return Result{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	var result Result
	err = db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var existingID, resourceID, versionID int64
		err := tx.QueryRowContext(ctx, `SELECT b.id, r.id, r.current_version_id FROM book_imports b
			JOIN resource_versions v ON v.id = b.resource_version_id
			JOIN resources r ON r.id = v.resource_id
			WHERE r.slug = 'life' AND b.commit_hash = ?`, content.commit).Scan(&existingID, &resourceID, &versionID)
		if err == nil {
			result = Result{ResourceID: resourceID, VersionID: versionID, ImportID: existingID, Commit: content.commit,
				ChapterCount: len(content.chapters), ItemCount: content.itemCount, Existing: true}
			return nil
		}
		if err != sql.ErrNoRows {
			return err
		}
		categoryID, err := ensureLifeCategory(ctx, tx, now)
		if err != nil {
			return err
		}
		resourceID, err = ensureLifeResource(ctx, tx, content.commit, now)
		if err != nil {
			return err
		}
		label := "upstream-" + content.commit[:12]
		versionResult, err := tx.ExecContext(ctx, `INSERT INTO resource_versions
			(resource_id, version_label, upstream_commit, change_note, created_at) VALUES (?, ?, ?, ?, ?)`,
			resourceID, label, content.commit, "仅进行 Markdown/HTML 格式转换，未改写正文", now)
		if err != nil {
			return err
		}
		versionID, err = versionResult.LastInsertId()
		if err != nil {
			return err
		}
		importResult, err := tx.ExecContext(ctx, `INSERT INTO book_imports
			(resource_version_id, repository_url, commit_hash, license_snapshot, synced_at, status, error_summary)
			VALUES (?, ?, ?, ?, ?, 'ready', '')`, versionID, RepositoryURL, content.commit, content.license, now)
		if err != nil {
			return err
		}
		importID, err := importResult.LastInsertId()
		if err != nil {
			return err
		}
		for chapterIndex, chapter := range content.chapters {
			chapterResult, err := tx.ExecContext(ctx, `INSERT INTO book_chapters
				(import_id, slug, title, position, source_path, intro_markdown, intro_html)
				VALUES (?, ?, ?, ?, ?, ?, ?)`, importID, chapter.Slug, chapter.Title, chapterIndex+1, chapter.Path, chapter.IntroMD, chapter.IntroHTML)
			if err != nil {
				return err
			}
			chapterID, err := chapterResult.LastInsertId()
			if err != nil {
				return err
			}
			for _, item := range chapter.Items {
				if _, err := tx.ExecContext(ctx, `INSERT INTO book_items (
					chapter_id, item_key, title, position, cost_text, benefit_text, evidence_level,
					notes_text, source_text, raw_markdown, content_html, search_text
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, chapterID, item.Key, item.Title, item.Position,
					item.Cost, item.Benefit, item.Evidence, item.Notes, item.Source, item.RawMD, item.HTML, item.Search); err != nil {
					return err
				}
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE resources SET current_version_id = ?, source_name = ?,
			source_url = ?, license_name = 'CC BY 4.0', license_url = 'https://creativecommons.org/licenses/by/4.0/',
			change_note = '仅进行 Markdown/HTML 格式转换，未改写正文', updated_at = ? WHERE id = ?`,
			versionID, "eternity4719 / HowToLiveBetter", RepositoryURL, now, resourceID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO resource_categories(resource_id, category_id) VALUES (?, ?)", resourceID, categoryID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO admin_audit_logs
			(admin_user_id, action, object_type, object_id, summary_json, request_id, created_at)
			VALUES (NULL, 'book.imported', 'resource', ?, ?, 'book-import', ?)`, fmt.Sprintf("%d", resourceID),
			fmt.Sprintf(`{"commit":%q,"chapters":%d,"items":%d}`, content.commit, len(content.chapters), content.itemCount), now); err != nil {
			return err
		}
		result = Result{ResourceID: resourceID, VersionID: versionID, ImportID: importID, Commit: content.commit,
			ChapterCount: len(content.chapters), ItemCount: content.itemCount, Markdown: content.combined}
		return nil
	})
	return result, err
}

func prepare(ctx context.Context, repositoryDir, expectedCommit string) (prepared, error) {
	if len(expectedCommit) != 40 {
		return prepared{}, fmt.Errorf("a full 40-character upstream commit is required")
	}
	actualCommit, err := gitCommit(ctx, repositoryDir)
	if err != nil {
		return prepared{}, err
	}
	if actualCommit != "" && actualCommit != expectedCommit {
		return prepared{}, fmt.Errorf("repository commit %s does not match expected %s", actualCommit, expectedCommit)
	}
	licenseBytes, err := os.ReadFile(filepath.Join(repositoryDir, "LICENSE"))
	if err != nil || !strings.Contains(string(licenseBytes), "Attribution 4.0 International") {
		return prepared{}, fmt.Errorf("CC BY 4.0 LICENSE verification failed")
	}
	codeLicense, err := os.ReadFile(filepath.Join(repositoryDir, "LICENSE-CODE"))
	if err != nil || !strings.Contains(string(codeLicense), "MIT License") {
		return prepared{}, fmt.Errorf("MIT LICENSE-CODE verification failed")
	}
	readmeBytes, err := os.ReadFile(filepath.Join(repositoryDir, "README.md"))
	if err != nil {
		return prepared{}, err
	}
	readme := normalizeMarkdown(string(readmeBytes))
	bookFiles, err := discoverBookFiles(readme)
	if err != nil {
		return prepared{}, err
	}
	markdown := goldmark.New(goldmark.WithExtensions(extension.GFM))
	preparedBook := prepared{commit: expectedCommit, license: string(licenseBytes), chapters: make([]chapter, 0, len(bookFiles))}
	var combined bytes.Buffer
	combined.WriteString("# 高性价比人生指南\n\n")
	combined.WriteString("来源：" + RepositoryURL + "\n\n固定版本：" + expectedCommit + "\n\n许可：CC BY 4.0\n\n")
	for _, relativePath := range bookFiles {
		contents, err := os.ReadFile(filepath.Join(repositoryDir, filepath.FromSlash(relativePath)))
		if err != nil {
			return prepared{}, err
		}
		parsed, err := parseChapter(relativePath, normalizeMarkdown(string(contents)), markdown)
		if err != nil {
			return prepared{}, err
		}
		preparedBook.chapters = append(preparedBook.chapters, parsed)
		preparedBook.itemCount += len(parsed.Items)
		combined.WriteString("## " + parsed.Title + "\n\n")
		combined.WriteString(parsed.IntroMD)
		for _, entry := range parsed.Items {
			combined.WriteString("\n")
			combined.WriteString(entry.RawMD)
			combined.WriteString("\n")
		}
		combined.WriteString("\n---\n\n")
	}
	preparedBook.combined = combined.Bytes()
	return preparedBook, nil
}

func discoverBookFiles(readme string) ([]string, error) {
	start := strings.Index(readme, "## 目录")
	end := strings.Index(readme, "## 正文")
	if start < 0 || end <= start {
		return nil, fmt.Errorf("README book directory was not found")
	}
	pattern := regexp.MustCompile(`\]\((book/[^)#]+\.md)\)`)
	matches := pattern.FindAllStringSubmatch(readme[start:end], -1)
	seen := make(map[string]bool)
	files := make([]string, 0, len(matches))
	for _, match := range matches {
		if !seen[match[1]] {
			seen[match[1]] = true
			files = append(files, match[1])
		}
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("README contains no book chapters")
	}
	return files, nil
}

func parseChapter(path, contents string, markdown goldmark.Markdown) (chapter, error) {
	contents = strings.TrimPrefix(contents, "[← 回总目录](../README.md)\n")
	titlePattern := regexp.MustCompile(`(?m)^#\s+(.+)$`)
	titleMatch := titlePattern.FindStringSubmatch(contents)
	if len(titleMatch) != 2 {
		return chapter{}, fmt.Errorf("chapter title missing in %s", path)
	}
	slug := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	result := chapter{Slug: slug, Title: strings.TrimSpace(titleMatch[1]), Path: path}
	itemPattern := regexp.MustCompile(`(?m)^###\s+(\d+)\.\s+(.+)$`)
	matches := itemPattern.FindAllStringSubmatchIndex(contents, -1)
	if len(matches) == 0 {
		return chapter{}, fmt.Errorf("chapter %s contains no items", path)
	}
	introSource := strings.Replace(contents[:matches[0][0]], titleMatch[0], "", 1)
	result.IntroMD = strings.TrimSpace(introSource) + "\n"
	result.IntroHTML = render(markdown, result.IntroMD)
	for index, match := range matches {
		end := len(contents)
		if index+1 < len(matches) {
			end = matches[index+1][0]
		}
		raw := strings.TrimSpace(contents[match[0]:end]) + "\n"
		position, _ := strconv.Atoi(contents[match[2]:match[3]])
		title := strings.TrimSpace(contents[match[4]:match[5]])
		entry := item{
			Key: fmt.Sprintf("%s-%02d", slug, position), Title: title, Position: position,
			Cost: field(raw, "成本"), Benefit: field(raw, "收益"), Evidence: field(raw, "证据等级"),
			Notes: field(raw, "备注"), Source: field(raw, "来源"), RawMD: raw,
			HTML: render(markdown, raw), Search: title + "\n" + raw,
		}
		result.Items = append(result.Items, entry)
	}
	return result, nil
}

func field(contents, name string) string {
	pattern := regexp.MustCompile(`(?m)^- ` + regexp.QuoteMeta(name) + `：(.*)$`)
	match := pattern.FindStringSubmatch(contents)
	if len(match) == 2 {
		return strings.TrimSpace(match[1])
	}
	return ""
}

func render(markdown goldmark.Markdown, source string) string {
	var output bytes.Buffer
	if err := markdown.Convert([]byte(source), &output); err != nil {
		return ""
	}
	return output.String()
}

func normalizeMarkdown(value string) string {
	return strings.ReplaceAll(strings.TrimPrefix(value, "\ufeff"), "\r\n", "\n")
}

func gitCommit(ctx context.Context, repositoryDir string) (string, error) {
	if _, err := os.Stat(filepath.Join(repositoryDir, ".git")); os.IsNotExist(err) {
		return "", nil
	}
	command := exec.CommandContext(ctx, "git", "-C", repositoryDir, "rev-parse", "HEAD")
	output, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("resolve upstream commit: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

func ensureLifeCategory(ctx context.Context, tx *sql.Tx, now string) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, "SELECT id FROM categories WHERE slug = 'life-guide'").Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	result, err := tx.ExecContext(ctx, "INSERT INTO categories(name, slug, sort_order, status, created_at) VALUES ('生活指南', 'life-guide', 10, 'active', ?)", now)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func ensureLifeResource(ctx context.Context, tx *sql.Tx, commit, now string) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, "SELECT id FROM resources WHERE slug = 'life'").Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO resources (
		slug, resource_type, title, summary, detail, cover_url, status, download_policy,
		resource_keyword, seo_title, seo_description, source_name, source_url, license_name,
		license_url, change_note, featured, created_at, updated_at
	) VALUES ('life', 'book', '高性价比人生指南', '用成本、收益和证据等级整理普通人的生活决策。',
		'源自 HowToLiveBetter 的公开生活决策清单，保留原始出处、成本收益和证据等级。',
		'/assets/life-cover.svg', 'draft', 'wechat', '生活', '高性价比人生指南｜日拱资料馆',
		'在线阅读高性价比人生指南，按章节和条目查找生活决策依据。',
		'eternity4719 / HowToLiveBetter', ?, 'CC BY 4.0', 'https://creativecommons.org/licenses/by/4.0/',
		'仅进行 Markdown/HTML 格式转换，未改写正文', 1, ?, ?)`, RepositoryURL, now, now)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}
