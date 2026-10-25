"""判据：**冲突按"结果是否相同"判定，不按时间先后。**

> 用户 2026-10-25：**"先判断明显不会有交集，再使用副本进行对比。"**
> **"可以直接运行后判断是否相同。不同则进行判定。"**
> **"跑完对比如果相同，就静默通行。如果不同则 pending，等待判断。"**

## 这个判据为什么比"按时间"准

用户给的例子：

| 指令 A | 指令 B | 旧判据（按时间） | 新判据（按结果） |
|---|---|---|---|
| `string_replace`（动内容） | `mv a.md b.md`（动路径） | ❌ 判冲突 | ✅ **静默通行** |
| 两条 `write a.md` | | ✅ 判冲突 | ✅ 判冲突 |

**旧判据的问题是：它只看 target 字符串相同、时间先后。**
而 `string_replace` 和 `mv` 对同一个 `target` 做的完全是两件事——
它们的结果可以共存，没有理由打扰人。
"""

from __future__ import annotations

from conftest import read, write

from myagi.io_gate import FakeIoFile
from myagi.metronome import Metronome
from myagi.types import Conflict, Status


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


# ------------------------------------- 核心用例：内容操作 vs 路径操作


def test_content_op_and_path_op_can_coexist() -> None:
    """**用户 2026-10-25 给的例子。**

    `string_replace` 动内容，`mv` 动路径——**结果可以共存，静默通行。**

    这正是"先构建工作区再判断"想要的：
    不是"同一个 target 就冲突"，而是"实际改的东西撞不撞"。
    """
    from myagi.metronome import VirtualText
    from myagi.types import (
        Instruction,
        InstructionVerb,
        Kind,
        Lock,
        Workspace,
    )

    ws = Workspace(
        name="w",
        paths=("docs/",),
        locks=(Lock("docs/keep.md", "别动我"),),
    )
    text = VirtualText(ws)
    text.apply("docs/a.md", "hello world")
    io = FakeIoFile()

    # 两条都指向 docs/a.md，但一个动内容、一个动路径
    io.write(
        Instruction(
            seq=1,
            verb=InstructionVerb.EDIT,
            target="docs/a.md",
            origin=Kind.MODEL,
            seen_at=10.0,
            arg={"old": "hello", "new": "bye"},
        )
    )
    io.write(
        Instruction(
            seq=2,
            verb=InstructionVerb.MOVE,
            target="docs/a.md",
            origin=Kind.MODEL,
            seen_at=20.0,
            arg={"to": "docs/b.md"},
        )
    )

    m = Metronome(io=io, text=text, clock=_clock(), interval=0)
    tick = m.tick()

    assert [o.conflict for o in tick.outcomes] == [Conflict.NONE, Conflict.NONE], (
        "内容替换与路径迁移不该互相判冲突——它们的结果可以共存"
    )


# ------------------------------------------------- 同路径包含关系


def test_directory_op_and_file_op_are_compared(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """``docs`` 和 ``docs/a.md`` **可能相交**——快筛放行，走副本对比。"""
    from myagi.types import Instruction, InstructionVerb, Kind

    io.write(write(1, "docs/a.md", "x", seen_at=10.0))
    io.write(
        Instruction(
            seq=2,
            verb=InstructionVerb.BASH,
            target="docs",
            origin=Kind.MODEL,
            seen_at=20.0,
            arg={"command": "ls"},
        )
    )

    tick = metronome.tick()
    # bash 默认不真跑 → 状态相同 → 静默通行
    assert all(o.conflict is not Conflict.STALE for o in tick.outcomes)


# ------------------------------------------------- 三条以上


def test_three_writes_conflict(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(write(1, "docs/a.md", "甲", seen_at=10.0))
    io.write(write(2, "docs/a.md", "乙", seen_at=20.0))
    io.write(write(3, "docs/a.md", "丙", seen_at=30.0))

    tick = metronome.tick()

    assert all(o.conflict is Conflict.STALE for o in tick.outcomes)


def test_two_identical_writes_still_conflict(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**两条写同样内容 → 仍然 pending。**

    ## 这里要分清两种"相同"

    | 问的问题 | 例子 | 结论 |
    |---|---|---|
    | **两条指令之间**相同吗 | 两条都 `write "ABC"` | **仍然冲突** |
    | **改完与改之前**相同吗 | 原内容就是 `"ABC"`，写 `"ABC"` | **净改动为零，静默通行** |

    **前者不该放过**：两条都在改 ``docs/a.md``。
    即使这次要写的内容恰好一样，**第二个写入仍然是覆盖了第一条的位置**——
    而如果中间有别的东西动过它，结果就不同了。
    判定看的是"改动落在哪里"，不是"内容字面等不等"。

    后者是净效果为零（参见 ``test_write_back_original_is_silent``）。
    """
    io.write(write(1, "docs/a.md", "同样内容", seen_at=10.0))
    io.write(write(2, "docs/a.md", "同样内容", seen_at=20.0))

    tick = metronome.tick()

    assert [o.conflict for o in tick.outcomes] == [Conflict.STALE, Conflict.STALE]


def test_write_back_original_is_silent(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**写回原内容 → 净改动为零 → 静默通行。**

    这是"改完和以前一样"，与上面不同：这里只有**一条**指令，
    而它的净效果是空的——没动任何东西。
    """
    metronome.text.apply("docs/a.md", "原内容")
    io.write(write(1, "docs/a.md", "原内容"))

    tick = metronome.tick()

    assert tick.outcomes[0].conflict is Conflict.NONE


def test_empty_change_set_never_conflicts(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """净改动为零的指令不参与冲突判定。

    用 ``bash``：默认执行器只记录不跑，净改动为空。
    它和目标文件之间不可能有冲突——**因为它什么都没改**。
    """
    from myagi.types import Instruction, InstructionVerb, Kind

    io.write(write(1, "docs/a.md", "内容", seen_at=10.0))
    io.write(
        Instruction(
            seq=2,
            verb=InstructionVerb.BASH,
            target="docs/a.md",
            origin=Kind.MODEL,
            seen_at=20.0,
            arg={"command": "echo hi"},
        )
    )

    tick = metronome.tick()

    assert all(o.conflict is not Conflict.STALE for o in tick.outcomes)


# ------------------------------------------------- 副本独立


def test_clone_is_independent() -> None:
    """副本必须**完全独立**——共享任何可变状态，
    "各跑一次"就变成"互相干扰"。"""
    from myagi.metronome import VirtualText
    from myagi.types import Workspace

    text = VirtualText(Workspace(name="w", paths=("docs/",)))
    text.apply("docs/a.md", "原文")

    twin = text.clone()
    twin.apply("docs/a.md", "副本改的")

    assert text.read("docs/a.md") == "原文"
    assert twin.read("docs/a.md") == "副本改的"


def test_clone_starts_from_the_same_state() -> None:
    from myagi.metronome import VirtualText
    from myagi.types import Lock, Workspace

    text = VirtualText(
        Workspace(name="w", paths=("docs/",), locks=(Lock("docs/p.md", "锁住"),))
    )
    twin = text.clone()

    assert twin.snapshot_state() == text.snapshot_state()


def _clock():
    from myagi.metronome import FakeClock

    return FakeClock()
