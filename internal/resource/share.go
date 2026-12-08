package resource

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	shareURLPattern    = regexp.MustCompile(`https://[^\s<>"']+`)
	extractCodePattern = regexp.MustCompile(`(?i)(?:提取码|提取密码|访问码)\s*[:：]?\s*([a-z0-9]{4,16})`)
	brandPrefixPattern = regexp.MustCompile(`^【([^】]{1,64})】\s*`)
	nonSlugPattern     = regexp.MustCompile(`[^a-z0-9]+`)
)

type ShareDraft struct {
	Input      Input           `json:"input"`
	CloudDrive CloudDriveInput `json:"cloudDrive"`
}

func ParseShareText(text string) (ShareDraft, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > 16384 {
		return ShareDraft{}, fmt.Errorf("share text is empty or too long")
	}
	match := shareURLPattern.FindString(text)
	shareURL := strings.TrimRight(match, "，。；、,.;!！?？)）]】}")
	parsed, err := url.Parse(shareURL)
	if err != nil || parsed.Scheme != "https" || !allowedCloudHosts[strings.ToLower(parsed.Hostname())] {
		return ShareDraft{}, fmt.Errorf("no supported HTTPS cloud drive share URL found")
	}
	platform, platformSlug := cloudPlatform(strings.ToLower(parsed.Hostname()))
	title, sourceName := shareTitle(text, platform)
	keyword := shareKeyword(title)
	shareID := nonSlugPattern.ReplaceAllString(strings.ToLower(shareIdentity(parsed)), "-")
	shareID = strings.Trim(shareID, "-")
	if shareID == "" {
		shareID = "resource"
	}
	slug := truncateRunes(platformSlug+"-"+shareID, 64)
	slug = strings.TrimRight(slug, "-")
	code := ""
	if codeMatch := extractCodePattern.FindStringSubmatch(text); len(codeMatch) == 2 {
		code = codeMatch[1]
	}
	if sourceName == "" {
		sourceName = platform + "用户分享"
	}
	summary := truncateRunes(title+"，"+platform+"资料，完成公众号验证后即可保存或在线查看。", 300)
	detail := "资料名称：" + title + "。本资源由管理员根据提供的" + platform + "分享内容录入，完成公众号验证后获取。资料内容、权利范围及使用限制以原分享说明为准。"
	return ShareDraft{
		Input: Input{
			Slug: slug, Type: "document", Title: title, Summary: summary, Detail: detail,
			CoverURL: "/assets/life-cover.svg", DownloadPolicy: "wechat", Keyword: keyword,
			SEOTitle: truncateRunes(title, 160), SEODescription: summary,
			SourceName: sourceName, SourceURL: shareURL, LicenseName: "版权归原作者所有", LicenseURL: shareURL,
			ChangeNote: "通过分享链接快速创建", VersionLabel: "v1",
		},
		CloudDrive: CloudDriveInput{
			Platform: platform, ShareURL: shareURL, ExtractionCode: code,
			Channel: slug, ReplyMode: "redirect",
		},
	}, nil
}

func cloudPlatform(host string) (string, string) {
	switch host {
	case "pan.baidu.com":
		return "百度网盘", "baidu"
	case "pan.quark.cn":
		return "夸克网盘", "quark"
	case "www.alipan.com":
		return "阿里云盘", "alipan"
	case "drive.google.com":
		return "Google Drive", "google-drive"
	default:
		return "OneDrive", "onedrive"
	}
}

func shareIdentity(parsed *url.URL) string {
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	identity := parts[len(parts)-1]
	if identity == "" {
		identity = parsed.Query().Get("id")
	}
	return identity
}

func shareTitle(text, platform string) (string, string) {
	sourceName := ""
	for _, line := range strings.Split(text, "\n") {
		line = shareURLPattern.ReplaceAllString(line, "")
		line = extractCodePattern.ReplaceAllString(line, "")
		line = strings.Join(strings.Fields(line), " ")
		line = strings.TrimSpace(strings.Trim(line, "-—|"))
		if line == "" || shareBoilerplate(line) {
			continue
		}
		if brand := brandPrefixPattern.FindStringSubmatch(line); len(brand) == 2 {
			sourceName = brand[1]
			line = strings.TrimSpace(brandPrefixPattern.ReplaceAllString(line, ""))
		}
		if line != "" {
			return truncateRunes(line, 160), sourceName
		}
	}
	return platform + "分享资料", sourceName
}

func shareBoilerplate(line string) bool {
	for _, prefix := range []string{"点击链接", "复制本段", "复制这段", "打开「", "无需下载", "长按复制", "扫码"} {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}

func shareKeyword(title string) string {
	keyword := title
	for _, separator := range []string{"：", ":", "｜", "|", "，", ",", "+", "＋", "-", "_"} {
		if index := strings.Index(keyword, separator); index >= 0 {
			keyword = keyword[:index]
		}
	}
	keyword = truncateRunes(strings.TrimSpace(keyword), 12)
	if keyword == "" || keyword == "登录" || keyword == "验证码" || regexp.MustCompile(`^\d{6}$`).MatchString(keyword) {
		return "资料"
	}
	return keyword
}

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}
