package httpapi

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type wechatSettingsInput struct {
	Welcome string `json:"welcome"`
	Default string `json:"default"`
}

type wechatRule struct {
	ID        int64  `json:"id"`
	Keyword   string `json:"keyword"`
	RuleType  string `json:"ruleType"`
	ReplyText string `json:"replyText"`
	Status    string `json:"status"`
}

type wechatRuleInput struct {
	Keyword   string `json:"keyword"`
	ReplyText string `json:"replyText"`
}

func (s *Server) wechatSettings(writer http.ResponseWriter, request *http.Request) {
	settings, err := s.readWechatSettings(request)
	if err != nil {
		writeError(writer, http.StatusInternalServerError, "internal_error", "无法读取公众号设置")
		return
	}
	settings["callbackEnabled"] = s.wechat != nil && s.wechat.CallbackEnabled()
	writeJSON(writer, http.StatusOK, settings)
}

func (s *Server) updateWechatSettings(writer http.ResponseWriter, request *http.Request) {
	var input wechatSettingsInput
	if err := decodeJSON(writer, request, &input, 16384); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "回复设置格式不正确")
		return
	}
	input.Welcome = strings.TrimSpace(input.Welcome)
	input.Default = strings.TrimSpace(input.Default)
	if input.Welcome == "" || input.Default == "" || len(input.Welcome) > 4000 || len(input.Default) > 4000 {
		writeError(writer, http.StatusBadRequest, "invalid_request", "欢迎语和默认回复不能为空且不能超过 4000 字节")
		return
	}
	userID := sessionFromContext(request.Context()).User.ID
	now := time.Now().UTC().Format(time.RFC3339Nano)
	err := s.db.WithWriteTx(request.Context(), func(tx *sql.Tx) error {
		for key, value := range map[string]string{"wechat.welcome": input.Welcome, "wechat.default": input.Default} {
			if _, err := tx.ExecContext(request.Context(), `INSERT INTO system_settings(key, value, updated_at) VALUES (?, ?, ?)
				ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, key, value, now); err != nil {
				return err
			}
		}
		return insertWechatAudit(request, tx, userID, "wechat.settings.updated", "settings", now)
	})
	if err != nil {
		writeError(writer, http.StatusInternalServerError, "internal_error", "无法保存公众号设置")
		return
	}
	s.wechatSettings(writer, request)
}

func (s *Server) listWechatRules(writer http.ResponseWriter, request *http.Request) {
	rows, err := s.db.SQL.QueryContext(request.Context(), "SELECT id, keyword, rule_type, reply_text, status FROM wechat_reply_rules ORDER BY id DESC LIMIT 200")
	if err != nil {
		writeError(writer, http.StatusInternalServerError, "internal_error", "无法读取关键词规则")
		return
	}
	defer rows.Close()
	rules := make([]wechatRule, 0)
	for rows.Next() {
		var rule wechatRule
		if err := rows.Scan(&rule.ID, &rule.Keyword, &rule.RuleType, &rule.ReplyText, &rule.Status); err != nil {
			writeError(writer, http.StatusInternalServerError, "internal_error", "无法读取关键词规则")
			return
		}
		rules = append(rules, rule)
	}
	writeJSON(writer, http.StatusOK, map[string]any{"rules": rules})
}

func (s *Server) createWechatRule(writer http.ResponseWriter, request *http.Request) {
	var input wechatRuleInput
	if err := decodeJSON(writer, request, &input, 16384); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "关键词规则格式不正确")
		return
	}
	input.Keyword = strings.TrimSpace(input.Keyword)
	input.ReplyText = strings.TrimSpace(input.ReplyText)
	if input.Keyword == "" || len(input.Keyword) > 32 || input.ReplyText == "" || len(input.ReplyText) > 4000 ||
		regexp.MustCompile(`^\d{6}$`).MatchString(input.Keyword) || input.Keyword == "登录" || input.Keyword == "验证码" {
		writeError(writer, http.StatusBadRequest, "invalid_keyword", "关键词为空、保留字、6 位数字或内容过长")
		return
	}
	userID := sessionFromContext(request.Context()).User.ID
	now := time.Now().UTC().Format(time.RFC3339Nano)
	var id int64
	err := s.db.WithWriteTx(request.Context(), func(tx *sql.Tx) error {
		var conflict int
		if err := tx.QueryRowContext(request.Context(), "SELECT 1 FROM resources WHERE resource_keyword = ? COLLATE NOCASE", input.Keyword).Scan(&conflict); err == nil {
			return errKeywordConflict
		} else if err != sql.ErrNoRows {
			return err
		}
		if _, err := tx.ExecContext(request.Context(), `INSERT INTO wechat_reply_rules(keyword, rule_type, reply_text, status, created_at, updated_at)
			VALUES (?, 'static', ?, 'active', ?, ?)
			ON CONFLICT(keyword) DO UPDATE SET rule_type = 'static', reply_text = excluded.reply_text, status = 'active', updated_at = excluded.updated_at`, input.Keyword, input.ReplyText, now, now); err != nil {
			return err
		}
		if err := tx.QueryRowContext(request.Context(), "SELECT id FROM wechat_reply_rules WHERE keyword = ? COLLATE NOCASE", input.Keyword).Scan(&id); err != nil {
			return err
		}
		return insertWechatAudit(request, tx, userID, "wechat.rule.saved", input.Keyword, now)
	})
	if err != nil {
		if err == errKeywordConflict {
			writeError(writer, http.StatusConflict, "keyword_conflict", "关键词与现有资源口令冲突")
			return
		}
		writeError(writer, http.StatusInternalServerError, "internal_error", "无法保存关键词")
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"id": id})
}

func (s *Server) disableWechatRule(writer http.ResponseWriter, request *http.Request) {
	userID := sessionFromContext(request.Context()).User.ID
	now := time.Now().UTC().Format(time.RFC3339Nano)
	err := s.db.WithWriteTx(request.Context(), func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(request.Context(), "UPDATE wechat_reply_rules SET status = 'disabled', updated_at = ? WHERE id = ?", now, pathID(request)); err != nil {
			return err
		}
		return insertWechatAudit(request, tx, userID, "wechat.rule.disabled", request.PathValue("id"), now)
	})
	if err != nil {
		writeError(writer, http.StatusInternalServerError, "internal_error", "无法停用关键词")
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) readWechatSettings(request *http.Request) (map[string]any, error) {
	rows, err := s.db.SQL.QueryContext(request.Context(), "SELECT key, value FROM system_settings WHERE key IN ('wechat.welcome', 'wechat.default')")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	settings := map[string]any{"welcome": "", "default": ""}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		if key == "wechat.welcome" {
			settings["welcome"] = value
		} else {
			settings["default"] = value
		}
	}
	return settings, rows.Err()
}

func insertWechatAudit(request *http.Request, tx *sql.Tx, userID int64, action, objectID, now string) error {
	summary, _ := json.Marshal(map[string]any{"source": "admin"})
	_, err := tx.ExecContext(request.Context(), `INSERT INTO admin_audit_logs(admin_user_id, action, object_type, object_id, summary_json, request_id, created_at)
		VALUES (?, ?, 'wechat', ?, ?, ?, ?)`, userID, action, objectID, summary, RequestID(request.Context()), now)
	return err
}

var errKeywordConflict = &keywordConflictError{}

type keywordConflictError struct{}

func (*keywordConflictError) Error() string { return "keyword conflict" }
