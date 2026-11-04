"""虚拟事件发射器：**起点 0 + 相对增量，时间与拍只是驱动轴。**

[00-product](../../docs/00-product.md) §10.3 是这里的判据：

> **"统一成'起点 0 + 相对增量'的增量调度，时间参数和拍只是驱动轴不同；语义等价，
>   模式事件化，归因时分离调度差异。"**
"""

from __future__ import annotations

import pytest

from reassay.kernel.emitter import (
    Axis,
    Emitter,
    EventKind,
    PatternEvent,
    compare_schedules,
)


def _beat(index: int, started: float, landed: float) -> tuple[dict[str, object], ...]:
    """一拍两行：`ticks.jsonl` 是**每次心跳一行**。"""
    return (
        {"kind": "beat", "tick": index, "phase": "liftoff", "at": started},
        {"kind": "beat", "tick": index, "phase": "landed", "at": landed},
    )


def _forward(*, tick: int, at: float, command: str, subject: str = "model:x") -> dict:
    return {"tick": tick, "at": at, "command": command, "subject": subject}


def test_start_is_zero_and_deltas_are_relative() -> None:
    """**起点 0**：第一条的增量是 0，之后是相对上一条的增量，不是绝对时刻。"""
    emitter = Emitter.from_ticks(
        ticks=_beat(1, 100.0, 101.0),
        forwards=(_forward(tick=1, at=100.5, command="read docs/a.md"),),
    )
    emissions = emitter.emissions()
    assert emissions[0].at_ns == 0
    assert [item.event.kind for item in emissions] == [
        EventKind.RAISE,
        EventKind.ACT,
        EventKind.SETTLE,
    ]
    # 相对增量：rise 0 → act 500ms → settle 500ms。**绝对时刻被丢掉了。**
    assert [item.event.delta_ns for item in emissions] == [
        0,
        500_000_000,
        500_000_000,
    ]
    assert emitter.span_ns() == 1_000_000_000


def test_absolute_timestamps_do_not_leak_into_the_pattern() -> None:
    """同一段模式、不同的墙上时刻 → **同一条事件流**。"""
    early = Emitter.from_ticks(
        ticks=_beat(1, 10.0, 11.0),
        forwards=(_forward(tick=1, at=10.5, command="read a"),),
    )
    late = Emitter.from_ticks(
        ticks=_beat(1, 9_999.0, 10_000.0),
        forwards=(_forward(tick=1, at=9_999.5, command="read a"),),
    )
    assert [item.event.delta_ns for item in early.emissions()] == [
        item.event.delta_ns for item in late.emissions()
    ]
    assert [item.event.command for item in early.emissions()] == [
        item.event.command for item in late.emissions()
    ]


def test_empty_tick_still_emits_raise_and_settle() -> None:
    """**空拍也是模式**：当时确实有一拍什么都没做。"""
    emitter = Emitter.from_ticks(ticks=_beat(2, 5.0, 6.0), forwards=())
    kinds = [item.event.kind for item in emitter.emissions()]
    assert kinds == [EventKind.RAISE, EventKind.SETTLE]
    assert emitter.counts()["act"] == 0


def test_refusal_is_an_event_not_an_absence() -> None:
    """**拒绝是模式的一部分**，不是"这一步没发生"。"""
    emitter = Emitter.from_ticks(
        ticks=_beat(1, 0.0, 2.0),
        forwards=(_forward(tick=1, at=0.5, command="write docs/a.md \"x\""),),
        refusals=(
            {"tick": 1, "at": 1.0, "refusal": "unauthorized", "command": "rm x"},
        ),
    )
    kinds = [item.event.kind for item in emitter.emissions()]
    assert kinds == [EventKind.RAISE, EventKind.ACT, EventKind.REFUSE, EventKind.SETTLE]
    refusal = next(
        item.event for item in emitter.emissions() if item.event.kind is EventKind.REFUSE
    )
    assert refusal.reason == "unauthorized"


def test_axis_changes_the_driver_not_the_pattern() -> None:
    """**时间与拍只是驱动轴**：三根轴给出同一段模式。"""
    ticks = _beat(1, 0.0, 1.0)
    forwards = (_forward(tick=1, at=0.5, command="read docs/a.md"),)
    shapes = set()
    for axis in (Axis.TICK, Axis.TIME, Axis.SIGNAL):
        emitter = Emitter.from_ticks(ticks=ticks, forwards=forwards, axis=axis)
        shapes.add(
            tuple(
                (item.event.kind.value, item.event.command)
                for item in emitter.emissions()
            )
        )
    assert len(shapes) == 1


def test_first_delta_must_be_zero() -> None:
    with pytest.raises(ValueError, match="第一条"):
        Emitter(
            events=(
                PatternEvent(0, EventKind.RAISE, 42),
                PatternEvent(1, EventKind.SETTLE, 0),
            )
        )


def test_seq_must_be_contiguous() -> None:
    with pytest.raises(ValueError, match="seq"):
        Emitter(
            events=(
                PatternEvent(0, EventKind.RAISE, 0),
                PatternEvent(2, EventKind.SETTLE, 0),
            )
        )


def test_no_ticks_means_no_scenario() -> None:
    with pytest.raises(ValueError, match="没有场景"):
        Emitter.from_ticks(ticks=(), forwards=())


# ---------------------------------------------------------------- 调度差异


def _flat(**kwargs: object) -> Emitter:
    del kwargs
    return Emitter(
        events=(
            PatternEvent(0, EventKind.RAISE, 0),
            PatternEvent(1, EventKind.ACT, 10, command="read docs/a.md"),
            PatternEvent(2, EventKind.SETTLE, 10),
        )
    )


def test_compare_schedules_separates_timing_from_content() -> None:
    """**归因时分离调度差异**：同一内容、不同增量 → `content_equal` 仍为真。"""
    parent = _flat()
    fork = Emitter(
        events=(
            PatternEvent(0, EventKind.RAISE, 0),
            PatternEvent(1, EventKind.ACT, 99, command="read docs/a.md"),
            PatternEvent(2, EventKind.SETTLE, 10),
        )
    )
    delta = compare_schedules(parent, fork)
    assert delta.content_equal is True
    assert delta.only_in_parent == ()
    assert delta.only_in_fork == ()
    assert delta.timing == ((1, 10, 99),)
    assert delta.to_json()["content_equal"] is True


def test_compare_schedules_reports_missing_commands_as_content() -> None:
    fork = Emitter(
        events=(
            PatternEvent(0, EventKind.RAISE, 0),
            PatternEvent(1, EventKind.SETTLE, 0),
        )
    )
    delta = compare_schedules(_flat(), fork)
    assert delta.content_equal is False
    assert delta.only_in_parent == ("act:read docs/a.md",)
    assert delta.only_in_fork == ()
