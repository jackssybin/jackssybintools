# 网站与机器操作手册

本文用于维护 `jackssybin.cn`。本站是 Hugo 静态网站：在本地修改 Markdown、模板和静态资源，提交到 GitHub 后，由 GitHub Actions 构建并同步到 Linux 服务器的 Nginx 站点目录。

## 1. 先记住这些原则

1. **文章内容只改 `content/`，不要直接改 `public/`。** `public/` 是构建产物，下次构建或部署会被覆盖。
2. **不要直接改服务器 `/var/www/jackssybin/` 中的网页。** 自动部署使用 `--delete`，手工修改可能在下一次部署时丢失。
3. **已上线文章的 URL 默认不变。** 改文件名不一定会改 URL，但修改 front matter 的 `url` 会改变线上地址；确需修改时必须保留旧地址的 301 跳转。
4. **先本地构建，再提交发布。** 至少执行一次 `pnpm build`，并检查 `git diff`。
5. **不要提交密钥。** SSH 私钥、服务器密码和 token 只能放在本机安全配置或 GitHub Secrets 中。
6. **谨慎使用 `git add .`。** 工作区可能有其他人的修改，提交前按文件核对并精确暂存。

## 2. 网站结构与修改入口

项目根目录就是 Hugo 站点根目录。

| 目录或文件 | 用途 | 常见操作 |
| --- | --- | --- |
| `content/articles/` | 普通文章 Markdown | 新增、修改、下架文章 |
| `content/tutorials/` | 系列教程 Markdown | 新增教程系列、章节和调整顺序 |
| `content/generated/` | 专题、标签、归档、导航等内容页 | 新增专题入口、标签入口、月度归档 |
| `static/images/` | 文章图片 | 新增或替换图片 |
| `static/assets/` | 全站 CSS、JavaScript、字体 | 修改样式和前端交互 |
| `layouts/` | Hugo 页面模板 | 修改页面结构和展示逻辑 |
| `layouts/partials/site-header.html` | 全站头部与顶部导航 | 新增、删除、调整导航入口 |
| `data/home.json` | 首页及列表数据 | 由同步脚本更新大部分字段 |
| `data/topics.json` | 专题元数据及专题文章数据 | 维护专题名称、简介、排序等 |
| `static/search-index.json` | 站内搜索索引 | 执行 `pnpm sync:hugo` 自动更新 |
| `hugo.toml` | 站点名称、URL、SEO 等 Hugo 配置 | 修改全站配置 |
| `scripts/` | 新建文章、同步数据、抓取新闻等脚本 | 修改自动化流程 |
| `deploy/nginx-jackssybin.conf` | 线上 Nginx 配置源文件 | 配置旧 URL 跳转、服务器响应规则 |
| `.github/workflows/deploy-to-server.yml` | 构建和部署流程 | 修改 CI/CD |
| `public/` | Hugo 构建产物 | 只检查，不手工编辑 |

### 2.1 当前脚本的自动同步范围

`pnpm sync:hugo` 会扫描 `content/**/*.md`，并更新：

- `data/home.json` 中的文章、教程、首页最近更新等数据；
- `data/topics.json` 中各专题的文章列表、标题和数量；
- `static/search-index.json`；
- 如果存在 `static/hot-news.json`，同步到 `data/hot-news.json`。

它**不会自动新建**标签页、月度归档页、专题入口页或教程中心介绍卡片。这些页面仍需按后文手工维护。

## 3. 本地机器准备

以下命令默认在 Windows PowerShell 中执行，项目目录为：

```powershell
Set-Location D:\code\ai_codex_project\blog_wetchat_scan_project\jackssybinIndex
```

### 3.1 所需软件

- Git；
- Node.js 22、23 或 24，CI 使用 Node.js 22；
- pnpm 10.33.0；
- Python 3.12，仅在维护 AI 导航采集脚本时需要；
- 一个支持 Markdown 和 YAML 的编辑器，例如 VS Code。

检查环境：

```powershell
git --version
node --version
pnpm --version
pnpm exec hugo version
```

首次拿到项目或依赖发生变化时安装依赖：

```powershell
pnpm install
```

CI 使用 `pnpm install --frozen-lockfile`。如果 `package.json` 与 `pnpm-lock.yaml` 不一致，CI 会失败，因此本地修改依赖后必须一起提交锁文件。

### 3.2 每次开始工作前

```powershell
git status
git pull --ff-only
```

如果 `git status` 显示已有修改，先确认这些修改属于谁、是否需要保留。不要在未确认时执行 `git reset --hard`、`git clean -fd` 或覆盖他人文件。

## 4. 本地预览与构建

### 4.1 开发预览

```powershell
pnpm dev
```

该命令会先同步数据，再启动 Hugo 开发服务器。浏览器访问：

```text
http://127.0.0.1:1313/
```

停止预览：在运行命令的终端按 `Ctrl+C`。

### 4.2 正式构建

```powershell
pnpm build
```

该命令等价于先执行 `pnpm sync:hugo`，再执行带压缩和清理目标目录参数的 Hugo 构建。产物位于 `public/`。

### 4.3 只启动预览服务

```powershell
pnpm preview
```

`pnpm preview` 不会先同步数据。文章或元数据刚发生变化时，优先使用 `pnpm dev`，或先执行 `pnpm sync:hugo`。

### 4.4 内容更新命令的区别

```powershell
pnpm update-content
```

该命令会依次抓取实时新闻、同步 Hugo 数据并构建网站。只修改普通文章时通常使用 `pnpm build` 即可，不必额外抓取新闻。

## 5. 新增普通文章

### 5.1 创建文章骨架

```powershell
pnpm new-post "文章标题"
```

脚本会生成：

```text
content/articles/yyyy/MM/dd/slug.md
```

中文标题默认转成无声调拼音 slug。建议显式指定简短、稳定、可读的小写英文 slug：

```powershell
$env:POST_SLUG = "my-new-post"
pnpm new-post "我的新文章"
Remove-Item Env:POST_SLUG
```

slug 只使用小写英文字母、数字和连字符。不要带空格、中文、斜杠或 `.html`。

脚本使用独占创建方式；如果同一路径已存在，不会覆盖旧文章。

### 5.2 完善 front matter

打开新建文件，将开头的元数据补充完整：

```yaml
---
title: "我的新文章"
slug: "my-new-post"
url: "/articles/2026/11/01/my-new-post.html"
date: "2026-11-01"
lastmod: "2026-11-01"
description: "用一到两句话说明本文解决的问题和读者能获得什么。"
tags: ["Hugo", "博客"]
topic: "工具、效率与博客建设"
topicSlug: "tools-blog"
layout: article
contentType: article
draft: false
---
```

字段说明：

| 字段 | 是否必需 | 说明 |
| --- | --- | --- |
| `title` | 是 | 文章标题，同时进入首页、搜索和 RSS |
| `slug` | 建议保留 | 与文件名和 URL 中的 slug 保持一致 |
| `url` | 是 | 线上永久地址；新文章脚本已生成，不要随意改 |
| `date` | 是 | 发布日期，影响文章排序和归档 |
| `lastmod` | 建议 | 最后一次实质修改日期 |
| `description` | 是 | 摘要和 SEO 描述，不要长期留空 |
| `tags` | 是 | 标签数组，发布后删除默认的 `待分类` |
| `topic` | 建议 | 专题显示名称 |
| `topicSlug` | 建议 | 专题唯一标识，必须与 `data/topics.json` 的 `slug` 一致 |
| `layout` | 是 | 普通文章固定为 `article` |
| `contentType` | 是 | 普通文章固定为 `article` |
| `draft` | 否 | `true` 表示草稿，不进入搜索数据，也不应由 Hugo 发布 |

正文写在第二个 `---` 之后。新文章骨架已包含一个一级标题，不要在正文重复添加多个一级标题。

### 5.3 添加图片

每篇文章建议使用独立图片目录：

```text
static/images/my-new-post/cover.png
static/images/my-new-post/architecture.png
```

Markdown 引用时使用网站根路径，而不是 Windows 本地路径：

```markdown
![系统架构图](/images/my-new-post/architecture.png)
```

要求：

- 图片必须有说明文字；
- 优先使用压缩后的 PNG、JPG、WebP 或 SVG；
- 不把图片放进 `public/`；
- 引用的文件名和大小写必须与实际文件完全一致，Linux 服务器区分大小写。

### 5.4 使用已有专题

常用 `topicSlug`：

| 专题 | `topicSlug` |
| --- | --- |
| Java 与 JVM | `java-jvm` |
| Spring Boot 与后端框架 | `spring-backend` |
| AI、Agent 与本地模型 | `ai-agent` |
| MySQL 与数据架构 | `mysql-data` |
| Linux 运维与部署 | `linux-ops` |
| Python 爬虫与自动化 | `python-crawler` |
| 中间件与分布式 | `middleware-distributed` |
| 工具、效率与博客建设 | `tools-blog` |
| 网络安全 | `security` |

`topic` 和 `topicSlug` 要同时填写。只有 `topicSlug` 与专题配置匹配时，文章才会自动进入该专题的文章列表。

### 5.5 新标签和新月份归档

使用已有标签时，对应标签详情页会根据同步后的数据展示新文章。

如果使用了一个全新的标签，还需要新增标签入口，例如 `content/generated/tags/Hugo.md`：

```yaml
---
title: Hugo
description: Hugo 相关文章。
url: /tags/Hugo.html
layout: tag-detail
tagName: Hugo
contentType: page
---
```

同时在 `content/generated/tags.md` 的标签墙中增加链接和数量。当前同步脚本不会自动生成或重写标签墙。

如果文章属于一个尚未建立归档页的月份，新增 `content/generated/archives/yyyy/MM.md`：

```yaml
---
title: 2026-11 归档
description: jackssybin 的个人博客月度文章归档
url: /archives/2026/11
layout: archive-list
archivePrefix: 2026-11
contentType: page
---
```

并在 `content/generated/archives.md` 增加该月份入口、更新文章总数。

### 5.6 本地检查并发布

```powershell
pnpm build
pnpm dev
```

至少检查：

- 新文章 URL 能打开，标题、日期、正文、代码块和图片正常；
- 首页最近文章和搜索能找到新文章；
- 对应专题能看到新文章；
- 新标签页、新月份归档页和各自入口存在；
- 浏览器控制台没有明显的资源 404。

检查无误后按第 12 节提交并部署。

## 6. 修改已有文章

### 6.1 找到文章

按标题或正文搜索：

```powershell
rg -n "文章标题或正文关键词" content
```

按文件名搜索：

```powershell
rg --files content | rg "slug|标题"
```

普通文章优先修改 `content/articles/` 中的文件，教程修改 `content/tutorials/` 中的文件。

### 6.2 普通内容修改

可以安全修改：

- 正文、示例、表格和图片；
- `title`、`description`、`tags`；
- `topic` 和 `topicSlug`；
- 实质修改后的 `lastmod`。

修改完成后：

```powershell
pnpm build
```

再检查文章页、首页、专题、标签和搜索。只改正文通常不需要改 Nginx。

### 6.3 修改文章 URL 或 slug

这是高风险操作，会影响收藏、外链和搜索引擎收录。完整步骤如下：

1. 记录旧 URL 和新 URL。
2. 修改文章 `slug`、`url`，必要时用 `git mv` 重命名文件。
3. 全仓搜索旧 URL 和旧 slug，更新站内链接：

   ```powershell
   rg -n "旧URL或旧slug" content layouts data static scripts deploy
   ```

4. 在 `deploy/nginx-jackssybin.conf` 的 `$legacy_redirect_uri` map 中增加旧地址到新地址的 301 映射：

   ```nginx
   "/articles/2026/11/01/old-slug.html" "/articles/2026/11/01/new-slug.html";
   ```

5. 执行 `pnpm build`，确认新页面已生成。
6. 同一个提交中部署新产物和 Nginx 配置。
7. 部署后确认旧 URL 返回 301，`Location` 指向新 URL，新 URL 返回 200。

不要只改 `url` 而不配置跳转，也不要只配置跳转而不部署新页面。

### 6.4 草稿、下架和删除

- 暂时不发布：设置 `draft: true`，然后构建、部署并验证线上旧页面已移除；
- 恢复发布：设置 `draft: false`，补齐元数据后重新部署；
- 永久删除：优先使用 `git rm <文章路径>`，同时处理图片、站内链接、标签墙、归档入口和专题数据；
- 已被收录的重要页面删除后，应根据用途配置 301 到最相关页面，或明确返回 410，不要让旧链接无说明地失效。

## 7. 新增和维护教程

### 7.1 在已有系列中新增章节

教程放在：

```text
content/tutorials/<series>/
```

可复制同系列章节，再修改标题、URL 和正文。教程 front matter 示例：

```yaml
---
title: "第2章：示例章节"
description: "本章学习内容摘要。"
url: /springboot4/part1-overview/2-example.html
layout: tutorial
contentType: tutorial
series: springboot4
seriesTitle: Spring Boot 4教程
weight: 20
tags: ["Spring Boot", "Java", "教程"]
draft: false
---
```

同一系列中：

- `series` 必须完全一致，教程模板据此收集章节；
- `seriesTitle` 保持统一；
- `weight` 决定目录顺序，建议使用 10、20、30，方便以后插入章节；
- 每章 `url` 必须唯一且稳定；
- 修改章节文件名时同步检查 `url`、上一章/下一章链接和系列 README。

### 7.2 新增教程系列

1. 新建 `content/tutorials/<series>/`，添加系列 README 和章节。
2. 每章设置相同的 `series`、`seriesTitle`，并设置独立 `url` 和 `weight`。
3. 如果需要独立系列首页，创建对应内容页并设置明确的 `url` 和布局。
4. 在 `content/generated/tutorials.md` 增加系列卡片、简介和实际篇数。
5. 如果顶部导航需要直接入口，修改 `layouts/partials/site-header.html`。
6. 如果模板侧栏写死了系列入口，也同步修改对应 `layouts/_default/*.html`。
7. 执行 `pnpm build`，检查系列首页、章节目录、章节顺序、搜索和移动端布局。

当前部分教程入口和侧栏是模板或内容页中的静态 HTML，新增系列后不能只添加 Markdown 文件。

## 8. 新增和修改专题

### 8.1 修改已有专题

1. 在 `data/topics.json` 修改专题的 `title`、`description`、`priority`、`keywords` 等元数据。
2. 同步修改 `content/generated/topics/<slug>.md` 的标题、简介和 URL 等入口信息。
3. 文章的 `topicSlug` 保持不变；如果要改专题 slug，必须批量更新所有关联文章。
4. 执行 `pnpm build` 并检查专题列表和专题详情页。

`priority` 可用于业务排序，但当前同步脚本不会按它自动重排 `data/topics.json` 数组；需要调整展示顺序时，还要调整数组中的对象顺序。

### 8.2 新增专题

在 `data/topics.json` 的数组中增加对象：

```json
{
  "title": "新专题名称",
  "url": "/topics/new-topic.html",
  "description": "专题内容介绍。",
  "slug": "new-topic",
  "priority": 70,
  "core": false,
  "keywords": ["关键词一", "关键词二"],
  "articles": []
}
```

再新增 `content/generated/topics/new-topic.md`：

```yaml
---
title: 新专题名称
description: 专题内容介绍。
url: /topics/new-topic.html
layout: topic-detail
topicSlug: new-topic
contentType: page
---
```

最后给相关文章设置：

```yaml
topic: "新专题名称"
topicSlug: "new-topic"
```

执行：

```powershell
pnpm build
```

确认专题页能打开、文章已进入列表、`topics.html` 中存在专题卡片。专题 URL 发生变化时同样需要 301。

## 9. 修改网站目录、导航和页面结构

“目录结构”可能指内容文件、网站栏目或代码目录，三种修改的影响不同。

### 9.1 移动内容文件

移动前先看 front matter 是否显式设置了 `url`：

- 已设置 `url`：仅移动文件通常不会改变线上地址，但仍要检查 Hugo 输出和站内链接；
- 未设置 `url`：移动文件可能改变 Hugo 默认输出地址，必须先补上原线上 URL，再移动；
- 不要批量移动后再凭感觉补 URL，应先记录移动前后的地址清单。

使用 Git 保留移动历史：

```powershell
git mv "content/tutorials/old-series/example.md" "content/tutorials/new-series/example.md"
```

移动后搜索旧路径、更新系列配置和链接，执行 `pnpm build`，并对比新旧 URL。

### 9.2 新增网站栏目

仅新建文件夹不会自动得到完整栏目。通常需要：

1. 在 `content/` 中建立栏目内容和入口页；
2. 给入口页设置唯一的 `url`、合适的 `layout` 和 `contentType`；
3. 在 `layouts/` 准备或复用列表、详情模板；
4. 在 `layouts/partials/site-header.html` 添加导航链接；
5. 必要时更新首页 `layouts/index.html`、标签墙、归档或教程中心；
6. 检查 `hugo.toml` 的输出配置是否满足新页面需要；
7. 本地构建并测试桌面端、移动端和所有新入口。

### 9.3 修改顶部导航

编辑：

```text
layouts/partials/site-header.html
```

每个导航链接必须指向真实页面。新增链接后检查：

- 目标页面返回 200；
- 当前导航没有重复项；
- 移动端能正常显示；
- 外链使用正确的 `https://` 地址；
- 不把需要保留的内部页面误改成禁抓或不存在地址。

### 9.4 修改首页、模板和样式

- 首页结构：`layouts/index.html`；
- 全站公共结构：`layouts/_default/baseof.html`；
- 普通文章页：`layouts/_default/article.html`；
- 教程页：`layouts/_default/tutorial.html`；
- 全站样式：`static/assets/site.css`，以及按需要检查其他 CSS；
- 全站配置：`hugo.toml`。

`data/home.json` 的文章列表和最近更新等字段会被同步脚本重写，不要把手工修改建立在这些生成字段上。需要长期保留的自定义数据应放在不会被覆盖的字段或其他数据文件中，并确认模板读取方式。

模板和样式修改后，不只检查首页，还要抽查文章、教程、专题、标签、归档、搜索和 404 页面。

### 9.5 修改 Nginx 和旧目录跳转

Nginx 配置的版本源文件是：

```text
deploy/nginx-jackssybin.conf
```

部署时 CI 会把它复制到服务器并尝试执行 `nginx -t` 和 reload。不要只登录服务器改配置而不回写仓库，否则下次部署会覆盖。

该配置包含全站旧 URL 跳转和 SEO 规则，修改时注意：

- 不存在的资源应返回 404，不要全部回退到首页；
- 不随意删除 `location /` 中 `try_files` 的 `$uri/`；
- 301 目标页面必须真实存在，且不能被 robots.txt 禁止抓取；
- 保留已有旧 slug 映射；
- 修改后重点检查首页、文章、标签和旧 URL，不只检查新增页面。

## 10. 图片、附件和其他静态资源

`static/` 中的文件会原样复制到网站根目录。例如：

```text
static/images/example.png  ->  https://jackssybin.cn/images/example.png
static/robots.txt          ->  https://jackssybin.cn/robots.txt
```

移动或重命名静态资源后：

```powershell
rg -n "旧资源路径或文件名" content layouts static data scripts
pnpm build
```

检查新资源返回 200，并决定旧资源是否需要保留或跳转。不要通过上传大文件到 `public/` 的方式“临时补资源”。

## 11. 提交前检查

### 11.1 构建与差异检查

```powershell
pnpm build
git status
git diff --check
git diff --stat
git diff
```

重点确认：

- 没有误删无关文章、配置或静态资源；
- 没有密钥、token、隐私信息和本地临时文件；
- `description`、`tags`、`topicSlug` 已补全；
- 新文章没有 `draft: true` 和 `待分类`；
- `data/home.json`、`data/topics.json`、`static/search-index.json` 的同步结果符合预期；
- 没有暂存或提交 `public/`、`node_modules/`。

### 11.2 最小验证清单

- 首页 `/`；
- 修改后的文章或教程 URL；
- 相关专题 `/topics.html` 和专题详情页；
- 标签 `/tags.html` 和相关标签页；
- 归档 `/archives.html` 和相关月份；
- 搜索 `/search.html`；
- RSS `/rss.xml`；
- 如果改了 Nginx，还要检查旧 URL 301、404 页面和 robots.txt。

## 12. Git 提交与自动部署

### 12.1 精确暂存并提交

示例：

```powershell
git add "content/articles/2026/11/01/my-new-post.md"
git add "static/images/my-new-post"
git add data/home.json data/topics.json static/search-index.json
git status
git diff --cached
git commit -m "content: publish my new post"
git push origin main
```

涉及标签、归档、专题或模板时，把对应文件一起精确暂存。不要直接照抄示例而漏掉实际修改文件。

### 12.2 自动部署流程

推送到 `main` 会触发 `.github/workflows/deploy-to-server.yml`，主要步骤为：

1. 安装 Node.js、pnpm 和 Hugo Extended；
2. 安装依赖；
3. 抓取实时新闻并尝试刷新 AI 导航；
4. 执行 `pnpm sync:hugo`；
5. 构建 `public/`；
6. 同步 `public/` 到服务器站点目录；
7. 同步 Nginx 配置并 reload；
8. 验证 robots.txt、部分旧 URL 跳转等；
9. 满足条件时执行百度 URL 推送。

也可以在 GitHub 仓库的 **Actions → Deploy to Server → Run workflow** 手工触发补部署。

**注意：Nginx 同步步骤在 workflow 中配置了 `continue-on-error: true`。** 因此整个 workflow 显示成功，不代表 Nginx 配置一定 reload 成功。凡涉及 Nginx、URL 或目录跳转的修改，必须单独确认 **Sync nginx config and reload** 步骤的日志。

### 12.3 GitHub Secrets

部署依赖以下 Secrets，由仓库管理员配置，不要写入文档或代码：

| Secret | 用途 |
| --- | --- |
| `SERVER_SSH_KEY` | 部署用户 SSH 私钥 |
| `SERVER_HOST` | 服务器地址 |
| `SERVER_USER` | 部署用户 |
| `SERVER_PORT` | SSH 端口，未配置时默认 22 |
| `SERVER_PATH` | 站点目录，当前 Nginx 配置对应 `/var/www/jackssybin` |

部署账号需要能写入站点目录；Nginx 配置同步还需要受控的免密 sudo 权限。

## 13. Linux 服务器操作

### 13.1 登录服务器

推荐在本机 `~/.ssh/config` 配置别名：

```sshconfig
Host jackssybin-server
    HostName <SERVER_HOST>
    User <SERVER_USER>
    Port <SERVER_PORT>
    IdentityFile <本机私钥路径>
```

登录：

```powershell
ssh jackssybin-server
```

不要在命令历史、截图或仓库中粘贴私钥和密码。

### 13.2 基本状态检查

以下命令在 Linux 服务器中执行：

```bash
hostname
whoami
uptime
df -h
free -h
sudo systemctl status nginx --no-pager
```

检查站点目录和 Nginx 配置：

```bash
ls -ld /var/www/jackssybin
sudo nginx -t
```

`nginx -t` 成功只表示配置语法和加载检查通过，不代表所有网页业务 URL 都正确。

### 13.3 查看日志

本站配置的主要日志：

```bash
sudo tail -n 100 /var/log/nginx/jackssybin.error.log
sudo tail -n 100 /var/log/nginx/jackssybin.access.log
```

持续观察日志：

```bash
sudo tail -f /var/log/nginx/jackssybin.error.log
```

按 `Ctrl+C` 停止观察，不会停止 Nginx。

### 13.4 Reload Nginx

正常发布优先通过 GitHub Actions 同步仓库配置。需要手工检查或 reload 时：

```bash
sudo nginx -t && sudo nginx -s reload
```

只有 `nginx -t` 成功才应继续。不要使用 `kill -9` 处理普通配置发布。

### 13.5 服务器操作边界

- 站点文件以 Git 仓库和 CI 产物为准，不在服务器直接改 HTML；
- Nginx 配置以 `deploy/nginx-jackssybin.conf` 为准，服务器临时修复后必须回写仓库；
- 自动部署会删除站点目录中不再存在的产物，但保留 `admin/**`；
- 不在站点目录存放备份、私钥、数据库导出和临时日志；
- 修改证书、防火墙、SSH 或 sudo 权限不属于普通文章发布流程，应单独备份和验证。

## 14. 部署后验证

在本地 PowerShell 执行，建议使用 `curl.exe`，避免 PowerShell 的 `curl` 别名差异。

检查首页和新文章：

```powershell
curl.exe -I https://jackssybin.cn/
curl.exe -I https://jackssybin.cn/articles/2026/11/01/my-new-post.html
```

期望有效页面返回 `200 OK`。检查 robots.txt 和 RSS：

```powershell
curl.exe -fsSL https://jackssybin.cn/robots.txt
curl.exe -I https://jackssybin.cn/rss.xml
```

检查旧 URL 跳转：

```powershell
curl.exe -I https://jackssybin.cn/articles/2026/11/01/old-slug.html
```

期望返回 301，且 `Location` 指向新文章。再单独请求新 URL，确认最终返回 200。

同时在浏览器检查：

- 页面正文、图片、代码块和导航；
- 首页、专题、标签、归档和搜索；
- 手机宽度的排版；
- 浏览器开发者工具 Network 中无意外 403、404 或 500。

## 15. 回滚与故障处理

### 15.1 内容或模板发布有问题

优先回滚对应提交并重新走自动部署：

```powershell
git log --oneline -10
git revert <有问题的提交SHA>
git push origin main
```

不要直接在共享 `main` 上使用强制推送。回滚后仍要检查 Actions 和线上页面。

### 15.2 构建成功但线上没变化

按顺序检查：

1. 是否已推送到 `main`；
2. Actions 是否运行并成功；
3. **Deploy dist to server** 是否成功；
4. 浏览器和中间缓存是否仍显示旧内容，可用 `curl.exe` 对比；
5. `SERVER_PATH` 是否与 Nginx 的 `/var/www/jackssybin` 一致；
6. 服务器磁盘是否不足，Nginx error log 是否有异常。

### 15.3 新文章不出现在首页或搜索

- 检查 `layout: article`、`contentType: article` 和 `url`；
- 检查 `draft` 是否为 `true`；
- 检查 `date` 和 YAML 格式；
- 执行 `pnpm sync:hugo`；
- 检查 `data/home.json` 和 `static/search-index.json` 是否包含文章；
- 再执行 `pnpm build`。

### 15.4 专题页没有文章

- 检查文章 `topicSlug` 与 `data/topics.json` 中的 `slug` 是否完全一致；
- 检查文章是否设置了有效 `url` 和 `title`；
- 执行 `pnpm sync:hugo`；
- 检查专题入口 Markdown 是否存在且 `url` 正确。

### 15.5 图片在本地可见、线上 404

- 确认图片在 `static/images/`，不是只在 `public/`；
- 检查路径和文件名大小写；
- 检查是否已提交图片并推送；
- 用 `curl.exe -I <图片完整URL>` 验证。

### 15.6 Nginx 修改后旧 URL 失效

- 查看 Actions 中 **Sync nginx config and reload** 的真实结果；
- 登录服务器执行 `sudo nginx -t`；
- 查看 `/var/log/nginx/jackssybin.error.log`；
- 确认仓库配置与服务器配置一致；
- 恢复正确配置并 reload 后，重新验证旧 URL 301 和新 URL 200。

## 16. 常用操作速查

### 新增文章

```powershell
git status
git pull --ff-only
pnpm new-post "文章标题"
# 编辑 Markdown、补充元数据和图片，再执行：
pnpm build
git status
git diff --check
```

### 修改文章

```powershell
rg -n "文章标题" content
# 编辑找到的 Markdown，再执行：
pnpm build
git diff
```

### 新增专题或栏目

```text
内容入口页 + 数据/模板 + 顶部导航 + 相关静态入口 + 本地构建 + 全链路验证
```

### 发布上线

```text
精确 git add → 检查暂存差异 → commit → push main → 检查 Actions → 线上验证
```

### 服务器排障

```bash
sudo nginx -t
sudo systemctl status nginx --no-pager
sudo tail -n 100 /var/log/nginx/jackssybin.error.log
df -h
```

---

相关补充文档：`README.md`（项目概览）、`newArticleProcess.md`（内容维护流程）、`.github/workflows/deploy-to-server.yml`（实际部署逻辑）。

## 17. 双站互联专项补充

本节用于 `jackssybin.cn` 与 `tools.jackssybin.cn` 的首轮互联。具体入口、文案、渠道参数、资料馆改动和验收矩阵以 `twoWebInteraction.md` 为准；本节只补充主站操作衔接，不替代该手册。

### 17.1 已核对的主站修改入口

| 双站改动 | 主站源文件 |
| --- | --- |
| 顶部“日拱资料馆” | `layouts/partials/site-header.html` |
| 首页“查学习资料” | `layouts/index.html` |
| 教程中心推荐卡 | `content/generated/tutorials.md`、`layouts/_default/content-page.html` |
| 专题中心推荐卡 | `content/generated/topics.md`、`layouts/_default/topics.html` |
| Linux 首页推荐卡 | `content/tutorials/linux/README.md`、`layouts/_default/tutorial.html` |
| 三个专题详情推荐卡 | 对应 `content/generated/topics/<slug>.md`、`layouts/_default/topic-detail.html` |
| 微软 AI 文章推荐卡 | `content/articles/2026/07/31/microsoft-ai-for-beginners/index.md`、`layouts/_default/article.html` |

推荐卡使用内容 front matter 中的 `toolsResource` 配置和公共 `layouts/partials/tools-resource.html`。不要把长期推荐配置只写进 `data/home.json` 或 `data/topics.json`，因为同步脚本会更新这些数据文件。

### 17.2 开始双站开发前的额外保护

1. 2026-11-02 已将远端 `https://github.com/jackssybin/jackssybinIndex.git` 的 `main` 分支同步到 `D:\code\ai_codex_project\blog_wetchat_scan_project\jackssybinIndex`，基线提交为 `54013d99d3cdfdcc176f68ae851f91deb86c2ce3`，克隆后工作区干净。旧目录 `D:\code\ai_codex_project\blog_change` 保留不动，不再作为本轮双站开发源码。
2. 每次开始仍先执行 `git status --short`、`git pull --ff-only` 并检查相关 diff。`pnpm build` 会先执行 `pnpm sync:hugo` 并写入同步数据，因此构建后必须检查是否产生了与本次无关的变化。
3. 记录本地 `pnpm exec hugo version`，并在发布时核对 CI 的 Hugo 版本。CI 使用 `hugo-version: latest`，本地与 CI 不一致造成异常差异时停止发布。
4. 精确暂存双站文件，构建后单独审查 `data/home.json`、`data/topics.json`、`static/search-index.json`，不提交来源不明或无关的同步变化。

### 17.3 主站上线前的 Nginx 闸门

首轮双站互联不需要修改 `deploy/nginx-jackssybin.conf`，但现有 `.github/workflows/deploy-to-server.yml` 仍会在每次部署时执行 **Sync nginx config and reload**，包括复制主站配置、清理旧的 conf.d 副本、建立 symlink、执行 `nginx -t` 和 reload。

因此必须遵守：

- “没有修改 Nginx 配置内容”不等于“部署不会触碰 Nginx”。
- 未得到明确许可前，不推送 `main` 触发生产部署；此前对 Nginx 操作范围的限制继续有效。
- 如果允许沿用现有 workflow，先只读比较仓库配置与服务器配置的 SHA-256；不一致时停止，不用内容发布覆盖未知配置。
- 即使 workflow 整体成功，也要单独检查该步骤日志，因为它配置了 `continue-on-error: true`。
- 如果不允许该行为，先另行确认内容专用、可审计且跳过 Nginx 同步的发布方案，不擅自改 workflow 或手工覆盖服务器 HTML。

### 17.4 后续操作顺序

```text
确认主站 main 干净并同步 origin/main
  → 两端本地开发与构建
  → 资料馆测试、部署和回链验收
  → 主站 Nginx 部署闸门确认
  → 主站精确提交并推送 main
  → 检查 Actions 每个部署/验证步骤
  → 双站链接、移动端、SEO 和真实下载渠道验收
  → 7/14/30 天数据复盘
```

主站异常优先只 revert 本次双站提交并重新部署，不回滚其他人的提交；回滚仍会触发同一个 Nginx 闸门。凡需要登录服务器执行的命令，先记录到双站项目的 `linuxOper.md`，执行后补结果，且不在文档中记录私钥、密码或 Token。

