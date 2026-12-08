package httpapi

import (
	"errors"
	"html/template"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"tools.jackssybin.cn/tools/internal/analytics"
	"tools.jackssybin.cn/tools/internal/delivery"
)

type deliveryRequest struct {
	Resource string `json:"resource"`
	Kind     string `json:"kind"`
	FileID   int64  `json:"fileId"`
	Entry    string `json:"entry"`
	Channel  string `json:"channel"`
}

func (s *Server) createDelivery(writer http.ResponseWriter, request *http.Request) {
	if s.delivery == nil {
		writeError(writer, http.StatusServiceUnavailable, "not_configured", "交付服务尚未配置")
		return
	}
	var input deliveryRequest
	if err := decodeJSON(writer, request, &input, 4096); err != nil || len(input.Resource) > 64 || input.FileID < 0 {
		writeError(writer, http.StatusBadRequest, "invalid_request", "交付请求格式不正确")
		return
	}
	attribution, attributionErr := analytics.NewAttribution(input.Entry, input.Channel)
	if attributionErr != nil {
		writeError(writer, http.StatusBadRequest, "invalid_attribution", "来源渠道格式不正确")
		return
	}
	grant, err := s.delivery.Issue(request.Context(), cookieValue(request, userCookieName), strings.TrimSpace(input.Resource), input.Kind, input.FileID, attribution)
	if err != nil {
		s.writeDeliveryError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"delivery": grant})
}

func (s *Server) downloadFile(writer http.ResponseWriter, request *http.Request) {
	if s.delivery == nil {
		writeError(writer, http.StatusServiceUnavailable, "not_configured", "交付服务尚未配置")
		return
	}
	file, err := s.delivery.ExchangeFile(request.Context(), request.PathValue("token"), cookieValue(request, userCookieName))
	if err != nil {
		s.writeDeliveryError(writer, err)
		return
	}
	writer.Header().Set("Cache-Control", "private, no-store")
	writer.Header().Set("Content-Type", fileContentType(file.Format))
	if disposition := mime.FormatMediaType("attachment", map[string]string{"filename": file.DisplayName}); disposition != "" {
		writer.Header().Set("Content-Disposition", disposition)
	}
	if s.cfg.Environment == "production" {
		writer.Header().Set("X-Accel-Redirect", "/protected/"+filepath.Base(file.StorageKey))
		return
	}
	if file.StorageKey != filepath.Base(file.StorageKey) {
		writeError(writer, http.StatusInternalServerError, "internal_error", "文件路径不正确")
		return
	}
	http.ServeFile(writer, request, filepath.Join(s.cfg.FilesDir, file.StorageKey))
}

func (s *Server) openCloudDrive(writer http.ResponseWriter, request *http.Request) {
	if s.delivery == nil {
		writeError(writer, http.StatusServiceUnavailable, "not_configured", "交付服务尚未配置")
		return
	}
	cloud, err := s.delivery.OpenCloud(request.Context(), request.PathValue("token"), cookieValue(request, userCookieName))
	if err != nil {
		s.writeDeliveryError(writer, err)
		return
	}
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	page := template.Must(template.New("cloud").Parse(`<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="robots" content="noindex,nofollow"><title>正在打开网盘｜日拱资料馆</title><link rel="stylesheet" href="/styles.css"><script src="/assets/cloud.js" defer></script></head><body><main class="shell"><section class="download-panel"><p class="eyebrow">CLOUD DRIVE DELIVERY</p><h1>正在打开{{.Platform}}</h1><p>即将前往第三方网盘，请根据页面提示保存资料。</p>{{if .ExtractionCode}}<p>提取码：<code id="extraction-code" class="keyword">{{.ExtractionCode}}</code></p>{{end}}<p><a id="cloud-link" class="button" href="{{.ShareURL}}" rel="noopener noreferrer">打开网盘</a></p><p class="muted">自动打开不代表已保存或已完成平台拉新。如果未自动跳转，请点击上方按钮。</p></section></main></body></html>`))
	if err := page.Execute(writer, cloud.Config); err != nil {
		s.logger.Error("render cloud delivery", "error", err)
	}
}

func (s *Server) writeDeliveryError(writer http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, delivery.ErrUnauthorized):
		writeError(writer, http.StatusUnauthorized, "authentication_required", "请先完成公众号验证")
	case errors.Is(err, delivery.ErrInvalidGrant):
		writeError(writer, http.StatusGone, "grant_expired", "交付授权已使用或已过期，请重新获取")
	case errors.Is(err, delivery.ErrUnavailable):
		writeError(writer, http.StatusNotFound, "delivery_unavailable", "资源已下架、暂停或未配置此交付方式")
	default:
		writeError(writer, http.StatusInternalServerError, "internal_error", "交付服务暂时不可用")
	}
}

func fileContentType(format string) string {
	return map[string]string{
		"pdf": "application/pdf", "epub": "application/epub+zip", "html": "text/html; charset=utf-8",
		"md": "text/markdown; charset=utf-8", "zip": "application/zip", "apkg": "application/octet-stream",
		"docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"csv":  "text/csv; charset=utf-8", "txt": "text/plain; charset=utf-8",
	}[format]
}
