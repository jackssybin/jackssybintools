#!/usr/bin/env python3
"""
把指定目录下的 png/jpg 转成同名 .webp（原图保留作回退）。

配合 nginx 的 map $http_accept 内容协商：
浏览器支持 WebP 时返回 .webp，否则返回原图，缺 .webp 时自动回退。

用法：
  python3 make-webp.py --dirs handraw-studio game-anything
  python3 make-webp.py --all --dry-run
"""
import argparse
import os
import subprocess
import sys

WEBROOT_DEFAULT = "/var/www/jackssybin"
EXTS = (".png", ".jpg", ".jpeg")
QUALITY_DEFAULT = 85


def convert(src, quality, dry_run):
    dst = os.path.splitext(src)[0] + ".webp"
    if os.path.exists(dst) and os.path.getmtime(dst) >= os.path.getmtime(src):
        return None  # 已是最新
    if dry_run:
        return (src, dst, os.path.getsize(src), None)
    cmd = ["ffmpeg", "-y", "-loglevel", "error", "-i", src,
           "-quality", str(quality), dst]
    try:
        subprocess.run(cmd, check=True, timeout=120)
    except (subprocess.CalledProcessError, subprocess.TimeoutExpired) as e:
        print(f"  FAIL {src}: {e}", file=sys.stderr)
        return None
    if os.path.getsize(dst) >= os.path.getsize(src):
        # WebP 反而更大（照片类偶见），删掉，让 nginx 走回退
        os.remove(dst)
        return None
    return (src, dst, os.path.getsize(src), os.path.getsize(dst))


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--webroot", default=WEBROOT_DEFAULT)
    ap.add_argument("--dirs", nargs="*", default=[])
    ap.add_argument("--all", action="store_true")
    ap.add_argument("--quality", type=int, default=QUALITY_DEFAULT)
    ap.add_argument("--dry-run", action="store_true")
    args = ap.parse_args()

    if not args.all and not args.dirs:
        ap.error("必须指定 --dirs 或 --all")

    img_root = os.path.join(args.webroot, "images")
    if not os.path.isdir(img_root):
        sys.exit(f"图片根目录不存在: {img_root}")

    targets = args.dirs if not args.all else [
        d for d in os.listdir(img_root)
        if os.path.isdir(os.path.join(img_root, d))
    ]

    total_before = total_after = count = 0
    for d in targets:
        base = os.path.join(img_root, d)
        if not os.path.isdir(base):
            print(f"跳过（不存在）: {d}", file=sys.stderr)
            continue
        print(f"\n== {d}")
        for dirpath, _, files in os.walk(base):
            for f in sorted(files):
                if not f.lower().endswith(EXTS):
                    continue
                src = os.path.join(dirpath, f)
                r = convert(src, args.quality, args.dry_run)
                if not r:
                    continue
                s, dst, before, after = r
                count += 1
                total_before += before
                if after is not None:
                    total_after += after
                    pct = after * 100 // max(before, 1)
                    print(f"  {os.path.relpath(s, base):40s} {before:>9,} -> {after:>9,} ({pct}%)")
                else:
                    print(f"  {os.path.relpath(s, base):40s} {before:>9,} -> (dry-run)")

    print()
    if count == 0:
        print("没有需要转换的文件（已是最新）")
        return
    saved = total_before - total_after
    pct = saved * 100 // max(total_before, 1)
    print(f"共 {count} 个文件，{total_before:,} B -> {total_after:,} B，省 {saved:,} B（{pct}%）")
    if args.dry_run:
        print("（dry-run，未写入）")


if __name__ == "__main__":
    main()
