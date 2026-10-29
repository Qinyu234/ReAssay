#!/usr/bin/env python
"""列出存活变体，**按函数分组，带原始 key**。

`mutation_report.py` 只给计数。这个给**具体的变体名**——
要处理存活变体，先得知道"哪一行被改成了什么"。

用法：
    uv run python scripts/survivors.py            # 全部
    uv run python scripts/survivors.py _execute   # 只看某个函数
"""

from __future__ import annotations

import collections
import json
import pathlib
import sys

sys.stdout.reconfigure(encoding="utf-8")

MUTANTS = pathlib.Path("mutants/src/reassay")
SEP = "\u01c1"


def load() -> dict[str, list[str]]:
    groups: dict[str, list[str]] = collections.defaultdict(list)
    if not MUTANTS.exists():
        return groups
    for meta_file in sorted(MUTANTS.glob("*.meta")):
        meta = json.loads(meta_file.read_text(encoding="utf-8"))
        for key, code in meta["exit_code_by_key"].items():
            if code == 0:
                groups[key.rsplit("__mutmut_", 1)[0]].append(key)
    return groups


def main(argv: list[str]) -> int:
    groups = load()
    if not groups:
        print("没有存活变体，或者还没跑过 mutation。")
        return 0

    needle = argv[1] if len(argv) > 1 else ""
    total = 0
    for fn in sorted(groups, key=lambda f: -len(groups[f])):
        if needle and needle not in fn:
            continue
        shown = fn.replace(SEP, ".")
        print(f"\n=== {shown}  ({len(groups[fn])} 个存活)")
        for key in groups[fn]:
            print(f"  {key}")
        total += len(groups[fn])

    print(f"\n合计 {total} 个存活变体。")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
