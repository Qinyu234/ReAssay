"""虚拟事件发射器：**把一段历史重放成一串"模式事件"，喂给一次重跑。**

## 为什么不是"再跑一遍 loop"

人类 2026-11-04：

> **"统一成'起点 0 + 相对增量'的增量调度，时间参数和拍只是驱动轴不同；语义等价，
> 模式事件化，归因时分离调度差异。本质上 heartbeat 或者拍本质上是一种并发控制策略，
> 要改也无所谓，对于一些复测场景基本无所谓。"**

所以这里只有三件东西：

| | 含义 |
|---|---|
| **起点 0** | 每次重跑都从 0 开始数，**不记绝对时刻** |
| **相对增量** | 每条事件记 `delta_ns`（距上一条），不记"第 3 拍发生在 14:32:07" |
| **驱动轴** | `tick` / `time` / `signal`——**同一种模式、不同轴**，不是三套机制 |

拍与时间因此是**可互换的驱动轴**，不是两套语义。选哪根轴是调度策略
（"对复测场景基本无所谓"），**不改变重放出来的是什么**。

## 模式事件化

一次执行被拆成**模式事件**（`PatternEvent`）而不是"loop 里的第几步"：

```text
起拍 ──▶ 动作 ──▶ 落地            （普通一步）
起拍 ──▶ 动作 ──▶ 拒绝 ──▶ 落地    （被拒的一步：拒绝也是模式的一部分）
```

被拒的动作、空转的拍，**都是模式**。丢掉它们，重跑就不再是同一个场景——
而归因最需要知道的恰恰是"父线在这里被拒了一次"。

## 归因时分离调度差异

`ScheduleDelta` 是**单独一栏**：哪些事件只在调度上不同（多了一拍空转、
某条延迟了 40ms），哪些是**内容**不同（这一条指令根本没发生过）。
两者混在一起报，就会把"机器慢了一点"说成"策略变了"。

## 这里的 emit 只是"排程"，不是"执行"

`Emitter` 不调用内核、不写盘、不授权。它产出一串 `Emission`，由调用方
（`Backtest`）按时喂给 `Gateway`。**"看"不需要它**——只读回放是一条指令
（[00-product](../docs/00-product.md) §10.2）。
"""

from __future__ import annotations

from dataclasses import dataclass
from enum import Enum

__all__ = [
    "Axis",
    "Emission",
    "Emitter",
    "EventKind",
    "PatternEvent",
    "ScheduleDelta",
    "compare_schedules",
]


class Axis(str, Enum):
    """驱动轴。**同一种模式、不同的东西在推进它。**"""

    TICK = "tick"
    """按拍推进：原样重放父线的拍边界（`ticks.jsonl` 里那一串）。"""
    TIME = "time"
    """按时间推进：只认 `delta_ns`，拍由调用方在两次事件之间自己落。"""
    SIGNAL = "signal"
    """按信号推进：有多条事件攒着就一起发，没有就等。**不承诺任何时刻。**"""


class EventKind(str, Enum):
    """模式事件。**被拒与空转都是一等事件。**"""

    RAISE = "raise"
    """起拍。"""
    ACT = "act"
    """一次动作（指令文本原文）。"""
    REFUSE = "refuse"
    """动作被拒。**拒绝是模式的一部分**，不是"这一步没发生"。"""
    SETTLE = "settle"
    """落地。"""


@dataclass(frozen=True, slots=True)
class PatternEvent:
    """一条模式事件。**`seq` 从 0 起，`delta_ns` 是相对上一条的增量。**"""

    seq: int
    kind: EventKind
    delta_ns: int
    command: str | None = None
    """`act` 才有：指令文本原文（与 forward 表同一个字段）。"""
    reason: str | None = None
    """`refuse` 才有：拒绝理由（机器可读的那部分）。"""
    tick: int | None = None
    """父线里它落在第几拍。`None` = 这条事件本身不落在某一拍（例如 signal 轴）。"""
    subject: str | None = None
    """发起者。**重跑时保留**——它决定授权判定（X-7：三方无歧视，但主体仍要判）。"""

    def to_json(self) -> dict[str, object]:
        return {
            "seq": self.seq,
            "kind": self.kind.value,
            "delta_ns": self.delta_ns,
            "command": self.command,
            "reason": self.reason,
            "tick": self.tick,
            "subject": self.subject,
        }


@dataclass(frozen=True, slots=True)
class Emission:
    """排程好的一条：**该发哪条模式事件、相对起点多久之后。**"""

    at_ns: int
    """相对**起点 0**的累计纳秒。起点 0 就是重跑开始的那一刻。"""
    event: PatternEvent


@dataclass(frozen=True, slots=True)
class Emitter:
    """把模式事件按一根轴排成时间线。**纯函数，不碰盘。**"""

    events: tuple[PatternEvent, ...]
    axis: Axis = Axis.TICK

    def __post_init__(self) -> None:
        if not self.events:
            raise ValueError("发射器至少要有一条事件。")
        for index, event in enumerate(self.events):
            if event.seq != index:
                raise ValueError(
                    f"模式事件的 seq 必须从 0 连续；第 {index} 条是 {event.seq}。"
                )
            if event.delta_ns < 0:
                raise ValueError(f"seq={event.seq} 的增量是负的。")
        if self.events[0].delta_ns != 0:
            raise ValueError("第一条事件相对起点 0 的增量必须是 0。")

    @classmethod
    def from_ticks(
        cls,
        *,
        ticks: tuple[dict[str, object], ...],
        forwards: tuple[dict[str, object], ...],
        refusals: tuple[dict[str, object], ...] = (),
        observations: tuple[dict[str, object], ...] = (),
        axis: Axis = Axis.TICK,
    ) -> Emitter:
        """把父线的 ticks / forward / 拒绝 / **观察** 拼成一条模式事件流。

        四者的对应关系是**拍号**（`tick`）：一拍里先后发生什么，看 `at`。
        没有对应动作的拍仍然发 `raise → settle`——**空拍也是模式**
        （它记录"当时确实有一拍什么都没做"）。

        ## 为什么要有 `observations`

        **只读动作不进 forward 表**（那张表只记改了世界的动作，
        `commands.py` 头注释）。如果事件源只读 forward，"读了一次"这件事
        在模式里就消失了——于是 replay 与父线的调度**永远对得上**，
        只是因为它什么都没看到。观察进模式事件，`read` 才是一个能被
        复现、能被比较的步骤。
        """
        by_tick: dict[int | None, list[tuple[float, EventKind, dict[str, object]]]] = {}
        for row in forwards:
            tick = _opt_int(row.get("tick"))
            by_tick.setdefault(tick, []).append(
                (float(str(row.get("at", 0.0))), EventKind.ACT, row)
            )
        for row in observations:
            tick = _opt_int(row.get("tick"))
            by_tick.setdefault(tick, []).append(
                (float(str(row.get("at", 0.0))), EventKind.ACT, row)
            )
        for row in refusals:
            tick = _opt_int(row.get("tick"))
            by_tick.setdefault(tick, []).append(
                (float(str(row.get("at", 0.0))), EventKind.REFUSE, row)
            )
        events: list[PatternEvent] = []
        last_ts: float | None = None
        spans = _tick_spans(ticks)
        # **没有拍号的观察按时刻归拍**：事实链不记 `tick`，但它有 `at`。
        # 用 `at` 落进哪一拍的区间（`[raise, settle)`）来定，落不进去就丢掉
        # （它不属于任何一拍，不该被编进某一拍的语义里）。
        for at, kind, row in sorted(
            by_tick.pop(None, []), key=lambda item: item[0]
        ):
            for index, raised_at, landed_at in spans:
                if raised_at is None:
                    continue
                end = landed_at if landed_at is not None else raised_at
                if raised_at <= at <= end:
                    by_tick.setdefault(index, []).append((at, kind, row))
                    break
        for index, raised_at, landed_at in spans:
            if raised_at is not None:
                events.append(
                    _mk(
                        events,
                        EventKind.RAISE,
                        last_ts,
                        raised_at,
                        tick=index,
                    )
                )
                last_ts = raised_at
            for at, kind, row in sorted(
                by_tick.get(index, []), key=lambda item: item[0]
            ):
                events.append(
                    _mk(
                        events,
                        kind,
                        last_ts,
                        at,
                        tick=index,
                        command=(
                            None if row.get("command") is None else str(row["command"])
                        ),
                        subject=(
                            None if row.get("subject") is None else str(row["subject"])
                        ),
                        reason=(
                            None
                            if row.get("refusal") is None
                            else str(row.get("refusal"))
                        ),
                    )
                )
                last_ts = at
            if landed_at is not None:
                events.append(
                    _mk(events, EventKind.SETTLE, last_ts, landed_at, tick=index)
                )
                last_ts = landed_at
        if not events:
            raise ValueError("父线里没有可重放的拍；没有场景就没有回测。")
        return cls(events=tuple(events), axis=axis)

    def emissions(self) -> tuple[Emission, ...]:
        """排成时间线。**`at_ns` 是从起点 0 累加出来的，不是绝对时刻。**"""
        out: list[Emission] = []
        elapsed = 0
        for event in self.events:
            elapsed += event.delta_ns
            out.append(Emission(at_ns=elapsed, event=event))
        return tuple(out)

    def span_ns(self) -> int:
        return sum(event.delta_ns for event in self.events)

    def counts(self) -> dict[str, int]:
        tally: dict[str, int] = {kind.value: 0 for kind in EventKind}
        for event in self.events:
            tally[event.kind.value] += 1
        return tally


@dataclass(frozen=True, slots=True)
class ScheduleDelta:
    """**调度差异**，与内容差异分开报。

    `only_in_parent` / `only_in_fork` 是**内容**层面的不同（某条指令只有一边有）；
    `timing` 是**调度**层面的不同（两边都有，但增量不同）。
    归因时只说前者；后者单独列出，免得把"机器慢了一点"说成"策略变了"。
    """

    parent_events: int
    fork_events: int
    only_in_parent: tuple[str, ...]
    only_in_fork: tuple[str, ...]
    timing: tuple[tuple[int, int, int], ...]
    """`(seq, parent_delta_ns, fork_delta_ns)`：同一条事件的两边增量不同。"""

    @property
    def content_equal(self) -> bool:
        """**内容是否一致**：只看有没有对方没有的事件，**不看增量**。"""
        return not self.only_in_parent and not self.only_in_fork

    def to_json(self) -> dict[str, object]:
        return {
            "parent_events": self.parent_events,
            "fork_events": self.fork_events,
            "only_in_parent": list(self.only_in_parent),
            "only_in_fork": list(self.only_in_fork),
            "timing": [list(item) for item in self.timing],
            "content_equal": self.content_equal,
        }


def compare_schedules(parent: Emitter, fork: Emitter) -> ScheduleDelta:
    """比两条事件流。**内容与调度分开报**（00-product §10.3 的最后一栏）。"""

    def key(event: PatternEvent) -> str:
        return f"{event.kind.value}:{event.command or ''}"

    parent_keys = [key(item) for item in parent.events]
    fork_keys = [key(item) for item in fork.events]
    only_parent = tuple(
        item for item in parent_keys if item not in fork_keys
    )
    only_fork = tuple(item for item in fork_keys if item not in parent_keys)
    timing: list[tuple[int, int, int]] = []
    for index, (left, right) in enumerate(zip(parent.events, fork.events)):
        if left.delta_ns != right.delta_ns:
            timing.append((index, left.delta_ns, right.delta_ns))
    return ScheduleDelta(
        parent_events=len(parent.events),
        fork_events=len(fork.events),
        only_in_parent=only_parent,
        only_in_fork=only_fork,
        timing=tuple(timing),
    )


# ------------------------------------------------------------------ 内部


def _mk(
    so_far: list[PatternEvent],
    kind: EventKind,
    previous_ts: float | None,
    at: float,
    *,
    tick: int | None,
    command: str | None = None,
    subject: str | None = None,
    reason: str | None = None,
) -> PatternEvent:
    delta = 0 if previous_ts is None else max(0, int(round((at - previous_ts) * 1e9)))
    return PatternEvent(
        seq=len(so_far),
        kind=kind,
        delta_ns=delta,
        command=command,
        reason=reason,
        tick=tick,
        subject=subject,
    )


def _opt_int(value: object) -> int | None:
    return None if value is None else int(str(value))


def _opt_float(value: object) -> float | None:
    return None if value is None else float(str(value))


def _tick_spans(
    ticks: tuple[dict[str, object], ...],
) -> tuple[tuple[int, float | None, float | None], ...]:
    """把 `ticks.jsonl` 折叠成 **每拍一个区间**。

    `ticks.jsonl` 是**每次心跳一行**（`liftoff` 一行、`land` 一行），字段是
    `tick` / `phase` / `at`——不是"每拍一行、带 started_at/landed_at"。
    这个函数是那张表的唯一读法：**一次心跳不等于一拍**，
    没落地的半拍给出 `landed_at=None`（它是一拍，只是还没结束）。
    """
    spans: dict[int, list[float | None]] = {}
    for row in ticks:
        index = _opt_int(row.get("tick"))
        if index is None:
            continue
        at = _opt_float(row.get("at"))
        phase = str(row.get("phase", ""))
        slot = spans.setdefault(index, [None, None])
        if phase == "liftoff":
            slot[0] = at
        elif phase == "landed":
            slot[1] = at
    return tuple(
        (index, slot[0], slot[1]) for index, slot in sorted(spans.items())
    )
