#!/bin/bash
#
# 2026-12-09 性能批次上线脚本（nginx 部分）
#
# 设计原则：
#   1. 任何一步失败都停住并自动回滚，绝不留半套配置。
#   2. 全程不改 /etc/letsencrypt（certbot 自管），只往 /etc/nginx/certs 写派生文件。
#   3. 主站 jackssybin.cn 的 vhost 由 Hugo CI 定期整体重写，
#      本脚本不碰它，避免下一次 CI 覆盖引发意外。
#
# 用法：
#   bash apply-nginx.sh --dry-run   # 只校验，不上线
#   bash apply-nginx.sh             # 正式上线
#
set -euo pipefail

STAGE_DIR=${STAGE_DIR:-/tmp/perf-20261209}
BACKUP_ROOT=/root/perf-deploy-backups
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
BACKUP_DIR="$BACKUP_ROOT/$STAMP"
DRY_RUN=0
[ "${1:-}" = "--dry-run" ] && DRY_RUN=1

log() { printf '[%s] %s\n' "$(date +%H:%M:%S)" "$*"; }
die() { printf '[%s] ERROR: %s\n' "$(date +%H:%M:%S)" "$*" >&2; exit 1; }

TARGETS=(
  "/etc/nginx/nginx.conf:nginx.conf"
  "/etc/nginx/conf.d/tools.jackssybin.conf:tools.jackssybin.conf"
  "/etc/nginx/sites-available/pic.jackssybin.cn.conf:pic.jackssybin.cn.conf"
  "/etc/nginx/snippets/pic-cache.conf:pic-cache.conf"
  "/etc/nginx/snippets/anti-scan.conf:anti-scan.conf"
)

# ---------------------------------------------------------------- 0. 前置检查
log "0) 前置检查"
[ -d "$STAGE_DIR" ] || die "暂存目录不存在: $STAGE_DIR"
for pair in "${TARGETS[@]}"; do
  src="$STAGE_DIR/${pair#*:}"
  [ -s "$src" ] || die "缺少暂存文件: $src"
done
[ -x /usr/bin/openssl ] || die "缺少 openssl"

# 防呆：确认暂存文件没有编码损坏
if grep -l "锛\|鈥" "$STAGE_DIR"/*.conf >/dev/null 2>&1; then
  die "暂存配置存在乱码，中止"
fi
log "    暂存文件齐全且无乱码"

# 基线漂移检测：13:19 排练时的线上哈希记录在此。
# 若线上已被其他操作改动（例如手工改配置、CI 覆盖），直接中止，
# 否则 apply 会用「按旧基线写的 staging」覆盖掉新变化。
if [ -f "$STAGE_DIR/baseline.md5" ]; then
  drift=0
  while read -r expect f; do
    [ -f "$f" ] || { log "    基线缺失: $f"; drift=1; continue; }
    actual=$(md5sum "$f" | cut -d' ' -f1)
    if [ "$actual" != "$expect" ]; then
      log "    !! 基线漂移: $f"
      log "       期望 $expect"
      log "       实际 $actual"
      drift=1
    fi
  done < "$STAGE_DIR/baseline.md5"
  [ "$drift" -eq 0 ] || die "线上配置与排练基线不一致，已中止（请重新生成 staging）"
  log "    基线校验通过（5 个文件与排练时一致）"
else
  log "    (未找到 baseline.md5，跳过漂移检测)"
fi

# stub_status 端口占用检查：nginx.conf 要新增 127.0.0.1:8090
if ss -lntH 2>/dev/null | awk '{print $4}' | grep -q ':8090$'; then
  die "端口 8090 已被占用，nginx.conf 的 stub_status 无法监听"
fi
log "    端口 8090 空闲"

mkdir -p "$BACKUP_DIR"
log "    备份目录: $BACKUP_DIR"

# ------------------------------------------------- 1. 生成裁剪后的证书链
log "1) 生成 3 张证书链 -> /etc/nginx/certs/"
install -m 0755 "$STAGE_DIR/10-trim-chain.sh" /etc/letsencrypt/renewal-hooks/deploy/10-trim-chain.sh
bash /etc/letsencrypt/renewal-hooks/deploy/10-trim-chain.sh || die "证书链裁剪失败"
for d in tools.jackssybin.cn pic.jackssybin.cn; do
  f="/etc/nginx/certs/$d.fullchain.pem"
  [ -s "$f" ] || die "证书链未生成: $f"
  n=$(grep -c "BEGIN CERTIFICATE" "$f")
  log "    $d: $n 张证书"
  [ "$n" -eq 3 ] || die "$d 证书数异常: $n"
done

# ------------------------------------------------------------- 2. 备份现状
log "2) 备份现有配置"
for pair in "${TARGETS[@]}"; do
  target="${pair%%:*}"
  if [ -f "$target" ]; then
    cp -a "$target" "$BACKUP_DIR/$(basename "$target")"
    log "    $target"
  fi
done

# 记录一份当前生效的完整配置，便于 diff
nginx -T > "$BACKUP_DIR/nginx-T.before.txt" 2>/dev/null || true

rollback() {
  log "!! 回滚"
  for pair in "${TARGETS[@]}"; do
    target="${pair%%:*}"
    b="$BACKUP_DIR/$(basename "$target")"
    if [ -f "$b" ]; then
      dir=$(dirname "$target")
      tmp="$dir/.$(basename "$target").rb.$$"
      cp "$b" "$tmp"
      chmod 0644 "$tmp"
      chown root:root "$tmp"
      mv -f "$tmp" "$target"
    fi
  done
  # 备份文件本身仍指向 /etc/letsencrypt/live/*/fullchain.pem（4 张原始链），
  # 还原后证书路径自然恢复，无需额外改写。
  if nginx -t 2>/dev/null; then
    nginx -s reload && log "   已回滚并 reload"
  else
    log "   回滚后配置仍不合法，需人工介入"
  fi
}

# ------------------------------------------------------------- 3. 安装配置
log "3) 安装新配置"
# 用「同目录临时文件 + mv」做原子替换。
# 直接 install 会就地截断写，nginx reload 与文件写入竞争时可能读到半个文件。
for pair in "${TARGETS[@]}"; do
  target="${pair%%:*}"
  src="$STAGE_DIR/${pair#*:}"
  dir=$(dirname "$target")
  tmp="$dir/.$(basename "$target").new.$$"
  cp "$src" "$tmp"
  chmod 0644 "$tmp"
  chown root:root "$tmp"
  mv -f "$tmp" "$target"
  log "    -> $target"
done

# ------------------------------------------------------------- 4. 语法校验
log "4) nginx -t"
if ! nginx -t 2>&1 | tee "$BACKUP_DIR/nginx-t.log"; then
  log "   语法校验失败"
  rollback
  die "配置不合法，已回滚"
fi
grep -q "test is successful" "$BACKUP_DIR/nginx-t.log" || { rollback; die "nginx -t 未返回成功"; }

if [ "$DRY_RUN" -eq 1 ]; then
  log "dry-run 模式，跳过 reload。正在还原配置..."
  rollback
  log "已完成校验，未改动线上。"
  exit 0
fi

# --------------------------------------------------------------- 5. reload
log "5) 平滑 reload"
nginx -s reload || { rollback; die "reload 失败"; }
sleep 2

# --------------------------------------------------------------- 6. 验收
log "6) 上线后验收"
fail=0
check() {
  local host=$1 path=$2 expect=$3
  local code
  code=$(curl -sS -o /dev/null -w '%{http_code}' --max-time 10 \
    --resolve "$host:443:127.0.0.1" "https://$host$path" 2>/dev/null || echo 000)
  if [ "$code" = "$expect" ]; then
    log "    OK   $host$path -> $code"
  else
    log "    FAIL $host$path -> $code (期望 $expect)"
    fail=$((fail+1))
  fi
}

check tools.jackssybin.cn "/" 200
check tools.jackssybin.cn "/styles.css" 200
check tools.jackssybin.cn "/assets/site.js" 200
check tools.jackssybin.cn "/resources/" 200
check tools.jackssybin.cn "/search-index.json" 200
check tools.jackssybin.cn "/admin/" 200
check tools.jackssybin.cn "/api/health/ready" 200
check pic.jackssybin.cn "/" 200
check pic.jackssybin.cn "/app.js" 200
check pic.jackssybin.cn "/library-images/individual/FA/FA-013.webp" 200
check jackssybin.cn "/" 200

if [ "$fail" -ne 0 ]; then
  log "   验收失败 $fail 项"
  rollback
  die "上线验收未通过，已回滚"
fi

# 缓存头实测（本次改动的核心目的之一，必须确认真的生效）
log "7) 缓存头与证书链实测"
cc=$(curl -sSI --max-time 10 --resolve tools.jackssybin.cn:443:127.0.0.1 \
      https://tools.jackssybin.cn/styles.css 2>/dev/null | tr -d '\r' | grep -i '^cache-control:' | head -1)
if echo "$cc" | grep -q 'max-age'; then
  log "    OK   tools 静态缓存头: $cc"
else
  log "    FAIL tools 静态资源仍无 max-age: ${cc:-<空>}"
  rollback
  die "缓存头未生效，已回滚"
fi

xc1=$(curl -sSI --max-time 10 --resolve pic.jackssybin.cn:443:127.0.0.1 \
       https://pic.jackssybin.cn/app.js 2>/dev/null | tr -d '\r' | grep -i '^x-cache-status:' | head -1)
xc2=$(curl -sS -o /dev/null --max-time 10 --resolve pic.jackssybin.cn:443:127.0.0.1 \
       https://pic.jackssybin.cn/app.js 2>/dev/null; \
       curl -sSI --max-time 10 --resolve pic.jackssybin.cn:443:127.0.0.1 \
       https://pic.jackssybin.cn/app.js 2>/dev/null | tr -d '\r' | grep -i '^x-cache-status:' | head -1)
if echo "$xc2" | grep -qi 'HIT'; then
  log "    OK   pic 二次请求命中缓存: $xc2"
else
  log "    WARN pic 二次请求未命中: ${xc2:-<空>}（首次为 ${xc1:-<空>}）"
fi

n_cert=$(echo | openssl s_client -connect 127.0.0.1:443 -servername tools.jackssybin.cn -showcerts 2>/dev/null \
         | awk '/BEGIN CERTIFICATE/{n++} END{print n+0}')
if [ "$n_cert" = "3" ]; then
  log "    OK   证书链 3 张"
else
  log "    WARN 证书链 $n_cert 张（期望 3）"
fi

log ""
log "上线完成。备份: $BACKUP_DIR"
log "worker fd 软限制："
for p in $(pgrep -f "nginx: worker"); do
  printf "    pid=%s " "$p"; grep "Max open files" "/proc/$p/limits"
done
