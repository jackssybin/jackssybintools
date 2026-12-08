package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestWeChatSettingsAndRuleUpsert(t *testing.T) {
	server := newTestServer(t)
	insertAnalyticsResource(t, server)
	session, csrf := loginResourceTest(t, server)
	settings := resourceRequest(t, server, http.MethodPut, "/api/admin/wechat/settings", map[string]any{
		"welcome": "欢迎，请发送网页数字码。", "default": "请发送资源口令。",
	}, session, csrf, http.StatusOK)
	var settingsPayload map[string]any
	if err := json.Unmarshal(settings.Body.Bytes(), &settingsPayload); err != nil {
		t.Fatal(err)
	}
	if settingsPayload["welcome"] != "欢迎，请发送网页数字码。" || settingsPayload["callbackEnabled"] != false {
		t.Fatalf("settings = %+v", settingsPayload)
	}
	created := resourceRequest(t, server, http.MethodPost, "/api/admin/wechat/rules", map[string]any{
		"keyword": "旧资料", "replyText": "第一版回复",
	}, session, csrf, http.StatusCreated)
	var createdPayload map[string]int64
	decodeResourceResponse(t, created, &createdPayload)
	updated := resourceRequest(t, server, http.MethodPost, "/api/admin/wechat/rules", map[string]any{
		"keyword": "旧资料", "replyText": "更新后的回复",
	}, session, csrf, http.StatusCreated)
	var updatedPayload map[string]int64
	decodeResourceResponse(t, updated, &updatedPayload)
	if createdPayload["id"] == 0 || createdPayload["id"] != updatedPayload["id"] {
		t.Fatalf("upsert ids = %d and %d", createdPayload["id"], updatedPayload["id"])
	}
	listed := resourceRequest(t, server, http.MethodGet, "/api/admin/wechat/rules", nil, session, nil, http.StatusOK)
	var rulesPayload struct {
		Rules []wechatRule `json:"rules"`
	}
	decodeResourceResponse(t, listed, &rulesPayload)
	foundUpdatedRule := false
	for _, rule := range rulesPayload.Rules {
		if rule.Keyword == "旧资料" {
			foundUpdatedRule = rule.ReplyText == "更新后的回复" && rule.Status == "active"
		}
	}
	if !foundUpdatedRule {
		t.Fatalf("rules = %+v", rulesPayload.Rules)
	}
	resourceRequest(t, server, http.MethodPost, "/api/admin/wechat/rules", map[string]any{
		"keyword": "123456", "replyText": "不应允许",
	}, session, csrf, http.StatusBadRequest)
	resourceRequest(t, server, http.MethodPost, "/api/admin/wechat/rules", map[string]any{
		"keyword": "生活", "replyText": "与资源口令冲突",
	}, session, csrf, http.StatusConflict)
	resourceRequest(t, server, http.MethodDelete, "/api/admin/wechat/rules/"+idString(createdPayload["id"]), nil, session, csrf, http.StatusOK)
}
