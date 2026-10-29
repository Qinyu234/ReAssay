#!/usr/bin/env python
"""导出存活变体的**改动**，纯 Python 实现。

`show_all_survivors.sh` 走 shell 管道，key 里的特殊字符（``ǁ``）
和分组名前缀会互相干扰。这个文件直接读 ``.meta``，
用 ``mutmut show`` 的原始输出，不经过任何 sed/grep。

用法：
    uv run python scripts/dump_survivors.py Record._build
    uv run python scripts/dump_survivors.py            # 全部
"""

from __future__ import annotations

import collections
import json
import pathlib
import subprocess
import sys

sys.stdout.reconfigure(encoding="utf-8")

MUTANTS = pathlib.Path("mutants/src/reassay")
SEP = "\u01c1"


def survivors(needle: str) -> dict[str, list[str]]:
    groups: dict[str, list[str]] = collections.defaultdict(list)
    if not MUTANTS.exists():
        return groups
    for meta_file in sorted(MUTANTS.glob("*.meta")):
        meta = json.loads(meta_file.read_text(encoding="utf-8"))
        for key, code in meta["exit_code_by_key"].items():
            if code != 0:
                continue
            fn = key.rsplit("__mutmut_", 1)[0]
            if needle and needle not in fn:
                continue
            groups[fn].append(key)
    return groups


def diff_of(key: str) -> list[str]:
    proc = subprocess.run(
        [sys.executable, "-m", "mutmut", "show", key],
        capture_output=True,
        text=True,
    )
    out = []
    for line in proc.stdout.splitlines():
        if line.startswith(("+++", "---", "@@", "# ")):
            continue
        if line.startswith(("+", "-")):
            out.append(line)
    return out


def main(argv: list[str]) -> int:
    needle = argv[1] if len(argv) > 1 else ""
    groups = survivors(needle)
    if not groups:
        print("没有匹配的存活变体。")
        return 0

    total = 0
    for fn in sorted(groups, key=lambda f: -len(groups[f])):
        keys = groups[fn]
        total += len(keys)
        print(f"\n{'=' * 70}")
        print(f"{fn.replace(SEP, '.')}   ({len(keys)} 个存活)")
        print("=" * 70)
        for key in sorted(keys, key=lambda k: int(k.rsplit("_", 1)[-1])):
            print(f"\n--- {key.rsplit('_', 1)[-1]}")
            for line in diff_of(key):
                print(f"  {line}")
    print(f"\n合计 {total} 个存活变体。")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
