"""变化源：**engine 到底在等什么**。

用户 2026-11-01 的整条链是：

```text
外部事件到达 → 读写锁切换 / 指针进度落后 → engine 跳一拍 → 处理 → 落地 → 下一轮
```

`engine.py` 只要一个 `watch()` 和一个 `work()`。**缺的从来不是循环，是"变化从哪来"**。
这个模块就是把"从哪来"落成能跑的最小形态：**一次提交 = 一次变化**。

## 为什么不是队列、不是文件、不是 PG

前几轮讨论过三种承载（PG 表 + `SKIP LOCKED` / 复用 `actions` 表 / 进程内队列），
每种的代价都写在 [07 §6-1](../docs/07-design-map.md)。**这一轮选了第四种**：

> **变化就是"有人提交了一条指令"**，承载它的是**这台进程里已经有了的那一个 HTTP 请求**。

理由只有一条：**它不需要任何新存储**。指令文本、`user_id`、`task_id` 本来就是
`POST /v1/commands` 的请求体；`accept()` 结束的时候，这一次外部事件已经**到达并处理完**。
再往中间插一个队列，等于把同一件事存两遍。

这也符合用户对监听器的收窄（01 §6.2）：**"只要中央的处理去发监听信号检测到转变，
不论是指针还是读写锁变化"**——提交**就是**那个"转变"。

## "取一个"是怎么保证的

`engine.py` 的契约是"`watch()` 每返回一次 `True` 就消费掉一次变化"，返回 `True` 却不消费
会把日志滋满（探针实测 0.2 秒 52 拍）。这里用 `queue.Queue.get()`：**取走即消费**，
天然满足，不需要任何额外状态。

## 停得下来

`stop()` 往队列里塞一个**哨兵**。engine 的 `stop()` 也必须叫它——否则 `watch()` 会一直
阻塞在 `get()` 上，`shutdown()` 的 `join(timeout=5)` 白白等 5 秒。这是 07 §6-2 记的
那个"阻塞 `watch` 停不下来"，在这里被显式处理掉。

## 这个源**不**做的事

- **不看文件系统**。有人绕过接口直接改文件，这个源看不见——那是被动监控
  （`monitor.py`，01 §6.2 的旁路），是**另一个问题**，不并进这里。
- **不做去重、不判空**。那是 `pulse.Signal` 的两道判断（`REPEATED` / `IDLE`），
  在起跳之前做；这里只负责"有变化"和"取走"。
- **不猜先后**。队列是 FIFO，一次提交一个变化，不合并、不跳过（01 §6.2）。
"""

from __future__ import annotations

import queue
import threading
from collections.abc import Callable

from .pulse import Observation

__all__ = ["ChangeSource", "Change"]


class Change:
    """一次变化：**谁让它发生的，是哪个请求**。"""

    __slots__ = ("trigger", "observation")

    def __init__(
        self, trigger: str | None = None, observation: Observation | None = None
    ) -> None:
        self.trigger = trigger
        self.observation = observation

    def __repr__(self) -> str:
        return f"Change(trigger={self.trigger!r})"


_SENTINEL = object()
"""停下来的哨兵。**它不是一个变化**：handler 认出来就退出，不跳拍。"""


class ChangeSource:
    """**一个能喂给 `engine.watch()` 的变化源。**

    ```python
    source = ChangeSource()
    engine = Engine(signal=gateway.pulse(), watch=source.watch, work=source.take)
    ...
    source.raise_("POST /v1/commands")   # 有外部事件到达
    source.stop()                        # 让 watch() 返回 False，循环退出
    ```

    `watch()` **阻塞**到有变化为止（或 `stop()`）。所以 engine 的空转计数 `idle` 在正常
    运行中**几乎不涨**——不忙等，也不写日志。
    """

    def __init__(self) -> None:
        self._changes: queue.Queue[Change | object] = queue.Queue()
        # 当前这一条还没被 `take()` 取走的变化。**engine 的 `work` 拿的就是它**：
        # 谁让这一拍发生的，这一拍处理的就是谁。
        self._current: Change | None = None
        self._stopped = threading.Event()
        self._lock = threading.Lock()

    # ------------------------------------------------------------- 喂

    def raise_(self, trigger: str | None = None) -> None:
        """**报一次变化。** 被 `stop()` 之后不再接受——迟到的请求不该再开拍。"""
        if self._stopped.is_set():
            return
        self._changes.put(Change(trigger=trigger))

    # ------------------------------------------------------------- 取

    def watch(self) -> bool:
        """`engine.watch()`：**阻塞取一个**。取到 `True`，被停掉 `False`。

        取到的那一条放进 `_current`，**但不消费**——它还等着 `Signal` 来问 trigger。
        所以这里是"取一个"，语义上又不算"处理掉一个"：真正的消费在 `process()`。
        """
        item = self._changes.get()
        if item is _SENTINEL:
            # 哨兵只退出这一圈，不代表"没有变化"——engine 会看到 `stop()` 已经置位。
            self._changes.put(_SENTINEL)
            return False
        change = item
        assert isinstance(change, Change)  # noqa: S101
        with self._lock:
            self._current = change
        return True

    def observe(self) -> Observation | None:
        """`engine.observe()`：**起跳之前**被调用一次，登记这一拍的 trigger。

        ## 为什么必须是 `observe()` 而不是 `work()`

        `Engine._one()` 的顺序是 **`raise_()` → `work()` → `settle()`**，而 `raise_()`
        要拿 trigger 去写 `ticks.jsonl`。`work()` 在它后面——**用 `work()` 登记
        trigger，起跳那一刻永远读不到**（这一轮真踩过：日志里 `trigger` 全是 `null`）。

        而 `Signal.raise_` 本身**没法读变化**：`watch()` 该取一个，但取完就丢，
        这一拍要处理的那条就没了。所以中间必须有地方存着它——就是这里。

        `observe` 在 `raise_` **之前**跑，于是：

        ```text
        watch() 取到一条 → observe() 登记 trigger → raise_() 读到 trigger → work() 处理
        ```

        它**不消费**：消费留给 `process()`，这样 `REPEATED` / `IDLE` 那条路径
        （起跳没发生）也不会把一条真变化算成处理过了。
        """
        with self._lock:
            change = self._current
        if change is None:
            # 不知道是什么变化——**不去重**（宁可多跳一拍，也不吞真变更）。
            return None
        return change.observation

    def take(self) -> Change | None:
        """`ChangeSource.process` 用它：**把 `watch()` 取走的那一条拿出来**。

        取完就置空——一次变化只被处理一次。没有变化时返回 `None`。
        """
        with self._lock:
            change = self._current
            self._current = None
        return change

    def process(self) -> Observation | None:
        """`engine.work()`：**把这一条变化处理掉**（消费）。

        到这里这一拍已经起跳、日志已经写了一行，所以：**消费**。
        没有变化时返回 `None`（不知道是什么变化，就不去重）。
        """
        change = self.take()
        if change is None:
            return None
        return change.observation

    def take_trigger(self) -> str | None:
        """`Signal` 问：**这一拍是被谁开起来的**。

        由 `Signal.raise_` 在起跳**之前**调用（通过 `_trigger_of`），读到的是 `_current`
        上那一条的 trigger。**它不消费**——消费在 `process()`。
        """
        with self._lock:
            change = self._current
        return None if change is None else change.trigger

    # ------------------------------------------------------------- 停

    def stop(self) -> None:
        """让 `watch()` 返回 `False`、循环退出。**幂等。**"""
        if self._stopped.is_set():
            return
        self._stopped.set()
        self._changes.put(_SENTINEL)

    @property
    def stopped(self) -> bool:
        return self._stopped.is_set()

    def drain(self) -> int:
        """把还没取走的变化扔掉，返回扔了几个。**只给测试与关停用。**"""
        count = 0
        while True:
            try:
                item = self._changes.get_nowait()
            except queue.Empty:
                return count
            if item is _SENTINEL:
                self._changes.put(_SENTINEL)
                return count
            count += 1
