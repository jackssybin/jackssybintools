# 日拱资料馆（tools.jackssybin.cn）

> 工作区总说明在**上一级父目录**的 `README.md`（四个根目录的用途、每个文件的作用、
> `other/` 可删除清单）。该总说明只存在于本机四目录工作区，不属于本仓库；
> 单独 clone 本仓库时请以本文件为准。

Go 1.25 + SQLite + 原生 HTML/CSS/JavaScript 实现的资料站，负责资源管理、公开专题、
公众号验证、文件/网盘交付、统计和运维命令。单二进制部署，Nginx 反代，systemd 托管。

本目录是**独立 Git 仓库**，remote 为 `jackssybin/jackssybintools`。
同级的 `jackssybin/`（主站 Hugo 仓库）与 `pic/handraw-studio/`（Handraw Studio）也各有独立
`.git`；`pic/handraw-style/` 是后者的上游数据目录（不带 git）；`other/` 是不入 git 的归档区。
四个目录互不嵌套、互不影响。

## 内容如何流动

```text
content/topics/<slug>/index.md + manifest.json
                   │
                   ▼
         scripts/build_topics.py
                   │
         ┌─────────┴──────────┐
         ▼                    ▼
 web/static/topics/       私有交付源文件（PDF 等）
 web/static/assets/
 web/static/llms.txt
         │
         ▼
 cmd/tools-topic-import ──► SQLite + 私有文件目录（生产为受保护目录）
         │
         ▼
 internal/publisher ──────► web/public（生成公开站点）
                                   │
                                   ▼
                          Nginx 提供静态公开页
                          Go 服务提供后台 / API / 交付
```

## 修改前必须知道的边界

- **不要手改生成产物**：`web/public/`、`web/static/topics/`。应改源文件后运行构建。
- **不要把私有文件公开**：SQLite、备份、网盘提取码、上传原文件只能位于 `var/` 或生产受保护目录，不能放入 Web 根目录。（本地 `var/` 已移至 `../other/var/`，不进本仓库。）
- **不要覆盖已发布专题文件**：导入器按 Slug、格式和 SHA-256 检查；不同内容需经过审核的新版本流程。
- **生产部署有额外闸门**：任何提交、推送、部署和 Nginx 修改都需按运维文档单独确认。

## 目录说明

| 目录 | 作用 |
| --- | --- |
| `cmd/` | Go 可执行程序入口，每个子目录编译为一个命令 |
| `internal/` | 业务源码与测试：`config`、`database`、`resource`、`book`、`auth`、`wechat`、`delivery`、`analytics`、`publisher`、`httpapi` |
| `content/` | 专题的 Markdown 内容源和发布清单 |
| `web/static/` | 静态发布输入（后台、公开页、样式、JS） |
| `web/public/` | 生成的公开站点，不可手改，已被 .gitignore 忽略 |
| `deploy/` | Nginx、systemd 示例、历史发布脚本，以及性能批次上线脚本 |
| `docs/` | 产品、设计、公众号交互、网盘交付等文档 |
| `scripts/` | 专题构建与服务器只读预检脚本 |
| `.github/workflows/` | Go 测试、vet、构建与前端 JS 语法检查 |

## 常用命令

需要 Go 1.25，不需要 MySQL、Java 或 CGO。首次启动在 PowerShell 设置独立随机秘密：

```powershell
$env:TOOLS_SESSION_SECRET = "替换为至少 32 位的随机秘密"
$env:TOOLS_CONFIG_ENCRYPTION_KEY = "替换为另一个至少 32 位的随机秘密"
$env:TOOLS_ADMIN_PASSWORD = "替换为至少 12 位的管理员密码"
$env:WECHAT_IDENTITY_SECRET = "替换为第三个至少 32 位的随机秘密"
$env:CODE_SECRET = "替换为第四个至少 32 位的随机秘密"
go run ./cmd/tools-server
```

打开 `http://127.0.0.1:8080/` 和 `http://127.0.0.1:8080/admin/`。

```powershell
# 构建与导入专题
python scripts/build_topics.py
go run ./cmd/tools-topic-import
# 确认草稿和交付清单后才显式发布：
go run ./cmd/tools-topic-import -publish

# 测试与构建
go test -count=1 -p=1 ./...
go vet -p=1 ./...
go build -p=1 ./cmd/...

# 备份与清理
go run ./cmd/tools-backup
go run ./cmd/tools-cleanup
```

## 维护入口

- 新增专题：先改 `content/topics/`，再运行 `scripts/build_topics.py`，最后走审核、隔离导入和生产发布。
- 修改公开页 / canonical / Sitemap：看 `internal/publisher/`。
- 修改资源、口令或交付：看 `internal/resource/`、`internal/auth/`、`internal/wechat/`、`internal/delivery/`、`internal/httpapi/`。
- 每日发布规则见 `dailyUpdatePlan.md`，推广设想见 `promotion.md`。

跨站文档（服务器操作记录、双站 SEO/GEO 审计、双站互联约定、运维日志等）统一放在 `../other/`，
不纳入本仓库。
