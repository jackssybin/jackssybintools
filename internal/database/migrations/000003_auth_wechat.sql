CREATE TABLE visitor_users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    status TEXT NOT NULL CHECK (status IN ('active', 'disabled')),
    created_at TEXT NOT NULL,
    last_login_at TEXT
);

CREATE TABLE wechat_identities (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL UNIQUE REFERENCES visitor_users(id) ON DELETE CASCADE,
    subject_hash TEXT NOT NULL UNIQUE,
    created_at TEXT NOT NULL,
    last_message_at TEXT NOT NULL
);

CREATE TABLE browser_states (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    state_hash TEXT NOT NULL UNIQUE,
    manual_failures INTEGER NOT NULL DEFAULT 0,
    manual_locked_until TEXT,
    created_at TEXT NOT NULL,
    last_used_at TEXT NOT NULL
);

CREATE TABLE pairing_intents (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    browser_state_id INTEGER NOT NULL REFERENCES browser_states(id) ON DELETE CASCADE,
    resource_id INTEGER NOT NULL REFERENCES resources(id) ON DELETE CASCADE,
    user_id INTEGER REFERENCES visitor_users(id) ON DELETE SET NULL,
    code_hash TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL CHECK (status IN ('waiting', 'paired', 'logged_in', 'expired', 'cancelled')),
    expires_at TEXT NOT NULL,
    paired_at TEXT,
    logged_in_at TEXT,
    created_at TEXT NOT NULL
);

CREATE INDEX idx_pairing_intents_browser_id ON pairing_intents(browser_state_id);
CREATE INDEX idx_pairing_intents_expires_at ON pairing_intents(expires_at);

CREATE TABLE manual_codes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES visitor_users(id) ON DELETE CASCADE,
    code_hash TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL CHECK (status IN ('active', 'used', 'expired')),
    expires_at TEXT NOT NULL,
    created_at TEXT NOT NULL,
    used_at TEXT
);

CREATE INDEX idx_manual_codes_user_id ON manual_codes(user_id);
CREATE INDEX idx_manual_codes_expires_at ON manual_codes(expires_at);

CREATE TABLE one_time_tickets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ticket_hash TEXT NOT NULL UNIQUE,
    user_id INTEGER NOT NULL REFERENCES visitor_users(id) ON DELETE CASCADE,
    resource_id INTEGER NOT NULL REFERENCES resources(id) ON DELETE CASCADE,
    return_path TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('active', 'used', 'expired')),
    expires_at TEXT NOT NULL,
    created_at TEXT NOT NULL,
    consumed_at TEXT
);

CREATE INDEX idx_one_time_tickets_expires_at ON one_time_tickets(expires_at);

CREATE TABLE user_sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    token_hash TEXT NOT NULL UNIQUE,
    user_id INTEGER NOT NULL REFERENCES visitor_users(id) ON DELETE CASCADE,
    expires_at TEXT NOT NULL,
    created_at TEXT NOT NULL,
    last_used_at TEXT NOT NULL
);

CREATE INDEX idx_user_sessions_user_id ON user_sessions(user_id);
CREATE INDEX idx_user_sessions_expires_at ON user_sessions(expires_at);

CREATE TABLE wechat_message_receipts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    receipt_hash TEXT NOT NULL UNIQUE,
    nonce_hash TEXT NOT NULL UNIQUE,
    response_ciphertext TEXT NOT NULL,
    expires_at TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE INDEX idx_wechat_message_receipts_expires_at ON wechat_message_receipts(expires_at);

CREATE TABLE wechat_reply_rules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    keyword TEXT NOT NULL COLLATE NOCASE UNIQUE,
    rule_type TEXT NOT NULL CHECK (rule_type IN ('static', 'renamed')),
    reply_text TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('active', 'disabled')),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE system_settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

INSERT INTO system_settings(key, value, updated_at) VALUES
('wechat.welcome', '欢迎关注「日拱一卒」。如果你从资料网站来，请发送网页上的 6 位数字码；也可以在资源页查看并发送资料口令，例如“生活”。', '2026-10-29T00:00:00Z'),
('wechat.default', '请发送资源页上的资料口令，或发送“登录”获取手动验证码。', '2026-10-29T00:00:00Z');
