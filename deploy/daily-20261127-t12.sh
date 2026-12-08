#!/usr/bin/env bash
set -euo pipefail

work=/tmp/tools-daily-20261127-t12
package=/tmp/tools-daily-20261127-t12.tar.gz
backup=/root/tools-deploy-backups/daily-20261127-t12-$(date -u +%Y%m%dT%H%M%SZ)
backup_db=''
nginx_before=''
installed=0
service_stopped=0
start_attempted=0
success=0

check_hermes() {
    local ubuntu_uid
    if systemctl --user is-active --quiet hermes-gateway.service 2>/dev/null; then return 0; fi
    if systemctl is-active --quiet hermes-gateway.service 2>/dev/null; then return 0; fi
    ubuntu_uid=$(id -u ubuntu)
    runuser -u ubuntu -- env XDG_RUNTIME_DIR="/run/user/$ubuntu_uid" DBUS_SESSION_BUS_ADDRESS="unix:path=/run/user/$ubuntu_uid/bus" systemctl --user is-active --quiet hermes-gateway.service
}

rollback() {
    echo 'T12_ROLLBACK_START'
    systemctl stop tools.service || true
    if [ "$installed" -eq 1 ]; then
        cp -a "$backup/web-static/." /opt/tools/web/static/
    fi
    systemctl start tools.service
    systemctl is-active --quiet tools.service
    curl -fsS --retry 5 --retry-connrefused --retry-delay 1 --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null
    echo 'T12_ROLLBACK_OK_DATABASE_PRESERVED'
}

on_exit() {
    local status=$?
    trap - EXIT
    if [ "$success" -ne 1 ]; then
        if [ "$status" -eq 0 ]; then status=1; fi
        if [ "$service_stopped" -eq 1 ] || [ "$start_attempted" -eq 1 ]; then
            if ! rollback; then
                echo 'T12_ROLLBACK_FAILED_SERVICE_REQUIRES_ATTENTION' >&2
                exit 1
            fi
        fi
        echo "BACKUP_DIRECTORY=$backup" >&2
        echo "BACKUP_DATABASE=$backup_db" >&2
    fi
    exit "$status"
}
trap on_exit EXIT

test "$work" = '/tmp/tools-daily-20261127-t12'
test -f "$package"
if [ -e "$work" ]; then
    test ! -L "$work"
    rm -rf -- "$work"
fi
install -d -o root -g root -m 0700 "$work"
tar -xzf "$package" -C "$work"
(cd "$work" && sha256sum -c SHA256SUMS)
if find "$work" -type l -print -quit | grep -q .; then echo 'package symlink rejected' >&2; exit 1; fi

systemctl is-active --quiet nginx
systemctl is-active --quiet tools.service
check_hermes
curl -fsS --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/
nginx_before=$(sha256sum /etc/nginx/conf.d/tools.jackssybin.conf | awk '{print $1}')

python3 - "$work" <<'PY'
from html.parser import HTMLParser
from pathlib import Path
import json
import re
import sqlite3
import sys

work = Path(sys.argv[1])
source = work/'web/static'
production = Path('/opt/tools/web/static')
slugs = sorted(path.parent.name for path in (source/'topics').glob('*/index.html'))
assert len(slugs) == 19, slugs
expected = {'SHA256SUMS', 'ALLOWED-CHANGES.txt', 'web/static/assets/topic.css'}
expected |= {f'web/static/topics/{slug}/index.html' for slug in slugs}
actual = {path.relative_to(work).as_posix() for path in work.rglob('*') if path.is_file()}
assert actual == expected, sorted(actual ^ expected)
cover_rule = b'.topic-cover{display:block;width:100%;max-width:800px;height:auto;margin:24px 0;border-radius:16px}\n'
assert (production/'assets/topic.css').read_bytes() + cover_rule == (source/'assets/topic.css').read_bytes()

class Page(HTMLParser):
    def __init__(self):
        super().__init__(); self.active=False; self.buffer=[]; self.scripts=[]; self.images=[]; self.og=''
    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag == 'script' and attrs.get('type') == 'application/ld+json': self.active=True; self.buffer=[]
        elif tag == 'img': self.images.append(attrs.get('src'))
        elif tag == 'meta' and attrs.get('property') == 'og:image': self.og=attrs.get('content', '')
    def handle_endtag(self, tag):
        if tag == 'script' and self.active: self.scripts.append(''.join(self.buffer)); self.active=False
    def handle_data(self, data):
        if self.active: self.buffer.append(data)

def parse(path):
    page = Page(); page.feed(path.read_text(encoding='utf-8'))
    assert len(page.scripts) == 1, path
    return page, json.loads(page.scripts[0])

for slug in slugs:
    new_page, new = parse(source/'topics'/slug/'index.html')
    old_page, old = parse(production/'topics'/slug/'index.html')
    canonical = f'https://tools.jackssybin.cn/topics/{slug}/'
    assert new['url'] == canonical and new['mainEntityOfPage'] == canonical
    assert len(new['image']) == 1 and new['image'][0].startswith('https://tools.jackssybin.cn/')
    assert new['image'][0] in new_page.images and new_page.og == new['image'][0]
    assert all(str(new[key]).endswith('+08:00') for key in ('datePublished', 'dateModified'))
    assert 'url' not in old and 'image' not in old, slug
    assert all(not re.search(r'(Z|[+-]\d\d:\d\d)$', str(old[key])) for key in ('datePublished', 'dateModified'))
connection = sqlite3.connect('file:/var/lib/tools/data/tools.db?mode=ro', uri=True)
assert connection.execute('SELECT COALESCE(MAX(version), 0) FROM schema_migrations').fetchone()[0] == 7
assert connection.execute("SELECT COUNT(*) FROM resources WHERE status = 'published'").fetchone()[0] == 21
assert connection.execute("SELECT version.version_label FROM resources resource JOIN resource_versions version ON version.id = resource.current_version_id WHERE resource.slug = 'ai-video-tool-selection'").fetchone() == ('v1.1（2026-11-25）',)
connection.close()
print('T12_PACKAGE_DIFF_AND_PRECONDITIONS_OK')
PY

install -d -o root -g root -m 0700 "$backup"
cp -a /opt/tools/web/static "$backup/web-static"
cp -aL /srv/tools/storage/static "$backup/public-static"
curl -fsS --max-time 15 https://tools.jackssybin.cn/sitemap.xml -o "$backup/sitemap.before.xml"
sha256sum /opt/tools/tools-server /var/lib/tools/data/tools.db > "$backup/SHA256SUMS.before"

systemctl stop tools.service
service_stopped=1
touch "$work/backup-marker"
systemctl start tools-backup.service
test "$(systemctl show tools-backup.service -p ExecMainStatus --value)" = '0'
mapfile -t backups < <(find /var/lib/tools/backups -maxdepth 1 -type f -name 'tools-*.db' -newer "$work/backup-marker" | sort)
test "${#backups[@]}" -eq 1
backup_db=${backups[0]}
python3 - "$backup_db" <<'PY'
import sqlite3, sys
connection = sqlite3.connect(sys.argv[1])
assert connection.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
connection.close()
print('T12_BACKUP_INTEGRITY_OK')
PY

installed=1
for page in "$work"/web/static/topics/*/index.html; do
    slug=$(basename "$(dirname "$page")")
    install -o root -g root -m 0644 "$page" "/opt/tools/web/static/topics/$slug/index.html"
done
install -o root -g root -m 0644 "$work/web/static/assets/topic.css" /opt/tools/web/static/assets/topic.css
start_attempted=1
systemctl start tools.service
service_stopped=0
systemctl is-active --quiet tools.service
curl -fsS --retry 5 --retry-connrefused --retry-delay 1 --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null

python3 - "$work" <<'PY'
from html.parser import HTMLParser
from pathlib import Path
from urllib.request import build_opener, ProxyHandler
import json
import sqlite3
import sys
import xml.etree.ElementTree as ET

work = Path(sys.argv[1])
source = work/'web/static'
installed = Path('/opt/tools/web/static')
public = Path('/srv/tools/storage/static')
opener = build_opener(ProxyHandler({}))
slugs = sorted(path.parent.name for path in (source/'topics').glob('*/index.html'))
assert len(slugs) == 19

class Page(HTMLParser):
    def __init__(self):
        super().__init__(); self.active=False; self.buffer=[]; self.scripts=[]; self.images=[]; self.og=''; self.twitter=''
    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag == 'script' and attrs.get('type') == 'application/ld+json': self.active=True; self.buffer=[]
        elif tag == 'img': self.images.append(attrs.get('src'))
        elif tag == 'meta' and attrs.get('property') == 'og:image': self.og=attrs.get('content', '')
        elif tag == 'meta' and attrs.get('name') == 'twitter:image': self.twitter=attrs.get('content', '')
    def handle_endtag(self, tag):
        if tag == 'script' and self.active: self.scripts.append(''.join(self.buffer)); self.active=False
    def handle_data(self, data):
        if self.active: self.buffer.append(data)

for slug in slugs:
    relative = Path('topics')/slug/'index.html'
    expected = (source/relative).read_bytes()
    assert (installed/relative).read_bytes() == expected, slug
    assert (public/relative).read_bytes() == expected, slug
    canonical = f'https://tools.jackssybin.cn/topics/{slug}/'
    with opener.open(canonical, timeout=20) as response:
        assert response.status == 200
        html = response.read().decode('utf-8')
    page = Page(); page.feed(html)
    assert len(page.scripts) == 1
    article = json.loads(page.scripts[0])
    assert article['url'] == canonical and article['mainEntityOfPage'] == canonical
    image = article['image'][0]
    assert image in page.images and page.og == image
    assert all(str(article[key]).endswith('+08:00') for key in ('datePublished', 'dateModified'))
    with opener.open(image, timeout=20) as response:
        assert response.status == 200
        response.read()
assert (public/'assets/topic.css').read_bytes() == (source/'assets/topic.css').read_bytes()
with opener.open('https://tools.jackssybin.cn/sitemap.xml', timeout=20) as response:
    root = ET.fromstring(response.read())
namespace = {'s': 'http://www.sitemaps.org/schemas/sitemap/0.9'}
urls = [node.find('s:loc', namespace).text for node in root.findall('s:url', namespace)]
assert len(urls) == len(set(urls)) == 60
assert {f'https://tools.jackssybin.cn/topics/{slug}/' for slug in slugs}.issubset(urls)
connection = sqlite3.connect('file:/var/lib/tools/data/tools.db?mode=ro', uri=True)
assert connection.execute('SELECT COALESCE(MAX(version), 0) FROM schema_migrations').fetchone()[0] == 7
assert connection.execute("SELECT COUNT(*) FROM resources WHERE status = 'published'").fetchone()[0] == 21
assert connection.execute("SELECT version.version_label FROM resources resource JOIN resource_versions version ON version.id = resource.current_version_id WHERE resource.slug = 'ai-video-tool-selection'").fetchone() == ('v1.1（2026-11-25）',)
assert connection.execute('SELECT status FROM static_publish_jobs ORDER BY id DESC LIMIT 1').fetchone() == ('succeeded',)
connection.close()
print('T12_ALL_19_PRODUCTION_TOPICS_AND_DATABASE_OK')
PY

curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/about.html
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/llms.txt
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/resources/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/life/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/download/ai-video-tool-selection/
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/admin/
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/
systemctl is-active --quiet nginx
systemctl is-active --quiet tools.service
check_hermes
test "$nginx_before" = "$(sha256sum /etc/nginx/conf.d/tools.jackssybin.conf | awk '{print $1}')"

echo "BACKUP_DIRECTORY=$backup"
echo "BACKUP_DATABASE=$backup_db"
echo "PUBLIC_STATIC=$(readlink -f /srv/tools/storage/static)"
echo 'T12_RELEASE_OK'
success=1
trap - EXIT
rm -rf -- "$work"
rm -f -- "$package" /tmp/tools-daily-20261127-t12.sh
