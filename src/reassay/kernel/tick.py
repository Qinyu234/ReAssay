"""心跳（tick）：**两次一组，每次看起跳。**

## 用户 2026-10-30 定的语义

> **"心跳是两次一组，因此每次都看起跳。"**

一次心跳 = **一跳**，由两个半拍组成：

```text
    起跳（liftoff）                     落地（landing）
    ─┬─────────────────────────────────┬─────────────▶ 下一拍
     │ ① 拍号 +1                        │ ④ 收这一拍的结果
     │ ② 定快照（动手之前）              │ ⑤ read_seq 推进（读点）
     │ ③ 定读点（本拍从哪之后开始读）     │
     │ 这一拍里的每一次提交都看 ②         │
```

**"每次都看起跳"** 的意思是：这一拍里所有动作的基线，都是**② 定下的那个快照**，
不是提交时临时取的"当前快照"，也不是上一拍落地后的快照。拍内不改基线。

## 为什么是两次一组

起跳之后、落地之前，世界还在动（别的写入可以在这期间发生）。**如果基线跟着当前快照走，
同一拍里的两条指令就可能看到两个不同的世界**——一拍就不再是一拍，读点也就无法推进。
所以：**起跳定住基线，落地才推进读点**。落地的结果不会反过来变成这一拍的起跳点。

## 存什么

`ticks.jsonl` 一行一跳，两种记录：

| kind | 什么时候写 | 内容 |
|---|---|---|
| `beat` | 起跳与落地各一条 | `tick`、`phase`、`snapshot`、`read_seq`、`at` |
| `instruction` | 拍内每次提交 | `tick`、`execution_id`、`status`、`refusal`、`at` |

重建时按 `tick` 取最后一条 `beat`：`phase=landed` 就是已落地的一跳，
`phase=liftoff` 就是还没落地的那一拍——**崩溃留下的半拍会被如实重建**，
不假装它落地了。

## 与快照的关系

起跳定的快照是这一拍的 **base**：拍内的写以它为基线做 CAS，写成功会产生**新快照**；
`read_seq` 只记录"读到哪了"，与快照 id 无关（原型也是这么做的：起跳定快照、拍末推读点）。
"""

from __future__ import annotations

import json
import os
import threading
from collections.abc import Mapping
from dataclasses import dataclass
from enum import Enum
from pathlib import Path

__all__ = [
    "Phase",
    "InstructionNote",
    "Tick",
    "TickLog",
    "TickError",
    "NoOpenTick",
]


class TickError(ValueError):
    """tick 记录不合法。"""


class NoOpenTick(TickError):
    """还没起跳就落地了。**顺序不能倒。**"""


class Phase(str, Enum):
    LIFTOFF = "liftoff"
    LANDED = "landed"


@dataclass(frozen=True, slots=True)
class InstructionNote:
    """一拍里执行过的一条指令。**只记归因，不记内容。**"""

    tick: int
    execution_id: str
    status: str
    refusal: str
    at: float


@dataclass(frozen=True, slots=True)
class Tick:
    """一次心跳（两次一组）的投影。

    ## 两个 +1（用户 2026-11-01 三次重述）

    > **"大致机制就是，检测到外部事件的读写锁变化时，+1，开启对于该事件的
    > 处理，处理完毕，+1，直到下一个事件变更被检测到。"**

    所以一拍里的计数是**两个**：

    | 什么时候 | 计什么 | 字段 |
    |---|---|---|
    | 检测到变化、**开始**处理这一拍 | +1 | `beat` = 1 |
    | 处理完毕（落地） | +1 | `beat` = 2 |

    `beat` 只到 2 为止，**不是**"第二拍"——拍号是 `index`，两者别混。
    """

    index: int
    phase: Phase
    snapshot: str
    read_seq: int
    started_at: float
    landed_at: float | None = None
    instructions: tuple[InstructionNote, ...] = ()
    trigger: str | None = None
    """**是什么外部变更开了这一拍**（用户："比如 web 的 I/O 文件从写锁变成了开锁，
    那么就跳一次节拍"）。不记内容，只记路径与锁的转变；没有变化（手动起跳）是 `None`。"""

    @property
    def open(self) -> bool:
        return self.phase is Phase.LIFTOFF

    @property
    def beat(self) -> int:
        """本拍走到第几个 +1。**1 = 开始处理，2 = 处理完毕。**"""
        return 1 if self.open else 2

    def to_json(self) -> dict[str, object]:
        return {
            "tick": self.index,
            "phase": self.phase.value,
            "beat": self.beat,
            "snapshot": self.snapshot,
            "read_seq": self.read_seq,
            "started_at": self.started_at,
            "landed_at": self.landed_at,
            "trigger": self.trigger,
            "instructions": [row.execution_id for row in self.instructions],
        }


class TickLog:
    """`ticks.jsonl` 的追加与投影。**只追加，不重写。**"""

    def __init__(self, path: str | Path) -> None:
        self._path = Path(path)
        self._lock = threading.Lock()
        self._ticks: dict[int, Tick] = {}
        self._notes: dict[int, list[InstructionNote]] = {}
        self._open: int | None = None
        self._next = 1
        self._load()

    @property
    def path(self) -> Path:
        return self._path

    # ------------------------------------------------------------- 读

    def ticks(self) -> tuple[Tick, ...]:
        """全部跳，按拍号排序。**未落地的那一拍也在里面。**"""
        return tuple(
            self._with_notes(self._ticks[index]) for index in sorted(self._ticks)
        )

    def latest(self) -> Tick | None:
        if not self._ticks:
            return None
        return self._with_notes(self._ticks[max(self._ticks)])

    def open_tick(self) -> Tick | None:
        if self._open is None:
            return None
        return self._with_notes(self._ticks[self._open])

    def current(self) -> Tick | None:
        """**看起跳**：拿到的是最近一跳（含尚未落地的半拍）。"""
        return self.latest()

    def beat_seq(self) -> int:
        """**当前拍序**：监听器的指针就是它。

        > 用户 2026-11-01：**"维护指针，选择处理新增事件，处理完成进入下一轮监听响应。
        > tick 不断 +1"**

        这是一个**单调序号**，不是别处发明的一套进度表。参照的有三处：

        | 参照 | 抄的是什么 | 证据 |
        |---|---|---|
        | **Pi `durable`** | 存储按 `cursor` 扫描（`scanEntries(query, limit, cursor)`），"一个 cursor 接着它被返回时的那次扫描顺序往下走" | [spec.md](../../../research/pi-docs/pi-mono/packages/durable/docs/spec.md) §2.2 / CHANGELOG #10546（一手） |
        | **Temporal** | 事件历史只有一个序号，工作流重放按它逐条重入 | [durable-execution.md](../../../docs/research/durable-execution.md) §1（一手） |
        | **Cordis** | `emit` / `serial` / `bail` / `waterfall` 四种派发——**消费者状态不属于事件总线**，总线只保证"按注册顺序交付、错误不吞" | [events.ts](../../../research/cordis/packages/core/src/events.ts) `_resolve` / `serial`（一手） |

        **所以这里只有一个数，不是一张状态表。**"已处理器几条"由监听器自己拿 `beat_seq()`
        比对它上次记下的值算出来——那是**消费者**的状态，不该由被消费的日志来维护
        （Cordis 的 `EventsService` 里也没有任何"消费者进度"字段）。最初的实现把它做成了
        `{started, landed, open, pending, beat}` 五个派生字段，是**自己发明机制**：那五个
        数全都由 `self._ticks` 算得出，却要求每个监听器理解它们的相对关系。
        """
        return max(self._ticks) if self._ticks else 0

    # ------------------------------------------------------------- 写

    def liftoff(
        self, *, snapshot: str, now: float, trigger: str | None = None
    ) -> Tick:
        """起跳：**第一个 +1**，开始处理这一拍。

        `trigger` 是**是什么外部变更开了这一拍**（用户："web 的 I/O 文件从写锁
        变成了开锁，那么就跳一次节拍"）。不传就是手动起跳（没有外部变化）。

        它是**归因**，不参与任何判定：起跳定基线靠的是 `snapshot`，与触发事件
        无关——否则"检测到什么都跳一拍"就会变成"检测到什么就改判定"。
        """
        with self._lock:
            if self._open is not None:
                raise TickError("上一拍还没落地，不能起跳。")
            if not snapshot:
                raise TickError("起跳必须指认快照。")
            latest = self.latest()
            read_seq = 0 if latest is None else latest.read_seq
            tick = Tick(
                index=self._next,
                phase=Phase.LIFTOFF,
                snapshot=snapshot,
                read_seq=read_seq,
                started_at=now,
                trigger=trigger,
            )
            self._append(
                {
                    "kind": "beat",
                    "tick": tick.index,
                    "phase": Phase.LIFTOFF.value,
                    "snapshot": tick.snapshot,
                    "read_seq": tick.read_seq,
                    "at": now,
                    "trigger": trigger,
                }
            )
            self._ticks[tick.index] = tick
            self._open = tick.index
            self._next += 1
            return self._with_notes(tick)

    def note(
        self, execution_id: str, *, status: str, refusal: str, now: float
    ) -> None:
        """拍内记一条执行归因。**没有打开的拍就不记。**"""
        with self._lock:
            if self._open is None:
                return
            note = InstructionNote(
                tick=self._open,
                execution_id=execution_id,
                status=status,
                refusal=refusal,
                at=now,
            )
            self._append(
                {
                    "kind": "instruction",
                    "tick": note.tick,
                    "execution_id": note.execution_id,
                    "status": note.status,
                    "refusal": note.refusal,
                    "at": note.at,
                }
            )
            self._notes.setdefault(note.tick, []).append(note)

    def land(self, *, read_seq: int | None, now: float) -> Tick:
        """落地：收结果，**读点从这里才前进**。"""
        with self._lock:
            if self._open is None:
                raise NoOpenTick("没有起跳，不能落地。")
            open_tick = self._ticks[self._open]
            landed = Tick(
                index=open_tick.index,
                phase=Phase.LANDED,
                snapshot=open_tick.snapshot,
                read_seq=open_tick.read_seq if read_seq is None else read_seq,
                started_at=open_tick.started_at,
                landed_at=now,
                # **落地是同一个事件的第二个 +1**，触发归因跟着走——
                # 否则"处理完的那一拍"就说不清是被什么开起来的。
                trigger=open_tick.trigger,
            )
            self._append(
                {
                    "kind": "beat",
                    "tick": landed.index,
                    "phase": Phase.LANDED.value,
                    "snapshot": landed.snapshot,
                    "read_seq": landed.read_seq,
                    "at": now,
                    "trigger": landed.trigger,
                }
            )
            self._ticks[landed.index] = landed
            self._open = None
            return self._with_notes(landed)

    # ------------------------------------------------------------- 内部

    def _with_notes(self, tick: Tick) -> Tick:
        rows = tuple(self._notes.get(tick.index, ()))
        return Tick(
            index=tick.index,
            phase=tick.phase,
            snapshot=tick.snapshot,
            read_seq=tick.read_seq,
            started_at=tick.started_at,
            landed_at=tick.landed_at,
            instructions=rows,
            # **每加一个字段都要记得在这里补一行。** 这个重建函数是手抄的，
            # 漏一个不会报错——`_ticks` 里存的是对的，返回给调用方的却是缺字段的。
            trigger=tick.trigger,
        )

    def _append(self, row: Mapping[str, object]) -> None:
        self._path.parent.mkdir(parents=True, exist_ok=True)
        line = json.dumps(
            row, sort_keys=True, ensure_ascii=False, separators=(",", ":")
        )
        with self._path.open("a", encoding="utf-8") as handle:
            handle.write(line + "\n")
            handle.flush()
            os.fsync(handle.fileno())

    def _load(self) -> None:
        if not self._path.exists() or self._path.stat().st_size == 0:
            return
        seen: dict[int, Tick] = {}
        notes: dict[int, list[InstructionNote]] = {}
        with self._path.open("r", encoding="utf-8") as handle:
            for lineno, raw in enumerate(handle, 1):
                line = raw.strip()
                if not line:
                    continue
                try:
                    data = json.loads(line)
                except json.JSONDecodeError as exc:
                    raise TickError(
                        f"{self._path}:{lineno} 不是合法 JSON：{exc}"
                    ) from exc
                if not isinstance(data, dict):
                    raise TickError(f"{self._path}:{lineno} 不是 JSON 对象。")
                kind = data.get("kind")
                if kind == "beat":
                    self._apply_beat(seen, data, lineno)
                elif kind == "instruction":
                    note = InstructionNote(
                        tick=int(str(data["tick"])),
                        execution_id=str(data["execution_id"]),
                        status=str(data.get("status", "")),
                        refusal=str(data.get("refusal", "")),
                        at=float(str(data["at"])),
                    )
                    notes.setdefault(note.tick, []).append(note)
                else:
                    raise TickError(
                        f"{self._path}:{lineno} 未知记录类型：{kind!r}"
                    )
        self._ticks = seen
        self._notes = notes
        # **崩溃留下的半拍如实重建**：最后一个 beat 是 liftoff 就还是打开的。
        open_index: int | None = None
        if seen:
            newest = max(seen)
            if seen[newest].phase is Phase.LIFTOFF:
                open_index = newest
        self._open = open_index
        self._next = (max(seen) + 1) if seen else 1

    def _apply_beat(
        self, seen: dict[int, Tick], data: Mapping[str, object], lineno: int
    ) -> None:
        index = int(str(data["tick"]))
        phase = Phase(str(data["phase"]))
        snapshot = str(data["snapshot"])
        if not snapshot:
            raise TickError(f"{self._path}:{lineno} 快照为空。")
        read_seq = int(str(data["read_seq"]))
        at = float(str(data["at"]))
        previous = seen.get(index)
        if phase is Phase.LIFTOFF:
            if previous is not None:
                raise TickError(f"{self._path}:{lineno} 第 {index} 拍重复起跳。")
            seen[index] = Tick(
                index=index,
                phase=phase,
                snapshot=snapshot,
                read_seq=read_seq,
                started_at=at,
                trigger=None if data.get("trigger") is None else str(data["trigger"]),
            )
            return
        if previous is None:
            raise TickError(
                f"{self._path}:{lineno} 第 {index} 拍没有起跳就落地。"
            )
        if previous.phase is Phase.LANDED:
            raise TickError(f"{self._path}:{lineno} 第 {index} 拍落地了两次。")
        if previous.snapshot != snapshot:
            raise TickError(
                f"{self._path}:{lineno} 第 {index} 拍落地时换了快照。"
            )
        seen[index] = Tick(
            index=index,
            phase=phase,
            snapshot=previous.snapshot,
            read_seq=read_seq,
            started_at=previous.started_at,
            landed_at=at,
            trigger=previous.trigger,
        )
