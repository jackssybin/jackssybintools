#!/usr/bin/env bash
set -euo pipefail

work=/tmp/tools-ossu-core-20261201
package=/tmp/tools-ossu-core-20261201.tar.gz
release=/opt/tools/daily/20261201-ossu-core
backup=/root/tools-deploy-backups/ossu-core-20261201-$(date -u +%Y%m%dT%H%M%SZ)
backup_db=''
nginx_before=''
installed=0
import_attempted=0
service_stopped=0
success=0

slugs=(cs-programming-roadmap cs-math-course-guide cs-systems-foundations ossu-final-project-guide)
keywords=(编程基础 计算机数学 系统基础 毕业项目)
titles=(
  '计算机科学入门与核心编程学习路线'
  '计算机数学选课指南：核心数学与进阶数学'
  '计算机系统基础：组成、操作系统与网络'
  'OSSU 最终项目：方向选择与作品集验收清单'
)

check_hermes() {
    local ubuntu_uid
    if systemctl --user is-active --quiet hermes-gateway.service 2>/dev/null; then return 0; fi
    if systemctl is-active --quiet hermes-gateway.service 2>/dev/null; then return 0; fi
    ubuntu_uid=$(id -u ubuntu)
    runuser -u ubuntu -- env XDG_RUNTIME_DIR="/run/user/$ubuntu_uid" DBUS_SESSION_BUS_ADDRESS="unix:path=/run/user/$ubuntu_uid/bus" systemctl --user is-active --quiet hermes-gateway.service
}

rollback() {
    echo 'OSSU_CORE_ROLLBACK_START'
    systemctl stop tools.service || true
    if [ "$import_attempted" -eq 1 ] && [ -n "$backup_db" ] && [ -f "$backup_db" ]; then
        install -o tools -g tools -m 0600 "$backup_db" /var/lib/tools/data/tools.db
        rm -f /var/lib/tools/data/tools.db-wal /var/lib/tools/data/tools.db-shm
    fi
    if [ "$installed" -eq 1 ]; then
        install -o root -g root -m 0755 "$backup/tools-topic-import" /opt/tools/tools-topic-import
        for slug in "${slugs[@]}"; do
            rm -rf -- "/opt/tools/web/static/topics/$slug"
            rm -f -- "/opt/tools/web/static/assets/topics/$slug-cover.svg"
        done
        cp -a "$backup/web-static/." /opt/tools/web/static/
        rm -rf -- "$release"
    fi
    systemctl start tools.service
    systemctl is-active --quiet tools.service
    curl -fsS --retry 5 --retry-connrefused --retry-delay 1 --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null
    echo 'OSSU_CORE_ROLLBACK_OK'
}

on_exit() {
    local status=$?
    trap - EXIT
    if [ "$success" -ne 1 ]; then
        if [ "$status" -eq 0 ]; then status=1; fi
        if [ "$installed" -eq 1 ] || [ "$service_stopped" -eq 1 ]; then
            if ! rollback; then
                echo 'OSSU_CORE_ROLLBACK_FAILED_SERVICE_REQUIRES_ATTENTION' >&2
                exit 1
            fi
        fi
        echo "BACKUP_DIRECTORY=$backup" >&2
        echo "BACKUP_DATABASE=$backup_db" >&2
    fi
    exit "$status"
}
trap on_exit EXIT

test "$work" = '/tmp/tools-ossu-core-20261201'
test "$release" = '/opt/tools/daily/20261201-ossu-core'
test -f "$package"
test ! -e "$release"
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
curl -fsS --max-time 15 https://tools.jackssybin.cn/sitemap.xml -o "$work/sitemap.before.xml"

python3 - "$work" <<'PY'
from html.parser import HTMLParser
from pathlib import Path
import json
import sqlite3
import sys
import xml.etree.ElementTree as ET

work = Path(sys.argv[1])
slugs = ['cs-programming-roadmap', 'cs-math-course-guide', 'cs-systems-foundations', 'ossu-final-project-guide']
keywords = ['编程基础', '计算机数学', '系统基础', '毕业项目']
commit = '8f8272b1d378d31494240aa1d667aa6b045c6552'
manifest = json.loads((work/'content/topics/manifest.json').read_text(encoding='utf-8'))
assert [item['slug'] for item in manifest] == slugs
assert [item['keyword'] for item in manifest] == keywords
for item in manifest:
    assert item['versionLabel'] == '2026.12.01' and item['versionDate'] == '2026-12-01'
    assert item['upstreamCommit'] == commit and item['licenseName'] == 'MIT'
    assert item['categorySlug'] == 'computer-science'

expected = {'SHA256SUMS', 'dist/tools-topic-import', 'content/topics/manifest.json', 'web/static/llms.txt'}
for slug in slugs:
    expected |= {
        f'content/topics/{slug}/index.md', f'output/pdf/{slug}.pdf',
        f'web/static/topics/{slug}/index.html', f'web/static/topics/{slug}/search.json',
        f'web/static/topics/{slug}/meta.json', f'web/static/assets/topics/{slug}-cover.svg',
    }
actual = {path.relative_to(work).as_posix() for path in work.rglob('*') if path.is_file()}
actual.remove('sitemap.before.xml')
assert actual == expected, sorted(actual ^ expected)

class Page(HTMLParser):
    def __init__(self):
        super().__init__(); self.active=False; self.buffer=[]; self.scripts=[]; self.canonical=''
    def handle_starttag(self, tag, attrs):
        attrs=dict(attrs)
        if tag == 'script' and attrs.get('type') == 'application/ld+json': self.active=True; self.buffer=[]
        if tag == 'link' and attrs.get('rel') == 'canonical': self.canonical=attrs.get('href', '')
    def handle_endtag(self, tag):
        if tag == 'script' and self.active: self.scripts.append(''.join(self.buffer)); self.active=False
    def handle_data(self, data):
        if self.active: self.buffer.append(data)

for item in manifest:
    slug=item['slug']
    markdown=(work/f'content/topics/{slug}/index.md').read_text(encoding='utf-8')
    assert commit in markdown and 'MIT License' in markdown
    assert 'stat110.hsites.harvard.edu' not in markdown
    pdf=work/f'output/pdf/{slug}.pdf'
    assert pdf.stat().st_size > 20000 and pdf.read_bytes().startswith(b'%PDF')
    page=Page(); page.feed((work/f'web/static/topics/{slug}/index.html').read_text(encoding='utf-8'))
    assert len(page.scripts) == 1
    structured=json.loads(page.scripts[0])
    canonical=f'https://tools.jackssybin.cn/topics/{slug}/'
    assert page.canonical == canonical == structured['url'] == structured['mainEntityOfPage']
    assert structured['datePublished'] == '2026-12-01T00:00:00+08:00'
    assert structured['dateModified'] == '2026-12-01T00:00:00+08:00'
    assert json.loads((work/f'web/static/topics/{slug}/meta.json').read_text()) == {'versionDate':'2026-12-01'}

root=ET.parse(work/'sitemap.before.xml').getroot()
assert len(root.findall('{http://www.sitemaps.org/schemas/sitemap/0.9}url')) == 60
connection=sqlite3.connect('file:/var/lib/tools/data/tools.db?mode=ro',uri=True)
assert connection.execute('SELECT COALESCE(MAX(version),0) FROM schema_migrations').fetchone()[0] == 7
assert connection.execute("SELECT COUNT(*) FROM resources WHERE status='published'").fetchone()[0] == 21
for slug,keyword in zip(slugs,keywords):
    assert connection.execute('SELECT COUNT(*) FROM resources WHERE slug=?',(slug,)).fetchone()[0] == 0
    assert connection.execute('SELECT COUNT(*) FROM resources WHERE resource_keyword=? COLLATE NOCASE',(keyword,)).fetchone()[0] == 0
    assert connection.execute('SELECT COUNT(*) FROM wechat_reply_rules WHERE keyword=? COLLATE NOCASE',(keyword,)).fetchone()[0] == 0
connection.close()
print('OSSU_CORE_PACKAGE_AND_PRECONDITIONS_OK')
PY

install -d -o root -g root -m 0700 "$backup"
cp -a /opt/tools/tools-topic-import "$backup/tools-topic-import"
cp -a /opt/tools/web/static "$backup/web-static"
cp -a "$work/sitemap.before.xml" "$backup/sitemap.before.xml"
sha256sum /opt/tools/tools-topic-import /var/lib/tools/data/tools.db /etc/nginx/conf.d/tools.jackssybin.conf > "$backup/SHA256SUMS.before"
find /opt/tools/web/static -type f -print0 | sort -z | xargs -0 sha256sum > "$backup/web-static.sha256"

systemctl stop tools.service
service_stopped=1
cp -aL /srv/tools/storage/static "$backup/public-static"
systemctl start tools-backup.service
test "$(systemctl show tools-backup.service -p ExecMainStatus --value)" = '0'
backup_db=$(ls -1t /var/lib/tools/backups/tools-*.db | head -n 1)
test -s "$backup_db"
python3 - "$backup_db" <<'PY'
import sqlite3,sys
connection=sqlite3.connect(sys.argv[1])
assert connection.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
assert connection.execute("SELECT COUNT(*) FROM resources WHERE status='published'").fetchone()[0] == 21
print('OSSU_CORE_BACKUP_INTEGRITY_OK')
PY
sha256sum "$backup_db" > "$backup/database.sha256"

installed=1
install -o root -g root -m 0755 "$work/dist/tools-topic-import" /opt/tools/tools-topic-import.new
mv /opt/tools/tools-topic-import.new /opt/tools/tools-topic-import
install -d -o root -g root -m 0755 /opt/tools/daily "$release" "$release/content/topics" "$release/output/pdf"
cp -a "$work/content/topics/manifest.json" "$release/content/topics/manifest.json"
for slug in "${slugs[@]}"; do
    test ! -e "/opt/tools/web/static/topics/$slug"
    test ! -e "/opt/tools/web/static/assets/topics/$slug-cover.svg"
    cp -a "$work/content/topics/$slug" "$release/content/topics/$slug"
    cp -a "$work/output/pdf/$slug.pdf" "$release/output/pdf/$slug.pdf"
    cp -a "$work/web/static/topics/$slug" "/opt/tools/web/static/topics/$slug"
    cp -a "$work/web/static/assets/topics/$slug-cover.svg" "/opt/tools/web/static/assets/topics/$slug-cover.svg"
done
cp -a "$work/web/static/llms.txt" /opt/tools/web/static/llms.txt
chown -R root:root "$release"
find "$release" -type d -exec chmod 0755 {} +
find "$release" -type f -exec chmod 0644 {} +
chown -R root:root /opt/tools/web/static/topics /opt/tools/web/static/assets/topics
find /opt/tools/web/static/topics /opt/tools/web/static/assets/topics -type d -exec chmod 0755 {} +
find /opt/tools/web/static/topics /opt/tools/web/static/assets/topics -type f -exec chmod 0644 {} +
chown root:root /opt/tools/web/static/llms.txt
chmod 0644 /opt/tools/web/static/llms.txt

import_attempted=1
runuser -u tools -- env TOOLS_DB_PATH=/var/lib/tools/data/tools.db TOOLS_FILES_DIR=/srv/tools/storage/files /opt/tools/tools-topic-import -manifest "$release/content/topics/manifest.json" -pdf-dir "$release/output/pdf" -publish | tee "$backup/import.json"
systemctl start tools.service
systemctl is-active --quiet tools.service
curl -fsS --retry 10 --retry-connrefused --retry-delay 1 --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null

python3 - "$release" "$backup_db" <<'PY'
from pathlib import Path
import hashlib,sqlite3,sys
release=Path(sys.argv[1])
before=sqlite3.connect(sys.argv[2])
after=sqlite3.connect('file:/var/lib/tools/data/tools.db?mode=ro',uri=True)
slugs=['cs-programming-roadmap','cs-math-course-guide','cs-systems-foundations','ossu-final-project-guide']
keywords=['编程基础','计算机数学','系统基础','毕业项目']
commit='8f8272b1d378d31494240aa1d667aa6b045c6552'
assert after.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
assert after.execute("SELECT COUNT(*) FROM resources WHERE status='published'").fetchone()[0] == 25
query='SELECT slug,title,resource_keyword,status,current_version_id FROM resources'
before_rows={row[0]:row[1:] for row in before.execute(query)}
after_rows={row[0]:row[1:] for row in after.execute(query)}
assert set(after_rows)-set(before_rows) == set(slugs)
for slug in before_rows: assert after_rows[slug] == before_rows[slug],slug
for slug,keyword in zip(slugs,keywords):
    row=after.execute('''SELECT r.id,r.title,r.resource_keyword,r.status,v.id,v.version_label,v.upstream_commit
        FROM resources r JOIN resource_versions v ON v.id=r.current_version_id WHERE r.slug=?''',(slug,)).fetchone()
    assert row and row[2:] == (keyword,'published',row[4],'2026.12.01',commit),row
    files={entry[0]:entry[1] for entry in after.execute('''SELECT f.format,f.sha256 FROM resource_files f
        JOIN resource_deliveries d ON d.id=f.delivery_id
        WHERE d.version_id=? AND f.status='active' AND d.status='active' ''',(row[4],))}
    expected={
        'md':hashlib.sha256((release/f'content/topics/{slug}/index.md').read_bytes()).hexdigest(),
        'pdf':hashlib.sha256((release/f'output/pdf/{slug}.pdf').read_bytes()).hexdigest(),
    }
    assert files == expected,(slug,files,expected)
    route=after.execute("SELECT slug FROM resources WHERE resource_keyword=? COLLATE NOCASE AND status='published' AND download_policy!='paused'",(keyword,)).fetchall()
    assert route == [(slug,)],route
before.close();after.close()
print('OSSU_CORE_DATABASE_25_RESOURCES_AND_FILES_OK')
PY

for index in "${!slugs[@]}"; do
    slug=${slugs[$index]}
    keyword=${keywords[$index]}
    title=${titles[$index]}
    curl -fsS --retry 10 --retry-delay 1 --max-time 15 "https://tools.jackssybin.cn/topics/$slug/" | grep -Fq "$title"
    curl -fsS --max-time 15 "https://tools.jackssybin.cn/resources/$slug/" | grep -Fq "/topics/$slug/"
    download=$(curl -fsS --max-time 15 "https://tools.jackssybin.cn/download/$slug/")
    printf '%s' "$download" | grep -Fq "$keyword"
    test "$(printf '%s' "$download" | grep -o 'data-kind="file"' | wc -l)" -eq 2
    curl -fsS --max-time 15 "https://tools.jackssybin.cn/assets/topics/$slug-cover.svg" | cmp -s - "$work/web/static/assets/topics/$slug-cover.svg"
    curl -fsS --max-time 15 https://tools.jackssybin.cn/search-index.json | grep -Fq "/topics/$slug/"
    curl -fsS --max-time 15 https://tools.jackssybin.cn/llms.txt | grep -Fq "/topics/$slug/"
done
curl -fsS --max-time 15 https://tools.jackssybin.cn/sitemap.xml -o "$work/sitemap.after.xml"
python3 - "$work/sitemap.after.xml" <<'PY'
import sys,xml.etree.ElementTree as ET
slugs=['cs-programming-roadmap','cs-math-course-guide','cs-systems-foundations','ossu-final-project-guide']
root=ET.parse(sys.argv[1]).getroot(); ns={'s':'http://www.sitemaps.org/schemas/sitemap/0.9'}
entries={node.find('s:loc',ns).text:node.find('s:lastmod',ns).text for node in root.findall('s:url',ns)}
assert len(entries) == 64,len(entries)
for slug in slugs:
    url=f'https://tools.jackssybin.cn/topics/{slug}/'
    assert entries.get(url) == '2026-12-01',(slug,entries.get(url))
    assert f'https://tools.jackssybin.cn/resources/{slug}/' not in entries
print('OSSU_CORE_SITEMAP_64_URLS_OK')
PY
curl -fsS --max-time 15 https://tools.jackssybin.cn/ | grep -Fq '25 份资料'
curl -fsS --max-time 15 https://tools.jackssybin.cn/topics/ | grep -Fq 'cs-programming-roadmap'
curl -fsS --max-time 15 https://tools.jackssybin.cn/topics/computer-science-roadmap/ | grep -Fq '计算机科学自学路线'
curl -fsS --max-time 15 https://tools.jackssybin.cn/download/computer-science-roadmap/ | grep -Fq '计算机自学'
curl -fsS --max-time 15 https://tools.jackssybin.cn/resources/ai-video-tool-selection/ >/dev/null
curl -fsS --max-time 15 https://tools.jackssybin.cn/life/ >/dev/null
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/
systemctl is-active --quiet nginx
systemctl is-active --quiet tools.service
check_hermes
test "$nginx_before" = "$(sha256sum /etc/nginx/conf.d/tools.jackssybin.conf | awk '{print $1}')"

cp -a "$work/sitemap.after.xml" "$backup/sitemap.after.xml"
sha256sum /opt/tools/tools-topic-import /var/lib/tools/data/tools.db > "$backup/SHA256SUMS.after"
rm -rf -- "$work"
rm -f -- "$package"
success=1
echo "OSSU_CORE_BATCH1_PUBLISHED_OK resources=25 topics=23 sitemap=64 backup=$backup database=$backup_db"
