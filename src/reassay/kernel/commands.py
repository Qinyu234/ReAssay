"""**两张表：forward（做了什么）与 reverse（怎么撤回去）。**

用户 2026-11-03：

> 「是记录 forward 和 reverse 两张表。」
> 「inverse 不允许缺失，多指令选择一个容器包起来，no_change 会在前面都处理掉。
>  因此 inverse 的任何缺失都是错误而非特性。」

所以这里有一条**硬约束**：reverse 表的每一行**都有**逆指令。

- **没有逆指令的改动不进这两张表**：`no_change`（正指令没改世界）在上游就被
  处理掉——两张表只装"真的改变了世界"的动作；
- **写不成一条命令就换容器**：一段正文若同时含 `"` 与 `'`，引号串装不下它，
  改用内容地址容器 `write_blob <path> <blob>`（`tools/fixed/write_blob.py`），
  blob id 是十六进制，永远装得下；
- **真的构造不出来就是错误**：不是记一条 `reason=null` 了事。`Kernel.submit`
  会带着"世界已改变、逆元缺失"失败（与快照持久化失败同一形状），而不是留下
  一条撤不掉的记录。

```text
forward.jsonl   action_id · 指令文本 · 能力 · 目标 · 变更前快照 · 变更后快照
reverse.jsonl   action_id · **逆指令文本**（必有）· 变更前快照 · 变更后快照
```

两张表用同一个 `action_id` 对齐（就是动作台账里的那个 id）。回滚 = **把 reverse
表按写反过来的顺序读一遍，逐条重新提交**——不需要 diff、不需要快照链。

## 为什么是两张表而不是一列

一张表里加一列"逆指令"看起来更省，但它把两件不同寿命的东西绑在一起：

- **forward 是事实**：发生过就永远在，谁改了什么、依据哪个快照；
- **reverse 是构造产物**：它由工具在**执行那一刻**算出来（`Tool.inverse`）。

分两张表之后，"发生了什么"与"怎么撤"各自可数、可单独审计。

## 和快照的关系

快照**保留**，但**不是每一步都必须存**（用户 2026-11-03：「snapshot 功能保留，
但不是每一步必须储存」）。这两张表是主路径；快照是可选的加速器/检查点。
"""

from __future__ import annotations

import json
from dataclasses import dataclass
from pathlib import Path

__all__ = [
    "Forward",
    "Reverse",
    "CommandLog",
    "JSONLCommandLog",
]


@dataclass(frozen=True, slots=True)
class Forward:
    """forward 表的一行：**发生了什么**。"""

    action_id: str
    snapshot_before: str
    snapshot_after: str
    capability: str
    target: str
    subject: str
    command: str | None
    at: float
    tick: int | None = None

    def to_json(self) -> dict[str, object]:
        return {
            "action_id": self.action_id,
            "snapshot_before": self.snapshot_before,
            "snapshot_after": self.snapshot_after,
            "capability": self.capability,
            "target": self.target,
            "subject": self.subject,
            "command": self.command,
            "at": self.at,
            "tick": self.tick,
        }

    @classmethod
    def from_json(cls, data: dict[str, object]) -> Forward:
        return cls(
            action_id=str(data["action_id"]),
            snapshot_before=str(data["snapshot_before"]),
            snapshot_after=str(data["snapshot_after"]),
            capability=str(data["capability"]),
            target=str(data["target"]),
            subject=str(data["subject"]),
            command=None if data.get("command") is None else str(data["command"]),
            at=float(str(data["at"])),
            tick=None if data.get("tick") is None else int(str(data["tick"])),
        )


@dataclass(frozen=True, slots=True)
class Reverse:
    """reverse 表的一行：**怎么撤回去**。`command` 必填，没有"没有"这一档。"""

    action_id: str
    snapshot_before: str
    snapshot_after: str
    at: float
    command: str
    tick: int | None = None

    def __post_init__(self) -> None:
        if not self.command.strip():
            raise ValueError(
                f"动作 {self.action_id!r} 的逆指令是空的。"
                "逆元不允许缺失：写不成一条命令就换容器"
                "（write_blob <path> <blob>），不是留空。"
            )

    def to_json(self) -> dict[str, object]:
        return {
            "action_id": self.action_id,
            "snapshot_before": self.snapshot_before,
            "snapshot_after": self.snapshot_after,
            "at": self.at,
            "command": self.command,
            "tick": self.tick,
        }

    @classmethod
    def from_json(cls, data: dict[str, object]) -> Reverse:
        return cls(
            action_id=str(data["action_id"]),
            snapshot_before=str(data["snapshot_before"]),
            snapshot_after=str(data["snapshot_after"]),
            at=float(str(data["at"])),
            command=str(data["command"]),
            tick=None if data.get("tick") is None else int(str(data["tick"])),
        )


class CommandLog:
    """两张**只增**的表。**没有 update，也没有 delete。**"""

    def __init__(self) -> None:
        self._forward: list[Forward] = []
        self._reverse: list[Reverse] = []
        self._by_action: dict[str, Reverse] = {}

    # ------------------------------------------------------------- 写

    def record(self, forward: Forward, reverse: Reverse) -> None:
        if forward.action_id != reverse.action_id:
            raise ValueError(
                f"两张表的 action_id 必须对齐：forward={forward.action_id!r} "
                f"reverse={reverse.action_id!r}。"
            )
        if forward.action_id in self._by_action:
            raise ValueError(
                f"动作 {forward.action_id!r} 已经记过一对 forward/reverse。"
            )
        self._forward.append(forward)
        self._reverse.append(reverse)
        self._by_action[forward.action_id] = reverse

    # ------------------------------------------------------------- 读

    def forwards(self) -> tuple[Forward, ...]:
        return tuple(self._forward)

    def reverses(self) -> tuple[Reverse, ...]:
        return tuple(self._reverse)

    def forward_of(self, action_id: str) -> Forward | None:
        for row in self._forward:
            if row.action_id == action_id:
                return row
        return None

    def reverse_of(self, action_id: str) -> Reverse | None:
        return self._by_action.get(action_id)

    def undo_plan(self, *, up_to: str | None = None) -> tuple[Reverse, ...]:
        """回滚计划：**按写反过来的顺序**。

        `up_to` = **撤到这一条为止（含）**：它自己以及比它新的动作都要撤，
        更早的不动。`None` = 全撤。
        """
        rows = list(self._reverse)
        if up_to is not None:
            ids = [row.action_id for row in rows]
            if up_to not in ids:
                raise KeyError(up_to)
            rows = rows[ids.index(up_to) :]
        return tuple(reversed(rows))

    def to_json(self) -> dict[str, object]:
        return {
            "forward": [row.to_json() for row in self._forward],
            "reverse": [row.to_json() for row in self._reverse],
        }

    def __len__(self) -> int:
        return len(self._forward)


class JSONLCommandLog(CommandLog):
    """两张表各落一个文件：`forward.jsonl` / `reverse.jsonl`。

    追加即落盘（与事实链同一个规矩：**先有记录，才允许说"发生过"**）。加载时
    两张表各自读回、按 `action_id` 配对；缺一行的记录直接报错——**半对不算**。
    """

    def __init__(self, forward_path: str | Path, reverse_path: str | Path) -> None:
        super().__init__()
        self._forward_path = Path(forward_path)
        self._reverse_path = Path(reverse_path)
        self._load()

    def _load(self) -> None:
        forwards = [Forward.from_json(row) for row in _read_rows(self._forward_path)]
        reverses = [Reverse.from_json(row) for row in _read_rows(self._reverse_path)]
        if len(forwards) != len(reverses):
            raise ValueError(
                "forward 与 reverse 两张表的行数不一致："
                f"{len(forwards)} vs {len(reverses)}。"
            )
        for forward, reverse in zip(forwards, reverses, strict=True):
            # **加载不是记录**：这里以前调 `self.record`，而子类的 `record` 会
            # 往文件追加——于是每重开一次状态目录，两张表就翻一倍。用父类的
            # 内存版落进索引，不碰文件。
            CommandLog.record(self, forward, reverse)

    def record(self, forward: Forward, reverse: Reverse) -> None:
        super().record(forward, reverse)
        _append_row(self._forward_path, forward.to_json())
        _append_row(self._reverse_path, reverse.to_json())


def _read_rows(path: Path) -> list[dict[str, object]]:
    if not path.exists():
        return []
    rows: list[dict[str, object]] = []
    with path.open("r", encoding="utf-8") as handle:
        for line in handle:
            text = line.strip()
            if text:
                rows.append(json.loads(text))
    return rows


def _append_row(path: Path, row: dict[str, object]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("a", encoding="utf-8", newline="\n") as handle:
        handle.write(json.dumps(row, sort_keys=True, ensure_ascii=False) + "\n")
