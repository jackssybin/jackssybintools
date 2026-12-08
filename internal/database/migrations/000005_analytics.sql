CREATE TABLE analytics_events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    event_name TEXT NOT NULL,
    resource_id INTEGER REFERENCES resources(id) ON DELETE SET NULL,
    resource_slug TEXT NOT NULL DEFAULT '',
    entry TEXT NOT NULL DEFAULT 'direct',
    channel TEXT NOT NULL DEFAULT '',
    visitor_hash TEXT NOT NULL DEFAULT '',
    occurred_on TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE INDEX idx_analytics_events_occurred_on ON analytics_events(occurred_on);
CREATE INDEX idx_analytics_events_resource_date ON analytics_events(resource_slug, occurred_on);
CREATE INDEX idx_analytics_events_name_date ON analytics_events(event_name, occurred_on);
