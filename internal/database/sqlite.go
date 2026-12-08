package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

type DB struct {
	SQL     *sql.DB
	writeMu sync.Mutex
}

func Open(ctx context.Context, path string) (*DB, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("database path is required")
	}
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve database path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o700); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}

	query := url.Values{}
	query.Add("_pragma", "foreign_keys(1)")
	query.Add("_pragma", "busy_timeout(5000)")
	query.Add("_pragma", "journal_mode(WAL)")
	// 2026-12-09 性能批次：synchronous 由 FULL 降为 NORMAL。
	//
	// 实测本机单次 fsync 约 2.13 ms，而所有写操作都串行持 db.writeMu。
	// FULL 在 WAL 下每次提交都强制刷盘，意味着每次埋点、每次会话续期
	// 都要付一次完整 fsync 且排队。
	//
	// NORMAL 在 WAL 模式下的语义是：进程崩溃不丢已提交事务（靠 WAL 重放），
	// 只有「操作系统崩溃或断电」可能丢失最后若干个已提交事务。
	// 对埋点统计、会话续期、审计日志这类数据可以接受；
	// 资源、交付授权等关键数据本身已由业务层的显式事务与幂等约束保护。
	//
	// 若后续需要更强的持久性保证，改回 synchronous(FULL) 即可，
	// 代价是写延迟回到约 2 ms/次。
	query.Add("_pragma", "synchronous(NORMAL)")
	// 页缓存 8 MiB（默认约 2 MiB）。生产库 11 MiB，热数据基本可完全驻留。
	query.Add("_pragma", "cache_size(-8000)")
	// 只读页走 mmap，减少 read() 系统调用与页拷贝。
	// 上限 256 MiB 是大值，实际按库大小映射，不会预占内存。
	query.Add("_pragma", "mmap_size(268435456)")
	// 临时表与排序放内存，避免分析报表落盘。
	query.Add("_pragma", "temp_store(MEMORY)")
	dsn := "file:" + filepath.ToSlash(absolutePath) + "?" + query.Encode() + "&_txlock=immediate"

	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	sqlDB.SetMaxOpenConns(4)
	sqlDB.SetMaxIdleConns(4)
	sqlDB.SetConnMaxLifetime(0)
	if err := sqlDB.PingContext(ctx); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	if err := os.Chmod(absolutePath, 0o600); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("protect database file: %w", err)
	}
	return &DB{SQL: sqlDB}, nil
}

func (db *DB) Close() error {
	return db.SQL.Close()
}

func (db *DB) Migrate(ctx context.Context) error {
	db.writeMu.Lock()
	defer db.writeMu.Unlock()

	if _, err := db.SQL.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`); err != nil {
		return fmt.Errorf("create migration table: %w", err)
	}

	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, entry := range entries {
		version, err := migrationVersion(entry.Name())
		if err != nil {
			return err
		}
		var exists int
		if err := db.SQL.QueryRowContext(ctx, "SELECT 1 FROM schema_migrations WHERE version = ?", version).Scan(&exists); err != nil && err != sql.ErrNoRows {
			return fmt.Errorf("check migration %d: %w", version, err)
		}
		if exists == 1 {
			continue
		}
		contents, err := migrationFiles.ReadFile("migrations/" + entry.Name())
		if err != nil {
			return fmt.Errorf("read migration %s: %w", entry.Name(), err)
		}
		tx, err := db.SQL.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin migration %d: %w", version, err)
		}
		if _, err := tx.ExecContext(ctx, string(contents)); err != nil {
			tx.Rollback()
			return fmt.Errorf("apply migration %d: %w", version, err)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)", version, utcNow()); err != nil {
			tx.Rollback()
			return fmt.Errorf("record migration %d: %w", version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d: %w", version, err)
		}
	}
	return nil
}

func (db *DB) WithWriteTx(ctx context.Context, fn func(*sql.Tx) error) error {
	db.writeMu.Lock()
	defer db.writeMu.Unlock()
	tx, err := db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (db *DB) Ready(ctx context.Context) error {
	var result int
	if err := db.SQL.QueryRowContext(ctx, "SELECT 1").Scan(&result); err != nil {
		return err
	}
	var foreignKeys int
	if err := db.SQL.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		return err
	}
	if result != 1 || foreignKeys != 1 {
		return fmt.Errorf("sqlite readiness check failed")
	}
	return nil
}

func (db *DB) Backup(ctx context.Context, destination string) error {
	db.writeMu.Lock()
	defer db.writeMu.Unlock()
	absolutePath, err := filepath.Abs(destination)
	if err != nil {
		return fmt.Errorf("resolve backup path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o700); err != nil {
		return fmt.Errorf("create backup directory: %w", err)
	}
	if _, err := os.Stat(absolutePath); err == nil {
		return fmt.Errorf("backup destination already exists")
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("check backup destination: %w", err)
	}
	if _, err := db.SQL.ExecContext(ctx, "VACUUM INTO ?", absolutePath); err != nil {
		return fmt.Errorf("backup sqlite: %w", err)
	}
	if err := os.Chmod(absolutePath, 0o600); err != nil {
		return fmt.Errorf("protect backup file: %w", err)
	}
	return nil
}

func migrationVersion(name string) (int, error) {
	parts := strings.SplitN(name, "_", 2)
	if len(parts) != 2 || !strings.HasSuffix(name, ".sql") {
		return 0, fmt.Errorf("invalid migration filename %q", name)
	}
	version, err := strconv.Atoi(parts[0])
	if err != nil || version < 1 {
		return 0, fmt.Errorf("invalid migration version in %q", name)
	}
	return version, nil
}

func utcNow() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}
