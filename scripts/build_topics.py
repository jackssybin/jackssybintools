from __future__ import annotations

import html
import json
import os
import re
from pathlib import Path

from fontTools import subset
from fontTools.ttLib import TTFont as FontToolsTTFont
from reportlab.lib import colors
from reportlab.lib.enums import TA_CENTER
from reportlab.lib.pagesizes import A4
from reportlab.lib.styles import ParagraphStyle
from reportlab.lib.units import mm
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.platypus import (
    BaseDocTemplate,
    Frame,
    PageBreak,
    PageTemplate,
    Paragraph,
    Preformatted,
    Spacer,
    Table,
    TableStyle,
)


ROOT = Path(__file__).resolve().parents[1]
CONTENT_DIR = ROOT / "content" / "topics"
STATIC_DIR = ROOT / "web" / "static"
OUTPUT_DIR = ROOT / "output" / "pdf"
TEMP_DIR = ROOT / "tmp" / "pdfs"
BASE_URL = "https://tools.jackssybin.cn"
VERSION_DATE = "2026-10-31"


def inline_markup(value: str, mode: str) -> str:
    escaped = html.escape(value, quote=True)
    link_pattern = re.compile(r"\[([^\]]+)\]\((https?://[^\s]+)\)")
    if mode == "html":
        escaped = link_pattern.sub(
            r'<a href="\2" target="_blank" rel="noopener noreferrer">\1</a>', escaped
        )
        escaped = re.sub(r"\*\*([^*]+)\*\*", r"<strong>\1</strong>", escaped)
        return re.sub(r"`([^`]+)`", r"<code>\1</code>", escaped)
    escaped = link_pattern.sub(
        r'<link href="\2"><font color="#155eef"><u>\1</u></font></link>', escaped
    )
    escaped = re.sub(r"\*\*([^*]+)\*\*", r"<b>\1</b>", escaped)
    return re.sub(r"`([^`]+)`", r'<font name="Courier">\1</font>', escaped)


def split_table_row(line: str) -> list[str]:
    value = line.strip()
    if value.startswith("|"):
        value = value[1:]
    if value.endswith("|"):
        value = value[:-1]
    return [cell.strip() for cell in value.split("|")]


def is_table_start(lines: list[str], index: int) -> bool:
    if index + 1 >= len(lines) or "|" not in lines[index]:
        return False
    headers = split_table_row(lines[index])
    separators = split_table_row(lines[index + 1])
    return bool(headers) and len(headers) == len(separators) and all(
        re.fullmatch(r":?-{3,}:?", cell) for cell in separators
    )


def parse_blocks(markdown: str) -> list[dict]:
    lines = markdown.splitlines()
    blocks: list[dict] = []
    index = 0
    while index < len(lines):
        line = lines[index].strip()
        if not line:
            index += 1
            continue
        if line.startswith("```"):
            language = line[3:].strip()
            index += 1
            code = []
            while index < len(lines) and not lines[index].strip().startswith("```"):
                code.append(lines[index])
                index += 1
            if index == len(lines):
                raise ValueError("unclosed code fence")
            index += 1
            blocks.append({"kind": "code", "language": language, "text": "\n".join(code)})
            continue
        if is_table_start(lines, index):
            headers = split_table_row(lines[index])
            index += 2
            rows = []
            while index < len(lines) and lines[index].strip().startswith("|"):
                row = split_table_row(lines[index])
                if len(row) != len(headers):
                    raise ValueError("table row column count does not match header")
                rows.append(row)
                index += 1
            blocks.append({"kind": "table", "headers": headers, "rows": rows})
            continue
        heading = re.match(r"^(#{1,3})\s+(.+)$", line)
        if heading:
            blocks.append({"kind": f"h{len(heading.group(1))}", "text": heading.group(2)})
            index += 1
            continue
        if line.startswith("> "):
            blocks.append({"kind": "quote", "text": line[2:]})
            index += 1
            continue
        if re.match(r"^[-*]\s+", line) or re.match(r"^\d+\.\s+", line):
            ordered = bool(re.match(r"^\d+\.\s+", line))
            items = []
            while index < len(lines):
                item_line = lines[index].strip()
                pattern = r"^\d+\.\s+(.+)$" if ordered else r"^[-*]\s+(.+)$"
                match = re.match(pattern, item_line)
                if not match:
                    break
                items.append(match.group(1))
                index += 1
            blocks.append({"kind": "ol" if ordered else "ul", "items": items})
            continue
        paragraph = [line]
        index += 1
        while index < len(lines):
            candidate = lines[index].strip()
            if not candidate:
                break
            if (
                candidate.startswith(("#", "```", "> "))
                or is_table_start(lines, index)
                or re.match(r"^[-*]\s+", candidate)
                or re.match(r"^\d+\.\s+", candidate)
            ):
                break
            paragraph.append(candidate)
            index += 1
        blocks.append({"kind": "p", "text": " ".join(paragraph)})
    return blocks


def plain_text(markdown: str) -> str:
    parts = []
    for block in parse_blocks(markdown):
        if block["kind"] == "code":
            parts.append(block["text"])
        elif block["kind"] in {"ul", "ol"}:
            parts.extend(block["items"])
        elif block["kind"] == "table":
            parts.extend(block["headers"])
            for row in block["rows"]:
                parts.extend(row)
        else:
            parts.append(block["text"])
    text = "\n".join(parts)
    text = re.sub(r"\[([^\]]+)\]\((https?://[^\s]+)\)", r"\1", text)
    return text.replace("**", "").replace("`", "")


def render_html(blocks: list[dict]) -> str:
    output = []
    section = 0
    for block in blocks:
        kind = block["kind"]
        if kind in {"h2", "h3"}:
            section += 1
            output.append(
                f'<{kind} id="section-{section}">{inline_markup(block["text"], "html")}</{kind}>'
            )
        elif kind == "p":
            output.append(f'<p>{inline_markup(block["text"], "html")}</p>')
        elif kind == "quote":
            output.append(f'<blockquote>{inline_markup(block["text"], "html")}</blockquote>')
        elif kind == "code":
            output.append(f'<pre><code>{html.escape(block["text"])}</code></pre>')
        elif kind in {"ul", "ol"}:
            items = "".join(f'<li>{inline_markup(item, "html")}</li>' for item in block["items"])
            output.append(f'<{kind}>{items}</{kind}>')
        elif kind == "table":
            headers = "".join(
                f'<th scope="col">{inline_markup(cell, "html")}</th>' for cell in block["headers"]
            )
            rows = "".join(
                "<tr>" + "".join(f'<td>{inline_markup(cell, "html")}</td>' for cell in row) + "</tr>"
                for row in block["rows"]
            )
            output.append(
                f'<div class="table-wrap"><table><thead><tr>{headers}</tr></thead><tbody>{rows}</tbody></table></div>'
            )
    return "\n".join(output)


def font_path(filename: str) -> str:
    candidates = [
        Path(os.environ.get("WINDIR", "C:/Windows")) / "Fonts" / filename,
        Path("/usr/share/fonts/truetype/msttcorefonts") / filename,
    ]
    for candidate in candidates:
        if candidate.exists():
            return str(candidate)
    raise FileNotFoundError(f"required Chinese font not found: {filename}")


def subset_font(filename: str, text: str) -> str:
    destination = TEMP_DIR / f'{Path(filename).stem}-subset.ttf'
    source = font_path(filename)
    font = FontToolsTTFont(source, fontNumber=0) if source.lower().endswith(".ttc") else FontToolsTTFont(source)
    options = subset.Options()
    options.drop_tables = list(set(options.drop_tables) | {"MERG", "meta"})
    subsetter = subset.Subsetter(options=options)
    subsetter.populate(text=text)
    subsetter.subset(font)
    font.save(destination)
    font.close()
    return str(destination)


def register_fonts(text: str) -> None:
    if "CN" in pdfmetrics.getRegisteredFontNames():
        return
    pdfmetrics.registerFont(TTFont("CN", subset_font("msyh.ttc", text)))
    pdfmetrics.registerFont(TTFont("CN-Bold", subset_font("msyhbd.ttc", text)))
    pdfmetrics.registerFontFamily("CN", normal="CN", bold="CN-Bold", italic="CN", boldItalic="CN-Bold")


def pdf_styles() -> dict[str, ParagraphStyle]:
    return {
        "cover-label": ParagraphStyle(
            "cover-label", fontName="CN-Bold", fontSize=10, leading=15,
            textColor=colors.HexColor("#155eef"), alignment=TA_CENTER, spaceAfter=14,
        ),
        "cover-title": ParagraphStyle(
            "cover-title", fontName="CN-Bold", fontSize=24, leading=35,
            textColor=colors.HexColor("#12263a"), alignment=TA_CENTER, spaceAfter=18,
            wordWrap="CJK",
        ),
        "cover-body": ParagraphStyle(
            "cover-body", fontName="CN", fontSize=11, leading=19,
            textColor=colors.HexColor("#475467"), alignment=TA_CENTER, spaceAfter=12,
            wordWrap="CJK",
        ),
        "cover-meta": ParagraphStyle(
            "cover-meta", fontName="CN", fontSize=8.5, leading=14,
            textColor=colors.HexColor("#667085"), alignment=TA_CENTER, wordWrap="CJK",
        ),
        "h2": ParagraphStyle(
            "h2", fontName="CN-Bold", fontSize=16, leading=23,
            textColor=colors.HexColor("#123b66"), spaceBefore=15, spaceAfter=8,
            keepWithNext=True, wordWrap="CJK",
        ),
        "h3": ParagraphStyle(
            "h3", fontName="CN-Bold", fontSize=12.5, leading=19,
            textColor=colors.HexColor("#155eef"), spaceBefore=11, spaceAfter=6,
            keepWithNext=True, wordWrap="CJK",
        ),
        "body": ParagraphStyle(
            "body", fontName="CN", fontSize=10.2, leading=17,
            textColor=colors.HexColor("#263445"), spaceAfter=7,
            wordWrap="CJK", splitLongWords=True,
        ),
        "quote": ParagraphStyle(
            "quote", fontName="CN", fontSize=10, leading=17,
            textColor=colors.HexColor("#475467"), backColor=colors.HexColor("#f2f6fb"),
            borderColor=colors.HexColor("#155eef"), borderWidth=0, borderPadding=8,
            leftIndent=8, spaceAfter=8, wordWrap="CJK",
        ),
        "bullet": ParagraphStyle(
            "bullet", fontName="CN", fontSize=10.1, leading=16.5,
            textColor=colors.HexColor("#263445"), leftIndent=20, firstLineIndent=0,
            bulletIndent=3, spaceAfter=4, wordWrap="CJK", splitLongWords=True,
        ),
        "code": ParagraphStyle(
            "code", fontName="Courier", fontSize=8.2, leading=12,
            textColor=colors.HexColor("#17324d"), backColor=colors.HexColor("#f3f5f7"),
            borderPadding=8, leftIndent=4, rightIndent=4, spaceBefore=5, spaceAfter=9,
        ),
        "table-header": ParagraphStyle(
            "table-header", fontName="CN-Bold", fontSize=8.4, leading=12,
            textColor=colors.HexColor("#123b66"), wordWrap="CJK", splitLongWords=True,
        ),
        "table-cell": ParagraphStyle(
            "table-cell", fontName="CN", fontSize=8.2, leading=12,
            textColor=colors.HexColor("#263445"), wordWrap="CJK", splitLongWords=True,
        ),
    }


def page_decorations(canvas, document, title: str) -> None:
    canvas.saveState()
    canvas.setTitle(title)
    canvas.setAuthor("日拱资料馆")
    canvas.setSubject("精选中文专题；来源、固定 Commit 与许可见正文")
    width, height = A4
    canvas.setStrokeColor(colors.HexColor("#e4eaf1"))
    canvas.line(20 * mm, height - 16 * mm, width - 20 * mm, height - 16 * mm)
    canvas.setFont("CN", 8)
    canvas.setFillColor(colors.HexColor("#667085"))
    canvas.drawString(20 * mm, height - 13 * mm, "日拱资料馆 · 精选专题")
    canvas.drawRightString(width - 20 * mm, 12 * mm, f"第 {document.page} 页")
    canvas.drawString(20 * mm, 12 * mm, BASE_URL)
    canvas.restoreState()


def build_pdf(item: dict, markdown: str, blocks: list[dict]) -> None:
    styles = pdf_styles()
    temporary = TEMP_DIR / f'{item["slug"]}.pdf'
    destination = OUTPUT_DIR / f'{item["slug"]}.pdf'
    document = BaseDocTemplate(
        str(temporary), pagesize=A4, leftMargin=20 * mm, rightMargin=20 * mm,
        topMargin=22 * mm, bottomMargin=20 * mm,
        title=item["title"], author="日拱资料馆",
    )
    frame = Frame(document.leftMargin, document.bottomMargin, document.width, document.height, id="content")
    document.addPageTemplates([
        PageTemplate(
            id="main", frames=[frame],
            onPage=lambda canvas, doc: page_decorations(canvas, doc, item["title"]),
        )
    ])
    version_date = item.get("versionDate", VERSION_DATE)
    source_version = "本站原创" if item.get("original") else f'固定 Commit：{item["upstreamCommit"]}'
    story = [
        Spacer(1, 32 * mm),
        Paragraph("日拱资料馆 · 精选中文专题", styles["cover-label"]),
        Paragraph(html.escape(item["title"]), styles["cover-title"]),
        Paragraph(html.escape(item["summary"]), styles["cover-body"]),
        Spacer(1, 8 * mm),
        Paragraph(f'在线阅读：{BASE_URL}/topics/{item["slug"]}/', styles["cover-meta"]),
        Paragraph(f'上游：{html.escape(item["sourceName"])}', styles["cover-meta"]),
        Paragraph(source_version, styles["cover-meta"]),
        Paragraph(f'整理日期：{version_date} · 许可：{html.escape(item["licenseName"])}', styles["cover-meta"]),
        PageBreak(),
    ]
    for block in blocks:
        kind = block["kind"]
        if kind in {"h2", "h3"}:
            story.append(Paragraph(inline_markup(block["text"], "pdf"), styles[kind]))
        elif kind == "p":
            story.append(Paragraph(inline_markup(block["text"], "pdf"), styles["body"]))
        elif kind == "quote":
            story.append(Paragraph(inline_markup(block["text"], "pdf"), styles["quote"]))
        elif kind == "code":
            story.append(Preformatted(block["text"], styles["code"]))
        elif kind in {"ul", "ol"}:
            for position, value in enumerate(block["items"], start=1):
                bullet = f"{position}." if kind == "ol" else "•"
                story.append(Paragraph(inline_markup(value, "pdf"), styles["bullet"], bulletText=bullet))
        elif kind == "table":
            data = [[Paragraph(inline_markup(cell, "pdf"), styles["table-header"]) for cell in block["headers"]]]
            data.extend(
                [Paragraph(inline_markup(cell, "pdf"), styles["table-cell"]) for cell in row]
                for row in block["rows"]
            )
            table = Table(data, colWidths=[document.width / len(block["headers"])] * len(block["headers"]), repeatRows=1)
            table.setStyle(TableStyle([
                ("BACKGROUND", (0, 0), (-1, 0), colors.HexColor("#eaf2ff")),
                ("ROWBACKGROUNDS", (0, 1), (-1, -1), [colors.white, colors.HexColor("#f8fafc")]),
                ("GRID", (0, 0), (-1, -1), 0.4, colors.HexColor("#d8e2ee")),
                ("VALIGN", (0, 0), (-1, -1), "TOP"),
                ("LEFTPADDING", (0, 0), (-1, -1), 5),
                ("RIGHTPADDING", (0, 0), (-1, -1), 5),
                ("TOPPADDING", (0, 0), (-1, -1), 5),
                ("BOTTOMPADDING", (0, 0), (-1, -1), 5),
            ]))
            story.extend([table, Spacer(1, 8)])
    document.build(story)
    os.replace(temporary, destination)


def cover_svg(item: dict) -> str:
    title = item["title"]
    lines = []
    while title:
        lines.append(title[:18])
        title = title[18:]
        if len(lines) == 3:
            break
    if title:
        lines[-1] = lines[-1][:-1] + "…"
    text = "".join(
        f'<text x="64" y="{178 + index * 52}" class="title">{html.escape(line)}</text>'
        for index, line in enumerate(lines)
    )
    return f'''<svg xmlns="http://www.w3.org/2000/svg" width="800" height="420" viewBox="0 0 800 420" role="img" aria-labelledby="title desc">
<title id="title">{html.escape(item["title"])}</title><desc id="desc">日拱资料馆精选专题封面</desc>
<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop stop-color="#102a43"/><stop offset="1" stop-color="#155eef"/></linearGradient></defs>
<style>text{{font-family:"Microsoft YaHei",sans-serif;fill:#fff}}.title{{font-size:34px;font-weight:700}}.label{{font-size:18px;letter-spacing:2px;fill:#bcd7ff}}.foot{{font-size:16px;fill:#d9e8ff}}</style>
<rect width="800" height="420" rx="28" fill="url(#g)"/><circle cx="700" cy="68" r="128" fill="#fff" opacity=".07"/><circle cx="730" cy="365" r="180" fill="#fff" opacity=".05"/>
<text x="64" y="82" class="label">日拱资料馆 · 精选专题</text>{text}<text x="64" y="372" class="foot">固定版本 · 来源与许可说明 · Markdown / PDF</text></svg>'''


def render_related_blog(item: dict) -> str:
    related = item.get("relatedBlog")
    if not related:
        return ""
    required = ("title", "description", "url", "cta")
    if any(not str(related.get(field, "")).strip() for field in required):
        raise ValueError(f'incomplete relatedBlog: {item["slug"]}')
    if not related["url"].startswith("https://jackssybin.cn/"):
        raise ValueError(f'invalid relatedBlog URL: {item["slug"]}')
    return f'''<section class="topic-related-blog"><h2>继续阅读实战教程</h2>
<p><strong>{html.escape(related["title"])}</strong></p><p>{html.escape(related["description"])}</p>
<a class="button secondary-light" href="{html.escape(related["url"], quote=True)}" target="_blank" rel="noopener noreferrer">{html.escape(related["cta"])}</a></section>'''


def build() -> None:
    manifest = json.loads((CONTENT_DIR / "manifest.json").read_text(encoding="utf-8"))
    if not manifest:
        raise ValueError("topic manifest is empty")
    slugs = [item["slug"] for item in manifest]
    keywords = [item["keyword"] for item in manifest]
    if len(set(slugs)) != len(slugs) or len(set(keywords)) != len(keywords):
        raise ValueError("topic slugs and keywords must be unique")
    OUTPUT_DIR.mkdir(parents=True, exist_ok=True)
    TEMP_DIR.mkdir(parents=True, exist_ok=True)
    font_text = "".join(chr(value) for value in range(32, 127))
    font_text += json.dumps(manifest, ensure_ascii=False)
    font_text += "".join((CONTENT_DIR / item["slug"] / "index.md").read_text(encoding="utf-8") for item in manifest)
    font_text += "日拱资料馆 · 精选专题第 页精选中文专题；来源、固定 Commit 与许可见正文在线阅读：上游：固定 Commit：整理日期：许可：本站原创•"
    register_fonts(font_text)
    for item in manifest:
        if not re.fullmatch(r"[a-z0-9][a-z0-9-]{0,63}", item["slug"]):
            raise ValueError(f'invalid slug: {item["slug"]}')
        if not item.get("original") and not re.fullmatch(r"[0-9a-f]{40}", item.get("upstreamCommit", "")):
            raise ValueError(f'invalid commit: {item["slug"]}')
        version_date = item.get("versionDate", VERSION_DATE)
        if not re.fullmatch(r"[0-9]{4}-[0-9]{2}-[0-9]{2}", version_date):
            raise ValueError(f'invalid version date: {item["slug"]}')
        published_date = item.get("publishedDate", version_date)
        if not re.fullmatch(r"[0-9]{4}-[0-9]{2}-[0-9]{2}", published_date) or published_date > version_date:
            raise ValueError(f'invalid published date: {item["slug"]}')
        markdown_path = CONTENT_DIR / item["slug"] / "index.md"
        markdown = markdown_path.read_text(encoding="utf-8")
        blocks = parse_blocks(markdown)
        if not blocks or blocks[0]["kind"] != "h1":
            raise ValueError(f"missing h1: {item['slug']}")
        body_blocks = blocks[1:]
        topic_dir = STATIC_DIR / "topics" / item["slug"]
        topic_dir.mkdir(parents=True, exist_ok=True)
        body = render_html(body_blocks)
        related_blog = render_related_blog(item)
        canonical = f'{BASE_URL}/topics/{item["slug"]}/'
        cover = f'{BASE_URL}/assets/topics/{item["slug"]}-cover.svg'
        structured = {
            "@context": "https://schema.org", "@type": "Article",
            "headline": item["title"], "description": item["seoDescription"],
            "datePublished": f"{published_date}T00:00:00+08:00",
            "dateModified": f"{version_date}T00:00:00+08:00",
            "inLanguage": "zh-CN", "mainEntityOfPage": canonical,
            "url": canonical, "image": [cover],
            "author": {"@type": "Organization", "name": "日拱资料馆"},
            "publisher": {"@type": "Organization", "name": "日拱资料馆"},
            "license": item["licenseUrl"],
        }
        if not item.get("original"):
            structured["isBasedOn"] = item["sourceUrl"]
        page_title = item["seoTitle"]
        if not page_title.endswith("｜日拱资料馆"):
            page_title += "｜日拱资料馆"
        eyebrow = "ORIGINAL GUIDE · 本站原创" if item.get("original") else "CURATED GUIDE · 固定上游版本"
        page = f'''<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="description" content="{html.escape(item["seoDescription"], quote=True)}"><link rel="canonical" href="{canonical}">
<meta property="og:type" content="article"><meta property="og:title" content="{html.escape(page_title, quote=True)}"><meta property="og:description" content="{html.escape(item["seoDescription"], quote=True)}"><meta property="og:url" content="{canonical}"><meta property="og:image" content="{cover}">
<title>{html.escape(page_title)}</title><link rel="stylesheet" href="/styles.css"><link rel="stylesheet" href="/assets/topic.css"><link rel="stylesheet" href="/assets/topic-table.css"><script src="/assets/site.js" defer></script>
<script type="application/ld+json">{json.dumps(structured, ensure_ascii=False).replace("</", "<\\/")}</script></head>
<body data-resource="{item["slug"]}"><header class="site-header"><a class="brand" href="/">日拱资料馆</a><nav><a href="/resources/">全部资料</a><a href="/topics/">专题导读</a><a href="/about.html">关于</a><a href="https://jackssybin.cn/topics/open-source-review.html">开源实测</a><a href="https://jackssybin.cn/services/">服务与合作</a><a href="/life/">人生指南</a></nav></header>
<main class="shell topic-shell"><section class="topic-hero"><p class="eyebrow">{eyebrow}</p><h1>{html.escape(item["title"])}</h1><p class="lead-text">{html.escape(item["summary"])}</p>
<img class="topic-cover" src="{cover}" alt="{html.escape(item["title"], quote=True)}封面" width="800" height="420" decoding="async">
<div class="actions"><a class="button" href="/download/{item["slug"]}/">获取 Markdown / PDF</a><a class="button secondary-light" href="/resources/{item["slug"]}/">来源与许可</a></div></section>
<article class="topic-content">{body}</article><section class="topic-download"><h2>离线保存这份精选导览</h2><p>关注公众号「日拱一卒」，发送口令「{html.escape(item["keyword"])}」，按提示验证后下载 Markdown 或 PDF。</p><a class="button" href="/download/{item["slug"]}/">前往下载</a></section>{related_blog}</main>
<footer class="site-footer">真跑通，才推荐 · 来源与许可见各资料页</footer></body></html>'''
        (topic_dir / "index.html").write_text(page, encoding="utf-8", newline="\n")
        search = {"title": item["title"], "text": plain_text(markdown)}
        (topic_dir / "search.json").write_text(
            json.dumps(search, ensure_ascii=False, separators=(",", ":")), encoding="utf-8", newline="\n"
        )
        (topic_dir / "meta.json").write_text(
            json.dumps({"versionDate": version_date}, separators=(",", ":")), encoding="utf-8", newline="\n"
        )
        cover_dir = STATIC_DIR / "assets" / "topics"
        cover_dir.mkdir(parents=True, exist_ok=True)
        (cover_dir / f'{item["slug"]}-cover.svg').write_text(cover_svg(item), encoding="utf-8", newline="\n")
        build_pdf(item, markdown, body_blocks)
        print(f'built {item["slug"]}: html, md, pdf, cover, search')
    build_llms(manifest)
    print(f'built llms.txt: {len(manifest)} topics')


def build_llms(manifest: list[dict]) -> None:
    lines = [
        "# 日拱资料馆",
        "",
        "> 日拱资料馆是日拱一卒（jackssybin）旗下资料站。本文件只列公开规范入口；本机实测、源码拆解与资料整理在各专题中分别标明。",
        "",
        "## 站点说明",
        "",
        f"- [关于日拱资料馆]({BASE_URL}/about.html): 了解双站关系、实测原则、来源许可和交付方式。",
        f"- [全部专题]({BASE_URL}/topics/): 浏览全部公开专题与离线资料。",
        "- [日拱一卒主站](https://jackssybin.cn/about.html): 阅读完整实测文章、源码拆解、技术教程与作者公开档案。",
        "",
        "## 专题与离线资料",
        "",
    ]
    for item in manifest:
        title = " ".join(item["title"].split())
        summary = " ".join(item["summary"].split())
        lines.append(f'- [{title}]({BASE_URL}/topics/{item["slug"]}/): {summary}')
    lines.extend([
        "",
        "## 独立生活资料",
        "",
        f"- [高性价比人生指南]({BASE_URL}/life/): 按章节阅读生活决策的成本、收益和证据等级，并获取固定版本离线文件。",
        "",
    ])
    (STATIC_DIR / "llms.txt").write_text("\n".join(lines), encoding="utf-8", newline="\n")


if __name__ == "__main__":
    build()
