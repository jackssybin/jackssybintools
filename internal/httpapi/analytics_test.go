package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"tools.jackssybin.cn/tools/internal/analytics"
)

func TestAnalyticsEventAndAdminReportHTTP(t *testing.T) {
	server := newTestServer(t)
	insertAnalyticsResource(t, server)
	resourceRequest(t, server, http.MethodPost, "/api/events", map[string]any{
		"name": "resource_view", "resource": "life", "entry": "main_site", "channel": "spring",
	}, nil, nil, http.StatusAccepted)
	resourceRequest(t, server, http.MethodPost, "/api/events", map[string]any{
		"name": "login", "resource": "life", "entry": "website",
	}, nil, nil, http.StatusBadRequest)
	resourceRequest(t, server, http.MethodGet, "/api/admin/analytics", nil, nil, nil, http.StatusUnauthorized)
	session, _ := loginResourceTest(t, server)
	response := resourceRequest(t, server, http.MethodGet, "/api/admin/analytics?resource=life&entry=main_site&channel=spring", nil, session, nil, http.StatusOK)
	var report analytics.Report
	if err := json.Unmarshal(response.Body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Funnel) == 0 || report.Funnel[0].Event != "resource_view" || report.Funnel[0].Count != 1 {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func insertAnalyticsResource(t *testing.T, server *Server) {
	t.Helper()
	if _, err := server.db.SQL.ExecContext(context.Background(), `INSERT INTO resources
		(slug, resource_type, title, detail, status, download_policy, resource_keyword, source_name, source_url, license_name, license_url, created_at, updated_at)
		VALUES ('life', 'book', '指南', '详情', 'published', 'wechat', '生活', '来源', 'https://example.com', 'CC BY 4.0', 'https://example.com/license', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
}
