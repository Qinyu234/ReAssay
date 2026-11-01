"""中央处理：**收到"有转变"就跳一拍**（用户 2026-11-01 续）。

> **"watchdog 不需要太复杂，只要中央的处理去发监听信号检测到转变，
> 不论是指针还是读写锁变化。"**

要钉住的是"简单"这个词落到代码上是什么形状：

1. **不分辨来源**：指针变了、读锁变了、写锁变了，**在它眼里一样**——都只是"有转变"；
2. **不合并、不排队**：处理没完又来一次就 `PulseBusy`，显式失败；
3. **两个 +1**：`raise_()` = 1，`settle()` = 2（"凑满两次一组"）；
4. **不发明第二套 tick 语义**：`raise_/settle` 就是 `liftoff/land`。
"""

from __future__ import annotations

from dataclasses import fields
from pathlib import Path

import pytest

from reassay.kernel.pulse import PulseBusy, Signal
from reassay.kernel.tick import TickLog


def _signal(tmp_path: Path, *, snapshot: str = "snap-1") -> Signal:
    clock = {"now": 100.0}

    def tick() -> float:
        clock["now"] += 1.0
        return clock["now"]

    return Signal(
        ticks=TickLog(tmp_path / "ticks.jsonl"),
        snapshot=lambda: snapshot,
        clock=tick,
    )


# ---------------------------------------------------------------- 两个 +1

def test_raise_is_the_first_beat(tmp_path: Path) -> None:
    pulse = _signal(tmp_path).raise_()
    assert pulse.tick.beat == 1


def test_settle_is_the_second_beat(tmp_path: Path) -> None:
    signal = _signal(tmp_path)
    signal.raise_()
    assert signal.settle().beat == 2


def test_two_signals_are_two_ticks(tmp_path: Path) -> None:
    """"凑满两次一组"说的是**一拍里**的两个 +1；两拍之间各有一组。"""
    signal = _signal(tmp_path)
    for expected in (1, 2, 3):
        start = signal.raise_()
        assert start.tick.index == expected
        assert signal.settle().index == expected


# ---------------------------------------------------------------- 不分辨来源

def test_any_transition_is_the_same_signal(tmp_path: Path) -> None:
    """**不分辨指针还是锁、不分辨读还是写。** 触发的字符串只是留痕。"""
    signal = _signal(tmp_path)
    for trigger in ("pointer", "read→write", "write→read", "write→open", None):
        pulse = signal.raise_(trigger=trigger)
        assert pulse.tick.beat == 1
        assert pulse.tick.trigger == trigger
        signal.settle()
    assert signal.ticks.beat_seq() == 5


def test_the_signal_has_no_state_table(tmp_path: Path) -> None:
    """**它只认"有过一次"**：没有来源枚举、没有去抖窗口、没有按路径的槽位。"""
    signal = _signal(tmp_path)
    pulse = signal.raise_(trigger="anything at all")
    assert set(f.name for f in fields(pulse)) == {"trigger", "tick"}


def test_a_bare_signal_needs_no_cause(tmp_path: Path) -> None:
    """真不知道是什么变了也要能跳——**知道得少总比漏掉好**。"""
    signal = _signal(tmp_path)
    pulse = signal.raise_()
    assert pulse.trigger is None
    assert pulse.tick.beat == 1


# ---------------------------------------------------------------- 不排队、不合并

def test_a_second_signal_while_busy_is_refused(tmp_path: Path) -> None:
    """**显式失败，不是静默合并。** 合并会把"变了两次"变成一次。"""
    signal = _signal(tmp_path)
    signal.raise_()
    with pytest.raises(PulseBusy):
        signal.raise_()
    # 而且什么都没发生：那一拍还在，拍序没前进
    assert signal.ticks.beat_seq() == 1


def test_settling_frees_the_next_signal(tmp_path: Path) -> None:
    signal = _signal(tmp_path)
    signal.raise_()
    signal.settle()
    assert signal.busy is False
    signal.raise_()  # 不抛
    assert signal.ticks.beat_seq() == 2


def test_settle_without_a_signal_is_refused(tmp_path: Path) -> None:
    with pytest.raises(Exception, match="没有起跳"):
        _signal(tmp_path).settle()


def test_busy_is_false_before_anything_happens(tmp_path: Path) -> None:
    assert _signal(tmp_path).busy is False


# ---------------------------------------------------------------- 不是第二套语义

def test_the_snapshot_is_the_one_the_kernel_has_now(tmp_path: Path) -> None:
    """起跳时取的快照**是那一刻的**，不是建 `Signal` 时记下的。"""
    current = {"id": "a"}
    signal = Signal(
        ticks=TickLog(tmp_path / "ticks.jsonl"),
        snapshot=lambda: current["id"],
        clock=lambda: 100.0,
    )
    first = signal.raise_()
    signal.settle()
    current["id"] = "b"
    second = signal.raise_()
    assert first.tick.snapshot == "a"
    assert second.tick.snapshot == "b"


def test_the_beat_goes_into_the_tick_log(tmp_path: Path) -> None:
    """**拍还是那一本账**：中央处理没有自己的存储。"""
    signal = _signal(tmp_path)
    signal.raise_(trigger="x")
    signal.settle()
    rows = (tmp_path / "ticks.jsonl").read_text(encoding="utf-8").strip().splitlines()
    assert len(rows) == 2
    assert '"phase":"liftoff"' in rows[0]
    assert '"phase":"landed"' in rows[1]
