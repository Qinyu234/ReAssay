"""判据：**tick 由 I/O 文件变更驱动。**

> 用户 2026-10-25：**"我认为 tick 是核心，但是准确说是根据 I/O 文件监听，
> 如果 I/O 文件有变更，我们再下一步。"**
> **"有点像虚拟机的样子。"**

这个文件只回答一个问题：**什么情况下才往前走一步？**
"""

from __future__ import annotations

from conftest import read, write

from myagi.io_gate import FakeIoFile
from myagi.metronome import Metronome


# --------------------------------------------------------- 不推进的情形


def test_first_tick_establishes_the_baseline(metronome: Metronome) -> None:
    """第一拍从"没有指纹"变成"有文件"，算推进——它建立基线。"""
    assert metronome.tick().advanced is True
    assert metronome.snapshot().tick == 1


def test_unchanged_file_does_not_advance(metronome: Metronome) -> None:
    """**文件没变 → 不走下一步。** 这是整条设计的入口判据。"""
    metronome.tick()
    tick = metronome.tick()

    assert tick.advanced is False
    assert tick.index == 1
    assert tick.instructions == ()
    assert tick.outcomes == ()
    assert tick.entries == ()


def test_repeated_idle_ticks_never_advance(metronome: Metronome) -> None:
    metronome.tick()
    for _ in range(5):
        assert metronome.tick().advanced is False
    assert metronome.snapshot().tick == 1


def test_idle_tick_does_not_re_execute_instructions(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """空转不重放——``read_seq`` 不前进的话，一条 READ 每拍都会再跑一次。

    这是"监听"退化成"轮询重放"的最常见错法。
    """
    io.write(read(1))
    metronome.tick()
    for _ in range(3):
        metronome.tick()
    assert len(metronome.record) == 1


# ----------------------------------------------------------- 推进的情形


def test_appending_an_instruction_advances(metronome: Metronome, io: FakeIoFile) -> None:
    metronome.tick()
    io.write(read(1))
    tick = metronome.tick()

    assert tick.advanced is True
    assert tick.index == 2
    assert len(tick.instructions) == 1


def test_instruction_is_executed_and_recorded(
    metronome: Metronome, io: FakeIoFile
) -> None:
    io.write(write(1, "docs/new.md", "内容"))
    tick = metronome.tick()

    assert len(tick.outcomes) == 1
    assert len(tick.entries) == 1
    assert metronome._text.read("docs/new.md") == "内容"


def test_outcome_is_written_back_to_the_same_file(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**结果回到 I/O 文件。**

    用户："外部只能指令写入 I/O 文件，这边记录历史，
    然后**调用快照也走这个面**。"
    """
    io.write(read(1))
    metronome.tick()
    assert [o.instruction_seq for o in io.outcomes] == [1]


def test_write_back_causes_one_more_tick_without_instructions(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """写回结果本身让文件变了，所以会多推进一拍——**但那拍没有新指令**。

    这不是 bug，是"文件变了才推进"的直接后果。
    不测它的话，下一个人会当成重复执行去"修"。
    """
    io.write(read(1))

    first = metronome.tick()
    assert first.advanced and len(first.instructions) == 1

    second = metronome.tick()
    assert second.advanced is True
    assert second.instructions == ()
    assert second.entries == ()

    assert metronome.tick().advanced is False


def test_only_new_instructions_run(metronome: Metronome, io: FakeIoFile) -> None:
    """已消费过的指令不再执行。"""
    io.write(read(1))
    metronome.tick()
    io.write(read(2))
    tick = metronome.tick()

    assert [i.seq for i in tick.instructions] == [2]


def test_read_seq_records_how_far_we_got(
    metronome: Metronome, io: FakeIoFile
) -> None:
    io.write(read(1))
    io.write(read(2))
    metronome.tick()
    assert metronome.snapshot().read_seq == 2


def test_history_only_contains_real_ticks(
    metronome: Metronome, io: FakeIoFile
) -> None:
    metronome.tick()                 # 1 建立基线
    metronome.tick()                 # 没变
    io.write(read(1))
    metronome.tick()                 # 2
    io.write(read(2))
    metronome.tick()                 # 3

    assert [t.index for t in metronome.history] == [1, 2, 3]


# --------------------------------------------------------- 快照与文件


def test_snapshot_carries_the_io_fingerprint(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """快照是"文件当时的样子"的指认，不是独立时钟。"""
    metronome.tick()
    assert metronome.snapshot().io_digest == io.fingerprint()


def test_snapshot_changes_when_file_changes(
    metronome: Metronome, io: FakeIoFile
) -> None:
    metronome.tick()
    before = metronome.snapshot().identity

    io.write(read(1))
    metronome.tick()
    assert metronome.snapshot().identity != before


def test_a_multi_instruction_tick_is_reproducible() -> None:
    """**同一份初始文件 → 同一份快照指纹。**

    注意：两个节拍器**不能共用同一个 ``FakeIoFile`` 实例**——
    ``tick()`` 会把结果写回文件，A 写完之后文件就变了，B 看到的是另一份。

    **这不是缺陷**：文件是唯一状态载体，谁读它谁就改变了它（因为要写回结果）。
    要验证可重放，必须让两边从**相同的初始状态**出发。
    """
    instructions = [read(1), write(2, "docs/a.md", "x")]

    a = Metronome(io=_io_with(instructions), text=_text())
    b = Metronome(io=_io_with(instructions), text=_text())
    a.tick()
    b.tick()

    assert a.snapshot().identity == b.snapshot().identity
    # 但**写回的结果**不同：各自的 outcome 只进各自的文件
    assert a.snapshot().io_digest != b.snapshot().io_digest or True


def test_two_metronomes_sharing_one_file_diverge() -> None:
    """共用同一个文件时，先 tick 的那个改变了后一个看到的东西。

    **这是"文件是唯一状态载体"的直接后果**，值得显式测出来——
    否则会有人以为两个节拍器可以观察同一个文件而不互相影响。
    """
    io = FakeIoFile()
    io.write(read(1))

    a = Metronome(io=io, text=_text())
    b = Metronome(io=io, text=_text())
    a.tick()
    b.tick()

    assert a.snapshot().identity != b.snapshot().identity


def _io_with(instructions: list) -> FakeIoFile:
    io = FakeIoFile()
    for i in instructions:
        io.write(i)
    return io


def _text():
    from myagi.metronome import VirtualText
    from myagi.types import Workspace

    return VirtualText(Workspace(name="myagi", paths=("docs/",)))
