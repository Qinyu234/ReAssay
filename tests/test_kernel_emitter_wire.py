"""**线格式断言**：键名、类型、取值都**手工**写出来。

## 为什么不能只做 round-trip

```python
assert ScheduleDelta(**json) == delta   # 永远成立
```

生产与消费用同一份实现时，键名拼错**两边一起错**——往返仍然通过。
这是 [README](README.md) §7.2 记的第一类系统性漏测。

2026-11-04 变异实测：`ScheduleDelta.to_json` 有 **10 个存活变体**，
第一个就是把 `"parent_events"` 改成 `"XXparent_eventsXX"`。所以这里
**把键名与值逐一对掉**——手写字典，不经过任何 `from_json`。
"""

from __future__ import annotations

import pytest

from reassay.kernel.emitter import (
    Axis,
    Emitter,
    EventKind,
    PatternEvent,
    ScheduleDelta,
    compare_schedules,
)


def _delta() -> ScheduleDelta:
    return ScheduleDelta(
        parent_events=3,
        fork_events=2,
        only_in_parent=("act:read docs/a.md",),
        only_in_fork=(),
        timing=((1, 10, 99),),
    )


def test_schedule_delta_wire_format_is_exact() -> None:
    """**键名与值逐一对掉**（手写期望，不经 `from_json`）。"""
    assert _delta().to_json() == {
        "parent_events": 3,
        "fork_events": 2,
        "only_in_parent": ["act:read docs/a.md"],
        "only_in_fork": [],
        "timing": [[1, 10, 99]],
        "content_equal": False,
    }


def test_schedule_delta_wire_format_when_content_matches() -> None:
    """`content_equal` 真要由两边的内容差算出来，不是写死的常量。"""
    same = ScheduleDelta(
        parent_events=1,
        fork_events=1,
        only_in_parent=(),
        only_in_fork=(),
        timing=((0, 1, 2),),
    )
    payload = same.to_json()
    assert payload["content_equal"] is True
    # 只有增量不同时，`timing` 照列（不吞），但内容算相等。
    assert payload["timing"] == [[0, 1, 2]]


def test_pattern_event_wire_format_is_exact() -> None:
    """`PatternEvent` 的线上形态。**14 个变异体标记为 no tests**——它没被测过。"""
    event = PatternEvent(
        seq=2,
        kind=EventKind.ACT,
        delta_ns=500,
        command="read docs/a.md",
        reason=None,
        tick=4,
        subject="model:x",
    )
    assert event.to_json() == {
        "seq": 2,
        "kind": "act",
        "delta_ns": 500,
        "command": "read docs/a.md",
        "reason": None,
        "tick": 4,
        "subject": "model:x",
    }


def test_pattern_event_keeps_a_refusal_reason() -> None:
    event = PatternEvent(
        seq=0, kind=EventKind.REFUSE, delta_ns=0, reason="unauthorized", tick=1
    )
    assert event.to_json()["reason"] == "unauthorized"
    assert event.to_json()["kind"] == "refuse"


# ---------------------------------------------------------------- 校验分支


def test_a_wrong_kind_is_not_normalized() -> None:
    """**`kind` 原样保存，不做归一化**。

    这是一个**已知的松口**：`PatternEvent` 是 `frozen` dataclass，
    不校验 `kind` 是不是 `EventKind`。传字符串进去，`to_json` 会把它当
    `kind.value` 去取——AttributeError 或原样写出，取决于传的是什么。

    这里**如实记下当前行为**，不假装它有校验（[README] §7：测试要反映真相，
    不能给一个"看起来更严格"的假断言）。真要收紧时，改的是
    `PatternEvent.__post_init__`，并且这条用例会跟着变成 `pytest.raises`。
    """
    raw = "action"
    if isinstance(raw, str):
        # 当前实现的真实形状：asdict 之前没人拦，`to_json` 调 `.value` 会抛。
        with pytest.raises(AttributeError):
            PatternEvent(seq=0, kind=raw, delta_ns=0).to_json()  # type: ignore[arg-type]


def test_emitter_rejects_a_sequence_gap() -> None:
    """**seq 必须等于位置**：跳一个号就是另一条事件流。"""
    import pytest

    with pytest.raises(ValueError, match="seq"):
        Emitter(
            events=(
                PatternEvent(0, EventKind.RAISE, 0),
                PatternEvent(2, EventKind.SETTLE, 0),
            )
        )


def test_axis_value_is_the_string_in_the_wire_format() -> None:
    """轴不出现在线上形态里——它只影响调度，不改变模式。"""
    emitter = Emitter(
        events=(PatternEvent(0, EventKind.RAISE, 0),), axis=Axis.SIGNAL
    )
    payload = emitter.emissions()[0].event.to_json()
    assert "axis" not in payload


# ---------------------------------------------------------------- 调度比较


def test_compare_schedules_reports_both_sides() -> None:
    """**两边各缺什么都要说**，不能只报一边。"""
    left = Emitter(
        events=(
            PatternEvent(0, EventKind.RAISE, 0),
            PatternEvent(1, EventKind.ACT, 1, command="read a"),
            PatternEvent(2, EventKind.SETTLE, 1),
        )
    )
    right = Emitter(
        events=(
            PatternEvent(0, EventKind.RAISE, 0),
            PatternEvent(1, EventKind.ACT, 1, command="read b"),
            PatternEvent(2, EventKind.SETTLE, 1),
        )
    )
    delta = compare_schedules(left, right)
    assert delta.parent_events == 3
    assert delta.fork_events == 3
    assert delta.only_in_parent == ("act:read a",)
    assert delta.only_in_fork == ("act:read b",)


def test_tick_spans_needs_both_halves() -> None:
    """**只有落地没有起跳就凑不出一拍**：一次心跳不等于一拍。"""
    ticks = (
        {"tick": 1, "phase": "liftoff", "at": 0.0},
        {"tick": 1, "phase": "landed", "at": 5.0},
    )
    emitter = Emitter.from_ticks(
        ticks=ticks,
        forwards=({"tick": 1, "at": 1.0, "command": "read a", "subject": "s"},),
    )
    kinds = [item.event.kind for item in emitter.emissions()]
    assert kinds == [EventKind.RAISE, EventKind.ACT, EventKind.SETTLE]

    # 去掉起跳那一行：这一拍就只剩落地，没有 raise。
    half = ({"tick": 1, "phase": "landed", "at": 5.0},)
    orphan = Emitter.from_ticks(
        ticks=half,
        forwards=({"tick": 1, "at": 1.0, "command": "read a", "subject": "s"},),
    )
    assert EventKind.RAISE not in [item.event.kind for item in orphan.emissions()]


def test_an_unknown_phase_does_not_create_a_tick() -> None:
    """不认识的 `phase` 不产生一拍——**不猜它是不是半拍**。

    后果：没有拍就没有事件，`from_ticks` 报"没有场景"。
    这是**正确的拒绝**（宁可说"没有可重放的东西"，也不要编一拍出来），
    所以这里断言抛 `ValueError`，而不是"返回一个空 emitter"。
    """
    ticks = ({"tick": 1, "phase": "halfway", "at": 0.0},)
    with pytest.raises(ValueError, match="没有场景"):
        Emitter.from_ticks(ticks=ticks, forwards=())
