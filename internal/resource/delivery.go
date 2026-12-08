package resource

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const MaxFileSize = 100 << 20

var allowedFormats = map[string]bool{
	"pdf": true, "epub": true, "html": true, "md": true, "apkg": true,
	"zip": true, "docx": true, "csv": true, "txt": true,
}

var allowedCloudHosts = map[string]bool{
	"pan.baidu.com": true, "pan.quark.cn": true, "www.alipan.com": true,
	"drive.google.com": true, "1drv.ms": true, "onedrive.live.com": true,
}

func (s *Store) AddFile(ctx context.Context, resourceID int64, displayName, format string, contents io.Reader, userID *int64, requestID string) (File, error) {
	format = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(format), "."))
	displayName = strings.TrimSpace(displayName)
	if !allowedFormats[format] || displayName == "" || len(displayName) > 160 {
		return File{}, fmt.Errorf("invalid file name or format")
	}
	if _, err := s.Get(ctx, resourceID); err != nil {
		return File{}, err
	}
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return File{}, err
	}
	storageKey := hex.EncodeToString(random) + "." + format
	if err := os.MkdirAll(s.filesDir, 0o750); err != nil {
		return File{}, err
	}
	destination := filepath.Join(s.filesDir, storageKey)
	file, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return File{}, err
	}
	hash := sha256.New()
	written, copyErr := io.Copy(file, io.TeeReader(io.LimitReader(contents, MaxFileSize+1), hash))
	closeErr := file.Close()
	if copyErr != nil || closeErr != nil || written > MaxFileSize {
		os.Remove(destination)
		if copyErr != nil {
			return File{}, copyErr
		}
		if closeErr != nil {
			return File{}, closeErr
		}
		return File{}, fmt.Errorf("file exceeds 100 MB limit")
	}
	now := s.timestamp()
	result := File{Format: format, DisplayName: displayName, SizeBytes: written, SHA256: hex.EncodeToString(hash.Sum(nil))}
	err = s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var versionID int64
		if err := tx.QueryRowContext(ctx, "SELECT current_version_id FROM resources WHERE id = ?", resourceID).Scan(&versionID); err != nil {
			return err
		}
		deliveryID, err := ensureDelivery(ctx, tx, versionID, "file", now)
		if err != nil {
			return err
		}
		inserted, err := tx.ExecContext(ctx, `INSERT INTO resource_files
			(delivery_id, format, display_name, storage_key, size_bytes, sha256, status, created_at)
			VALUES (?, ?, ?, ?, ?, ?, 'active', ?)`, deliveryID, format, displayName, storageKey, written, result.SHA256, now)
		if err != nil {
			return err
		}
		result.ID, err = inserted.LastInsertId()
		if err != nil {
			return err
		}
		return insertResourceAudit(ctx, tx, userID, "resource.file_added", resourceID, map[string]any{"format": format, "sha256": result.SHA256}, requestID, now)
	})
	if err != nil {
		os.Remove(destination)
		return File{}, err
	}
	return result, nil
}

func (s *Store) ConfigureCloudDrive(ctx context.Context, resourceID int64, input CloudDriveInput, userID *int64, requestID string) error {
	if s.cipher == nil {
		return fmt.Errorf("TOOLS_CONFIG_ENCRYPTION_KEY is required for cloud drive configuration")
	}
	input.Platform = strings.TrimSpace(input.Platform)
	input.ShareURL = strings.TrimSpace(input.ShareURL)
	input.ExtractionCode = strings.TrimSpace(input.ExtractionCode)
	input.Channel = strings.TrimSpace(input.Channel)
	input.ReplyMode = strings.TrimSpace(input.ReplyMode)
	if input.ReplyMode == "" {
		input.ReplyMode = "redirect"
	}
	if input.ReplyMode != "redirect" && input.ReplyMode != "direct" {
		return fmt.Errorf("cloud drive reply mode is invalid")
	}
	parsed, err := url.Parse(input.ShareURL)
	if input.Platform == "" || err != nil || parsed.Scheme != "https" || !allowedCloudHosts[strings.ToLower(parsed.Hostname())] {
		return fmt.Errorf("cloud drive platform or trusted HTTPS URL is invalid")
	}
	if len(input.ExtractionCode) > 64 || len(input.Channel) > 128 {
		return fmt.Errorf("cloud drive fields are too long")
	}
	encryptedURL, err := s.cipher.seal(input.ShareURL)
	if err != nil {
		return err
	}
	encryptedCode, err := s.cipher.seal(input.ExtractionCode)
	if err != nil {
		return err
	}
	now := s.timestamp()
	return s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var versionID int64
		if err := tx.QueryRowContext(ctx, "SELECT current_version_id FROM resources WHERE id = ?", resourceID).Scan(&versionID); err != nil {
			return err
		}
		deliveryID, err := ensureDelivery(ctx, tx, versionID, "cloud_drive", now)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO cloud_drive_configs
			(delivery_id, platform, share_url_ciphertext, extraction_code_ciphertext, channel, status, updated_at)
			VALUES (?, ?, ?, ?, ?, 'active', ?)
			ON CONFLICT(delivery_id) DO UPDATE SET platform = excluded.platform,
			share_url_ciphertext = excluded.share_url_ciphertext,
			extraction_code_ciphertext = excluded.extraction_code_ciphertext,
			channel = excluded.channel, status = 'active', updated_at = excluded.updated_at`,
			deliveryID, input.Platform, encryptedURL, encryptedCode, input.Channel, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE resource_deliveries SET reply_mode = ? WHERE id = ?", input.ReplyMode, deliveryID); err != nil {
			return err
		}
		return insertResourceAudit(ctx, tx, userID, "resource.cloud_drive_configured", resourceID, map[string]any{"platform": input.Platform, "host": parsed.Hostname()}, requestID, now)
	})
}

func (s *Store) ResolveCloudDrive(ctx context.Context, resourceID int64) (CloudDriveInput, error) {
	if s.cipher == nil {
		return CloudDriveInput{}, fmt.Errorf("TOOLS_CONFIG_ENCRYPTION_KEY is required for cloud drive delivery")
	}
	var input CloudDriveInput
	var encryptedURL, encryptedCode string
	err := s.db.SQL.QueryRowContext(ctx, `SELECT c.platform, c.share_url_ciphertext, c.extraction_code_ciphertext, c.channel, d.reply_mode
		FROM resources r JOIN resource_versions v ON v.id = r.current_version_id
		JOIN resource_deliveries d ON d.version_id = v.id AND d.kind = 'cloud_drive' AND d.status = 'active'
		JOIN cloud_drive_configs c ON c.delivery_id = d.id AND c.status = 'active'
		WHERE r.id = ? AND r.status = 'published' AND r.download_policy != 'paused'`, resourceID).Scan(
		&input.Platform, &encryptedURL, &encryptedCode, &input.Channel, &input.ReplyMode)
	if err == sql.ErrNoRows {
		return CloudDriveInput{}, ErrNotFound
	}
	if err != nil {
		return CloudDriveInput{}, err
	}
	input.ShareURL, err = s.cipher.open(encryptedURL)
	if err != nil {
		return CloudDriveInput{}, err
	}
	input.ExtractionCode, err = s.cipher.open(encryptedCode)
	if err != nil {
		return CloudDriveInput{}, err
	}
	parsed, err := url.Parse(input.ShareURL)
	if err != nil || parsed.Scheme != "https" || !allowedCloudHosts[strings.ToLower(parsed.Hostname())] {
		return CloudDriveInput{}, fmt.Errorf("stored cloud drive URL is not trusted")
	}
	return input, nil
}

func ensureDelivery(ctx context.Context, tx *sql.Tx, versionID int64, kind, now string) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, "SELECT id FROM resource_deliveries WHERE version_id = ? AND kind = ?", versionID, kind).Scan(&id)
	if err == nil {
		if _, err := tx.ExecContext(ctx, "UPDATE resource_deliveries SET status = 'active' WHERE id = ?", id); err != nil {
			return 0, err
		}
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO resource_deliveries(version_id, kind, reply_mode, priority, status, created_at)
		VALUES (?, ?, 'redirect', 100, 'active', ?)`, versionID, kind, now)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}
