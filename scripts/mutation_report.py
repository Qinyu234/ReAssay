#!/usr/bin/env python
"""统计并分类 mutation 存活变体。

用法：
    uv run python scripts/mutation_report.py

读 ``mutants/src/reassay/*.meta``（mutmut 的缓存），
按函数分组输出存活数。**不依赖 ``mutmut results``**——
那个命令在某些环境下返回空，而 meta 文件是 mutmut 自己写的真源。
"""

from __future__ import annotations

import collections
import pathlib
import sys

sys.stdout.reconfigure(encoding="utf-8")

MUTANTS = pathlib.Path("mutants/src/reassay")
SEP = "\u01c1"  # mutmut 的名字分隔符 ǁ


def main() -> int:
    if not MUTANTS.exists():
        print("找不到 mutants/src/reassay —— 先跑 scripts/run_mutation.sh")
        return 1

    survived: collections.Counter[str] = collections.Counter()
    killed = 0
    notests = 0

    for meta_file in sorted(MUTANTS.glob("*.meta")):
        import json

        meta = json.loads(meta_file.read_text(encoding="utf-8"))
        for key, code in meta["exit_code_by_key"].items():
            fn = key.rsplit("__mutmut_", 1)[0].replace(SEP, ".")
            if code == 0:
                survived[fn] += 1
            elif code == 1:
                killed += 1
            else:
                notests += 1

    total_survived = sum(survived.values())
    total = killed + total_survived + notests
    score = killed / total * 100 if total else 0.0

    print(f"总变体   : {total}")
    print(f"被杀     : {killed}")
    print(f"存活     : {total_survived}")
    print(f"无测试   : {notests}")
    print(f"mutation score: {score:.1f}%")
    print()
    print("存活变体按函数分组：")
    for fn, n in survived.most_common():
        print(f"  {n:4d}  {fn}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
