package publisher

import (
	"bytes"
	"fmt"
	"html/template"
	"net/url"
	"strings"
	"time"

	"tools.jackssybin.cn/tools/internal/resource"
)

type pageData struct {
	Title             string
	Description       string
	Canonical         string
	CanonicalOverride string
	Snapshot          resource.Snapshot
	Resource          resource.Resource
	Book              *Book
	Chapter           Chapter
	HasLife           bool
	HasTopic          bool
	HasWeChatQR       bool
	HasWeChatAvatar   bool
	Featured          []resource.Resource
	Topics            []resource.Resource
	TopicSlugs        map[string]bool
	HasAISelection    bool
}

var homeFeaturedSlugs = []string{
	"technical-seo-geo-checklist",
	"ai-video-tool-selection",
	"ai-video-environment-checklist",
	"open-source-license-checklist",
	"open-source-troubleshooting-index",
	"javaguide-roadmap",
}

func (p *Publisher) renderPage(title, description, path, body string, data pageData) ([]byte, error) {
	if path != "/" && !strings.HasSuffix(title, "｜日拱资料馆") {
		title += "｜日拱资料馆"
	}
	data.Title = title
	data.Description = description
	data.Canonical = data.CanonicalOverride
	if data.Canonical == "" {
		data.Canonical = p.baseURL + path
	}
	parsed, err := template.New("page").Parse(`{{define "page"}}<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="description" content="{{.Description}}"><link rel="canonical" href="{{.Canonical}}">
<meta property="og:title" content="{{.Title}}"><meta property="og:description" content="{{.Description}}"><meta property="og:url" content="{{.Canonical}}">
<title>{{.Title}}</title><link rel="stylesheet" href="/styles.css"><script src="/assets/site.js" defer></script></head>
<body{{if .Resource.Slug}} data-resource="{{.Resource.Slug}}"{{end}}><header class="site-header"><a class="brand" href="/">日拱资料馆</a><nav><a href="/resources/">全部资料</a><a href="/topics/">专题导读</a><a href="/about.html">关于</a><a href="https://jackssybin.cn/topics/open-source-review.html">开源实测</a><a href="https://jackssybin.cn/services/">服务与合作</a>{{if .HasLife}}<a href="/life/">人生指南</a>{{end}}</nav></header>
<main class="shell">{{template "body" .}}</main><footer class="site-footer">真跑通，才推荐 · 来源与许可见各资料页</footer></body></html>{{end}}
{{define "body"}}` + body + `{{end}}`)
	if err != nil {
		return nil, err
	}
	var output bytes.Buffer
	if err := parsed.ExecuteTemplate(&output, "page", data); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

const aboutLastmod = "2026-11-25"

func (p *Publisher) renderAbout() ([]byte, error) {
	body := `<article class="content-panel"><p class="eyebrow">ABOUT</p><h1>关于日拱资料馆</h1>
<p>日拱资料馆是日拱一卒（jackssybin）旗下资料站，用于发布开源工具落地资料、原创工作流模板、专题导读和离线 Markdown/PDF。</p>
<p><a href="https://jackssybin.cn/about.html">日拱一卒主站</a>负责公开实测文章、源码拆解、技术教程与服务说明；资料馆负责把可复用的清单、模板和导览整理成可检索、可下载的资料。两站由同一作者维护，内容边界相互补充。</p>
<h2>内容与实测原则</h2><p>“本机实测”只用于有真实环境和产出记录的内容；没有完整运行的项目标为“源码拆解”或“资料整理”。缺失的成本、硬件、耗时和效果数据不作补造，不承诺播放量、爆款或经营收益。</p>
<h2>来源、许可与交付</h2><p>各资料页分别标明来源、固定版本和许可证。公开专题可直接阅读；离线文件按页面说明通过公众号「日拱一卒」验证后交付。第三方代码、素材和模型输出仍需按各自条款使用。</p>
<p>作者公开档案与内容路线见 <a href="https://jackssybin.cn/about.html">主站关于页</a>，部署、排错和二次开发范围见 <a href="https://jackssybin.cn/services/">服务与合作</a>。</p></article>`
	return p.renderPage("关于日拱资料馆", "了解日拱资料馆与日拱一卒主站的关系、内容实测原则、资料来源许可和离线文件交付方式。", "/about.html", body, pageData{})
}

func (p *Publisher) renderHome(snapshot resource.Snapshot) ([]byte, error) {
	body := `<section class="hero"><p class="eyebrow">TOOLS.JACKSSYBIN.CN</p><h1>日拱资料馆</h1>
<p class="hero-positioning">开源工具落地资料与原创工作流模板</p><p class="lead">把真实实测沉淀成可下载的选型表、环境清单、配置模板和报错手册。</p><div class="actions"><a class="button" href="/resources/">浏览开源工具资料</a>{{if .HasAISelection}}<a class="button secondary" href="/resources/ai-video-tool-selection/">获取 AI 视频选型表</a>{{end}}</div></section>
<section class="search-panel"><label for="site-search">搜索资料与指南条目</label><input id="site-search" type="search" maxlength="80" placeholder="输入标题、主题或关键词"><div id="search-results" class="search-results" aria-live="polite"></div></section>
<section><div class="section-heading"><h2>开源工具与开发精选</h2><span><a class="text-link" href="/resources/">查看全部 {{len .Snapshot.Resources}} 份资料</a></span></div><div class="card-grid">{{range .Featured}}
<article class="resource-card"><p class="eyebrow">{{.Type}}</p><h3><a href="{{if index $.TopicSlugs .Slug}}/topics/{{.Slug}}/{{else}}/resources/{{.Slug}}/{{end}}">{{.Title}}</a></h3><p>{{.Summary}}</p><a class="text-link" href="{{if index $.TopicSlugs .Slug}}/topics/{{.Slug}}/{{else}}/resources/{{.Slug}}/{{end}}">查看详情 →</a></article>{{else}}<p>资料整理中。</p>{{end}}</div></section>
<section class="content-panel home-service"><p class="eyebrow">FROM GUIDE TO RESULT</p><h2>需要部署、排错或二次开发？</h2><p>查看固定范围服务、客户准备事项、交付物与售后边界。不承诺播放量、爆款或经营收益。</p><a class="button secondary-light" href="https://jackssybin.cn/services/">查看服务与合作</a></section>
{{if .HasLife}}<section class="content-panel"><h2>独立生活资料入口</h2><p>人生指南与技术资料分开维护，不占开源工具精选队列。</p><a class="text-link" href="/life/">阅读高性价比人生指南 →</a></section>{{end}}`
	hasLife := false
	for _, item := range snapshot.Resources {
		if item.Slug == "life" {
			hasLife = true
		}
	}
	featured, hasAISelection := homeResources(snapshot)
	return p.renderPage("日拱资料馆｜开源工具落地资料与原创工作流模板", "下载开源 AI 工具实测选型表、环境清单、配置模板和报错手册。", "/", body, pageData{Snapshot: snapshot, HasLife: hasLife, Featured: featured, TopicSlugs: p.topicSlugs(snapshot), HasAISelection: hasAISelection})
}

func (p *Publisher) topicSlugs(snapshot resource.Snapshot) map[string]bool {
	result := make(map[string]bool)
	for _, item := range snapshot.Resources {
		if p.hasTopic(item.Slug) {
			result[item.Slug] = true
		}
	}
	return result
}

func homeResources(snapshot resource.Snapshot) ([]resource.Resource, bool) {
	bySlug := make(map[string]resource.Resource, len(snapshot.Resources))
	for _, item := range snapshot.Resources {
		bySlug[item.Slug] = item
	}
	featured := make([]resource.Resource, 0, len(homeFeaturedSlugs))
	for _, slug := range homeFeaturedSlugs {
		if item, ok := bySlug[slug]; ok {
			featured = append(featured, item)
		}
	}
	_, hasAISelection := bySlug["ai-video-tool-selection"]
	return featured, hasAISelection
}

func (p *Publisher) renderResources(snapshot resource.Snapshot) ([]byte, error) {
	body := `<section class="page-heading"><p class="eyebrow">RESOURCE LIBRARY</p><h1>全部资料</h1><p>每份资料均标明来源、许可和获取方式。</p></section>
<section class="search-panel"><label for="site-search">搜索本站</label><input id="site-search" type="search" maxlength="80" placeholder="输入关键词"><div id="search-results" class="search-results" aria-live="polite"></div></section>
<div class="card-grid">{{range .Snapshot.Resources}}<article class="resource-card"><p class="eyebrow">{{.Type}}</p><h2><a href="{{if index $.TopicSlugs .Slug}}/topics/{{.Slug}}/{{else}}/resources/{{.Slug}}/{{end}}">{{.Title}}</a></h2><p>{{.Summary}}</p><a class="button" href="{{if index $.TopicSlugs .Slug}}/topics/{{.Slug}}/{{else}}/resources/{{.Slug}}/{{end}}">查看资料</a></article>{{else}}<p>暂无已发布资料。</p>{{end}}</div>`
	return p.renderPage("全部资料｜日拱资料馆", "浏览日拱资料馆全部已发布书籍、模板与资料。", "/resources/", body, pageData{Snapshot: snapshot, TopicSlugs: p.topicSlugs(snapshot)})
}

func (p *Publisher) renderTopics(snapshot resource.Snapshot) ([]byte, error) {
	topics := make([]resource.Resource, 0)
	for _, item := range snapshot.Resources {
		if p.hasTopic(item.Slug) {
			topics = append(topics, item)
		}
	}
	body := `<section class="page-heading"><p class="eyebrow">TOPIC GUIDES</p><h1>专题导读</h1><p>每份专题提供可公开阅读的正文、真实版本日期、来源与下载入口。</p></section>
<div class="card-grid">{{range .Topics}}<article class="resource-card"><p class="eyebrow">{{.Type}}</p><h2><a href="/topics/{{.Slug}}/">{{.Title}}</a></h2><p>{{.Summary}}</p><a class="button" href="/topics/{{.Slug}}/">阅读专题</a></article>{{else}}<p>暂无专题。</p>{{end}}</div>`
	return p.renderPage("专题导读｜日拱资料馆", "浏览日拱资料馆全部公开专题与离线资料。", "/topics/", body, pageData{Topics: topics})
}

func (p *Publisher) renderResource(item resource.Resource) ([]byte, error) {
	body := `<article class="resource-detail"><div><p class="eyebrow">{{.Resource.Type}}</p><h1>{{.Resource.Title}}</h1><p class="lead-text">{{.Resource.Summary}}</p>
<div class="actions"><a class="button" href="/download/{{.Resource.Slug}}/">获取资料</a>{{if eq .Resource.Slug "life"}}<a class="button secondary-light" href="/life/">在线阅读</a>{{else if .HasTopic}}<a class="button secondary-light" href="/topics/{{.Resource.Slug}}/">在线阅读专题</a>{{end}}</div></div>
<img class="cover" src="{{.Resource.CoverURL}}" alt="{{.Resource.Title}}封面"></article>
<section class="content-panel"><h2>资料说明</h2><p class="prewrap">{{.Resource.Detail}}</p><dl><dt>获取方式</dt><dd>{{.Resource.DownloadPolicy}}</dd><dt>公众号口令</dt><dd><strong>{{.Resource.Keyword}}</strong></dd><dt>版本</dt><dd>{{.Resource.CurrentVersion.Label}}</dd></dl></section>
<section class="content-panel"><h2>文件与交付</h2><ul class="file-list">{{range .Resource.CurrentVersion.Files}}<li><span>{{.DisplayName}}</span><small>{{.Format}} · {{.SizeBytes}} 字节</small></li>{{end}}</ul>
{{if .Resource.CurrentVersion.CloudDrive}}<p>同时提供 {{.Resource.CurrentVersion.CloudDrive.Platform}}（{{.Resource.CurrentVersion.CloudDrive.ShareURLHost}}）交付{{if .Resource.CurrentVersion.CloudDrive.HasExtractionCode}}，含提取码{{end}}。</p>{{end}}</section>
<section class="content-panel attribution"><h2>来源与许可</h2><p>来源：<a href="{{.Resource.SourceURL}}" rel="noopener noreferrer">{{.Resource.SourceName}}</a></p><p>许可：<a href="{{.Resource.LicenseURL}}" rel="noopener noreferrer">{{.Resource.LicenseName}}</a></p><p>{{.Resource.ChangeNote}}</p></section>`
	title := item.SEOTitle
	if title == "" {
		title = item.Title + "｜日拱资料馆"
	}
	description := item.SEODescription
	if description == "" {
		description = summarize(item.Summary)
	}
	hasTopic := p.hasTopic(item.Slug)
	canonical := ""
	if hasTopic {
		canonical = p.baseURL + "/topics/" + item.Slug + "/"
	}
	return p.renderPage(title, description, "/resources/"+item.Slug+"/", body, pageData{Resource: item, HasTopic: hasTopic, CanonicalOverride: canonical})
}

func (p *Publisher) renderDownload(item resource.Resource) ([]byte, error) {
	body := `<section class="download-panel" data-download-page data-resource="{{.Resource.Slug}}" data-policy="{{.Resource.DownloadPolicy}}"><p class="eyebrow">GET THE RESOURCE</p><h1>获取《{{.Resource.Title}}》</h1>
<p>关注公众号「日拱一卒」，发送资源口令：</p><p class="keyword">{{.Resource.Keyword}}</p><div class="delivery-choices">{{range .Resource.CurrentVersion.Files}}<button type="button" class="delivery-choice secondary-light" data-kind="file" data-file-id="{{.ID}}">{{.DisplayName}}（{{.Format}}）</button>{{end}}{{if .Resource.CurrentVersion.CloudDrive}}<button type="button" class="delivery-choice secondary-light" data-kind="cloud_drive" data-file-id="0">{{.Resource.CurrentVersion.CloudDrive.Platform}} 网盘</button>{{end}}</div>
<div class="actions"><button id="start-delivery" class="button" type="button">验证并获取资料</button></div><section id="pairing-panel" class="pairing-panel" hidden><h2>发送 6 位配对码</h2>{{if .HasWeChatQR}}<img class="wechat-qr" data-wechat-qr src="/assets/wechat-qr.png" alt="日拱一卒公众号二维码">{{else if .HasWeChatAvatar}}<img class="wechat-avatar" src="/assets/wechat-avatar.png" alt="日拱一卒公众号头像">{{end}}<p>打开微信，{{if .HasWeChatQR}}扫码或搜索{{else}}搜索{{end}}并关注「日拱一卒」，在公众号对话框发送：</p><p id="pairing-code" class="keyword"></p><button id="copy-pairing-code" class="button secondary-light" type="button">复制配对码</button><p class="muted">配对成功后回到本页面，网站会自动登录并继续。只关注但未发码不会完成验证。</p></section>
<details class="manual-login"><summary>无法在原页面配对？使用手动验证码</summary><form id="manual-form"><label for="manual-code">在公众号发送“登录”，将收到的 6 位验证码填在这里</label><input id="manual-code" inputmode="numeric" pattern="[0-9]{6}" maxlength="6" required><button class="button" type="submit">验证并继续</button></form></details>
<div id="delivery-status" class="delivery-status" aria-live="polite">公开阅读不依赖后台；获取资料时再启动验证。</div><div id="delivery-fallback" class="actions"></div><noscript>请启用 JavaScript 以自动验证，或在公众号中发送上述资源口令。</noscript></section>
<section class="content-panel"><h2>交付说明</h2><p>站内文件通过短时授权下载；网盘资料通过本站中转打开。自动打开不代表文件已保存，也不代表网盘平台有效拉新。</p><p><a class="text-link" href="/resources/{{.Resource.Slug}}/">← 返回资料详情</a></p></section><script src="/assets/download.js" defer></script>`
	return p.renderPage("获取"+item.Title+"｜日拱资料馆", "通过公众号日拱一卒获取"+item.Title+"。", "/download/"+item.Slug+"/", body, pageData{Resource: item, HasWeChatQR: p.hasQR, HasWeChatAvatar: p.hasAvatar})
}

func (p *Publisher) renderLife(snapshot resource.Snapshot, book *Book) ([]byte, error) {
	var life resource.Resource
	for _, item := range snapshot.Resources {
		if item.Slug == "life" {
			life = item
			break
		}
	}
	if life.ID == 0 {
		return nil, fmt.Errorf("life resource missing from snapshot")
	}
	body := `<section class="page-heading"><p class="eyebrow">HOW TO LIVE BETTER</p><h1>高性价比人生指南</h1><p class="lead-text">用成本、收益和证据等级，整理普通人的生活决策。</p>
<div class="actions"><a class="button" href="/life/download/">下载离线版本</a><a class="button secondary-light" href="/resources/life/">来源与许可</a></div></section>
<section class="search-panel"><label for="site-search">搜索指南条目</label><input id="site-search" type="search" maxlength="80" placeholder="例如：睡眠、保险、学习"><div id="search-results" class="search-results" aria-live="polite"></div></section>
<section><div class="section-heading"><h2>目录</h2><span>{{len .Book.Chapters}} 章 · 固定版本 {{.Book.Commit}}</span></div><ol class="chapter-list">{{range .Book.Chapters}}<li><a href="/life/chapters/{{.Slug}}/">{{.Title}}</a><span>{{len .Items}} 条</span></li>{{end}}</ol></section>
<section class="content-panel attribution"><p>上游：eternity4719 / HowToLiveBetter · CC BY 4.0。本站仅进行格式转换，未改写正文。</p></section>`
	return p.renderPage("高性价比人生指南｜在线阅读与下载", "在线阅读高性价比人生指南，按章节查找生活决策的成本、收益和证据等级。", "/life/", body, pageData{Resource: life, Book: book, HasLife: true})
}

func (p *Publisher) renderChapter(chapter Chapter) ([]byte, error) {
	body := `<nav class="breadcrumb"><a href="/life/">人生指南</a> / 第 {{.Chapter.Position}} 章</nav><article class="book-chapter"><header><h1>{{.Chapter.Title}}</h1></header>
<section class="chapter-intro">{{.Chapter.IntroHTML}}</section>{{range .Chapter.Items}}<section class="book-item" id="{{.Key}}"><h2>{{.Title}}</h2>{{.ContentHTML}}</section>{{end}}</article>
<nav class="chapter-nav"><a class="button secondary-light" href="/life/">返回总目录</a><a class="button" href="/life/download/">获取离线版本</a></nav>`
	return p.renderPage(chapter.Title+"｜高性价比人生指南", summarize(chapter.Title), "/life/chapters/"+chapter.Slug+"/", body, pageData{Chapter: chapter, HasLife: true})
}

func (p *Publisher) renderSitemap(snapshot resource.Snapshot, book *Book) ([]byte, error) {
	type sitemapEntry struct {
		path    string
		lastmod string
	}
	latest, err := latestResourceLastmod(snapshot)
	if err != nil {
		return nil, err
	}
	entries := []sitemapEntry{{path: "/", lastmod: latest}, {path: "/about.html", lastmod: aboutLastmod}, {path: "/resources/", lastmod: latest}}
	latestTopic := ""
	for _, item := range snapshot.Resources {
		lastmod, err := contentLastmod(item.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("resource %s: %w", item.Slug, err)
		}
		if p.hasTopic(item.Slug) {
			lastmod, err = p.topicVersionDate(item.Slug)
			if err != nil {
				return nil, err
			}
			entries = append(entries, sitemapEntry{path: "/topics/" + item.Slug + "/", lastmod: lastmod})
			if lastmod > latestTopic {
				latestTopic = lastmod
			}
		} else {
			entries = append(entries, sitemapEntry{path: "/resources/" + item.Slug + "/", lastmod: lastmod})
		}
	}
	if latestTopic != "" {
		entries = append(entries, sitemapEntry{path: "/topics/", lastmod: latestTopic})
	}
	if book != nil {
		lastmod := ""
		for _, item := range snapshot.Resources {
			if item.Slug == "life" {
				lastmod, err = contentLastmod(item.UpdatedAt)
				if err != nil {
					return nil, fmt.Errorf("resource life: %w", err)
				}
				break
			}
		}
		entries = append(entries, sitemapEntry{path: "/life/", lastmod: lastmod})
		for _, chapter := range book.Chapters {
			entries = append(entries, sitemapEntry{path: "/life/chapters/" + chapter.Slug + "/", lastmod: lastmod})
		}
	}
	var output bytes.Buffer
	output.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")
	for _, entry := range entries {
		location := p.baseURL + (&url.URL{Path: entry.path}).EscapedPath()
		if _, err := fmt.Fprintf(&output, "<url><loc>%s</loc>", template.HTMLEscapeString(location)); err != nil {
			return nil, err
		}
		if entry.lastmod != "" {
			fmt.Fprintf(&output, "<lastmod>%s</lastmod>", entry.lastmod)
		}
		output.WriteString("</url>\n")
	}
	output.WriteString("</urlset>\n")
	return output.Bytes(), nil
}

func latestResourceLastmod(snapshot resource.Snapshot) (string, error) {
	latest := ""
	for _, item := range snapshot.Resources {
		lastmod, err := contentLastmod(item.UpdatedAt)
		if err != nil {
			return "", fmt.Errorf("resource %s: %w", item.Slug, err)
		}
		if lastmod > latest {
			latest = lastmod
		}
	}
	return latest, nil
}

func contentLastmod(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return "", fmt.Errorf("invalid content update time %q: %w", value, err)
	}
	return parsed.Format(time.DateOnly), nil
}
