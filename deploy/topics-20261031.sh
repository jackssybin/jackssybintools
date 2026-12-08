#!/usr/bin/env bash
set -euo pipefail

package=/tmp/tools-topics-20261031.tar.gz
work=/tmp/tools-topic-release-20261031
slugs=(howtocook-quick-start command-line-essentials javaguide-roadmap ai-for-beginners-guide ml-for-beginners-guide free-programming-books-cn)
stamp=$(date -u +%Y%m%dT%H%M%SZ)
backup=/root/tools-deploy-backups/topics-$stamp
backup_db=""
success=0

rollback() {
    echo "TOPIC_DEPLOY_ROLLBACK_START"
    systemctl stop tools.service || true
    if [ -n "$backup_db" ] && [ -f "$backup_db" ]; then
        install -o tools -g tools -m 0600 "$backup_db" /var/lib/tools/data/tools.db
        rm -f /var/lib/tools/data/tools.db-wal /var/lib/tools/data/tools.db-shm
    fi
    if [ -f "$backup/tools-server" ]; then
        install -o root -g root -m 0755 "$backup/tools-server" /opt/tools/tools-server
    fi
    if [ -d "$backup/web-static" ]; then
        if [ -d /opt/tools/web/static ]; then
            mv /opt/tools/web/static "$work/static-failed"
        fi
        cp -a "$backup/web-static" /opt/tools/web/static
    fi
    systemctl start tools.service || true
    echo "TOPIC_DEPLOY_ROLLBACK_FINISHED"
}

printf '%s  %s\n' '9d41381e86f9384e0dc942d3fa7eba0386486505dc37e0ad38b3c967bb3d5fe7' "$package" | sha256sum -c -
test ! -e "$work"
install -d -m 0700 "$work"
tar -xzf "$package" -C "$work"
if find "$work" -type l -print -quit | grep -q .; then
    echo "symbolic links are not allowed in the release package"
    exit 1
fi
test -s "$work/dist/tools-server"
test -s "$work/dist/tools-topic-import"
for slug in "${slugs[@]}"; do
    test -s "$work/content/topics/$slug/index.md"
    test -s "$work/output/pdf/$slug.pdf"
    test -s "$work/web/static/topics/$slug/index.html"
    test -s "$work/web/static/topics/$slug/search.json"
    test -s "$work/web/static/assets/topics/$slug-cover.svg"
done
test -s "$work/web/static/assets/topic.css"

systemctl is-active --quiet nginx
systemctl is-active --quiet tools.service
systemctl --user is-active --quiet hermes-gateway.service
install -d -o root -g root -m 0700 "$backup"
cp -a /opt/tools/tools-server "$backup/tools-server"
cp -a /opt/tools/web/static "$backup/web-static"
trap 'status=$?; if [ "$status" -ne 0 ] || [ "$success" -ne 1 ]; then rollback; fi' EXIT
systemctl stop tools.service
systemctl start tools-backup.service
test "$(systemctl show tools-backup.service -p ExecMainStatus --value)" = "0"
backup_db=$(ls -1t /var/lib/tools/backups/tools-*.db | head -n 1)
test -s "$backup_db"

install -o root -g root -m 0755 "$work/dist/tools-server" /opt/tools/tools-server
install -o root -g root -m 0755 "$work/dist/tools-topic-import" /opt/tools/tools-topic-import
cp -a "$work/content" /opt/tools/
cp -a "$work/output" /opt/tools/
cp -a "$work/web/static/." /opt/tools/web/static/
chown -R root:root /opt/tools/content /opt/tools/output /opt/tools/web/static/topics /opt/tools/web/static/assets/topics
find /opt/tools/content /opt/tools/output /opt/tools/web/static/topics /opt/tools/web/static/assets/topics -type d -exec chmod 0755 {} +
find /opt/tools/content /opt/tools/output /opt/tools/web/static/topics /opt/tools/web/static/assets/topics -type f -exec chmod 0644 {} +
chmod 0644 /opt/tools/web/static/assets/topic.css

runuser -u tools -- env TOOLS_DB_PATH=/var/lib/tools/data/tools.db TOOLS_FILES_DIR=/srv/tools/storage/files /opt/tools/tools-topic-import -manifest /opt/tools/content/topics/manifest.json -pdf-dir /opt/tools/output/pdf -publish
systemctl start tools.service
sleep 3
systemctl is-active --quiet tools.service
curl -fsS --retry 5 --retry-connrefused --retry-delay 1 --max-time 15 https://tools.jackssybin.cn/api/health/ready

for slug in "${slugs[@]}"; do
    curl -fsS --max-time 15 "https://tools.jackssybin.cn/topics/$slug/" | grep -q '日拱资料馆'
    curl -fsS --max-time 15 "https://tools.jackssybin.cn/resources/$slug/" | grep -q "/topics/$slug/"
    test "$(curl -fsS --max-time 15 "https://tools.jackssybin.cn/download/$slug/" | grep -o 'data-kind="file"' | wc -l)" -eq 2
    curl -fsS --max-time 15 https://tools.jackssybin.cn/search-index.json | grep -q "/topics/$slug/"
    curl -fsS --max-time 15 https://tools.jackssybin.cn/sitemap.xml | grep -q "/topics/$slug/"
done

curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/resources/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/life/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/download/life/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/resources/alipan-ceekfrennvs/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/admin/
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/
systemctl is-active --quiet nginx
systemctl --user is-active --quiet hermes-gateway.service

python3 - <<'PY'
import sqlite3

slugs = (
    "howtocook-quick-start",
    "command-line-essentials",
    "javaguide-roadmap",
    "ai-for-beginners-guide",
    "ml-for-beginners-guide",
    "free-programming-books-cn",
)
connection = sqlite3.connect("file:/var/lib/tools/data/tools.db?mode=ro", uri=True)
for slug in slugs:
    row = connection.execute("SELECT id, status FROM resources WHERE slug = ?", (slug,)).fetchone()
    assert row and row[1] == "published", (slug, row)
    formats = {item[0] for item in connection.execute("""
        SELECT f.format FROM resource_files f
        JOIN resource_deliveries d ON d.id = f.delivery_id
        JOIN resources r ON r.current_version_id = d.version_id
        WHERE r.id = ? AND f.status = 'active' AND d.status = 'active'
    """, (row[0],))}
    assert formats == {"md", "pdf"}, (slug, formats)
print("DATABASE_SIX_TOPICS_AND_TWELVE_FILES_OK")
connection.close()
PY

echo
echo "BACKUP_DIRECTORY=$backup"
echo "BACKUP_DATABASE=$backup_db"
echo "SIX_TOPICS_DEPLOYED_EXISTING_SERVICES_OK"
success=1
