package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tools.jackssybin.cn/tools/internal/book"
	"tools.jackssybin.cn/tools/internal/database"
	"tools.jackssybin.cn/tools/internal/resource"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	repository := flag.String("repo", "", "path to the fixed HowToLiveBetter checkout")
	commit := flag.String("commit", "", "full expected upstream commit")
	assets := flag.String("assets", "", "optional directory containing downloaded release assets")
	flag.Parse()
	if *repository == "" {
		return fmt.Errorf("-repo is required")
	}
	databasePath := environmentOrDefault("TOOLS_DB_PATH", "var/data/tools.db")
	filesDir := environmentOrDefault("TOOLS_FILES_DIR", "var/storage/files")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	db, err := database.Open(ctx, databasePath)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		return err
	}
	result, err := book.Import(ctx, db, *repository, *commit)
	if err != nil {
		return err
	}
	if !result.Existing {
		store, err := resource.NewStore(db, filesDir, os.Getenv("TOOLS_CONFIG_ENCRYPTION_KEY"))
		if err != nil {
			return err
		}
		if _, err := store.AddFile(ctx, result.ResourceID, "高性价比人生指南 Markdown 合订本", "md",
			bytes.NewReader(result.Markdown), nil, "book-import"); err != nil {
			return err
		}
		if *assets != "" {
			if err := importAssets(ctx, store, result.ResourceID, *assets); err != nil {
				return err
			}
		}
	}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(encoded))
	return nil
}

func importAssets(ctx context.Context, store *resource.Store, resourceID int64, directory string) error {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		format := strings.TrimPrefix(strings.ToLower(filepath.Ext(entry.Name())), ".")
		file, err := os.Open(filepath.Join(directory, entry.Name()))
		if err != nil {
			return err
		}
		_, addErr := store.AddFile(ctx, resourceID, entry.Name(), format, file, nil, "book-import")
		closeErr := file.Close()
		if addErr != nil {
			return addErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func environmentOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
