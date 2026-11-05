"""拟合数据 → 模式事件流。**给回测一个"custom"的入口。**

## 为什么需要这个模块

真实历史回测回答的是"**当时**换掉这个会怎样"。但有两个理由让它不够用
（人类 2026-11-05）：

> **"这个只是给一个 custom 的机会，因为回测数据和服务器承压不一定是一致的。
> 还有可以从网络上爬 benchmark。"**

1. **历史不等于压力**：真实 trace 是在某台机器的某个负载下产生的，换台机器
   重放，"同样的历史"未必是"同样的压力"；
2. **历史里没有的东西造不出来**：想测"如果这一拍收到的是另一个请求呢"，
   父线根本不会有那一拍。

所以这里提供**独立于历史**的输入：把一份拟合数据直接编成 `Emitter`，
喂进同一个 `Backtest`。**机制不变**——授权、CAS、归因、两张表全都照旧；
变的只是"事件从哪来"。

## 三种输入，一个出口

| 来源 | 方法 | 用途 |
|---|---|---|
| 拟合数据（JSONL） | `from_rows` | 自己写的场景、改过的真实 trace |
| benchmark（JSON 数组） | `from_benchmark` | 从网络上爬来的题目集 |
| 结构化描述 | `from_script` | 代码里直接写一个场景，不落盘 |

三者最后都变成 `Emitter`，所以对下游**没有新的概念**。

## 为什么"拟合"是安全的

它**只影响输入，不影响判定**。拟合出来的每一步仍然要走 `Gateway.accept`：
没授权就是拒，CAS 不符就是 `stale_snapshot`，逆元写不出来就退。一个拟合场景
跑出来的结论，和真实历史跑出来的结论**在可信度上是同一级的**——
因为让它们可信的不是"数据来自真实历史"，而是**每一步都真的执行了**。

## 时间 diff：`delta_ns` 从哪来

人类 2026-11-05：**"就是根据时间 diff"**。所以每条事件的 `delta_ns`
是**相对上一条的真实间隔**，不是平均分摊。这一点很重要：回测要比的
是"同样的输入在不同压力下表现如何"，把间隔抹平就等于把压力抹掉了。

行里可以只给绝对时间戳 `at`（秒），这里负责做差；也可以直接给
`delta_ms`。两者都给时以 `delta_ms` 为准（显式优于换算）。
"""

from __future__ import annotations

import json
from collections.abc import Iterable, Mapping, Sequence
from dataclasses import dataclass
from pathlib import Path
from typing import Any

from .emitter import Axis, Emitter, EventKind, PatternEvent

__all__ = [
    "FitError",
    "from_benchmark",
    "from_rows",
    "from_script",
]


class FitError(ValueError):
    """拟合数据不合法。**说清楚是哪一条、哪一处**，不要只说"格式错误"。"""


# ------------------------------------------------------------------ 单个场景


@dataclass(frozen=True, slots=True)
class _Step:
    """拟合数据里的一步，还没编成模式事件。"""

    command: str
    at: float | None
    delta_ms: float | None
    tick: int | None
    subject: str | None
    refused: bool
    reason: str | None


def _step(raw: Mapping[str, Any], index: int) -> _Step:
    command = raw.get("command")
    if not isinstance(command, str) or not command.strip():
        raise FitError(f"第 {index + 1} 条缺少 command（要一条非空指令文本）。")
    at = raw.get("at")
    delta_ms = raw.get("delta_ms")
    for name, value in (("at", at), ("delta_ms", delta_ms)):
        if value is not None and not isinstance(value, (int, float)):
            raise FitError(f"第 {index + 1} 条的 {name} 必须是数字。")
    if delta_ms is not None and delta_ms < 0:
        raise FitError(f"第 {index + 1} 条的 delta_ms 不能是负的。")
    tick = raw.get("tick")
    if tick is not None and not isinstance(tick, int):
        raise FitError(f"第 {index + 1} 条的 tick 必须是整数。")
    subject = raw.get("subject")
    if subject is not None and not isinstance(subject, str):
        raise FitError(f"第 {index + 1} 条的 subject 必须是字符串。")
    reason = raw.get("reason")
    if reason is not None and not isinstance(reason, str):
        raise FitError(f"第 {index + 1} 条的 reason 必须是字符串。")
    return _Step(
        command=command,
        at=float(at) if at is not None else None,
        delta_ms=float(delta_ms) if delta_ms is not None else None,
        tick=tick,
        subject=subject,
        refused=bool(raw.get("refused", False)),
        reason=reason,
    )


def _deltas(steps: Sequence[_Step]) -> list[int]:
    """把一串步骤换算成**相对上一条**的纳秒增量。**第一条必须是 0。**

    ## 三条规矩

    1. 显式 `delta_ms` 优先——它是作者写下的间隔，不需要换算；
    2. 否则用相邻两条的 `at` 做差（这就是"时间 diff"）；
    3. 两者都没有时增量记 0，**不猜**：抹平间隔是一个决定，该由调用方
       显式给出 `delta_ms: 0`，而不是这里替他默认。

    ## 为什么单调性要挡

    `Emitter` 只要求增量非负。如果 `at` 是倒着给的（数据拼错了），
    做差会得到负数。**这里不静默取绝对值**：倒流的时间说明这份数据
    不是一条时间线，跑出来的结论也不该被当成时间线下的结论。
    """
    out: list[int] = []
    previous_at: float | None = None
    for index, step in enumerate(steps):
        if index == 0:
            # `Emitter` 要求第一条的增量是 0：起点 0 就是重跑开始的那一刻。
            out.append(0)
            previous_at = step.at
            continue
        if step.delta_ms is not None:
            out.append(int(step.delta_ms * 1_000_000))
        elif step.at is not None and previous_at is not None:
            gap = step.at - previous_at
            if gap < 0:
                raise FitError(
                    f"第 {index + 1} 条的 at={step.at} 比上一条的 {previous_at} 更早；"
                    "拟合数据必须是一条时间线。"
                )
            out.append(int(gap * 1_000_000_000))
        else:
            out.append(0)
        if step.at is not None:
            previous_at = step.at
    return out


def from_rows(
    rows: Iterable[Mapping[str, Any]],
    *,
    axis: Axis = Axis.TICK,
    ticks: int | None = 1,
) -> Emitter:
    """**拟合数据 → 发射器**。每行一条动作，按给定顺序排开。

    ## 每行是什么

    ```json
    {"command": "write docs/a.md hi", "at": 1000.0, "subject": "model:x"}
    {"command": "read docs/a.md",      "delta_ms": 250}
    {"command": "write docs/b.md x",   "refused": true, "reason": "not_causal"}
    ```

    - `command` **必填**：指令文本，与 forward 表同一个字段；
    - `at` / `delta_ms` 二选一或都不给，见 `_deltas`；
    - `refused: true` 排出的是 `REFUSE` 而不是 `ACT`——**被拒也是模式**
      （[emitter](emitter.py) 头注释），丢掉它重跑就不再是同一个场景；
    - `tick` 给出时保留。

    ## tick 默认开启

    人类 2026-11-05：**"tick 是默认开启，因为不写 tick 的并发逻辑很麻烦。"**

    所以默认 `ticks=1`：每一步都包在 `raise → 动作 → settle` 里。
    这是**默认值，不是语义**——拍本身不是核心概念（它只是为了并发批处理），
    但**不写拍的代价（并发逻辑要自己兜）比写拍大**，所以默认就给。

    真要一条不带拍的裸时间线（例如复现别人的 trace），显式给
    `ticks=None` 或 `0`：那时动作之间只隔 `delta_ns`，拍由调用方自己落。
    """
    steps = [_step(raw, index) for index, raw in enumerate(rows)]
    if not steps:
        raise FitError("拟合数据是空的：至少要有一条动作。")
    deltas = _deltas(steps)
    events: list[PatternEvent] = []
    for step, delta in zip(steps, deltas):
        kind = EventKind.REFUSE if step.refused else EventKind.ACT
        events.append(
            PatternEvent(
                seq=len(events),
                kind=kind,
                delta_ns=delta,
                command=step.command,
                reason=step.reason,
                tick=step.tick,
                subject=step.subject,
            )
        )
    return Emitter(events=tuple(_with_beats(tuple(events), ticks=ticks)), axis=axis)


def _with_beats(events: tuple[PatternEvent, ...], *, ticks: int | None) -> list[PatternEvent]:
    """把动作包进拍里：**一条动作一拍**（`raise → act → settle`）。

    ## 默认包，但不是因为它有语义

    人类 2026-11-05：**"tick 是默认开启，因为不写 tick 的并发逻辑很麻烦。"**

    拍**不是核心概念**——它只是为了并发批处理而存在（同一天的另一句话：
    "批并不是很核心的概念，因为我只是为了并发批处理做的"）。但**不写拍
    的代价**（并发逻辑要自己兜）比写拍大，所以默认值给 `ticks=1`。

    ## 为什么是"一条动作一拍"，不是"全部动作塞进一拍"

    **一拍只能写一次。** `Kernel.accept` 对**拍开始时**的快照做 CAS，所以
    同一拍里的第二条写必然拿到 `stale_snapshot`（2026-11-05 实测：三条写
    塞进一拍，只有第一条成功，后两条被拒）。

    这是内核的正确语义，不是缺陷——所以这里不能把一份动作全塞进一拍：
    那会让除第一条以外的每一条动作都变成"被拒"，而拟合数据本来是想
    让它们**都成功**的。改成一条动作一拍：读写各自独立，与真实执行一致。

    `ticks=N` 表示"整份数据重复 N 轮"，每轮内部仍然是一条动作一拍。
    `ticks=None` / `0` 时原样返回：作者明确不要拍。

    `seq` 重新编号，否则 `Emitter` 的连续性检查会拒。
    """
    if not ticks:
        return list(events)
    if ticks < 1:
        raise FitError(f"ticks 必须是正整数，收到 {ticks}。")
    out: list[PatternEvent] = []
    for _ in range(ticks):
        for event in events:
            out.append(PatternEvent(len(out), EventKind.RAISE, 0))
            out.append(
                PatternEvent(
                    len(out),
                    event.kind,
                    # **间隔必须跟着动作走。** 清零会把"根据时间 diff"这件事
                    # 整个抹掉：每条动作都变成同一时刻，压力信息没了。
                    event.delta_ns,
                    command=event.command,
                    reason=event.reason,
                    tick=event.tick,
                    subject=event.subject,
                )
            )
            out.append(PatternEvent(len(out), EventKind.SETTLE, 0))
    return out


# ------------------------------------------------------------------ 两个来源


def from_benchmark(
    payload: Any, *, axis: Axis = Axis.TICK, ticks: int | None = 1
) -> Emitter:
    """**benchmark → 发射器**。接受三种常见形状，不必先转换。

    ```json
    [{"command": "..."}, ...]                     // 裸数组
    {"cases": [{"command": "..."}, ...]}          // 包一层
    {"tasks": [{"prompt": "..."}, ...]}           // 别人家的字段名
    ```

    ## 为什么允许字段别名

    人类 2026-11-05：**"可以从网络上爬 benchmark"**。爬来的东西字段名
    不会等你——`prompt` / `input` / `question` 到处都有。要求先改名
    等于让每个 benchmark 都先写一个适配脚本，那比在这里认几个别名的
    代价大得多。

    ## 但**不猜语义**

    只认"这条的动作文本是什么"和"间隔多少"。不把 `expected` /
    `answer` 拿来当期望结果——**评估口径是另一件事**，混进来会让
    "回测"和"判分"变成同一个动作（`Conclusion` 明确拒绝下选择结论）。
    """
    if isinstance(payload, list):
        cases = payload
    elif isinstance(payload, Mapping):
        for key in ("cases", "tasks", "rows", "items"):
            value = payload.get(key)
            if isinstance(value, list):
                cases = value
                break
        else:
            raise FitError(
                "benchmark 里找不到用例数组：认 cases / tasks / rows / items 之一。"
            )
    else:
        raise FitError(f"benchmark 必须是数组或对象，收到 {type(payload).__name__}。")

    rows: list[dict[str, Any]] = []
    for index, case in enumerate(cases):
        if not isinstance(case, Mapping):
            raise FitError(f"第 {index + 1} 个用例不是对象。")
        text = None
        for key in ("command", "prompt", "input", "question", "text"):
            value = case.get(key)
            if isinstance(value, str) and value.strip():
                text = value
                break
        if text is None:
            raise FitError(
                f"第 {index + 1} 个用例找不到指令文本：认 command / prompt / input / "
                "question / text 之一。"
            )
        row: dict[str, Any] = {"command": text}
        for key in ("at", "delta_ms", "tick", "subject"):
            if case.get(key) is not None:
                row[key] = case[key]
        rows.append(row)
    return from_rows(rows, axis=axis, ticks=ticks)


def from_script(
    commands: Sequence[str],
    *,
    gap_ms: float = 0.0,
    subject: str | None = None,
    axis: Axis = Axis.TICK,
    ticks: int | None = 1,
) -> Emitter:
    """代码里直接写一个场景：**一串指令 + 固定间隔**。测试与演示用。

    `gap_ms` 是**相邻两条之间的间隔**（第一条相对起点 0 恒为 0）。
    固定间隔会抹掉真实 trace 的压力起伏——所以要模拟压力，用
    `from_rows` 给逐条 `delta_ms`，不要用这个。
    """
    rows = [
        {
            "command": command,
            "delta_ms": 0.0 if index == 0 else gap_ms,
            "subject": subject,
        }
        for index, command in enumerate(commands)
    ]
    return from_rows(rows, axis=axis, ticks=ticks)


def load(path: str | Path) -> Any:
    """读一份 JSON 或 JSONL。**按内容判，不看扩展名。**

    `.jsonl` 经常被存成 `.json`，反之亦然。按内容判比按扩展名判可靠：
    整个文件能解析成一个对象/数组就是 JSON，否则按行解析。
    """
    text = Path(path).read_text(encoding="utf-8")
    stripped = text.strip()
    if not stripped:
        raise FitError(f"{path} 是空的。")
    try:
        return json.loads(stripped)
    except json.JSONDecodeError:
        rows = []
        for number, line in enumerate(text.splitlines(), start=1):
            if not line.strip():
                continue
            try:
                rows.append(json.loads(line))
            except json.JSONDecodeError as exc:
                raise FitError(f"{path} 第 {number} 行不是 JSON：{exc}") from exc
        if not rows:
            raise FitError(f"{path} 里没有任何 JSON 行。")
        return rows
