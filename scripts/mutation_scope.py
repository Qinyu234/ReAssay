#!/usr/bin/env python3
"""**按环复杂度配置 mutation 范围。**

## 用户 2026-10-25

> **"mut 保证环都测试到。"**

这句话要能核对，就得先回答一个前置问题：**哪些环值得花时间变异？**

`mutmut` 会对**每一行**生成变体。800+ 个变体里，大量落在
`return None` / `x = y` 这种**没有环**的地方。把它们跑完要几十分钟，
而它们回答的问题是"这行有没有被执行过"——那是覆盖率，不是 mutation。

## 所以这里做的是**排序**，不是砍掉

| radon 等级 | 含义 | 处理 |
|---|---|---|
| **A**（1–5） | 直线或一两个分支 | 变 |
| **B**（6–10） | 有真分支 | 变（**优先看一眼**） |
| **C**（11–20） | 分支多 | 变，但**先确认它是嵌套还是平铺** |

**不跳过任何等级。** 只是把清单打出来，让人知道钱花在哪。

## 为什么 C(12) 的 `handle_text_verb` 不是坏味道

它是 11 个平铺的 `if v is VERB: return ...`，每个分支复杂度 1。
radon 数出 12 是因为它数**分支数**，不是**嵌套深度**。
真正的 God Object 判据是**粒度**不是大小（`external-practice.md` §5.5）——
这个函数**只做一件事**：动词 → 文本操作。粒度是对的。

**但它的 11 个分支每个都必须被杀掉**——否则"注册了这个动词"和
"它真的做对了"之间就没有连接。这正是 mutation 要回答的。
"""

from __future__ import annotations

import subprocess
import sys

#: 用户定的判决：**有存活变体就红**。
#: 这里不实现判决，只回答"哪些函数值得优先看"。
_PRIORITY = ("C", "B", "A")


def main() -> int:
    proc = subprocess.run(
        [sys.executable, "-m", "radon", "cc", "src/reassay", "-s", "-j"],
        capture_output=True,
        text=True,
        check=True,
    )
    import json

    data = json.loads(proc.stdout)

    rows: list[tuple[str, str, int, str]] = []
    for path, blocks in data.items():
        for block in blocks:
            rank = block["rank"]
            rows.append((str(rank), path, int(block["complexity"]), str(block["name"])))

    rows.sort(key=lambda r: (-int(r[2]), r[1], r[3]))

    print("=" * 66)
    print(" mutation 范围（按环复杂度排序，不是按行数）")
    print("=" * 66)
    print()
    print(f"{'等级':<4}{'复杂度':>6}  {'位置':<44}函数")
    print("-" * 66)
    for rank, path, complexity, name in rows:
        if complexity < 4:
            continue
        print(f"{rank:<4}{complexity:>6}  {path:<44}{name}")
    print("-" * 66)

    total = len(rows)
    by_rank = {r: sum(1 for row in rows if row[0] == r) for r in _PRIORITY}
    print(f"共 {total} 个块：" + "  ".join(f"{r}={n}" for r, n in by_rank.items()))
    print()

    below = [row for row in rows if int(row[2]) < 4]
    print(f"其中 {len(below)} 个块复杂度 < 4（直线代码）。")
    print("**它们仍然要变异**——只是预期大部分会被现有测试直接杀掉。")
    print()

    worst = rows[0]
    print(f"最高: {worst[3]} = {worst[0]}({worst[2]})")
    if worst[0] == "C":
        print()
        print("先确认它是**嵌套**还是**平铺**：")
        print("  平铺的 long if-chain 粒度是对的，radon 数的是分支数不是深度。")
        print("  嵌套才是真该拆的。判据看粒度不看行数。")
    print()
    print("下一步: bash scripts/run_mutation.sh")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
