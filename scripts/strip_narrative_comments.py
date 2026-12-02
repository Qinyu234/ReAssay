#!/usr/bin/env python3
"""Strip narrative comments; keep markers, Code generated, and //go: directives."""

from __future__ import annotations

import re
import sys
from pathlib import Path

MARKER = re.compile(
    r"^\s*(//|/\*)\s*(CLEANUP|TODO|FIXME|HACK|SAFETY)(\(|:)",
)
GO_DIRECTIVE = re.compile(r"^\s*//go:[a-z]")
GENERATED = re.compile(r"Code generated .* DO NOT EDIT", re.I)
ROOT = Path(__file__).resolve().parents[1]
SKIP_DIRS = {"node_modules", "dist", "testdata", "vendor", ".git"}


def keep_line_comment(text: str, ext: str) -> bool:
    s = text.lstrip()
    if GENERATED.search(s):
        return True
    if ext == ".go" and GO_DIRECTIVE.match(s):
        return True
    return bool(MARKER.match(s))


def strip_go_or_ts(src: str, ext: str) -> str:
    """Comment stripper that respects quotes; Go raw strings have no escapes."""
    out: list[str] = []
    i = 0
    n = len(src)
    in_sq = in_dq = in_bt = False
    in_line = False
    in_block = False
    line_buf: list[str] = []
    block_buf: list[str] = []
    # TS/JS template literals escape with \; Go raw strings do not.
    bt_escapes = ext in {".ts", ".tsx", ".js", ".jsx"}

    def flush_line_comment() -> None:
        nonlocal line_buf
        text = "".join(line_buf)
        if keep_line_comment("//" + text, ext):
            out.append("//" + text)
        while out and out[-1] in (" ", "\t"):
            out.pop()
        line_buf = []

    def flush_block() -> None:
        nonlocal block_buf
        text = "".join(block_buf)
        full = "/*" + text + "*/"
        first = text.lstrip("\n\r *")
        probe = "// " + first.split("\n", 1)[0]
        if MARKER.match(probe) or GENERATED.search(full):
            out.append(full)
        block_buf = []

    while i < n:
        c = src[i]
        nxt = src[i + 1] if i + 1 < n else ""

        if in_line:
            if c == "\n":
                flush_line_comment()
                out.append("\n")
                in_line = False
            else:
                line_buf.append(c)
            i += 1
            continue

        if in_block:
            block_buf.append(c)
            if c == "*" and nxt == "/":
                block_buf.append("/")
                i += 2
                flush_block()
                in_block = False
                continue
            i += 1
            continue

        if not (in_sq or in_dq or in_bt):
            if c == "/" and nxt == "/" and ext in {".go", ".ts", ".tsx", ".js", ".jsx"}:
                in_line = True
                i += 2
                continue
            if c == "/" and nxt == "*":
                in_block = True
                i += 2
                continue

        if in_bt:
            out.append(c)
            if bt_escapes and c == "\\" and nxt:
                out.append(nxt)
                i += 2
                continue
            if c == "`":
                in_bt = False
            i += 1
            continue

        if in_sq:
            out.append(c)
            if c == "\\" and nxt:
                out.append(nxt)
                i += 2
                continue
            if c == "'":
                in_sq = False
            i += 1
            continue

        if in_dq:
            out.append(c)
            if c == "\\" and nxt:
                out.append(nxt)
                i += 2
                continue
            if c == '"':
                in_dq = False
            i += 1
            continue

        if c == "'":
            in_sq = True
            out.append(c)
            i += 1
            continue
        if c == '"':
            in_dq = True
            out.append(c)
            i += 1
            continue
        if c == "`" and ext in {".go", ".ts", ".tsx", ".js", ".jsx"}:
            in_bt = True
            out.append(c)
            i += 1
            continue

        out.append(c)
        i += 1

    if in_line:
        flush_line_comment()
    if in_block:
        out.append("/*" + "".join(block_buf))

    text = "".join(out)
    text = re.sub(r"\n{3,}", "\n\n", text)
    return text


def main() -> int:
    changed = 0
    roots = [ROOT / "backend", ROOT / "app" / "src"]
    for root in roots:
        if not root.exists():
            continue
        for path in root.rglob("*"):
            if not path.is_file():
                continue
            if any(p in SKIP_DIRS for p in path.parts):
                continue
            # TS/TSX: regex literals like /\\// confuse the stateful stripper —
            # use scripts/strip_ts_line_comments.py for those.
            if path.suffix not in {".go"}:
                continue
            if path.name.endswith("_generated.go") or path.name.endswith(".pb.go"):
                continue
            original = path.read_text(encoding="utf-8")
            stripped = strip_go_or_ts(original, path.suffix)
            if stripped != original:
                path.write_text(stripped, encoding="utf-8", newline="\n")
                changed += 1
                print(f"stripped {path.relative_to(ROOT)}")
    print(f"done: {changed} files changed")
    return 0


if __name__ == "__main__":
    sys.exit(main())
