#!/usr/bin/env bash
set -euo pipefail

section() {
  printf '\n== %s ==\n' "$1"
}

section "UTC time"
date -u

section "Operating system"
uname -a
if [[ -r /etc/os-release ]]; then
  cat /etc/os-release
fi

section "Nginx"
if command -v nginx >/dev/null 2>&1; then
  nginx -v
  systemctl is-active nginx || true
else
  echo "nginx command not found"
fi

section "systemd"
if command -v systemctl >/dev/null 2>&1; then
  systemctl --version | head -n 1
else
  echo "systemctl command not found"
fi

section "Memory"
free -m
if [[ -r /proc/meminfo ]]; then
  awk '/MemAvailable/ { if ($2 < 262144) print "WARNING: MemAvailable is below 256 MiB"; else print "MemAvailable exceeds 256 MiB" }' /proc/meminfo
fi

section "Disk space and inodes"
df -hT
df -i

section "File descriptor limit"
ulimit -n

if [[ $# -eq 1 ]]; then
  section "Existing static site response"
  curl -L -sS -o /dev/null --max-time 15 -w 'url=%{url_effective} status=%{http_code} total=%{time_total}s\n' "$1"
fi

section "Completed"
echo "Read-only checks completed. Review capacity and backups before deployment."
