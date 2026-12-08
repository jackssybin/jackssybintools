package database

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func TestDriverInMemory(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateIsRepeatableAndReady(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, filepath.Join(t.TempDir(), "tools.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		t.Fatalf("first migration: %v", err)
	}
	if err := db.Migrate(ctx); err != nil {
		t.Fatalf("repeat migration: %v", err)
	}
	if err := db.Ready(ctx); err != nil {
		t.Fatalf("readiness: %v", err)
	}
	var journalMode string
	if err := db.SQL.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journalMode); err != nil {
		t.Fatal(err)
	}
	if journalMode != "wal" {
		t.Fatalf("journal_mode = %q, want wal", journalMode)
	}
	var serviceReply string
	if err := db.SQL.QueryRowContext(ctx, "SELECT reply_text FROM wechat_reply_rules WHERE keyword = '合作' AND status = 'active'").Scan(&serviceReply); err != nil {
		t.Fatal(err)
	}
	if serviceReply == "" {
		t.Fatal("service keyword reply is empty")
	}
}

func TestBackupCanBeOpened(t *testing.T) {
	ctx := context.Background()
	directory := t.TempDir()
	db, err := Open(ctx, filepath.Join(directory, "tools.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	backupPath := filepath.Join(directory, "backup.db")
	if err := db.Backup(ctx, backupPath); err != nil {
		t.Fatalf("backup: %v", err)
	}
	backup, err := Open(ctx, backupPath)
	if err != nil {
		t.Fatal(err)
	}
	defer backup.Close()
	var migrations int
	if err := backup.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations").Scan(&migrations); err != nil {
		t.Fatal(err)
	}
	var sourceMigrations int
	if err := db.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations").Scan(&sourceMigrations); err != nil {
		t.Fatal(err)
	}
	if migrations != sourceMigrations {
		t.Fatalf("backup migration count = %d, want %d", migrations, sourceMigrations)
	}
	var integrity string
	if err := backup.SQL.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&integrity); err != nil {
		t.Fatal(err)
	}
	if integrity != "ok" {
		t.Fatalf("integrity_check = %q", integrity)
	}
}
