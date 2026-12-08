package resource

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"tools.jackssybin.cn/tools/internal/database"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

type Store struct {
	db       *database.DB
	filesDir string
	cipher   *secretCipher
	now      func() time.Time
}

func NewStore(db *database.DB, filesDir, encryptionSecret string) (*Store, error) {
	var cipher *secretCipher
	var err error
	if encryptionSecret != "" {
		cipher, err = newSecretCipher(encryptionSecret)
		if err != nil {
			return nil, err
		}
	}
	return &Store{db: db, filesDir: filesDir, cipher: cipher, now: time.Now}, nil
}

func (s *Store) Create(ctx context.Context, input Input, userID *int64, requestID string) (Resource, error) {
	input, err := normalizeInput(input)
	if err != nil {
		return Resource{}, err
	}
	var id int64
	now := s.timestamp()
	err = s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		if err := checkKeywordRules(ctx, tx, input.Keyword); err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, `INSERT INTO resources (
			slug, resource_type, title, summary, detail, cover_url, status, download_policy,
			resource_keyword, seo_title, seo_description, source_name, source_url, license_name,
			license_url, change_note, featured, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, 'draft', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			input.Slug, input.Type, input.Title, input.Summary, input.Detail, input.CoverURL,
			input.DownloadPolicy, input.Keyword, input.SEOTitle, input.SEODescription,
			input.SourceName, input.SourceURL, input.LicenseName, input.LicenseURL,
			input.ChangeNote, boolInt(input.Featured), now, now)
		if err != nil {
			return fmt.Errorf("create resource: %w", err)
		}
		id, err = result.LastInsertId()
		if err != nil {
			return err
		}
		versionResult, err := tx.ExecContext(ctx, `INSERT INTO resource_versions
			(resource_id, version_label, upstream_commit, change_note, created_at) VALUES (?, ?, ?, ?, ?)`,
			id, input.VersionLabel, input.UpstreamCommit, input.ChangeNote, now)
		if err != nil {
			return err
		}
		versionID, err := versionResult.LastInsertId()
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE resources SET current_version_id = ? WHERE id = ?", versionID, id); err != nil {
			return err
		}
		if err := replaceTaxonomy(ctx, tx, id, input.CategoryIDs, input.TagIDs); err != nil {
			return err
		}
		return insertResourceAudit(ctx, tx, userID, "resource.created", id, map[string]any{"slug": input.Slug}, requestID, now)
	})
	if err != nil {
		return Resource{}, err
	}
	return s.Get(ctx, id)
}

func (s *Store) Update(ctx context.Context, id int64, input Input, userID *int64, requestID string) (Resource, error) {
	input, err := normalizeInput(input)
	if err != nil {
		return Resource{}, err
	}
	now := s.timestamp()
	err = s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var previousKeyword string
		if err := tx.QueryRowContext(ctx, "SELECT resource_keyword FROM resources WHERE id = ?", id).Scan(&previousKeyword); err != nil {
			if err == sql.ErrNoRows {
				return ErrNotFound
			}
			return err
		}
		if err := checkKeywordRules(ctx, tx, input.Keyword); err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, `UPDATE resources SET
			slug = ?, resource_type = ?, title = ?, summary = ?, detail = ?, cover_url = ?,
			download_policy = ?, resource_keyword = ?, seo_title = ?, seo_description = ?,
			source_name = ?, source_url = ?, license_name = ?, license_url = ?, change_note = ?,
			featured = ?, updated_at = ? WHERE id = ?`,
			input.Slug, input.Type, input.Title, input.Summary, input.Detail, input.CoverURL,
			input.DownloadPolicy, input.Keyword, input.SEOTitle, input.SEODescription,
			input.SourceName, input.SourceURL, input.LicenseName, input.LicenseURL,
			input.ChangeNote, boolInt(input.Featured), now, id)
		if err != nil {
			return err
		}
		if affected, err := result.RowsAffected(); err != nil || affected == 0 {
			return ErrNotFound
		}
		if _, err := tx.ExecContext(ctx, `UPDATE resource_versions SET version_label = ?, upstream_commit = ?, change_note = ?
			WHERE id = (SELECT current_version_id FROM resources WHERE id = ?)`, input.VersionLabel, input.UpstreamCommit, input.ChangeNote, id); err != nil {
			return err
		}
		if err := replaceTaxonomy(ctx, tx, id, input.CategoryIDs, input.TagIDs); err != nil {
			return err
		}
		if !strings.EqualFold(previousKeyword, input.Keyword) {
			if _, err := tx.ExecContext(ctx, `INSERT INTO wechat_reply_rules(keyword, rule_type, reply_text, status, created_at, updated_at)
				VALUES (?, 'renamed', '该资料口令已变更，请回到最新资源页查看新口令，本站不会按旧口令继续交付。', 'active', ?, ?)
				ON CONFLICT(keyword) DO UPDATE SET rule_type = 'renamed', reply_text = excluded.reply_text, status = 'active', updated_at = excluded.updated_at`,
				previousKeyword, now, now); err != nil {
				return err
			}
		}
		return insertResourceAudit(ctx, tx, userID, "resource.updated", id, map[string]any{"slug": input.Slug}, requestID, now)
	})
	if err != nil {
		return Resource{}, err
	}
	return s.Get(ctx, id)
}

func (s *Store) CreateVersion(ctx context.Context, id int64, input Input, userID *int64, requestID string) (Resource, error) {
	input, err := normalizeInput(input)
	if err != nil {
		return Resource{}, err
	}
	now := s.timestamp()
	err = s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var previousKeyword, currentVersionLabel string
		if err := tx.QueryRowContext(ctx, `SELECT r.resource_keyword, v.version_label
			FROM resources r JOIN resource_versions v ON v.id = r.current_version_id
			WHERE r.id = ?`, id).Scan(&previousKeyword, &currentVersionLabel); err != nil {
			if err == sql.ErrNoRows {
				return ErrNotFound
			}
			return err
		}
		if input.VersionLabel == currentVersionLabel {
			return fmt.Errorf("resource version %q is already current", input.VersionLabel)
		}
		if err := checkKeywordRules(ctx, tx, input.Keyword); err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, `UPDATE resources SET
			slug = ?, resource_type = ?, title = ?, summary = ?, detail = ?, cover_url = ?,
			download_policy = ?, resource_keyword = ?, seo_title = ?, seo_description = ?,
			source_name = ?, source_url = ?, license_name = ?, license_url = ?, change_note = ?,
			featured = ?, updated_at = ? WHERE id = ?`,
			input.Slug, input.Type, input.Title, input.Summary, input.Detail, input.CoverURL,
			input.DownloadPolicy, input.Keyword, input.SEOTitle, input.SEODescription,
			input.SourceName, input.SourceURL, input.LicenseName, input.LicenseURL,
			input.ChangeNote, boolInt(input.Featured), now, id)
		if err != nil {
			return err
		}
		if affected, err := result.RowsAffected(); err != nil || affected == 0 {
			return ErrNotFound
		}
		versionResult, err := tx.ExecContext(ctx, `INSERT INTO resource_versions
			(resource_id, version_label, upstream_commit, change_note, created_at) VALUES (?, ?, ?, ?, ?)`,
			id, input.VersionLabel, input.UpstreamCommit, input.ChangeNote, now)
		if err != nil {
			return fmt.Errorf("create resource version %q: %w", input.VersionLabel, err)
		}
		versionID, err := versionResult.LastInsertId()
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE resources SET current_version_id = ? WHERE id = ?", versionID, id); err != nil {
			return err
		}
		if err := replaceTaxonomy(ctx, tx, id, input.CategoryIDs, input.TagIDs); err != nil {
			return err
		}
		if !strings.EqualFold(previousKeyword, input.Keyword) {
			if _, err := tx.ExecContext(ctx, `INSERT INTO wechat_reply_rules(keyword, rule_type, reply_text, status, created_at, updated_at)
				VALUES (?, 'renamed', '该资料口令已变更，请回到最新资源页查看新口令，本站不会按旧口令继续交付。', 'active', ?, ?)
				ON CONFLICT(keyword) DO UPDATE SET rule_type = 'renamed', reply_text = excluded.reply_text, status = 'active', updated_at = excluded.updated_at`,
				previousKeyword, now, now); err != nil {
				return err
			}
		}
		return insertResourceAudit(ctx, tx, userID, "resource.version_created", id, map[string]any{
			"slug": input.Slug, "versionLabel": input.VersionLabel, "previousVersionLabel": currentVersionLabel,
		}, requestID, now)
	})
	if err != nil {
		return Resource{}, err
	}
	return s.Get(ctx, id)
}

func (s *Store) Get(ctx context.Context, id int64) (Resource, error) {
	row := s.db.SQL.QueryRowContext(ctx, resourceSelect+" WHERE id = ?", id)
	resource, err := scanResource(row)
	if err == sql.ErrNoRows {
		return Resource{}, ErrNotFound
	}
	if err != nil {
		return Resource{}, err
	}
	if err := s.loadAssociations(ctx, &resource); err != nil {
		return Resource{}, err
	}
	if resource.CurrentVersionID != nil {
		version, err := s.loadVersion(ctx, *resource.CurrentVersionID)
		if err != nil {
			return Resource{}, err
		}
		resource.CurrentVersion = &version
	}
	return resource, nil
}

func (s *Store) GetBySlug(ctx context.Context, slug string) (Resource, error) {
	row := s.db.SQL.QueryRowContext(ctx, resourceSelect+" WHERE slug = ? COLLATE NOCASE", slug)
	item, err := scanResource(row)
	if err == sql.ErrNoRows {
		return Resource{}, ErrNotFound
	}
	if err != nil {
		return Resource{}, err
	}
	return s.Get(ctx, item.ID)
}

func (s *Store) List(ctx context.Context) ([]Resource, error) {
	return s.listWhere(ctx, "", nil)
}

func (s *Store) Snapshot(ctx context.Context) (Snapshot, error) {
	items, err := s.listWhere(ctx, " WHERE status = 'published' ORDER BY featured DESC, published_at DESC, id DESC", nil)
	if err != nil {
		return Snapshot{}, err
	}
	for index := range items {
		full, err := s.Get(ctx, items[index].ID)
		if err != nil {
			return Snapshot{}, err
		}
		items[index] = full
	}
	categories, err := s.ListCategories(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{Resources: items, Categories: categories, GeneratedAt: s.now().UTC()}, nil
}

func (s *Store) listWhere(ctx context.Context, suffix string, _ any) ([]Resource, error) {
	rows, err := s.db.SQL.QueryContext(ctx, resourceSelect+suffix)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Resource, 0)
	for rows.Next() {
		item, err := scanResource(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) ValidateForPublish(ctx context.Context, id int64) error {
	item, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	missing := make([]string, 0)
	for field, valid := range map[string]bool{
		"title": item.Title != "", "detail": item.Detail != "", "cover": item.CoverURL != "",
		"source": item.SourceName != "" && item.SourceURL != "", "license": item.LicenseName != "" && item.LicenseURL != "",
		"category": len(item.CategoryIDs) > 0, "currentVersion": item.CurrentVersion != nil,
	} {
		if !valid {
			missing = append(missing, field)
		}
	}
	if item.DownloadPolicy == "paused" {
		missing = append(missing, "downloadPolicyPaused")
	}
	if item.CurrentVersion != nil && len(item.CurrentVersion.Files) == 0 && item.CurrentVersion.CloudDrive == nil {
		missing = append(missing, "delivery")
	}
	if len(missing) > 0 {
		return fmt.Errorf("%w: %s", ErrPublishValidation, strings.Join(missing, ", "))
	}
	return nil
}

func (s *Store) SetStatus(ctx context.Context, id int64, status string, userID *int64, requestID string) error {
	if status != "published" && status != "offline" && status != "archived" && status != "draft" {
		return fmt.Errorf("invalid resource status")
	}
	if status == "published" {
		if err := s.ValidateForPublish(ctx, id); err != nil {
			return err
		}
	}
	now := s.timestamp()
	return s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		publishedAt := any(nil)
		if status == "published" {
			publishedAt = now
		}
		result, err := tx.ExecContext(ctx, `UPDATE resources SET status = ?, published_at = COALESCE(?, published_at), updated_at = ? WHERE id = ?`, status, publishedAt, now, id)
		if err != nil {
			return err
		}
		if affected, err := result.RowsAffected(); err != nil || affected == 0 {
			return ErrNotFound
		}
		return insertResourceAudit(ctx, tx, userID, "resource."+status, id, map[string]any{"status": status}, requestID, now)
	})
}

func (s *Store) loadVersion(ctx context.Context, id int64) (Version, error) {
	var version Version
	if err := s.db.SQL.QueryRowContext(ctx, "SELECT id, version_label, upstream_commit, change_note FROM resource_versions WHERE id = ?", id).Scan(
		&version.ID, &version.Label, &version.UpstreamCommit, &version.ChangeNote); err != nil {
		return Version{}, err
	}
	version.Files = make([]File, 0)
	rows, err := s.db.SQL.QueryContext(ctx, `SELECT f.id, f.format, f.display_name, f.size_bytes, f.sha256
		FROM resource_files f JOIN resource_deliveries d ON d.id = f.delivery_id
		WHERE d.version_id = ? AND d.kind = 'file' AND d.status = 'active' AND f.status = 'active' ORDER BY f.id`, id)
	if err != nil {
		return Version{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var file File
		if err := rows.Scan(&file.ID, &file.Format, &file.DisplayName, &file.SizeBytes, &file.SHA256); err != nil {
			return Version{}, err
		}
		version.Files = append(version.Files, file)
	}
	if err := rows.Err(); err != nil {
		return Version{}, err
	}
	var cloud CloudDrivePublic
	var encryptedURL, encryptedCode string
	err = s.db.SQL.QueryRowContext(ctx, `SELECT c.platform, c.share_url_ciphertext, c.extraction_code_ciphertext, c.channel, d.reply_mode
		FROM cloud_drive_configs c JOIN resource_deliveries d ON d.id = c.delivery_id
		WHERE d.version_id = ? AND d.kind = 'cloud_drive' AND d.status = 'active' AND c.status = 'active'`, id).Scan(
		&cloud.Platform, &encryptedURL, &encryptedCode, &cloud.Channel, &cloud.ReplyMode)
	if err == nil {
		cloud.HasExtractionCode = encryptedCode != ""
		if s.cipher == nil {
			return Version{}, fmt.Errorf("TOOLS_CONFIG_ENCRYPTION_KEY is required to read cloud drive configuration")
		}
		shareURL, decryptErr := s.cipher.open(encryptedURL)
		if decryptErr != nil {
			return Version{}, decryptErr
		}
		if parsed, parseErr := url.Parse(shareURL); parseErr == nil {
			cloud.ShareURLHost = parsed.Hostname()
		}
		version.CloudDrive = &cloud
	} else if err != sql.ErrNoRows {
		return Version{}, err
	}
	return version, nil
}

func (s *Store) loadAssociations(ctx context.Context, item *Resource) error {
	item.CategoryIDs = make([]int64, 0)
	item.TagIDs = make([]int64, 0)
	for table, destination := range map[string]*[]int64{"resource_categories": &item.CategoryIDs, "resource_tags": &item.TagIDs} {
		idColumn := "category_id"
		if table == "resource_tags" {
			idColumn = "tag_id"
		}
		rows, err := s.db.SQL.QueryContext(ctx, "SELECT "+idColumn+" FROM "+table+" WHERE resource_id = ? ORDER BY "+idColumn, item.ID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			*destination = append(*destination, id)
		}
		if err := rows.Close(); err != nil {
			return err
		}
	}
	return nil
}

const resourceSelect = `SELECT id, slug, resource_type, title, summary, detail, cover_url, status,
	download_policy, resource_keyword, seo_title, seo_description, source_name, source_url,
	license_name, license_url, change_note, featured, current_version_id, created_at, updated_at, published_at
	FROM resources`

type scanner interface {
	Scan(...any) error
}

func scanResource(row scanner) (Resource, error) {
	var item Resource
	var featured int
	err := row.Scan(&item.ID, &item.Slug, &item.Type, &item.Title, &item.Summary, &item.Detail,
		&item.CoverURL, &item.Status, &item.DownloadPolicy, &item.Keyword, &item.SEOTitle,
		&item.SEODescription, &item.SourceName, &item.SourceURL, &item.LicenseName,
		&item.LicenseURL, &item.ChangeNote, &featured, &item.CurrentVersionID,
		&item.CreatedAt, &item.UpdatedAt, &item.PublishedAt)
	item.Featured = featured == 1
	return item, err
}

func normalizeInput(input Input) (Input, error) {
	input.Slug = strings.ToLower(strings.TrimSpace(input.Slug))
	input.Title = strings.TrimSpace(input.Title)
	input.Keyword = strings.TrimSpace(input.Keyword)
	input.Type = strings.TrimSpace(input.Type)
	input.DownloadPolicy = strings.TrimSpace(input.DownloadPolicy)
	if input.Type == "" {
		input.Type = "document"
	}
	if input.DownloadPolicy == "" {
		input.DownloadPolicy = "wechat"
	}
	if input.VersionLabel == "" {
		input.VersionLabel = "v1"
	}
	if !slugPattern.MatchString(input.Slug) || input.Title == "" || input.Keyword == "" {
		return Input{}, fmt.Errorf("valid slug, title, and keyword are required")
	}
	if len(input.Keyword) > 32 || regexp.MustCompile(`^\d{6}$`).MatchString(input.Keyword) {
		return Input{}, fmt.Errorf("resource keyword must be 1-32 characters and not a pairing code")
	}
	if input.Keyword == "登录" || input.Keyword == "验证码" {
		return Input{}, fmt.Errorf("resource keyword is reserved for manual login")
	}
	if input.Type != "book" && input.Type != "template" && input.Type != "toolkit" && input.Type != "document" {
		return Input{}, fmt.Errorf("invalid resource type")
	}
	if input.DownloadPolicy != "public" && input.DownloadPolicy != "wechat" && input.DownloadPolicy != "paused" {
		return Input{}, fmt.Errorf("invalid download policy")
	}
	for _, value := range []string{input.SourceURL, input.LicenseURL, input.CoverURL} {
		if value != "" {
			if err := validatePublicURL(value); err != nil {
				return Input{}, err
			}
		}
	}
	return input, nil
}

func checkKeywordRules(ctx context.Context, tx *sql.Tx, keyword string) error {
	var exists int
	err := tx.QueryRowContext(ctx, "SELECT 1 FROM wechat_reply_rules WHERE keyword = ? COLLATE NOCASE AND status = 'active'", keyword).Scan(&exists)
	if err == nil {
		return fmt.Errorf("resource keyword conflicts with an existing reply rule")
	}
	if err != sql.ErrNoRows {
		return err
	}
	return nil
}

func validatePublicURL(value string) error {
	if strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") {
		return nil
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return fmt.Errorf("invalid public URL")
	}
	return nil
}

func replaceTaxonomy(ctx context.Context, tx *sql.Tx, resourceID int64, categoryIDs, tagIDs []int64) error {
	for _, statement := range []string{"DELETE FROM resource_categories WHERE resource_id = ?", "DELETE FROM resource_tags WHERE resource_id = ?"} {
		if _, err := tx.ExecContext(ctx, statement, resourceID); err != nil {
			return err
		}
	}
	for _, id := range uniqueIDs(categoryIDs) {
		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT 1 FROM categories WHERE id = ? AND status = 'active'", id).Scan(&exists); err != nil {
			return fmt.Errorf("invalid category %d", id)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO resource_categories(resource_id, category_id) VALUES (?, ?)", resourceID, id); err != nil {
			return err
		}
	}
	for _, id := range uniqueIDs(tagIDs) {
		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT 1 FROM tags WHERE id = ? AND status = 'active'", id).Scan(&exists); err != nil {
			return fmt.Errorf("invalid tag %d", id)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO resource_tags(resource_id, tag_id) VALUES (?, ?)", resourceID, id); err != nil {
			return err
		}
	}
	return nil
}

func uniqueIDs(values []int64) []int64 {
	seen := make(map[int64]bool, len(values))
	result := make([]int64, 0, len(values))
	for _, value := range values {
		if value > 0 && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}

func insertResourceAudit(ctx context.Context, tx *sql.Tx, userID *int64, action string, resourceID int64, summary map[string]any, requestID, now string) error {
	encoded, err := json.Marshal(summary)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs
		(admin_user_id, action, object_type, object_id, summary_json, request_id, created_at)
		VALUES (?, ?, 'resource', ?, ?, ?, ?)`, userID, action, fmt.Sprintf("%d", resourceID), string(encoded), requestID, now)
	return err
}

func (s *Store) timestamp() string { return s.now().UTC().Format(time.RFC3339Nano) }

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

var (
	ErrNotFound          = errors.New("resource not found")
	ErrPublishValidation = errors.New("resource publish validation failed")
)
