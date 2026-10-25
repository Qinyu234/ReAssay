"""判据：**同文件乱序到达 → 两者都 pending，等人裁决。**

> 用户 2026-10-25：**"同文件修改如果后来的先改了就需要回滚，然后裁决冲突。"**
> 确认：**两者都 pending，不自动选谁赢。**

## 什么叫乱序

```text
   上游在 t=10 看到内容 A，发出指令 X
   上游在 t=20 看到内容 B，发出指令 Y
   到达顺序：Y 先，X 后          ← 乱序
```

**按 ``seen_at`` 排，X 才该在前。** 但 X 后到，
所以如果照到达顺序执行，Y 先改了，X 再改就覆盖了"更晚看到的判断"。

## 为什么两条都标 STALE

我们不知道谁更对。两条都是"某人在某时刻看到的世界"——
**没有一条天然更权威**。自动选一个等于替人裁决，而判据说
"不进行任意歧视"、"不自动裁决"。
"""

from __future__ import annotations

from conftest import read, write

from myagi.io_gate import FakeIoFile
from myagi.metronome import Metronome
from myagi.types import Conflict, Status


# --------------------------------------------------------- 乱序识别


def test_later_seen_but_earlier_arrival_is_stale(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """B(t=20) 先到，A(t=10) 后到 → 两条都 STALE。"""
    io.write(write(1, "docs/a.md", "看到 B 时写的", seen_at=20.0))
    io.write(write(2, "docs/a.md", "看到 A 时写的", seen_at=10.0))

    tick = metronome.tick()

    assert [o.conflict for o in tick.outcomes] == [Conflict.STALE, Conflict.STALE]


def test_in_order_arrivals_are_not_stale(metronome: Metronome, io: FakeIoFile) -> None:
    """按时间顺序到达 → 正常，**不误报**。"""
    io.write(write(1, "docs/a.md", "先", seen_at=10.0))
    io.write(write(2, "docs/a.md", "后", seen_at=20.0))

    tick = metronome.tick()

    assert [o.conflict for o in tick.outcomes] == [Conflict.NONE, Conflict.NONE]


def test_different_files_are_not_stale(metronome: Metronome, io: FakeIoFile) -> None:
    """**不同文件之间没有顺序约束**——各改各的。"""
    io.write(write(1, "docs/a.md", "x", seen_at=20.0))
    io.write(write(2, "docs/b.md", "y", seen_at=10.0))

    tick = metronome.tick()

    assert [o.conflict for o in tick.outcomes] == [Conflict.NONE, Conflict.NONE]


def test_reads_do_not_participate(metronome: Metronome, io: FakeIoFile) -> None:
    """**读类指令不参与乱序判定**——它不改世界，没有冲突可言。"""
    io.write(read(1, "docs/a.md", seen_at=20.0))
    io.write(write(2, "docs/a.md", "y", seen_at=10.0))

    tick = metronome.tick()

    assert [o.conflict for o in tick.outcomes] == [Conflict.NONE, Conflict.NONE]


def test_same_timestamp_is_stale(metronome: Metronome, io: FakeIoFile) -> None:
    """**同一时刻的两条写入**同样无法判定先后 → STALE。"""
    io.write(write(1, "docs/a.md", "甲", seen_at=10.0))
    io.write(write(2, "docs/a.md", "乙", seen_at=10.0))

    tick = metronome.tick()

    assert all(o.conflict is Conflict.STALE for o in tick.outcomes)


def test_stale_neither_applies(metronome: Metronome, io: FakeIoFile) -> None:
    """**两条都不生效。** 自动选一个就是替人裁决。"""
    io.write(write(1, "docs/a.md", "看到 B 时写的", seen_at=20.0))
    io.write(write(2, "docs/a.md", "看到 A 时写的", seen_at=10.0))

    metronome.tick()

    assert metronome.text.read("docs/a.md") == ""


def test_stale_entries_are_pending(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(write(1, "docs/a.md", "b", seen_at=20.0))
    io.write(write(2, "docs/a.md", "a", seen_at=10.0))
    tick = metronome.tick()

    assert all(e.status is Status.PENDING for e in tick.entries)
    assert len(metronome.pending_conflicts()) == 2


def test_stale_outcome_names_the_instruction(metronome: Metronome, io: FakeIoFile) -> None:
    """报告里带 ``seen_at``——不然人看不出哪条更早。"""
    io.write(write(1, "docs/a.md", "b", seen_at=20.0))
    io.write(write(2, "docs/a.md", "a", seen_at=10.0))
    tick = metronome.tick()

    assert "seen_at=20" in tick.outcomes[0].body
    assert "seen_at=10" in tick.outcomes[1].body


def test_three_way_disorder(metronome: Metronome, io: FakeIoFile) -> None:
    """三条乱序 → 三条都 STALE。"""
    io.write(write(1, "docs/a.md", "t30", seen_at=30.0))
    io.write(write(2, "docs/a.md", "t10", seen_at=10.0))
    io.write(write(3, "docs/a.md", "t20", seen_at=20.0))

    tick = metronome.tick()

    assert all(o.conflict is Conflict.STALE for o in tick.outcomes)


def test_disorder_across_ticks_is_not_detected(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**跨拍的乱序不检测**——这是一个已知的边界。

    ``_stale_seqs`` 只看**同一批**未消费的指令。
    如果先到的先被消费了，后来的就只跟"已生效的内容"打交道，
    那属于另一类问题（覆盖），不是乱序。

    这条测试把边界写清楚：**不要以为它管所有时序问题。**
    """
    io.write(write(1, "docs/a.md", "t20", seen_at=20.0))
    metronome.tick()

    io.write(write(2, "docs/a.md", "t10", seen_at=10.0))
    tick = metronome.tick()

    # 只有一条，没有可比对象
    assert tick.outcomes[0].conflict is Conflict.NONE
    assert metronome.text.read("docs/a.md") == "t10"
