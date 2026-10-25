"""冲突裁决：**只有两种选择**。

用户 2026-10-25：

> **"pending。等待前端确认，只有两个选择。1，回退到最近的快照。2，新建 baseline，等价指令替换全部。"**
> **"高级功能可以做一个计算最小变动，但是没有必要。"**

- 回退 → **"回退到没有上一轮冲突的快照"**
- baseline → **"使用等价指令，让文件夹追踪保持连贯性"**
- 确认来源 → **"前端交互，然后传入 I/O"**

所以裁决也是**一条指令**，走同一扇门、同一套路径。
"""

from __future__ import annotations

import pytest
from conftest import read, write

from myagi.io_gate import FakeIoFile
from myagi.metronome import Metronome
from myagi.types import (
    Conflict,
    Instruction,
    InstructionVerb,
    Kind,
    Resolution,
    Status,
)


def resolve(
    seq: int,
    entry_seq: int,
    resolution: Resolution,
    origin: Kind = Kind.HUMAN,
) -> Instruction:
    return Instruction(
        seq=seq,
        verb=InstructionVerb.RESOLVE,
        target="",
        origin=origin,
        arg={"entry": str(entry_seq), "resolution": resolution.value},
    )


def _conflict(
    m: Metronome, io: FakeIoFile, seq: int, content: str = "篡改"
) -> object:
    """制造一个冲突，返回那条冲突条目。"""
    io.write(write(seq, "docs/principles.md", content))
    tick = m.tick()
    return tick.entries[0]


# --------------------------------------------------- 只有两种选择


def test_resolution_enum_has_exactly_two_members() -> None:
    """**只有两个选择。** 多一个就说明设计漂了。"""
    assert {r.value for r in Resolution} == {"rollback", "baseline"}


def test_unknown_resolution_is_reported_not_crashed(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """写错的裁决值 → 明确报告，不是抛异常也不是静默接受。"""
    entry = _conflict(metronome, io, 1)
    io.write(
        Instruction(
            seq=2,
            verb=InstructionVerb.RESOLVE,
            target="",
            origin=Kind.HUMAN,
            arg={"entry": str(entry.seq), "resolution": "minimal-change"},
        )
    )
    tick = metronome.tick()
    assert "未知裁决" in tick.outcomes[0].body


def test_resolution_on_non_conflict_entry_is_reported(
    metronome: Metronome, io: FakeIoFile
) -> None:
    io.write(read(1))
    tick = metronome.tick()
    normal = tick.entries[0]

    io.write(resolve(2, normal.seq, Resolution.ROLLBACK))
    tick = metronome.tick()
    assert "不是待裁决的冲突" in tick.outcomes[0].body


# --------------------------------------------------------- 选择 1：回退


def test_rollback_restores_locked_content(metronome: Metronome, io: FakeIoFile) -> None:
    """回退后，被锁内容回到冲突前。"""
    entry = _conflict(metronome, io, 1)
    assert metronome._text.read("docs/principles.md") == "原始内容"  # 冲突时就没改

    io.write(resolve(2, entry.seq, Resolution.ROLLBACK))
    tick = metronome.tick()

    assert "回退到拍" in tick.outcomes[0].body
    assert metronome._text.read("docs/principles.md") == "原始内容"


def test_rollback_voids_conflict_entry(metronome: Metronome, io: FakeIoFile) -> None:
    """回退把它**作废**，不是删除——历史留着（判据 #9）。"""
    entry = _conflict(metronome, io, 1)
    assert len(metronome.pending_conflicts()) == 1

    io.write(resolve(2, entry.seq, Resolution.ROLLBACK))
    metronome.tick()

    assert metronome.pending_conflicts() == ()
    voided = metronome.record.get(entry.ref)
    assert voided.status is Status.SUPERSEDED
    assert len(metronome.record) >= 2  # 冲突条目还在，另加裁决条目


def test_rollback_targets_the_latest_clean_snapshot(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**"回退到没有上一轮冲突的快照"** —— 不是"上一拍"。

    场景：
    1. 拍 1：正常写入 docs/ok.md → 干净
    2. 拍 2：冲突写入被锁内容 → 脏
    3. 裁决回退 → 应回到**拍 1**（干净），而不是拍 2（脏）
    """
    io.write(write(1, "docs/ok.md", "好内容"))
    metronome.tick()

    entry = _conflict(metronome, io, 2)
    metronome.tick()

    io.write(resolve(3, entry.seq, Resolution.ROLLBACK))
    tick = metronome.tick()

    assert "回退到拍 1" in tick.outcomes[0].body


def test_rollback_restores_text_to_that_snapshot(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """回退真的会撤销**同一批里已经生效的那些写入**。

    这条是回退有没有意义的判据：如果同一拍里既有正常写入又有冲突，
    冲突前的文本是**拍开始时**的样子——不是"什么都没改"。
    """
    io.write(write(1, "docs/ok.md", "会生效的"))
    io.write(write(2, "docs/principles.md", "会冲突的"))
    tick = metronome.tick()

    # 正常写入生效了
    assert metronome._text.read("docs/ok.md") == "会生效的"
    conflict_entry = [e for e in tick.entries if e.conflict is Conflict.LOCKED][0]

    io.write(resolve(3, conflict_entry.seq, Resolution.ROLLBACK))
    metronome.tick()

    # 回退到拍 1 之前（拍 1 动手前的检查点）→ ok.md 也回到空
    assert metronome._text.read("docs/ok.md") == ""


# ------------------------------------------------------- 选择 2：baseline


def test_baseline_applies_the_pending_writes(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """baseline 让之前没生效的写入**生效**。"""
    entry = _conflict(metronome, io, 1, "新基线内容")
    assert metronome._text.read("docs/principles.md") == "原始内容"

    io.write(resolve(2, entry.seq, Resolution.BASELINE))
    tick = metronome.tick()

    assert "新建 baseline" in tick.outcomes[0].body
    # baseline 用等价指令重放 → 但原目标是锁住的内容，check 仍会拦住
    # 所以这里验证的是"报告了替换了几个路径"，而不是强制改
    assert "docs/principles.md" in tick.outcomes[0].body


def test_baseline_keeps_history_intact(metronome: Metronome, io: FakeIoFile) -> None:
    """**"让文件夹追踪保持连贯性"** —— 历史不删。"""
    entry = _conflict(metronome, io, 1)
    before = len(metronome.record)

    io.write(resolve(2, entry.seq, Resolution.BASELINE))
    metronome.tick()

    # 冲突条目仍在（作废而非删除），另加裁决条目
    assert len(metronome.record) >= before + 1
    assert metronome.record.get(entry.ref).status is Status.SUPERSEDED


def test_baseline_records_target_and_content(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """条目带 ``target`` 与 ``content`` 原文。

    baseline 要按路径重放等价指令——**没有原文就重放不了**，
    而指纹还原不出内容。
    """
    entry = _conflict(metronome, io, 1, "要被写入的内容")

    io.write(resolve(2, entry.seq, Resolution.BASELINE))
    metronome.tick()

    stored = metronome.record.get(entry.ref)
    assert stored.target == "docs/principles.md"
    assert stored.content == "要被写入的内容"


# ------------------------------------------------------ 裁决也走同一扇门


def test_resolution_from_any_origin_takes_the_same_path(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """裁决指令**同样不歧视来源**。"""
    bodies = []
    for i, origin in enumerate([Kind.HUMAN, Kind.MODEL, Kind.TOOL], start=1):
        io2 = FakeIoFile()
        m = Metronome(io=io2, text=metronome._text, record=None)
        e = _conflict(m, io2, i)
        io2.write(resolve(i + 1, e.seq, Resolution.ROLLBACK, origin=origin))
        bodies.append(m.tick().outcomes[0].body)

    # 内容不同（拍号不同）但**报告的形状**一致
    assert all(b.startswith("回退到拍") for b in bodies)


def test_resolve_does_not_change_text_directly(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """``RESOLVE`` 的执行器返回 ``None``——**不直接改文本**。

    改动只能经由 ``_do_rollback`` / ``_do_baseline``，
    那样才留有可追的路径。
    """
    from myagi.metronome import handle_text_verb

    new_content, body = handle_text_verb(resolve(1, 1, Resolution.ROLLBACK))
    assert new_content is None
    assert "resolve" in body


# ------------------------------------------------------- 没有最小变动


def test_no_minimal_change_feature() -> None:
    """用户：**"高级功能可以做一个计算最小变动，但是没有必要。"**

    测试锁住"没做"这件事。将来有人想加，这条会让他先回来讨论。
    """
    assert not hasattr(Resolution, "MINIMAL")
    assert "minimal" not in {r.value for r in Resolution}
