CREATE TABLE delivery_grants (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    token_hash TEXT NOT NULL UNIQUE,
    kind TEXT NOT NULL CHECK (kind IN ('file', 'cloud_drive')),
    resource_id INTEGER NOT NULL REFERENCES resources(id) ON DELETE CASCADE,
    file_id INTEGER REFERENCES resource_files(id) ON DELETE CASCADE,
    user_id INTEGER REFERENCES visitor_users(id) ON DELETE CASCADE,
    channel TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL CHECK (status IN ('active', 'used', 'expired')),
    expires_at TEXT NOT NULL,
    created_at TEXT NOT NULL,
    consumed_at TEXT,
    last_used_at TEXT
);

CREATE INDEX idx_delivery_grants_expires_at ON delivery_grants(expires_at);
CREATE INDEX idx_delivery_grants_resource_id ON delivery_grants(resource_id);

CREATE TABLE delivery_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    grant_id INTEGER REFERENCES delivery_grants(id) ON DELETE SET NULL,
    resource_id INTEGER REFERENCES resources(id) ON DELETE SET NULL,
    user_id INTEGER REFERENCES visitor_users(id) ON DELETE SET NULL,
    kind TEXT NOT NULL,
    action TEXT NOT NULL,
    result TEXT NOT NULL,
    channel TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE INDEX idx_delivery_logs_resource_created ON delivery_logs(resource_id, created_at);
CREATE INDEX idx_delivery_logs_created_at ON delivery_logs(created_at);
