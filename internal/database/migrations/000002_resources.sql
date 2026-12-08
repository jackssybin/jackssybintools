CREATE TABLE resources (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    slug TEXT NOT NULL COLLATE NOCASE UNIQUE,
    resource_type TEXT NOT NULL CHECK (resource_type IN ('book', 'template', 'toolkit', 'document')),
    title TEXT NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    detail TEXT NOT NULL,
    cover_url TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL CHECK (status IN ('draft', 'published', 'offline', 'archived')),
    download_policy TEXT NOT NULL CHECK (download_policy IN ('public', 'wechat', 'paused')),
    resource_keyword TEXT NOT NULL COLLATE NOCASE UNIQUE,
    seo_title TEXT NOT NULL DEFAULT '',
    seo_description TEXT NOT NULL DEFAULT '',
    source_name TEXT NOT NULL,
    source_url TEXT NOT NULL,
    license_name TEXT NOT NULL,
    license_url TEXT NOT NULL,
    change_note TEXT NOT NULL DEFAULT '',
    featured INTEGER NOT NULL DEFAULT 0 CHECK (featured IN (0, 1)),
    current_version_id INTEGER,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    published_at TEXT
);

CREATE TABLE resource_versions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    resource_id INTEGER NOT NULL REFERENCES resources(id) ON DELETE CASCADE,
    version_label TEXT NOT NULL,
    upstream_commit TEXT NOT NULL DEFAULT '',
    change_note TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    UNIQUE(resource_id, version_label)
);

CREATE INDEX idx_resource_versions_resource_id ON resource_versions(resource_id);

CREATE TABLE resource_deliveries (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    version_id INTEGER NOT NULL REFERENCES resource_versions(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('file', 'cloud_drive')),
    reply_mode TEXT NOT NULL CHECK (reply_mode IN ('direct', 'redirect', 'choice')),
    priority INTEGER NOT NULL DEFAULT 100,
    status TEXT NOT NULL CHECK (status IN ('active', 'disabled')),
    created_at TEXT NOT NULL,
    UNIQUE(version_id, kind)
);

CREATE TABLE resource_files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    delivery_id INTEGER NOT NULL REFERENCES resource_deliveries(id) ON DELETE CASCADE,
    format TEXT NOT NULL,
    display_name TEXT NOT NULL,
    storage_key TEXT NOT NULL UNIQUE,
    size_bytes INTEGER NOT NULL,
    sha256 TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('active', 'disabled')),
    created_at TEXT NOT NULL
);

CREATE INDEX idx_resource_files_delivery_id ON resource_files(delivery_id);

CREATE TABLE cloud_drive_configs (
    delivery_id INTEGER PRIMARY KEY REFERENCES resource_deliveries(id) ON DELETE CASCADE,
    platform TEXT NOT NULL,
    share_url_ciphertext TEXT NOT NULL,
    extraction_code_ciphertext TEXT NOT NULL DEFAULT '',
    channel TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL CHECK (status IN ('active', 'disabled')),
    updated_at TEXT NOT NULL
);

CREATE TABLE categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL COLLATE NOCASE UNIQUE,
    slug TEXT NOT NULL COLLATE NOCASE UNIQUE,
    parent_id INTEGER REFERENCES categories(id) ON DELETE RESTRICT,
    sort_order INTEGER NOT NULL DEFAULT 100,
    status TEXT NOT NULL CHECK (status IN ('active', 'disabled')),
    created_at TEXT NOT NULL
);

CREATE TABLE tags (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL COLLATE NOCASE UNIQUE,
    slug TEXT NOT NULL COLLATE NOCASE UNIQUE,
    status TEXT NOT NULL CHECK (status IN ('active', 'disabled')),
    created_at TEXT NOT NULL
);

CREATE TABLE resource_categories (
    resource_id INTEGER NOT NULL REFERENCES resources(id) ON DELETE CASCADE,
    category_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    PRIMARY KEY(resource_id, category_id)
);

CREATE TABLE resource_tags (
    resource_id INTEGER NOT NULL REFERENCES resources(id) ON DELETE CASCADE,
    tag_id INTEGER NOT NULL REFERENCES tags(id) ON DELETE RESTRICT,
    PRIMARY KEY(resource_id, tag_id)
);

CREATE TABLE book_imports (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    resource_version_id INTEGER NOT NULL UNIQUE REFERENCES resource_versions(id) ON DELETE CASCADE,
    repository_url TEXT NOT NULL,
    commit_hash TEXT NOT NULL,
    license_snapshot TEXT NOT NULL,
    synced_at TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('ready', 'failed')),
    error_summary TEXT NOT NULL DEFAULT ''
);

CREATE TABLE book_chapters (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    import_id INTEGER NOT NULL REFERENCES book_imports(id) ON DELETE CASCADE,
    slug TEXT NOT NULL,
    title TEXT NOT NULL,
    position INTEGER NOT NULL,
    source_path TEXT NOT NULL,
    intro_markdown TEXT NOT NULL,
    intro_html TEXT NOT NULL,
    UNIQUE(import_id, slug),
    UNIQUE(import_id, position)
);

CREATE TABLE book_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    chapter_id INTEGER NOT NULL REFERENCES book_chapters(id) ON DELETE CASCADE,
    item_key TEXT NOT NULL,
    title TEXT NOT NULL,
    position INTEGER NOT NULL,
    cost_text TEXT NOT NULL DEFAULT '',
    benefit_text TEXT NOT NULL DEFAULT '',
    evidence_level TEXT NOT NULL DEFAULT '',
    notes_text TEXT NOT NULL DEFAULT '',
    source_text TEXT NOT NULL DEFAULT '',
    raw_markdown TEXT NOT NULL,
    content_html TEXT NOT NULL,
    search_text TEXT NOT NULL,
    UNIQUE(chapter_id, item_key),
    UNIQUE(chapter_id, position)
);

CREATE INDEX idx_book_items_chapter_id ON book_items(chapter_id);

CREATE TABLE static_publish_jobs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    resource_id INTEGER REFERENCES resources(id) ON DELETE SET NULL,
    trigger_source TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pending', 'running', 'succeeded', 'failed', 'rolled_back')),
    target_path TEXT NOT NULL,
    manifest_json TEXT NOT NULL DEFAULT '{}',
    error_summary TEXT NOT NULL DEFAULT '',
    started_at TEXT,
    finished_at TEXT,
    created_at TEXT NOT NULL
);

CREATE INDEX idx_static_publish_jobs_created_at ON static_publish_jobs(created_at);
