#!/usr/bin/env python3
"""Strip full-line narrative // and /* */ comments from TS/TSX without touching regex/strings."""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
MARKER = re.compile(r"^\s*(//|/\*)\s*(CLEANUP|TODO|FIXME|HACK|SAFETY)(\(|:)")
GENERATED = re.compile(r"Code generated .* DO NOT EDIT", re.I)
SKIP_DIRS = {"node_modules", "dist", "fixtures"}


def strip_file(src: str) -> str:
    if src.startswith("\ufeff"):
        src = src[1:]
    out: list[str] = []
    in_block = False
    for line in src.splitlines(keepends=True):
        if in_block:
            if "*/" in line:
                in_block = False
            continue
        stripped = line.lstrip()
        if stripped.startswith("/*") and not stripped.startswith("/*/"):
            body = stripped[2:]
            probe = "// " + body.lstrip("*\n ").split("\n", 1)[0]
            if MARKER.match(probe) or GENERATED.search(line):
                out.append(line)
                continue
            if "*/" not in line:
                in_block = True
            continue
        if re.match(r"^\s*//", line):
            if MARKER.match(line) or GENERATED.search(line):
                out.append(line)
            continue
        out.append(line)
    text = "".join(out)
    text = re.sub(r"\n{3,}", "\n\n", text)
    return text


def main() -> int:
    root = ROOT / "app" / "src"
    changed = 0
    for path in root.rglob("*"):
        if not path.is_file() or path.suffix not in {".ts", ".tsx"}:
            continue
        if any(p in SKIP_DIRS for p in path.parts):
            continue
        original = path.read_text(encoding="utf-8")
        stripped = strip_file(original)
        if stripped != original:
            path.write_text(stripped, encoding="utf-8", newline="\n")
            changed += 1
            print(f"stripped {path.relative_to(ROOT)}")
    print(f"done: {changed} files")
    return 0


if __name__ == "__main__":
    sys.exit(main())
