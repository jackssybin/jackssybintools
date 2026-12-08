#!/bin/bash
#
# Certbot deploy hook: 把 4 张证书链裁剪为 3 张（叶子 + 两张中间证书）。
#
# 背景（2026-12-09 性能批次体检实测）：
#   现状 fullchain.pem 含 4 张：叶子 -> YE1 -> Root YE -> ISRG Root X2
#   其中第 4 张是「ISRG Root X2 由 ISRG Root X1 交叉签名」，标准部署不需要下发。
#   本机实测校验开销：4 张 31.10 ms / 3 张 27.16 ms / 2 张校验失败。
#   故裁到 3 张，每次冷连接握手省约 4 ms（约 13%）。
#
# 安全设计：
#   1. 只在 openssl verify 通过时才替换已有文件，失败保持原状。
#   2. 输出到 /etc/nginx/certs/，绝不改动 /etc/letsencrypt/archive（certbot 自管）。
#   3. 与同目录 reload-nginx.sh 配合：本脚本名以 10- 开头，先于 reload 执行。
#
set -euo pipefail

CERTDIR=/etc/nginx/certs
CA_BUNDLE=/etc/ssl/certs/ca-certificates.crt
mkdir -p "$CERTDIR"
chmod 755 "$CERTDIR"

for lineage in /etc/letsencrypt/live/*/; do
    [ -d "$lineage" ] || continue
    domain=$(basename "$lineage")
    src="${lineage}fullchain.pem"
    [ -s "$src" ] || continue

    tmp=$(mktemp)
    leaf=$(mktemp)
    trap 'rm -f "$tmp" "$leaf"' RETURN

    # 保留前 3 张证书
    awk '/BEGIN CERTIFICATE/{n++} n>=1 && n<=3' "$src" > "$tmp"
    # 单独取出叶子证书，供 verify 使用
    awk '/BEGIN CERTIFICATE/{n++} n==1' "$src" > "$leaf"

    count=$(grep -c "BEGIN CERTIFICATE" "$tmp" || true)
    if [ "$count" -lt 2 ]; then
        echo "[trim-chain] $domain 裁剪后仅 $count 张，跳过（保留原状）"
        continue
    fi

    if ! openssl verify -CAfile "$CA_BUNDLE" -untrusted "$tmp" "$leaf" >/dev/null 2>&1; then
        echo "[trim-chain] $domain 裁剪后校验失败，保留原链" >&2
        continue
    fi

    dest="$CERTDIR/$domain.fullchain.pem"
    if [ -s "$dest" ] && cmp -s "$tmp" "$dest"; then
        echo "[trim-chain] $domain 无变化"
        continue
    fi

    install -m 0644 "$tmp" "$dest.tmp"
    mv -f "$dest.tmp" "$dest"
    echo "[trim-chain] $domain -> $dest ($count 张证书，校验通过)"
done
