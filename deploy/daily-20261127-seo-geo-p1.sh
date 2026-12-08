#!/usr/bin/env bash
set -euo pipefail

slug=ai-video-tool-selection
release=/opt/tools/daily/20261127-seo-geo-p1
work=/tmp/tools-daily-20261127-seo-geo-p1
package=/tmp/tools-daily-20261127-seo-geo-p1.tar.gz
backup=/root/tools-deploy-backups/daily-20261127-seo-geo-p1-$(date -u +%Y%m%dT%H%M%SZ)
backup_db=''
nginx_before=''
installed=0
import_attempted=0
service_stopped=0
start_attempted=0
success=0

check_hermes() {
    local ubuntu_uid
    if systemctl --user is-active --quiet hermes-gateway.service 2>/dev/null; then
        return 0
    fi
    if systemctl is-active --quiet hermes-gateway.service 2>/dev/null; then
        return 0
    fi
    ubuntu_uid=$(id -u ubuntu)
    runuser -u ubuntu -- env XDG_RUNTIME_DIR="/run/user/$ubuntu_uid" DBUS_SESSION_BUS_ADDRESS="unix:path=/run/user/$ubuntu_uid/bus" systemctl --user is-active --quiet hermes-gateway.service
}

rollback_before_start() {
    echo 'T1_T2_T4_PRESTART_ROLLBACK_START'
    systemctl stop tools.service || true
    if [ "$import_attempted" -eq 1 ] && [ -n "$backup_db" ] && [ -f "$backup_db" ]; then
        install -o tools -g tools -m 0600 "$backup_db" /var/lib/tools/data/tools.db
        rm -f /var/lib/tools/data/tools.db-wal /var/lib/tools/data/tools.db-shm
    fi
    if [ "$installed" -eq 1 ]; then
        cp -a "$backup/tools-server" /opt/tools/tools-server
        cp -a "$backup/tools-topic-import" /opt/tools/tools-topic-import
        rm -rf -- /opt/tools/web/static
        cp -a "$backup/web-static" /opt/tools/web/static
        rm -rf -- /srv/tools/storage/static
        cp -a "$backup/public-static" /srv/tools/storage/static
    fi
    systemctl start tools.service
    curl -fsS --retry 5 --retry-connrefused --retry-delay 1 --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null
    echo 'T1_T2_T4_PRESTART_ROLLBACK_OK'
}

on_exit() {
    local status=$?
    trap - EXIT
    if [ "$success" -ne 1 ]; then
        if [ "$status" -eq 0 ]; then
            status=1
        fi
        if [ "$start_attempted" -eq 1 ]; then
            systemctl stop tools.service || true
            echo 'T1_T2_T4_POSTSTART_FAILURE_SERVICE_STOPPED_DATABASE_PRESERVED' >&2
            echo "BACKUP_DIRECTORY=$backup" >&2
            echo "BACKUP_DATABASE=$backup_db" >&2
        elif [ "$service_stopped" -eq 1 ]; then
            rollback_before_start || true
        fi
    fi
    exit "$status"
}

trap on_exit EXIT

test "$work" = '/tmp/tools-daily-20261127-seo-geo-p1'
test "$release" = '/opt/tools/daily/20261127-seo-geo-p1'
test -f "$package"
test ! -e "$release"
if [ -e "$work" ]; then
    test ! -L "$work"
    rm -rf -- "$work"
fi
install -d -o root -g root -m 0700 "$work"
tar -xzf "$package" -C "$work"
(cd "$work" && sha256sum -c SHA256SUMS)

systemctl is-active --quiet nginx
systemctl is-active --quiet tools.service
check_hermes
curl -fsS --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/
test "$(curl -sS -o /dev/null -w '%{http_code}' --max-time 15 https://tools.jackssybin.cn/about.html)" = '404'
test "$(curl -sS -o /dev/null -w '%{http_code}' --max-time 15 https://tools.jackssybin.cn/llms.txt)" = '404'
nginx_before=$(sha256sum /etc/nginx/conf.d/tools.jackssybin.conf | awk '{print $1}')

python3 - "$work" <<'PY'
import hashlib
import difflib
import json
from pathlib import Path
import re
import sqlite3
import sys

work = Path(sys.argv[1])
source = work / 'web/static'
production = Path('/opt/tools/web/static')
manifest = json.loads((work / 'content/topics/manifest.json').read_text(encoding='utf-8'))
assert len(manifest) == 1
item = manifest[0]
assert item['slug'] == 'ai-video-tool-selection'
assert item['versionLabel'] == 'v1.1（2026-11-25）'
assert item['versionDate'] == '2026-11-25'
assert item['publishedDate'] == '2026-11-22'
full_manifest = json.loads((work / 'content/topics/all-manifest.json').read_text(encoding='utf-8'))
assert len(full_manifest) == 19
slugs = {entry['slug'] for entry in full_manifest}
assert {path.name for path in (source / 'topics').iterdir() if path.is_dir()} == slugs
assert {path.name for path in (production / 'topics').iterdir() if path.is_dir()} == slugs
assert not (production / 'llms.txt').exists()
navigation = '<a href="/about.html">关于</a>'
mismatches = []
for slug in sorted(slugs):
    for name in ('search.json', 'meta.json'):
        if slug != 'ai-video-tool-selection':
            assert (source / 'topics'/slug/name).read_bytes() == (production / 'topics'/slug/name).read_bytes(), f'{slug}/{name}'
    new_page = (source / 'topics'/slug/'index.html').read_text(encoding='utf-8')
    old_page = (production / 'topics'/slug/'index.html').read_text(encoding='utf-8')
    assert navigation in new_page, slug
    if slug != 'ai-video-tool-selection':
        assert navigation not in old_page, slug
        normalized = new_page.replace(navigation, '')
        if slug == 'tools-download-guide':
            with_suffix = '日拱资料馆下载指南：公众号关键字与配对码使用说明｜日拱资料馆'
            without_suffix = '日拱资料馆下载指南：公众号关键字与配对码使用说明'
            assert normalized.count(with_suffix) == 2
            normalized = normalized.replace(with_suffix, without_suffix)
        if normalized != old_page:
            print(''.join(difflib.unified_diff(old_page.splitlines(keepends=True), normalized.splitlines(keepends=True), fromfile='production/'+slug, tofile='package/'+slug)))
            mismatches.append(slug)
    else:
        assert 'v1.0' in old_page and '<table>' not in old_page
        assert 'v1.1' in new_page and new_page.count('<table>') == 1
assert not mismatches, mismatches
for cover in (source / 'assets/topics').glob('*-cover.svg'):
    if cover.name != 'ai-video-tool-selection-cover.svg':
        assert cover.read_bytes() == (production / 'assets/topics'/cover.name).read_bytes(), cover.name
assert (source / 'assets/topic-table.css').read_bytes() == (production / 'assets/topic-table.css').read_bytes()
llms = (source / 'llms.txt').read_text(encoding='utf-8')
links = re.findall(r'https://tools\.jackssybin\.cn/topics/([a-z0-9-]+)/', llms)
assert len(links) == len(set(links)) == 19 and set(links) == slugs
assert 'ai-video-tool-selection' in links and 'v1.1' in next(line for line in llms.splitlines() if 'ai-video-tool-selection' in line)
connection = sqlite3.connect('file:/var/lib/tools/data/tools.db?mode=ro', uri=True)
assert connection.execute('SELECT COALESCE(MAX(version), 0) FROM schema_migrations').fetchone()[0] == 7
assert connection.execute("SELECT COUNT(*) FROM resources WHERE status = 'published'").fetchone()[0] == 21
current = connection.execute("""
    SELECT version.version_label FROM resources resource
    JOIN resource_versions version ON version.id = resource.current_version_id
    WHERE resource.slug = 'ai-video-tool-selection'
""").fetchone()
assert current == ('v1.0（2026-11-22）',), current
assert connection.execute("""
    SELECT COUNT(*) FROM resource_versions version
    JOIN resources resource ON resource.id = version.resource_id
    WHERE resource.slug = 'ai-video-tool-selection' AND version.version_label = 'v1.1（2026-11-25）'
""").fetchone()[0] == 0
connection.close()
print('PRODUCTION_STATIC_DIFF_AND_PRECONDITIONS_OK')
PY

install -d -o root -g root -m 0700 "$backup"
cp -a /opt/tools/tools-server "$backup/tools-server"
cp -a /opt/tools/tools-topic-import "$backup/tools-topic-import"
cp -a /opt/tools/web/static "$backup/web-static"
curl -fsS --max-time 15 https://tools.jackssybin.cn/sitemap.xml -o "$backup/sitemap.before.xml"
sha256sum /opt/tools/tools-server /opt/tools/tools-topic-import /var/lib/tools/data/tools.db > "$backup/SHA256SUMS.before"
find /opt/tools/web/static -type f -print0 | sort -z | xargs -0 sha256sum > "$backup/web-static.sha256"

systemctl stop tools.service
service_stopped=1
cp -a /srv/tools/storage/static "$backup/public-static"
find -L /srv/tools/storage/static -type f -print0 | sort -z | xargs -0 sha256sum > "$backup/public-static.sha256"
systemctl start tools-backup.service
test "$(systemctl show tools-backup.service -p ExecMainStatus --value)" = '0'
backup_db=$(ls -1t /var/lib/tools/backups/tools-*.db | head -n 1)
test -s "$backup_db"
python3 - "$backup_db" <<'PY'
import sqlite3
import sys

connection = sqlite3.connect(sys.argv[1])
assert connection.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
assert connection.execute("SELECT COUNT(*) FROM resources WHERE status = 'published'").fetchone()[0] == 21
connection.close()
print('BACKUP_INTEGRITY_OK')
PY
sha256sum "$backup_db" > "$backup/database.sha256"

installed=1
install -o root -g root -m 0755 "$work/dist/tools-server" /opt/tools/tools-server
install -o root -g root -m 0755 "$work/dist/tools-topic-import" /opt/tools/tools-topic-import
install -d -o root -g root -m 0755 /opt/tools/daily "$release"
cp -a "$work/content/topics/manifest.json" "$release/manifest.json"
cp -a "$work/content/topics/ai-video-tool-selection" "$release/ai-video-tool-selection"
install -d -o root -g root -m 0755 "$release/pdf"
cp -a "$work/output/pdf/ai-video-tool-selection.pdf" "$release/pdf/ai-video-tool-selection.pdf"
cp -a "$work/web/static/topics/." /opt/tools/web/static/topics/
cp -a "$work/web/static/assets/topics/." /opt/tools/web/static/assets/topics/
cp -a "$work/web/static/assets/topic-table.css" /opt/tools/web/static/assets/topic-table.css
cp -a "$work/web/static/llms.txt" /opt/tools/web/static/llms.txt
chown -R root:root "$release" /opt/tools/web/static/topics /opt/tools/web/static/assets/topics
chown root:root /opt/tools/web/static/assets/topic-table.css /opt/tools/web/static/llms.txt
find "$release" /opt/tools/web/static/topics /opt/tools/web/static/assets/topics -type d -exec chmod 0755 {} +
find "$release" /opt/tools/web/static/topics /opt/tools/web/static/assets/topics -type f -exec chmod 0644 {} +
chmod 0644 /opt/tools/web/static/assets/topic-table.css /opt/tools/web/static/llms.txt

import_attempted=1
runuser -u tools -- env TOOLS_DB_PATH=/var/lib/tools/data/tools.db TOOLS_FILES_DIR=/srv/tools/storage/files /opt/tools/tools-topic-import -manifest "$release/manifest.json" -pdf-dir "$release/pdf" -publish | tee "$backup/import.json"

python3 - "$release" <<'PY'
import hashlib
from pathlib import Path
import sqlite3
import sys

release = Path(sys.argv[1])
connection = sqlite3.connect('file:/var/lib/tools/data/tools.db?mode=ro', uri=True)
assert connection.execute('SELECT COALESCE(MAX(version), 0) FROM schema_migrations').fetchone()[0] == 7
assert connection.execute("SELECT COUNT(*) FROM resources WHERE status = 'published'").fetchone()[0] == 21
row = connection.execute("""
    SELECT resource.id, resource.status, version.id, version.version_label
    FROM resources resource
    JOIN resource_versions version ON version.id = resource.current_version_id
    WHERE resource.slug = 'ai-video-tool-selection'
""").fetchone()
assert row and row[1] == 'published' and row[3] == 'v1.1（2026-11-25）', row
files = {entry[0]: entry[1] for entry in connection.execute("""
    SELECT file.format, file.sha256 FROM resource_files file
    JOIN resource_deliveries delivery ON delivery.id = file.delivery_id
    WHERE delivery.version_id = ? AND file.status = 'active' AND delivery.status = 'active'
""", (row[2],))}
expected = {
    'md': hashlib.sha256((release/'ai-video-tool-selection/index.md').read_bytes()).hexdigest(),
    'pdf': hashlib.sha256((release/'pdf/ai-video-tool-selection.pdf').read_bytes()).hexdigest(),
}
assert files == expected, (files, expected)
assert connection.execute("""
    SELECT COUNT(*) FROM resource_versions version
    JOIN resources resource ON resource.id = version.resource_id
    WHERE resource.slug = 'ai-video-tool-selection' AND version.version_label = 'v1.0（2026-11-22）'
""").fetchone()[0] == 1
connection.close()
print('AI_V1_1_DATABASE_AND_PRIVATE_FILES_OK')
PY

start_attempted=1
systemctl start tools.service
service_stopped=0
systemctl is-active --quiet tools.service
curl -fsS --retry 5 --retry-connrefused --retry-delay 1 --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null
curl -fsS --max-time 15 https://tools.jackssybin.cn/about.html -o "$work/about.html"
curl -fsS --max-time 15 https://tools.jackssybin.cn/llms.txt -o "$work/llms.after.txt"
curl -fsS --max-time 15 https://tools.jackssybin.cn/topics/ai-video-tool-selection/ -o "$work/ai.after.html"
curl -fsS --max-time 15 https://tools.jackssybin.cn/sitemap.xml -o "$work/sitemap.after.xml"
curl -fsS --max-time 15 https://tools.jackssybin.cn/topics/ -o "$work/topics.after.html"

python3 - "$work" "$backup" <<'PY'
from html.parser import HTMLParser
from pathlib import Path
import re
import sys
import xml.etree.ElementTree as ET

work = Path(sys.argv[1])
backup = Path(sys.argv[2])
about = (work/'about.html').read_text(encoding='utf-8')
for expected in ('日拱资料馆是日拱一卒（jackssybin）旗下资料站', 'href="https://jackssybin.cn/about.html"', '<link rel="canonical" href="https://tools.jackssybin.cn/about.html">', '<title>关于日拱资料馆｜日拱资料馆</title>'):
    assert expected in about, expected
llms = (work/'llms.after.txt').read_text(encoding='utf-8')
links = re.findall(r'https://tools\.jackssybin\.cn/topics/([a-z0-9-]+)/', llms)
assert len(links) == len(set(links)) == 19
assert 'v1.1' in next(line for line in llms.splitlines() if 'ai-video-tool-selection' in line)
class TableParser(HTMLParser):
    def __init__(self):
        super().__init__()
        self.tables = 0
        self.headers = 0
        self.body_rows = 0
        self.in_body = False
    def handle_starttag(self, tag, attrs):
        if tag == 'table':
            self.tables += 1
        elif tag == 'th':
            self.headers += 1
        elif tag == 'tbody':
            self.in_body = True
        elif tag == 'tr' and self.in_body:
            self.body_rows += 1
    def handle_endtag(self, tag):
        if tag == 'tbody':
            self.in_body = False
parser = TableParser()
parser.feed((work/'ai.after.html').read_text(encoding='utf-8'))
assert (parser.tables, parser.headers, parser.body_rows) == (1, 4, 8)
assert '<a href="/about.html">关于</a>' in (work/'topics.after.html').read_text(encoding='utf-8')
namespace = {'s': 'http://www.sitemaps.org/schemas/sitemap/0.9'}
def entries(path):
    root = ET.fromstring(path.read_text(encoding='utf-8'))
    result = {entry.find('s:loc', namespace).text: entry.find('s:lastmod', namespace).text for entry in root.findall('s:url', namespace)}
    assert len(result) == len(root.findall('s:url', namespace))
    return result
before = entries(backup/'sitemap.before.xml')
after = entries(work/'sitemap.after.xml')
assert len(before) == 59 and len(after) == 60
assert set(before).issubset(after)
assert set(after)-set(before) == {'https://tools.jackssybin.cn/about.html'}
assert after['https://tools.jackssybin.cn/topics/ai-video-tool-selection/'] == '2026-11-25'
raw = (work/'sitemap.after.xml').read_text(encoding='utf-8')
assert not any('\u4e00' <= character <= '\u9fff' for character in raw)
print('T1_T2_T4_ONLINE_CONTENT_AND_SITEMAP_OK')
PY

curl -fsS --max-time 15 https://tools.jackssybin.cn/resources/ai-video-tool-selection/ | grep -Fq '<link rel="canonical" href="https://tools.jackssybin.cn/topics/ai-video-tool-selection/">'
test "$(curl -fsS --max-time 15 https://tools.jackssybin.cn/download/ai-video-tool-selection/ | grep -o 'data-kind="file"' | wc -l)" -eq 2
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/resources/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/life/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/admin/
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/
systemctl is-active --quiet nginx
systemctl is-active --quiet tools.service
check_hermes
test "$nginx_before" = "$(sha256sum /etc/nginx/conf.d/tools.jackssybin.conf | awk '{print $1}')"

echo "BACKUP_DIRECTORY=$backup"
echo "BACKUP_DATABASE=$backup_db"
echo 'T1_T2_T4_RELEASE_OK'
success=1
rm -rf -- "$work"
rm -f -- "$package" /tmp/tools-daily-20261127-seo-geo-p1.sh
