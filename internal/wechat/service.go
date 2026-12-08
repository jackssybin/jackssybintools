package wechat

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"tools.jackssybin.cn/tools/internal/analytics"
	"tools.jackssybin.cn/tools/internal/auth"
	"tools.jackssybin.cn/tools/internal/database"
)

var (
	ErrDisabled         = errors.New("wechat callback is disabled")
	ErrInvalidSignature = errors.New("invalid wechat signature")
	ErrInvalidMessage   = errors.New("invalid wechat message")
)

type Config struct {
	Enabled        bool
	SafeMode       bool
	Token          string
	EncodingAESKey string
	AppID          string
	OriginalID     string
	BaseURL        string
}

type Service struct {
	auth          *auth.Store
	db            *database.DB
	cfg           Config
	aesKey        []byte
	receiptSecret []byte
	now           func() time.Time
	cloudResolver interface {
		ResolveDirectCloud(context.Context, string) (string, string, string, bool, error)
	}
}

type Message struct {
	XMLName      xml.Name `xml:"xml"`
	ToUserName   string   `xml:"ToUserName"`
	FromUserName string   `xml:"FromUserName"`
	CreateTime   int64    `xml:"CreateTime"`
	MsgType      string   `xml:"MsgType"`
	Content      string   `xml:"Content"`
	MsgId        string   `xml:"MsgId"`
	Event        string   `xml:"Event"`
}

type outerMessage struct {
	XMLName    xml.Name `xml:"xml"`
	ToUserName string   `xml:"ToUserName"`
	Encrypt    string   `xml:"Encrypt"`
}

type encryptedReply struct {
	XMLName      xml.Name `xml:"xml"`
	Encrypt      string   `xml:"Encrypt"`
	MsgSignature string   `xml:"MsgSignature"`
	TimeStamp    int64    `xml:"TimeStamp"`
	Nonce        string   `xml:"Nonce"`
}

func New(store *auth.Store, db *database.DB, cfg Config, receiptSecret string) (*Service, error) {
	if len(receiptSecret) < 32 {
		return nil, fmt.Errorf("receipt encryption secret must contain at least 32 characters")
	}
	service := &Service{auth: store, db: db, cfg: cfg, receiptSecret: []byte(receiptSecret), now: time.Now}
	if !cfg.Enabled {
		return service, nil
	}
	if cfg.Token == "" || cfg.AppID == "" || cfg.OriginalID == "" {
		return nil, fmt.Errorf("WeChat Token, AppID and OriginalID are required")
	}
	parsed, err := url.Parse(cfg.BaseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || parsed.Path != "" {
		return nil, fmt.Errorf("WeChat callback base URL is invalid")
	}
	if cfg.SafeMode {
		service.aesKey, err = decodeAESKey(cfg.EncodingAESKey)
		if err != nil {
			return nil, err
		}
	}
	return service, nil
}

func (s *Service) Auth() *auth.Store {
	return s.auth
}

func (s *Service) CallbackEnabled() bool {
	return s.cfg.Enabled
}

func (s *Service) SetCloudResolver(resolver interface {
	ResolveDirectCloud(context.Context, string) (string, string, string, bool, error)
}) {
	s.cloudResolver = resolver
}

func (s *Service) VerifyGET(values url.Values) (string, error) {
	if !s.cfg.Enabled {
		return "", ErrDisabled
	}
	timestamp, nonce, echo := values.Get("timestamp"), values.Get("nonce"), values.Get("echostr")
	if echo == "" {
		return "", ErrInvalidMessage
	}
	if err := s.validateRequest(timestamp, nonce); err != nil {
		return "", err
	}
	if values.Get("encrypt_type") == "aes" {
		if !s.cfg.SafeMode || !validSignature(messageSignature(s.cfg.Token, timestamp, nonce, echo), values.Get("msg_signature")) {
			return "", ErrInvalidSignature
		}
		plaintext, err := decryptMessage(s.aesKey, echo, s.cfg.AppID)
		return string(plaintext), err
	}
	if !validSignature(messageSignature(s.cfg.Token, timestamp, nonce), values.Get("signature")) {
		return "", ErrInvalidSignature
	}
	return echo, nil
}

func (s *Service) HandlePOST(ctx context.Context, body []byte, values url.Values) ([]byte, error) {
	if !s.cfg.Enabled {
		return nil, ErrDisabled
	}
	timestamp, nonce := values.Get("timestamp"), values.Get("nonce")
	if err := s.validateRequest(timestamp, nonce); err != nil {
		return nil, err
	}
	var outer outerMessage
	if err := xml.Unmarshal(body, &outer); err != nil || outer.ToUserName != s.cfg.OriginalID {
		return nil, ErrInvalidMessage
	}
	plaintext := body
	safe := values.Get("encrypt_type") == "aes" || values.Get("msg_signature") != ""
	if safe {
		if !s.cfg.SafeMode || outer.Encrypt == "" || !validSignature(messageSignature(s.cfg.Token, timestamp, nonce, outer.Encrypt), values.Get("msg_signature")) {
			return nil, ErrInvalidSignature
		}
		decrypted, err := decryptMessage(s.aesKey, outer.Encrypt, s.cfg.AppID)
		if err != nil {
			return nil, err
		}
		plaintext = decrypted
	} else {
		if s.cfg.SafeMode || !validSignature(messageSignature(s.cfg.Token, timestamp, nonce), values.Get("signature")) {
			return nil, ErrInvalidSignature
		}
	}
	var message Message
	if err := xml.Unmarshal(plaintext, &message); err != nil || message.ToUserName != s.cfg.OriginalID || message.FromUserName == "" {
		return nil, ErrInvalidMessage
	}
	response, err := s.processWithReceipt(ctx, &message, s.receiptHash("nonce", timestamp+nonce))
	if err != nil {
		return nil, err
	}
	if response == "" {
		return []byte("success"), nil
	}
	if !safe {
		return []byte(response), nil
	}
	encrypted, err := encryptMessage(s.aesKey, []byte(response), s.cfg.AppID)
	if err != nil {
		return nil, err
	}
	responseNonce, err := randomNonce()
	if err != nil {
		return nil, err
	}
	responseTimestamp := s.now().UTC().Unix()
	responseSignature := messageSignature(s.cfg.Token, strconv.FormatInt(responseTimestamp, 10), responseNonce, encrypted)
	encoded := fmt.Sprintf("<xml><Encrypt><![CDATA[%s]]></Encrypt><MsgSignature><![CDATA[%s]]></MsgSignature><TimeStamp>%d</TimeStamp><Nonce><![CDATA[%s]]></Nonce></xml>", encrypted, responseSignature, responseTimestamp, responseNonce)
	return []byte(encoded), nil
}

func (s *Service) processWithReceipt(ctx context.Context, message *Message, nonceHash string) (string, error) {
	key := message.MsgType + ":" + message.MsgId
	if message.MsgId == "" {
		key = fmt.Sprintf("event:%s:%d:%s:%s:%s", message.FromUserName, message.CreateTime, message.MsgType, message.Event, message.Content)
	}
	receiptHash := s.receiptHash("message", key)
	now := s.now().UTC()
	var response string
	err := s.db.WithWriteTx(ctx, func(tx *sql.Tx) error {
		var ciphertext, existingNonce string
		err := tx.QueryRowContext(ctx, "SELECT response_ciphertext, nonce_hash FROM wechat_message_receipts WHERE receipt_hash = ?", receiptHash).Scan(&ciphertext, &existingNonce)
		if err == nil {
			plaintext, err := s.openReceipt(ciphertext)
			if err != nil {
				return err
			}
			response = plaintext
			return nil
		}
		if err != sql.ErrNoRows {
			return err
		}
		text, err := s.route(ctx, tx, message)
		if err != nil {
			return err
		}
		response, err = textReply(message, text)
		if err != nil {
			return err
		}
		ciphertext, err = s.sealReceipt(response)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO wechat_message_receipts
			(receipt_hash, nonce_hash, response_ciphertext, expires_at, created_at) VALUES (?, ?, ?, ?, ?)`,
			receiptHash, nonceHash, ciphertext, now.Add(24*time.Hour).Format(time.RFC3339Nano), now.Format(time.RFC3339Nano)); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM wechat_message_receipts WHERE expires_at <= ?", now.Format(time.RFC3339Nano))
		return err
	})
	return response, err
}

func (s *Service) route(ctx context.Context, tx *sql.Tx, message *Message) (string, error) {
	if message.MsgType == "event" {
		if message.Event == "subscribe" {
			return s.setting(ctx, tx, "wechat.welcome")
		}
		return "", nil
	}
	if message.MsgType != "text" {
		return s.setting(ctx, tx, "wechat.default")
	}
	content := strings.TrimSpace(message.Content)
	subject := s.auth.SubjectHash(s.cfg.AppID, message.FromUserName)
	if regexp.MustCompile(`^\d{6}$`).MatchString(content) {
		if err := s.auth.PairWithCodeTx(ctx, tx, subject, content); err != nil {
			if errors.Is(err, auth.ErrInvalidCode) {
				if eventErr := analytics.InsertTx(ctx, tx, analytics.Event{Name: "wechat_code_error", Entry: "wechat", VisitorHash: subject}, s.now().UTC()); eventErr != nil {
					return "", eventErr
				}
				return "验证码无效或已过期，请回到原资源页重新获取后再发送。", nil
			}
			return "", err
		}
		return "配对成功，请返回原网页，网站会自动继续登录和资料交付。若页面没有反应，请刷新原页面。", nil
	}
	if s.cloudResolver != nil {
		platform, shareURL, extractionCode, found, err := s.cloudResolver.ResolveDirectCloud(ctx, content)
		if err != nil {
			return "", err
		}
		if found {
			var resourceID int64
			var resourceSlug, channel string
			if err := tx.QueryRowContext(ctx, `SELECT r.id, r.slug, c.channel FROM resources r
				JOIN resource_versions v ON v.id = r.current_version_id
				JOIN resource_deliveries d ON d.version_id = v.id AND d.kind = 'cloud_drive' AND d.status = 'active' AND d.reply_mode = 'direct'
				JOIN cloud_drive_configs c ON c.delivery_id = d.id AND c.status = 'active'
				WHERE r.resource_keyword = ? COLLATE NOCASE AND r.status = 'published' AND r.download_policy != 'paused'`, content).Scan(&resourceID, &resourceSlug, &channel); err != nil {
				return "", err
			}
			if err := analytics.InsertTx(ctx, tx, analytics.Event{
				Name: "cloud_delivery_sent", ResourceID: resourceID, ResourceSlug: resourceSlug, Entry: "wechat", Channel: channel, VisitorHash: subject,
			}, s.now().UTC()); err != nil {
				return "", err
			}
			reply := fmt.Sprintf("%s资料地址：%s", platform, shareURL)
			if extractionCode != "" {
				reply += "，提取码：" + extractionCode
			}
			return reply + "。请尽快保存；本站只能确认已生成回复，不能据此判断是否完成网盘拉新。", nil
		}
	}
	ticket, err := s.auth.CreateTicketTx(ctx, tx, subject, content)
	if err == nil {
		return fmt.Sprintf("《%s》获取入口（10 分钟内有效）：%s/auth/ticket/%s。打开后会自动登录并继续下载。", ticket.ResourceTitle, strings.TrimRight(s.cfg.BaseURL, "/"), ticket.Token), nil
	}
	if !errors.Is(err, auth.ErrResourceUnavailable) {
		if errors.Is(err, auth.ErrRateLimited) {
			return "操作过于频繁，请稍后再试。", nil
		}
		return "", err
	}
	if content == "登录" || content == "验证码" {
		code, err := s.auth.CreateManualCodeTx(ctx, tx, subject)
		if err != nil {
			if errors.Is(err, auth.ErrRateLimited) {
				return "验证码获取过于频繁，请稍后再试。", nil
			}
			return "", err
		}
		return fmt.Sprintf("手动验证码：%s，10 分钟内有效。请回到网站输入此验证码，不要将验证码发给他人。", code), nil
	}
	var ruleType, reply string
	err = tx.QueryRowContext(ctx, "SELECT rule_type, reply_text FROM wechat_reply_rules WHERE keyword = ? COLLATE NOCASE AND status = 'active'", content).Scan(&ruleType, &reply)
	if err == nil {
		return reply, nil
	}
	if err != sql.ErrNoRows {
		return "", err
	}
	return s.setting(ctx, tx, "wechat.default")
}

func (s *Service) setting(ctx context.Context, tx *sql.Tx, key string) (string, error) {
	var value string
	if err := tx.QueryRowContext(ctx, "SELECT value FROM system_settings WHERE key = ?", key).Scan(&value); err != nil {
		return "", err
	}
	return value, nil
}

func textReply(message *Message, text string) (string, error) {
	if text == "" {
		return "", nil
	}
	reply := Message{ToUserName: message.FromUserName, FromUserName: message.ToUserName, CreateTime: time.Now().UTC().Unix(), MsgType: "text", Content: text}
	return fmt.Sprintf("<xml><ToUserName><![CDATA[%s]]></ToUserName><FromUserName><![CDATA[%s]]></FromUserName><CreateTime>%d</CreateTime><MsgType><![CDATA[text]]></MsgType><Content><![CDATA[%s]]></Content></xml>", reply.ToUserName, reply.FromUserName, reply.CreateTime, reply.Content), nil
}

func (s *Service) validateRequest(timestamp, nonce string) error {
	parsed, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || nonce == "" || len(nonce) > 128 {
		return ErrInvalidMessage
	}
	delta := s.now().UTC().Unix() - parsed
	if delta > 600 || delta < -600 {
		return ErrInvalidMessage
	}
	return nil
}

func (s *Service) receiptHash(domain, value string) string {
	mac := hmac.New(sha256.New, s.receiptSecret)
	mac.Write([]byte(domain))
	mac.Write([]byte{0})
	mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))
}

func randomNonce() (string, error) {
	buffer := make([]byte, 8)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return hex.EncodeToString(buffer), nil
}
