"""中央处理：**收到"有转变"就跳一拍——但先看它是不是真的有转变**。

> 用户 2026-11-01 续：**"watchdog 不需要太复杂，只要中央的处理去发监听信号检测到
> 转变，不论是指针还是读写锁变化。"**
>
> 再续：**"去重，或者空回应参数化也要做一下，因为空状态会导致极端堆积。"**
> 追问后定了两条：**空拍不进日志**（内核自己判断，没活就不开拍）、
> **"只要外部事件没有变化就不要写"**。

## 三件事，一个形状：**先判，后写**

| 收到的信号 | 判什么 | 结果 |
|---|---|---|
| 与上一次**完全相同**（`trigger` 与观察到的世界都没变） | 外部事件没变 | **不写**（`Repeated`） |
| 变了，但**没活可干** | 这一拍没有要处理的东西 | **不写**（`Idle`） |
| 变了，也有活 | —— | 起跳（+1）→ 处理 → 落地（+1） |

**两条都为同一个理由**：`ticks.jsonl` 只追加、不重写。空拍与重复拍会把它**滋大**，
而它们不携带任何信息——前者说"我没事干"，后者说"和上一条一样"。

**"没有变化"是看世界，不是看字符串。** 一个只比较 `trigger` 字符串的实现会被
"`docs/a.md` 改了、又改回原样"骗过去：两次的 `trigger` 一模一样，但中间内容变过。
所以判据是**观察到的世界**（当前快照 + 读写版本），由调用方给（`observe`），
不给就退回"比 `trigger` 与拍序"。

## 空拍为什么可以丢

用户先定过"一拍一次变更，不合并、不跳过"。空拍**不是**变更：它是"信号来了，但
这一拍里没有任何东西需要处理"。丢掉它不违反那条规矩——那条说的是**别把两次真实
变更并成一拍**，而空拍连"一次变更"都不是。

反过来，**有活的信号一条都不能丢**：`raise_()` 在面对活时永远起拍，不做节流。

## 判在起跳之前，不是之后

两条判断都在 `liftoff` **之前**：先看，再决定要不要动日志。放后面的话，
`ticks.jsonl` 里已经多写了一行，再去"撤销"它——那本日志只追加、不删行，撤销只能
是再写一行���明"上一条作废"，堆得更多。

详见 [research/beat-mechanism.md](../docs/research/beat-mechanism.md)。
"""

from __future__ import annotations

import time
from collections.abc import Callable
from typing import TYPE_CHECKING, cast
from dataclasses import dataclass
from enum import Enum

from .tick import Tick, TickError, TickLog

if TYPE_CHECKING:
    from .engine import Engine

__all__ = [
    "PulseBusy",
    "SignalOutcome",
    "Observation",
    "Pulse",
    "Signal",
]


class PulseBusy(TickError):
    """上一次信号还没处理完，又来了一次。

    **这是显式错误，不是合并。** 悄悄合并会让"变了两次"变成一次；
    悄悄排队会让"变了两次"变成三次。两种都不对，所以拒绝。
    """


class SignalOutcome(str, Enum):
    """一次信号的结果。**`REPEATED` / `IDLE` 都没有写日志。**"""

    RAISED = "raised"
    """真的开了一拍。"""
    REPEATED = "repeated"
    """与上一次相同——**外部事件没变，不写**。"""
    IDLE = "idle"
    """变了，但没活可干——**空拍不进日志**。"""


@dataclass(frozen=True, slots=True)
class Observation:
    """**判"有没有变化"用的观察**。由调用方给——内核不猜工作区外面发生了什么。

    - `digest`：外部事件本身的指纹。**给了才去重**：两个信号指纹相同 = 外部事件
      没变 = 不写（用户："只要外部事件没有变化就不要写"）。
      监听器能把"写了两次一样的字节"分开时给它；**给不出就 `None`，
      这时不去重**——宁可多跳一拍，也不吞掉一次真变更；
    - `work`：这一拍**有没有活**。`False` 是"我知道没事干"（空拍不进日志），
      `None` 是"不知道"——不知道就按有事处理。
    """

    digest: str | None = None
    work: bool | None = None


@dataclass(frozen=True, slots=True)
class Pulse:
    """一次被接住的转变。**它不描述"变了什么"，只记"有过一次"。**"""

    outcome: SignalOutcome
    trigger: str | None = None
    """留给审计的来源说明（例如 `"docs/a.md"`）。**不参与任何判定。**"""
    tick: Tick | None = None
    """开了一拍才有；`REPEATED` / `IDLE` 时是 `None`（什么都没写）。"""
    reason: str = ""
    """没写日志时的说明。**"为什么没写"本身不该只活在返回值里**——调用方要能记。"""


class Signal:
    """一个中央处理：**收到信号，判一下，再决定要不要跳**。

    ```python
    signal = gateway.pulse()
    outcome = signal.raise_(trigger="docs/a.md")   # 变了 & 有活 → 起跳；否则不写
    if outcome.tick is not None:
        ...                                        # 处理这一拍
        signal.settle()                            # 第二个 +1
    ```

    这不是"另一套 tick 逻辑"：`raise_` / `settle` 就是 `liftoff` / `land`。
    多出来的只有**起跳之前的两道判断**。
    """

    def __init__(
        self,
        *,
        ticks: TickLog,
        snapshot: Callable[[], str],
        clock: Callable[[], float] | None = None,
        trigger_of: Callable[[], str | None] | None = None,
    ) -> None:
        self._ticks = ticks
        self._snapshot = snapshot
        # **时钟与内核是同一个**：否则"拍的时间"和"执行的时间"来自两张表。
        self._clock = clock if clock is not None else time.time
        # 上一次**被接住**的信号。只用来判重复；不是状态表。
        self._last: tuple[str | None, str | None] | None = None
        # **这一拍是被谁开起来的**，由变化源提供（`changes.ChangeSource.take_trigger`）。
        #
        # 为什么要这一个入口、而不是让 `raise_(trigger=...)` 的调用方自己填：
        # `Engine._one()` 调 `raise_()` 时**手上没有 trigger**——它只拿到 `observe()`
        # 与 `work()` 的返回值（都是 `Observation`）。而"这一拍由哪个外部事件开起来"
        # 必须进 `ticks.jsonl`（01 §6.1 的归因）。给它一个取值函数，就不用改
        # `Engine` / `Signal` 的签名。**没有它就是手动起跳（`None`）。**
        self._trigger_of = trigger_of

    @property
    def ticks(self) -> TickLog:
        return self._ticks

    @property
    def busy(self) -> bool:
        """有没有一次转变还在处理中。"""
        return self._ticks.open_tick() is not None

    def raise_(
        self,
        *,
        trigger: str | None = None,
        observation: Observation | None = None,
    ) -> Pulse:
        """**接到一次"变了"的信号**：判一下，然后（也许）起跳。

        - 处理还没结束时再来：`PulseBusy`（**不排队、不合并**）；
        - 与上一次完全相同：`REPEATED`，**不写**；
        - 变了但没活：`IDLE`，**不写**；
        - 否则：起跳，`RAISED`。
        """
        if self.busy:
            raise PulseBusy(
                "上一次转变还在处理（beats 未凑满两次）；"
                "处理完再发下一次信号，不要在这里排队或合并。"
            )

        # **判一：外部事件没变就不写。**
        #
        # 比的是**调用方这一次带来的观察**，不是这里现取的。现取没有意义：
        # 判重发生在**起跳之前**，而处理这一拍（真的写文件）在那之后——现取的
        # 指纹永远是上一次处理完的样子，同一路径连发两次就会被判成重复、
        # **把真变更吞掉**。这个 bug 真发生过（探针跑出来的）。
        #
        # 比不出来就不要装作比得出来：调用方没给 `digest` 时**不去重**
        # （宁可多跳，也不吞真变更）。这是契约，写在 `Observation` 上。
        seen = observation or Observation()
        # **调用方没给 trigger 就问变化源要一个**：`Engine` 手上没有它。
        # 给了就不覆盖——显式调用（`POST /v1/ticks/liftoff`、测试）始终优先。
        if trigger is None and self._trigger_of is not None:
            trigger = self._trigger_of()
        mark: tuple[str | None, str | None] | None = (
            (trigger, seen.digest) if seen.digest is not None else None
        )

        if mark is not None and mark == self._last:
            return Pulse(
                outcome=SignalOutcome.REPEATED,
                trigger=trigger,
                reason="与上一次相同：外部事件没有变化",
            )

        # **判二：没活就不开拍。**
        if seen.work is False:
            self._last = mark
            return Pulse(
                outcome=SignalOutcome.IDLE,
                trigger=trigger,
                reason="变了，但这一拍没有要处理的东西",
            )

        tick = self._ticks.liftoff(
            snapshot=self._snapshot(),
            now=self._clock(),
            trigger=trigger,
        )
        self._last = mark
        return Pulse(outcome=SignalOutcome.RAISED, trigger=trigger, tick=tick)

    def settle(self) -> Tick:
        """**处理完毕**：落地，记第二个 +1。"凑满两次一组"。"""
        return self._ticks.land(read_seq=None, now=self._clock())

    # ------------------------------------------------------------- 接上常驻循环

    def engine(
        self,
        *,
        watch: Callable[[], bool],
        work: Callable[[], Observation | None] | None = None,
        observe: Callable[[], Observation | None] | None = None,
        trigger_of: Callable[[], str | None] | None = None,
    ) -> "Engine":
        """把中央处理包成**常驻循环**（用户："应用启动就 loop，直到被杀掉"）。

        `watch` **必须给**：它是"有没有人告诉我变了"。给一个永远返回 `True` 的
        函数等于忙等——探针实测 0.2 秒就堆出 67 拍。所以它没有默认值。

        `observe` 可选：**起跳之前**跑一次，返回值作为这一次信号的 `Observation`
        （见 `Engine._one` 的顺序）。`changes.ChangeSource.observe` 靠它登记 trigger。

        `trigger_of` 可选：`raise_` 在起跳前问一次"这一拍是被谁开起来的"。
        不通过 `raise_(trigger=...)` 传，是因为 `Engine._one()` 调 `raise_` 时手上
        没有 trigger——它只有 `observe` / `work` 的返回值（都是 `Observation`）。
        """
        if trigger_of is not None:
            self._trigger_of = trigger_of
        return _engine_class()(
            signal=self,
            watch=watch,
            work=work if work is not None else (lambda: None),
            observe=cast(Callable[[], Observation] | None, observe),
        )


def _engine_class() -> type[Engine]:
    """**运行时才导入** `Engine`。

    两个模块互相引用（`Signal.engine()` 要造 `Engine`，`Engine` 要 `Signal`）。
    把 `Engine` 只放进 `TYPE_CHECKING` 解决了类型，**运行时会 `NameError`**——
    这条踩过，测试直接抓到。所以这里在调用时真的导入一次（模块已被缓存，第二次
    只是查表）。
    """
    from .engine import Engine  # noqa: PLC0415 — 打破 import 环

    return Engine
