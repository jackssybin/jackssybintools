package httpapi

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"tools.jackssybin.cn/tools/internal/auth"
	"tools.jackssybin.cn/tools/internal/wechat"
)

func TestCompleteWeChatPairingTicketAndDeliveryFlow(t *testing.T) {
	server, _ := newDeliveryHTTPTestServer(t)
	enablePlainWeChat(t, server)
	authHTTPRequest(t, server, http.MethodPost, "/api/auth/pairings", `{"resource":"life","entry":"invalid entry"}`, nil, http.StatusBadRequest)
	created := authHTTPRequest(t, server, http.MethodPost, "/api/auth/pairings", `{"resource":"life","entry":"bilibili","channel":"video_20261122_papermorph"}`, nil, http.StatusCreated)
	var pairingPayload struct {
		Pairing auth.Pairing `json:"pairing"`
	}
	decodeResourceResponse(t, created, &pairingPayload)
	browserCookie := findAuthCookie(created.Result().Cookies(), browserCookieName)
	callback := plainTextCallback(pairingPayload.Pairing.Code, "1001")
	response := authHTTPRequest(t, server, http.MethodPost, callback.Path, callback.Body, nil, http.StatusOK)
	if !strings.Contains(response.Body.String(), "配对成功") {
		t.Fatalf("unexpected pairing callback: %s", response.Body.String())
	}
	repeated := authHTTPRequest(t, server, http.MethodPost, callback.Path, callback.Body, nil, http.StatusOK)
	if repeated.Body.String() != response.Body.String() {
		t.Fatal("duplicate callback response changed")
	}
	polled := authHTTPRequest(t, server, http.MethodGet, "/api/auth/pairings/"+idString(pairingPayload.Pairing.ID), "", []*http.Cookie{browserCookie}, http.StatusOK)
	userCookie := findAuthCookie(polled.Result().Cookies(), userCookieName)
	fileGrant := authHTTPRequest(t, server, http.MethodPost, "/api/deliveries", `{"resource":"life","kind":"file","entry":"bilibili","channel":"video_20261122_papermorph"}`, []*http.Cookie{userCookie}, http.StatusCreated)
	var deliveryPayload struct {
		Delivery struct {
			URL string `json:"url"`
		} `json:"delivery"`
	}
	decodeResourceResponse(t, fileGrant, &deliveryPayload)
	download := authHTTPRequest(t, server, http.MethodGet, deliveryPayload.Delivery.URL, "", []*http.Cookie{userCookie}, http.StatusOK)
	if download.Body.String() != "book contents" {
		t.Fatalf("download = %q", download.Body.String())
	}

	keywordCallback := plainTextCallback("生活", "1002")
	ticketResponse := authHTTPRequest(t, server, http.MethodPost, keywordCallback.Path, keywordCallback.Body, nil, http.StatusOK)
	match := regexp.MustCompile(`/auth/ticket/([A-Za-z0-9_-]+)`).FindStringSubmatch(ticketResponse.Body.String())
	if len(match) != 2 {
		t.Fatalf("ticket response = %s", ticketResponse.Body.String())
	}
	authHTTPRequest(t, server, http.MethodGet, "/auth/ticket/"+match[1], "", nil, http.StatusOK)
	ticketBody, _ := json.Marshal(ticketRequest{Token: match[1]})
	ticketLogin := authHTTPRequest(t, server, http.MethodPost, "/api/auth/ticket", string(ticketBody), nil, http.StatusOK)
	ticketCookie := findAuthCookie(ticketLogin.Result().Cookies(), userCookieName)
	cloudGrant := authHTTPRequest(t, server, http.MethodPost, "/api/deliveries", `{"resource":"life","kind":"cloud_drive"}`, []*http.Cookie{ticketCookie}, http.StatusCreated)
	decodeResourceResponse(t, cloudGrant, &deliveryPayload)
	cloudPage := authHTTPRequest(t, server, http.MethodGet, deliveryPayload.Delivery.URL, "", []*http.Cookie{ticketCookie}, http.StatusOK)
	if !strings.Contains(cloudPage.Body.String(), "https://pan.baidu.com/s/private-share") {
		t.Fatalf("cloud page = %s", cloudPage.Body.String())
	}

	if _, err := server.db.SQL.ExecContext(context.Background(), "UPDATE resource_deliveries SET reply_mode = 'direct' WHERE kind = 'cloud_drive'"); err != nil {
		t.Fatal(err)
	}
	directCallback := plainTextCallback("生活", "1003")
	directResponse := authHTTPRequest(t, server, http.MethodPost, directCallback.Path, directCallback.Body, nil, http.StatusOK)
	if !strings.Contains(directResponse.Body.String(), "https://pan.baidu.com/s/private-share") || strings.Contains(directResponse.Body.String(), "/auth/ticket/") {
		t.Fatalf("direct cloud response = %s", directResponse.Body.String())
	}
	var tickets int
	if err := server.db.SQL.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM one_time_tickets").Scan(&tickets); err != nil {
		t.Fatal(err)
	}
	if tickets != 1 {
		t.Fatalf("direct cloud reply created a ticket: %d", tickets)
	}
	expectedEvents := map[string]int{
		"wechat_pair_start": 1, "wechat_pair_success": 1, "login": 3, "wechat_link_open": 1,
		"download_authorized": 2, "download_result": 1, "cloud_link_click": 1, "cloud_delivery_sent": 1,
	}
	for name, expected := range expectedEvents {
		var count int
		if err := server.db.SQL.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM analytics_events WHERE event_name = ?", name).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != expected {
			t.Fatalf("event %s count = %d, want %d", name, count, expected)
		}
	}
	var attributedEvents int
	if err := server.db.SQL.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM analytics_events
		WHERE entry = 'bilibili' AND channel = 'video_20261122_papermorph'
		AND event_name IN ('wechat_pair_start', 'wechat_pair_success', 'login', 'download_authorized', 'download_result')`).Scan(&attributedEvents); err != nil {
		t.Fatal(err)
	}
	if attributedEvents != 5 {
		t.Fatalf("fully attributed events = %d, want 5", attributedEvents)
	}
}

type plainCallback struct {
	Path string
	Body string
}

func plainTextCallback(content, messageID string) plainCallback {
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := "nonce-" + messageID
	parts := []string{"test-token", timestamp, nonce}
	sort.Strings(parts)
	signature := sha1.Sum([]byte(strings.Join(parts, "")))
	values := url.Values{"timestamp": {timestamp}, "nonce": {nonce}, "signature": {hex.EncodeToString(signature[:])}}
	body := fmt.Sprintf(`<xml><ToUserName>gh_test</ToUserName><FromUserName>integration-openid</FromUserName><CreateTime>%d</CreateTime><MsgType>text</MsgType><Content>%s</Content><MsgId>%s</MsgId></xml>`, time.Now().Unix(), content, messageID)
	return plainCallback{Path: "/api/wechat/callback?" + values.Encode(), Body: body}
}

func enablePlainWeChat(t *testing.T, server *Server) {
	t.Helper()
	service, err := wechat.New(server.wechat.Auth(), server.db, wechat.Config{
		Enabled: true, SafeMode: false, Token: "test-token", AppID: "wx-test-app", OriginalID: "gh_test", BaseURL: "http://tools.test",
	}, "test-receipt-encryption-secret-with-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	service.SetCloudResolver(server.delivery)
	server.SetWeChat(service)
}
