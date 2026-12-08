package wechat

import (
	"context"
	"encoding/base64"
	"encoding/xml"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"tools.jackssybin.cn/tools/internal/analytics"
	"tools.jackssybin.cn/tools/internal/auth"
	"tools.jackssybin.cn/tools/internal/database"
)

func TestEncryptedPairingCallbackAndIdempotency(t *testing.T) {
	ctx := context.Background()
	service, db := newWeChatTestService(t)
	pairing, err := service.auth.CreatePairing(ctx, "", "life", analytics.Attribution{})
	if err != nil {
		t.Fatal(err)
	}
	message := Message{ToUserName: "gh_test", FromUserName: "raw-openid", CreateTime: time.Now().Unix(), MsgType: "text", Content: pairing.Code, MsgId: "123456"}
	body, values := encryptedRequest(t, service, message)
	response := handleEncryptedRequest(t, service, body, values)
	if !strings.Contains(response, "配对成功") {
		t.Fatalf("unexpected response: %s", response)
	}
	repeated := handleEncryptedRequest(t, service, body, values)
	if repeated != response {
		t.Fatal("duplicate callback did not return the original response")
	}
	var users, receipts int
	if err := db.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM visitor_users").Scan(&users); err != nil {
		t.Fatal(err)
	}
	if err := db.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM wechat_message_receipts").Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if users != 1 || receipts != 1 {
		t.Fatalf("users = %d, receipts = %d", users, receipts)
	}
	loggedIn, err := service.auth.PollPairing(ctx, pairing.ID, pairing.BrowserToken)
	if err != nil || loggedIn.Status != "logged_in" {
		t.Fatalf("poll = %+v, %v", loggedIn, err)
	}
}

func TestResourceKeywordAndManualCodeCallbacks(t *testing.T) {
	ctx := context.Background()
	service, _ := newWeChatTestService(t)
	message := Message{ToUserName: "gh_test", FromUserName: "raw-openid", CreateTime: time.Now().Unix(), MsgType: "text", Content: "生活", MsgId: "2001"}
	body, values := encryptedRequest(t, service, message)
	response := handleEncryptedRequest(t, service, body, values)
	match := regexp.MustCompile(`/auth/ticket/([A-Za-z0-9_-]+)`).FindStringSubmatch(response)
	if len(match) != 2 {
		t.Fatalf("ticket link missing: %s", response)
	}
	result, err := service.auth.RedeemTicket(ctx, match[1], "")
	if err != nil || result.Status != "logged_in" {
		t.Fatalf("ticket login = %+v, %v", result, err)
	}
	message.MsgId = "2002"
	message.Content = "登录"
	body, values = encryptedRequest(t, service, message)
	response = handleEncryptedRequest(t, service, body, values)
	code := regexp.MustCompile(`手动验证码：(\d{6})`).FindStringSubmatch(response)
	if len(code) != 2 {
		t.Fatalf("manual code missing: %s", response)
	}
	manual, err := service.auth.RedeemManual(ctx, "", code[1])
	if err != nil || manual.Status != "logged_in" {
		t.Fatalf("manual login = %+v, %v", manual, err)
	}
}

func TestSubscribeAndSecureGETVerification(t *testing.T) {
	service, db := newWeChatTestService(t)
	echo, err := encryptMessage(service.aesKey, []byte("echo-value"), service.cfg.AppID)
	if err != nil {
		t.Fatal(err)
	}
	timestamp := strconv.FormatInt(service.now().Unix(), 10)
	values := url.Values{
		"timestamp": {timestamp}, "nonce": {"nonce"}, "echostr": {echo}, "encrypt_type": {"aes"},
		"msg_signature": {messageSignature(service.cfg.Token, timestamp, "nonce", echo)},
	}
	verified, err := service.VerifyGET(values)
	if err != nil || verified != "echo-value" {
		t.Fatalf("GET verification = %q, %v", verified, err)
	}
	values.Set("msg_signature", "invalid")
	if _, err := service.VerifyGET(values); err == nil {
		t.Fatal("invalid GET signature must be rejected")
	}
	message := Message{ToUserName: "gh_test", FromUserName: "new-subscriber", CreateTime: time.Now().Unix(), MsgType: "event", Event: "subscribe"}
	body, requestValues := encryptedRequest(t, service, message)
	response := handleEncryptedRequest(t, service, body, requestValues)
	if !strings.Contains(response, "欢迎关注") {
		t.Fatalf("unexpected welcome: %s", response)
	}
	var users int
	if err := db.SQL.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM visitor_users").Scan(&users); err != nil {
		t.Fatal(err)
	}
	if users != 0 {
		t.Fatal("subscribe alone must not create a verified user")
	}
}

func TestInitialPlainGETVerificationWorksWithSafeModeEnabled(t *testing.T) {
	service, _ := newWeChatTestService(t)
	timestamp := strconv.FormatInt(service.now().Unix(), 10)
	values := url.Values{
		"timestamp": {timestamp}, "nonce": {"initial-nonce"}, "echostr": {"initial-echo"},
		"signature": {messageSignature(service.cfg.Token, timestamp, "initial-nonce")},
	}
	verified, err := service.VerifyGET(values)
	if err != nil || verified != "initial-echo" {
		t.Fatalf("initial GET verification = %q, %v", verified, err)
	}
	values.Set("signature", "invalid")
	if _, err := service.VerifyGET(values); err == nil {
		t.Fatal("invalid initial GET signature must be rejected")
	}
}

func TestDecryptedAppIDMismatchIsRejected(t *testing.T) {
	service, _ := newWeChatTestService(t)
	encrypted, err := encryptMessage(service.aesKey, []byte("message"), "another-app")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decryptMessage(service.aesKey, encrypted, service.cfg.AppID); err == nil {
		t.Fatal("AppID mismatch must be rejected")
	}
}

func encryptedRequest(t *testing.T, service *Service, message Message) ([]byte, url.Values) {
	t.Helper()
	plaintext, err := xml.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	encrypted, err := encryptMessage(service.aesKey, plaintext, service.cfg.AppID)
	if err != nil {
		t.Fatal(err)
	}
	outer, err := xml.Marshal(outerMessage{ToUserName: service.cfg.OriginalID, Encrypt: encrypted})
	if err != nil {
		t.Fatal(err)
	}
	timestamp := strconv.FormatInt(service.now().Unix(), 10)
	nonce := "request-nonce-" + message.MsgId
	return outer, url.Values{
		"timestamp": {timestamp}, "nonce": {nonce}, "encrypt_type": {"aes"},
		"msg_signature": {messageSignature(service.cfg.Token, timestamp, nonce, encrypted)},
	}
}

func handleEncryptedRequest(t *testing.T, service *Service, body []byte, values url.Values) string {
	t.Helper()
	response, err := service.HandlePOST(context.Background(), body, values)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(response), "<?xml") || !strings.Contains(string(response), "<Encrypt><![CDATA[") || !strings.Contains(string(response), "<MsgSignature><![CDATA[") || !strings.Contains(string(response), "<Nonce><![CDATA[") {
		t.Fatalf("response does not match official encrypted XML format: %s", response)
	}
	var outer encryptedReply
	if err := xml.Unmarshal(response, &outer); err != nil {
		t.Fatal(err)
	}
	plaintext, err := decryptMessage(service.aesKey, outer.Encrypt, service.cfg.AppID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(plaintext), "<Content><![CDATA[") || !strings.Contains(string(plaintext), "<MsgType><![CDATA[text]]></MsgType>") {
		t.Fatalf("plaintext response does not match official text XML format: %s", plaintext)
	}
	return string(plaintext)
}

func newWeChatTestService(t *testing.T) (*Service, *database.DB) {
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
	authStore, err := auth.NewStore(db, "test-identity-secret-with-32-characters", "test-code-secret-with-at-least-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	key := base64.RawStdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	service, err := New(authStore, db, Config{
		Enabled: true, SafeMode: true, Token: "test-token", EncodingAESKey: key,
		AppID: "wx-test-app", OriginalID: "gh_test", BaseURL: "https://tools.jackssybin.cn",
	}, "test-receipt-encryption-secret-with-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return time.Unix(1793260000, 0).UTC() }
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = db.SQL.ExecContext(ctx, `INSERT INTO resources(
		slug, resource_type, title, detail, status, download_policy, resource_keyword,
		source_name, source_url, license_name, license_url, created_at, updated_at
	) VALUES ('life', 'book', '人生指南', '详情', 'published', 'wechat', '生活', 'source', 'https://example.com', 'CC BY 4.0', 'https://example.com/license', ?, ?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	return service, db
}
