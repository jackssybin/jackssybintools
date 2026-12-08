package config

import "testing"

func TestLoadDevelopment(t *testing.T) {
	setAuthTestSecrets(t)
	t.Setenv("TOOLS_ENV", "development")
	t.Setenv("TOOLS_SESSION_SECRET", "test-secret-that-is-at-least-32-characters")
	t.Setenv("TOOLS_PUBLIC_BASE_URL", "http://127.0.0.1:8080")
	t.Setenv("TOOLS_COOKIE_SECURE", "false")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.CookieSecure {
		t.Fatal("development cookie should not require Secure in this test")
	}
}

func TestLoadRejectsInsecureProduction(t *testing.T) {
	setAuthTestSecrets(t)
	t.Setenv("TOOLS_ENV", "production")
	t.Setenv("TOOLS_SESSION_SECRET", "test-secret-that-is-at-least-32-characters")
	t.Setenv("TOOLS_PUBLIC_BASE_URL", "http://tools.jackssybin.cn")
	t.Setenv("TOOLS_COOKIE_SECURE", "false")
	t.Setenv("TOOLS_CONFIG_ENCRYPTION_KEY", "production-encryption-secret-with-32-characters")

	if _, err := Load(); err == nil {
		t.Fatal("Load() should reject insecure production configuration")
	}
}

func TestLoadRejectsShortSecret(t *testing.T) {
	setAuthTestSecrets(t)
	t.Setenv("TOOLS_SESSION_SECRET", "short")
	if _, err := Load(); err == nil {
		t.Fatal("Load() should reject a short session secret")
	}
}

func setAuthTestSecrets(t *testing.T) {
	t.Helper()
	t.Setenv("WECHAT_IDENTITY_SECRET", "test-identity-secret-with-32-characters")
	t.Setenv("CODE_SECRET", "test-code-secret-with-at-least-32-characters")
}
