#!/usr/bin/env bash
set -euo pipefail

systemctl is-active --quiet nginx
systemctl is-active --quiet tools.service
if systemctl --user is-active --quiet hermes-gateway.service; then
    echo 'HERMES_SCOPE=root-user'
elif systemctl is-active --quiet hermes-gateway.service; then
    echo 'HERMES_SCOPE=system'
elif ubuntu_uid=$(id -u ubuntu) && runuser -u ubuntu -- env XDG_RUNTIME_DIR="/run/user/$ubuntu_uid" DBUS_SESSION_BUS_ADDRESS="unix:path=/run/user/$ubuntu_uid/bus" systemctl --user is-active --quiet hermes-gateway.service; then
    echo 'HERMES_SCOPE=ubuntu-user'
else
    echo 'Hermes is not active in root-user, system, or ubuntu-user scope' >&2
    exit 1
fi
curl -fsS --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/

test -x /opt/tools/tools-server
test -x /opt/tools/tools-topic-import
test -x /opt/tools/tools-backup
test -f /var/lib/tools/data/tools.db
test -d /opt/tools/web/static
test -e /srv/tools/storage/static
test -d /srv/tools/storage/files

test "$(curl -sS -o /dev/null -w '%{http_code}' --max-time 15 https://tools.jackssybin.cn/about.html)" = "404"
test "$(curl -sS -o /dev/null -w '%{http_code}' --max-time 15 https://tools.jackssybin.cn/llms.txt)" = "404"
curl -fsS --max-time 15 https://tools.jackssybin.cn/topics/ai-video-tool-selection/ | grep -Fq '开源 AI 视频工具实测选型表 v1.0'
if curl -fsS --max-time 15 https://tools.jackssybin.cn/topics/ai-video-tool-selection/ | grep -Fq '<table>'; then
    echo 'unexpected production AI table before release' >&2
    exit 1
fi

python3 - <<'PY'
import json
import sqlite3

connection = sqlite3.connect("file:/var/lib/tools/data/tools.db?mode=ro", uri=True)
schema = connection.execute("SELECT COALESCE(MAX(version), 0) FROM schema_migrations").fetchone()[0]
published = connection.execute("SELECT COUNT(*) FROM resources WHERE status = 'published'").fetchone()[0]
row = connection.execute("""
    SELECT r.id, r.status, v.id, v.version_label, v.created_at
    FROM resources r
    JOIN resource_versions v ON v.id = r.current_version_id
    WHERE r.slug = 'ai-video-tool-selection'
""").fetchone()
assert row, "missing AI resource"
assert row[3] != "v1.1（2026-11-25）", "target version already exists"
target_count = connection.execute("""
    SELECT COUNT(*) FROM resource_versions v
    JOIN resources r ON r.id = v.resource_id
    WHERE r.slug = 'ai-video-tool-selection' AND v.version_label = 'v1.1（2026-11-25）'
""").fetchone()[0]
assert target_count == 0, "target version already exists"
files = connection.execute("""
    SELECT f.format, f.sha256 FROM resource_files f
    JOIN resource_deliveries d ON d.id = f.delivery_id
    WHERE d.version_id = ? AND f.status = 'active' AND d.status = 'active'
    ORDER BY f.format
""", (row[2],)).fetchall()
print(json.dumps({
    "schema": schema,
    "publishedResources": published,
    "aiCurrentVersion": row[3],
    "aiCurrentVersionCreatedAt": row[4],
    "aiCurrentFiles": files,
}, ensure_ascii=False))
connection.close()
PY

curl -fsS --max-time 15 https://tools.jackssybin.cn/sitemap.xml | python3 -c '
import sys, xml.etree.ElementTree as ET
root = ET.fromstring(sys.stdin.read())
ns = {"s": "http://www.sitemaps.org/schemas/sitemap/0.9"}
entries = [item.find("s:loc", ns).text for item in root.findall("s:url", ns)]
assert len(entries) == len(set(entries))
assert "https://tools.jackssybin.cn/about.html" not in entries
print("SITEMAP_BEFORE_COUNT=" + str(len(entries)))
'

sha256sum /opt/tools/tools-server /opt/tools/tools-topic-import /etc/nginx/conf.d/tools.jackssybin.conf
find /opt/tools/web/static -type f -print0 | sort -z | xargs -0 sha256sum | sha256sum
find -L /srv/tools/storage/static -type f -print0 | sort -z | xargs -0 sha256sum | sha256sum
stat -c '%U:%G %a %F %n' /opt/tools/tools-server /opt/tools/tools-topic-import /opt/tools/web/static /opt/tools/web/static/topics /opt/tools/web/static/topics/ai-video-tool-selection/index.html /opt/tools/web/static/assets/topics /opt/tools/web/static/assets/topic-table.css /var/lib/tools/data/tools.db /srv/tools/storage/files /srv/tools/storage/static
readlink -f /srv/tools/storage/static
df -h /
free -m
echo 'T1_T2_T4_PREFLIGHT_OK'
