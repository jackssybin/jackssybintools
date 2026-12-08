# 03:22 窗口执行清单

> 目标窗口：**2026-12-09 03:22 CST**（nginx 段）
> 配套 Go 段：**03:46 之后**
> 本文档是执行时的逐条对照表，不是方案说明。

---

## 一、窗口时间的修正（重要）

我此前判断「03:20–03:45 整段不能动」是**错的**，实际查证如下：

| 任务 | 配置 | 实证耗时 | 真实占用 |
| --- | --- | --- | --- |
| `tools-backup.timer` | `OnCalendar 03:20:00` + `RandomizedDelaySec=300` | **1 秒**（03-23-31 开始并结束） | 03:20:00–03:25:01 之间某一秒 |
| `tools-cleanup.timer` | `OnCalendar 03:40:00` + `RandomizedDelaySec=300` | **1 秒**（03-41-26 开始并结束） | 03:40:00–03:45:01 之间某一秒 |

结论：

- **nginx `reload` 完全不碰 SQLite**，所以 03:22 落不落在备份窗口内都无所谓。
- 真正需要避开的是 `systemctl restart tools.service`（会中断 `VACUUM INTO`）。
- Go 段安排在 **03:46 之后**是安全的，因为清理任务最晚 03:45:01 结束。

`apply-go.sh` 内置检测：若在 03:20–03:46 之间执行会直接拒绝。

---

## 二、执行前最后确认（03:15 左右做）

```bash
# 1. 暂存文件完好
ls -l /tmp/perf-20261209/

# 2. 基线未漂移（关键）
md5sum -c /tmp/perf-20261209/baseline.md5
# 期望 5 个 OK

# 3. 服务健康
systemctl is-active nginx tools.service
curl -sS -o /dev/null -w '%{http_code}\n' --resolve tools.jackssybin.cn:443:127.0.0.1 https://tools.jackssybin.cn/

# 4. 8090 空闲
ss -lntp | grep 8090 || echo FREE
```

若第 2 步不是全 OK，**停止**，重新生成 staging。

---

## 三、03:22 执行 nginx 段

```bash
cd /tmp/perf-20261209

# 先 dry-run（已验证可用，此处再跑一次以防万一）
bash apply-nginx.sh --dry-run

# 正式执行
bash apply-nginx.sh
```

脚本自带 7 个阶段，任一失败自动回滚：

| 阶段 | 内容 | 失败动作 |
| --- | --- | --- |
| 0 | 基线校验 + 8090 端口检查 + 乱码检查 | 中止（不写任何文件） |
| 1 | 生成 3 张证书链 | 中止 |
| 2 | 备份 5 个配置文件 + `nginx -T` 快照 | — |
| 3 | 原子替换（同目录临时文件 + `mv`） | — |
| 4 | `nginx -t` | **回滚** |
| 5 | `nginx -s reload` | **回滚** |
| 6 | 11 项 URL 验收 | **回滚** |
| 7 | 缓存头 / 缓存命中 / 证书链实测 | **回滚** |

---

## 四、03:22 变动内容速查

| 文件 | 改动 | 效果 |
| --- | --- | --- |
| `nginx.conf` | `worker_rlimit_nofile 65535` | worker fd 1024 → 65535 |
| `nginx.conf` | `limit_conn_zone perip` | 单 IP 连接上限 |
| `nginx.conf` | `127.0.0.1:8090` stub_status | 可量化观测 |
| `tools.jackssybin.conf` | 静态资源 `expires 7d` | 回源 -90% |
| `tools.jackssybin.conf` | `\.json$` 1h 缓存 | search-index 提速 |
| `tools.jackssybin.conf` | `upstream tools_backend` + `keepalive 64` | 消除 TIME_WAIT |
| `tools.jackssybin.conf` | `/api/` `/auth/` `/admin/` `/protected/` `/hermes/` 改 `^~` | 防 anti-scan 误截 |
| `pic.jackssybin.cn.conf` | `upstream handraw_backend` + `keepalive 32` | 同上 |
| `pic.jackssybin.cn.conf` | 新增 `location ^~ /api/` | 与静态缓存分离 |
| `pic-cache.conf` | `proxy_ignore_headers` | **缓存首次真正生效** |
| `anti-scan.conf` | 扩展 backup/config/dotfile 规则 | 拦截 36/36，误伤 0/3699 |

---

## 五、03:46 之后执行 Go 段

```bash
cd /tmp/perf-20261209
EXPECT_SHA=83a16112e34052be8729814cf255b5e2d4c96e6343f5d8b16934e4cb315005f3 \
  bash apply-go.sh
```

| 改动 | 依据 |
| --- | --- |
| 健康探针日志降 Debug | journald 全是 `/api/health/ready` |
| `synchronous(NORMAL)` | fsync 实测 2.13 ms/次且串行 |
| `cache_size(-8000)` | 默认约 2 MiB，库 11 MiB |
| `mmap_size(256MiB)` | 减少 read() |
| `temp_store(MEMORY)` | 报表临时表 |
| `MaxHeaderBytes 16 KiB` | 原 1 MiB |

脚本会：备份旧二进制 → `VACUUM INTO` 快照 → 原子替换 → `restart` → 20 秒内就绪检查 → 4 项 URL 验收 → 回滚保护。当前 SQLite 快照失败时会跳过（无 sqlite3），由每日 `tools-backup.timer` 保底。

---

## 六、验收数字对照

### 改前基线（2026-12-08 16:19 采集）

| 指标 | 值 |
| --- | --- |
| tools 404 占比（排除我自己压测时段） | **81.8%**（1588/1942） |
| 扫描高发时段 | 00 时 98%、03 时 98%、05 时 95% |
| jackssybin rps / p50 / p95 | 583 / 23.0 / 33.5 ms |
| tools rps / p50 / p95 | 607 / 22.0 / 31.8 ms |
| pic rps / p50 / p95 | 528 / 26.0 / 36.8 ms |
| 冷连接 TLS 握手 | 27–29 ms |

> 注：12/13/16 三个小时的日志被我自己的压测污染（13 时 9960 条 200），已从基线中排除。

### 改后期望

| 指标 | 期望 |
| --- | --- |
| tools 404 占比 | 从 81.8% 降到 <10% |
| tools 静态资源 | `Cache-Control: max-age=604800` |
| pic `/app.js` 二次请求 | `X-Cache-Status: HIT` |
| 证书链 | 3 张 |
| worker fd | 65535 |
| `synchronous` | 1（NORMAL） |
| 探针日志 | 不再出现 `api/health` INFO |

---

## 七、回滚

```bash
# nginx
BK=/root/perf-deploy-backups/<执行时间戳>
cp -a $BK/nginx.conf              /etc/nginx/nginx.conf
cp -a $BK/tools.jackssybin.conf   /etc/nginx/conf.d/tools.jackssybin.conf
cp -a $BK/pic.jackssybin.cn.conf  /etc/nginx/sites-available/pic.jackssybin.cn.conf
cp -a $BK/pic-cache.conf          /etc/nginx/snippets/pic-cache.conf
cp -a $BK/anti-scan.conf          /etc/nginx/snippets/anti-scan.conf
nginx -t && nginx -s reload

# Go
cp -a /root/perf-deploy-backups/<时间戳>-go/tools-server /opt/tools/tools-server
chown tools:tools /opt/tools/tools-server
systemctl restart tools.service
```

备份文件里的证书路径仍指向 `/etc/letsencrypt/live/*/fullchain.pem`（4 张原始链），还原后自动回到原状态，无需额外处理。

**回滚已实测有效**：dry-run 演练后 5 个文件与基线 `md5sum -c` 全 OK，无残留临时文件。

---

## 八、已知风险与对策

| 风险 | 对策 |
| --- | --- |
| certbot 21:02 续期后链变回 4 张 | deploy hook `10-trim-chain.sh` 已安装，续期后自动裁回 3 张 |
| `anti-scan-guard.py` 覆盖 tools 配置 | staging 已含 include，guard 判定「已存在」→ no-op（已验证） |
| `nginx-guard.py` 覆盖主站 | 本批次不碰主站 vhost，不受影响 |
| 缓存头未生效却报成功 | 脚本第 7 阶段实测 `Cache-Control`，无 `max-age` 则回滚 |
| 8090 被占用 | 阶段 0 预检，占用则中止 |
| staging 与线上漂移 | 阶段 0 `md5sum -c baseline.md5`，不一致则中止 |

---

## 九、我已完成的排练记录

| 时间 | 动作 | 结果 |
| --- | --- | --- |
| 13:13 | 首次 dry-run | 5 文件全部还原，与备份逐字节一致 |
| 13:19 | dry-run（含原子写改造） | 同上，无残留临时文件 |
| 16:16 | 用当前线上真实配置 + staging 覆盖跑 `nginx -t` | 通过（需预建 cache 目录，已记录） |
| 16:17 | 独立跑 `10-trim-chain.sh` | 3 站均生成 3 张链，校验通过，幂等 |
| 16:19 | 完整 dry-run（含新增基线检测） | 基线校验通过、8090 空闲、全流程通过、线上未变 |
| 16:20 | stub_status 独立沙箱验证 | 正常输出；外部 IP 访问返回 000（被 deny） |

---

*执行时请按本文档逐条对照，不要凭记忆操作。*
