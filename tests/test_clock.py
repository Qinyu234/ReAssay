"""判据：**本地时钟能触发推进（主动节拍）。**

> 用户 2026-10-25：**"这个节拍器很明显需要接入本地时钟。"**
> 确认：**"时间也可以触发推进（主动节拍）"**

这条推翻了上一版"只按文件指纹推进"的实现。现在有两条触发路径：

```text
    tick()
      ├─ 文件变了？  ┐
      │              ├─ 任一成立 → 推进
      └─ 到点了？    ┘
```

**代价**：节拍器不再是"零时钟"的。但"零磁盘"仍然成立。
"""

from __future__ import annotations

import pytest
from conftest import read

from reassay.io_gate import default_registry, FakeIoFile
from reassay.metronome import FakeClock, LocalClock, Metronome, VirtualText
from reassay.types import Workspace


def _text() -> VirtualText:
    return VirtualText(Workspace(name="reassay", paths=("docs/",)))


# ------------------------------------------------------------ 时钟本身


def test_fake_clock_is_controllable() -> None:
    c = FakeClock(current=100.0)
    assert c.now() == 100.0
    c.advance(5.0)
    assert c.now() == 105.0


def test_local_clock_returns_a_number() -> None:
    assert isinstance(LocalClock().now(), float)


def test_clock_is_injectable() -> None:
    """**不能用假时钟的时钟就是测不了的时钟。**"""
    clock = FakeClock(current=42.0)
    m = Metronome(io=FakeIoFile(), text=_text(), clock=clock, interval=0, registry=default_registry())
    m.tick()
    assert m.snapshot().wall == 42.0


# --------------------------------------------------------- 主动节拍推进


def test_no_file_change_but_time_due_advances(metronome_ticking, clock: FakeClock) -> None:
    """**文件没变，但到点了 → 推进。**

    这是"主动节拍"的全部内容。
    """
    first = metronome_ticking.tick()
    assert first.advanced is True

    clock.advance(10.0)
    second = metronome_ticking.tick()

    assert second.advanced is True
    assert second.index == first.index + 1
    assert second.instructions == ()       # 没有新指令
    assert second.entries == ()


def test_not_yet_due_does_not_advance(metronome_ticking, clock: FakeClock) -> None:
    metronome_ticking.tick()
    clock.advance(9.9)
    assert metronome_ticking.tick().advanced is False


def test_interval_zero_disables_active_beats(
    metronome: Metronome, clock: FakeClock
) -> None:
    """``interval=0`` → **只看文件**。默认行为可以关掉。"""
    metronome.tick()
    clock.advance(1e9)
    assert metronome.tick().advanced is False


def test_first_tick_always_advances(metronome_ticking) -> None:
    """第一拍没有"上次"可比，必须推进（建立基线）。"""
    assert metronome_ticking.tick().advanced is True


def test_time_and_file_changes_are_independent(
    metronome_ticking, io: FakeIoFile, clock: FakeClock
) -> None:
    """两条路径互不依赖：文件变了即时到点也不到都推进。"""
    metronome_ticking.tick()

    io.write(read(1))
    a = metronome_ticking.tick()
    assert a.advanced is True            # 文件变了，时间没到

    clock.advance(20.0)
    b = metronome_ticking.tick()
    assert b.advanced is True            # 文件没变（已被读），时间到了


# ------------------------------------------------------------ 快照记录时刻


def test_snapshot_carries_wall_clock(metronome: Metronome, clock: FakeClock) -> None:
    """**有 ``wall`` 才能说清"这一拍发生在什么时候"。**

    上一版的快照没有时刻，只有一个 ``tick`` 序号——
    那回答不了"这一拍是多久之前的事"。
    """
    clock.current = 1234.5
    metronome.tick()
    assert metronome.snapshot().wall == 1234.5


def test_snapshot_round_trips_with_wall(metronome: Metronome, clock: FakeClock) -> None:
    from reassay.types import Snapshot

    clock.current = 99.0
    metronome.tick()
    s = metronome.snapshot()
    assert Snapshot.from_json(s.to_json()).identity == s.identity


def test_wall_participates_in_identity(
    metronome_ticking: Metronome, clock: FakeClock
) -> None:
    """时钟进了快照就**必须**进指纹——否则两个不同时刻的快照会撞。

    用主动节拍（``interval=10``），拨表超过间隔才会推进、才会换快照。
    """
    clock.current = 1.0
    metronome_ticking.tick()
    a = metronome_ticking.snapshot()

    b = metronome_ticking.snapshot()
    assert a.identity == b.identity      # 同一时刻，同一指纹

    clock.current = 100.0
    metronome_ticking.tick()
    assert metronome_ticking.snapshot().identity != a.identity
    assert metronome_ticking.snapshot().wall == 100.0


# ------------------------------------------------------------ 时间戳语义


def test_seen_at_is_stored_not_the_arrival_time(
    metronome: Metronome, io: FakeIoFile, clock: FakeClock
) -> None:
    """**时间戳是"上游看到内容的时刻"，不是我们收到的时刻。**

    用户 2026-10-25：**"时间戳我一般认为使用的是看到内容的时间。"**
    **"然后返回时间不可避免慢。"**

    所以 ``seen_at`` 可以远早于 ``wall``——那是正常的，不是错。
    """
    clock.current = 1000.0
    io.write(read(1, seen_at=10.0))          # 上游在 t=10 看到的
    tick = metronome.tick()

    assert tick.snapshot.wall == 1000.0       # 我们此刻是 t=1000
    assert metronome.record.entries()[0].provenance.seen_at == 10.0


def test_record_carries_time_information(metronome: Metronome, io: FakeIoFile) -> None:
    """用户确认：**记录也要带时间信息。**"""
    io.write(read(1, seen_at=555.0))
    tick = metronome.tick()

    prov = metronome.record.blame(tick.entries[0].ref)
    assert prov.seen_at == 555.0
    assert prov.snapshot == tick.snapshot.identity
