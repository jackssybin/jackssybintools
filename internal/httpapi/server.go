package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"tools.jackssybin.cn/tools/internal/admin"
	"tools.jackssybin.cn/tools/internal/analytics"
	"tools.jackssybin.cn/tools/internal/config"
	"tools.jackssybin.cn/tools/internal/database"
	"tools.jackssybin.cn/tools/internal/delivery"
	"tools.jackssybin.cn/tools/internal/resource"
	"tools.jackssybin.cn/tools/internal/wechat"
)

const (
	sessionCookieName = "tools_admin_session"
	csrfCookieName    = "tools_admin_csrf"
)

type contextKey string

const (
	sessionContextKey   contextKey = "admin-session"
	requestIDContextKey contextKey = "request-id"
)

type Server struct {
	cfg       config.Config
	db        *database.DB
	admin     *admin.Store
	resources *resource.Service
	wechat    *wechat.Service
	delivery  *delivery.Service
	analytics *analytics.Service
	logger    *slog.Logger
	handler   http.Handler
}

func New(cfg config.Config, db *database.DB, adminStore *admin.Store, logger *slog.Logger, resourceServices ...*resource.Service) *Server {
	server := &Server{cfg: cfg, db: db, admin: adminStore, logger: logger, analytics: analytics.New(db, cfg.CodeSecret)}
	if len(resourceServices) > 0 {
		server.resources = resourceServices[0]
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health/live", server.live)
	mux.HandleFunc("GET /api/health/ready", server.ready)
	mux.HandleFunc("GET /api/health", server.ready)
	mux.HandleFunc("POST /api/admin/login", server.login)
	mux.Handle("GET /api/admin/me", server.requireAuth(http.HandlerFunc(server.me)))
	mux.Handle("POST /api/admin/logout", server.requireAuth(server.requireCSRF(http.HandlerFunc(server.logout))))
	mux.Handle("GET /api/admin/audit", server.requireAuth(server.requireRole("admin", http.HandlerFunc(server.audit))))
	mux.Handle("GET /api/admin/resources", server.requireAuth(server.requireResourceAccess(http.HandlerFunc(server.listResources))))
	mux.Handle("POST /api/admin/resources", server.requireAuth(server.requireCSRF(server.requireResourceAccess(http.HandlerFunc(server.createResource)))))
	mux.Handle("POST /api/admin/share-import/preview", server.requireAuth(server.requireCSRF(server.requireResourceAccess(http.HandlerFunc(server.previewShareImport)))))
	mux.Handle("GET /api/admin/resources/{id}", server.requireAuth(server.requireResourceAccess(http.HandlerFunc(server.getResource))))
	mux.Handle("PUT /api/admin/resources/{id}", server.requireAuth(server.requireCSRF(server.requireResourceAccess(http.HandlerFunc(server.updateResource)))))
	mux.Handle("DELETE /api/admin/resources/{id}", server.requireAuth(server.requireCSRF(server.requireResourceAccess(http.HandlerFunc(server.archiveResource)))))
	mux.Handle("POST /api/admin/resources/{id}/publish", server.requireAuth(server.requireCSRF(server.requireResourceAccess(http.HandlerFunc(server.publishResource)))))
	mux.Handle("POST /api/admin/resources/{id}/offline", server.requireAuth(server.requireCSRF(server.requireResourceAccess(http.HandlerFunc(server.offlineResource)))))
	mux.Handle("POST /api/admin/resources/{id}/files", server.requireAuth(server.requireCSRF(server.requireResourceAccess(http.HandlerFunc(server.uploadResourceFile)))))
	mux.Handle("PUT /api/admin/resources/{id}/cloud-drive", server.requireAuth(server.requireCSRF(server.requireResourceAccess(http.HandlerFunc(server.configureCloudDrive)))))
	mux.Handle("GET /api/admin/categories", server.requireAuth(server.requireResourceAccess(http.HandlerFunc(server.listCategories))))
	mux.Handle("POST /api/admin/categories", server.requireAuth(server.requireCSRF(server.requireResourceAccess(http.HandlerFunc(server.createCategory)))))
	mux.Handle("GET /api/admin/tags", server.requireAuth(server.requireResourceAccess(http.HandlerFunc(server.listTags))))
	mux.Handle("POST /api/admin/tags", server.requireAuth(server.requireCSRF(server.requireResourceAccess(http.HandlerFunc(server.createTag)))))
	mux.Handle("GET /api/admin/wechat/settings", server.requireAuth(server.requireResourceAccess(http.HandlerFunc(server.wechatSettings))))
	mux.Handle("PUT /api/admin/wechat/settings", server.requireAuth(server.requireCSRF(server.requireResourceAccess(http.HandlerFunc(server.updateWechatSettings)))))
	mux.Handle("GET /api/admin/wechat/rules", server.requireAuth(server.requireResourceAccess(http.HandlerFunc(server.listWechatRules))))
	mux.Handle("POST /api/admin/wechat/rules", server.requireAuth(server.requireCSRF(server.requireResourceAccess(http.HandlerFunc(server.createWechatRule)))))
	mux.Handle("DELETE /api/admin/wechat/rules/{id}", server.requireAuth(server.requireCSRF(server.requireResourceAccess(http.HandlerFunc(server.disableWechatRule)))))
	mux.Handle("GET /api/admin/analytics", server.requireAuth(server.requireResourceAccess(http.HandlerFunc(server.analyticsReport))))
	mux.Handle("POST /api/events", server.requireSameOrigin(http.HandlerFunc(server.trackEvent)))
	mux.Handle("POST /api/auth/pairings", server.requireSameOrigin(http.HandlerFunc(server.createPairing)))
	mux.Handle("GET /api/auth/pairings/{id}", http.HandlerFunc(server.pollPairing))
	mux.Handle("POST /api/auth/manual", server.requireSameOrigin(http.HandlerFunc(server.redeemManualCode)))
	mux.Handle("POST /api/auth/ticket", server.requireSameOrigin(http.HandlerFunc(server.redeemTicket)))
	mux.Handle("GET /api/auth/session", http.HandlerFunc(server.userSession))
	mux.Handle("POST /api/auth/logout", server.requireSameOrigin(http.HandlerFunc(server.userLogout)))
	mux.Handle("GET /auth/ticket/{token}", http.HandlerFunc(server.ticketPage))
	mux.Handle("GET /api/wechat/callback", http.HandlerFunc(server.wechatVerify))
	mux.Handle("POST /api/wechat/callback", http.HandlerFunc(server.wechatCallback))
	mux.Handle("POST /api/deliveries", server.requireSameOrigin(http.HandlerFunc(server.createDelivery)))
	mux.Handle("GET /api/deliveries/{token}/file", http.HandlerFunc(server.downloadFile))
	mux.Handle("GET /api/deliveries/{token}/cloud", http.HandlerFunc(server.openCloudDrive))
	mux.HandleFunc("/api/", server.apiNotFound)
	mux.Handle("/", http.FileServer(http.Dir(cfg.StaticDir)))
	server.handler = server.requestID(server.recoverPanic(server.securityHeaders(server.accessLog(mux))))
	return server
}

func (s *Server) SetWeChat(service *wechat.Service) {
	s.wechat = service
}

func (s *Server) SetDelivery(service *delivery.Service) {
	s.delivery = service
}

func (s *Server) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	s.handler.ServeHTTP(writer, request)
}

func (s *Server) live(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) ready(writer http.ResponseWriter, request *http.Request) {
	ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
	defer cancel()
	if err := s.db.Ready(ctx); err != nil {
		writeJSON(writer, http.StatusServiceUnavailable, map[string]any{"status": "unavailable"})
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"status": "ok"})
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (s *Server) login(writer http.ResponseWriter, request *http.Request) {
	var input loginRequest
	if err := decodeJSON(writer, request, &input, 4096); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "请求格式不正确")
		return
	}
	input.Username = admin.NormalizeUsername(input.Username)
	if input.Username == "" || len(input.Username) > 64 || input.Password == "" || len(input.Password) > 1024 {
		writeError(writer, http.StatusBadRequest, "invalid_request", "用户名或密码格式不正确")
		return
	}
	user, err := s.admin.Authenticate(request.Context(), input.Username, input.Password)
	if err != nil {
		if errors.Is(err, admin.ErrInvalidCredentials) {
			if auditErr := s.admin.RecordLoginFailure(request.Context(), input.Username, RequestID(request.Context())); auditErr != nil {
				s.logger.Error("audit login failure", "error", auditErr)
			}
			writeError(writer, http.StatusUnauthorized, "invalid_credentials", "用户名或密码错误")
			return
		}
		s.logger.Error("authenticate administrator", "error", err)
		writeError(writer, http.StatusInternalServerError, "internal_error", "服务暂时不可用")
		return
	}
	credentials, err := s.admin.CreateSession(request.Context(), user, RequestID(request.Context()))
	if err != nil {
		s.logger.Error("create administrator session", "error", err)
		writeError(writer, http.StatusInternalServerError, "internal_error", "服务暂时不可用")
		return
	}
	s.setAuthCookies(writer, credentials)
	writeJSON(writer, http.StatusOK, map[string]any{"user": user, "expiresAt": credentials.ExpiresAt})
}

func (s *Server) me(writer http.ResponseWriter, request *http.Request) {
	session := sessionFromContext(request.Context())
	writeJSON(writer, http.StatusOK, map[string]any{"user": session.User, "expiresAt": session.ExpiresAt})
}

func (s *Server) logout(writer http.ResponseWriter, request *http.Request) {
	session := sessionFromContext(request.Context())
	if err := s.admin.DeleteSession(request.Context(), session, RequestID(request.Context())); err != nil {
		s.logger.Error("delete administrator session", "error", err)
		writeError(writer, http.StatusInternalServerError, "internal_error", "服务暂时不可用")
		return
	}
	s.clearAuthCookies(writer)
	writeJSON(writer, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) audit(writer http.ResponseWriter, request *http.Request) {
	entries, err := s.admin.ListAudit(request.Context(), 50)
	if err != nil {
		s.logger.Error("list audit entries", "error", err)
		writeError(writer, http.StatusInternalServerError, "internal_error", "服务暂时不可用")
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"entries": entries})
}

func (s *Server) apiNotFound(writer http.ResponseWriter, _ *http.Request) {
	writeError(writer, http.StatusNotFound, "not_found", "接口不存在")
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		cookie, err := request.Cookie(sessionCookieName)
		if err != nil {
			writeError(writer, http.StatusUnauthorized, "unauthorized", "请先登录")
			return
		}
		session, err := s.admin.LookupSession(request.Context(), cookie.Value)
		if err != nil {
			if !errors.Is(err, admin.ErrInvalidSession) {
				s.logger.Error("lookup administrator session", "error", err)
			}
			writeError(writer, http.StatusUnauthorized, "unauthorized", "登录已失效，请重新登录")
			return
		}
		ctx := context.WithValue(request.Context(), sessionContextKey, session)
		next.ServeHTTP(writer, request.WithContext(ctx))
	})
}

func (s *Server) requireCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		session := sessionFromContext(request.Context())
		cookie, err := request.Cookie(csrfCookieName)
		if err != nil || cookie.Value != request.Header.Get("X-CSRF-Token") || !s.admin.ValidCSRF(session, cookie.Value) {
			writeError(writer, http.StatusForbidden, "csrf_failed", "安全校验失败，请刷新后重试")
			return
		}
		next.ServeHTTP(writer, request)
	})
}

func (s *Server) requireRole(role string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if sessionFromContext(request.Context()).User.Role != role {
			writeError(writer, http.StatusForbidden, "forbidden", "没有执行此操作的权限")
			return
		}
		next.ServeHTTP(writer, request)
	})
}

func (s *Server) setAuthCookies(writer http.ResponseWriter, credentials admin.Credentials) {
	http.SetCookie(writer, &http.Cookie{
		Name: sessionCookieName, Value: credentials.Token, Path: "/api/admin",
		Expires: credentials.ExpiresAt, MaxAge: int(admin.SessionDuration.Seconds()),
		HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteStrictMode,
	})
	http.SetCookie(writer, &http.Cookie{
		Name: csrfCookieName, Value: credentials.CSRFToken, Path: "/",
		Expires: credentials.ExpiresAt, MaxAge: int(admin.SessionDuration.Seconds()),
		HttpOnly: false, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteStrictMode,
	})
}

func (s *Server) clearAuthCookies(writer http.ResponseWriter) {
	for _, cookie := range []*http.Cookie{
		{Name: sessionCookieName, Path: "/api/admin", HttpOnly: true},
		{Name: csrfCookieName, Path: "/"},
	} {
		cookie.Value = ""
		cookie.MaxAge = -1
		cookie.Expires = time.Unix(1, 0)
		cookie.Secure = s.cfg.CookieSecure
		cookie.SameSite = http.SameSiteStrictMode
		http.SetCookie(writer, cookie)
	}
}

func sessionFromContext(ctx context.Context) admin.Session {
	return ctx.Value(sessionContextKey).(admin.Session)
}

func RequestID(ctx context.Context) string {
	value, _ := ctx.Value(requestIDContextKey).(string)
	return value
}

func (s *Server) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		buffer := make([]byte, 16)
		if _, err := rand.Read(buffer); err != nil {
			writeError(writer, http.StatusInternalServerError, "internal_error", "服务暂时不可用")
			return
		}
		requestID := hex.EncodeToString(buffer)
		writer.Header().Set("X-Request-ID", requestID)
		ctx := context.WithValue(request.Context(), requestIDContextKey, requestID)
		next.ServeHTTP(writer, request.WithContext(ctx))
	})
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("X-Content-Type-Options", "nosniff")
		writer.Header().Set("X-Frame-Options", "DENY")
		writer.Header().Set("Referrer-Policy", "no-referrer")
		writer.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		if strings.HasPrefix(request.URL.Path, "/api/") {
			writer.Header().Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(writer, request)
	})
}

func (s *Server) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				s.logger.Error("http panic", "requestId", RequestID(request.Context()), "panic", fmt.Sprint(recovered))
				writeError(writer, http.StatusInternalServerError, "internal_error", "服务暂时不可用")
			}
		}()
		next.ServeHTTP(writer, request)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (writer *statusWriter) WriteHeader(status int) {
	writer.status = status
	writer.ResponseWriter.WriteHeader(status)
}

func (s *Server) accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		started := time.Now()
		wrapped := &statusWriter{ResponseWriter: writer, status: http.StatusOK}
		next.ServeHTTP(wrapped, request)
		duration := time.Since(started)

		// 健康检查探针每 10 分钟一次且由监控发出，成功时无诊断价值。
		// 体检时 journald 里最新的条目全是 /api/health/ready，故降到 Debug。
		// 只有探针失败（>=400）才需要 Warn 级别留痕。
		if isHealthProbePath(request.URL.Path) && wrapped.status < http.StatusBadRequest {
			s.logger.Debug("http request", "requestId", RequestID(request.Context()), "method", request.Method,
				"path", request.URL.Path, "status", wrapped.status, "durationMs", duration.Milliseconds())
			return
		}

		s.logger.Info("http request", "requestId", RequestID(request.Context()), "method", request.Method,
			"path", redactedLogPath(request.URL.Path), "status", wrapped.status, "durationMs", duration.Milliseconds())
		if duration > 2*time.Second && (strings.HasPrefix(request.URL.Path, "/api/") || strings.HasPrefix(request.URL.Path, "/auth/")) {
			s.logger.Warn("slow dynamic request", "requestId", RequestID(request.Context()), "method", request.Method,
				"path", redactedLogPath(request.URL.Path), "status", wrapped.status, "durationMs", duration.Milliseconds())
		}
	})
}

// isHealthProbePath 判断是否为健康检查探针路径。
// 这些路径不含用户标识，无需走 redactedLogPath。
func isHealthProbePath(path string) bool {
	return path == "/api/health" || strings.HasPrefix(path, "/api/health/")
}

func redactedLogPath(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) >= 4 && ((parts[1] == "auth" && parts[2] == "ticket") || (parts[1] == "api" && parts[2] == "deliveries" && parts[3] != "")) {
		parts[3] = "{redacted}"
	}
	return strings.Join(parts, "/")
}

func decodeJSON(writer http.ResponseWriter, request *http.Request, destination any, limit int64) error {
	request.Body = http.MaxBytesReader(writer, request.Body, limit)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return fmt.Errorf("multiple JSON values")
		}
		return err
	}
	return nil
}

func writeJSON(writer http.ResponseWriter, status int, payload any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(payload)
}

func writeError(writer http.ResponseWriter, status int, code, message string) {
	writeJSON(writer, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}
