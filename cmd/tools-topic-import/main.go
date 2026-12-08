package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"tools.jackssybin.cn/tools/internal/database"
	"tools.jackssybin.cn/tools/internal/resource"
)

type topic struct {
	Slug           string `json:"slug"`
	Type           string `json:"type"`
	Title          string `json:"title"`
	Keyword        string `json:"keyword"`
	CategoryName   string `json:"categoryName"`
	CategorySlug   string `json:"categorySlug"`
	Summary        string `json:"summary"`
	Detail         string `json:"detail"`
	SEOTitle       string `json:"seoTitle"`
	SEODescription string `json:"seoDescription"`
	SourceName     string `json:"sourceName"`
	SourceURL      string `json:"sourceUrl"`
	LicenseName    string `json:"licenseName"`
	LicenseURL     string `json:"licenseUrl"`
	ChangeNote     string `json:"changeNote"`
	UpstreamCommit string `json:"upstreamCommit"`
	VersionLabel   string `json:"versionLabel"`
	Featured       bool   `json:"featured"`
}

type importResult struct {
	Slug       string   `json:"slug"`
	ResourceID int64    `json:"resourceId"`
	Version    string   `json:"version"`
	Status     string   `json:"status"`
	Files      []string `json:"files"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	manifestPath := flag.String("manifest", "content/topics/manifest.json", "topic manifest path")
	pdfDirectory := flag.String("pdf-dir", "output/pdf", "generated PDF directory")
	publish := flag.Bool("publish", false, "mark imported topics as published")
	flag.Parse()
	contents, err := os.ReadFile(*manifestPath)
	if err != nil {
		return err
	}
	var topics []topic
	if err := json.Unmarshal(contents, &topics); err != nil {
		return fmt.Errorf("decode topic manifest: %w", err)
	}
	if len(topics) == 0 {
		return fmt.Errorf("topic manifest is empty")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	db, err := database.Open(ctx, environmentOrDefault("TOOLS_DB_PATH", "var/data/tools.db"))
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		return err
	}
	store, err := resource.NewStore(db, environmentOrDefault("TOOLS_FILES_DIR", "var/storage/files"), "")
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	for _, item := range topics {
		result, err := importTopic(ctx, store, item, *manifestPath, *pdfDirectory, *publish)
		if err != nil {
			return fmt.Errorf("import %s: %w", item.Slug, err)
		}
		if err := encoder.Encode(result); err != nil {
			return err
		}
	}
	return nil
}

func importTopic(ctx context.Context, store *resource.Store, item topic, manifestPath, pdfDirectory string, publish bool) (importResult, error) {
	categoryID, err := ensureCategory(ctx, store, item.CategoryName, item.CategorySlug)
	if err != nil {
		return importResult{}, err
	}
	versionLabel := item.VersionLabel
	current, err := store.GetBySlug(ctx, item.Slug)
	if errors.Is(err, resource.ErrNotFound) {
		if versionLabel == "" {
			versionLabel = "2026.10.31"
		}
		current, err = store.Create(ctx, topicInput(item, categoryID, versionLabel), nil, "topic-import-"+item.Slug)
	}
	if err != nil {
		return importResult{}, err
	}
	if versionLabel != "" {
		if current.CurrentVersion == nil {
			return importResult{}, fmt.Errorf("resource %s has no current version", item.Slug)
		}
		if current.CurrentVersion.Label != versionLabel {
			current, err = store.CreateVersion(ctx, current.ID, topicInput(item, categoryID, versionLabel), nil, "topic-import-"+item.Slug)
			if err != nil {
				return importResult{}, err
			}
		}
	}
	existing := make(map[string]string)
	if current.CurrentVersion != nil {
		for _, file := range current.CurrentVersion.Files {
			existing[file.Format] = file.SHA256
		}
	}
	contentDirectory := filepath.Dir(manifestPath)
	files := []struct {
		format string
		path   string
	}{
		{format: "md", path: filepath.Join(contentDirectory, item.Slug, "index.md")},
		{format: "pdf", path: filepath.Join(pdfDirectory, item.Slug+".pdf")},
	}
	imported := make([]string, 0, len(files))
	for _, file := range files {
		expected, err := fileSHA256(file.path)
		if err != nil {
			return importResult{}, err
		}
		if previous, ok := existing[file.format]; ok {
			if previous != expected {
				return importResult{}, fmt.Errorf("%s already exists with a different checksum; create a reviewed version instead", file.format)
			}
			imported = append(imported, file.format+":unchanged")
			continue
		}
		input, err := os.Open(file.path)
		if err != nil {
			return importResult{}, err
		}
		_, addErr := store.AddFile(ctx, current.ID, current.Title+"."+file.format, file.format, input, nil, "topic-import-"+item.Slug)
		closeErr := input.Close()
		if addErr != nil {
			return importResult{}, addErr
		}
		if closeErr != nil {
			return importResult{}, closeErr
		}
		imported = append(imported, file.format+":added")
	}
	if publish && current.Status != "published" {
		if err := store.SetStatus(ctx, current.ID, "published", nil, "topic-import-"+item.Slug); err != nil {
			return importResult{}, err
		}
		current.Status = "published"
	}
	currentVersionLabel := ""
	if current.CurrentVersion != nil {
		currentVersionLabel = current.CurrentVersion.Label
	}
	return importResult{Slug: item.Slug, ResourceID: current.ID, Version: currentVersionLabel, Status: current.Status, Files: imported}, nil
}

func topicInput(item topic, categoryID int64, versionLabel string) resource.Input {
	return resource.Input{
		Slug: item.Slug, Type: item.Type, Title: item.Title, Summary: item.Summary, Detail: item.Detail,
		CoverURL: "/assets/topics/" + item.Slug + "-cover.svg", DownloadPolicy: "wechat", Keyword: item.Keyword,
		SEOTitle: item.SEOTitle, SEODescription: item.SEODescription, SourceName: item.SourceName,
		SourceURL: item.SourceURL, LicenseName: item.LicenseName, LicenseURL: item.LicenseURL,
		ChangeNote: item.ChangeNote, Featured: item.Featured, VersionLabel: versionLabel,
		UpstreamCommit: item.UpstreamCommit, CategoryIDs: []int64{categoryID},
	}
}

func ensureCategory(ctx context.Context, store *resource.Store, name, slug string) (int64, error) {
	categories, err := store.ListCategories(ctx)
	if err != nil {
		return 0, err
	}
	for _, category := range categories {
		if category.Slug == slug {
			return category.ID, nil
		}
	}
	category, err := store.CreateCategory(ctx, name, slug)
	return category.ID, err
}

func fileSHA256(path string) (string, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(contents)
	return hex.EncodeToString(digest[:]), nil
}

func environmentOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
