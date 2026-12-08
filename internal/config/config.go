package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Environment      string
	ListenAddr       string
	DatabasePath     string
	BackupDir        string
	AssetsDir        string
	StaticDir        string
	FilesDir         string
	PublicBaseURL    string
	SessionSecret    string
	ConfigKey        string
	CookieSecure     bool
	AdminUsername    string
	AdminPassword    string
	WeChatEnabled    bool
	WeChatSafeMode   bool
	WeChatToken      string
	WeChatAESKey     string
	WeChatAppID      string
	WeChatOriginalID string
	IdentitySecret   string
	CodeSecret       string
	ReadTimeout      time.Duration
	WriteTimeout     time.Duration
	IdleTimeout      time.Duration
}

func Load() (Config, error) {
	environment := valueOrDefault("TOOLS_ENV", "development")
	secureDefault := environment == "production"
	cookieSecure, err := boolValue("TOOLS_COOKIE_SECURE", secureDefault)
	if err != nil {
		return Config{}, err
	}
	wechatEnabled, err := boolValue("WECHAT_MP_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	wechatSafeMode, err := boolValue("WECHAT_MP_SAFE_MODE", true)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Environment:      environment,
		ListenAddr:       valueOrDefault("TOOLS_LISTEN_ADDR", "127.0.0.1:8080"),
		DatabasePath:     valueOrDefault("TOOLS_DB_PATH", "var/data/tools.db"),
		BackupDir:        valueOrDefault("TOOLS_BACKUP_DIR", "var/backups"),
		AssetsDir:        valueOrDefault("TOOLS_ASSETS_DIR", "web/static"),
		StaticDir:        valueOrDefault("TOOLS_STATIC_DIR", "web/public"),
		FilesDir:         valueOrDefault("TOOLS_FILES_DIR", "var/storage/files"),
		PublicBaseURL:    valueOrDefault("TOOLS_PUBLIC_BASE_URL", "http://127.0.0.1:8080"),
		SessionSecret:    os.Getenv("TOOLS_SESSION_SECRET"),
		ConfigKey:        os.Getenv("TOOLS_CONFIG_ENCRYPTION_KEY"),
		CookieSecure:     cookieSecure,
		AdminUsername:    valueOrDefault("TOOLS_ADMIN_USERNAME", "admin"),
		AdminPassword:    os.Getenv("TOOLS_ADMIN_PASSWORD"),
		WeChatEnabled:    wechatEnabled,
		WeChatSafeMode:   wechatSafeMode,
		WeChatToken:      os.Getenv("WECHAT_MP_TOKEN"),
		WeChatAESKey:     os.Getenv("WECHAT_MP_AES_KEY"),
		WeChatAppID:      os.Getenv("WECHAT_MP_APP_ID"),
		WeChatOriginalID: os.Getenv("WECHAT_MP_ORIGINAL_ID"),
		IdentitySecret:   os.Getenv("WECHAT_IDENTITY_SECRET"),
		CodeSecret:       os.Getenv("CODE_SECRET"),
		ReadTimeout:      10 * time.Second,
		WriteTimeout:     30 * time.Second,
		IdleTimeout:      60 * time.Second,
	}

	if cfg.Environment != "development" && cfg.Environment != "test" && cfg.Environment != "production" {
		return Config{}, fmt.Errorf("TOOLS_ENV must be development, test, or production")
	}
	if len(cfg.SessionSecret) < 32 {
		return Config{}, fmt.Errorf("TOOLS_SESSION_SECRET must contain at least 32 characters")
	}
	if cfg.Environment == "production" && strings.Contains(strings.ToLower(cfg.SessionSecret), "change-me") {
		return Config{}, fmt.Errorf("TOOLS_SESSION_SECRET contains a development placeholder")
	}
	if cfg.Environment == "production" && len(cfg.ConfigKey) < 32 {
		return Config{}, fmt.Errorf("TOOLS_CONFIG_ENCRYPTION_KEY must contain at least 32 characters in production")
	}
	if cfg.Environment == "production" && strings.Contains(strings.ToLower(cfg.ConfigKey), "change-me") {
		return Config{}, fmt.Errorf("TOOLS_CONFIG_ENCRYPTION_KEY contains a development placeholder")
	}
	if len(cfg.IdentitySecret) < 32 || len(cfg.CodeSecret) < 32 {
		return Config{}, fmt.Errorf("WECHAT_IDENTITY_SECRET and CODE_SECRET must contain at least 32 characters")
	}
	if cfg.Environment == "production" && (strings.Contains(strings.ToLower(cfg.IdentitySecret), "change-me") || strings.Contains(strings.ToLower(cfg.CodeSecret), "change-me")) {
		return Config{}, fmt.Errorf("identity and code secrets cannot contain development placeholders")
	}
	if cfg.Environment == "production" && cfg.WeChatEnabled && !cfg.WeChatSafeMode {
		return Config{}, fmt.Errorf("WECHAT_MP_SAFE_MODE must be true in production")
	}
	if cfg.AdminPassword != "" && len(cfg.AdminPassword) < 12 {
		return Config{}, fmt.Errorf("TOOLS_ADMIN_PASSWORD must contain at least 12 characters")
	}
	if strings.TrimSpace(cfg.AdminUsername) == "" {
		return Config{}, fmt.Errorf("TOOLS_ADMIN_USERNAME cannot be empty")
	}

	parsedURL, err := url.Parse(cfg.PublicBaseURL)
	if err != nil || parsedURL.Scheme == "" || parsedURL.Host == "" {
		return Config{}, fmt.Errorf("TOOLS_PUBLIC_BASE_URL must be an absolute URL")
	}
	if parsedURL.User != nil || parsedURL.RawQuery != "" || parsedURL.Fragment != "" || parsedURL.Path != "" {
		return Config{}, fmt.Errorf("TOOLS_PUBLIC_BASE_URL cannot contain credentials, a path, query, or fragment")
	}
	if cfg.Environment == "production" {
		if parsedURL.Scheme != "https" {
			return Config{}, fmt.Errorf("TOOLS_PUBLIC_BASE_URL must use HTTPS in production")
		}
		if !cfg.CookieSecure {
			return Config{}, fmt.Errorf("TOOLS_COOKIE_SECURE cannot be false in production")
		}
	}
	return cfg, nil
}

func valueOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func boolValue(key string, fallback bool) (bool, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean", key)
	}
	return parsed, nil
}
