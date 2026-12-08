# 主站与日拱资料馆双站互联实施手册

| 项目 | 内容 |
| --- | --- |
| 主站 | `https://jackssybin.cn`，Hugo 静态技术博客 |
| 资料馆 | `https://tools.jackssybin.cn`，静态公开页 + Go 动态服务 |
| 文档日期 | 2026-11-02 |
| 当前状态 | **待用户确认，尚未开始开发或部署** |
| 首轮目标 | 打通双向内容导航，并复用现有渠道统计验证下游下载转化 |
| 对应规划 | `currentTask.md` 第 14 节 |
| 主站操作依据 | `jackssybinMainWebOperator.md` 及 2026-11-02 同步的最新 `main` 源码 |

## 1. 手册用途与确认边界

本文把双站互联拆成可开发、可验收、可回滚的具体改动。用户确认第 13 节后，才进入源码修改和部署；在此之前不操作两个网站、公众号或服务器。

首轮坚持以下边界：

- 不修改域名、DNS、HTTPS 证书和 ICP 备案信息。
- 不修改任何 Nginx 配置，不操作 Hermes。
- 不修改公众号服务器 URL、Token、EncodingAESKey、AppID、原始 ID、二维码、口令和自动回复逻辑。
- 不新增 Java、MySQL、数据库表或数据库字段。
- 不直接编辑 `web/public/` 中的生成文件，不直接编辑服务器上的静态产物。
- 不开发新会员、支付、弹窗、强制关注或全站下载广告。
- 首轮不新增统计事件，复用现有 `from/channel`；缺少专题曝光和主站出站点击数据时，明确标记为统计边界。

## 2. 当前事实与开发前置条件

### 2.1 已确认的事实

- 主站首页、教程中心、专题中心、Linux 教程、Java/JVM 专题、AI/Agent 专题和代表文章目前均未发现资料馆链接。
- 主站已有公共导航、首页 Hero、教程卡片、专题推荐区和文章“推荐阅读”区域，可以复用现有视觉体系。
- 资料馆的普通公开页由 `internal/publisher/templates.go` 生成，六个精选专题由 `scripts/build_topics.py` 独立生成。
- 资料馆这两套生成器目前都没有“技术博客”公共回链，因此只改其中一套会造成页面不一致。
- 资料馆现有 `web/static/assets/site.js` 已支持读取并在会话中保留 `from/channel`，后台已能按渠道筛选后续漏斗事件。
- 主站已加载百度统计，但尚未确认存在针对资料馆链接的出站点击事件。

### 2.2 已确认的主站源码与发布方式

根据 `jackssybinMainWebOperator.md` 并对本地主站工程只读核对，已确认：

| 项目 | 实际情况 |
| --- | --- |
| 主站源码 | `D:\code\ai_codex_project\blog_wetchat_scan_project\jackssybinIndex` |
| 远端与基线 | `https://github.com/jackssybin/jackssybinIndex.git`；2026-11-02 同步至 `54013d99d3cdfdcc176f68ae851f91deb86c2ce3` |
| 分支与发布 | `main` 分支；推送后由 `.github/workflows/deploy-to-server.yml` 构建并部署 |
| 本地构建 | `pnpm build`，先执行 `pnpm sync:hugo`，再构建到 `public/` |
| 公共导航 | `layouts/partials/site-header.html` |
| 首页 Hero | `layouts/index.html` |
| 教程中心 | `content/generated/tutorials.md` + `layouts/_default/content-page.html` |
| 专题中心 | `content/generated/topics.md` + `layouts/_default/topics.html` |
| 专题详情 | `content/generated/topics/<slug>.md` + `layouts/_default/topic-detail.html` |
| Linux 教程首页 | `content/tutorials/linux/README.md` + `layouts/_default/tutorial.html` |
| 普通文章 | 对应 `content/articles/.../index.md` + `layouts/_default/article.html` |
| 自定义样式 | 优先追加到现有 `static/assets/hugo-bridge.css`，不重写全站样式 |
| 构建产物 | `public/`，只检查，不直接编辑或提交 |

`pnpm sync:hugo` 会重写 `data/home.json`、`data/topics.json` 和 `static/search-index.json` 等同步数据。双站推荐卡的长期配置放在对应内容的 front matter 中，不放在这些生成字段里。

### 2.3 开发前仍须处理的工作区与 CI 风险

1. 2026-11-02 已将远端最新 `main` 同步到新的独立运维目录，克隆后工作区干净。旧目录 `D:\code\ai_codex_project\blog_change` 及其中的未提交工作保持不动，不再作为本轮双站开发源码。
2. 因为 `pnpm build` 会写入同步数据，每次构建前仍须执行 `git status`，构建后审查生成文件 diff；不得把无关变化夹带进双站提交。
3. 主站本地 `hugo-bin` 与 CI 的 `hugo-version: latest` 可能不同。构建前记录 `pnpm exec hugo version`，部署时核对 Actions 的 Hugo 版本；出现非预期模板差异时停止发布，不在本任务中擅自升级依赖。
4. 主站 workflow 每次都会执行 **Sync nginx config and reload**，即使本次完全不修改 `deploy/nginx-jackssybin.conf`。该步骤还会删除旧的主站 Nginx 配置路径副本并 reload，且 `continue-on-error: true`。因此“配置内容不变”不等于“部署不会触碰 Nginx”。
5. 在未完成第 9.3 节的 Nginx 部署确认前，可以本地开发，但**不得推送 `main` 触发生产部署**。

## 3. 首轮完成后的用户路径

### 3.1 主站到资料馆

```text
主站首页/教程/专题/相关文章
  → 点击带 from=blog 和独立 channel 的资料馆链接
  → 公开专题阅读，确认内容是否适合
  → 点击“前往下载”
  → 走现有公众号关注、口令或 6 位配对流程
  → 自动登录并下载 Markdown/PDF
  → 后台按 channel 查看后续下载和交付事件
```

### 3.2 资料馆返回主站

```text
资料馆公共导航“技术博客”
  → 主站首页

资料馆技术专题“继续阅读实战教程”
  → 与该专题最相关的主站教程、专题或文章
  → 用户继续阅读主站原创内容
```

### 3.3 不在首轮改变的部分

- 人生指南、菜谱、小吃等生活内容不增加主站技术文章级推荐，只保留资料馆公共导航中的“技术博客”。
- 主站和资料馆不互相复制全文，不合并 Sitemap，不修改 canonical 归属。
- 资料馆到主站使用主站原始干净 URL，不增加无效统计参数。

## 4. 首轮改动总清单

| 端 | 数量 | 改动 |
| --- | --- | --- |
| 主站 | 2 个固定入口 | 全站顶部导航 1 个；首页 Hero 1 个 |
| 主站 | 7 个内容入口 | 教程中心、专题中心、Linux 教程、Linux 专题、Java/JVM 专题、AI/Agent 专题、微软 AI 入门文章 |
| 资料馆 | 1 个公共回链 | 两套页面生成器统一增加“技术博客” |
| 资料馆 | 5 个专题回链 | 命令行、JavaGuide、AI 入门、ML 入门、免费编程书单 |
| 两端 | 配套验证 | 构建、链接、移动端、SEO、渠道归因、现有下载链路、回滚 |

首轮共增加 **9 个主站到资料馆入口、6 个资料馆到主站入口**。公共导航一次配置会出现在多个页面，但按一个入口类型管理，不把它包装成“新增几百条推广链接”。

## 5. 主站端详细改动

### 5.1 BLOG-01：公共导航增加“日拱资料馆”

- **出现位置**：主站公共顶部导航，放在“教程中心”之后、“实时新闻”之前；如果主站源码的菜单顺序另有约束，以“靠近教程/专题”为准。
- **显示文案**：`日拱资料馆`。
- **目标 URL**：`https://tools.jackssybin.cn/?from=blog&channel=nav_persistent`。
- **链接行为**：普通同品牌导航，不强制新窗口，不添加 `nofollow`。
- **源码改动**：只修改 `layouts/partials/site-header.html`，在“教程中心”链接后加入一次，不逐篇文章添加。
- **HTML 注意**：在实际 HTML 属性中，`&` 必须输出为 `&amp;`，浏览器最终解析后的查询参数仍应是两个独立字段。
- **移动端**：导航已较密集，必须验证 360px 宽度下可打开、可点击、无横向溢出；优先复用现有换行/折叠机制，不通过隐藏其他核心菜单解决。

### 5.2 BLOG-02：首页 Hero 增加一个 CTA

- **出现位置**：首页 `.home-portal-hero` 现有的“进入教程中心、查看专题路线、每周精选、全站搜索”之后。
- **显示文案**：`查学习资料`。
- **目标 URL**：`https://tools.jackssybin.cn/?from=blog&channel=home_hero`。
- **处理方式**：首轮新增第 5 个入口，不删除现有 4 个入口，不另加通栏弹窗或第二个横幅。
- **源码改动**：只修改 `layouts/index.html` 中 `.home-portal-hero` 的现有按钮组。
- **样式**：复用现有 Hero 按钮样式；必要时只调整现有按钮组的响应式换行，不改全站主题。

### 5.3 主站内容推荐卡的统一结构

七个内容入口采用同一套轻量结构，避免每页临时写不同广告：

```text
标题：配套资料 / 离线学习资料
资料名称：具体专题名
一句说明：这份资料解决什么问题
CTA：查看专题 / 下载学习清单 / 查看精选书单
```

实现采用“内容 front matter 配置 + 一个公共 Hugo partial”：

```yaml
toolsResource:
  title: "免费编程书籍中文精选导航"
  description: "按学习主题精选可合法访问的编程书籍与课程入口。"
  url: "https://tools.jackssybin.cn/topics/free-programming-books-cn/?from=blog&channel=tutorial_index_books"
  cta: "查看精选书单"
```

- 新增 `layouts/partials/tools-resource.html`，统一输出标题、说明和 CTA；只有页面存在 `toolsResource` 时才显示。
- 各页面模板只在指定位置调用该 partial，未配置的页面保持原样。
- 推荐卡样式优先追加到 `static/assets/hugo-bridge.css`，复用现有卡片颜色和间距。
- front matter 中保存原始 `&`，Hugo 输出 HTML 属性时负责转义；最终 HTML 应出现 `&amp;`，不能手工写成 `&amp;amp;`。
- 不把推荐配置写入 `data/home.json` 或 `data/topics.json` 的同步字段，避免 `pnpm sync:hugo` 重写完成功能配置。

内容推荐卡是正常编辑推荐，不使用 `nofollow`，不自动弹出，不遮挡正文，不重复插入“推荐阅读”卡片列表。

### 5.4 BLOG-03：教程中心推荐免费编程书单

- **页面**：`https://jackssybin.cn/tutorials.html`。
- **源文件/模板**：`content/generated/tutorials.md` 增加 `toolsResource`；`layouts/_default/content-page.html` 在 `.Content` 后调用公共 partial。
- **插入位置**：教程中心介绍和现有教程系列卡片之后，页面侧栏/页脚之前。
- **资料名称**：`免费编程书籍中文精选导航`。
- **说明**：`按学习主题精选可合法访问的编程书籍与课程入口，附中文导览和 Markdown/PDF 离线版。`
- **CTA**：`查看精选书单`。
- **目标**：`https://tools.jackssybin.cn/topics/free-programming-books-cn/?from=blog&channel=tutorial_index_books`。

### 5.5 BLOG-04：专题中心推荐免费编程书单

- **页面**：`https://jackssybin.cn/topics.html`。
- **源文件/模板**：`content/generated/topics.md` 增加 `toolsResource`；`layouts/_default/topics.html` 在页面标题之后、`.topic-grid` 之前调用公共 partial。
- **插入位置**：专题中心标题之后、完整专题列表之前，只保留一个位置。
- **文案**：与 BLOG-03 相同。
- **目标**：`https://tools.jackssybin.cn/topics/free-programming-books-cn/?from=blog&channel=topic_index_books`。
- **去重原则**：同一页面只出现一次该书单推荐，不因多个模板叠加而出现两卡。

### 5.6 BLOG-05：Linux 教程推荐命令行专题

- **页面**：`https://jackssybin.cn/linux.html`。
- **源文件/模板**：`content/tutorials/linux/README.md` 增加 `toolsResource`；`layouts/_default/tutorial.html` 在 `.Content` 之后、教程分页 footer 之前调用公共 partial。
- **插入位置**：Linux 教程正文结束之后、上一篇/下一篇导航之前；模板条件确保其他 Linux 章节和其他教程系列不显示该卡。
- **资料名称**：`命令行的艺术：新手安全实践精选`。
- **说明**：`配合教程整理 Bash、管道、SSH 和故障排查学习顺序，附安全练习与离线清单。`
- **CTA**：`查看命令行实践清单`。
- **目标**：`https://tools.jackssybin.cn/topics/command-line-essentials/?from=blog&channel=tutorial_linux`。

### 5.7 BLOG-06：Linux 运维专题推荐命令行专题

- **页面**：`https://jackssybin.cn/topics/linux-ops.html`。
- **源文件/模板**：`content/generated/topics/linux-ops.md` 增加 `toolsResource`；`layouts/_default/topic-detail.html` 统一按参数输出。
- **插入位置**：专题介绍/推荐阅读顺序之后、完整文章列表之前。
- **文案**：与 BLOG-05 相同。
- **目标**：`https://tools.jackssybin.cn/topics/command-line-essentials/?from=blog&channel=topic_linux_ops`。

### 5.8 BLOG-07：Java/JVM 专题推荐 JavaGuide 路线

- **页面**：`https://jackssybin.cn/topics/java-jvm.html`。
- **源文件/模板**：`content/generated/topics/java-jvm.md` 增加 `toolsResource`；复用 `topic-detail.html` 的条件输出。
- **插入位置**：专题介绍/推荐阅读顺序之后、完整文章列表之前。
- **资料名称**：`JavaGuide 精选学习路线：基础到面试实战`。
- **说明**：`把 Java 基础、集合、并发、JVM、MySQL 和 Redis 拆成学习主线，配合本站文章查漏补缺。`
- **CTA**：`查看 Java 学习路线`。
- **目标**：`https://tools.jackssybin.cn/topics/javaguide-roadmap/?from=blog&channel=topic_java_jvm`。

### 5.9 BLOG-08：AI/Agent 专题只推荐 AI 入门导览

- **页面**：`https://jackssybin.cn/topics/ai-agent.html`。
- **源文件/模板**：`content/generated/topics/ai-agent.md` 增加 `toolsResource`；复用 `topic-detail.html` 的条件输出。
- **插入位置**：专题介绍/推荐阅读顺序之后、完整文章列表之前。
- **资料名称**：`AI For Beginners：12 周课程中文学习导览`。
- **说明**：`先建立 AI 基础与学习顺序，再阅读本站 Agent、本地模型和开源项目实战。`
- **CTA**：`查看 AI 入门路线`。
- **目标**：`https://tools.jackssybin.cn/topics/ai-for-beginners-guide/?from=blog&channel=topic_ai_agent`。
- **限制**：首轮不在该页同时推荐 ML 入门，避免两个相似 CTA 分散选择。

### 5.10 BLOG-09：微软 AI 入门文章增加精准配套入口

- **页面**：`https://jackssybin.cn/articles/2026/07/31/microsoft-ai-for-beginners.html`。
- **源文件/模板**：`content/articles/2026/07/31/microsoft-ai-for-beginners/index.md` 增加 `toolsResource`；`layouts/_default/article.html` 在正文之后、标签之前调用公共 partial。
- **插入位置**：文章正文结束之后、标签和“推荐阅读”之前。
- **资料名称**：`AI For Beginners：12 周课程中文学习导览`。
- **说明**：`将本文介绍的课程整理为先修准备、12 周学习顺序、原课链接和作品验收清单。`
- **CTA**：`查看配套中文导览`。
- **目标**：`https://tools.jackssybin.cn/topics/ai-for-beginners-guide/?from=blog&channel=article_ms_ai_beginners`。
- **实现方式**：只在这篇强相关文章调用推荐组件，不把相同卡片批量注入所有 AI 文章。

### 5.11 主站文件改动汇总

| 文件 | 首轮改动 |
| --- | --- |
| `layouts/partials/site-header.html` | BLOG-01 公共导航 |
| `layouts/index.html` | BLOG-02 首页 Hero |
| `layouts/partials/tools-resource.html` | 新增统一推荐卡 partial |
| `layouts/_default/content-page.html` | 支持教程中心的条件推荐卡 |
| `layouts/_default/topics.html` | 支持专题中心的条件推荐卡 |
| `layouts/_default/topic-detail.html` | 支持三个专题详情的条件推荐卡 |
| `layouts/_default/tutorial.html` | 只输出 Linux 首页配置的推荐卡 |
| `layouts/_default/article.html` | 只输出指定文章配置的推荐卡 |
| `static/assets/hugo-bridge.css` | 推荐卡及必要的响应式样式 |
| 7 个对应内容 Markdown | 在 front matter 中分别配置 BLOG-03 至 BLOG-09 |

不需要修改 `hugo.toml`、`data/home.json`、`data/topics.json`、`deploy/nginx-jackssybin.conf` 或任何文章 URL。`pnpm build` 产生的同步数据变化要单独审查，不能把无关变化夹带进本次提交。

## 6. 资料馆端详细改动

### 6.1 TOOLS-01：所有公开页面增加“技术博客”

- **显示文案**：`技术博客`。
- **目标 URL**：`https://jackssybin.cn/`。
- **位置**：公共导航中“全部资料”之后；“人生指南”存在时，可保持“全部资料 / 人生指南 / 技术博客”的顺序。
- **链接行为**：普通导航，不添加 `nofollow`，不携带主站当前无法消费的查询参数。

必须同时修改两个生成入口：

| 文件 | 改动 |
| --- | --- |
| `internal/publisher/templates.go` | 修改公共 `site-header`，覆盖首页、资源列表、资源详情、下载页、人生指南及章节等由 Publisher 生成的页面 |
| `scripts/build_topics.py` | 修改精选专题 HTML 的公共 `site-header`，覆盖六个独立专题模板 |

配套要求：

- 在 `internal/publisher/publisher_test.go` 增加或调整断言，证明 Publisher 输出包含正确的主站链接。
- 构建精选专题后检查六个 HTML 均包含同一公共回链。
- 不手工修改 `web/public/`，不单独修改 `web/static/topics/` 来替代源模板修改。
- 后台管理页不属于公开内容导航，首轮不增加该链接。

### 6.2 专题回链使用配置，不写死在六个 HTML 产物中

在 `content/topics/manifest.json` 的五个技术专题中增加可选配置，例如：

```json
"relatedBlog": {
  "title": "继续阅读：Linux 开发者基础命令教程",
  "description": "回到主站，按章节继续学习文件系统、权限、Git、Shell 和部署实战。",
  "url": "https://jackssybin.cn/linux.html",
  "cta": "前往技术博客"
}
```

`scripts/build_topics.py` 只在该配置存在时输出“继续阅读实战教程”模块；未配置的生活专题和人生指南不输出内容级回链。模块放在专题正文和下载区之后，避免比“前往下载”更抢占注意力。

该配置只控制公开专题 HTML，不进入资源数据库，不改变 Markdown/PDF 内容，不改变上游来源和许可说明，也不需要修改 `cmd/tools-topic-import` 的资源字段。

### 6.3 TOOLS-02 至 TOOLS-06：五个专题的精确回链

| 编号 | 资料馆专题源目录 | 回链标题/说明方向 | 主站目标 |
| --- | --- | --- | --- |
| TOOLS-02 | `content/topics/command-line-essentials/` | 继续学习 Linux 命令、权限、Git、Shell 与部署实战 | `https://jackssybin.cn/linux.html` |
| TOOLS-03 | `content/topics/javaguide-roadmap/` | 继续阅读本站 Java 与 JVM 原创实战文章 | `https://jackssybin.cn/topics/java-jvm.html` |
| TOOLS-04 | `content/topics/ai-for-beginners-guide/` | 返回主站查看微软 AI 入门课程的介绍与评测 | `https://jackssybin.cn/articles/2026/07/31/microsoft-ai-for-beginners.html` |
| TOOLS-05 | `content/topics/ml-for-beginners-guide/` | 继续阅读 AI、Agent 与本地模型项目实战 | `https://jackssybin.cn/topics/ai-agent.html` |
| TOOLS-06 | `content/topics/free-programming-books-cn/` | 回到主站按 MySQL、Spring Boot、Netty、Linux 系列系统学习 | `https://jackssybin.cn/tutorials.html` |

专题正文中的外链目前会由现有构建器使用 `target="_blank" rel="noopener noreferrer"`；首轮沿用该安全行为，不另写 JavaScript。公共导航是否新窗口不影响统计，也不作为转化目标。

## 7. 渠道链接与统计手册

### 7.1 首轮渠道总表

所有主站到资料馆链接统一使用 `from=blog`，只允许使用下表中的首轮 `channel`，避免同一位置出现多个名字：

| 编号 | 主站位置 | `channel` |
| --- | --- | --- |
| BLOG-01 | 公共顶部导航 | `nav_persistent` |
| BLOG-02 | 首页 Hero | `home_hero` |
| BLOG-03 | 教程中心 | `tutorial_index_books` |
| BLOG-04 | 专题中心 | `topic_index_books` |
| BLOG-05 | Linux 教程 | `tutorial_linux` |
| BLOG-06 | Linux 运维专题 | `topic_linux_ops` |
| BLOG-07 | Java/JVM 专题 | `topic_java_jvm` |
| BLOG-08 | AI/Agent 专题 | `topic_ai_agent` |
| BLOG-09 | 微软 AI 入门文章 | `article_ms_ai_beginners` |

这些值只包含小写字母、数字和下划线，符合现有脚本的长度与字符白名单。不要额外添加 `utm_source`、中文渠道名或随机参数。

### 7.2 后台查看方法

1. 登录 `https://tools.jackssybin.cn/admin/`。
2. 打开“增长与交付漏斗”。
3. 选择开始/结束日期，入口填写 `blog`，渠道填写上表中的一个值。
4. 分别记录资源访问、下载点击、验证提示、配对、登录、文件交付或网盘打开。
5. 公众号净增粉到公众号后台单独核对；网盘有效拉新和收入到对应平台后台核对。

### 7.3 首轮不能从现有系统得出的指标

- 公共专题页没有独立 `topic_view`，所以无法只靠现有后台计算“主站链接曝光 → 专题访问”的完整转化率。
- 主站尚未确认出站点击事件，所以不能把资料馆后续事件反推成主站按钮展示量或点击量。
- 资料馆到主站的回链效果先看主站百度统计的来源和 landing page 变化；首轮不新增跨站用户标识，不跨域共享 Cookie。
- 同一浏览器会话中的 `from/channel` 会保留用于后续事件，因此测试不同渠道时使用新的浏览器会话，或通过新的带参数链接明确覆盖后再测。

如果后续确实需要完整 CTR，再单独立项增加主站出站点击事件或资料馆 `topic_view`，不在首轮暗中扩大统计范围。

## 8. 本地开发顺序

### 第 0 步：确认与冻结范围

- 用户确认第 13 节后才开始。
- 建立本次变更清单，只包含第 4 节的 9+6 入口及必要测试。
- 记录主站和资料馆当前公开 URL 清单、canonical、Sitemap URL 集和关键页面截图，作为对照。

### 第 1 步：同步最新主站并准备构建环境

- 进入 `D:\code\ai_codex_project\blog_wetchat_scan_project\jackssybinIndex`，先执行 `git status --short` 和相关 `git diff`；不得执行 `git reset --hard`、`git clean -fd` 或覆盖现有文件。
- 确认当前分支为 `main`，执行 `git pull --ff-only` 同步 `origin/main`；如果已有本地修改，先确认归属并保留，不能直接覆盖。
- 旧目录 `D:\code\ai_codex_project\blog_change` 不参与本轮构建或提交。
- 执行 `pnpm install` 前检查 `package.json`/锁文件已有改动；不为双站链接新增 npm 依赖。
- 记录 `node --version`、`pnpm --version`、`pnpm exec hugo version`，并与 CI 构建环境对照。

### 第 2 步：先完成资料馆本地改动

1. 修改 `internal/publisher/templates.go` 的公共导航。
2. 修改 `scripts/build_topics.py` 的专题公共导航和可选 `relatedBlog` 渲染。
3. 修改 `content/topics/manifest.json` 中五个技术专题的回链配置。
4. 更新 `internal/publisher/publisher_test.go` 的必要断言。
5. 不修改资源数据库、下载文件、来源许可和公众号配置。

资料馆本地构建与测试使用现有工具链：

```powershell
python scripts/build_topics.py
go test -vet=off -p=1 ./...
go vet -p=1 ./...
go build ./cmd/...
```

检查六个专题 HTML、Publisher 生成页面和原有资源详情；构建失败时不进入主站改动或部署。

### 第 3 步：完成主站本地改动

1. 修改 `layouts/partials/site-header.html` 加入 BLOG-01，修改 `layouts/index.html` 加入 BLOG-02。
2. 新增 `layouts/partials/tools-resource.html`，按第 5 节的真实文件映射接入 BLOG-03 至 BLOG-09。
3. 在七个对应内容文件的 front matter 中增加 `toolsResource`，不改文章 URL、正文主题或 `topicSlug`。
4. 只在 `static/assets/hugo-bridge.css` 追加必要样式，不改变现有推荐文章逻辑。
5. 执行 `pnpm build` 和 `pnpm dev`，检查 `public/` 及本地预览；`public/` 不纳入提交。
6. 构建后再次检查 `data/home.json`、`data/topics.json`、`static/search-index.json` 的 diff。只保留本次内容同步确实需要的部分；无关或来源不明的变化不得提交，也不得用还原命令误伤用户已有修改。

### 第 4 步：两端联合本地验收

- 对照第 7 节逐个检查实际 HTML 中的 `href`，确保 `from` 和 `channel` 没有被 Hugo/Markdown 合并或转义错误。
- 检查资料馆五个专题的 `relatedBlog` 与主站目标一一对应。
- 用本地浏览器检查导航、推荐卡、下载按钮和返回主站路径。
- 确认两站 canonical 仍是各自不带追踪参数的规范 URL，Sitemap URL 集没有新增跟踪链接。
- 所有本地检查通过后，才准备生产部署。

## 9. 生产部署顺序

### 9.1 通用安全要求

- 所有服务器命令先写入 `linuxOper.md`，执行后补时间和结果；密钥、Token、密码不写入文档。
- 部署前记录 Nginx、`tools.service`、Hermes 和资料馆健康接口的只读状态。
- 使用现有 SQLite 在线备份工具备份资料馆数据库，并备份当前二进制、`web/static` 和公开静态产物。
- 主站记录部署前 commit 和线上静态版本；主站正常发布走 GitHub Actions，不手工向 `/var/www/jackssybin/` 上传 HTML。
- 本次不修改任何 Nginx 配置内容，不操作 Hermes；但主站现有 CI 会自动同步并 reload Nginx，必须先通过第 9.3 节的部署闸门。

### 9.2 先发布资料馆

1. 上传经过测试的资料馆二进制和 `web/static` 源资产到本次新版本目录。
2. 保留上一版文件和备份，不直接删除旧版本。
3. 按现有运维手册切换并重启 `tools.service`，由启动/发布流程生成公开产物。
4. 本次没有资源文件或数据库内容变更，不需要重新运行专题导入器，不需要重新上传 Markdown/PDF。
5. 检查 `/api/health/ready`、首页、资源详情、人生指南、六个专题和下载页。
6. 验证 TOOLS-01 至 TOOLS-06 后再发布主站；若失败，先按第 11 节回滚资料馆。

### 9.3 再发布主站

**先通过 Nginx 部署闸门，再允许 `git push origin main`：**

1. 本次提交不得包含 `deploy/nginx-jackssybin.conf` 变化，但必须认识到现有 workflow 仍会执行 `scp`、`sudo cp`、删除 `/etc/nginx/conf.d/jackssybin.conf` 及其 `.bak.*` 副本、建立 symlink、`nginx -t` 和 reload。
2. 如果用户允许沿用这套现有行为，先把只读核查命令写入 `linuxOper.md`，再比较本地 `deploy/nginx-jackssybin.conf` 与服务器 `/etc/nginx/sites-available/jackssybin.conf` 的 SHA-256。若内容不一致，停止，不用本次内容发布覆盖未知服务器配置。
3. 即使哈希一致，也只有用户明确允许“按现有 workflow 同步、清理旧副本并 reload”后才能部署；此前“除 tools 配置外不动其他 Nginx 配置”的限制仍然优先，不能由助手自行视为已放宽。
4. 如果用户不允许上述行为，则停止主站生产发布，另行确认内容专用、可审计且跳过 Nginx 同步的部署方案。不得擅自修改 workflow，也不得改为手工覆盖服务器 HTML 来绕过限制。

**闸门通过后的标准 GitHub Actions 发布：**

1. 精确暂存第 5.11 节文件及经审查确属本次的同步数据，执行 `git diff --cached --check` 和 `git diff --cached`，确认没有用户其他工作、`public/`、临时文件或 Secrets。
2. 提交并推送 `main`，打开 GitHub Actions 的 **Deploy to Server**，不能只看 push 成功。
3. 依次核对依赖安装、hot news/AI 导航刷新、`pnpm sync:hugo`、Hugo 构建和 **Deploy dist to server**。这些自动步骤可能更新热点等内容，部署后也要抽查相关模块。
4. 单独展开 **Sync nginx config and reload** 日志；该步骤 `continue-on-error: true`，workflow 总体绿色不能替代此项核查。
5. 检查 **Verify robots.txt contains sitemap** 和 **Verify legacy slug redirects**；失败时按回滚/故障流程处理，不把构建成功当作业务验收成功。
6. 线上检查 BLOG-01 至 BLOG-09，确保所有资料馆目标返回成功且页面布局正常，再做一次真实浏览器渠道验收。

## 10. 验收清单

### 10.1 链接与内容验收

| 验收项 | 通过标准 |
| --- | --- |
| BLOG-01 | 首页、教程页、专题页、文章页的公共导航均有“日拱资料馆”，目标参数完全一致 |
| BLOG-02 | 首页 Hero 只新增一个“查学习资料”，原有四个入口仍可用 |
| BLOG-03/04 | 教程中心和专题中心各只有一张书单推荐卡，渠道各自正确 |
| BLOG-05/06 | Linux 两个页面均进入命令行专题，但渠道能区分来源 |
| BLOG-07 | Java/JVM 专题只新增 JavaGuide 路线推荐 |
| BLOG-08 | AI/Agent 专题首轮只推荐 AI 入门，不同时出现 ML 推荐卡 |
| BLOG-09 | 只确认指定微软 AI 文章出现精准配套卡，没有批量注入其他文章 |
| TOOLS-01 | Publisher 页面和六个独立专题均有“技术博客”，后台页不强制添加 |
| TOOLS-02 至 06 | 五个技术专题各有且只有一个正确回链；菜谱专题没有技术内容回链卡 |
| 文案与权利 | 不夸大为官方课程，不复制主站全文，原有来源、Commit 和许可说明保持完整 |

### 10.2 技术与体验验收

- 所有新增目标 URL 返回成功，无 404、错误跳转、混合内容或错误域名。
- 在 360px、768px 和桌面宽度检查导航与推荐卡，无横向滚动、遮挡、文字截断或按钮无法点击。
- 带 `from/channel` 打开资料馆时，canonical 仍为不带查询参数的资料馆规范 URL。
- 主站 canonical、RSS、Sitemap、搜索和原有推荐阅读仍正常；两站 Sitemap 不互相加入对方 URL。
- 主站首页、原有教程和文章正文内容无意外变化；资料馆原有 8 个资源及下载入口仍可访问。
- Nginx、tools 和 Hermes 保持部署前的可用状态；资料馆健康接口正常。

### 10.3 真实渠道验收

1. 使用新的浏览器会话，从主站一个测试入口点击，不能直接粘贴裸 URL 代替。
2. 确认落地地址包含预期 `from=blog` 和唯一 `channel`。
3. 进入对应资源详情并点击下载，按现有公众号流程完成一次配对和文件交付。
4. 在资料馆后台按该渠道筛选，确认后续事件有记录。
5. 再从资料馆点击“继续阅读实战教程”，确认回到预期主站页面。
6. 公众号净增粉仍以公众号后台为准，本次只验证网站漏斗，不宣称一次测试证明拉新效果。

## 11. 回滚手册

### 11.1 主站出现问题

- 优先 `git revert <本次提交SHA>` 并重新走主站 GitHub Actions，不用强制推送，不直接手工改 `/var/www/jackssybin/`。
- 回滚提交只包含本次双站改动，不能把用户同期其他提交一起 revert。
- 回滚同样会触发主站现有 Nginx 同步和 reload，因此第 9.3 节闸门仍适用；未获允许时按单独确认的应急内容恢复方案执行。
- 主站回滚不需要修改资料馆或公众号，也不需要删除已经产生的合法分析事件。
- 回滚后检查 Actions 的部署、Nginx 步骤和旧 URL 抽查，再检查首页、教程、专题、文章和搜索。

### 11.2 资料馆出现问题

- 恢复上一版二进制和 `web/static`，按现有运维流程重启并重新生成公开产物。
- 本次没有数据库迁移，不能用恢复旧数据库覆盖部署后新产生的合法业务事件；只有数据库本身被确认损坏时才按独立恢复预案处理。
- 回滚后检查首页、资源、专题、公众号回调、配对和文件交付。

### 11.3 回滚顺序

如果两端都需要回滚，先撤主站新增入口，再处理资料馆，避免用户继续进入异常页面。任何服务器回滚命令仍先记录到 `linuxOper.md`，不通过修改其他 Nginx 配置“临时绕开”，也不绕过主站 CI 部署闸门。

## 12. 上线后的运营节奏

- **上线前**：整理最近 7 天基线；没有数据时标记为缺失，不补造。
- **上线后 7 天**：检查所有渠道是否有异常 404、布局投诉或下载失败，先修正确性。
- **上线后 14 天**：按渠道比较下载点击、配对和交付，识别高相关内容位置。
- **上线后 30 天**：结合主站百度统计、资料馆漏斗和公众号净增粉，决定是否扩展到另外 10 篇高相关文章。
- **扩展原则**：只复制“内容匹配且下游交付较好”的模式，不因为导航存在就批量给所有文章加下载卡。
- **统计不足时**：先承认无法计算曝光 CTR，再决定是否单独开发出站点击或专题访问事件。

第二轮的 10 篇文章扩展、新统计事件和联合内容发布不在本次首轮开发范围内。

## 13. 实施确认与本地结果

用户已于 2026-11-02 回复“按手册确认开发”，以下范围已确认：

- [x] 同意首轮做 9 个主站入口和 6 个资料馆回链，不扩大为全站文章批量插入。
- [x] 同意主站导航新增“日拱资料馆”，首页 Hero 新增第 5 个“查学习资料”，保留原有四个入口。
- [x] 同意 AI/Agent 专题首轮只推荐 AI 入门；ML 入门仅从资料馆侧回链，不在主站同页增加第二个 CTA。
- [x] 同意资料馆通过 `manifest.json` 的可选 `relatedBlog` 配置生成回链，不改数据库和下载文件。
- [x] 同意首轮不新增统计事件，只验证现有 `from/channel` 的下游漏斗。
- [x] 同意不修改 Nginx 配置内容、Hermes、公众号服务器配置和域名；主站现有 CI 的 Nginx 同步/reload 行为按第 9.3 节单独确认，未确认前不推送生产。
- [x] 已知晓主站源码为 `D:\code\ai_codex_project\blog_wetchat_scan_project\jackssybinIndex`，使用最新 `main`；旧 `blog_change` 目录保持不动，不再作为本轮开发源码。
- [x] 同意主站按第 5.11 节的真实文件清单实施，推荐配置放 front matter，不修改生成数据来保存长期配置。

本地开发确认不等于允许主站 Nginx 同步；生产发布前必须明确选择第 9.3 节的处理方式。

### 13.1 本地实施结果（2026-11-02）

- **本地阶段：两端的开发和验证均已完成。**主站仍未提交、未推送、未部署；资料馆后续生产发布结果见第 13.2 节。
- 资料馆已完成 1 个公共“技术博客”回链和 5 个 `relatedBlog` 精准回链；专题构建、Python 语法检查、HTML 链接校验以及 `go vet -p=1 ./...`、`go build -p=1 ./cmd/...`、`go test -vet=off -p=1 ./...` 均通过。
- 主站已完成公共导航、首页 Hero 和 7 个内容推荐卡；`corepack pnpm build` 与 `python scripts/seo-check/check-build.py public` 均通过。构建使用本机 Extended Hugo，依赖安装阶段 `hugo-bin` 的 GitHub 下载曾超时，不影响本次已完成的构建验证。
- 主站 9 个入口已逐一解析验证：公共导航与首页 Hero 各 1 个，7 个推荐卡只出现在指定页面，普通页面没有推荐卡；`from=blog`、唯一 `channel` 和无追踪参数的 canonical 均正确。
- 已用真实 Chromium 检查 1440px、768px 和 360px 视口，目标推荐卡与首页均未出现横向溢出。
- 主站构建同步产生的 `data/home.json`、`data/topics.json`、`static/search-index.json` 无关差异已还原，长期推荐配置只保留在 front matter。
- 资料馆已按第 9.2 节发布；主站在第 9.3 节 Nginx 同步/reload 闸门获得单独许可前，不得推送 `main` 触发生产部署。

### 13.2 资料馆生产发布结果（2026-11-02）

- **资料馆侧 6 个回链已上线并完成公网验收；主站后续发布结果见第 13.3 节。**
- 发布前 Nginx、tools.service、Hermes 和健康接口均正常；已完成 SQLite 在线备份，并留存旧二进制、`web/static` 和公开静态产物。服务器命令与备份位置见 `linuxOper.md` 第 35 节。
- 仅替换资料馆二进制、专题样式和 6 个专题 HTML 并重启 `tools.service`；未重新导入专题，未修改数据库内容、公众号配置、主站或任何 Nginx 配置。
- 首页与 6 个专题均有公共“技术博客”；5 个指定专题各有且只有一个正确精准回链，菜谱专题没有技术推荐卡。canonical、链接安全属性、主站目标、后台和人生指南下载页均通过公网检查。
- 真实 Chromium 的 1440px、768px、360px 生产页面检查均无横向溢出。
- 发布后 Nginx、tools.service、Hermes 均正常，tools Nginx 配置 SHA-256 与部署前一致；未执行回滚。
- 从主站发起 `from/channel` 的验收在主站上线后执行，结果见第 13.3 节；公众号配对和后台渠道归因不能由浏览器落地成功代替。

### 13.3 主站生产发布结果（2026-11-02）

- 主站提交 `373b33edb7227e661652a59e76e8a8db7f326535` 已推送到 `main`，GitHub Actions 运行 `41408254735` 全部成功；静态部署、Nginx 同步/reload、robots Sitemap 和旧 URL 301 抽查均成功。
- 推送前已确认远端主站 Nginx 配置与 Git blob 的 LF 内容 SHA-256 完全一致；Windows 工作区差异仅为 CRLF 换行。发布后 Nginx、tools.service、Hermes 和双站健康访问正常，tools Nginx 配置未变。
- **主站 9 个入口已全部上线。**公共导航、首页 Hero、7 张精准推荐卡、普通文章排除、独立 `from/channel` 和无追踪参数 canonical 均通过公网检查。
- 真实 Chromium 已从主站 Linux 运维专题点击进入命令行专题，落地 URL 正确保留 `from=blog&channel=topic_linux_ops`；1440px、768px、360px 页面无横向溢出。
- **首轮双站互联部署完成。**公众号配对、文件交付和后台渠道归因查询未在本次重复执行，后续按运营验收单独核对，不把本次点击测试当作拉新或转化证据。
