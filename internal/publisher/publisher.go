package publisher

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"tools.jackssybin.cn/tools/internal/database"
	"tools.jackssybin.cn/tools/internal/resource"
)

type Publisher struct {
	store     *resource.Store
	db        *database.DB
	assetsDir string
	outputDir string
	baseURL   string
	hasQR     bool
	hasAvatar bool
	mu        sync.Mutex
	now       func() time.Time
}

type Manifest struct {
	GeneratedAt   time.Time `json:"generatedAt"`
	ResourceCount int       `json:"resourceCount"`
	ChapterCount  int       `json:"chapterCount"`
	FileCount     int       `json:"fileCount"`
}

func New(store *resource.Store, db *database.DB, assetsDir, outputDir, baseURL string) (*Publisher, error) {
	absoluteAssets, err := filepath.Abs(assetsDir)
	if err != nil {
		return nil, err
	}
	absoluteOutput, err := filepath.Abs(outputDir)
	if err != nil {
		return nil, err
	}
	if within(absoluteAssets, absoluteOutput) || within(absoluteOutput, absoluteAssets) {
		return nil, fmt.Errorf("asset and static output directories must be separate")
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, fmt.Errorf("public base URL must be an absolute origin")
	}
	info, err := os.Stat(absoluteAssets)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("asset directory must exist")
	}
	qrInfo, _ := os.Stat(filepath.Join(absoluteAssets, "assets", "wechat-qr.png"))
	avatarInfo, _ := os.Stat(filepath.Join(absoluteAssets, "assets", "wechat-avatar.png"))
	return &Publisher{
		store: store, db: db, assetsDir: absoluteAssets, outputDir: absoluteOutput,
		baseURL: strings.TrimRight(baseURL, "/"), hasQR: qrInfo != nil && qrInfo.Mode().IsRegular(),
		hasAvatar: avatarInfo != nil && avatarInfo.Mode().IsRegular(), now: time.Now,
	}, nil
}

func (p *Publisher) Publish(ctx context.Context, trigger string, resourceID *int64) (returnErr error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	started := p.now().UTC()
	jobID, err := p.startJob(ctx, trigger, resourceID, started)
	if err != nil {
		return err
	}
	defer func() {
		status := "succeeded"
		if returnErr != nil {
			status = "failed"
		}
		_ = p.finishJob(context.Background(), jobID, status, returnErr)
	}()
	snapshot, err := p.store.Snapshot(ctx)
	if err != nil {
		return err
	}
	book, err := p.loadBook(ctx, snapshot)
	if err != nil {
		return err
	}
	parent := filepath.Dir(p.outputDir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	temporary, err := os.MkdirTemp(parent, "."+filepath.Base(p.outputDir)+".tmp-")
	if err != nil {
		return err
	}
	if err := os.Chmod(temporary, 0o755); err != nil {
		os.RemoveAll(temporary)
		return err
	}
	keepTemporary := false
	defer func() {
		if !keepTemporary {
			_ = os.RemoveAll(temporary)
		}
	}()
	if err := copyAssets(p.assetsDir, temporary); err != nil {
		return err
	}
	manifest, err := p.generate(temporary, snapshot, book)
	if err != nil {
		return err
	}
	if err := p.validateOutput(temporary, snapshot); err != nil {
		return err
	}
	if err := p.recordManifest(ctx, jobID, manifest); err != nil {
		return err
	}
	backup, err := p.switchDirectory(temporary)
	if err != nil {
		return err
	}
	keepTemporary = true
	if backup != "" {
		_ = os.RemoveAll(backup)
	}
	return nil
}

func (p *Publisher) switchDirectory(temporary string) (string, error) {
	backup, err := p.switchSymlink(temporary)
	if err == nil {
		return backup, nil
	}
	if !errors.Is(err, errDirectorySwitch) {
		return "", err
	}
	backup = ""
	if _, err := os.Stat(p.outputDir); err == nil {
		backup = temporary + ".old"
		if err := os.Rename(p.outputDir, backup); err != nil {
			return "", err
		}
	} else if !os.IsNotExist(err) {
		return "", err
	}
	if err := os.Rename(temporary, p.outputDir); err != nil {
		if backup != "" {
			_ = os.Rename(backup, p.outputDir)
		}
		return "", err
	}
	return backup, nil
}

var errDirectorySwitch = errors.New("directory switch required")

func (p *Publisher) switchSymlink(temporary string) (string, error) {
	if runtime.GOOS == "windows" {
		return "", errDirectorySwitch
	}
	backup := ""
	info, err := os.Lstat(p.outputDir)
	if err == nil {
		if info.Mode()&os.ModeSymlink == 0 {
			return "", errDirectorySwitch
		}
		target, err := os.Readlink(p.outputDir)
		if err != nil {
			return "", err
		}
		if filepath.IsAbs(target) {
			backup = target
		} else {
			backup = filepath.Join(filepath.Dir(p.outputDir), target)
		}
	} else if !os.IsNotExist(err) {
		return "", err
	}
	link := temporary + ".link"
	if err := os.Symlink(temporary, link); err != nil {
		return "", err
	}
	if err := os.Rename(link, p.outputDir); err != nil {
		os.Remove(link)
		return "", err
	}
	return backup, nil
}

func (p *Publisher) startJob(ctx context.Context, trigger string, resourceID *int64, started time.Time) (int64, error) {
	var id int64
	err := p.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `INSERT INTO static_publish_jobs
			(resource_id, trigger_source, status, target_path, started_at, created_at)
			VALUES (?, ?, 'running', ?, ?, ?)`, resourceID, trigger, p.outputDir, started.Format(time.RFC3339Nano), started.Format(time.RFC3339Nano))
		if err != nil {
			return err
		}
		id, err = result.LastInsertId()
		return err
	})
	return id, err
}

func (p *Publisher) recordManifest(ctx context.Context, jobID int64, manifest Manifest) error {
	encoded, err := json.Marshal(manifest)
	if err != nil {
		return err
	}
	return p.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "UPDATE static_publish_jobs SET manifest_json = ? WHERE id = ?", encoded, jobID)
		return err
	})
}

func (p *Publisher) finishJob(ctx context.Context, jobID int64, status string, publishErr error) error {
	summary := ""
	if publishErr != nil {
		summary = publishErr.Error()
		if len(summary) > 1000 {
			summary = summary[:1000]
		}
	}
	finished := p.now().UTC().Format(time.RFC3339Nano)
	return p.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "UPDATE static_publish_jobs SET status = ?, error_summary = ?, finished_at = ? WHERE id = ?",
			status, summary, finished, jobID)
		return err
	})
}

func copyAssets(source, destination string) error {
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil || relative == "." {
			return err
		}
		target := filepath.Join(destination, relative)
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("symbolic links are not allowed in public assets: %s", relative)
		}
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		input, err := os.Open(path)
		if err != nil {
			return err
		}
		output, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err != nil {
			input.Close()
			return err
		}
		_, copyErr := io.Copy(output, input)
		closeErr := output.Close()
		inputCloseErr := input.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		return inputCloseErr
	})
}

func (p *Publisher) validateOutput(directory string, snapshot resource.Snapshot) error {
	for _, name := range []string{"index.html", "about.html", "llms.txt", "search-index.json", "sitemap.xml", "admin/index.html"} {
		info, err := os.Stat(filepath.Join(directory, filepath.FromSlash(name)))
		if err != nil || info.IsDir() || info.Size() == 0 {
			return fmt.Errorf("static output validation failed for %s", name)
		}
	}
	contents, err := os.ReadFile(filepath.Join(directory, "search-index.json"))
	if err != nil {
		return err
	}
	var entries []SearchEntry
	if err := json.Unmarshal(contents, &entries); err != nil {
		return fmt.Errorf("invalid search index: %w", err)
	}
	llms, err := os.ReadFile(filepath.Join(directory, "llms.txt"))
	if err != nil {
		return err
	}
	for _, item := range snapshot.Resources {
		if !p.hasTopic(item.Slug) {
			continue
		}
		canonical := p.baseURL + "/topics/" + item.Slug + "/"
		if !strings.Contains(string(llms), "]("+canonical+")") {
			return fmt.Errorf("llms.txt is missing topic %s", item.Slug)
		}
	}
	return nil
}

func within(parent, child string) bool {
	relative, err := filepath.Rel(parent, child)
	return err == nil && (relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))))
}
