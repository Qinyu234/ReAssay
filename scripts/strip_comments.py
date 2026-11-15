#!/usr/bin/env python3
import argparse
import os
import subprocess
import sys
from pathlib import Path

LANGS = {
    ".rs": "rust",
    ".ts": "rust",
    ".ps1": "ps",
    ".toml": "hash",
    ".yml": "hash",
    ".yaml": "hash",
    ".sql": "sql",
}

INCLUDE_ROOTS = ("src", "crates", "tests", "scripts", "data", ".github", "examples")
SKIP_DIRS = {"target", ".git", ".workbuddy", "node_modules", "__pycache__", ".idea", ".vscode", ".tools", ".venv"}

CFG = {
    "rust": dict(line=("//",), block=("/*", "*/"), nested=True,
                 dq_esc="\\", raw=True, chars=True),
    "ps": dict(line=("#",), block=("<#", "#>"), nested=False,
               dq_esc="`", dq_doubled=True, sq_doubled=True, hash_space=True),
    "hash": dict(line=("#",), block=None, dq_esc="\\",
                 sq_doubled=True, triple=True, hash_space=True),
    "sql": dict(line=("--",), block=("/*", "*/"), nested=False,
                dq_doubled=True, sq_doubled=True),
}


def is_ident(ch):
    return ch.isalnum() or ch == "_"


def scan_quoted(text, i, quote, esc=None, doubled=False):
    n = len(text)
    j = i + 1
    while j < n:
        if esc is not None and text[j] == esc:
            j += 2
            continue
        if text[j] == quote:
            if doubled and j + 1 < n and text[j + 1] == quote:
                j += 2
                continue
            return j + 1
        j += 1
    return n


def rust_raw_end(text, i):
    n = len(text)
    if i > 0 and is_ident(text[i - 1]):
        return 0
    j = i
    if text[j] in ("b", "c") and j + 1 < n and text[j + 1] == "r":
        j += 1
    if text[j] != "r":
        return 0
    j += 1
    hashes = 0
    while j < n and text[j] == "#":
        hashes += 1
        j += 1
    if j >= n or text[j] != '"':
        return 0
    j += 1
    close = '"' + "#" * hashes
    k = text.find(close, j)
    return n if k < 0 else k + len(close)


def rust_char_end(text, i):
    n = len(text)
    if i + 1 >= n:
        return 0
    c = text[i + 1]
    if c == "\\":
        j = i + 2
        while j < n and text[j] != "'" and text[j] != "\n":
            j += 1
        return j + 1 if j < n and text[j] == "'" else 0
    if c == "u" and i + 2 < n and text[i + 2] == "{":
        k = text.find("}'", i + 3)
        return k + 2 if k >= 0 else 0
    if i + 2 < n and text[i + 2] == "'":
        return i + 3
    return 0


def line_prefix_has_code(text, i):
    k = text.rfind("\n", 0, i) + 1
    return bool(text[k:i].strip())


def line_suffix_has_code(text, j):
    k = text.find("\n", j)
    if k < 0:
        k = len(text)
    return bool(text[j:k].strip())


def blank(seg, join_lines):
    if join_lines:
        return " "
    return "".join(ch for ch in seg if ch in "\r\n")


def trim_indent(out):
    while out and out[-1] in (" ", "\t"):
        out.pop()


def scan(text, lang):
    cfg = CFG[lang]
    out = []
    count = 0
    i, n = 0, len(text)
    while i < n:
        c = text[i]

        if cfg.get("raw") and c in ("r", "b", "c"):
            j = rust_raw_end(text, i)
            if j:
                out.append(text[i:j])
                i = j
                continue

        if c == '"':
            if cfg.get("triple") and text.startswith('"""', i):
                k = text.find('"""', i + 3)
                j = n if k < 0 else k + 3
            else:
                j = scan_quoted(text, i, '"', cfg.get("dq_esc"), cfg.get("dq_doubled", False))
            out.append(text[i:j])
            i = j
            continue

        if c == "'":
            if cfg.get("chars"):
                j = rust_char_end(text, i)
                if j:
                    out.append(text[i:j])
                    i = j
                    continue
                out.append(c)
                i += 1
                continue
            if cfg.get("triple") and text.startswith("'''", i):
                k = text.find("'''", i + 3)
                j = n if k < 0 else k + 3
            else:
                j = scan_quoted(text, i, "'", cfg.get("sq_esc"), cfg.get("sq_doubled", False))
            out.append(text[i:j])
            i = j
            continue

        hit_line = False
        for tok in cfg["line"]:
            if not text.startswith(tok, i):
                continue
            if cfg.get("hash_space") and tok == "#" and i > 0 and text[i - 1] not in " \t\r\n":
                continue
            hit_line = True
            break
        if hit_line:
            j = text.find("\n", i)
            if j < 0:
                j = n
            seg = text[i:j]
            prefix = line_prefix_has_code(text, i)
            join = (lang == "ps" and "\n" in seg and prefix and line_suffix_has_code(text, j))
            if not prefix:
                trim_indent(out)
            out.append(blank(seg, join))
            count += 1
            i = j
            continue

        if cfg["block"] and text.startswith(cfg["block"][0], i):
            bs, be = cfg["block"][0], cfg["block"][1]
            depth = 1
            j = i + len(bs)
            while j < n and depth:
                if cfg["nested"] and text.startswith(bs, j):
                    depth += 1
                    j += len(bs)
                elif text.startswith(be, j):
                    depth -= 1
                    j += len(be)
                else:
                    j += 1
            seg = text[i:j]
            prefix = line_prefix_has_code(text, i)
            join = (lang == "ps" and "\n" in seg and prefix and line_suffix_has_code(text, j))
            if not prefix:
                trim_indent(out)
            out.append(blank(seg, join))
            count += 1
            i = j
            continue

        out.append(c)
        i += 1

    return "".join(out), count


def collect(root):
    found = []
    for p in root.iterdir():
        if p.is_file() and p.suffix in LANGS:
            found.append(p)
    for sub in INCLUDE_ROOTS:
        base = root / sub
        if not base.is_dir():
            continue
        for dirpath, dirnames, filenames in os.walk(base):
            dirnames[:] = [d for d in dirnames
                           if d not in SKIP_DIRS and not d.endswith(".reuse")]
            for name in filenames:
                p = Path(dirpath) / name
                if p.suffix in LANGS:
                    found.append(p)
    return sorted(found)


def dirty_files(root, files):
    if not files:
        return set()
    rels = [str(p.relative_to(root)).replace("\\", "/") for p in files]
    try:
        r = subprocess.run(["git", "-C", str(root), "status", "--porcelain", "--", *rels],
                           capture_output=True, text=True)
    except FileNotFoundError:
        return set()
    out = set()
    for line in r.stdout.splitlines():
        if len(line) > 3:
            out.add(line[3:].strip().strip('"').replace("\\", "/"))
    return out


def self_test():
    cases = [
        ("rust",
         'let u = "https://a//b/*c*/"; // tail\nlet v = r#"// no comment"#; /* one\n two */ let w = 2;\n',
         ["https://a//b/*c*/", 'r#"// no comment"#', "let w = 2;"], ["tail", "one", "two"]),
        ("rust",
         "fn f<'a>(x: &'a str) -> char { let c = '\\''; c } // e\n",
         ["fn f<'a>", "'\\''"], [" e"]),
        ("rust",
         "let x = 1; /* a /* nested */ still */ let y = 2;\n",
         ["let x = 1;", "let y = 2;"], ["a", "nested", "still"]),
        ("rust",
         'let s = br#"x // y"#; let z = "a//b"; // gone\n',
         ['br#"x // y"#', '"a//b"'], ["gone"]),
        ("ps",
         "$u = 'http://a//b'\n$u = \"has # sign\" # tail\n<# block\n line #>\nWrite-Output $u\n",
         ["http://a//b", "has # sign", "Write-Output $u"], ["tail", "block"]),
        ("hash",
         'name = "a#b" # tail\nlit = \'c#d\'\n# whole\nkey = 2\n',
         ['"a#b"', "'c#d'", "key = 2"], ["tail", "whole"]),
        ("sql",
         "SELECT 'it''s -- ok' -- tail\n/* b1\n b2 */ SELECT 2;\n",
         ["'it''s -- ok'", "SELECT 2;"], ["tail", "b1", "b2"]),
    ]
    failures = []
    for idx, (lang, src, present, absent) in enumerate(cases, 1):
        stripped, removed = scan(src, lang)
        if removed == 0:
            failures.append("case %d: no comment detected" % idx)
        for token in present:
            if token not in stripped:
                failures.append("case %d: lost %r" % (idx, token))
        for token in absent:
            if token in stripped:
                failures.append("case %d: kept comment %r" % (idx, token))
        if len(stripped.splitlines()) != len(src.splitlines()):
            failures.append("case %d: line count changed %d -> %d"
                            % (idx, len(src.splitlines()), len(stripped.splitlines())))
        again, removed2 = scan(stripped, lang)
        if again != stripped or removed2 != 0:
            failures.append("case %d: not idempotent" % idx)
    if failures:
        for f in failures:
            print("SELF-TEST FAIL: " + f, file=sys.stderr)
        return False
    print("SELF-TEST OK (%d cases, lexical / nested / raw / idempotent / line-preserving)" % len(cases))
    return True


def verify_rust(root, files):
    bad = []
    rust = [p for p in files if p.suffix == ".rs"]
    for p in rust:
        try:
            text = p.read_bytes().decode("utf-8")
        except (OSError, UnicodeDecodeError) as error:
            bad.append((str(p.relative_to(root)), [str(error)]))
            continue
        stripped, _ = scan(text, "rust")
        try:
            r = subprocess.run(
                ["rustfmt", "--emit", "stdout", "--edition", "2021", "--config", "skip_children=true"],
                input=stripped, capture_output=True, text=True)
        except FileNotFoundError:
            return None
        if r.returncode != 0:
            bad.append((str(p.relative_to(root)), r.stderr.strip().splitlines()[:2]))
    return bad


def main():
    ap = argparse.ArgumentParser(
        prog="strip_comments.py",
        description="Lexical comment stripper / linter for ReAssay source files.",
        epilog=(
            "examples:\n"
            "  python scripts/strip_comments.py --check\n"
            "  python scripts/strip_comments.py --check --verbose\n"
            "  python scripts/strip_comments.py --self-test\n"
            "  python scripts/strip_comments.py --verify-rust\n"
            "  python scripts/strip_comments.py --apply\n"
            "  python scripts/strip_comments.py --apply --allow-dirty\n\n"
            "default is read-only. --apply refuses to touch git-dirty files unless\n"
            "--allow-dirty is given. *.reuse/ trees are excluded (borrowed source\n"
            "contracts). Markdown is not code and is never scanned. Deleting a\n"
            "comment preserves its newlines so src/*.rs line numbers stay valid.\n"
        ),
        formatter_class=argparse.RawDescriptionHelpFormatter)
    g = ap.add_mutually_exclusive_group()
    g.add_argument("--check", action="store_true", help="linter mode: report comments, exit 1 if any (default)")
    g.add_argument("--apply", action="store_true", help="rewrite files, removing all comments")
    g.add_argument("--self-test", action="store_true", help="run built-in lexical fixtures")
    g.add_argument("--verify-rust", action="store_true", help="check stripped Rust still parses with rustfmt")
    ap.add_argument("--allow-dirty", action="store_true", help="--apply may rewrite git-dirty files")
    ap.add_argument("--verbose", action="store_true", help="list every file with comments")
    ap.add_argument("--root", default=None, help="repository root (default: parent of scripts/)")
    args = ap.parse_args()

    root = Path(args.root).resolve() if args.root else Path(__file__).resolve().parent.parent

    if args.self_test:
        return 0 if self_test() else 1

    files = collect(root)
    if args.verify_rust:
        bad = verify_rust(root, files)
        if bad is None:
            print("rustfmt not available; cannot verify", file=sys.stderr)
            return 2
        if bad:
            for name, err in bad:
                print("PARSE FAIL: %s : %s" % (name, " | ".join(err)), file=sys.stderr)
            return 1
        print("RUST PARSE OK (%d .rs files, stripped form)" % len([p for p in files if p.suffix == ".rs"]))
        return 0

    results = []
    unreadable = []
    for p in files:
        try:
            text = p.read_bytes().decode("utf-8")
        except (OSError, UnicodeDecodeError) as error:
            unreadable.append((str(p.relative_to(root)), str(error)))
            continue
        stripped, count = scan(text, LANGS[p.suffix])
        if count:
            results.append((p.relative_to(root), count, stripped != text))

    if args.apply:
        if not self_test():
            print("refusing --apply: self-test failed", file=sys.stderr)
            return 1
        dirty = dirty_files(root, files)
        changed = 0
        skipped = 0
        for name, _, _ in results:
            rel = str(name).replace("\\", "/")
            if rel in dirty and not args.allow_dirty:
                skipped += 1
                if args.verbose:
                    print("SKIP dirty: %s" % rel)
                continue
            p = root / name
            try:
                text = p.read_bytes().decode("utf-8")
            except (OSError, UnicodeDecodeError):
                skipped += 1
                continue
            stripped, _ = scan(text, LANGS[p.suffix])
            if stripped != text:
                p.write_bytes(stripped.encode("utf-8"))
                changed += 1
        print("APPLY: %d rewritten, %d skipped (git-dirty), %d files scanned"
              % (changed, skipped, len(files)))
        if skipped and not args.allow_dirty:
            print("use --allow-dirty to include uncommitted files", file=sys.stderr)
        return 0

    total = sum(r[1] for r in results)
    print("comments: %d segments in %d files (of %d scanned; %d extensions)"
          % (total, len(results), len(files), len(LANGS)))
    if unreadable:
        print("unreadable: %d files" % len(unreadable), file=sys.stderr)
        for name, error in unreadable[:5]:
            print("  %s : %s" % (name, error), file=sys.stderr)
    if args.verbose:
        for name, count, _ in results:
            print("  %-60s %d" % (str(name), count))
    elif results:
        for name, count, _ in results[:12]:
            print("  %-60s %d" % (str(name), count))
        if len(results) > 12:
            print("  ... %d more (--verbose)" % (len(results) - 12))
    return 1 if total else 0


if __name__ == "__main__":
    sys.exit(main())
