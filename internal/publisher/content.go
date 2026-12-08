package publisher

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"tools.jackssybin.cn/tools/internal/resource"
)

type Book struct {
	Commit   string
	Chapters []Chapter
}

type Chapter struct {
	Slug      string
	Title     string
	Position  int
	IntroHTML template.HTML
	Items     []BookItem
}

type BookItem struct {
	Key         string
	Title       string
	ContentHTML template.HTML
	SearchText  string
}

type SearchEntry struct {
	Kind  string `json:"kind"`
	Title string `json:"title"`
	Text  string `json:"text"`
	URL   string `json:"url"`
}

func (p *Publisher) generate(directory string, snapshot resource.Snapshot, book *Book) (Manifest, error) {
	entries := make([]SearchEntry, 0)
	for _, item := range snapshot.Resources {
		entries = append(entries, SearchEntry{Kind: "资源", Title: item.Title, Text: item.Title + "\n" + item.Summary + "\n" + item.Detail, URL: "/resources/" + item.Slug + "/"})
		topic, ok, err := p.topicSearchEntry(item.Slug)
		if err != nil {
			return Manifest{}, err
		}
		if ok {
			entries = append(entries, topic)
		}
	}
	if book != nil {
		for _, chapter := range book.Chapters {
			for _, item := range chapter.Items {
				entries = append(entries, SearchEntry{
					Kind: "指南", Title: item.Title, Text: item.SearchText,
					URL: "/life/chapters/" + chapter.Slug + "/#" + item.Key,
				})
			}
		}
	}
	pages := map[string][]byte{}
	for name, render := range map[string]func() ([]byte, error){
		"index.html":           func() ([]byte, error) { return p.renderHome(snapshot) },
		"about.html":           p.renderAbout,
		"resources/index.html": func() ([]byte, error) { return p.renderResources(snapshot) },
		"topics/index.html":    func() ([]byte, error) { return p.renderTopics(snapshot) },
		"sitemap.xml":          func() ([]byte, error) { return p.renderSitemap(snapshot, book) },
	} {
		contents, err := render()
		if err != nil {
			return Manifest{}, err
		}
		pages[name] = contents
	}
	for _, item := range snapshot.Resources {
		detail, err := p.renderResource(item)
		if err != nil {
			return Manifest{}, err
		}
		pages["resources/"+item.Slug+"/index.html"] = detail
		download, err := p.renderDownload(item)
		if err != nil {
			return Manifest{}, err
		}
		pages["download/"+item.Slug+"/index.html"] = download
		if item.Slug == "life" {
			pages["life/download/index.html"] = download
		}
	}
	if book != nil {
		life, err := p.renderLife(snapshot, book)
		if err != nil {
			return Manifest{}, err
		}
		pages["life/index.html"] = life
		for _, chapter := range book.Chapters {
			contents, err := p.renderChapter(chapter)
			if err != nil {
				return Manifest{}, err
			}
			pages["life/chapters/"+chapter.Slug+"/index.html"] = contents
		}
	}
	searchJSON, err := json.Marshal(entries)
	if err != nil {
		return Manifest{}, err
	}
	pages["search-index.json"] = searchJSON
	pages["robots.txt"] = []byte("User-agent: *\nAllow: /\nDisallow: /search\nDisallow: /search.html\nDisallow: /search-index.json\nDisallow: /admin/\nSitemap: " + p.baseURL + "/sitemap.xml\n")
	for name, contents := range pages {
		if err := writeOutput(directory, name, contents); err != nil {
			return Manifest{}, err
		}
	}
	manifest := Manifest{GeneratedAt: snapshot.GeneratedAt, ResourceCount: len(snapshot.Resources), FileCount: len(pages)}
	if book != nil {
		manifest.ChapterCount = len(book.Chapters)
	}
	return manifest, nil
}

func (p *Publisher) hasTopic(slug string) bool {
	info, err := os.Stat(filepath.Join(p.assetsDir, "topics", slug, "index.html"))
	return err == nil && info.Mode().IsRegular()
}

func (p *Publisher) topicSearchEntry(slug string) (SearchEntry, bool, error) {
	if !p.hasTopic(slug) {
		return SearchEntry{}, false, nil
	}
	contents, err := os.ReadFile(filepath.Join(p.assetsDir, "topics", slug, "search.json"))
	if err != nil {
		return SearchEntry{}, false, fmt.Errorf("read topic search metadata for %s: %w", slug, err)
	}
	var entry SearchEntry
	if err := json.Unmarshal(contents, &entry); err != nil {
		return SearchEntry{}, false, fmt.Errorf("invalid topic search metadata for %s: %w", slug, err)
	}
	if strings.TrimSpace(entry.Title) == "" || strings.TrimSpace(entry.Text) == "" {
		return SearchEntry{}, false, fmt.Errorf("incomplete topic search metadata for %s", slug)
	}
	entry.Kind = "专题"
	entry.URL = "/topics/" + slug + "/"
	return entry, true, nil
}

func (p *Publisher) topicVersionDate(slug string) (string, error) {
	contents, err := os.ReadFile(filepath.Join(p.assetsDir, "topics", slug, "meta.json"))
	if err != nil {
		return "", fmt.Errorf("read topic version metadata for %s: %w", slug, err)
	}
	var metadata struct {
		VersionDate string `json:"versionDate"`
	}
	if err := json.Unmarshal(contents, &metadata); err != nil {
		return "", fmt.Errorf("invalid topic version metadata for %s: %w", slug, err)
	}
	if _, err := time.Parse(time.DateOnly, metadata.VersionDate); err != nil {
		return "", fmt.Errorf("invalid topic version date for %s: %w", slug, err)
	}
	return metadata.VersionDate, nil
}

func (p *Publisher) loadBook(ctx context.Context, snapshot resource.Snapshot) (*Book, error) {
	var life *resource.Resource
	for index := range snapshot.Resources {
		if snapshot.Resources[index].Slug == "life" {
			life = &snapshot.Resources[index]
			break
		}
	}
	if life == nil {
		return nil, nil
	}
	var importID int64
	var commit string
	err := p.db.SQL.QueryRowContext(ctx, `SELECT b.id, b.commit_hash FROM book_imports b
		JOIN resource_versions v ON v.id = b.resource_version_id
		JOIN resources r ON r.current_version_id = v.id
		WHERE r.id = ? AND r.status = 'published' AND b.status = 'ready'`, life.ID).Scan(&importID, &commit)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("published life resource has no ready book import")
	}
	if err != nil {
		return nil, err
	}
	book := &Book{Commit: commit, Chapters: make([]Chapter, 0)}
	rows, err := p.db.SQL.QueryContext(ctx, `SELECT id, slug, title, position, intro_html
		FROM book_chapters WHERE import_id = ? ORDER BY position`, importID)
	if err != nil {
		return nil, err
	}
	chapterIDs := make([]int64, 0)
	for rows.Next() {
		var id int64
		var chapter Chapter
		var intro string
		if err := rows.Scan(&id, &chapter.Slug, &chapter.Title, &chapter.Position, &intro); err != nil {
			rows.Close()
			return nil, err
		}
		chapter.IntroHTML = template.HTML(intro)
		chapter.Items = make([]BookItem, 0)
		chapterIDs = append(chapterIDs, id)
		book.Chapters = append(book.Chapters, chapter)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	for index, chapterID := range chapterIDs {
		items, err := p.db.SQL.QueryContext(ctx, `SELECT item_key, title, content_html, search_text
			FROM book_items WHERE chapter_id = ? ORDER BY position`, chapterID)
		if err != nil {
			return nil, err
		}
		for items.Next() {
			var item BookItem
			var contents string
			if err := items.Scan(&item.Key, &item.Title, &contents, &item.SearchText); err != nil {
				items.Close()
				return nil, err
			}
			item.ContentHTML = template.HTML(contents)
			book.Chapters[index].Items = append(book.Chapters[index].Items, item)
		}
		if err := items.Close(); err != nil {
			return nil, err
		}
	}
	return book, nil
}

func writeOutput(directory, name string, contents []byte) error {
	path := filepath.Join(directory, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, contents, 0o644)
}

func summarize(value string) string {
	value = strings.TrimSpace(value)
	if utf8.RuneCountInString(value) <= 180 {
		return value
	}
	runes := []rune(value)
	return string(runes[:180]) + "…"
}
