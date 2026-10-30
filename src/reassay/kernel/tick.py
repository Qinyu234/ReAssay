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
    """一次心跳（两次一组）的投影。"""

    index: int
    phase: Phase
    snapshot: str
    read_seq: int
    started_at: float
    landed_at: float | None = None
    instructions: tuple[InstructionNote, ...] = ()

    @property
    def open(self) -> bool:
        return self.phase is Phase.LIFTOFF

    def to_json(self) -> dict[str, object]:
        return {
            "tick": self.index,
            "phase": self.phase.value,
            "snapshot": self.snapshot,
            "read_seq": self.read_seq,
            "started_at": self.started_at,
            "landed_at": self.landed_at,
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

    # ------------------------------------------------------------- 写

    def liftoff(self, *, snapshot: str, now: float) -> Tick:
        """起跳：拍号 +1，定快照与读点。**这一拍的基线从此不再变。**"""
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
            )
            self._append(
                {
                    "kind": "beat",
                    "tick": tick.index,
                    "phase": Phase.LIFTOFF.value,
                    "snapshot": tick.snapshot,
                    "read_seq": tick.read_seq,
                    "at": now,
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
            )
            self._append(
                {
                    "kind": "beat",
                    "tick": landed.index,
                    "phase": Phase.LANDED.value,
                    "snapshot": landed.snapshot,
                    "read_seq": landed.read_seq,
                    "at": now,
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
        )
