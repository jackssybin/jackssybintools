#!/usr/bin/env bash
set -euo pipefail

script_slug=""
script_date=""
script_release=""
script_work=""
script_backup=""
script_backup_db=""
script_success=1

verify_public() {
    local slug=$1 keyword=$2 title=$3
    curl -fsS --retry 5 --retry-connrefused --retry-delay 1 --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null
    curl -fsS --max-time 15 "https://tools.jackssybin.cn/topics/$slug/" | grep -Fq "$title"
    curl -fsS --max-time 15 "https://tools.jackssybin.cn/resources/$slug/" | grep -Fq "/topics/$slug/"
    curl -fsS --max-time 15 "https://tools.jackssybin.cn/download/$slug/" | grep -Fq "$keyword"
    test "$(curl -fsS --max-time 15 "https://tools.jackssybin.cn/download/$slug/" | grep -o 'data-kind="file"' | wc -l)" -eq 2
    curl -fsS --max-time 15 https://tools.jackssybin.cn/search-index.json | grep -Fq "/topics/$slug/"
    curl -fsS --max-time 15 https://tools.jackssybin.cn/sitemap.xml | grep -Fq "/topics/$slug/"
}

check_database() {
    export TOPIC_SLUG=$1 TOPIC_TITLE=$2 TOPIC_KEYWORD=$3 TOPIC_VERSION=$4
    export TOPIC_COMMIT=$5 TOPIC_MD_SHA=$6 TOPIC_PDF_SHA=$7
    python3 - <<'PY'
import os
import sqlite3

connection = sqlite3.connect("file:/var/lib/tools/data/tools.db?mode=ro", uri=True)
slug = os.environ["TOPIC_SLUG"]
row = connection.execute("""
    SELECT r.id, r.title, r.resource_keyword, r.status, v.version_label, COALESCE(v.upstream_commit, '')
    FROM resources r
    JOIN resource_versions v ON v.id = r.current_version_id
    WHERE r.slug = ?
""", (slug,)).fetchone()
if row is None:
    assert connection.execute("SELECT COUNT(*) FROM resources WHERE title = ?", (os.environ["TOPIC_TITLE"],)).fetchone()[0] == 0
    assert connection.execute("SELECT COUNT(*) FROM resources WHERE resource_keyword = ? COLLATE NOCASE", (os.environ["TOPIC_KEYWORD"],)).fetchone()[0] == 0
    assert connection.execute("SELECT COUNT(*) FROM wechat_reply_rules WHERE keyword = ? COLLATE NOCASE", (os.environ["TOPIC_KEYWORD"],)).fetchone()[0] == 0
    print("NEW")
else:
    assert row[1:] == (
        os.environ["TOPIC_TITLE"], os.environ["TOPIC_KEYWORD"], "published",
        os.environ["TOPIC_VERSION"], os.environ["TOPIC_COMMIT"],
    ), row
    files = {item[0]: item[1] for item in connection.execute("""
        SELECT f.format, f.sha256 FROM resource_files f
        JOIN resource_deliveries d ON d.id = f.delivery_id
        JOIN resources r ON r.current_version_id = d.version_id
        WHERE r.id = ? AND f.status = 'active' AND d.status = 'active'
    """, (row[0],))}
    assert files == {"md": os.environ["TOPIC_MD_SHA"], "pdf": os.environ["TOPIC_PDF_SHA"]}, files
    route = connection.execute("""
        SELECT slug FROM resources
        WHERE resource_keyword = ? COLLATE NOCASE AND status = 'published' AND download_policy != 'paused'
    """, (os.environ["TOPIC_KEYWORD"],)).fetchone()
    assert route == (slug,), route
    print(f"EXISTING_ID={row[0]}")
connection.close()
PY
}

rollback_current() {
    echo "DAILY_BACKFILL_ROLLBACK_START slug=$script_slug"
    systemctl stop tools.service || true
    if [ -n "$script_backup_db" ] && [ -f "$script_backup_db" ]; then
        install -o tools -g tools -m 0600 "$script_backup_db" /var/lib/tools/data/tools.db
        rm -f /var/lib/tools/data/tools.db-wal /var/lib/tools/data/tools.db-shm
    fi
    if [ -n "$script_backup" ] && [ -f "$script_backup/tools-topic-import" ]; then
        install -o root -g root -m 0755 "$script_backup/tools-topic-import" /opt/tools/tools-topic-import
    fi
    if [ -n "$script_backup" ] && [ -f "$script_backup/topic.css" ]; then
        install -o root -g root -m 0644 "$script_backup/topic.css" /opt/tools/web/static/assets/topic.css
    fi
    if [ -n "$script_slug" ]; then
        rm -rf -- "/opt/tools/web/static/topics/$script_slug"
        rm -f -- "/opt/tools/web/static/assets/topics/$script_slug-cover.svg"
    fi
    if [ -n "$script_release" ]; then
        rm -rf -- "$script_release"
    fi
    systemctl start tools.service || true
    echo "DAILY_BACKFILL_ROLLBACK_FINISHED slug=$script_slug"
}

deploy_one() {
    local date=$1 slug=$2 keyword=$3 title=$4 commit=$5 md_sha=$6 pdf_sha=$7 package_sha=$8
    local version=${date:0:4}.${date:4:2}.${date:6:2}
    local package=/tmp/tools-daily-20261120-$slug.tar.gz
    script_slug=$slug
    script_date=$date
    script_release=/opt/tools/daily/$date-$slug
    script_work=/tmp/tools-daily-backfill-20261120-$slug
    script_backup=/root/tools-deploy-backups/daily-$date-$slug-$(date -u +%Y%m%dT%H%M%SZ)
    script_backup_db=""
    script_success=0

    echo "DAILY_BACKFILL_START date=$date slug=$slug"
    local state
    state=$(check_database "$slug" "$title" "$keyword" "$version" "$commit" "$md_sha" "$pdf_sha")
    echo "$state"
    if [[ "$state" == EXISTING_ID=* ]]; then
        verify_public "$slug" "$keyword" "$title"
        script_success=1
        echo "DAILY_BACKFILL_ALREADY_VERIFIED slug=$slug"
        return
    fi

    printf '%s  %s\n' "$package_sha" "$package" | sha256sum -c -
    test ! -e "$script_work"
    test ! -e "$script_release"
    test ! -e "/opt/tools/web/static/topics/$slug"
    test ! -e "/opt/tools/web/static/assets/topics/$slug-cover.svg"
    install -d -m 0700 "$script_work"
    tar -xzf "$package" -C "$script_work"
    if find "$script_work" -type l -print -quit | grep -q .; then
        echo "symbolic links are not allowed in the release package"
        return 1
    fi
    test -s "$script_work/dist/tools-topic-import"
    test -s "$script_work/content/topics/manifest.json"
    test -s "$script_work/content/topics/$slug/index.md"
    test -s "$script_work/output/pdf/$slug.pdf"
    test -s "$script_work/web/static/topics/$slug/index.html"
    test -s "$script_work/web/static/topics/$slug/search.json"
    test -s "$script_work/web/static/assets/topics/$slug-cover.svg"
    test -s "$script_work/web/static/assets/topic.css"

    install -d -o root -g root -m 0700 "$script_backup"
    cp -a /opt/tools/tools-topic-import "$script_backup/tools-topic-import"
    cp -a /opt/tools/web/static/assets/topic.css "$script_backup/topic.css"
    systemctl stop tools.service
    systemctl start tools-backup.service
    test "$(systemctl show tools-backup.service -p ExecMainStatus --value)" = "0"
    script_backup_db=$(ls -1t /var/lib/tools/backups/tools-*.db | head -n 1)
    test -s "$script_backup_db"

    install -o root -g root -m 0755 "$script_work/dist/tools-topic-import" /opt/tools/tools-topic-import
    install -d -o root -g root -m 0755 /opt/tools/daily "$script_release"
    cp -a "$script_work/content" "$script_work/output" "$script_release/"
    chown -R root:root "$script_release"
    find "$script_release" -type d -exec chmod 0755 {} +
    find "$script_release" -type f -exec chmod 0644 {} +
    cp -a "$script_work/web/static/topics/$slug" /opt/tools/web/static/topics/
    cp -a "$script_work/web/static/assets/topics/$slug-cover.svg" /opt/tools/web/static/assets/topics/
    cp -a "$script_work/web/static/assets/topic.css" /opt/tools/web/static/assets/topic.css
    chown -R root:root "/opt/tools/web/static/topics/$slug" "/opt/tools/web/static/assets/topics/$slug-cover.svg"
    find "/opt/tools/web/static/topics/$slug" -type d -exec chmod 0755 {} +
    find "/opt/tools/web/static/topics/$slug" -type f -exec chmod 0644 {} +
    chmod 0644 "/opt/tools/web/static/assets/topics/$slug-cover.svg" /opt/tools/web/static/assets/topic.css

    runuser -u tools -- env TOOLS_DB_PATH=/var/lib/tools/data/tools.db TOOLS_FILES_DIR=/srv/tools/storage/files /opt/tools/tools-topic-import -manifest "$script_release/content/topics/manifest.json" -pdf-dir "$script_release/output/pdf" -publish
    systemctl start tools.service
    sleep 2
    systemctl is-active --quiet tools.service
    verify_public "$slug" "$keyword" "$title"
    check_database "$slug" "$title" "$keyword" "$version" "$commit" "$md_sha" "$pdf_sha"

    curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/
    curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/resources/
    curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/topics/javascript-algorithms-roadmap/
    curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/download/life/
    curl -fsS -o /dev/null --max-time 15 https://tools.jackssybin.cn/admin/
    curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/
    systemctl is-active --quiet nginx
    systemctl --user is-active --quiet hermes-gateway.service
    script_success=1
    rm -rf -- "$script_work"
    rm -f -- "$package"
    echo "DAILY_BACKFILL_OK slug=$slug backup=$script_backup database=$script_backup_db"
}

trap 'status=$?; if [ "$script_success" -ne 1 ]; then rollback_current; fi; exit "$status"' EXIT

systemctl is-active --quiet nginx
systemctl is-active --quiet tools.service
systemctl --user is-active --quiet hermes-gateway.service
curl -fsS --max-time 15 https://tools.jackssybin.cn/api/health/ready >/dev/null
curl -fsS -o /dev/null --max-time 15 https://jackssybin.cn/

deploy_one 20261106 system-design-roadmap '系统设计' '系统设计入门：从单体到可扩展架构' ae9bbd7b02d90b9866215de185217d33f39ab733 6540c93363937c73582ca0b9bbb15c7fdd20fd7504e969c2931370326cc672e1 88d03864774658fda57bbcd187cbd2c90a5ee0184db3bb2eea9853535cd537a8 d61178b97729b7d47b6c1caebada31d7aed058926b53ca3e90e46bce72478d7f
deploy_one 20261107 coding-interview-roadmap '面试计划' '编程面试计算机基础：8 周学习计划' 2399df2f688ba9fafe11c399cc067d7270921bb1 56fa322b5dd8574ee60e03667efd4267a2d7f77a64403187dfe0e439f5e92c65 1d6e08201f571b8d5a3c895869a5a0388b199088e2ab03f02459dfa66edff724 c7260bf555fcf714505cdaeade4137a6f97206bce0ea0bd26c761220fa3f1551
deploy_one 20261108 tech-interview-handbook '求职手册' '技术求职执行手册：简历到 Offer' e1d28e8886c0b6ff3e50da991ce0e895134ddc59 452c8e227cb94ad16d454a0f2f2ec0838a1852d7ce5c59e70fbc4ab65ba97d37 2ba697ebbd2a799c0f9b9dbd3b00f23efb18a9178421bb2cdb66ee6a64097e5f b45cabf7666c98e0c916778634e19a4e0b497d2353c1527c2edffb85480049e4
deploy_one 20261109 d2l-learning-roadmap '深度学习' '动手学深度学习：先修知识与学习导航' e6b18ccea71451a55fcd861d7b96fddf2587b09a 5a0eacbd9add2892f4133c84803739c550191881b161987ffd5f1dc34c84a7a4 9b22539d5bedc006e8d864cc26cd0f1e69f1454042fc34f669b3c2613c8d9d02 c307a2f14cb3bb7e145fb963584174001684e76464d6fa373773c68423244a62
deploy_one 20261111 web-dev-beginners-roadmap 'Web入门' 'Web 开发零基础：12 周学习导航' 93b9967af14efd43246c713217dad40d7c27c2f5 bfa022246f4e8e9cac90d861b1b43a57c632c05c01cb6aa15a8312accef7cfb7 bb6eaec701c5b374e38b8e8aafde720d37bdc15c5cd96645193739011dbfa636 efcef03e9a4ab0dda3b7ca4a142445278f20555316f8523bc8fceb587f4ecce2
deploy_one 20261112 data-science-roadmap '数据科学' '数据科学入门：10 周学习路线' 4d2ac427ad6f022e73a75c4f46a28bbb7978ec3f 09336da09bf53a7c00c684edfc06d3e48b3982a8803f6f9419aec774feb01a62 0d973db867f3dfd8c3398df28a8299d91b69829576d2d9a81de0277afab2e13c 1056dcd783b77507eca2248f8fc9aadf325092b71d7cf2a20113cbe9d8605662
deploy_one 20261113 build-your-own-x-guide '动手项目' '从零实现：数据库、Git 与解释器项目导航' 94e4be4102452119008fe47199f3cb915abe0c50 99fb2caf40678bf374b0f7dbb740b35e9dd92bc8f3e5e281c7d3ed9ba587dec3 bd0b3c964df9b112b8ccdb524a1e5d933b841bd986ab0cc4a566374a4752dc6c c487aadbbc2e1a6fdacae341e34dac3a4c7dc6a2397dd6bec9744e13a52d1400
deploy_one 20261114 project-based-learning-guide '项目实战' '项目驱动编程：分语言实战清单' f99ea242247b9b6df9bd277f832fa5a8f1da28e1 42440c8d01eaa99e4073120cdb6e357d7b83ce327cdd165d2560a57cffbcc813 0e8ae2844ec96c3dea7e9424ef523075f02499c7a3c847c5f7c16b69f8c4059d e1729268dfdf1f0616394e7e83116581e69c88656e23ad2ae7ab488332783238
deploy_one 20261115 computer-science-roadmap '计算机自学' '计算机科学自学路线：阶段与先修图' 8f8272b1d378d31494240aa1d667aa6b045c6552 72c0eb2fd94ca47045dbced23b9646c37e86c4b1cf72eb089fa4149ad028d7d6 74da0694ea379b46d1c5e4256ffcdc1ca128adfa57446300b4cb52c1870350f4 eda48defdd09746be4de3a8a81fc4b2045f39d47fccd8097362559dc3e55579a

script_success=1
echo 'DAILY_BACKFILL_ALL_TOPICS_OK count=9'
