"""**变异测试逼出来的用例**：`Emitter.from_ticks` 的映射关系。

## 为什么有这份文件

2026-11-04 第一次真正跑完一轮变异（`scripts/mutate_one.sh`，范围
`kernel/emitter.py`）：**136 个变异体，122 个存活**，其中 `from_ticks`
一个函数占 **86 个**。

第一个存活变体是：

```diff
-        tick = _opt_int(row.get("tick"))
+        tick = None
```

测试仍然全绿。因为它把每一条动作都挂到 `None` 那组，而**没有任何用例
断言"某条动作落在了第 k 拍"**——之前的用例只数了事件类型的顺序。

这条正是 [README](README.md) §7.1 说的"只测流程、不测身份字段"。
所以这里每条用例都断言**具体的挂接位置**：哪条事件属于哪一拍、`at` 是多少。

用户判据：**"mut 保证环都测试过。"** 这些分支不测，变异体就会活下来。
"""

from __future__ import annotations

from reassay.kernel.emitter import (
    Axis,
    Emitter,
    EventKind,
    PatternEvent,
    compare_schedules,
)


def _beat(index: int, started: float, landed: float) -> tuple[dict[str, object], ...]:
    """一拍两行（`ticks.jsonl` 是**每次心跳一行**）。"""
    return (
        {"kind": "beat", "tick": index, "phase": "liftoff", "at": started},
        {"kind": "beat", "tick": index, "phase": "landed", "at": landed},
    )


def _act(tick: int | None, at: float, command: str, subject: str = "model:x") -> dict:
    return {"tick": tick, "at": at, "command": command, "subject": subject}


# ---------------------------------------------------------------- 挂接位置


def test_an_action_lands_in_the_tick_that_names_it() -> None:
    """**动作按它自己的 `tick` 字段归拍**——不是按到达顺序、也不是全挂 None。

    这条杀掉的就是 `tick = None` 那个变异体：改了之后这里会断言失败，
    因为动作不再出现在它该在的那一拍。
    """
    events = _beat(1, 0.0, 1.0) + _beat(2, 2.0, 3.0)
    emitter = Emitter.from_ticks(
        ticks=events,
        forwards=(
            _act(1, 0.5, "read docs/a.md"),
            _act(2, 2.5, "read docs/b.md"),
        ),
    )
    ticks_of_acts = [
        item.event.tick for item in emitter.emissions() if item.event.kind is EventKind.ACT
    ]
    assert ticks_of_acts == [1, 2]
    commands = [
        item.event.command
        for item in emitter.emissions()
        if item.event.kind is EventKind.ACT
    ]
    assert commands == ["read docs/a.md", "read docs/b.md"]


def test_an_action_stays_in_its_own_tick_even_if_another_tick_exists() -> None:
    """**两拍各有动作时不能串**：第 1 拍的动作不该跑到第 2 拍。

    与上一条互补：上一条查"序号对不对"，这条查"内容没被挪走"。
    """
    emitter = Emitter.from_ticks(
        ticks=_beat(1, 0.0, 1.0) + _beat(2, 2.0, 3.0),
        forwards=(
            _act(2, 2.1, "write docs/late.md \"x\""),
            _act(1, 0.1, "write docs/early.md \"x\""),
        ),
    )
    per_tick: dict[int | None, list[str | None]] = {}
    for item in emitter.emissions():
        per_tick.setdefault(item.event.tick, []).append(item.event.command)
    assert per_tick[1] == [None, 'write docs/early.md "x"', None]
    assert per_tick[2] == [None, 'write docs/late.md "x"', None]


def test_an_empty_tick_has_no_action() -> None:
    """**空拍就是空拍**：不能因为别处有动作就被塞进一条。"""
    emitter = Emitter.from_ticks(
        ticks=_beat(1, 0.0, 1.0) + _beat(2, 2.0, 3.0),
        forwards=(_act(1, 0.5, "read docs/a.md"),),
    )
    second = [item for item in emitter.emissions() if item.event.tick == 2]
    assert [item.event.kind for item in second] == [EventKind.RAISE, EventKind.SETTLE]


# ---------------------------------------------------------------- 时刻


def test_actions_are_ordered_by_time_within_a_tick() -> None:
    """**同一拍里按 `at` 排序**，不按给进来的顺序。"""
    emitter = Emitter.from_ticks(
        ticks=_beat(1, 0.0, 10.0),
        forwards=(
            _act(1, 5.0, "read docs/late.md"),
            _act(1, 1.0, "read docs/early.md"),
        ),
    )
    commands = [
        item.event.command
        for item in emitter.emissions()
        if item.event.kind is EventKind.ACT
    ]
    assert commands == ["read docs/early.md", "read docs/late.md"]


def test_deltas_come_from_the_recorded_times() -> None:
    """**增量由记录的时刻算出**：raise 0 → act 500ms → settle 500ms。"""
    emitter = Emitter.from_ticks(
        ticks=_beat(1, 100.0, 101.0),
        forwards=(_act(1, 100.5, "read docs/a.md"),),
    )
    emissions = emitter.emissions()
    assert [item.event.delta_ns for item in emissions] == [0, 500_000_000, 500_000_000]
    assert [item.at_ns for item in emissions] == [0, 500_000_000, 1_000_000_000]


def test_an_action_at_the_exact_boundary_stays_inside_its_tick() -> None:
    """边界含两端：正好在起跳/落地时刻的动作属于这一拍。"""
    emitter = Emitter.from_ticks(
        ticks=_beat(1, 10.0, 20.0),
        forwards=(_act(1, 10.0, "read docs/a.md"), _act(1, 20.0, "read docs/b.md")),
    )
    assert [item.event.kind for item in emitter.emissions()] == [
        EventKind.RAISE,
        EventKind.ACT,
        EventKind.ACT,
        EventKind.SETTLE,
    ]


def test_a_boundary_action_of_a_later_tick_is_not_pulled_back() -> None:
    """第 2 拍起跳时刻的动作属于**第 2 拍**，不能被第 1 拍吸走。"""
    emitter = Emitter.from_ticks(
        ticks=_beat(1, 0.0, 10.0) + _beat(2, 10.0, 20.0),
        forwards=(_act(2, 10.0, "read docs/second.md"),),
    )
    owners = [
        item.event.tick
        for item in emitter.emissions()
        if item.event.kind is EventKind.ACT
    ]
    assert owners == [2]


# ---------------------------------------------------------------- 拒绝


def test_refusals_are_events_in_their_tick() -> None:
    refusals = (
        {"tick": 1, "at": 0.5, "refusal": "unauthorized", "command": "rm x"},
    )
    emitter = Emitter.from_ticks(
        ticks=_beat(1, 0.0, 1.0), forwards=(), refusals=refusals
    )
    refused = [
        item.event for item in emitter.emissions() if item.event.kind is EventKind.REFUSE
    ]
    assert len(refused) == 1
    assert refused[0].reason == "unauthorized"
    assert refused[0].tick == 1


def test_subject_travels_with_the_action() -> None:
    """**主体要跟着动作走**：重跑时用它判授权（X-7）。"""
    emitter = Emitter.from_ticks(
        ticks=_beat(1, 0.0, 1.0),
        forwards=(_act(1, 0.5, "write docs/a.md \"x\"", subject="model:alpha"),),
    )
    act = next(
        item.event for item in emitter.emissions() if item.event.kind is EventKind.ACT
    )
    assert act.subject == "model:alpha"


# ---------------------------------------------------------------- 无拍号的观察


def test_an_observation_without_a_tick_is_placed_by_its_time() -> None:
    """**事实链不记拍号**，观察按 `at` 落进哪一拍来决定归属。"""
    emitter = Emitter.from_ticks(
        ticks=_beat(1, 0.0, 10.0) + _beat(2, 20.0, 30.0),
        forwards=(),
        observations=(
            {"command": "read docs/a.md", "at": 5.0, "tick": None, "subject": None},
            {"command": "read docs/b.md", "at": 25.0, "tick": None, "subject": None},
        ),
    )
    owners = [
        (item.event.tick, item.event.command)
        for item in emitter.emissions()
        if item.event.kind is EventKind.ACT
    ]
    assert owners == [(1, "read docs/a.md"), (2, "read docs/b.md")]


def test_an_observation_outside_every_tick_is_dropped() -> None:
    """**落不进任何一拍的观察不属于这段历史**：丢掉，不编给它一拍。"""
    emitter = Emitter.from_ticks(
        ticks=_beat(1, 0.0, 10.0),
        forwards=(),
        observations=(
            {"command": "read docs/late.md", "at": 99.0, "tick": None, "subject": None},
        ),
    )
    assert emitter.counts()["act"] == 0


# ---------------------------------------------------------------- 调度差异


def test_compare_schedules_counts_content_not_timing() -> None:
    """**内容不同才算不可复现**：只差增量时 `content_equal` 仍为真。"""
    parent = Emitter(
        events=(
            PatternEvent(0, EventKind.RAISE, 0),
            PatternEvent(1, EventKind.ACT, 10, command="read docs/a.md"),
            PatternEvent(2, EventKind.SETTLE, 10),
        )
    )
    fork = Emitter(
        events=(
            PatternEvent(0, EventKind.RAISE, 0),
            PatternEvent(1, EventKind.ACT, 10, command="read docs/b.md"),
            PatternEvent(2, EventKind.SETTLE, 10),
        )
    )
    delta = compare_schedules(parent, fork)
    assert delta.content_equal is False
    assert delta.only_in_parent == ("act:read docs/a.md",)
    assert delta.only_in_fork == ("act:read docs/b.md",)


def test_counts_tally_every_kind() -> None:
    emitter = Emitter(
        events=(
            PatternEvent(0, EventKind.RAISE, 0),
            PatternEvent(1, EventKind.ACT, 1, command="read a"),
            PatternEvent(2, EventKind.REFUSE, 1, reason="x"),
            PatternEvent(3, EventKind.SETTLE, 1),
        )
    )
    assert emitter.counts() == {"raise": 1, "act": 1, "refuse": 1, "settle": 1}


def test_axis_does_not_change_counts() -> None:
    events = (
        PatternEvent(0, EventKind.RAISE, 0),
        PatternEvent(1, EventKind.SETTLE, 5),
    )
    base = Emitter(events=events).counts()
    for axis in (Axis.TIME, Axis.SIGNAL):
        assert Emitter(events=events, axis=axis).counts() == base
