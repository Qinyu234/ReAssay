"""**mutation 第十批**：`_stale_seqs` 的快筛与过滤。

## 存活变体

```text
-        and i.target
-        and _mutates_world(i.verb)
+        and i.target or _mutates_world(i.verb)
...
-            if not _may_intersect(a.target, b.target):
-                continue
+            if not _may_intersect(a.target, b.target):
+                break
```

## `continue` → `break` 是最危险的一个

`_stale_seqs` 是**两两配对**扫的。``break`` 一出现，
**第一个不相交的配对之后就全不看了**——
于是排在后面的真冲突会被**静默漏掉**。

用户 2026-10-25 的原始要求：

> **"先判断明显不会有交集，再使用副本进行对比"**

"明显不会有交集"是**跳过这一对**，不是**跳过剩下所有**。

## 为什么现有测试杀不掉它

现有冲突测试最多两条指令。两条时"第一对就不相交"和
"剩下都不相交"是同一件事，``continue`` 与 ``break`` 无差别。

**必须三条以上**，且让**前一对不相交、后一对相交**。
"""

from __future__ import annotations

import pytest

from myagi.io_gate import FakeIoFile, default_registry, parse_instructions
from myagi.metronome import FakeClock, Metronome, VirtualText
from myagi.types import Instruction, InstructionVerb, Kind, Workspace


def _m(rows: list[str]) -> Metronome:
    instructions = parse_instructions(
        rows,
        start_seq=0,
        registry=default_registry(),
        origin=Kind.MODEL,
        seen_at=1.0,
        user_id="t",
    )
    io = FakeIoFile()
    for i in instructions:
        io.write(i)
    return Metronome(
        io=io,
        text=VirtualText(Workspace(name="w", paths=("docs/",))),
        clock=FakeClock(0.0),
        interval=0.0,
        registry=default_registry(),
    )


def _write(target: str, content: str) -> str:
    return f'{{"verb": "write", "target": "{target}", "arg": {{"content": "{content}"}}}}'


# ============================================ continue 不是 break


class TestSkipIsNotBreak:
    """杀 ``_stale_seqs__mutmut_15``：``continue`` → ``break``。"""

    def test_conflict_after_a_disjoint_pair_is_still_found(self) -> None:
        """**前三对不相交，第四对冲突**——冲突必须被找到。

        指令顺序（两两配对共 6 对）：

        | 对 | a | b | 相交？ |
        |---|---|---|---|
        | 0 | docs/a | docs/b | 否 |
        | 1 | docs/a | docs/c | 否 |
        | 2 | docs/a | docs/a(甲) | 是 |
        | 3 | docs/b | docs/c | 否 |
        | 4 | docs/b | docs/a(甲) | 否 |
        | 5 | docs/c | docs/a(甲) | 否 |

        真实冲突只有 ``docs/a`` 的两次写。``break`` 版会在第 0 对就停下，
        **一条 pending 都没有**。
        """
        m = _m(
            [
                _write("docs/a.md", "第一次"),
                _write("docs/b.md", "别处"),
                _write("docs/c.md", "又一处"),
                _write("docs/a.md", "第二次"),
            ]
        )
        m.tick()
        assert m.snapshot().conflicts == 2, "第一对不相交不能挡住后面的冲突"

    def test_disjoint_batch_never_pends(self) -> None:
        """全不相交 → **一条 pending 都没有**（快筛做对了）。"""
        m = _m(
            [
                _write("docs/a.md", "甲"),
                _write("docs/b.md", "乙"),
                _write("docs/c.md", "丙"),
            ]
        )
        m.tick()
        assert m.snapshot().conflicts == 0


# ============================================ 过滤条件


class TestMutableFilter:
    """杀 ``_stale_seqs__mutmut_{2,3,5,11,12}``。"""

    def test_read_does_not_participate(self) -> None:
        """``read`` 不改世界，**不参与配对**——读两次不该冲突。"""
        m = _m(
            [
                '{"verb": "read", "target": "docs/a.md"}',
                '{"verb": "read", "target": "docs/a.md"}',
            ]
        )
        m.tick()
        assert m.snapshot().conflicts == 0

    def test_resolve_does_not_participate(self) -> None:
        """``resolve`` 单独处理，**不进配对循环**。"""
        m = _m(
            [
                '{"verb": "resolve", "target": "docs/a.md", "arg": {"resolution": "rollback"}}',
                '{"verb": "resolve", "target": "docs/a.md", "arg": {"resolution": "baseline"}}',
            ]
        )
        m.tick()
        assert m.snapshot().conflicts == 0

    def test_empty_target_still_pairs_conservatively(self) -> None:
        """没有 ``target`` 的两条写：**保守地仍然配对**。

        ## 这条一开始写反了，反例很有价值

        我先断言"空目标不参与配对 → 0 冲突"，fuzzing 立刻给出反例：
        实际是 **2**。查下去发现 ``_may_intersect`` 里

        ```python
        na, nb = _norm(a), _norm(b)
        if na is None or nb is None:
            return True   # 规范不了的路径不拦（保守）
        ```

        ``_normalize("")`` 返回 ``None``，所以空路径**当作可能相交**。

        ## 哪个对？

        **保守那个对。** 判据是"不冲突就静默通行"——
        静默通行是**放行**，所以放行必须有依据。
        "判定不出来"不等于"一定无交集"，这时应当**不动**、
        交给人在 pending 里看一眼。

        这与 ``InstructionRegistry.register`` 拒绝
        ``requires_lock_check=False`` 是同一条：**拿不准就别放行。**
        """
        m = _m(
            [
                '{"verb": "write", "arg": {"content": "甲"}}',
                '{"verb": "write", "arg": {"content": "乙"}}',
            ]
        )
        m.tick()
        assert m.snapshot().conflicts == 2, "空路径判定不出来 → 保守配对，不静默放行"

    def test_list_stat_do_not_participate(self) -> None:
        """只读的常见文件操作也不参与。"""
        m = _m(
            [
                '{"verb": "list", "target": "docs/"}',
                '{"verb": "stat", "target": "docs/"}',
            ]
        )
        m.tick()
        assert m.snapshot().conflicts == 0


# ============================================ 配对是"两两"


class TestPairwiseScan:
    """冲突判定必须扫**所有**配对，不是只扫相邻。"""

    def test_first_and_last_conflict(self) -> None:
        """**首尾**两条冲突，中间隔两条不相交的——也必须找到。"""
        m = _m(
            [
                _write("docs/a.md", "甲"),
                _write("docs/b.md", "乙"),
                _write("docs/c.md", "丙"),
                _write("docs/a.md", "丁"),
            ]
        )
        m.tick()
        assert m.snapshot().conflicts == 2

    def test_three_way_conflict_marks_all_three(self) -> None:
        """三条写同一路径、内容不同 → **三条都 pending**。"""
        m = _m(
            [
                _write("docs/a.md", "甲"),
                _write("docs/a.md", "乙"),
                _write("docs/a.md", "丙"),
            ]
        )
        m.tick()
        assert m.snapshot().conflicts == 3

    def test_three_identical_writes_never_pend(self) -> None:
        """三条写同一路径、**内容相同** → 一条都不 pending。"""
        m = _m(
            [
                _write("docs/a.md", "同"),
                _write("docs/a.md", "同"),
                _write("docs/a.md", "同"),
            ]
        )
        m.tick()
        assert m.snapshot().conflicts == 0
