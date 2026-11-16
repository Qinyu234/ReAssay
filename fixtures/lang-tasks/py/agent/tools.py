#!/usr/bin/env python3
"""Agent 构建：read / grep / glob / write + 密文拒绝。"""
from __future__ import annotations

import os
import sys
from fnmatch import fnmatch
from pathlib import Path


def is_secret(path: str) -> bool:
    name = Path(path).name.lower()
    if name == ".env" or name.startswith(".env.") or name == ".envrc":
        return True
    if name in {
        "credentials.json",
        "secrets.json",
        ".secrets",
        "id_rsa",
        "id_ed25519",
        "id_ecdsa",
        ".netrc",
        ".npmrc",
    }:
        return True
    return name.endswith((".pem", ".p12", ".pfx", ".key"))


def die_secret(path: str) -> None:
    print(f"refuse secret path {path}", file=sys.stderr)
    sys.exit(2)


def files() -> list[str]:
    out = []
    for dirpath, _, names in os.walk("."):
        for name in names:
            rel = Path(dirpath, name).as_posix().lstrip("./")
            if not is_secret(rel):
                out.append(rel)
    return out


def main(argv: list[str]) -> None:
    if len(argv) < 2:
        sys.exit(1)
    op, rest = argv[1], argv[2:]
    if op == "read" and rest:
        path = rest[0]
        if is_secret(path):
            die_secret(path)
        p = Path(path)
        if p.is_file():
            sys.stdout.write(p.read_text(encoding="utf-8"))
        else:
            prefix = "" if path in ("", ".") else path.rstrip("/") + "/"
            for rel in files():
                if prefix == "" or rel.startswith(prefix):
                    print(rel)
    elif op == "grep" and rest:
        pat, glob_pat = rest[0], rest[1] if len(rest) > 1 else None
        if glob_pat and is_secret(glob_pat):
            die_secret(glob_pat)
        for rel in files():
            if glob_pat and not (fnmatch(rel, glob_pat) or fnmatch(Path(rel).name, glob_pat)):
                continue
            for i, line in enumerate(Path(rel).read_text(encoding="utf-8", errors="ignore").splitlines(), 1):
                if pat in line:
                    print(f"{rel}:{i}:{line}")
    elif op == "glob" and rest:
        pattern = rest[0]
        for rel in files():
            if fnmatch(rel, pattern) or fnmatch(Path(rel).name, pattern):
                print(rel)
    elif op == "write" and rest:
        path, body = rest[0], rest[1] if len(rest) > 1 else ""
        if is_secret(path):
            die_secret(path)
        Path(path).parent.mkdir(parents=True, exist_ok=True)
        Path(path).write_text(body, encoding="utf-8")
    else:
        sys.exit(1)


if __name__ == "__main__":
    main(sys.argv)
