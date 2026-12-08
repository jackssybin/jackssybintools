package analytics

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tools.jackssybin.cn/tools/internal/database"
)

func TestTrackReportAndSensitiveDataRules(t *testing.T) {
	service, _ := newTestService(t)
	ctx := context.Background()
	for index := 0; index < 2; index++ {
		if err := service.Track(ctx, EventInput{Name: "resource_view", Resource: "life", Entry: "main_site", Channel: "spring", VisitorToken: "raw-browser-token"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := service.Track(ctx, EventInput{Name: "download_click", Resource: "life", Entry: "main_site", Channel: "spring", VisitorToken: "second-browser"}); err != nil {
		t.Fatal(err)
	}
	for _, input := range []EventInput{
		{Name: "login", Resource: "life"},
		{Name: "resource_view", Resource: "life", Entry: "not allowed"},
		{Name: "resource_view", Resource: "missing"},
	} {
		if err := service.Track(ctx, input); err == nil {
			t.Fatalf("invalid event accepted: %+v", input)
		}
	}
	report, err := service.Report(ctx, Filter{From: "2026-10-01", To: "2026-10-29", Resource: "life", Entry: "main_site", Channel: "spring"})
	if err != nil {
		t.Fatal(err)
	}
	if got := metric(report, "resource_view"); got.Count != 2 || got.Visitors != 1 {
		t.Fatalf("resource_view = %+v", got)
	}
	if got := metric(report, "download_click"); got.Count != 1 || got.Visitors != 1 {
		t.Fatalf("download_click = %+v", got)
	}
	if len(report.Daily) != 1 || report.Daily[0].Count != 3 || len(report.Resources) != 1 || len(report.Entries) != 1 || len(report.Channels) != 1 {
		t.Fatalf("unexpected breakdowns: %+v", report)
	}
	var stored string
	if err := service.db.SQL.QueryRowContext(ctx, "SELECT group_concat(visitor_hash, ',') FROM analytics_events").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stored, "raw-browser-token") || strings.Contains(stored, "second-browser") {
		t.Fatal("raw visitor token stored in analytics events")
	}
	if _, err := service.Report(ctx, Filter{From: "2020-01-01", To: "2026-10-29"}); err != ErrInvalidRange {
		t.Fatalf("oversized range error = %v", err)
	}
}

func TestCleanupRemovesOnlyExpiredData(t *testing.T) {
	service, db := newTestService(t)
	ctx := context.Background()
	old := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return old }
	if err := service.Track(ctx, EventInput{Name: "resource_view", Resource: "life", VisitorToken: "old"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.SQL.ExecContext(ctx, `INSERT INTO wechat_message_receipts
		(receipt_hash, nonce_hash, response_ciphertext, expires_at, created_at) VALUES (?, ?, 'encrypted', ?, ?)`,
		strings.Repeat("a", 64), strings.Repeat("b", 64), old.Format(time.RFC3339Nano), old.Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC) }
	if err := service.Track(ctx, EventInput{Name: "resource_view", Resource: "life", VisitorToken: "recent"}); err != nil {
		t.Fatal(err)
	}
	summary, err := service.Cleanup(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if summary["analytics_events"] != 1 || summary["wechat_message_receipts"] != 1 {
		t.Fatalf("cleanup summary = %+v", summary)
	}
	var events, receipts int
	if err := db.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM analytics_events").Scan(&events); err != nil {
		t.Fatal(err)
	}
	if err := db.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM wechat_message_receipts").Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if events != 1 || receipts != 0 {
		t.Fatalf("remaining events=%d receipts=%d", events, receipts)
	}
}

func newTestService(t *testing.T) (*Service, *database.DB) {
	t.Helper()
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "tools.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := db.SQL.ExecContext(ctx, `INSERT INTO resources
		(slug, resource_type, title, detail, status, download_policy, resource_keyword, source_name, source_url, license_name, license_url, created_at, updated_at)
		VALUES ('life', 'book', '指南', '详情', 'published', 'wechat', '生活', '来源', 'https://example.com', 'CC BY 4.0', 'https://example.com/license', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	service := New(db, "test-analytics-secret-that-is-at-least-32-characters")
	service.now = func() time.Time { return time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC) }
	return service, db
}

func metric(report Report, name string) Metric {
	for _, item := range report.Funnel {
		if item.Event == name {
			return item
		}
	}
	return Metric{}
}
