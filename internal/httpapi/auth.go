package httpapi

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"tools.jackssybin.cn/tools/internal/analytics"
	"tools.jackssybin.cn/tools/internal/auth"
)

const (
	browserCookieName = "tools_browser_state"
	userCookieName    = "tools_user_session"
)

type pairingRequest struct {
	Resource string `json:"resource"`
	Entry    string `json:"entry"`
	Channel  string `json:"channel"`
}

type codeRequest struct {
	Code string `json:"code"`
}

type ticketRequest struct {
	Token string `json:"token"`
}

func (s *Server) createPairing(writer http.ResponseWriter, request *http.Request) {
	if !s.wechatAvailable(writer) {
		return
	}
	var input pairingRequest
	if err := decodeJSON(writer, request, &input, 4096); err != nil || len(input.Resource) > 64 {
		writeError(writer, http.StatusBadRequest, "invalid_request", "资源标识不正确")
		return
	}
	attribution, attributionErr := analytics.NewAttribution(input.Entry, input.Channel)
	if attributionErr != nil {
		writeError(writer, http.StatusBadRequest, "invalid_attribution", "来源渠道格式不正确")
		return
	}
	result, err := s.wechat.Auth().CreatePairing(request.Context(), cookieValue(request, browserCookieName), strings.TrimSpace(input.Resource), attribution)
	if err != nil {
		s.writeAuthError(writer, err)
		return
	}
	s.setBrowserCookie(writer, result.BrowserToken)
	writeJSON(writer, http.StatusCreated, map[string]any{"pairing": result})
}

func (s *Server) pollPairing(writer http.ResponseWriter, request *http.Request) {
	if !s.wechatAvailable(writer) {
		return
	}
	result, err := s.wechat.Auth().PollPairing(request.Context(), pathID(request), cookieValue(request, browserCookieName))
	if err != nil {
		s.writeAuthError(writer, err)
		return
	}
	if result.SessionToken != "" {
		s.setUserCookie(writer, result.SessionToken, result.ExpiresAt)
	}
	writeJSON(writer, http.StatusOK, map[string]any{"pairing": result})
}

func (s *Server) redeemManualCode(writer http.ResponseWriter, request *http.Request) {
	if !s.wechatAvailable(writer) {
		return
	}
	var input codeRequest
	if err := decodeJSON(writer, request, &input, 4096); err != nil || len(input.Code) != 6 {
		writeError(writer, http.StatusBadRequest, "invalid_request", "请输入 6 位手动验证码")
		return
	}
	result, err := s.wechat.Auth().RedeemManual(request.Context(), cookieValue(request, browserCookieName), input.Code)
	if result.BrowserToken != "" {
		s.setBrowserCookie(writer, result.BrowserToken)
	}
	if err != nil {
		s.writeAuthError(writer, err)
		return
	}
	s.setUserCookie(writer, result.SessionToken, result.ExpiresAt)
	writeJSON(writer, http.StatusOK, result)
}

func (s *Server) redeemTicket(writer http.ResponseWriter, request *http.Request) {
	if !s.wechatAvailable(writer) {
		return
	}
	var input ticketRequest
	if err := decodeJSON(writer, request, &input, 8192); err != nil || len(input.Token) < 20 || len(input.Token) > 128 {
		writeError(writer, http.StatusBadRequest, "invalid_request", "票据格式不正确")
		return
	}
	result, err := s.wechat.Auth().RedeemTicket(request.Context(), input.Token, cookieValue(request, userCookieName))
	if err != nil {
		s.writeAuthError(writer, err)
		return
	}
	if result.SessionToken != "" {
		s.setUserCookie(writer, result.SessionToken, result.ExpiresAt)
	}
	writeJSON(writer, http.StatusOK, result)
}

func (s *Server) userSession(writer http.ResponseWriter, request *http.Request) {
	if !s.wechatAvailable(writer) {
		return
	}
	session, err := s.wechat.Auth().LookupSession(request.Context(), cookieValue(request, userCookieName))
	if err != nil {
		writeJSON(writer, http.StatusOK, map[string]any{"authenticated": false})
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"authenticated": true, "expiresAt": session.ExpiresAt})
}

func (s *Server) userLogout(writer http.ResponseWriter, request *http.Request) {
	if !s.wechatAvailable(writer) {
		return
	}
	if err := s.wechat.Auth().DeleteSession(request.Context(), cookieValue(request, userCookieName)); err != nil {
		writeError(writer, http.StatusInternalServerError, "internal_error", "暂时无法退出登录")
		return
	}
	http.SetCookie(writer, &http.Cookie{Name: userCookieName, Path: "/", MaxAge: -1, Expires: time.Unix(1, 0), HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode})
	writeJSON(writer, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) ticketPage(writer http.ResponseWriter, request *http.Request) {
	if !s.wechatAvailable(writer) {
		return
	}
	if token := request.PathValue("token"); len(token) < 20 || len(token) > 128 {
		writeError(writer, http.StatusNotFound, "not_found", "链接不存在或已失效")
		return
	}
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(writer, `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="robots" content="noindex,nofollow"><title>正在验证资料入口｜日拱资料馆</title><link rel="stylesheet" href="/styles.css"><script src="/assets/ticket.js" defer></script></head><body><main class="shell"><section class="download-panel"><p class="eyebrow">SECURE TICKET</p><h1>正在验证资料入口</h1><p id="ticket-status" role="status">请稍候，验证通过后将自动返回资料页。</p><noscript>请启用 JavaScript 后重试；预取此页面不会消耗票据。</noscript><p><a class="text-link" href="/resources/">返回资料馆</a></p></section></main></body></html>`)
}

func (s *Server) wechatVerify(writer http.ResponseWriter, request *http.Request) {
	if !s.wechatAvailable(writer) {
		return
	}
	echo, err := s.wechat.VerifyGET(request.URL.Query())
	if err != nil {
		writer.WriteHeader(http.StatusForbidden)
		return
	}
	writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(writer, echo)
}

func (s *Server) wechatCallback(writer http.ResponseWriter, request *http.Request) {
	if !s.wechatAvailable(writer) {
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(writer, request.Body, 65536))
	if err != nil {
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	response, err := s.wechat.HandlePOST(request.Context(), body, request.URL.Query())
	if err != nil {
		writer.WriteHeader(http.StatusForbidden)
		return
	}
	if string(response) == "success" {
		writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	} else {
		writer.Header().Set("Content-Type", "text/xml; charset=utf-8")
	}
	_, _ = writer.Write(response)
}

func (s *Server) wechatAvailable(writer http.ResponseWriter) bool {
	if s.wechat != nil {
		return true
	}
	writeError(writer, http.StatusServiceUnavailable, "not_configured", "公众号验证服务尚未配置")
	return false
}

func (s *Server) requireSameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		origin := request.Header.Get("Origin")
		if origin != "" {
			parsed, err := url.Parse(origin)
			expected, _ := url.Parse(s.cfg.PublicBaseURL)
			if err != nil || expected == nil || !strings.EqualFold(parsed.Scheme+"://"+parsed.Host, expected.Scheme+"://"+expected.Host) {
				writeError(writer, http.StatusForbidden, "invalid_origin", "请求来源不正确")
				return
			}
		}
		next.ServeHTTP(writer, request)
	})
}

func (s *Server) setBrowserCookie(writer http.ResponseWriter, token string) {
	http.SetCookie(writer, &http.Cookie{
		Name: browserCookieName, Value: token, Path: "/", Expires: time.Now().Add(30 * 24 * time.Hour),
		MaxAge: int((30 * 24 * time.Hour).Seconds()), HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) setUserCookie(writer http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(writer, &http.Cookie{
		Name: userCookieName, Value: token, Path: "/", Expires: expires, MaxAge: int(time.Until(expires).Seconds()),
		HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) writeAuthError(writer http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrNotFound), errors.Is(err, auth.ErrInvalidTicket):
		writeError(writer, http.StatusUnauthorized, "invalid_authentication", "验证链接无效、已使用或已过期，请重新获取")
	case errors.Is(err, auth.ErrInvalidCode):
		writeError(writer, http.StatusUnauthorized, "invalid_code", "验证码无效、已使用或已过期")
	case errors.Is(err, auth.ErrRateLimited):
		writeError(writer, http.StatusTooManyRequests, "rate_limited", "操作过于频繁，请稍后再试")
	case errors.Is(err, auth.ErrResourceUnavailable):
		writeError(writer, http.StatusNotFound, "resource_unavailable", "资源不存在、已下架或暂停交付")
	default:
		writeError(writer, http.StatusInternalServerError, "internal_error", "验证服务暂时不可用")
	}
}

func cookieValue(request *http.Request, name string) string {
	cookie, err := request.Cookie(name)
	if err != nil {
		return ""
	}
	return cookie.Value
}
