#!/usr/bin/env bash
set -euo pipefail

slug=technical-seo-geo-checklist
release=/opt/tools/daily/20261125-technical-seo-geo-checklist
work=/tmp/tools-daily-20261125-seo-geo
package=/tmp/tools-daily-20261125-seo-geo.tar.gz
backup=/root/tools-deploy-backups/daily-20261125-seo-geo-$(date -u +%Y%m%dT%H%M%SZ)
backup_db=""
success=0

rollback() {
    echo "DAILY_20261125_ROLLBACK_START"
    systemctl stop tools.service || true
    if [ -n "$backup_db" ] && [ -f "$backup_db" ]; then
        install -o tools -g tools -m 0600 "$backup_db" /var/lib/tools/data/tools.db
        rm -f /var/lib/tools/data/tools.db-wal /var/lib/tools/data/tools.db-shm
    fi
    if [ -f "$backup/tools-server" ]; then
        install -o root -g root -m 0755 "$backup/tools-server" /opt/tools/tools-server
    fi
    if [ -f "$backup/tools-topic-import" ]; then
        install -o root -g root -m 0755 "$backup/tools-topic-import" /opt/tools/tools-topic-import
    fi
    if [ -d "$backup/web-static" ]; then
        rm -rf -- /opt/tools/web/static
        cp -a "$backup/web-static" /opt/tools/web/static
    fi
    systemctl start tools.service || true
    echo "DAILY_20261125_ROLLBACK_DONE"
}

trap 'status=$?; if [ "$status" -ne 0 ] || [ "$success" -ne 1 ]; then rollback; fi; exit "$status"' EXIT

test "$work" = "/tmp/tools-daily-20261125-seo-geo"
test -d "$work"
test ! -e "$release"
test ! -e "/opt/tools/web/static/topics/$slug"
(cd "$work" && sha256sum -c SHA256SUMS)
systemctl is-active --quiet nginx
systemctl is-active --quiet tools.service
curl -fsS --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/

python3 - <<'PY'
import sqlite3
connection = sqlite3.connect("file:/var/lib/tools/data/tools.db?mode=ro", uri=True)
assert connection.execute("SELECT COUNT(*) FROM resources WHERE slug = 'technical-seo-geo-checklist'").fetchone()[0] == 0
assert connection.execute("SELECT COUNT(*) FROM resources WHERE resource_keyword = 'SEO优化' COLLATE NOCASE").fetchone()[0] == 0
assert connection.execute("SELECT COALESCE(MAX(version), 0) FROM schema_migrations").fetchone()[0] == 7
assert connection.execute("SELECT COUNT(*) FROM resources WHERE status = 'published'").fetchone()[0] == 20
connection.close()
PY

install -d -o root -g root -m 0700 "$backup"
cp -a /opt/tools/tools-server "$backup/tools-server"
cp -a /opt/tools/tools-topic-import "$backup/tools-topic-import"
cp -a /opt/tools/web/static "$backup/web-static"

systemctl stop tools.service
systemctl start tools-backup.service
test "$(systemctl show tools-backup.service -p ExecMainStatus --value)" = "0"
backup_db=$(ls -1t /var/lib/tools/backups/tools-*.db | head -n 1)
test -s "$backup_db"

install -o root -g root -m 0755 "$work/dist/tools-server" /opt/tools/tools-server
install -o root -g root -m 0755 "$work/dist/tools-topic-import" /opt/tools/tools-topic-import
install -d -o root -g root -m 0755 /opt/tools/daily "$release"
cp -a "$work/content" "$work/output" "$release/"
cp -a "$work/web/static/topics/." /opt/tools/web/static/topics/
cp -a "$work/web/static/assets/topics/." /opt/tools/web/static/assets/topics/
install -o root -g root -m 0644 "$work/web/static/assets/topic-table.css" /opt/tools/web/static/assets/topic-table.css
chown -R root:root "$release" /opt/tools/web/static/topics /opt/tools/web/static/assets/topics
find "$release" /opt/tools/web/static/topics /opt/tools/web/static/assets/topics -type d -exec chmod 0755 {} +
find "$release" /opt/tools/web/static/topics /opt/tools/web/static/assets/topics -type f -exec chmod 0644 {} +

runuser -u tools -- env TOOLS_DB_PATH=/var/lib/tools/data/tools.db TOOLS_FILES_DIR=/srv/tools/storage/files /opt/tools/tools-topic-import -manifest "$release/content/topics/manifest.json" -pdf-dir "$release/output/pdf" -publish
systemctl start tools.service
sleep 2
systemctl is-active --quiet tools.service

curl -fsS --retry 5 --retry-connrefused --retry-delay 1 --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null
curl -fsS --max-time 15 "https://tools.jackssybin.cn/topics/$slug/" | grep -Fq '技术网站 SEO 与 GEO 实施清单 v1.0'
test "$(curl -fsS --max-time 15 "https://tools.jackssybin.cn/topics/$slug/" | grep -o '<table>' | wc -l)" -eq 5
curl -fsS --max-time 15 "https://tools.jackssybin.cn/resources/$slug/" | grep -Fq '<link rel="canonical" href="https://tools.jackssybin.cn/topics/technical-seo-geo-checklist/">'
curl -fsS --max-time 15 https://tools.jackssybin.cn/resources/ai-video-tool-selection/ | grep -Fq '<link rel="canonical" href="https://tools.jackssybin.cn/topics/ai-video-tool-selection/">'
curl -fsS --max-time 15 "https://tools.jackssybin.cn/download/$slug/" | grep -Fq 'SEO优化'
test "$(curl -fsS --max-time 15 "https://tools.jackssybin.cn/download/$slug/" | grep -o 'data-kind="file"' | wc -l)" -eq 2
curl -fsS --max-time 15 https://tools.jackssybin.cn/topics/ | grep -Fq 'href="/topics/technical-seo-geo-checklist/"'
curl -fsS --max-time 15 https://tools.jackssybin.cn/ | grep -Fq 'href="/topics/technical-seo-geo-checklist/"'
curl -fsS --max-time 15 https://tools.jackssybin.cn/search-index.json | grep -Fq '/topics/technical-seo-geo-checklist/'
curl -fsS --max-time 15 https://tools.jackssybin.cn/robots.txt | grep -Fq 'Disallow: /search-index.json'
curl -fsS --max-time 15 https://tools.jackssybin.cn/robots.txt | grep -Fq 'Disallow: /admin/'
curl -fsS --max-time 15 https://tools.jackssybin.cn/sitemap.xml -o /tmp/tools-daily-20261125-sitemap.xml

python3 - <<'PY'
from pathlib import Path
import sqlite3
import xml.etree.ElementTree as ET

raw = Path("/tmp/tools-daily-20261125-sitemap.xml").read_text(encoding="utf-8")
assert not any("\u4e00" <= character <= "\u9fff" for character in raw)
root = ET.fromstring(raw)
namespace = {"s": "http://www.sitemaps.org/schemas/sitemap/0.9"}
entries = {
    item.find("s:loc", namespace).text: item.find("s:lastmod", namespace).text
    for item in root.findall("s:url", namespace)
}
assert len(entries) == len(root.findall("s:url", namespace))
topic_slugs = {path.name for path in Path("/opt/tools/web/static/topics").iterdir() if path.is_dir()}
assert len(topic_slugs) == 19
for slug in topic_slugs:
    topic = f"https://tools.jackssybin.cn/topics/{slug}/"
    resource = f"https://tools.jackssybin.cn/resources/{slug}/"
    assert topic in entries, topic
    assert resource not in entries, resource
assert entries["https://tools.jackssybin.cn/topics/technical-seo-geo-checklist/"] == "2026-11-25"
assert entries["https://tools.jackssybin.cn/topics/ai-video-tool-selection/"] == "2026-11-22"
assert entries["https://tools.jackssybin.cn/topics/"] == "2026-11-25"

connection = sqlite3.connect("file:/var/lib/tools/data/tools.db?mode=ro", uri=True)
row = connection.execute("""
    SELECT r.id, r.title, r.resource_keyword, r.status, v.version_label, COALESCE(v.upstream_commit, '')
    FROM resources r
    JOIN resource_versions v ON v.id = r.current_version_id
    WHERE r.slug = 'technical-seo-geo-checklist'
""").fetchone()
assert row and row[1:] == ("技术网站 SEO 与 GEO 实施清单 v1.0", "SEO优化", "published", "v1.0（2026-11-25）", ""), row
files = {item[0]: item[1] for item in connection.execute("""
    SELECT f.format, f.sha256 FROM resource_files f
    JOIN resource_deliveries d ON d.id = f.delivery_id
    JOIN resources r ON r.current_version_id = d.version_id
    WHERE r.id = ? AND f.status = 'active' AND d.status = 'active'
""", (row[0],))}
assert files == {
    "md": "317204f34c0f636c9ce7d50ab57e14111ba35ee914cadda5d5b8d39142a9d8c6",
    "pdf": "eec9a936f002324b7d38ef31150560cb3a654d1701a8fe3ad02c1a2179808e98",
}, files
assert connection.execute("SELECT slug FROM resources WHERE resource_keyword = 'SEO优化' COLLATE NOCASE AND status = 'published' AND download_policy != 'paused'").fetchone() == ("technical-seo-geo-checklist",)
assert connection.execute("SELECT COUNT(*) FROM resources WHERE status = 'published'").fetchone()[0] == 21
assert connection.execute("SELECT COALESCE(MAX(version), 0) FROM schema_migrations").fetchone()[0] == 7
connection.close()
print("DAILY_20261125_SITEMAP_AND_DATABASE_OK")
PY

curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/resources/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/life/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/topics/ai-video-tool-selection/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/resources/alipan-ceekfrennvs/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/admin/
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/
systemctl is-active --quiet nginx
rm -rf -- "$work"
rm -f -- "$package" /tmp/tools-daily-20261125-sitemap.xml
echo "BACKUP_DIRECTORY=$backup"
echo "BACKUP_DATABASE=$backup_db"
echo "DAILY_20261125_RELEASE_OK"
success=1
