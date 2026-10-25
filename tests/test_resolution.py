"""判据：**冲突裁决只有两种选择。**

> 用户 2026-10-25：**"pending。等待前端确认，只有两个选择。
> 1，回退到最近的快照。2，新建 baseline，等价指令替换全部。
> 高级功能可以做一个计算最小变动，但是没有必要。"**
>
> - 回退 = **"回退到没有上一轮冲突的快照"**
> - baseline = **"使用等价指令，让文件夹追踪保持连贯性"**
> - 确认来源 = **"前端交互，然后传入 I/O"**

## 两种选择的差别，一句话

**rollback 撤销整批（包括同批的正常写入）；baseline 接受这批改动并继续。**

来源是它们回到的时间点不同：
rollback 回**冲突那拍之前**，baseline 用**当前这批**重放。
"""

from __future__ import annotations

import pytest
from conftest import LOCKED_CONTENT, LOCKED_PATH, cause_conflict, read, resolve, write

from myagi.io_gate import FakeIoFile
from myagi.metronome import Metronome, VirtualText, handle_text_verb
from myagi.types import (
    Conflict,
    Instruction,
    InstructionVerb,
    Kind,
    Lock,
    Resolution,
    Status,
    Workspace,
)


# ------------------------------------------------------ 只有两个选择


def test_resolution_has_exactly_two_members() -> None:
    """**只有两个。** 多一个就说明设计漂了。"""
    assert {r.value for r in Resolution} == {"rollback", "baseline"}


def test_no_minimal_change_feature() -> None:
    """用户：**"高级功能可以做一个计算最小变动，但是没有必要。"**

    测试锁住"没做"这件事。将来想加的人会先看到这条。
    """
    assert not hasattr(Resolution, "MINIMAL")
    assert "minimal" not in {r.value for r in Resolution}


def test_resolve_does_not_change_text_by_itself() -> None:
    """``RESOLVE`` 的执行器返回 ``None``——改动只能经裁决分支发生。"""
    new_content, body = handle_text_verb(resolve(1, 1, Resolution.ROLLBACK))
    assert new_content is None
    assert "resolve" in body


# ------------------------------------------------------ 选择 1：rollback


def test_rollback_finds_the_tick_before_the_conflict(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**"回退到没有上一轮冲突的快照"** —— 不是"上一拍"。

    场景：拍 1 干净，拍 2 冲突。回退目标是**拍 1**。

    易错点：拍 2 的 ``snapshot.conflicts`` 是动手前算的（还是 0），
    所以"最后一个 ``conflicts == 0`` 的快照"会选中拍 2 自己。
    """
    io.write(write(1, "docs/ok.md", "好内容"))
    metronome.tick()

    entry = cause_conflict(metronome, io, 2)
    metronome.tick()

    io.write(resolve(3, entry.seq, Resolution.ROLLBACK))
    tick = metronome.tick()
    assert "回退到拍 1" in tick.outcomes[0].body


def test_rollback_first_tick_conflict_falls_back_to_start(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """第一拍就冲突 → 回到**拍 0**（系统启动状态），不是"无处可退"。

    外部第一条指令就撞锁是完全正常的情形，不该把问题推给调用方。
    """
    entry = cause_conflict(metronome, io, 1)
    io.write(resolve(2, entry.seq, Resolution.ROLLBACK))
    tick = metronome.tick()
    assert "回退到拍 0" in tick.outcomes[0].body


def test_rollback_voids_the_conflict_entry(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """作废不是删除——历史留着（判据 #9）。"""
    entry = cause_conflict(metronome, io, 1)
    io.write(resolve(2, entry.seq, Resolution.ROLLBACK))
    metronome.tick()

    assert metronome.pending_conflicts() == ()
    assert metronome.record.get(entry.ref).status is Status.SUPERSEDED


def test_rollback_also_undoes_same_tick_normal_writes(
    metronome: Metronome, io: FakeIoFile, text: VirtualText
) -> None:
    """**rollback 撤销整批**——包括同一拍里已经生效的正常写入。

    这是它与 baseline 的**核心差别**，不是副作用：
    回退到冲突那拍之前，那拍里的一切都不算数。
    """
    io.write(write(1, "docs/ok.md", "会生效的"))
    io.write(write(2, LOCKED_PATH, "会冲突的"))
    tick = metronome.tick()

    assert text.read("docs/ok.md") == "会生效的"
    conflict = [e for e in tick.entries if e.conflict is Conflict.LOCKED][0]

    io.write(resolve(3, conflict.seq, Resolution.ROLLBACK))
    metronome.tick()

    assert text.read("docs/ok.md") == ""      # 被撤销
    assert text.read(LOCKED_PATH) == LOCKED_CONTENT


# ------------------------------------------------------ 选择 2：baseline


def test_baseline_applies_the_pending_writes(
    metronome: Metronome, io: FakeIoFile, text: VirtualText
) -> None:
    """baseline 让之前没生效的写入**生效**。"""
    entry = cause_conflict(metronome, io, 1, "新基线内容")
    assert text.read(LOCKED_PATH) == LOCKED_CONTENT

    io.write(resolve(2, entry.seq, Resolution.BASELINE))
    tick = metronome.tick()

    assert "新建 baseline" in tick.outcomes[0].body
    assert text.read(LOCKED_PATH) == "新基线内容"


def test_baseline_keeps_same_tick_normal_writes(
    metronome: Metronome, io: FakeIoFile, text: VirtualText
) -> None:
    """**baseline 保留同批的正常写入**——这是它与 rollback 的对照。"""
    io.write(write(1, "docs/ok.md", "会生效的"))
    io.write(write(2, LOCKED_PATH, "会冲突的"))
    tick = metronome.tick()
    conflict = [e for e in tick.entries if e.conflict is Conflict.LOCKED][0]

    io.write(resolve(3, conflict.seq, Resolution.BASELINE))
    metronome.tick()

    assert text.read("docs/ok.md") == "会生效的"
    assert text.read(LOCKED_PATH) == "会冲突的"


def test_baseline_does_not_run_check_again(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**baseline 就是那个裁决，不该再自我否决。**

    上一版重放时又走了一次 ``check``，被同一把锁拦住，
    报告"替换 0 个路径"——等于什么都没做。
    """
    entry = cause_conflict(metronome, io, 1)
    io.write(resolve(2, entry.seq, Resolution.BASELINE))
    tick = metronome.tick()

    assert "替换 1 个路径" in tick.outcomes[0].body
    assert LOCKED_PATH in tick.outcomes[0].body


def test_baseline_keeps_history_intact(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**"让文件夹追踪保持连贯性"** —— 只作废，不删除。"""
    entry = cause_conflict(metronome, io, 1)
    before = len(metronome.record)

    io.write(resolve(2, entry.seq, Resolution.BASELINE))
    metronome.tick()

    assert len(metronome.record) >= before + 1
    assert metronome.record.get(entry.ref).status is Status.SUPERSEDED


def test_baseline_last_write_per_path_wins(io: FakeIoFile) -> None:
    """同一批里同一路径写多次，baseline 取**最后一次**。"""
    ws = Workspace(
        name="w", paths=("docs/",), locks=(Lock(LOCKED_PATH, LOCKED_CONTENT),)
    )
    text = VirtualText(ws)
    m = Metronome(io=io, text=text)

    io.write(write(1, LOCKED_PATH, "第一次"))
    io.write(write(2, LOCKED_PATH, "第二次"))
    tick = m.tick()
    conflict = [e for e in tick.entries if e.conflict is Conflict.LOCKED][-1]

    io.write(resolve(3, conflict.seq, Resolution.BASELINE))
    m.tick()

    assert text.read(LOCKED_PATH) == "第二次"


# ------------------------------------------------------ 裁决的入口


def test_entry_carries_target_and_content(metronome: Metronome, io: FakeIoFile) -> None:
    """baseline 要按路径重放等价指令——**必须有原文**，指纹还原不出内容。"""
    entry = cause_conflict(metronome, io, 1, "要被写入的内容")
    assert entry.target == LOCKED_PATH
    assert entry.content == "要被写入的内容"


@pytest.mark.parametrize("resolution", list(Resolution))
def test_resolution_on_normal_entry_is_reported(
    metronome: Metronome, io: FakeIoFile, resolution: Resolution
) -> None:
    io.write(read(1))
    normal = metronome.tick().entries[0]

    io.write(resolve(2, normal.seq, resolution))
    tick = metronome.tick()
    assert "不是待裁决的冲突" in tick.outcomes[0].body


def test_unknown_resolution_is_reported(metronome: Metronome, io: FakeIoFile) -> None:
    entry = cause_conflict(metronome, io, 1)
    io.write(
        Instruction(
            seq=2,
            verb=InstructionVerb.RESOLVE,
            target="",
            origin=Kind.HUMAN,
            arg={"entry": str(entry.seq), "resolution": "merge-both"},
        )
    )
    tick = metronome.tick()
    assert "未知裁决" in tick.outcomes[0].body


def test_resolution_of_missing_entry_is_reported(
    metronome: Metronome, io: FakeIoFile
) -> None:
    metronome.tick()
    io.write(resolve(1, 999, Resolution.ROLLBACK))
    tick = metronome.tick()
    assert "不是待裁决的冲突" in tick.outcomes[0].body


# --------------------------------------------- _resolve 的每个分支


def test_resolve_reads_entry_from_arg(metronome: Metronome, io: FakeIoFile) -> None:
    """裁决裁决的是 ``arg["entry"]`` 指的那条——**不是"最近一条"**。

    先制造两个冲突，裁决第一个，第二个必须仍然待裁决。
    """
    e1 = cause_conflict(metronome, io, 1, "第一次篡改")
    e2 = cause_conflict(metronome, io, 2, "第二次篡改")
    assert len(metronome.pending_conflicts()) == 2

    io.write(resolve(3, e1.seq, Resolution.ROLLBACK))
    metronome.tick()

    remaining = metronome.pending_conflicts()
    assert len(remaining) == 1
    assert remaining[0].seq == e2.seq


def test_resolve_requires_a_nonzero_entry(metronome: Metronome, io: FakeIoFile) -> None:
    """``entry=0``（缺省）→ 报告，不静默当回事。"""
    cause_conflict(metronome, io, 1)
    io.write(
        Instruction(
            seq=2,
            verb=InstructionVerb.RESOLVE,
            target="",
            origin=Kind.HUMAN,
            arg={"resolution": "rollback"},
        )
    )
    tick = metronome.tick()
    assert "不是待裁决的冲突" in tick.outcomes[0].body


def test_resolve_outcome_has_no_content(metronome: Metronome, io: FakeIoFile) -> None:
    """``RESOLVE`` 的 outcome 不声称改了任何内容。"""
    entry = cause_conflict(metronome, io, 1)
    io.write(resolve(2, entry.seq, Resolution.ROLLBACK))
    tick = metronome.tick()

    outcome = tick.outcomes[0]
    assert outcome.new_content == ""
    assert outcome.verb is InstructionVerb.RESOLVE


def test_resolve_does_not_record_a_target(metronome: Metronome, io: FakeIoFile) -> None:
    """裁决条目**不带 target**——它不是对某个文件的写入。

    带的话，baseline 会把它当成"写入某路径的记录"重放，那就错乱了。
    """
    entry = cause_conflict(metronome, io, 1)
    io.write(resolve(2, entry.seq, Resolution.ROLLBACK))
    tick = metronome.tick()

    resolve_entry = tick.entries[-1]
    assert resolve_entry.target == ""
    assert resolve_entry.content == ""


# ---------------------------------------- _do_rollback 的每个分支


def test_rollback_reports_how_many_entries_were_voided(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """报告**作废条数**——不只是"回退了"。"""
    io.write(write(1, "docs/a.md", "同一批里的正常写入"))
    io.write(write(2, LOCKED_PATH, "冲突"))
    tick = metronome.tick()
    conflict = [e for e in tick.entries if e.conflict is Conflict.LOCKED][0]

    io.write(resolve(3, conflict.seq, Resolution.ROLLBACK))
    out = metronome.tick().outcomes[0]

    # 冲突条目 + 同批的所有条目都被作废
    assert "作废" in out.body
    assert "条待确认记录" in out.body


def test_rollback_restores_to_the_checkpoint_of_that_tick(
    metronome: Metronome, io: FakeIoFile, text: VirtualText
) -> None:
    """回退恢复的是**那一拍动手前**的文本，不是"空"也不是"当前"。"""
    io.write(write(1, "docs/before.md", "拍1写的"))
    metronome.tick()

    io.write(write(2, "docs/after.md", "拍2写的"))
    io.write(write(3, LOCKED_PATH, "拍2冲突"))
    tick = metronome.tick()
    conflict = [e for e in tick.entries if e.conflict is Conflict.LOCKED][0]

    assert text.read("docs/before.md") == "拍1写的"
    assert text.read("docs/after.md") == "拍2写的"

    io.write(resolve(4, conflict.seq, Resolution.ROLLBACK))
    metronome.tick()

    assert text.read("docs/before.md") == "拍1写的"   # 拍 1 的成果保留
    assert text.read("docs/after.md") == ""          # 拍 2 的成果撤销


def test_rollback_body_names_the_target_tick(
    metronome: Metronome, io: FakeIoFile
) -> None:
    io.write(write(1, "docs/a.md", "x"))
    metronome.tick()
    entry = cause_conflict(metronome, io, 2)
    metronome.tick()

    io.write(resolve(3, entry.seq, Resolution.ROLLBACK))
    out = metronome.tick().outcomes[0]
    assert "拍 1" in out.body
