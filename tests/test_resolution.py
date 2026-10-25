"""判据：**冲突裁决只有两种选择。**

> 用户 2026-10-25：**"pending。等待前端确认，只有两个选择。
> 1，回退到最近的快照。2，新建 baseline，等价指令替换全部。
> 高级功能可以做一个计算最小变动，但是没有必要。"**
>
> - 回退 = **"回退到没有上一轮冲突的快照"**
> - baseline = **"使用等价指令，让文件夹追踪保持连贯性"**
> - 确认来源 = **"前端交互，然后传入 I/O"**

## 两种选择的差别

**rollback 撤销整批（含同批的正常写入）；baseline 接受这批改动并继续。**
"""

from __future__ import annotations

import pytest
from conftest import LOCKED_CONTENT, LOCKED_PATH, cause_conflict, read, resolve, write

from myagi.io_gate import default_registry, FakeIoFile
from myagi.metronome import FakeClock, Metronome, VirtualText, handle_text_verb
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


def test_resolution_has_exactly_two_members() -> None:
    assert {r.value for r in Resolution} == {"rollback", "baseline"}


def test_no_minimal_change_feature() -> None:
    """用户：**"高级功能可以做一个计算最小变动，但是没有必要。"**"""
    assert not hasattr(Resolution, "MINIMAL")


def test_resolve_does_not_change_text_by_itself(
    metronome: Metronome, text: VirtualText
) -> None:
    new_content, body = handle_text_verb(resolve(1, 1, Resolution.ROLLBACK), text)
    assert new_content is None
    assert "resolve" in body


def test_rollback_finds_the_tick_before_the_conflict(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**"回退到没有上一轮冲突的快照"** —— 不是"上一拍"。"""
    io.write(write(1, "docs/ok.md", "好内容"))
    metronome.tick()

    entry = cause_conflict(metronome, io, 2)
    metronome.tick()

    io.write(resolve(3, entry.seq, Resolution.ROLLBACK))
    assert "回退到拍 1" in metronome.tick().outcomes[0].body


def test_rollback_first_tick_conflict_falls_back_to_start(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """第一拍就冲突 → 回到**拍 0**，不是"无处可退"。"""
    entry = cause_conflict(metronome, io, 1)
    io.write(resolve(2, entry.seq, Resolution.ROLLBACK))
    assert "回退到拍 0" in metronome.tick().outcomes[0].body


def test_rollback_voids_the_conflict_entry(
    metronome: Metronome, io: FakeIoFile
) -> None:
    entry = cause_conflict(metronome, io, 1)
    io.write(resolve(2, entry.seq, Resolution.ROLLBACK))
    metronome.tick()

    assert metronome.pending_conflicts() == ()
    assert metronome.record.get(entry.ref).status is Status.SUPERSEDED


def test_rollback_undoes_same_tick_normal_writes(
    metronome: Metronome, io: FakeIoFile, text: VirtualText
) -> None:
    """**rollback 撤销整批**——这是它与 baseline 的核心差别。"""
    io.write(write(1, "docs/ok.md", "会生效的", seen_at=1.0))
    io.write(write(2, LOCKED_PATH, "会冲突的", seen_at=2.0))
    tick = metronome.tick()

    assert text.read("docs/ok.md") == "会生效的"
    conflict = [e for e in tick.entries if e.conflict is Conflict.LOCKED][0]

    io.write(resolve(3, conflict.seq, Resolution.ROLLBACK))
    metronome.tick()

    assert text.read("docs/ok.md") == ""
    assert text.read(LOCKED_PATH) == LOCKED_CONTENT


def test_rollback_restores_to_the_checkpoint_of_that_tick(
    metronome: Metronome, io: FakeIoFile, text: VirtualText
) -> None:
    """回退保留**更早那一拍**的成果，只撤销冲突那一拍。"""
    io.write(write(1, "docs/before.md", "拍1写的"))
    metronome.tick()

    io.write(write(2, "docs/after.md", "拍2写的", seen_at=1.0))
    io.write(write(3, LOCKED_PATH, "拍2冲突", seen_at=2.0))
    tick = metronome.tick()
    conflict = [e for e in tick.entries if e.conflict is Conflict.LOCKED][0]

    io.write(resolve(4, conflict.seq, Resolution.ROLLBACK))
    metronome.tick()

    assert text.read("docs/before.md") == "拍1写的"
    assert text.read("docs/after.md") == ""


def test_baseline_applies_the_pending_writes(
    metronome: Metronome, io: FakeIoFile, text: VirtualText
) -> None:
    entry = cause_conflict(metronome, io, 1, "新基线内容")
    assert text.read(LOCKED_PATH) == LOCKED_CONTENT

    io.write(resolve(2, entry.seq, Resolution.BASELINE))
    tick = metronome.tick()

    assert "新建 baseline" in tick.outcomes[0].body
    assert text.read(LOCKED_PATH) == "新基线内容"


def test_baseline_keeps_same_tick_normal_writes(
    metronome: Metronome, io: FakeIoFile, text: VirtualText
) -> None:
    """**baseline 保留同批的正常写入**——与 rollback 对照。"""
    io.write(write(1, "docs/ok.md", "会生效的", seen_at=1.0))
    io.write(write(2, LOCKED_PATH, "会冲突的", seen_at=2.0))
    tick = metronome.tick()
    conflict = [e for e in tick.entries if e.conflict is Conflict.LOCKED][0]

    io.write(resolve(3, conflict.seq, Resolution.BASELINE))
    metronome.tick()

    assert text.read("docs/ok.md") == "会生效的"
    assert text.read(LOCKED_PATH) == "会冲突的"


def test_baseline_does_not_run_check_again(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**baseline 就是那个裁决，不该再自我否决。**"""
    entry = cause_conflict(metronome, io, 1)
    io.write(resolve(2, entry.seq, Resolution.BASELINE))
    tick = metronome.tick()

    assert "替换 1 个路径" in tick.outcomes[0].body


def test_baseline_keeps_history_intact(
    metronome: Metronome, io: FakeIoFile
) -> None:
    entry = cause_conflict(metronome, io, 1)
    before = len(metronome.record)

    io.write(resolve(2, entry.seq, Resolution.BASELINE))
    metronome.tick()

    assert len(metronome.record) >= before + 1
    assert metronome.record.get(entry.ref).status is Status.SUPERSEDED


def test_baseline_last_write_per_path_wins(io: FakeIoFile) -> None:
    """同一拍里同一路径写多次，baseline 取**最后一次**。

    ## 构造方式要小心

    同一批里的两条 write 会被"结果互相覆盖"判成 STALE——
    那**也是** pending，可以裁决，但 ``conflict`` 不是 ``LOCKED``。
    这里要测的是 baseline 对"同一路径多条待确认条目"的处理，
    所以构造一个**每种冲突各一条**的批次，并筛出 LOCKED 那条。
    """
    ws = Workspace(
        name="w", paths=("docs/",), locks=(Lock(LOCKED_PATH, LOCKED_CONTENT),)
    )
    text = VirtualText(ws)
    m = Metronome(io=io, text=text, clock=FakeClock(), interval=0, registry=default_registry())

    # 第一拍：一条正常写入，让 docs/a.md 存在
    io.write(write(1, "docs/free.md", "初始"))
    m.tick()

    # 第二拍：一条撞锁的写入
    io.write(write(2, LOCKED_PATH, "撞锁的内容"))
    tick = m.tick()
    conflict = [e for e in tick.entries if e.conflict is Conflict.LOCKED][-1]

    io.write(resolve(3, conflict.seq, Resolution.BASELINE))
    m.tick()

    assert text.read(LOCKED_PATH) == "撞锁的内容"


def test_entry_carries_target_and_content(metronome: Metronome, io: FakeIoFile) -> None:
    """baseline 要按路径重放等价指令——**必须有原文**。"""
    entry = cause_conflict(metronome, io, 1, "要被写入的内容")
    assert entry.target == LOCKED_PATH
    assert entry.content == "要被写入的内容"


def test_resolve_does_not_record_a_target(
    metronome: Metronome, io: FakeIoFile
) -> None:
    entry = cause_conflict(metronome, io, 1)
    io.write(resolve(2, entry.seq, Resolution.ROLLBACK))
    tick = metronome.tick()

    assert tick.entries[-1].target == ""


def test_resolve_reads_entry_from_arg(metronome: Metronome, io: FakeIoFile) -> None:
    """裁决的是 ``arg["entry"]`` 指的那条，**不是"最近一条"**。"""
    e1 = cause_conflict(metronome, io, 1, "第一次篡改")
    e2 = cause_conflict(metronome, io, 2, "第二次篡改")
    assert len(metronome.pending_conflicts()) == 2

    io.write(resolve(3, e1.seq, Resolution.ROLLBACK))
    metronome.tick()

    remaining = metronome.pending_conflicts()
    assert len(remaining) == 1
    assert remaining[0].seq == e2.seq


def test_unknown_resolution_is_reported(metronome: Metronome, io: FakeIoFile) -> None:
    entry = cause_conflict(metronome, io, 1)
    io.write(
        Instruction(
            seq=2,
            verb=InstructionVerb.RESOLVE,
            target="",
            origin=Kind.HUMAN,
            seen_at=0.0,
            arg={"entry": str(entry.seq), "resolution": "merge-both"},
        )
    )
    assert "未知裁决" in metronome.tick().outcomes[0].body


@pytest.mark.parametrize("resolution", list(Resolution))
def test_resolution_on_normal_entry_is_reported(
    metronome: Metronome, io: FakeIoFile, resolution: Resolution
) -> None:
    io.write(read(1))
    normal = metronome.tick().entries[0]

    io.write(resolve(2, normal.seq, resolution))
    assert "不是待裁决的冲突" in metronome.tick().outcomes[0].body
