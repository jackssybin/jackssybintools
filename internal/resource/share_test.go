package resource

import (
	"strings"
	"testing"
)

func TestParseAliyunShareText(t *testing.T) {
	draft, err := ParseShareText(`【银河餐饮】比尔盖南：99套小吃配方+创业落地指南
https://www.alipan.com/s/CEeKFrenNvs
提取码: md4t
点击链接保存，或者复制本段内容，打开「阿里云盘」APP ，无需下载极速在线查看，视频原画倍速播放。`)
	if err != nil {
		t.Fatal(err)
	}
	if draft.Input.Title != "比尔盖南：99套小吃配方+创业落地指南" || draft.Input.SourceName != "银河餐饮" {
		t.Fatalf("unexpected title metadata: %+v", draft.Input)
	}
	if draft.Input.Slug != "alipan-ceekfrennvs" || draft.Input.Keyword != "比尔盖南" {
		t.Fatalf("unexpected identifiers: %+v", draft.Input)
	}
	if draft.Input.DownloadPolicy != "wechat" || draft.Input.SourceURL != draft.CloudDrive.ShareURL {
		t.Fatalf("unexpected defaults: %+v", draft.Input)
	}
	if draft.CloudDrive.Platform != "阿里云盘" || draft.CloudDrive.ShareURL != "https://www.alipan.com/s/CEeKFrenNvs" || draft.CloudDrive.ExtractionCode != "md4t" || draft.CloudDrive.ReplyMode != "redirect" {
		t.Fatalf("unexpected cloud drive: %+v", draft.CloudDrive)
	}
}

func TestParseShareTextURLTrimAndDefaults(t *testing.T) {
	draft, err := ParseShareText("https://pan.baidu.com/s/ABC123。\n提取码：ab12")
	if err != nil {
		t.Fatal(err)
	}
	if draft.CloudDrive.ShareURL != "https://pan.baidu.com/s/ABC123" || draft.CloudDrive.Platform != "百度网盘" {
		t.Fatalf("unexpected URL: %+v", draft.CloudDrive)
	}
	if draft.Input.Title != "百度网盘分享资料" || draft.Input.SourceName != "百度网盘用户分享" {
		t.Fatalf("unexpected defaults: %+v", draft.Input)
	}
}

func TestParseShareTextRejectsUnsupportedURL(t *testing.T) {
	for _, text := range []string{"", "https://example.com/private", "http://www.alipan.com/s/abc"} {
		if _, err := ParseShareText(text); err == nil {
			t.Fatalf("expected error for %q", text)
		}
	}
}

func TestParseShareTextLimitsGeneratedLengths(t *testing.T) {
	draft, err := ParseShareText(strings.Repeat("长", 300) + "\nhttps://www.alipan.com/s/abc")
	if err != nil {
		t.Fatal(err)
	}
	if len([]rune(draft.Input.Title)) != 160 || len([]rune(draft.Input.Keyword)) != 12 {
		t.Fatalf("generated fields are not bounded")
	}
}
