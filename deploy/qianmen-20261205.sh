#!/usr/bin/env bash
set -euo pipefail

work=/tmp/tools-qianmen-20261205
package=/tmp/tools-qianmen-20261205.tar.gz
release=/opt/tools/daily/20261205-qianmen
slug=qianmen-108-ju
keyword='千门108局'
title='千门108局：揭秘江湖骗局的古老智慧与现代启示'
expected_sha256=7c6f05183fbd42ed330c71bc29774764b2ead8855cfdc0135159ae230806fe84
expected_bytes=16141015
backup=/root/tools-deploy-backups/qianmen-20261205-$(date -u +%Y%m%dT%H%M%SZ)
backup_db=''
nginx_before=''
static_backed_up=0
installed=0
import_attempted=0
service_stopped=0
success=0

check_hermes() {
    local ubuntu_uid
    if systemctl --user is-active --quiet hermes-gateway.service 2>/dev/null; then return 0; fi
    if systemctl is-active --quiet hermes-gateway.service 2>/dev/null; then return 0; fi
    ubuntu_uid=$(id -u ubuntu)
    runuser -u ubuntu -- env XDG_RUNTIME_DIR="/run/user/$ubuntu_uid" DBUS_SESSION_BUS_ADDRESS="unix:path=/run/user/$ubuntu_uid/bus" systemctl --user is-active --quiet hermes-gateway.service
}

rollback() {
    echo 'QIANMEN_ROLLBACK_START'
    systemctl stop tools.service || true
    if [ "$import_attempted" -eq 1 ] && [ -f "$backup/import.json" ]; then
        local storage_key
        storage_key=$(python3 - "$backup/import.json" <<'PY'
import json, sys
try:
    key = json.load(open(sys.argv[1], encoding='utf-8'))['storageKey']
    assert len(key) == 36 and key.endswith('.pdf') and '/' not in key
    print(key)
except Exception:
    pass
PY
)
        if [ -n "$storage_key" ]; then rm -f -- "/srv/tools/storage/files/$storage_key"; fi
    fi
    if [ "$import_attempted" -eq 1 ] && [ -n "$backup_db" ] && [ -f "$backup_db" ]; then
        install -o tools -g tools -m 0600 "$backup_db" /var/lib/tools/data/tools.db
        rm -f /var/lib/tools/data/tools.db-wal /var/lib/tools/data/tools.db-shm
    fi
    rm -f -- /opt/tools/web/static/assets/qianmen-108-ju-cover.svg
    if [ "$static_backed_up" -eq 1 ]; then cp -a "$backup/web-static/." /opt/tools/web/static/; fi
    rm -rf -- "$release"
    systemctl start tools.service
    systemctl is-active --quiet tools.service
    curl -fsS --retry 5 --retry-connrefused --retry-delay 1 --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null
    echo 'QIANMEN_ROLLBACK_OK'
}

on_exit() {
    local status=$?
    trap - EXIT
    if [ "$success" -ne 1 ]; then
        if [ "$status" -eq 0 ]; then status=1; fi
        if [ "$import_attempted" -eq 1 ] || [ "$installed" -eq 1 ] || [ "$service_stopped" -eq 1 ]; then
            if ! rollback; then
                echo 'QIANMEN_ROLLBACK_FAILED_SERVICE_REQUIRES_ATTENTION' >&2
                exit 1
            fi
        fi
        echo "BACKUP_DIRECTORY=$backup" >&2
    fi
    exit "$status"
}
trap on_exit EXIT

test "$work" = '/tmp/tools-qianmen-20261205'
test "$release" = '/opt/tools/daily/20261205-qianmen'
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
test "$(stat -c %s "$work/source.pdf")" = "$expected_bytes"
echo "$expected_sha256  $work/source.pdf" | sha256sum -c -

systemctl is-active --quiet nginx
systemctl is-active --quiet tools.service
check_hermes
curl -fsS --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/
test ! -e /opt/tools/web/static/assets/qianmen-108-ju-cover.svg
nginx_before=$(sha256sum /etc/nginx/conf.d/tools.jackssybin.conf | awk '{print $1}')

python3 - <<'PY'
import sqlite3
connection = sqlite3.connect('file:/var/lib/tools/data/tools.db?mode=ro', uri=True)
assert connection.execute("SELECT COUNT(*) FROM resources").fetchone()[0] == 25
assert connection.execute("SELECT COUNT(*) FROM resources WHERE slug=? OR resource_keyword=? COLLATE NOCASE", ('qianmen-108-ju', '千门108局')).fetchone()[0] == 0
assert connection.execute("SELECT id FROM categories WHERE slug='life-skills' AND status='active'").fetchone()
assert connection.execute("PRAGMA integrity_check").fetchone()[0] == 'ok'
connection.close()
print('QIANMEN_PREFLIGHT_OK')
PY

install -d -o root -g root -m 0700 "$backup"
curl -fsS --max-time 15 https://tools.jackssybin.cn/sitemap.xml -o "$backup/sitemap.before.xml"
sha256sum /opt/tools/tools-server /var/lib/tools/data/tools.db /etc/nginx/conf.d/tools.jackssybin.conf > "$backup/SHA256SUMS.before"
cp -a /opt/tools/web/static "$backup/web-static"
static_backed_up=1
find /opt/tools/web/static -type f -print0 | sort -z | xargs -0 sha256sum > "$backup/web-static.sha256"

systemctl stop tools.service
service_stopped=1
systemctl start tools-backup.service
test "$(systemctl show tools-backup.service -p ExecMainStatus --value)" = '0'
latest_backup=$(ls -1t /var/lib/tools/backups/tools-*.db | head -n 1)
test -s "$latest_backup"
cp -a "$latest_backup" "$backup/tools.db"
backup_db="$backup/tools.db"

install -o root -g root -m 0644 "$work/cover.svg" /opt/tools/web/static/assets/qianmen-108-ju-cover.svg
installed=1
install -d -o root -g root -m 0755 "$release"
install -o root -g root -m 0755 "$work/tools-qianmen-import" "$release/tools-qianmen-import"

import_attempted=1
runuser -u tools -- env TOOLS_DB_PATH=/var/lib/tools/data/tools.db TOOLS_FILES_DIR=/srv/tools/storage/files "$release/tools-qianmen-import" -db /var/lib/tools/data/tools.db -files /srv/tools/storage/files -pdf "$work/source.pdf" -publish | tee "$backup/import.json"

systemctl start tools.service
service_stopped=0
systemctl is-active --quiet tools.service
curl -fsS --retry 10 --retry-connrefused --retry-delay 1 --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null

python3 - "$backup/tools.db" <<'PY'
import sqlite3, sys
slug = 'qianmen-108-ju'
keyword = '千门108局'
expected_hash = '7c6f05183fbd42ed330c71bc29774764b2ead8855cfdc0135159ae230806fe84'
before = sqlite3.connect(sys.argv[1])
after = sqlite3.connect('file:/var/lib/tools/data/tools.db?mode=ro', uri=True)
assert after.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
query = 'SELECT slug,title,resource_keyword,status,current_version_id FROM resources'
before_rows = {row[0]: row[1:] for row in before.execute(query)}
after_rows = {row[0]: row[1:] for row in after.execute(query)}
assert len(before_rows) == 25 and len(after_rows) == 26
assert set(after_rows) - set(before_rows) == {slug}
for old_slug in before_rows:
    assert after_rows[old_slug] == before_rows[old_slug], old_slug
row = after.execute('''SELECT r.id,r.resource_keyword,r.status,r.resource_type,v.id,v.version_label
    FROM resources r JOIN resource_versions v ON v.id=r.current_version_id WHERE r.slug=?''', (slug,)).fetchone()
assert row and row[1:4] == (keyword, 'published', 'book') and row[5] == '2026.12.05', row
resource_id, version_id = row[0], row[4]
assert after.execute("SELECT COUNT(*) FROM resource_categories rc JOIN categories c ON c.id=rc.category_id WHERE rc.resource_id=? AND c.slug='life-skills'", (resource_id,)).fetchone()[0] == 1
files = {entry[0]: (entry[1], entry[2]) for entry in after.execute('''SELECT f.format,f.sha256,f.size_bytes
    FROM resource_files f JOIN resource_deliveries d ON d.id=f.delivery_id
    WHERE d.version_id=? AND f.status='active' AND d.status='active' ''', (version_id,))}
assert files == {'pdf': (expected_hash, 16141015)}, files
route = after.execute("SELECT slug FROM resources WHERE resource_keyword=? COLLATE NOCASE AND status='published' AND download_policy!='paused'", (keyword,)).fetchall()
assert route == [(slug,)], route
before.close()
after.close()
print('QIANMEN_DATABASE_26_RESOURCES_AND_PDF_OK')
PY

curl -fsS --retry 5 --retry-delay 1 --max-time 20 "https://tools.jackssybin.cn/resources/$slug/" | grep -Fq "$title"
download=$(curl -fsS --max-time 20 "https://tools.jackssybin.cn/download/$slug/")
printf '%s' "$download" | grep -Fq "$keyword"
test "$(printf '%s' "$download" | grep -o 'data-kind="file"' | wc -l)" -eq 1
curl -fsS --max-time 20 "https://tools.jackssybin.cn/assets/qianmen-108-ju-cover.svg" | cmp -s - "$work/cover.svg"
curl -fsS --max-time 20 https://tools.jackssybin.cn/search-index.json | grep -Fq "/resources/$slug/"
curl -fsS --max-time 20 https://tools.jackssybin.cn/ | grep -Fq '查看全部 26 份资料'
curl -fsS --max-time 20 https://tools.jackssybin.cn/resources/ | grep -Fq "$slug"
curl -fsS --max-time 20 https://tools.jackssybin.cn/topics/cs-programming-roadmap/ >/dev/null
curl -fsS --max-time 20 https://tools.jackssybin.cn/life/ >/dev/null
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/
systemctl is-active --quiet nginx
systemctl is-active --quiet tools.service
check_hermes
test "$nginx_before" = "$(sha256sum /etc/nginx/conf.d/tools.jackssybin.conf | awk '{print $1}')"

curl -fsS --max-time 20 https://tools.jackssybin.cn/sitemap.xml -o "$backup/sitemap.after.xml"
python3 - "$backup/sitemap.before.xml" "$backup/sitemap.after.xml" "$slug" <<'PY'
import sys
import xml.etree.ElementTree as ET
namespace = {'s': 'http://www.sitemaps.org/schemas/sitemap/0.9'}
def urls(path):
    root = ET.parse(path).getroot()
    return {node.find('s:loc', namespace).text for node in root.findall('s:url', namespace)}
before = urls(sys.argv[1])
after = urls(sys.argv[2])
slug = sys.argv[3]
expected = f'https://tools.jackssybin.cn/resources/{slug}/'
assert len(after) == len(before) + 1, (len(before), len(after))
assert expected in after and expected not in before
print(f'QIANMEN_SITEMAP_{len(after)}_URLS_OK')
PY

sha256sum /opt/tools/tools-server /var/lib/tools/data/tools.db /etc/nginx/conf.d/tools.jackssybin.conf > "$backup/SHA256SUMS.after"
rm -rf -- "$work" "$release"
rm -f -- "$package"
success=1
echo "QIANMEN_PUBLISH_OK resources=26 backup=$backup database=$backup_db"
