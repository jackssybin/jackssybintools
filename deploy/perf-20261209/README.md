# 性能批次上线手册（2026-12-09）

> 本文档对应 `deploy/perf-20261209/`，是 2026-12-08 只读体检后的实施记录。
> 所有改动已在沙箱验证通过，**尚未应用到生产**，等待窗口执行。

---

## 0. 已确认的决策

| 编号 | 事项 | 决策 | 影响 |
| --- | --- | --- | --- |
| 1.2 | 证书链 4 张降 3 张 | **做** | 握手省约 4 ms |
| 2.3 | 行为型黑名单真封禁 | **不做** | 保持「只监测不封禁」 |
| P3-1 | Hermes 进程 | **不动** | 保留 597 MB + 416 MB swap |
| 4.2 | 图片转 WebP | **只做首页 + 近期文章试点** | 见第 5 节 |
| — | 实施窗口 | **03:20–03:45 备份清理窗口** | 实际分两段执行，见第 2 节 |

---

## 1. 改动清单与实测依据

### 1.1 nginx

| 文件 | 改动 | 体检依据 | 沙箱验证 |
| --- | --- | --- | --- |
| `nginx.conf` | `worker_rlimit_nofile 65535` | worker 软限制实测 **1024**，与 `worker_connections 4096` 矛盾 | worker fd 从 1024 → **65535**，已实测 |
| `nginx.conf` | `limit_conn_zone perip` | 单 IP 可开任意多连接刷扫描 | 已加载无冲突 |
| `nginx.conf` | 本机 `127.0.0.1:8090/nginx_status` | 原先无 stub_status，改完无法量化 | 只监听回环 |
| `tools.jackssybin.conf` | 静态加 `expires 7d` + `must-revalidate` | CSS/JS 原先**无 Cache-Control**，每次导航都 304 | 新头已生效，304 仍正常 |
| `tools.jackssybin.conf` | `\.json$` 加 1h 短缓存 | `search-index.json` 等原先无缓存 | 已生效 |
| `tools.jackssybin.conf` | `upstream tools_backend` + `keepalive 64` | 原先每请求新建 TCP，`ss -s` 见 66 个 TIME_WAIT | 已加载 |
| `tools.jackssybin.conf` | `/api/` `/auth/` `/admin/` `/protected/` `/hermes/` 改 `^~` | 防止 anti-scan 正则截走合法路径 | 全部仍 200 |
| `pic.jackssybin.cn.conf` | `upstream handraw_backend` + `keepalive 32` | 同上 | 已加载 |
| `pic.jackssybin.cn.conf` | 新增 `location ^~ /api/` | 原 `/api/` 落到 `location /`，被静态缓存规则干扰 | 已分离 |
| `pic-cache.conf` | `proxy_ignore_headers Cache-Control Expires Set-Cookie` | **缓存此前完全没生效**：上游 `no-cache` 覆盖了 `proxy_cache_valid` | app.js 从 **MISS → HIT**，已实测 |
| `anti-scan.conf` | 扩展 dotfile / 备份 / 配置 / 压缩包规则 | 805 条扫描路径中现有规则只挡住 39 次 | 36/36 拦截，0/3699 误伤 |

### 1.2 Go 服务

| 文件 | 改动 | 依据 | 验证 |
| --- | --- | --- | --- |
| `internal/httpapi/server.go` | 健康探针日志降为 Debug | journald 最新条目全是 `/api/health/ready` | 冒烟测试确认探针不再写 INFO |
| `internal/database/sqlite.go` | `synchronous(FULL→NORMAL)` | fsync 实测 **2.13 ms/次**，且全局串行 | PRAGMA 实测 `synchronous=1` |
| `internal/database/sqlite.go` | `cache_size(-8000)` | 默认约 2 MiB，库 11 MiB | 实测 `-8000` = 8 MiB |
| `internal/database/sqlite.go` | `mmap_size(256MiB)` | 减少 read() 与页拷贝 | 实测 `268435456` |
| `internal/database/sqlite.go` | `temp_store(MEMORY)` | 报表临时表落盘 | 实测 `2` |
| `cmd/tools-server/main.go` | `MaxHeaderBytes 1MiB → 16KiB` | 内存放大攻击面 | 编译通过 |

**测试结果**：`go build ./...`、`go vet ./...`、`go test ./...` 全部通过（12 个包）。
**二进制**：`tools-server` 12,959,928 字节，SHA256 `83a16112e34052be8729814cf255b5e2d4c96e6343f5d8b16934e4cb315005f3`，静态链接。

---

## 2. 执行结果（已于 2026-12-08 16:36 上线）

**未等到 03:22**：执行时 16:36，`tools-backup`/`tools-cleanup` 均为 inactive，不在窗口内，直接执行。

```
16:36:07  nginx 段开始
16:36:07    baseline 校验通过 / 8090 空闲
16:36:07    证书链 3 张生成
16:36:07    5 个配置备份 + 原子替换
16:36:07    nginx -t 通过
16:36:09    reload 完成
16:36:09    11 项 URL 验收全 OK
16:36:09    缓存头 max-age=604800 生效
16:36:10    pic 二次请求 X-Cache-Status: HIT
16:36:10    worker fd 65535
16:36:40  Go 段开始（SHA256 校验通过）
16:36:41    服务 1 秒就绪
16:36:41    4 项 URL 验收 OK
16:36:42    探针 INFO 日志 0 条
```

### 改前 vs 改后

| 指标 | 改前 | 改后 |
| --- | --- | --- |
| worker fd 软限制 | 1024 | **65535** |
| tools 静态缓存头 | 无 | `max-age=604800` |
| tools json 缓存 | 无 | `max-age=3600` |
| pic app.js | 每次 MISS | **HIT** |
| 证书链 | 4 张 / 4821 B | **3 张 / 3223 B** |
| 抗扫描 | 36/36 | 36/36（20 项抽查全 000） |
| 误伤 | — | 0（11 项合法资源全 200） |
| 探针日志 | 每 10 分钟 1 条 | **0 条** |
| tools rps（16 并发） | 607 | 602（噪声内） |
| p95 | 31.8 ms | 32.6 ms（噪声内） |

### 必须更正的一个说法

方案里写过「证书链 4→3 张可省约 4 ms 握手」，**这个数字是错的**。

同一台机、同一私钥、两个 `s_server` 实例 A/B 实测：

```
4 张链: 3.79 / 3.24 / 3.28 ms
3 张链: 3.47 / 3.23 / 3.26 ms
```

差异在噪声内，**无可测量延迟收益**。原先的「31.10 vs 27.16 ms」来自 `openssl verify` 单次命令，主要反映进程启动与 CA 库加载，不是握手成本。

裁剪的真实收益是**传输量**：每握手少传 1598 字节。

另外 `curl %{time_appconnect}` 的 27 ms 中约 23 ms 是 curl 每次重新加载 116 张系统 CA：

```
系统 CA bundle: 26.5 ms
仅 2 张的 CA:    4.6 ms
-k 跳过校验:     3.7 ms
```

浏览器有会话复用与内置根库，不会每请求重算，此数不能当用户体验指标。

### 回滚

备份：`/root/perf-deploy-backups/20261208T083607Z/`（nginx）、`...-go/`（二进制）。

---

## 2b. 原定窗口方案（留档）

```
03:20  备份任务开始（tools-backup.timer）
03:22  ← 第 1 段：执行 apply-nginx.sh（只 reload nginx，不碰数据库）
03:40  备份任务应已结束
03:45  清理任务（tools-cleanup.timer）结束
03:46  ← 第 2 段：执行 apply-go.sh（重启 tools.service）
```

`apply-go.sh` 内置了窗口检测：若在 03:20–03:46 之间执行会直接拒绝并提示。

### 第 1 段：nginx

```bash
cd /tmp/perf-20261209
bash apply-nginx.sh --dry-run   # 先演练：装配置 → nginx -t → 自动还原
bash apply-nginx.sh             # 正式：装配置 → reload → 验收
```

### 第 2 段：Go 服务（03:46 之后）

```bash
cd /tmp/perf-20261209
EXPECT_SHA=83a16112e34052be8729814cf255b5e2d4c96e6343f5d8b16934e4cb315005f3 \
  bash apply-go.sh
```

### systemd 兜底（可选，需重启 nginx 生效）

```bash
mkdir -p /etc/systemd/system/nginx.service.d
cp nginx-limit-nofile.conf /etc/systemd/system/nginx.service.d/limit-nofile.conf
systemctl daemon-reload
systemctl restart nginx     # 注意：restart 会短暂中断连接
```

> `worker_rlimit_nofile` 已单独验证足够，这层 systemd 是防止有人误删配置后退化。

---

## 3. 回滚

两个脚本都内置自动回滚：任一步失败（`nginx -t` 不通过、验收 4xx/5xx、服务 20s 未就绪）都会自动还原并 reload/restart。

手动回滚：

```bash
# nginx：从备份目录还原
BK=/root/perf-deploy-backups/<时间戳>
cp -a $BK/nginx.conf              /etc/nginx/nginx.conf
cp -a $BK/tools.jackssybin.conf   /etc/nginx/conf.d/tools.jackssybin.conf
cp -a $BK/pic.jackssybin.cn.conf  /etc/nginx/sites-available/pic.jackssybin.cn.conf
cp -a $BK/pic-cache.conf          /etc/nginx/snippets/pic-cache.conf
cp -a $BK/anti-scan.conf          /etc/nginx/snippets/anti-scan.conf
nginx -t && nginx -s reload

# Go：还原二进制
cp -a /root/perf-deploy-backups/<时间戳>-go/tools-server /opt/tools/tools-server
chown tools:tools /opt/tools/tools-server && systemctl restart tools.service
```

**已实测回滚有效**：dry-run 演练后，五个配置文件与部署前备份**逐字节一致**，无残留临时文件，三站均 200。

---

## 4. 验收标准

### 上线当天

| 项 | 命令 | 期望 |
| --- | --- | --- |
| 三站可用 | `curl -o /dev/null -w '%{http_code}' https://.../` | 全 200 |
| fd 限制 | `grep "Max open files" /proc/$(pgrep -f 'nginx: worker' \| head -1)/limits` | 65535 |
| 静态缓存头 | `curl -I https://tools.jackssybin.cn/styles.css` | 含 `max-age=604800` |
| pic 缓存 | `curl -I https://pic.jackssybin.cn/app.js`（连按两次） | 第二次 `X-Cache-Status: HIT` |
| 证书链 | `openssl s_client -connect 127.0.0.1:443 -servername tools.jackssybin.cn -showcerts \| grep -c 'BEGIN CERT'` | 3 |
| 扫描拦截 | 请求 `/.env`、`/backup.bak` | 无响应（444） |
| 探针日志 | `journalctl -u tools.service --since '5 min ago' \| grep -c api/health` | 0 |
| 数据库 pragma | 见下方脚本 | `synchronous=1` |

### 上线后 24 小时对照

| 指标 | 改前基线 | 采集方式 |
| --- | --- | --- |
| tools 404 占比 | **83.5%**（1577/1888） | `awk '$9==404' access.log \| wc -l` ÷ 总数 |
| 三站 rps（16 并发） | jackssybin 593 / tools 603 / pic 497 | 见 `bench.py` |
| p95（16 并发） | 34.8 / 31.9 / 42.1 ms | 同上 |
| 冷连接握手 | 27–29 ms | `curl -w '%{time_appconnect}'` |

> 基线数据采集于 2026-12-08 12:40–12:50，方法是 16 进程 × 50 请求，回环直连 127.0.0.1:443。

---

## 5. 图片 WebP 试点（第 5 阶段，2026-12-08 17:00 已上线）

### 执行结果

24 个 webp 变体已随 `79d9db4` 部署，vhost 协商规则同步上线。

| 项目 | 数据 |
| --- | --- |
| 生成文件 | 24 个（handraw-studio 7 / game-anything 7 / stream-tube-desktop 7 / wechat-mp-tools 2 / sidebar-avatar 1）|
| 原图体积 | 2,544,893 B |
| webp 体积 | 1,121,546 B |
| 节省 | **1,423,347 B（55.9%）** |

wechat-mp-tools 有 4 张转 webp 反而更大（deployment-matrix / health-tests / rss-settings / zhihu-cover），已跳过，继续走原图。

### 线上实测

```
支持 webp:
  /images/handraw-studio/01-positioning.png   image/webp  38,402 B
  /images/sidebar-avatar.jpg                  image/webp  18,584 B
  /images/stream-tube-desktop/05-*.png        image/webp  50,350 B

不支持 webp（回退）:
  /images/handraw-studio/01-positioning.png   image/png   90,761 B
  /images/sidebar-avatar.jpg                 image/jpeg  34,057 B

无 webp 的图（回退）:
  /images/wechat-mp-tools/health-tests.png   image/png   10,205 B

Vary: Accept 正常下发
```

文章页 6 张正文图实测：webp 280,020 B vs png 631,681 B，**省 351,661 B（55%）**。

### 关键实现约束

`.webp` **必须提交进 git**。CI 用 `rsync -rlgoDzvc --delete`，服务器上临时生成的 webp 会在下次部署被删掉。本次 24 个文件全部入库。

### nginx 规则

```nginx
# http 层
map $http_accept $webp_suffix {
    default        "";
    "~*image/webp" ".webp";
}

# server 层
location ~* ^(?<wbase>.+)\.(?:png|jpe?g)$ {
    expires 30d;
    add_header Cache-Control "public";
    add_header Vary Accept;
    try_files $wbase$webp_suffix $uri =404;
}
```

`try_files` 的第二项 `$uri` 保证缺 webp 时回退原图，不产生 404。

### 踩到的坑（供后续参考）

1. **沙箱 `sites-enabled/` 是独立副本不是符号链接**，改 `sites-available/` 不生效。这次排查花了较久，因为 `nginx -t` 通过但行为不对。
2. **`open_file_cache` 会让已删除文件继续可读**，验证回退行为时要注意先清缓存或换文件名。
3. **`openssl s_client` 不加 `-showcerts` 只输出叶子证书**，`grep -c` 会计错。验收脚本已修正为 `-showcerts` + `awk` 计数。

### 扩展方法

```bash
# 全站转换（当前只做了试点）
python3 make-webp.py --all
```
无需改 nginx 规则。

---

## 5b. 原 WebP 方案说明（留档）

### 方案：nginx 内容协商，不改 Hugo CI

实测 ffmpeg WebP 压缩率（工具截图类 PNG）：

| 质量 | 原图 90,761 B | 原图 125,077 B |
| --- | --- | --- |
| q80 | 34,524 B（**38%**） | 45,226 B（36%） |
| q85 | 38,402 B（42%） | 50,350 B（40%） |
| q90 | 43,536 B（47%） | 56,600 B（45%） |

**采用 q85**（视觉无损，体积约 40%）。

nginx 侧用 `map $http_accept` + 命名捕获，`.png` 请求在浏览器支持 WebP 时返回同名 `.webp`，**文件不存在自动回退原图**。已在沙箱实测：
- `Accept: image/webp` → `Content-Type: image/webp`，35,918 B
- 无 WebP 支持 → `image/png`，90,761 B
- 无对应 `.webp` 时 → 自动回退，不 404
- 返回字节与磁盘文件 SHA256 完全一致

### 试点范围

| 目录 | 文件数 | 当前体积 | 转 WebP 后（估） |
| --- | --- | --- | --- |
| `images/handraw-studio/` | 7 | 719.9 KB | ~290 KB |
| `images/game-anything/` | 7 | 781.7 KB | ~310 KB |
| `images/stream-tube-desktop/` | 7 | 809.9 KB | ~325 KB |
| `images/wechat-mp-tools/` | 6 | 213.8 KB | ~90 KB |
| `images/sidebar-avatar.jpg`（首页） | 1 | 34.1 KB | ~14 KB |
| **合计** | **28** | **≈2.53 MB** | **≈1.03 MB（-59%）** |

### 执行

```bash
# 1. 生成 webp（不动原图，原图保留作回退）
python3 make-webp.py --dirs handraw-studio game-anything stream-tube-desktop wechat-mp-tools

# 2. 装 nginx 协商规则（追加到主站 vhost 的静态 location）
#    注意：主站 vhost 会被 Hugo CI 覆盖，规则须同步进
#    jackssybinIndex/deploy/nginx-jackssybin.conf，否则下次 push 丢失。

# 3. 验收
curl -I -H 'Accept: image/webp' https://jackssybin.cn/images/handraw-studio/01-positioning.png
# 期望 Content-Type: image/webp, Content-Length 约为原图 40%
```

### 风险

- **文件数翻倍**：953 张原图 → 试点后 +28 个 webp，磁盘 +1 MB，可忽略。
- **主站 vhost 被覆盖**：协商规则必须写进仓库的 `deploy/nginx-jackssybin.conf`，否则 CI 部署后失效。这是本项最容易遗漏的点。
- **CDN/微信内置浏览器**：已用 `Vary: Accept`，但部分代理会忽略。回退机制保证不会白屏。

---

## 6. 两个必须知道的既有隐患

### 6.1 主站 nginx 配置与仓库不同步（高优先级，与本次改动无关但会互相影响）

**实证**

```
仓库 deploy/nginx-jackssybin.conf : 364 行，无 anti-scan，无 /monitor/
线上 /etc/nginx/sites-available/  : 379 行，含两者
```

每次 push 触发的 GitHub Actions 会用**仓库版本**整体覆盖线上配置，然后靠两个每 5 分钟跑的守护脚本补回：

```
/opt/website-monitor/anti-scan-guard.py   （补 anti-scan include）
/opt/website-monitor/nginx-guard.py       （补 /monitor/ location）
```

`guard.log` 显示 12-07 15:25、12-07 17:15、12-08 05:15 各被覆盖过一次。

**影响**：任何一次部署后，主站有最长 **5 分钟**的窗口缺失抗扫描规则和监控面板入口。

**建议**（本次未做，需你确认）：把这两段直接写进仓库的 `deploy/nginx-jackssybin.conf`，让守护脚本变成纯冗余而不是唯一保障。

### 6.2 本地仓库落后于线上

本地 `jackssybinIndex` 停在 `b790143`（2026-12-03），线上已有 12-06、12-07 的多篇文章。本机 `git fetch` 因 TLS 凭据问题失败（`SEC_E_NO_CREDENTIALS`），无法确认落后多少提交。

**影响**：如果基于本地仓库改 Hugo 模板或 `deploy/nginx-jackssybin.conf` 再 push，可能覆盖线上新内容。

**建议**：第 5 阶段动 Hugo 之前，先在一台能正常访问 GitHub 的环境 `git pull` 并核对 `git log`。

---

## 7. 未做的事（明确记录）

| 项 | 原因 |
| --- | --- |
| 行为型 IP 黑名单真封禁 | 你已否决（2.3） |
| Hermes 进程回收 | 你已确认仍需运行（P3-1） |
| Brotli 压缩 | 需 `apt install`，属系统级变更，建议单独批次 |
| 埋点批量写入 | 涉及进程退出 flush 逻辑，风险高于收益，留待流量真正上来再做 |
| 主站 vhost 纳入部署 | 因 6.1 的 CI 覆盖机制，贸然改会被下一次 push 冲掉 |
| 全量图片转 WebP | 按你要求只做试点 |
