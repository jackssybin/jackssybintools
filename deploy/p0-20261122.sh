#!/usr/bin/env bash
set -euo pipefail

slug=ai-video-tool-selection
release=/opt/tools/p0/20261122
work=/tmp/tools-p0-20261122
package=/tmp/tools-p0-20261122.tar.gz
backup=/root/tools-deploy-backups/p0-20261122-$(date -u +%Y%m%dT%H%M%SZ)
backup_db=""
success=0

rollback() {
    echo "P0_ROLLBACK_START"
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
    echo "P0_ROLLBACK_DONE"
}

trap 'status=$?; if [ "$status" -ne 0 ] || [ "$success" -ne 1 ]; then rollback; fi; exit "$status"' EXIT

test "$work" = "/tmp/tools-p0-20261122"
test -d "$work"
test ! -e "$release"
test ! -e /opt/tools/web/static/topics/$slug
(cd "$work" && sha256sum -c SHA256SUMS)
systemctl is-active --quiet nginx
systemctl is-active --quiet tools.service
systemctl --user is-active --quiet hermes-gateway.service
curl -fsS --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/

python3 - <<'PY'
import sqlite3
connection = sqlite3.connect("file:/var/lib/tools/data/tools.db?mode=ro", uri=True)
assert connection.execute("SELECT COUNT(*) FROM resources WHERE slug = 'ai-video-tool-selection'").fetchone()[0] == 0
assert connection.execute("SELECT COUNT(*) FROM resources WHERE resource_keyword = 'AI视频' COLLATE NOCASE").fetchone()[0] == 0
assert connection.execute("SELECT COALESCE(MAX(version), 0) FROM schema_migrations").fetchone()[0] == 5
assert connection.execute("SELECT COUNT(*) FROM resources WHERE status = 'published'").fetchone()[0] == 19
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
install -d -o root -g root -m 0755 /opt/tools/p0 "$release"
cp -a "$work/content" "$work/output" "$release/"
cp -a "$work/web/static/styles.css" /opt/tools/web/static/styles.css
cp -a "$work/web/static/assets/site.js" /opt/tools/web/static/assets/site.js
cp -a "$work/web/static/assets/download.js" /opt/tools/web/static/assets/download.js
cp -a "$work/web/static/assets/topics/$slug-cover.svg" /opt/tools/web/static/assets/topics/
cp -a "$work/web/static/topics/$slug" /opt/tools/web/static/topics/
chown -R root:root "$release" "/opt/tools/web/static/topics/$slug" "/opt/tools/web/static/assets/topics/$slug-cover.svg"
find "$release" "/opt/tools/web/static/topics/$slug" -type d -exec chmod 0755 {} +
find "$release" "/opt/tools/web/static/topics/$slug" -type f -exec chmod 0644 {} +
chmod 0644 /opt/tools/web/static/styles.css /opt/tools/web/static/assets/site.js /opt/tools/web/static/assets/download.js "/opt/tools/web/static/assets/topics/$slug-cover.svg"

runuser -u tools -- env TOOLS_DB_PATH=/var/lib/tools/data/tools.db TOOLS_FILES_DIR=/srv/tools/storage/files /opt/tools/tools-topic-import -manifest "$release/content/topics/manifest.json" -pdf-dir "$release/output/pdf" -publish
systemctl start tools.service
sleep 2
systemctl is-active --quiet tools.service

curl -fsS --retry 5 --retry-connrefused --retry-delay 1 --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null
curl -fsS --max-time 15 "https://tools.jackssybin.cn/topics/$slug/" | grep -Fq '开源 AI 视频工具实测选型表 v1.0'
curl -fsS --max-time 15 "https://tools.jackssybin.cn/resources/$slug/" | grep -Fq "/topics/$slug/"
curl -fsS --max-time 15 "https://tools.jackssybin.cn/download/$slug/" | grep -Fq 'AI视频'
test "$(curl -fsS --max-time 15 "https://tools.jackssybin.cn/download/$slug/" | grep -o 'data-kind="file"' | wc -l)" -eq 2
curl -fsS --max-time 15 https://tools.jackssybin.cn/search-index.json | grep -Fq "/topics/$slug/"
curl -fsS --max-time 15 https://tools.jackssybin.cn/sitemap.xml | grep -Fq "/topics/$slug/"
curl -fsS --max-time 15 https://tools.jackssybin.cn/ | grep -Fq '开源工具与开发精选'
curl -fsS --max-time 15 https://tools.jackssybin.cn/ | grep -Fq 'https://jackssybin.cn/services/'
curl -fsS --max-time 15 https://tools.jackssybin.cn/styles.css | grep -Fq '.home-service'
curl -fsS --max-time 15 https://tools.jackssybin.cn/assets/site.js | grep -Fq 'window.toolsAttribution'
curl -fsS --max-time 15 https://tools.jackssybin.cn/assets/download.js | grep -Fq '...attribution()'
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/resources/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/life/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/topics/javascript-algorithms-roadmap/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/admin/
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/

python3 - <<'PY'
import sqlite3
connection = sqlite3.connect("file:/var/lib/tools/data/tools.db?mode=ro", uri=True)
row = connection.execute("""
    SELECT r.id, r.title, r.resource_keyword, r.status, v.version_label, COALESCE(v.upstream_commit, '')
    FROM resources r
    JOIN resource_versions v ON v.id = r.current_version_id
    WHERE r.slug = 'ai-video-tool-selection'
""").fetchone()
assert row and row[1:] == ("开源 AI 视频工具实测选型表 v1.0", "AI视频", "published", "v1.0（2026-11-22）", ""), row
files = {item[0]: item[1] for item in connection.execute("""
    SELECT f.format, f.sha256 FROM resource_files f
    JOIN resource_deliveries d ON d.id = f.delivery_id
    JOIN resources r ON r.current_version_id = d.version_id
    WHERE r.id = ? AND f.status = 'active' AND d.status = 'active'
""", (row[0],))}
assert files == {
    "md": "875719357eac2c6be97ed559bc7057d8ebfa61c1bd32e405374cf28229a1aa6d",
    "pdf": "fdbbe6dcb30611c8c0c423591f44b1efae1a786be65bc2d7ffe9761728305806",
}, files
assert connection.execute("SELECT slug FROM resources WHERE resource_keyword = 'AI视频' COLLATE NOCASE AND status = 'published' AND download_policy != 'paused'").fetchone() == ("ai-video-tool-selection",)
assert connection.execute("SELECT COUNT(*) FROM resources WHERE status = 'published'").fetchone()[0] == 20
assert connection.execute("SELECT COALESCE(MAX(version), 0) FROM schema_migrations").fetchone()[0] == 7
reply = connection.execute("SELECT reply_text FROM wechat_reply_rules WHERE keyword = '合作' AND status = 'active'").fetchone()
assert reply and "https://jackssybin.cn/services/" in reply[0], reply
assert {"entry", "channel"}.issubset({item[1] for item in connection.execute("PRAGMA table_info(pairing_intents)")})
assert {"entry", "attribution_channel"}.issubset({item[1] for item in connection.execute("PRAGMA table_info(delivery_grants)")})
connection.close()
print("P0_DATABASE_CHECK_OK")
PY

systemctl is-active --quiet nginx
systemctl --user is-active --quiet hermes-gateway.service
rm -rf -- "$work"
rm -f -- "$package"
echo "BACKUP_DIRECTORY=$backup"
echo "BACKUP_DATABASE=$backup_db"
echo "P0_TOOLS_RELEASE_OK"
success=1
