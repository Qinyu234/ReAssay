"""判据：**冲突按"结果是否相同"判定，不按时间先后。**

> 用户 2026-10-25：**"先判断明显不会有交集，再使用副本进行对比。"**
> **"可以直接运行后判断是否相同。不同则进行判定。"**
> **"跑完对比如果相同，就静默通行。如果不同则 pending，等待判断。"**

## 这个判据为什么比"按时间"准

旧判据只看 target 字符串相同、时间先后。**换了顺序结果一样的两条指令，
没有理由打扰人**——所以判"结果"，不判"时间"。

只有读写之后这条判据不需要额外解释：两个动作要么写同一路径、要么不写。
"""

from __future__ import annotations

import pytest
from conftest import read, write

from reassay.io_gate import default_registry, FakeIoFile
from reassay.metronome import Metronome
from reassay.types import Conflict, Status


# ------------------------------------------------- 两条 write 会互相覆盖


def test_two_writes_to_same_file_conflict(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """内容互相覆盖 → 两条都 pending。

    **不管时间先后**——即使按顺序到达，两条 write 也是互相覆盖的。
    """
    io.write(write(1, "docs/a.md", "甲", seen_at=10.0))
    io.write(write(2, "docs/a.md", "乙", seen_at=20.0))

    tick = metronome.tick()

    assert [o.conflict for o in tick.outcomes] == [Conflict.STALE, Conflict.STALE]


def test_conflicting_writes_neither_applies(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**两条都不生效。** 自动选一个就是替人裁决。"""
    io.write(write(1, "docs/a.md", "甲", seen_at=10.0))
    io.write(write(2, "docs/a.md", "乙", seen_at=20.0))

    metronome.tick()

    assert metronome.text.read("docs/a.md") == ""


def test_conflicting_entries_are_pending(
    metronome: Metronome, io: FakeIoFile
) -> None:
    io.write(write(1, "docs/a.md", "甲", seen_at=10.0))
    io.write(write(2, "docs/a.md", "乙", seen_at=20.0))
    tick = metronome.tick()

    assert all(e.status is Status.PENDING for e in tick.entries)
    assert len(metronome.pending_conflicts()) == 2


# ------------------------------------------------- 不同文件不冲突


def test_different_files_do_not_conflict(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**路径不相交 → 快筛就挡掉了，不花代价跑副本。**"""
    io.write(write(1, "docs/a.md", "x", seen_at=10.0))
    io.write(write(2, "docs/b.md", "y", seen_at=20.0))

    tick = metronome.tick()

    assert [o.conflict for o in tick.outcomes] == [Conflict.NONE, Conflict.NONE]
    assert metronome.text.read("docs/a.md") == "x"
    assert metronome.text.read("docs/b.md") == "y"


def test_reads_do_not_participate(metronome: Metronome, io: FakeIoFile) -> None:
    """**读类指令不改世界，没有冲突可言。**"""
    io.write(read(1, "docs/a.md", seen_at=20.0))
    io.write(write(2, "docs/a.md", "y", seen_at=10.0))

    tick = metronome.tick()

    assert [o.conflict for o in tick.outcomes] == [Conflict.NONE, Conflict.NONE]


# ------------------------------------- 核心判据：交换顺序结果会不会变


def test_overlap_is_order_dependent_content_difference() -> None:
    """**判据是"先A后B，先B后A有区别"**（用户 2026-10-25）。

    两条写同一路径、内容不同 → 换顺序最终内容不同 → 冲突。

    ## 只剩读写之后这条测试变简单了

    上一版这里是 ``edit`` vs ``move`` 的例子，还要论证"内容维度与路径维度
    看起来不相交，但跑出来相交"。只有读写之后，两个动作要么都写同一路径、
    要么不写——判据不变，但不再需要那个绕。
    """
    from reassay.metronome import VirtualText
    from reassay.types import Lock, Workspace

    ws = Workspace(
        name="w",
        paths=("docs/",),
        locks=(Lock("docs/keep.md", "别动我"),),
    )
    text = VirtualText(ws)
    text.apply("docs/a.md", "hello world")
    io = FakeIoFile()

    io.write(write(1, "docs/a.md", "甲", seen_at=10.0))
    io.write(write(2, "docs/a.md", "乙", seen_at=20.0))

    m = Metronome(io=io, text=text, clock=_clock(), interval=0, registry=default_registry())
    tick = m.tick()

    assert [o.conflict for o in tick.outcomes] == [Conflict.STALE, Conflict.STALE]

def test_verify_commutativity_directly() -> None:
    """**直接验交换顺序**——判据就是这个，不该只在间接用例里验。

    两条写**同一内容**，交换顺序结果相同 → 不冲突。
    """
    from reassay.metronome import VirtualText
    from reassay.types import Instruction, InstructionVerb, Kind, Workspace

    ws = Workspace(name="w", paths=("docs/",))
    text = VirtualText(ws)
    text.apply("docs/a.md", "hello world")
    io = FakeIoFile()

    a = Instruction(
        seq=1, verb=InstructionVerb.WRITE, target="docs/a.md",
        origin=Kind.MODEL, seen_at=10.0, arg={"content": "bye"},
    )
    b = Instruction(
        seq=2, verb=InstructionVerb.WRITE, target="docs/a.md",
        origin=Kind.MODEL, seen_at=20.0, arg={"content": "bye"},
    )

    m = Metronome(io=io, text=text, clock=_clock(), interval=0, registry=default_registry())

    # 两条写的是同一个结果 → 交换顺序结果相同 → 不该冲突
    assert m._overlap(a, b) is False


def test_overlap_detects_order_dependence() -> None:
    """两条写不同内容 → 顺序依赖 → 算冲突。"""
    from reassay.metronome import VirtualText
    from reassay.types import Instruction, InstructionVerb, Kind, Workspace

    text = VirtualText(Workspace(name="w", paths=("docs/",)))
    m = Metronome(io=FakeIoFile(), text=text, clock=_clock(), interval=0, registry=default_registry())

    a = Instruction(seq=1, verb=InstructionVerb.WRITE, target="docs/x.md",
                    origin=Kind.MODEL, seen_at=1.0, arg={"content": "甲"})
    b = Instruction(seq=2, verb=InstructionVerb.WRITE, target="docs/x.md",
                    origin=Kind.MODEL, seen_at=2.0, arg={"content": "乙"})

    assert m._overlap(a, b) is True


def test_overlap_is_false_for_same_content() -> None:
    """两条写同样内容 → 顺序无关 → 不算冲突。"""
    from reassay.metronome import VirtualText
    from reassay.types import Instruction, InstructionVerb, Kind, Workspace

    text = VirtualText(Workspace(name="w", paths=("docs/",)))
    m = Metronome(io=FakeIoFile(), text=text, clock=_clock(), interval=0, registry=default_registry())

    a = Instruction(seq=1, verb=InstructionVerb.WRITE, target="docs/x.md",
                    origin=Kind.MODEL, seen_at=1.0, arg={"content": "甲"})
    b = Instruction(seq=2, verb=InstructionVerb.WRITE, target="docs/x.md",
                    origin=Kind.MODEL, seen_at=2.0, arg={"content": "甲"})

    assert m._overlap(a, b) is False


# ------------------------------------------------- 同路径包含关系


def test_directory_target_and_file_target_are_compared(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """写 ``docs/`` 与写 ``docs/a.md``：**两条都要参与配对，结果可交换。**

    ``docs/`` 会被规范化成 ``docs``，两个键不同 → 交换顺序结果一样 →
    **静默通行**。这正是"按结果判冲突"该给出的答案：两条写的是
    不同的键，谁也不覆盖谁。
    """
    io.write(write(1, "docs/a.md", "x", seen_at=10.0))
    io.write(write(2, "docs/", "y", seen_at=20.0))

    tick = metronome.tick()
    assert [o.conflict for o in tick.outcomes] == [Conflict.NONE, Conflict.OUT_OF_SCOPE]


# ------------------------------------------------- 三条以上


def test_three_writes_conflict(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(write(1, "docs/a.md", "甲", seen_at=10.0))
    io.write(write(2, "docs/a.md", "乙", seen_at=20.0))
    io.write(write(3, "docs/a.md", "丙", seen_at=30.0))

    tick = metronome.tick()

    assert all(o.conflict is Conflict.STALE for o in tick.outcomes)


def test_two_identical_writes_do_not_conflict(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**两条写同样内容 → 静默通行。**

    用户 2026-10-25：**"先A后B，先B后A有区别，如果没有就不用在意"**

    ```text
        先 A 后 B → "ABC"
        先 B 后 A → "ABC"        → 结果相同 → 不用管
    ```

    这是"可交换性"判据最直接的应用：
    两条指令的**顺序不影响结果**，就没有理由打扰人。

    ## 与前两版的区别

    - 比 ``seen_at``：会判冲突（错）
    - 比改动集交集：也会判冲突（**两条都改了 docs/a.md**，错）
    - 比交换顺序的结果：**相同 → 不冲突**（对）
    """
    io.write(write(1, "docs/a.md", "同样内容", seen_at=10.0))
    io.write(write(2, "docs/a.md", "同样内容", seen_at=20.0))

    tick = metronome.tick()

    assert [o.conflict for o in tick.outcomes] == [Conflict.NONE, Conflict.NONE]
    assert metronome.text.read("docs/a.md") == "同样内容"


def test_two_different_writes_do_conflict(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**两条写不同内容 → 结果取决于顺序 → 冲突。**

    ```text
        先 A("甲") 后 B("乙") → "乙"
        先 B("乙") 后 A("甲") → "甲"       → 不同 → 需要人判断
    ```
    """
    io.write(write(1, "docs/a.md", "甲", seen_at=10.0))
    io.write(write(2, "docs/a.md", "乙", seen_at=20.0))

    tick = metronome.tick()

    assert [o.conflict for o in tick.outcomes] == [Conflict.STALE, Conflict.STALE]


def test_write_back_original_is_silent(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**写回原内容** → 世界没变 → 静默通行。

    这是"改完与改之前相同"，和"两条指令之间相同"是两件事：
    这里只有**一条**指令，而它的净效果是空的。
    """
    metronome.text.apply("docs/a.md", "原内容")
    io.write(write(1, "docs/a.md", "原内容"))

    tick = metronome.tick()

    assert tick.outcomes[0].conflict is Conflict.NONE


def test_read_never_conflicts_with_a_write(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """读不参与冲突判定。

    读不改世界——交换顺序结果当然一样。这也是"只剩读写"之后
    冲突判定天然变小的原因：两方里只有一方会改世界。
    """
    io.write(read(1, "docs/a.md", seen_at=10.0))
    io.write(write(2, "docs/a.md", "内容", seen_at=20.0))

    tick = metronome.tick()

    assert all(o.conflict is not Conflict.STALE for o in tick.outcomes)

# ------------------------------------------------- 副本独立


def test_clone_is_independent() -> None:
    """副本必须**完全独立**——共享任何可变状态，
    "各跑一次"就变成"互相干扰"。"""
    from reassay.metronome import VirtualText
    from reassay.types import Workspace

    text = VirtualText(Workspace(name="w", paths=("docs/",)))
    text.apply("docs/a.md", "原文")

    twin = text.clone()
    twin.apply("docs/a.md", "副本改的")

    assert text.read("docs/a.md") == "原文"
    assert twin.read("docs/a.md") == "副本改的"


def test_clone_starts_from_the_same_state() -> None:
    from reassay.metronome import VirtualText
    from reassay.types import Lock, Workspace

    text = VirtualText(
        Workspace(name="w", paths=("docs/",), locks=(Lock("docs/p.md", "锁住"),))
    )
    twin = text.clone()

    assert twin.snapshot_state() == text.snapshot_state()


def _clock():
    from reassay.metronome import FakeClock

    return FakeClock()
