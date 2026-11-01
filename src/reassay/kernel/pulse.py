"""中央处理：**把"有转变"变成一个节拍**（用户 2026-11-01 续）。

> **"watchdog 不需要太复杂，只要中央的处理去发监听信号检测到转变，不论是指针还是
> 读写锁变化。"**

## 这一层只做三件事

| 步骤 | 调用 | 内核里的 +1 |
|---|---|---|
| 1. 收到一次"变了"的信号 | `pulse.raise_()` | — |
| 2. 起跳 | `TickLog.liftoff(trigger=…)` | **第一个 +1**（`beat` 1） |
| 3. 处理完，落地 | `TickLog.land()` | **第二个 +1**（`beat` 2） |

**它不判断"变的是什么"。** 用户说"不论是指针还是读写锁变化"：读锁→写锁、
写锁→读锁、指针挪动——**在监听器眼里没有区别**，都是同一件事："有转变，跳一拍"。
所以这里**没有状态表、没有去抖窗口、没有来源枚举**。多跳一拍不要紧：那一拍里没有
指令要处理，落地就结束了，代价是空的；**少跳一拍是丢事实**，补不回来。

## 为什么不是"每个文件一个 watchdog"

中央处理 = 一个对象统管。`watchdog` 那种"为每个路径建一个观察者"的做法，把"有多少
个监听器"变成了随工作区规模增长的变量；而用户要的是**一个**地方收信号。所以这里的
`raise_()` 是一个**方法**，不是一个要注册的**观察者**——谁有信号就调它。

## 信号不排队

`raise_()` 在一次处理还没结束时被调到，**不会**排队等下一拍：那会让"变了两次"变成
"变了三次"（一次排队 + 一次合并），或者悄悄丢掉一次。这里的规矩与 01 §6.2 的
"一拍一次变更，不合并、不跳过"一致：**调用方自己负责在落地之后再发下一次信号**；
提前发就是 `PulseBusy`——一个显式的错，不是静默合并。

> 这不是"监听器要做复杂了"。它只要求调用方**按顺序发**，而这本来就是"处理完成
> 进入下一轮监听"（用户原话）的意思。

## 内核之外的

信号的**来源**不在这里：文件系统事件由 `monitor.py`（ReadDirectoryChangesW / USN）
产出，锁状态由调用方自己感知。这一层只认"有一个转变发生了"。

详见 [research/beat-mechanism.md](../docs/research/beat-mechanism.md)。
"""

from __future__ import annotations

import time
from collections.abc import Callable
from dataclasses import dataclass

from .tick import Tick, TickError, TickLog

__all__ = ["PulseBusy", "Pulse", "Signal"]


class PulseBusy(TickError):
    """上一次信号还没处理完，又来了一次。

    **这是显式错误，不是合并。** 悄悄合并会让"变了两次"变成一次；
    悄悄排队会让"变了两次"变成三次。两种都不对，所以拒绝。
    """


@dataclass(frozen=True, slots=True)
class Pulse:
    """一次被接住的转变。**它不描述"变了什么"，只记"有过一次"。**"""

    trigger: str | None
    """留给审计的来源说明（例如 `"docs/a.md"`）。**不参与任何判定。**"""
    tick: Tick
    """起跳之后的那一拍（`beat == 1`）。"""


class Signal:
    """一个中央处理：**收到信号就跳一拍**。

    ```python
    signal = gateway.pulse()                     # 中央处理
    signal.raise_(trigger="docs/a.md")           # 第一个 +1
    ...                                          # 处理这一拍
    signal.settle()                              # 第二个 +1
    ```

    这不是"另一套 tick 逻辑"：它只是把 `TickLog.liftoff` / `land` 的两步包成一个
    **一个入口收信号**的形状。拍号、拍序、落地语义仍然只有 `TickLog` 一处定义。
    """

    def __init__(
        self,
        *,
        ticks: TickLog,
        snapshot: Callable[[], str],
        clock: Callable[[], float] | None = None,
    ) -> None:
        self._ticks = ticks
        self._snapshot = snapshot
        # **时钟与内核是同一个**：否则"拍的时间"和"执行的时间"来自两张表。
        self._clock = clock if clock is not None else time.time

    @property
    def ticks(self) -> TickLog:
        return self._ticks

    @property
    def busy(self) -> bool:
        """有没有一次转变还在处理中。"""
        return self._ticks.open_tick() is not None

    def raise_(self, *, trigger: str | None = None) -> Pulse:
        """**接到一次"变了"的信号**：起跳，记第一个 +1。

        在处理还没结束时再调，抛 `PulseBusy`——**不排队、不合并**（见模块文档）。
        """
        if self.busy:
            raise PulseBusy(
                "上一次转变还在处理（beats 未凑满两次）；"
                "处理完再发下一次信号，不要在这里排队或合并。"
            )
        tick = self._ticks.liftoff(
            snapshot=self._snapshot(),
            now=self._clock(),
            trigger=trigger,
        )
        return Pulse(trigger=trigger, tick=tick)

    def settle(self) -> Tick:
        """**处理完毕**：落地，记第二个 +1。"凑满两次一组"。"""
        return self._ticks.land(read_seq=None, now=self._clock())


