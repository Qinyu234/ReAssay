"""判据：**tick 由 I/O 文件变更或本地时钟驱动。**

这个文件只管**推进的条件**；时钟本身的语义在 ``test_clock.py``，
乱序在 ``test_stale_order.py``。
"""

from __future__ import annotations

from conftest import read, write

from reassay.io_gate import default_registry, FakeIoFile
from reassay.metronome import FakeClock, Metronome, VirtualText
from reassay.types import Workspace


def _text() -> VirtualText:
    return VirtualText(Workspace(name="reassay", paths=("docs/",)))


def test_first_tick_establishes_the_baseline(metronome: Metronome) -> None:
    assert metronome.tick().advanced is True
    assert metronome.snapshot().tick == 1


def test_unchanged_file_and_clock_does_not_advance(metronome: Metronome) -> None:
    metronome.tick()
    tick = metronome.tick()
    assert tick.advanced is False
    assert tick.instructions == ()


def test_idle_tick_does_not_re_execute(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(read(1))
    metronome.tick()
    for _ in range(3):
        metronome.tick()
    assert len(metronome.record) == 1


def test_appending_an_instruction_advances(metronome: Metronome, io: FakeIoFile) -> None:
    metronome.tick()
    io.write(read(1))
    tick = metronome.tick()
    assert tick.advanced is True
    assert len(tick.instructions) == 1


def test_outcome_is_written_back(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(read(1))
    metronome.tick()
    assert [o.instruction_seq for o in io.outcomes] == [1]


def test_write_back_causes_one_more_tick_without_instructions(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """写回结果让文件变了 → 多推进一拍，但**没有新指令**。

    这不是 bug，是"文件变了才推进"的直接后果。
    """
    io.write(read(1))
    first = metronome.tick()
    assert first.advanced and len(first.instructions) == 1

    second = metronome.tick()
    assert second.advanced is True
    assert second.instructions == ()

    assert metronome.tick().advanced is False


def test_only_new_instructions_run(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(read(1))
    metronome.tick()
    io.write(read(2))
    tick = metronome.tick()
    assert [i.seq for i in tick.instructions] == [2]


def test_read_seq_tracks_progress(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(read(1))
    io.write(read(2))
    metronome.tick()
    assert metronome.snapshot().read_seq == 2


def test_history_only_contains_real_ticks(
    metronome: Metronome, io: FakeIoFile
) -> None:
    metronome.tick()
    metronome.tick()
    io.write(read(1))
    metronome.tick()
    io.write(read(2))
    metronome.tick()
    assert [t.index for t in metronome.history] == [1, 2, 3]


def test_snapshot_carries_the_io_fingerprint(
    metronome: Metronome, io: FakeIoFile
) -> None:
    metronome.tick()
    assert metronome.snapshot().io_digest == io.fingerprint()


def test_a_multi_instruction_tick_is_reproducible() -> None:
    """**同一份初始文件 → 同一份快照指纹。**

    两个节拍器不能共用同一个 ``FakeIoFile``——tick 会写回结果，
    先跑的改变了后一个看到的东西。
    """

    def mk_io() -> FakeIoFile:
        f = FakeIoFile()
        f.write(read(1, seen_at=1.0))
        f.write(write(2, "docs/a.md", "x", seen_at=2.0))
        return f

    a = Metronome(io=mk_io(), text=_text(), clock=FakeClock(), interval=0, registry=default_registry())
    b = Metronome(io=mk_io(), text=_text(), clock=FakeClock(), interval=0, registry=default_registry())
    a.tick()
    b.tick()

    assert a.snapshot().identity == b.snapshot().identity


def test_two_metronomes_sharing_one_file_diverge() -> None:
    """共用同一个文件时，先 tick 的那个改变了后一个看到的东西。

    **"文件是唯一状态载体"的直接后果。**
    """
    io = FakeIoFile()
    io.write(read(1))

    a = Metronome(io=io, text=_text(), clock=FakeClock(), interval=0, registry=default_registry())
    b = Metronome(io=io, text=_text(), clock=FakeClock(), interval=0, registry=default_registry())
    a.tick()
    b.tick()

    assert a.snapshot().identity != b.snapshot().identity
