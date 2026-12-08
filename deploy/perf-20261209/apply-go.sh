#!/bin/bash
#
# 2026-12-09 性能批次上线脚本（Go 服务部分）
#
# 与 nginx 部分分开执行的原因：
#   03:20 的 tools-backup.timer 会跑 `VACUUM INTO`，全程持有 SQLite 写锁；
#   03:44 的 tools-cleanup.timer 同样写库。在备份期间重启 tools.service
#   会打断备份并可能留下未完成的事务。本脚本因此要求手动确认「已过 03:46」。
#
# 用法：
#   bash apply-go.sh --dry-run
#   bash apply-go.sh
#
set -euo pipefail

STAGE_DIR=${STAGE_DIR:-/tmp/perf-20261209}
BACKUP_ROOT=/root/perf-deploy-backups
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
BACKUP_DIR="$BACKUP_ROOT/$STAMP-go"
BIN_SRC="$STAGE_DIR/tools-server"
BIN_DST=/opt/tools/tools-server
EXPECT_SHA=${EXPECT_SHA:-}
DRY_RUN=0
[ "${1:-}" = "--dry-run" ] && DRY_RUN=1

log() { printf '[%s] %s\n' "$(date +%H:%M:%S)" "$*"; }
die() { printf '[%s] ERROR: %s\n' "$(date +%H:%M:%S)" "$*" >&2; exit 1; }

# ---------------------------------------------------------------- 0. 前置
log "0) 前置检查"
[ -s "$BIN_SRC" ] || die "缺少二进制: $BIN_SRC"

if [ -n "$EXPECT_SHA" ]; then
  actual=$(sha256sum "$BIN_SRC" | cut -d' ' -f1)
  [ "$actual" = "$EXPECT_SHA" ] || die "SHA256 不符: $actual != $EXPECT_SHA"
  log "    SHA256 校验通过: $actual"
fi

# 备份窗口避让：03:20-03:46 之间不允许重启服务
now_min=$(date +%H%M)
if [ "$now_min" -ge 0320 ] && [ "$now_min" -le 0346 ]; then
  die "当前处于备份/清理窗口（03:20-03:46），重启会打断 SQLite VACUUM 备份。请稍后再执行。"
fi
log "    非备份窗口"

mkdir -p "$BACKUP_DIR"

# ------------------------------------------------------------- 1. 备份
log "1) 备份当前二进制与数据库"
cp -a "$BIN_DST" "$BACKUP_DIR/tools-server"
log "    -> $BACKUP_DIR/tools-server"
# 用 VACUUM INTO 做一致性快照（与生产备份同一手法，只读不锁写）
VAC="$BACKUP_DIR/tools-$(date -u +%Y%m%dT%H%M%SZ).db"
runuser -u tools -- /opt/tools/tools-server-backup 2>/dev/null || \
  sqlite3 /var/lib/tools/data/tools.db "VACUUM INTO '$VAC'" 2>/dev/null || \
  log "    (跳过 DB 快照：无 sqlite3，由 tools-backup.timer 每日保底)"
[ -f "$VAC" ] && log "    -> $VAC ($(du -h "$VAC" | cut -f1))"

rollback() {
  log "!! 回滚二进制"
  cp -a "$BACKUP_DIR/tools-server" "$BIN_DST"
  chown tools:tools "$BIN_DST"
  chmod 0755 "$BIN_DST"
  systemctl restart tools.service || true
  sleep 2
  if systemctl is-active --quiet tools.service; then
    log "   已回滚，服务运行中"
  else
    log "   回滚后服务未起来，需人工介入"
  fi
}

if [ "$DRY_RUN" -eq 1 ]; then
  log "dry-run：不替换二进制。"
  "$BIN_SRC" -version 2>/dev/null || log "    (二进制无 -version 参数，属正常)"
  exit 0
fi

# ------------------------------------------------------------- 2. 替换
log "2) 替换二进制"
tmp="$BIN_DST.new.$$"
cp "$BIN_SRC" "$tmp"
chown tools:tools "$tmp"
chmod 0755 "$tmp"
mv -f "$tmp" "$BIN_DST"
log "    -> $BIN_DST"

# ------------------------------------------------------------- 3. 重启
log "3) 重启 tools.service"
systemctl restart tools.service || { rollback; die "restart 失败"; }

# ------------------------------------------------------------- 4. 验收
log "4) 验收（最多等 20s 就绪）"
ok=0
for i in $(seq 1 20); do
  sleep 1
  if curl -fsS --max-time 3 http://127.0.0.1:8080/api/health/ready >/dev/null 2>&1; then
    ok=1; log "    就绪（${i}s）"; break
  fi
done
[ "$ok" -eq 1 ] || { rollback; die "服务未在 20s 内就绪"; }

fail=0
check() {
  local path=$1 expect=$2
  local code
  code=$(curl -sS -o /dev/null -w '%{http_code}' --max-time 10 \
    --resolve "tools.jackssybin.cn:443:127.0.0.1" "https://tools.jackssybin.cn$path" 2>/dev/null || echo 000)
  [ "$code" = "$expect" ] && log "    OK   $path -> $code" || { log "    FAIL $path -> $code (期望 $expect)"; fail=$((fail+1)); }
}
check "/" 200
check "/api/health/ready" 200
check "/resources/" 200
check "/admin/" 200

# 日志降级验证：探针不应再产生 INFO 行
sleep 1
probe_lines=$(journalctl -u tools.service --since "30 seconds ago" --no-pager 2>/dev/null | grep -c '"path":"/api/health' || true)
log "    探针 INFO 日志行数: $probe_lines （期望 0）"

if [ "$fail" -ne 0 ]; then
  rollback
  die "验收失败 $fail 项，已回滚"
fi

log ""
log "Go 服务上线完成。备份: $BACKUP_DIR"
log "内存占用："
systemctl show tools.service -p MemoryCurrent | sed 's/^/    /'
