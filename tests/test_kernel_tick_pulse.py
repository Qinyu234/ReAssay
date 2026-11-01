"""心跳的推进者：**外部事件流监听器 + 指针 + 两个 +1**（用户 2026-11-01 三次重述）。

> **"对于外部事件流的监听器。比如 web 的 I/O 文件从写锁变成了开锁，那么就跳一次
> 节拍。维护指针，选择处理新增事件，处理完成进入下一轮监听响应。tick 不断 +1"**
>
> **"+1，开启对于该事件的处理，处理完毕，+1，凑满两次一组"**

内核**看不到文件系统**（`state.py` 只维护内存版本表），所以"检测"只能在监听器
里。内核能提供、也必须提供的是三件：

1. **两个 +1**：起跳记 `beat=1`，落地记 `beat=2`（不是"第二拍"，拍号仍是 `index`）；
2. **指针**：`started` / `landed` / `open`——监听器拿它决定该不该起跳下一拍；
3. **触发归因**：是什么外部变更开了这一拍，进 `trigger`，只留痕不判定。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.tick import Phase, Tick, TickLog


def _log(tmp_path: Path) -> TickLog:
    return TickLog(tmp_path / "ticks.jsonl")


# ---------------------------------------------------------------- 两个 +1

def test_liftoff_is_the_first_beat(tmp_path: Path) -> None:
    ticks = _log(tmp_path)
    tick = ticks.liftoff(snapshot="s1", now=100.0)
    assert tick.beat == 1
    assert tick.phase is Phase.LIFTOFF


def test_landing_is_the_second_beat(tmp_path: Path) -> None:
    ticks = _log(tmp_path)
    ticks.liftoff(snapshot="s1", now=100.0)
    landed = ticks.land(read_seq=None, now=101.0)
    assert landed.beat == 2
    assert landed.phase is Phase.LANDED


def test_beat_counts_up_to_two_not_the_tick_index(tmp_path: Path) -> None:
    """**`beat` 只到 2，`index` 才是一直涨的拍号。** 两者混了就会以为一拍里有 5 次。"""
    ticks = _log(tmp_path)
    for expected in (1, 2, 3):
        tick = ticks.liftoff(snapshot="s1", now=float(expected))
        assert tick.index == expected
        assert tick.beat == 1
        ticks.land(read_seq=None, now=float(expected) + 0.5)


def test_beat_is_in_the_json(tmp_path: Path) -> None:
    ticks = _log(tmp_path)
    open_tick = ticks.liftoff(snapshot="s1", now=100.0)
    assert open_tick.to_json()["beat"] == 1
    assert ticks.land(read_seq=None, now=101.0).to_json()["beat"] == 2


# ---------------------------------------------------------------- 拍序（指针）

def test_beat_seq_starts_at_zero(tmp_path: Path) -> None:
    assert _log(tmp_path).beat_seq() == 0


def test_beat_seq_is_a_monotonic_sequence(tmp_path: Path) -> None:
    """**一个数，不是一张状态表。**"已处理到第几条"是消费者自己的事——
    内核只提供一个单调序号（Temporal 的事件序号 / Pi 的 cursor）。"""
    ticks = _log(tmp_path)
    ticks.liftoff(snapshot="s1", now=100.0)
    assert ticks.beat_seq() == 1
    ticks.land(read_seq=None, now=101.0)
    assert ticks.beat_seq() == 1  # 同一拍的第二个 +1 不涨拍序
    ticks.liftoff(snapshot="s2", now=102.0)
    assert ticks.beat_seq() == 2


def test_beat_seq_survives_a_reload(tmp_path: Path) -> None:
    ticks = _log(tmp_path)
    ticks.liftoff(snapshot="s1", now=100.0)
    ticks.land(read_seq=None, now=101.0)
    assert _log(tmp_path).beat_seq() == 1


def test_a_half_tick_is_visible_to_the_consumer(tmp_path: Path) -> None:
    """**崩溃留下的半拍不补一个"已完成"**：拍序已经在 2，但 `open_tick()` 还在，
    消费者据此知道第 2 次变更没处理完。"""
    ticks = _log(tmp_path)
    ticks.liftoff(snapshot="s1", now=100.0)
    ticks.land(read_seq=None, now=101.0)
    ticks.liftoff(snapshot="s2", now=102.0)

    reloaded = _log(tmp_path)
    assert reloaded.beat_seq() == 2
    assert reloaded.open_tick() is not None
    assert reloaded.open_tick().beat == 1  # type: ignore[union-attr]

# ---------------------------------------------------------------- 触发归因

def test_liftoff_records_what_opened_it(tmp_path: Path) -> None:
    ticks = _log(tmp_path)
    tick = ticks.liftoff(snapshot="s1", now=100.0, trigger="docs/a.md:write→open")
    assert tick.trigger == "docs/a.md:write→open"


def test_a_manual_liftoff_has_no_trigger(tmp_path: Path) -> None:
    assert _log(tmp_path).liftoff(snapshot="s1", now=100.0).trigger is None


def test_the_trigger_survives_the_land_and_a_reload(tmp_path: Path) -> None:
    ticks = _log(tmp_path)
    ticks.liftoff(snapshot="s1", now=100.0, trigger="docs/a.md:write→open")
    ticks.land(read_seq=None, now=101.0)

    landed = _log(tmp_path).latest()
    assert landed is not None
    assert landed.trigger == "docs/a.md:write→open"


def test_the_trigger_is_attribution_only(tmp_path: Path) -> None:
    """**它不参与判定**：同一个触发、不同的快照，起跳结果就按快照走。"""
    ticks = _log(tmp_path)
    first = ticks.liftoff(snapshot="s1", now=100.0, trigger="x")
    ticks.land(read_seq=None, now=101.0)
    second = ticks.liftoff(snapshot="s2", now=102.0, trigger="x")
    assert first.snapshot == "s1"
    assert second.snapshot == "s2"


# ---------------------------------------------------------------- 顺序不可倒

def test_two_liftoffs_without_a_land_are_refused(tmp_path: Path) -> None:
    ticks = _log(tmp_path)
    ticks.liftoff(snapshot="s1", now=100.0)
    with pytest.raises(Exception, match="还没落地"):
        ticks.liftoff(snapshot="s1", now=101.0)


def test_landing_without_a_liftoff_is_refused(tmp_path: Path) -> None:
    with pytest.raises(Exception, match="没有起跳"):
        _log(tmp_path).land(read_seq=None, now=100.0)


def test_the_ticks_file_carries_the_trigger(tmp_path: Path) -> None:
    ticks = _log(tmp_path)
    ticks.liftoff(snapshot="s1", now=100.0, trigger="docs/a.md:write→open")
    row = json.loads((tmp_path / "ticks.jsonl").read_text(encoding="utf-8").splitlines()[0])
    assert row["trigger"] == "docs/a.md:write→open"
    assert row["kind"] == "beat"


def test_the_snapshot_never_changes_within_a_tick(tmp_path: Path) -> None:
    """**起跳定下的基线整拍不变**——这是"每次看起跳"的地基。"""
    ticks = _log(tmp_path)
    first = ticks.liftoff(snapshot="s1", now=100.0)
    landed = ticks.land(read_seq=None, now=101.0)
    assert landed.snapshot == first.snapshot == "s1"
    assert landed.started_at == first.started_at
