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

from reassay.kernel.pulse import Observation, PulseBusy, Signal, SignalOutcome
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
        # **每次都要换个 trigger**：一样的会被判成"外部事件没变"（见去重一节）。
        start = signal.raise_(trigger=f"change-{expected}")
        assert start.tick is not None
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
    assert set(f.name for f in fields(pulse)) == {
        "outcome", "trigger", "tick", "reason",
    }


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
    signal.raise_(trigger="first")
    signal.settle()
    assert signal.busy is False
    signal.raise_(trigger="second")  # 不抛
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
    first = signal.raise_(trigger="one")
    signal.settle()
    current["id"] = "b"
    second = signal.raise_(trigger="two")
    assert first.tick is not None and first.tick.snapshot == "a"
    assert second.tick is not None and second.tick.snapshot == "b"


def test_the_beat_goes_into_the_tick_log(tmp_path: Path) -> None:
    """**拍还是那一本账**：中央处理没有自己的存储。"""
    signal = _signal(tmp_path)
    signal.raise_(trigger="x")
    signal.settle()
    rows = (tmp_path / "ticks.jsonl").read_text(encoding="utf-8").strip().splitlines()
    assert len(rows) == 2
    assert '"phase":"liftoff"' in rows[0]
    assert '"phase":"landed"' in rows[1]

# ---------------------------------------------------------------- 去重（外部事件没变就不写）

def test_a_second_identical_signal_writes_nothing(tmp_path: Path) -> None:
    """**"只要外部事件没有变化就不要写"**（用户 2026-11-01 续）。"""
    signal = _signal(tmp_path)
    world = Observation(digest="world-1")
    assert signal.raise_(trigger="docs/a.md", observation=world).outcome is (
        SignalOutcome.RAISED
    )
    signal.settle()

    again = signal.raise_(trigger="docs/a.md", observation=world)
    assert again.outcome is SignalOutcome.REPEATED
    assert again.tick is None
    assert signal.ticks.beat_seq() == 1


def test_a_thousand_identical_signals_write_once(tmp_path: Path) -> None:
    """**这就是"极端堆积"要挡的东西**：空闲的 watchdog 一秒发一百次同样的事。"""
    signal = _signal(tmp_path)
    # **监听器给同样的 digest**：外部事件真的没变。
    world = Observation(digest="world-1")
    for _ in range(1000):
        signal.raise_(trigger="docs/a.md", observation=world)
        if signal.busy:
            signal.settle()
    rows = (tmp_path / "ticks.jsonl").read_text(encoding="utf-8").strip().splitlines()
    assert len(rows) == 2  # 一拍（起跳 + 落地），不是两千行


def test_a_changed_trigger_is_not_a_duplicate(tmp_path: Path) -> None:
    signal = _signal(tmp_path)
    signal.raise_(trigger="docs/a.md")
    signal.settle()
    assert signal.raise_(trigger="docs/b.md").outcome is SignalOutcome.RAISED


def test_a_duplicate_does_not_become_the_new_baseline(tmp_path: Path) -> None:
    """**A、A、B 里的 B 不能被判成重复。** 重复的那次不该把"上一次"改写掉。"""
    signal = _signal(tmp_path)
    w = Observation(digest="w")
    signal.raise_(trigger="a", observation=w)
    signal.settle()
    assert signal.raise_(trigger="a", observation=w).outcome is SignalOutcome.REPEATED
    assert signal.raise_(trigger="b", observation=w).outcome is SignalOutcome.RAISED


def test_the_world_changing_under_the_same_trigger_is_not_a_duplicate(
    tmp_path: Path,
) -> None:
    """**看的是世界，不是字符串。** 同一路径改了又改回原样，两次 trigger 一样，
    但中间内容变过——`digest` 把它分开。"""
    signal = _signal(tmp_path)
    signal.raise_(trigger="docs/a.md", observation=Observation(digest="v1"))
    signal.settle()

    same = signal.raise_(trigger="docs/a.md", observation=Observation(digest="v1"))
    assert same.outcome is SignalOutcome.REPEATED

    changed = signal.raise_(trigger="docs/a.md", observation=Observation(digest="v2"))
    assert changed.outcome is SignalOutcome.RAISED


def test_without_a_digest_nothing_is_deduplicated(tmp_path: Path) -> None:
    """**比不出来就不要装作比得出来。** 监听器给不出指纹时不去重——
    宁可多跳一拍，也不吞掉一次真变更（这条是探针逼出来的）。"""
    signal = _signal(tmp_path)
    signal.raise_(trigger="docs/a.md")
    signal.settle()
    assert signal.raise_(trigger="docs/a.md").outcome is SignalOutcome.RAISED


def test_a_digest_deduplicates_even_without_a_trigger(tmp_path: Path) -> None:
    """`trigger` 只是说明；判重看的是 `digest`。"""
    signal = _signal(tmp_path)
    w = Observation(digest="same")
    signal.raise_(observation=w)
    signal.settle()
    assert signal.raise_(observation=w).outcome is SignalOutcome.REPEATED


# ---------------------------------------------------------------- 空拍不进日志

def test_a_signal_with_no_work_writes_nothing(tmp_path: Path) -> None:
    """**空拍不进日志。** 用户："空状态会导致极端堆积。" """
    signal = _signal(tmp_path)
    idle = signal.raise_(trigger="docs/a.md", observation=Observation(work=False))
    assert idle.outcome is SignalOutcome.IDLE
    assert idle.tick is None
    assert signal.ticks.beat_seq() == 0
    log = tmp_path / "ticks.jsonl"
    assert (not log.exists()) or log.read_text(encoding="utf-8").strip() == ""


def test_work_unknown_still_raises(tmp_path: Path) -> None:
    """**不知道就按有事处理**：宁可多跳一拍，也不吞掉一次真变更。"""
    signal = _signal(tmp_path)
    pulse = signal.raise_(trigger="docs/a.md", observation=Observation(work=None))
    assert pulse.outcome is SignalOutcome.RAISED


def test_work_true_raises(tmp_path: Path) -> None:
    signal = _signal(tmp_path)
    assert signal.raise_(
        trigger="x", observation=Observation(work=True)
    ).outcome is SignalOutcome.RAISED


def test_an_idle_signal_is_remembered_and_not_rejudged(tmp_path: Path) -> None:
    """空信号也记"上次见过这个"——否则同一个空信号连发一千次要判一千次。"""
    signal = _signal(tmp_path)
    first = signal.raise_(trigger="x", observation=Observation(digest="d", work=False))
    again = signal.raise_(trigger="x", observation=Observation(digest="d", work=False))
    assert first.outcome is SignalOutcome.IDLE
    assert again.outcome is SignalOutcome.REPEATED


def test_the_observer_is_used_when_no_observation_is_given(tmp_path: Path) -> None:
    signal = _signal(tmp_path)
    assert signal.raise_(
        trigger="x", observation=Observation(work=False)
    ).outcome is SignalOutcome.IDLE
    assert signal.raise_(
        trigger="y", observation=Observation(work=True)
    ).outcome is SignalOutcome.RAISED


def test_every_outcome_says_why(tmp_path: Path) -> None:
    """**"为什么没写"不该只活在返回值里**——调用方要能把它记进自己的日志。"""
    signal = _signal(tmp_path)
    w = Observation(digest="w")
    raised = signal.raise_(trigger="x", observation=w)
    signal.settle()
    again = signal.raise_(trigger="x", observation=w)
    idle = signal.raise_(trigger="y", observation=Observation(work=False))
    assert raised.reason == ""
    assert "没有变化" in again.reason
    assert "没有要处理" in idle.reason
