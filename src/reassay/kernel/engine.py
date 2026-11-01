"""常驻循环：**应用一启动就进 loop，直到被杀掉**（用户 2026-11-01）。

> **"在这个程序，或者说这个应用启动时，engine 会进行启动和不断的 loop，
> 直到这个被杀掉。"**

这条补上了 01 §6.1 自 2026-10-30 起悬着的那一格：**谁起跳 / 谁落地**。
答案是**应用自己**——engine 随应用启动，循环到进程被杀。

## 一轮循环

| 步 | 做什么 | 写日志吗 |
|---|---|---|
| 1 | 问 `watch()`：**有没有人说变了** | 不 |
| 2 | 没有 → 回到 1（空转） | **不** |
| 3 | 有 → `Signal.raise_()`：**第一个 +1** | 是（若真有变化） |
| 4 | `work()`：处理这一拍 | 由 `work` 决定 |
| 5 | `Signal.settle()`：**第二个 +1** | 是（同一拍落地） |
| 6 | 回到 1 | —— |

**空转不写日志**，这是上一轮"极端堆积"那条的落点：每绕一圈写一行的话，一个空闲
应用一晚上能写百万行，每行说的都是"没事"。

## 谁处理这一拍

本模块**只发拍、不执行指令**。`work` 是调用方给的：由它决定这一拍里做什么
（用户原话："**选择处理新增事件**"）。engine 不需要知道 `read` / `write` 是什么。

## 为什么 `watch()` 是阻塞的

参照 **Pi `durable` 的 `onWake`**（可被驱逐的宿主自己休眠，被告诉何时醒来）：
宿主不轮询，`watch()` 阻塞到"有变化"再返回。**不忙等**——那会在核外烧掉一个核，
而它等的本来就是 I/O 或别的线程的信号。

与那个参照的**不同**：Pi 让宿主**休眠**（`onWake` 告诉它 `at`），我们把"什么时候
再看"交给 `watch()` 的实现——可能是一个 `Event`、一个信号量、一个 socket。
engine 不替它决定休眠策略。

### `watch()` 是"取一个"，不是"看一眼"

**它每返回一次 `True`，就消费掉了一次变化。** 写错了会怎样，探针实测过：

```python
changed = threading.Event()
watch = lambda: changed.wait(timeout=0.02)
changed.set()      # 一次变化
# → Event 一直亮着，之后每一圈都 True → 0.2 秒 52 拍、115 行日志
```

引擎**不替你 `clear()`**：它看不见你的同步原语，替你清理等于猜。所以 `watch()` 的
实现要**取走**一次变化（`Event.wait()` 之后自己 `clear()`，或者用 `Queue.get()`、
信号量 `acquire()`），而不是"看一眼有没有变化"。

这是**契约**，不是建议：返回 `True` 而不消费，等于空转把日志滋满——正是
"极端堆积"那条要挡的东西。

## 怎么停下

`stop()` 让下一轮检查之后退出。**不吞 `KeyboardInterrupt`**——用户要杀它的时候，
它得死。
"""

from __future__ import annotations

import threading
from collections.abc import Callable
from dataclasses import dataclass, field

from .pulse import Observation, Pulse, PulseBusy, Signal, SignalOutcome

__all__ = ["Engine", "EngineStats"]


@dataclass
class EngineStats:
    """跑了多久、跳了多少拍、空转了几轮。**给运维看，不进日志。**"""

    loops: int = 0
    """绕了几圈（含空转）。"""
    idle: int = 0
    """`watch()` 说"没变化"的圈数——**这些圈一行日志都没写**。"""
    raised: int = 0
    """真的开了一拍。"""
    repeated: int = 0
    """信号来了，但外部事件没变（`digest` 相同）。"""
    skipped: int = 0
    """变了但没活（`work=False`）。"""
    failed: int = 0
    """`work()` 抛了异常。**那一拍照样落地**——否则下一次 `raise_` 撞上 `PulseBusy`，
    一拍失败会把整个循环卡死。"""
    busy: int = 0
    """`raise_` 撞上 `PulseBusy`（还有半拍没落地）。**不是正常路径**，出现就说明
    别处有人也在推拍。"""

    def to_json(self) -> dict[str, int]:
        return {
            "loops": self.loops,
            "idle": self.idle,
            "raised": self.raised,
            "repeated": self.repeated,
            "skipped": self.skipped,
            "failed": self.failed,
            "busy": self.busy,
        }


@dataclass
class Engine:
    """**应用启动就进 loop，直到被杀掉。**

    ```python
    engine = Engine(
        signal=gateway.pulse(),
        watch=watcher.changed,    # 阻塞到"有变化"，返回 True
        work=handle_one_change,   # 这一拍做什么；返回 Observation 或 None
        observe=lambda: ...,      # 可选：这一次变化的指纹 / 有没有活
    )
    engine.run()                  # 阻塞
    ```

    **它不碰盘、不碰指令**：拍由 `Signal` 开，活由 `work` 干。engine 只是那个
    "永远在转"的东西。
    """

    signal: Signal
    watch: Callable[[], bool]
    work: Callable[[], Observation | None]
    observe: Callable[[], Observation] | None = None
    """这一次变化的观察（`digest` / `work`）。**在 `watch()` 返回之后、起跳之前取。**
    为空就表示"不知道"——`Signal` 据此不去重、不判空。"""
    stats: EngineStats = field(default_factory=EngineStats)
    _stop: threading.Event = field(default_factory=threading.Event, repr=False)

    # ------------------------------------------------------------- 控制

    def stop(self) -> None:
        """让下一轮之后退出。"""
        self._stop.set()

    @property
    def stopped(self) -> bool:
        return self._stop.is_set()

    # ------------------------------------------------------------- 主循环

    def run(self, *, max_loops: int | None = None) -> EngineStats:
        """一直转，直到 `stop()`。**返回这一段的统计。**

        `max_loops` 只给测试与"跑 N 轮就退"的场景；不给就是无限。
        """
        while not self.stopped:
            self.stats.loops += 1
            if self._should_work():
                self._one()
            if max_loops is not None and self.stats.loops >= max_loops:
                break
        return self.stats

    def _should_work(self) -> bool:
        """`watch()` 说有没有变化。**说没有就是空转，一行不写。**"""
        if self.watch():
            return True
        self.stats.idle += 1
        return False

    def _one(self) -> bool:
        """一次变化：起跳 → 干活 → 落地。**干活抛了也要落地。**

        **顺序是有讲究的：先 `raise_`，后 `work()`。** 起跳要在动手之前定基线
        （01 §6.1："快照在动手之前定"），所以不能为了"先把这一拍的 trigger 拿到手"
        就颠倒这两步。

        代价是：`work()` 里领到的那条变化的 `trigger`，起跳那一刻还不存在。
        所以**取 trigger 的钩子只问"现在手上有什么"**——`Signal` 在起跳前问一次，
        问不到就是 `None`；变化源把它留在 `_current` 里，等这一拍结束时由
        `observe()` 补发一次（见 `changes.ChangeSource.observe`）。
        """
        observation = self.observe() if self.observe is not None else None
        try:
            pulse: Pulse = self.signal.raise_(observation=observation)
        except PulseBusy:
            # 还有半拍没落地——**不是本 engine 的正常路径**（它每轮都落地）。
            self.stats.busy += 1
            return False

        if pulse.outcome is SignalOutcome.REPEATED:
            self.stats.repeated += 1
            return False
        if pulse.outcome is SignalOutcome.IDLE:
            self.stats.skipped += 1
            return False

        self.stats.raised += 1
        try:
            # **`work()` 返回的观察这一轮不拿来重判**：起跳已经发生，日志已经写了一行。
            # 它能做的只有补发 trigger（见 `changes.ChangeSource.observe`）。
            self.work()
        except Exception:
            self.stats.failed += 1
            raise
        finally:
            # **无论如何都要落地。** 半拍留在那里，下一次 `raise_` 就是 `PulseBusy`,
            # 一拍失败会把整个循环卡死。落地不是"成功了才做"的动作。
            self.signal.settle()
        return True
