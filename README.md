# 日拱资料馆与双站工作区

本仓库包含两套相互链接、独立构建的系统：

- **日拱资料馆**：`https://tools.jackssybin.cn`，Go 1.25 + SQLite + 原生 HTML/CSS/JavaScript，负责资源管理、公开专题、公众号验证、文件/网盘交付、统计和运维命令。
- **日拱一卒主站**：`https://jackssybin.cn`，源码在 `jackssybinIndex/`，是带独立 `.git/`、Hugo 配置和部署工作流的博客/教程站。

截至 2026-12-05，资料馆已上线 26 份资源、23 个 `llms.txt` 专题入口和 65 条唯一 Sitemap URL。用户提供的 496 页《千门108局》PDF 已作为资源 ID `26` 发布，Slug 为 `qianmen-108-ju`，公众号口令 `千门108局`，仅通过公众号验证交付；用户已确认具有公开传播授权，但未提供独立授权文件。证据见 `docs/evidence/qianmen-upload-20261205/`，真机微信回复和实际 PDF 下载仍待抽测。

截至 2026-12-01，资料馆已上线 25 份资源、23 个 `llms.txt` 专题入口和 64 条唯一 Sitemap URL。用户确认的 OSSU 首批核心组合已发布：核心编程、计算机数学、系统基础和最终项目 4 篇，资源 ID 为 `22`–`25`；四篇均提供公开专题、Markdown/PDF 下载配置和独立公众号口令，生产字段、外链、封面和浏览器布局复验通过。证据见 `docs/evidence/ossu-core-batch1-20261201/`；真机微信回复及实际文件下载仍待人工抽测，后续第 5–8 篇尚未发布。

截至 2026-11-27，资料馆已上线 21 个资源；SEO/GEO 清单及资料馆规范 URL、Sitemap、专题目录和表格构建能力已发布。主站 P0、P1、P2 的既定开发范围已发布并通过线上验收；资料馆 about、llms.txt 与 AI 视频表 v1.1 已按 `improvSeoGeo.md` 第 6.4 节在同一维护窗口完成部署。资料馆 Sitemap 现有 60 个唯一 URL，19 个 llms 专题入口均已验证可达。T9 双站首期可见性基线和 T10 首期官方平台记录已归档；T12 主站 3 个代表页与资料馆 19 个专题均已上线，独立公网检查及 Schema.org 复验通过。T11 已完成豆包 4 题首期抽测，只有 9Router 问题引用本站。T8 book-to-skill 的 4 张公开图片已随主站提交 `bb145f9` 上线，均为 200 且响应 SHA-256 与源文件一致。T7 后续小批的 JVM、Linux 进程、Python 共存和 Redis 缓存 4 篇摘要已随 `3aa11a1` 上线，公网 meta、Article JSON-LD、搜索索引与 Sitemap lastmod 复验通过；T9/T10/T11 后续按月持续。证据见 `docs/evidence/`。

T7 第三、四批共 7 篇摘要与 T8 P2/P3 已随主站提交 `dc84d22`、`6c1c985` 上线。最终公网复验覆盖 7 篇 meta、Article JSON-LD、搜索索引和 Sitemap lastmod，以及 OSChina 6 图、Gateway 官方图和 Hacpai 代表图；首次复验发现的 OSChina 防盗链和 Jianshu 正文嵌入失败已分别通过定向 no-referrer 和语义化表格解决。证据见 `docs/evidence/t8-p2-p3-t7-20261127/`。

T7 第五批 Wireshark、Spring Boot 动态数据源 2 篇摘要与 T8 P4 OmniVoice Studio 固定版本 URL 已随主站提交 `c375c44` 上线，Actions 运行 `45983389156` 两个 job 均成功；两篇公网 meta、Article JSON-LD、搜索索引和 Sitemap lastmod 复验通过，Studio 图片响应哈希一致且浏览器真实尺寸为 1600×1000。固定摘要回归扩展到 18 篇。Launchpad 在 P4 阶段保留原地址，后续版本决策见 P5；未推断截图本地化授权。T9 已用当前生产主机日志完成同月累计刷新，T11 已完成豆包相同 4 题 R2，仍只有 9Router 题引用本站；两项只读复核不需要网站部署。证据见 `docs/evidence/t7-t8-t9-t11-20261127/` 和 `docs/evidence/t11-20261127-r2/`。

T7 第六批 Guava `Lists.transform`、Python Selenium 2 篇摘要与 T8 P5 Launchpad 文章日期固定版本已随主站提交 `4f8ae3d` 上线，Actions 运行 `45993865884` 两个 job 均成功；两篇公网 meta、Article JSON-LD、搜索索引和 Sitemap lastmod 复验通过，Launchpad 响应哈希一致且浏览器真实尺寸为 1600×1000。固定摘要回归扩展到 20 篇，图片继续远程引用且未推断本地化授权。证据见 `docs/evidence/t7-t8-batch6-p5-20261127/`。

T7 第七批 Spring Boot/MyBatis-Plus 项目初始化、CentOS 7 编译安装 Python 3.7.0 两篇摘要与 T8 P6 知乎图防盗链修复已随主站提交 `cdfd1ab` 上线，Actions 运行 `46011783922` 两个 job 均成功；两篇公网 meta、Article JSON-LD、搜索索引和 Sitemap lastmod 复验通过，知乎图在生产 `no-referrer` 下实际加载为 720×473。固定摘要回归扩展到 22 篇，原 URL、alt、正文和 `lastmod` 未改。T9/T10/T11 转入下月固定复核。证据见 `docs/evidence/t7-t8-batch7-p6-20261127/`。

T7 第八批 Scrapy 热点抓取、CentOS 7 开启 SSH 两篇摘要已随主站提交 `e6a2a7b` 上线，Actions 运行 `46104101053` 两个 job 均成功；两篇公网 canonical、meta、Article JSON-LD、搜索索引和 Sitemap lastmod 复验通过。固定摘要回归扩展到 24 篇、剩余 76 篇。T8 P7 对当前 Scrapy 四张 `b3logfile.com` 图片的生产复核无需修复或本地化，部署后再次逐张真实懒加载通过，图片授权仍未确认。T9/T10/T11 保持下月固定复核。证据见 `docs/evidence/t7-t8-batch8-p7-20261128/`。

T7 第九批阿里云 Ubuntu Java/Redis、Ubuntu Python 升级两篇摘要与 T8 P8 简书图片 `no-referrer` 修复已随主站提交 `db2e325` 上线，Actions 运行 `46118966096` 两个 job 均成功；两篇公网 canonical、meta、Article JSON-LD、搜索索引和 Sitemap lastmod 复验通过，固定摘要回归扩展到 26 篇、剩余 74 篇。简书两图保持原 URL、alt、正文和 `lastmod`，未手动修改 DOM，生产第一次真实懒加载即分别达到 1500×613、1500×702；图片授权仍未确认。T9/T10/T11 保持下月固定复核。证据见 `docs/evidence/t7-t8-batch9-p8-20261128/`。

T7 第十批免费 API 索引、I/O 多路复用两篇摘要与 T8 P9 六图修复已随主站提交 `a3f35b9` 上线，Actions 运行 `46121535223` 两个 job 均成功；两篇公网 canonical、meta、Article JSON-LD、搜索索引和 Sitemap lastmod 复验通过，固定摘要回归扩展到 28 篇、剩余 72 篇。四张 CnBlog 图在确认 HTTP/HTTPS 响应哈希一致后仅升级协议，CnBlog/CSDN 六图增加定向 `no-referrer`；生产首次前台逐图滚动即分别加载为 1302×695、1256×704、1350×804、1868×812、400×119、600×450，未手动修改 DOM，未推断本地化授权。T9/T10/T11 保持下月固定复核，T13 状态不变。证据见 `docs/evidence/t7-t8-batch10-p9-20261128/`。

## 1. 先理解内容如何流动

```text
content/topics/<slug>/index.md + manifest.json
                  │
                  ▼
        scripts/build_topics.py
                  │
        ┌─────────┴──────────┐
        ▼                    ▼
web/static/topics/       output/pdf/<slug>.pdf
web/static/assets/       （私有交付源文件）
web/static/llms.txt      （精简公开发现入口）
        │
        ▼
cmd/tools-topic-import ──► SQLite + var/storage/files（生产为受保护目录）
        │
        ▼
internal/publisher ──────► web/public（生成公开站点）
                                  │
                                  ▼
                         Nginx 提供静态公开页
                         Go 服务提供后台/API/交付
```

主站走另一条构建链：`jackssybinIndex/content/` + `layouts/` → Hugo → `jackssybinIndex/public/`。两站通过页内链接、公众号和服务页协同，不共用构建数据库。

## 2. 修改前必须知道的边界

- **不要手改生成产物**：`web/public/`、`jackssybinIndex/public/`、`web/static/topics/`、`output/pdf/`、`dist/`、`tmp/`。应修改对应源文件后运行构建。
- **不要把私有文件公开**：SQLite、备份、网盘提取码、上传原文件只能位于 `var/` 或生产受保护目录，不能放入 Web 根目录。
- **不要覆盖已发布专题文件**：导入器按 Slug、格式和 SHA-256 检查；不同内容需要经过审核的新版本流程。
- **主站是独立 Git 仓库**：在 `jackssybinIndex/` 内查看 Git 状态和提交；不要假设根目录本身也是 Git 仓库。
- **生产部署有额外闸门**：主站工作流会同步并 reload Nginx；任何提交、推送、部署和 Nginx 修改都需要按运维文档单独确认。
- 本 README 逐项说明项目自有的源码、配置、脚本和文档；数量很大的文章正文、第三方上游、依赖、图片和构建产物按目录及命名规则说明。

## 3. 根目录总览

| 目录 | 作用 | 是否手工维护 |
| --- | --- | --- |
| `.github/` | 资料馆自身的 GitHub Actions；目前执行 Go 测试、vet、构建和前端 JS 语法检查 | 是 |
| `.workbuddy/` | 工作助手的记忆/协作记录，不参与程序运行 | 通常不用于业务开发 |
| `analysis_1991065489661771791/` | 一次知乎问题采集、清洗和分析的中间资料 | 仅对应内容专题使用 |
| `cmd/` | Go 可执行程序入口，每个子目录编译为一个命令 | 是 |
| `content/` | 资料馆专题的 Markdown 内容源和发布清单 | 是 |
| `deploy/` | Nginx、systemd 示例以及逐次上线/回滚脚本 | 是；历史脚本保留审计价值 |
| `dist/` | 本地编译的 Linux/Windows 二进制、发布包、隔离测试数据 | 否，构建生成且被忽略 |
| `docs/` | 产品、设计、公众号、部署、运维和商业化文档 | 是 |
| `imgs/` | 根目录内容专题所用的图片素材 | 是 |
| `internal/` | Go 服务内部业务包；不能被其他模块随意外部导入 | 是 |
| `jackssybinIndex/` | 独立 Hugo 主站仓库，包含自己的内容、模板、脚本和 CI | 是，但遵守其自身 README |
| `output/` | 专题构建生成的 PDF，当前主要在 `output/pdf/` | 否 |
| `scripts/` | 资料馆专题构建和服务器只读预检脚本 | 是 |
| `tmp/` | PDF 临时文件、字体子集、预览图和历史临时发布目录 | 否，可重建 |
| `var/` | 本地数据库、备份、私有文件、上游源码、测试/运行临时数据 | 数据不手工编辑；上游按流程更新 |
| `web/` | 资料馆静态源资产与生成的公开站点 | `web/static/` 的部分源文件可维护；`web/public/` 不可手改 |

## 4. 根目录文件逐个说明

| 文件 | 用途 |
| --- | --- |
| `.env.example` | 环境变量模板：监听地址、数据库、静态目录、文件目录、Cookie、安全秘密和公众号开关；真实 `.env` 不提交 |
| `.gitignore` | 忽略秘密、本地状态、数据库、日志、发布包、二进制和 `web/public/` 等产物 |
| `go.mod` | Go 模块名、Go 1.25 版本和 Goldmark、x/crypto、SQLite 等依赖声明 |
| `go.sum` | Go 依赖的校验和，保证依赖下载可验证 |
| `README.md` | 当前文件：架构、目录、文件、构建、部署和维护入口 |
| `improvSeoGeo.md` | 双站 SEO/GEO 源码审计、P0/P1/P2 文件级计划、效益、实施记录和验收边界 |
| `currentTask.md` | 项目当前状态、功能完成情况、验证边界和阶段性任务记录 |
| `dailyUpdatePlan.md` | 每日资料的选择、版权、构建、发布、验收和补发规则 |
| `dailyUpdateLog.md` | 每次资料发布的 URL、口令、来源、文件哈希、测试和人工待办记录 |
| `linuxOper.md` | 服务器操作命令与结果审计；包含历史旧服务器记录，新操作需看清当前 IP |
| `jackssybinMainWebOperator.md` | 主站运营/发布流程、内容同步和线上注意事项 |
| `twoWebInteraction.md` | 主站、资料馆和公众号之间的链接、归因、服务及验证约定 |
| `promotion.md` | 资料站推广、转化和运营设想，不是程序运行配置 |
| `cards_1991065489661771791.json` | 对应知乎内容专题的结构化卡片/素材数据 |
| `你们都在用AI做什么呢_标题备选.md` | 该专题的候选标题 |
| `你们都在用AI做什么呢_知乎回答_humanized.md` | 人工化润色后的知乎回答稿 |
| `你们都在用AI做什么呢_知乎回答_compact.html` | 对应知乎回答的紧凑 HTML 发布稿 |
| `zhihu_1991065489661771791_answer_humanized.md` | 同一知乎专题的另一份润色回答版本 |
| `zhihu_1991065489661771791_compact.html` | 对应回答版本的紧凑 HTML |

## 5. `cmd/`：所有可执行程序

| 文件/目录 | 作用 |
| --- | --- |
| `cmd/tools-server/main.go` | 主服务入口：加载配置、迁移数据库、初始化业务服务、启动时发布静态站点并处理优雅退出 |
| `cmd/tools-backup/main.go` | 使用 SQLite `VACUUM INTO` 做一致性在线备份 |
| `cmd/tools-cleanup/main.go` | 清理过期票据、会话、回执和超过保留期的分析/交付明细 |
| `cmd/tools-import/main.go` | 校验固定 Commit 和许可证，导入《高性价比人生指南》及离线文件 |
| `cmd/tools-topic-import/main.go` | 按清单创建分类/资源、注册 Markdown/PDF、检查 SHA-256；`versionLabel` 变化时显式创建新版本，可显式 `-publish` |
| `cmd/tools-topic-import/main_test.go` | 用隔离 SQLite 验证首发、重复导入、新版本、旧文件保留和同版本篡改拒绝 |
| `cmd/tools-admin-password/main.go` | 服务器本地管理员密码重置，注销旧会话 |
| `cmd/tools-admin-password/input_windows.go` | Windows 下不回显读取密码的平台实现 |
| `cmd/tools-admin-password/input_other.go` | 非 Windows 平台的密码输入实现 |

## 6. `internal/`：业务源码与测试

每个 `*_test.go` 都是同目录功能的单元测试或集成测试，不是生产代码。下表列出全部项目自有 Go 文件。

| 目录 | 文件及职责 |
| --- | --- |
| `internal/config/` | `config.go` 读取并校验环境变量、目录和生产安全条件；`config_test.go` 覆盖配置校验 |
| `internal/admin/` | `password.go` 实现 Argon2id 密码哈希与校验；`store.go` 管理管理员、会话、CSRF 和审计；`password_test.go`、`store_test.go` 为对应测试 |
| `internal/database/` | `sqlite.go` 负责 SQLite 打开、迁移、写事务、就绪检查和备份；`sqlite_test.go` 验证数据库行为；`migrations/` 见下表 |
| `internal/resource/` | `types.go` 定义资源、版本、文件、网盘、分类和快照；`store.go` 负责资源 CRUD、显式 `CreateVersion`、发布和查询；`service.go` 串联状态变更与静态发布；`taxonomy.go` 管理分类/标签；`delivery.go` 管理交付配置；`share.go` 解析分享链接；`crypto.go` 加密网盘秘密。`crypto_test.go`、`service_test.go`、`share_test.go`、`store_test.go` 为测试 |
| `internal/book/` | `import.go` 校验上游 Commit/许可证，解析书籍目录、章节和条目并导入资源版本；`import_test.go` 为导入测试 |
| `internal/auth/` | `crypto.go` 提供匿名身份和代码相关哈希/HMAC；`session.go` 定义浏览器会话辅助；`store.go` 管理配对码、轮询、手动验证码和登录会话；`store_test.go` 覆盖认证流程 |
| `internal/wechat/` | `crypto.go` 实现微信签名和安全模式 AES 加解密；`service.go` 处理关注、口令、配对码、登录码、幂等和回复；`service_test.go` 验证微信业务 |
| `internal/delivery/` | `service.go` 为已验证会话签发短时文件/网盘授权并记录交付；`service_test.go` 覆盖授权边界 |
| `internal/analytics/` | `service.go` 定义事件白名单、归因、匿名访客、漏斗和保留清理；`attribution_test.go`、`service_test.go` 覆盖归因和统计 |
| `internal/publisher/` | `publisher.go` 负责发布任务、复制资产、校验 llms 专题覆盖、原子切换和失败保留旧版；`content.go` 组装首页、关于页、书籍、搜索、robots 和专题元数据；`templates.go` 渲染 HTML、统一标题、canonical 和 Sitemap；`home_test.go`、`publisher_test.go` 覆盖精选顺序及发布安全 |

### 6.1 `internal/httpapi/`：HTTP 路由与管理接口

| 文件 | 作用 |
| --- | --- |
| `server.go` | 路由、健康检查、登录/会话、请求 ID、安全头、CSRF、角色、日志和 JSON 错误格式 |
| `resources.go` | 资源、分类、标签、分享预览、上传、网盘配置和发布/下架接口 |
| `auth.go` | 浏览器配对、轮询、手动登录、会话恢复和注销接口 |
| `wechat_admin.go` | 微信设置、回复规则和公众号回调入口 |
| `delivery.go` | 文件与网盘交付授权、实际交付和内部文件响应 |
| `analytics.go` | 公开事件采集与后台漏斗报表接口 |
| `analytics_test.go`、`auth_test.go`、`delivery_test.go` | 分别测试统计、认证和交付 HTTP 行为 |
| `resources_test.go`、`wechat_admin_test.go` | 分别测试资源管理和微信管理接口 |
| `server_test.go`、`integration_test.go` | 测试中间件、安全和跨模块集成流程 |

### 6.2 数据库迁移文件

迁移只追加、按版本顺序执行；生产当前 Schema 版本为 `7`，不要修改已上线迁移来替代新增迁移。

| 文件 | 建立的内容 |
| --- | --- |
| `migrations/000001_initial.sql` | 初始系统设置、管理员和基础结构 |
| `migrations/000002_resources.sql` | 资源、版本、交付、书籍、分类和静态发布任务等核心表 |
| `migrations/000003_auth_wechat.sql` | 管理员会话、微信配置/规则、配对、身份和回执 |
| `migrations/000004_delivery.sql` | 文件/网盘交付授权和交付日志 |
| `migrations/000005_analytics.sql` | 分析事件和统计相关结构 |
| `migrations/000006_attribution.sql` | 配对与交付的入口/渠道归因字段 |
| `migrations/000007_service_keyword.sql` | “合作”等服务关键词配置 |

## 7. `content/topics/`：资料内容源

`manifest.json` 是所有专题的发布清单，主要字段包括：

- 标识与展示：`slug`、`type`、`title`、`summary`、`detail`、`seoTitle`、`seoDescription`。
- 交付与分类：`keyword`、`categoryName`、`categorySlug`、`featured`。
- 来源与许可：`sourceName`、`sourceUrl`、`licenseName`、`licenseUrl`、`changeNote`。
- 版本：第三方使用 `upstreamCommit`；原创使用 `original: true`、`versionDate` 和 `versionLabel`。`publishedDate` 可选，用于内容更新后保留首次发布日期；未填时回退到 `versionDate`。
- 可选 `relatedBlog`：配置回主站的配套文章入口和归因渠道。

每个 `<slug>/index.md` 是该专题唯一正文源，构建后同时用于 HTML、搜索文本和 PDF。现有目录如下：

| Slug | 内容 |
| --- | --- |
| `technical-seo-geo-checklist` | 技术网站 SEO/GEO 实施、验收与度量清单 |
| `ai-video-tool-selection` | 开源 AI 视频工具实测/源码拆解选型 |
| `javascript-algorithms-roadmap` | JavaScript 算法与数据结构学习路线 |
| `tools-download-guide` | 资料馆公众号口令、配对码和下载指南 |
| `howtocook-quick-start` | HowToCook 使用导航 |
| `command-line-essentials` | 命令行基础学习导航 |
| `javaguide-roadmap` | JavaGuide 学习路线 |
| `ai-for-beginners-guide` | AI for Beginners 学习导航 |
| `ml-for-beginners-guide` | ML for Beginners 学习导航 |
| `free-programming-books-cn` | 免费编程书籍中文导航 |
| `system-design-roadmap` | 系统设计入门路线 |
| `coding-interview-roadmap` | 编程面试计算机基础计划 |
| `tech-interview-handbook` | 技术求职执行手册 |
| `d2l-learning-roadmap` | 动手学深度学习先修与导航 |
| `web-dev-beginners-roadmap` | Web 开发零基础路线 |
| `data-science-roadmap` | 数据科学入门路线 |
| `build-your-own-x-guide` | 从零实现类项目导航 |
| `project-based-learning-guide` | 项目驱动编程清单 |
| `computer-science-roadmap` | 计算机科学自学路线 |
| `cs-programming-roadmap` | 计算机科学入门与核心编程学习路线 |
| `cs-math-course-guide` | 计算机数学核心与进阶选课指南 |
| `cs-systems-foundations` | 计算机组成、操作系统与网络基础 |
| `ossu-final-project-guide` | OSSU 最终项目方向选择与作品集验收 |

## 8. `scripts/` 与 `web/`：构建和静态资产

### 8.1 构建/预检脚本

| 文件 | 作用 |
| --- | --- |
| `scripts/build_topics.py` | 解析专题清单和 Markdown，生成 HTML、搜索文本、版本元数据、SVG 封面、中文 PDF 和 `llms.txt`；支持标题、列表、代码、引用和真实表格 |
| `scripts/m0-preflight.sh` | Linux 服务器只读基线检查，不修改服务器 |
| `scripts/__pycache__/` | Python 自动生成的字节码缓存，不是源码 |

### 8.2 `web/static/`：静态发布输入

| 文件/目录 | 作用 |
| --- | --- |
| `web/static/index.html` | 第一阶段静态占位首页；Publisher 正式发布时会生成新的公开首页 |
| `web/static/styles.css` | 公开前台、资源卡、下载页、人生指南等共用样式 |
| `web/static/admin/index.html` | 管理后台单页结构 |
| `web/static/admin/admin.css` | 后台样式 |
| `web/static/admin/admin.js` | 后台登录、资源、分享导入、分类、微信和报表交互 |
| `web/static/assets/site.js` | 公开页站内搜索、归因保存和事件采集 |
| `web/static/assets/download.js` | 配对、手动登录、文件/网盘交付及下载页状态流转 |
| `web/static/assets/cloud.js` | 网盘中转、提取码展示和自动打开降级交互 |
| `web/static/assets/ticket.js` | 一次性票据/登录后交付辅助逻辑 |
| `web/static/assets/topic.css` | 专题正文、排版、代码、引用和下载区样式 |
| `web/static/assets/topic-table.css` | 专题真实表格与移动端横向滚动样式 |
| `web/static/llms.txt` | 由专题清单生成的 23 个专题及站点说明规范入口；新增专题后随构建同步 |
| `web/static/assets/life-cover.svg` | 人生指南封面 |
| `web/static/assets/wechat-qr.png` | 真实公众号二维码，下载配对页使用 |
| `web/static/assets/wechat-avatar.png` | 公众号头像；没有二维码时作为识别辅助，不冒充二维码 |
| `web/static/assets/topics/<slug>-cover.svg` | 每个专题的构建生成封面 |
| `web/static/topics/<slug>/index.html` | 构建生成的公开专题 HTML |
| `web/static/topics/<slug>/search.json` | 构建生成的专题检索标题与纯文本 |
| `web/static/topics/<slug>/meta.json` | 构建生成的真实 `versionDate`，供 Sitemap 使用 |
| `web/public/` | Publisher 最终生成的公开站点，由 Nginx 提供；不可手改 |

## 9. `deploy/`、CI 与运维文档

### 9.1 部署配置

| 文件 | 作用 |
| --- | --- |
| `deploy/nginx/tools.conf.example` | 资料馆 Nginx 示例：静态前台、动态 API、内部文件和安全头 |
| `deploy/nginx/tools.jackssybin.remote.conf` | 远端资料馆配置快照/参考；修改生产前必须核对实际配置 |
| `deploy/systemd/tools.service.example` | Go 主服务单元示例，含运行用户、环境、资源和安全限制 |
| `deploy/systemd/tools-backup.service` | 一次性 SQLite 在线备份单元 |
| `deploy/systemd/tools-backup.timer` | 定时触发备份 |
| `deploy/systemd/tools-cleanup.service` | 一次性过期数据清理单元 |
| `deploy/systemd/tools-cleanup.timer` | 定时触发清理 |
| `.github/workflows/test.yml` | 资料馆 CI：Go 测试、vet、构建及公开/后台 JS 语法检查 |

### 9.2 历史发布脚本

这些脚本记录某一次具体发布的预检、备份、安装、导入、回滚和断言。运行前必须确认日期、服务器、资源数量和目标 Slug，不能把历史脚本当通用无条件部署命令。

| 文件 | 对应事项 |
| --- | --- |
| `deploy/topics-20261031.sh` | 首批精选专题上线 |
| `deploy/daily-20261105.sh` | 下载指南首日发布 |
| `deploy/daily-20261110.sh` | JavaScript 算法路线发布及首次失败修正后的流程 |
| `deploy/daily-backfill-20261120.sh` | 首轮 9 篇漏发资料逐篇备份、导入和验收 |
| `deploy/p0-20261122.sh` | AI 视频选型专题及相关 P0 上线 |
| `deploy/daily-20261125-seo-geo.sh` | SEO/GEO 清单、资料馆 canonical/Sitemap/robots 和表格能力上线 |
| `deploy/ossu-core-20261201.sh` | OSSU 首批四篇的预检、备份、导入、发布、回滚与生产断言 |
| `deploy/qianmen-20261205.sh` | 《千门108局》单 PDF 的预检、备份、导入、发布、失败回滚与验收 |

### 9.3 `docs/` 文档

| 文件/目录 | 内容 |
| --- | --- |
| `01-产品需求说明书.md` | 产品目标、角色、资源、公众号和交付需求 |
| `02-概要设计.md` | 总体架构、模块、数据和安全设计 |
| `03-商业化与变现路线图.md` | 服务、合作和商业化设想 |
| `04-分阶段开发计划.md` | 功能阶段与里程碑 |
| `05-公众号交互流程与逻辑说明.md` | 口令、配对码、登录码、回复和异常分支 |
| `06-第一阶段实施记录.md` | 第一阶段实际实现记录 |
| `07-第一阶段部署与验收.md` | 生产部署、验证、备份和回滚步骤 |
| `08-公众号配置手册.md` | 从零配置真实公众号及真机验收 |
| `09-网盘资料自动打开操作手册.md` | 网盘资源后台配置、交付和降级操作 |
| `10-系统运维手册.md` | 巡检、备份恢复、密码、日志和故障处理 |
| `docs/evidence/t6-20261127/` | T6 外部结构化数据校验证据：结果说明、Schema.org 与 Google Rich Results 官方链接及 JSON 文本快照 |
| `docs/evidence/t7-t8-20261127/` | T7/T8 持续优化小批：4 篇旧文摘要、派生数据、本地/线上验收及图片授权/404 处理边界 |
| `docs/evidence/t7-t8-batch2-20261127/` | 第二批 T7 四篇摘要清理、T8 269 个唯一素材清单、P1 处理结果及其余人工复核队列 |
| `docs/evidence/t8-20261127/` | T8 book-to-skill 4 张公开图片修复：根因、尺寸、SHA-256、本地验收、Actions 部署与线上复验 |
| `docs/evidence/t8-p1-20261127/` | T8 四个 P1 缺图修复与第二批 T7 发布：素材来源、尺寸、SHA-256、本地验收及独立公网复验 |
| `docs/evidence/t8-p2-p3-t7-20261127/` | T8 P2/P3 异常图片修复、第三和第四批 T7 七篇摘要、两次部署及最终公网复验 |
| `docs/evidence/t7-t8-t9-t11-20261127/` | 第五批 T7、T8 P4、T9 同月刷新和 T11 R2 汇总，含 Actions 部署、公网字段/图片复验及只读观察边界 |
| `docs/evidence/t7-t8-batch6-p5-20261127/` | 第六批 T7 两篇摘要、T8 P5 Launchpad 历史版本决策、Actions 部署及公网字段/图片复验 |
| `docs/evidence/t7-t8-batch7-p6-20261127/` | 第七批 T7 两篇摘要、T8 P6 知乎防盗链最小修复、Actions 部署及公网字段/真实图片复验 |
| `docs/evidence/t7-t8-batch8-p7-20261128/` | 第八批 T7 两篇摘要、T8 P7 Scrapy 四图生产复核、Actions 部署及公网字段/部署后真实图片复验 |
| `docs/evidence/t7-t8-batch9-p8-20261128/` | 第九批 T7 两篇摘要、T8 P8 简书图片新浏览器失效与最小修复、Actions 部署及公网字段/真实图片复验 |
| `docs/evidence/t7-t8-batch10-p9-20261128/` | 第十批 T7 两篇摘要、T8 P9 CnBlog/CSDN 六图修复、Actions 部署及公网字段/真实图片复验 |
| `docs/evidence/t9-t10-2026-11/` | T9/T10 首期双站基线摘要：日志覆盖边界、核心指标、官方平台缺口与证据位置 |
| `docs/evidence/t11-20261127/` | T11 豆包固定 4 题抽测：回答 URL、回答区域原文、实际展示来源和本站引用判定 |
| `docs/evidence/t11-20261127-r2/` | T11 同日第二次固定问题抽测：独立回答证据、引用结论及不重复追加 observations 的原因 |
| `docs/evidence/t12-20261127/` | T12 双站发布与线上复验：提交部署、字段/配图断言、备份位置、Schema.org 结果和解释边界 |
| `docs/evidence/ossu-core-batch1-20261201/` | OSSU 首批四篇的外链、文件哈希、生产字段、发布异常与真机微信验收边界 |
| `docs/evidence/qianmen-upload-20261205/` | 《千门108局》授权确认边界、PDF 哈希、首次回滚、生产发布和独立公网复验 |
| `docs/公众号登录图片/` | 公众号推广物料的 Sketch、AI 源文件及 PNG 导出，不参与 Go 构建 |
| `.workbuddy/memory/2026-10-29.md` | 工作助手当日上下文记录，不是产品需求或运行配置 |

## 10. `jackssybinIndex/`：独立 Hugo 主站

该目录有自己的 `.git/`、`.github/`、`README.md` 和部署流程。修改主站前先阅读 `jackssybinIndex/README.md`、`newArticleProcess.md` 和 `SEO-百度收录丢失诊断报告.md`。

### 10.1 主站目录

| 目录 | 作用 |
| --- | --- |
| `.git/` | 主站独立 Git 元数据 |
| `.github/workflows/deploy-to-server.yml` | Hugo 构建、服务器发布、Nginx 同步/reload、线上验证和百度推送 |
| `.cache/` | 本地工具缓存，不是内容源 |
| `archetypes/` | `articles.md` 新文章 frontmatter 模板 |
| `assets/` | 需要 Hugo 管道处理的源资产，如教程 SVG |
| `content/articles/` | 人工维护的新文章 |
| `content/generated/` | 同步/迁移生成的文章、关于页、服务页和专题页 |
| `content/tutorials/` | 教程中心内容 |
| `content-ops/` | 各专题跨平台运营稿、上传稿、图片脚本和发布结果；每个子目录对应一个内容项目 |
| `data/home.json` | 首页栏目和内容配置 |
| `data/topics.json` | 专题标题、说明和内容映射 |
| `data/image-dimensions.json` | 已本地化图片的真实宽高清单，供 Markdown 图片渲染钩子输出尺寸，避免布局偏移 |
| `deploy/nginx-jackssybin.conf` | 主站 Nginx 与 slug 301 映射配置 |
| `docs/` | 主站专项说明文档 |
| `layouts/` | Hugo 页面模板、Sitemap、RSS、robots 和结构化数据 |
| `node_modules/` | pnpm 安装依赖，不手工修改 |
| `obs_scripts/NewBlog.js` | Obsidian 新建博客辅助脚本 |
| `public/` | Hugo 生成的部署产物，不手改 |
| `scripts/` | 内容同步、建文、百度推送、AI 导航和 SEO 检查脚本 |
| `seo-state/` | `slug-migration.json` 的 92 条规范 URL 映射、`baidu-pushed.json` 推送账本、`visibility/` 月度观察，以及 `image-inventory/` 图片来源、可用性、授权与维护优先级清单 |
| `static/` | Hugo 原样复制的静态文件：样式、JS、图片、视频、验证文件、robots、人工维护的 `llms.txt` 等 |

### 10.2 主站根文件与关键模板

| 文件 | 作用 |
| --- | --- |
| `hugo.toml` | 站点 URL、Git 信息、frontmatter 日期口径、作者公开档案、输出、Goldmark 和站点参数 |
| `package.json` | pnpm 命令：同步、开发、构建、AI 导航和百度推送 |
| `pnpm-lock.yaml` | Node/Hugo 依赖锁定文件 |
| `.gitignore` | 主站忽略规则 |
| `.hugo_build.lock` | Hugo 并发构建锁文件 |
| `README.md` | 主站专用开发和发布说明 |
| `newArticleProcess.md` | 新文章创建、同步和发布流程 |
| `publish-results.md` | 主站跨平台发布结果记录 |
| `SEO-百度收录丢失诊断报告.md` | 百度收录事故、robots/noindex、Nginx 和回归经验 |
| `9ROUTER_USAGE_TUTORIAL.zh-CN.md` | 9Router 中文教程源稿 |
| `layouts/_default/baseof.html` | 全站 `<head>`、非首页统一 title 后缀、canonical、OG、robots、页眉和可视面包屑基础模板 |
| `layouts/_default/article.html` | 显式 `layout: article` 的文章正文、导读和文章页结构 |
| `layouts/_default/tutorial.html` | 教程页结构 |
| `layouts/_default/list.html`、`page-list.html`、`archive-list.html` | 普通、分页和归档列表 |
| `layouts/_default/single.html`、`content-page.html`、`search.html` | 默认文章/独立页、通用内容页和搜索页 |
| `layouts/_default/topics.html`、`topic-detail.html`、`tag-detail.html` | 专题列表、专题详情和标签页 |
| `layouts/_default/rss.xml` | 合并新旧文章口径、按日期去重排序并输出最新 20 条 RSS |
| `layouts/index.html` | 首页模板 |
| `layouts/index.sitemap.xml` | 主站 Sitemap、真实日期与 noindex 排除逻辑；不输出低可信 changefreq/priority |
| `layouts/robots.txt` | 主站 robots 模板；必须与 `static/robots.txt` 同步 |
| `layouts/partials/article-guide.html` | 用 `keyPoints`/`keyFacts` 渲染结构化导读；未填写时回退原 description 导读 |
| `layouts/partials/article-faq.html` | 仅按真实 `faq` frontmatter 渲染可见问答，与 FAQPage 共用数据 |
| `layouts/partials/tutorial-howto.html` | 仅按显式 `howTo` frontmatter 渲染可见步骤概览，与 HowTo JSON-LD 共用步骤、说明和锚点 |
| `layouts/partials/breadcrumb-items.html` | 统一生成可视面包屑与 BreadcrumbList 共用的名称、URL 和当前页数据 |
| `layouts/partials/format-content-date.html` | 统一格式化 frontmatter 的字符串或 `time.Time` 日期，保留真实时区与毫秒 |
| `layouts/partials/json-ld.html` | Article、BreadcrumbList、按内容输出的 FAQPage/HowTo/ItemList、关于页 Person，以及作者/组织实体 |
| `layouts/partials/site-header.html` | 主站公共导航 |
| `layouts/partials/tools-resource.html` | 主站展示资料馆资源的卡片 |
| `layouts/partials/tools-url.html` | 资料馆 URL/归因辅助模板 |
| `layouts/_default/_markup/render-image.html` | Markdown 图片懒加载、异步解码和按尺寸清单输出真实宽高 |

### 10.3 主站脚本分类

- 内容与构建：`new-post.mjs`、`update-content.mjs`、`sync-site.mjs`、`import-hugo-tutorials.mjs`、`migrate-chinese-slugs.mjs`。
- 搜索推送：`baidu-push.mjs` 和 `seo-state/baidu-pushed.json`。
- 月度可见度：`scripts/seo-check/monthly-visibility-report.py` 只读聚合 Nginx 日志并合并人工观察；`test-monthly-visibility-report.py` 覆盖 Bot 分类、脱敏和观察数据校验；`seo-state/visibility/` 提供模板与月度操作说明。
- AI 导航：`scripts/ai-nav/update.py`、`scrape.py`、`recategorize.py`，输出到 `static/ai-nav/`。
- SEO 验收：`check-build.py` 检查构建产物；`simulate-nginx.py` 仿真路径行为；`check-slug-redirects.py` 验证旧 URL；`gen-nginx-test.py` 生成真实 Nginx 测试配置；`post-deploy-verify.py` 做线上复核。它们都位于 `scripts/seo-check/`。

## 11. 本地数据、上游和生成目录

| 路径 | 内容与注意事项 |
| --- | --- |
| `var/data/` | 本地 SQLite 数据库；默认 `tools.db`，不得公开 |
| `var/backups/` | `tools-backup` 的本地备份输出 |
| `var/storage/files/` | 私有上传文件，通过授权和内部路径交付，不直接暴露 |
| `var/smoke/` | 本地冒烟测试产生的数据和文件 |
| `var/tmp/` | Go 测试临时目录、OCR/解析依赖或其他本地工具临时文件；不是业务源码 |
| `var/upstream/HowToLiveBetter/` | 人生指南固定上游 checkout，遵守其内部 `AGENTS.md` 和许可证 |
| `var/upstream/curated/` | 各专题固定版本的上游仓库/资料，用于核查来源，不整仓公开 |
| `var/upstream/daily/` | 每日选题或构建所需的上游工作副本 |
| `var/upstream/release/` | 人生指南等上游发布附件 |
| `var/upstream/epub-latest-release.json` | 上游 EPUB Release 元数据 |
| `output/pdf/` | `build_topics.py` 生成的 `<slug>.pdf`，由导入器注册为私有交付文件 |
| `dist/` | 编译命令、隔离导入数据库和逐日发布包；可重建，不作为内容源 |
| `tmp/` | 临时 PDF、字体子集、预览和历史解包目录；不要引用为稳定输入 |
| `analysis_1991065489661771791/` | `all_answers_raw.json` 原始回答、`answers_clean.jsonl` 清洗结果、`fetch_meta.json` 抓取元数据、`sample_read.md` 抽样、`分析报告_骨架.md` 分析框架、`爆款素材.md` 素材整理 |
| `imgs/ai-use-cases/` | 上述 AI 使用场景专题的配图 |

## 12. 常用开发命令

### 12.1 本地启动资料馆

需要 Go 1.25 或兼容版本，不需要 MySQL、Java 或 CGO。首次启动在 PowerShell 设置独立随机秘密：

```powershell
$env:TOOLS_SESSION_SECRET = "替换为至少 32 位的随机秘密"
$env:TOOLS_CONFIG_ENCRYPTION_KEY = "替换为另一个至少 32 位的随机秘密"
$env:TOOLS_ADMIN_PASSWORD = "替换为至少 12 位的管理员密码"
$env:WECHAT_IDENTITY_SECRET = "替换为第三个至少 32 位的随机秘密"
$env:CODE_SECRET = "替换为第四个至少 32 位的随机秘密"
go run ./cmd/tools-server
```

打开 `http://127.0.0.1:8080/` 和 `http://127.0.0.1:8080/admin/`。首次创建管理员后可移除 `TOOLS_ADMIN_PASSWORD`；会话秘密和配置加密秘密必须稳定并安全备份。

### 12.2 构建与导入专题

专题构建需要 Python 3、ReportLab、fontTools 和微软雅黑中文字体，只在内容制作机运行。

```powershell
python scripts/build_topics.py
go run ./cmd/tools-topic-import
# 确认草稿和交付清单后才显式发布：
go run ./cmd/tools-topic-import -publish
```

同一 `versionLabel` 的 Markdown/PDF 校验和不同会拒绝导入，不能静默覆盖。审核后的内容变更必须同时更新 `versionLabel` 与 `versionDate`，导入器才会通过 `CreateVersion` 建立新版本；若只是更新内容，保留原 `publishedDate`。重复导入同一版本只登记为 `unchanged`，旧版本行和私有文件保留。

生产发布必须停止服务、备份 SQLite、使用单日审核清单导入并启动服务，由 Publisher 原子生成静态站点；不要直接改 `web/public/`。

### 12.3 导入人生指南

```powershell
go run ./cmd/tools-import -repo var/upstream/HowToLiveBetter -commit e2605d3e2242bd6216c9255192b8a8957a08c55a -assets var/upstream/release
```

### 12.4 测试与构建

```powershell
# Windows 若系统 Temp 拒绝测试二进制，可使用工作区临时目录：
$env:GOTMPDIR=(Resolve-Path var/tmp).Path
$env:TEMP=$env:GOTMPDIR
$env:TMP=$env:GOTMPDIR

go test -count=1 -p=1 ./...
go vet -p=1 ./...
go build -p=1 ./cmd/...
bash -n scripts/m0-preflight.sh
```

### 12.5 备份与清理

```powershell
go run ./cmd/tools-backup
go run ./cmd/tools-cleanup
```

备份默认进入 `var/backups/`。生产使用 `tools-backup.timer` 和 `tools-cleanup.timer`；不要把直接复制正在写入的数据库当作一致性备份。

### 12.6 Linux amd64 构建

```powershell
$env:CGO_ENABLED = "0"
$env:GOOS = "linux"
$env:GOARCH = "amd64"
go build -trimpath -o dist/tools-server ./cmd/tools-server
go build -trimpath -o dist/tools-backup ./cmd/tools-backup
go build -trimpath -o dist/tools-import ./cmd/tools-import
go build -trimpath -o dist/tools-cleanup ./cmd/tools-cleanup
go build -trimpath -o dist/tools-admin-password ./cmd/tools-admin-password
go build -trimpath -o dist/tools-topic-import ./cmd/tools-topic-import
```

## 13. 维护和排错入口

- 新增专题：先改 `content/topics/`，再运行 `scripts/build_topics.py`，最后走审核、隔离导入和生产发布。
- 修改公开页/canonical/Sitemap：看 `internal/publisher/`，不要改 `web/public/`。
- 修改资源、口令或交付：看 `internal/resource/`、`internal/auth/`、`internal/wechat/`、`internal/delivery/` 和 `internal/httpapi/`。
- 修改主站 SEO：先看 `improvSeoGeo.md` 的确认状态，再改 `jackssybinIndex/layouts/` 与对应检查脚本。
- 线上故障：先查 `docs/10-系统运维手册.md` 和 `linuxOper.md`，保留备份与回滚点。
- 每日发布核对：看 `dailyUpdatePlan.md`、`dailyUpdateLog.md` 和 `currentTask.md`。
- 双站链接和归因：看 `twoWebInteraction.md`，不要为 SEO 修改既有统计口径。

新增一级目录、命令、迁移、部署单元或长期文档时，请同步更新本 README，避免文件地图失效。
