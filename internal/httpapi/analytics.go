package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"tools.jackssybin.cn/tools/internal/analytics"
	"tools.jackssybin.cn/tools/internal/auth"
)

type analyticsEventRequest struct {
	Name     string `json:"name"`
	Resource string `json:"resource"`
	Entry    string `json:"entry"`
	Channel  string `json:"channel"`
}

func (s *Server) trackEvent(writer http.ResponseWriter, request *http.Request) {
	var input analyticsEventRequest
	if err := decodeJSON(writer, request, &input, 4096); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "事件格式不正确")
		return
	}
	visitorToken := cookieValue(request, browserCookieName)
	if visitorToken == "" {
		visitorToken = cookieValue(request, userCookieName)
	}
	if visitorToken == "" {
		var err error
		visitorToken, err = auth.RandomToken()
		if err != nil {
			writeError(writer, http.StatusInternalServerError, "internal_error", "暂时无法记录事件")
			return
		}
		s.setBrowserCookie(writer, visitorToken)
	}
	err := s.analytics.Track(request.Context(), analytics.EventInput{
		Name: input.Name, Resource: input.Resource, Entry: input.Entry, Channel: input.Channel, VisitorToken: visitorToken,
	})
	if err != nil {
		switch {
		case errors.Is(err, analytics.ErrInvalidEvent):
			writeError(writer, http.StatusBadRequest, "invalid_event", "事件名称或维度不在允许范围内")
		case errors.Is(err, analytics.ErrResourceUnavailable):
			writeError(writer, http.StatusNotFound, "resource_unavailable", "资源不存在或尚未发布")
		default:
			writeError(writer, http.StatusInternalServerError, "internal_error", "暂时无法记录事件")
		}
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{"status": "accepted"})
}

func (s *Server) analyticsReport(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	report, err := s.analytics.Report(request.Context(), analytics.Filter{
		From: query.Get("from"), To: query.Get("to"), Resource: strings.TrimSpace(query.Get("resource")),
		Entry: strings.TrimSpace(query.Get("entry")), Channel: strings.TrimSpace(query.Get("channel")),
	})
	if err != nil {
		if errors.Is(err, analytics.ErrInvalidRange) || errors.Is(err, analytics.ErrInvalidEvent) {
			writeError(writer, http.StatusBadRequest, "invalid_filter", "日期范围或筛选条件不正确")
			return
		}
		writeError(writer, http.StatusInternalServerError, "internal_error", "暂时无法生成报表")
		return
	}
	writeJSON(writer, http.StatusOK, report)
}
