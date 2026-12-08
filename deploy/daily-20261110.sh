#!/usr/bin/env bash
set -euo pipefail

package=/tmp/tools-daily-20261110.tar.gz
work=/tmp/tools-daily-release-20261110
release=/opt/tools/daily/20261110-javascript-algorithms-roadmap
slug=javascript-algorithms-roadmap
stamp=$(date -u +%Y%m%dT%H%M%SZ)
backup=/root/tools-deploy-backups/daily-20261110-$stamp
backup_db=""
success=0

rollback() {
    echo "DAILY_TOPIC_ROLLBACK_START"
    systemctl stop tools.service || true
    if [ -n "$backup_db" ] && [ -f "$backup_db" ]; then
        install -o tools -g tools -m 0600 "$backup_db" /var/lib/tools/data/tools.db
        rm -f /var/lib/tools/data/tools.db-wal /var/lib/tools/data/tools.db-shm
    fi
    if [ -f "$backup/tools-topic-import" ]; then
        install -o root -g root -m 0755 "$backup/tools-topic-import" /opt/tools/tools-topic-import
    fi
    if [ -f "$backup/topic.css" ]; then
        install -o root -g root -m 0644 "$backup/topic.css" /opt/tools/web/static/assets/topic.css
    fi
    rm -rf -- "/opt/tools/web/static/topics/$slug" "$release"
    rm -f -- "/opt/tools/web/static/assets/topics/$slug-cover.svg"
    systemctl start tools.service || true
    echo "DAILY_TOPIC_ROLLBACK_FINISHED"
}

printf '%s  %s\n' '018a780f6060dcf02af0a53b2947e7d7b3e447fae6855baeda93ca94652ab774' "$package" | sha256sum -c -
test ! -e "$work"
test ! -e "$release"
test ! -e "/opt/tools/web/static/topics/$slug"
test ! -e "/opt/tools/web/static/assets/topics/$slug-cover.svg"
install -d -m 0700 "$work"
tar -xzf "$package" -C "$work"
if find "$work" -type l -print -quit | grep -q .; then
    echo "symbolic links are not allowed in the release package"
    exit 1
fi
test -s "$work/dist/tools-topic-import"
test -s "$work/content/topics/manifest.json"
test -s "$work/content/topics/$slug/index.md"
test -s "$work/output/pdf/$slug.pdf"
test -s "$work/web/static/topics/$slug/index.html"
test -s "$work/web/static/topics/$slug/search.json"
test -s "$work/web/static/assets/topics/$slug-cover.svg"
test -s "$work/web/static/assets/topic.css"

systemctl is-active --quiet nginx
systemctl is-active --quiet tools.service
systemctl --user is-active --quiet hermes-gateway.service
curl -fsS --max-time 15 https://tools.jackssybin.cn/api/health/ready
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/

python3 - <<'PY'
import sqlite3

connection = sqlite3.connect("file:/var/lib/tools/data/tools.db?mode=ro", uri=True)
slug = "javascript-algorithms-roadmap"
keyword = "JS算法"
title = "JavaScript 算法与数据结构学习路线"
assert connection.execute("SELECT COUNT(*) FROM resources WHERE slug = ?", (slug,)).fetchone()[0] == 0
assert connection.execute("SELECT COUNT(*) FROM resources WHERE title = ?", (title,)).fetchone()[0] == 0
assert connection.execute("SELECT COUNT(*) FROM resources WHERE resource_keyword = ? COLLATE NOCASE", (keyword,)).fetchone()[0] == 0
assert connection.execute("SELECT COUNT(*) FROM wechat_reply_rules WHERE keyword = ? COLLATE NOCASE", (keyword,)).fetchone()[0] == 0
print("DAILY_TOPIC_SLUG_TITLE_AND_KEYWORD_AVAILABLE")
connection.close()
PY

install -d -o root -g root -m 0700 "$backup"
cp -a /opt/tools/tools-topic-import "$backup/tools-topic-import"
cp -a /opt/tools/web/static/assets/topic.css "$backup/topic.css"
trap 'status=$?; if [ "$status" -ne 0 ] || [ "$success" -ne 1 ]; then rollback; fi' EXIT
systemctl stop tools.service
systemctl start tools-backup.service
test "$(systemctl show tools-backup.service -p ExecMainStatus --value)" = "0"
backup_db=$(ls -1t /var/lib/tools/backups/tools-*.db | head -n 1)
test -s "$backup_db"

install -o root -g root -m 0755 "$work/dist/tools-topic-import" /opt/tools/tools-topic-import
install -d -o root -g root -m 0755 /opt/tools/daily "$release"
cp -a "$work/content" "$work/output" "$release/"
chown -R root:root "$release"
find "$release" -type d -exec chmod 0755 {} +
find "$release" -type f -exec chmod 0644 {} +
cp -a "$work/web/static/topics/$slug" /opt/tools/web/static/topics/
cp -a "$work/web/static/assets/topics/$slug-cover.svg" /opt/tools/web/static/assets/topics/
cp -a "$work/web/static/assets/topic.css" /opt/tools/web/static/assets/topic.css
chown -R root:root "/opt/tools/web/static/topics/$slug" "/opt/tools/web/static/assets/topics/$slug-cover.svg"
find "/opt/tools/web/static/topics/$slug" -type d -exec chmod 0755 {} +
find "/opt/tools/web/static/topics/$slug" -type f -exec chmod 0644 {} +
chmod 0644 "/opt/tools/web/static/assets/topics/$slug-cover.svg" /opt/tools/web/static/assets/topic.css

runuser -u tools -- env TOOLS_DB_PATH=/var/lib/tools/data/tools.db TOOLS_FILES_DIR=/srv/tools/storage/files /opt/tools/tools-topic-import -manifest "$release/content/topics/manifest.json" -pdf-dir "$release/output/pdf" -publish
systemctl start tools.service
sleep 3
systemctl is-active --quiet tools.service
curl -fsS --retry 5 --retry-connrefused --retry-delay 1 --max-time 15 https://tools.jackssybin.cn/api/health/ready
curl -fsS --max-time 15 "https://tools.jackssybin.cn/topics/$slug/" | grep -q 'JavaScript 算法与数据结构学习路线'
curl -fsS --max-time 15 "https://tools.jackssybin.cn/resources/$slug/" | grep -q "/topics/$slug/"
curl -fsS --max-time 15 "https://tools.jackssybin.cn/download/$slug/" | grep -q 'JS算法'
test "$(curl -fsS --max-time 15 "https://tools.jackssybin.cn/download/$slug/" | grep -o 'data-kind="file"' | wc -l)" -eq 2
curl -fsS --max-time 15 https://tools.jackssybin.cn/search-index.json | grep -q "/topics/$slug/"
curl -fsS --max-time 15 https://tools.jackssybin.cn/sitemap.xml | grep -q "/topics/$slug/"

curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/resources/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/life/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/download/life/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/topics/tools-download-guide/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/topics/howtocook-quick-start/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/resources/alipan-ceekfrennvs/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/admin/
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/
systemctl is-active --quiet nginx
systemctl --user is-active --quiet hermes-gateway.service

python3 - <<'PY'
import sqlite3

connection = sqlite3.connect("file:/var/lib/tools/data/tools.db?mode=ro", uri=True)
row = connection.execute("""
    SELECT r.id, r.resource_keyword, r.status, v.version_label, COALESCE(v.upstream_commit, '')
    FROM resources r
    JOIN resource_versions v ON v.id = r.current_version_id
    WHERE r.slug = 'javascript-algorithms-roadmap'
""").fetchone()
assert row and row[1:] == ("JS算法", "published", "2026.11.10", "85293e3e2b88f4d2ce330d956b139cf628aa1e82"), row
files = {item[0]: item[1] for item in connection.execute("""
    SELECT f.format, f.sha256 FROM resource_files f
    JOIN resource_deliveries d ON d.id = f.delivery_id
    JOIN resources r ON r.current_version_id = d.version_id
    WHERE r.id = ? AND f.status = 'active' AND d.status = 'active'
""", (row[0],))}
assert files == {
    "md": "95652ae50e4b071020a2756d087f1711565b393c202e6e3ba7d5ddf645401900",
    "pdf": "e7841dc22f976861c362af84a0ce7feceda6d54e70162938e3536166ce673a29",
}, files
route = connection.execute("SELECT slug FROM resources WHERE resource_keyword = 'JS算法' COLLATE NOCASE AND status = 'published' AND download_policy != 'paused'").fetchone()
assert route == ("javascript-algorithms-roadmap",), route
for slug in ("tools-download-guide", "howtocook-quick-start", "command-line-essentials", "javaguide-roadmap", "ai-for-beginners-guide", "ml-for-beginners-guide", "free-programming-books-cn"):
    status = connection.execute("SELECT status FROM resources WHERE slug = ?", (slug,)).fetchone()
    assert status and status[0] == "published", (slug, status)
print("DATABASE_DAILY_TOPIC_KEYWORD_FILES_CHECKSUMS_AND_EXISTING_TOPICS_OK")
connection.close()
PY

echo
echo "BACKUP_DIRECTORY=$backup"
echo "BACKUP_DATABASE=$backup_db"
echo "DAILY_TOPIC_DEPLOYED_EXISTING_SERVICES_OK"
success=1
