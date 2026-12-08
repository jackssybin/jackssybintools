#!/usr/bin/env bash
set -euo pipefail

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

systemctl is-active --quiet nginx
systemctl is-active --quiet tools.service
check_hermes
curl -fsS --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null
curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/
test -x /opt/tools/tools-server
test -x /opt/tools/tools-backup
test -f /var/lib/tools/data/tools.db
test -d /opt/tools/web/static
test -e /srv/tools/storage/static
test -d /srv/tools/storage/files

python3 - <<'PY'
from html.parser import HTMLParser
from pathlib import Path
from urllib.request import urlopen
import json
import re
import sqlite3
import xml.etree.ElementTree as ET

class Page(HTMLParser):
    def __init__(self):
        super().__init__()
        self.active = False
        self.buffer = []
        self.scripts = []
    def handle_starttag(self, tag, attrs):
        if tag == 'script' and dict(attrs).get('type') == 'application/ld+json':
            self.active = True
            self.buffer = []
    def handle_endtag(self, tag):
        if tag == 'script' and self.active:
            self.scripts.append(''.join(self.buffer))
            self.active = False
    def handle_data(self, data):
        if self.active:
            self.buffer.append(data)

slugs = sorted(path.name for path in Path('/opt/tools/web/static/topics').iterdir() if path.is_dir())
assert len(slugs) == 19, slugs
for slug in slugs:
    url = f'https://tools.jackssybin.cn/topics/{slug}/'
    with urlopen(url, timeout=20) as response:
        assert response.status == 200
        html = response.read().decode('utf-8')
    page = Page()
    page.feed(html)
    assert len(page.scripts) == 1, slug
    article = json.loads(page.scripts[0])
    assert 'url' not in article and 'image' not in article, slug
    for key in ('datePublished', 'dateModified'):
        assert not re.search(r'(Z|[+-]\d\d:\d\d)$', str(article[key])), (slug, key)
print('PRODUCTION_T12_NOT_YET_APPLIED_FOR_19_TOPICS')

with urlopen('https://tools.jackssybin.cn/sitemap.xml', timeout=20) as response:
    root = ET.fromstring(response.read())
namespace = {'s': 'http://www.sitemaps.org/schemas/sitemap/0.9'}
urls = [node.find('s:loc', namespace).text for node in root.findall('s:url', namespace)]
assert len(urls) == len(set(urls)) == 60
connection = sqlite3.connect('file:/var/lib/tools/data/tools.db?mode=ro', uri=True)
assert connection.execute('SELECT COALESCE(MAX(version), 0) FROM schema_migrations').fetchone()[0] == 7
assert connection.execute("SELECT COUNT(*) FROM resources WHERE status = 'published'").fetchone()[0] == 21
current = connection.execute("""
    SELECT version.version_label FROM resources resource
    JOIN resource_versions version ON version.id = resource.current_version_id
    WHERE resource.slug = 'ai-video-tool-selection'
""").fetchone()
assert current == ('v1.1（2026-11-25）',), current
connection.close()
print('DATABASE_BASELINE_UNCHANGED_SCHEMA_7_RESOURCES_21')
PY

sha256sum /opt/tools/tools-server /opt/tools/tools-topic-import /etc/nginx/conf.d/tools.jackssybin.conf
find /opt/tools/web/static -type f -print0 | sort -z | xargs -0 sha256sum | sha256sum
find -L /srv/tools/storage/static -type f -print0 | sort -z | xargs -0 sha256sum | sha256sum
stat -c '%U:%G %a %F %n' /opt/tools/web/static /opt/tools/web/static/topics /opt/tools/web/static/assets /var/lib/tools/data/tools.db /srv/tools/storage/static
df -h /
free -m
echo 'T12_PREFLIGHT_OK'
