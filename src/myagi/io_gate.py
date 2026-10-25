"""I/O 文件面（io_gate）—— **唯一的外部接触点**。

## 用户 2026-10-25

> **"外部只能指令写入 I/O 文件，这边记录历史，然后调用快照也走这个面。
> 权限上人类修改也是同理，不进行任意歧视。"**
> **"I/O 接受的指令类型注册 PI 的这些。user_id 先保留 developer"**
> **"前置逻辑，特别是模型返回内容如何截取"** → 确认：**定位 + 切分 + 截断**

## 这个模块负责三件事

| 事 | 为什么在这里 |
|---|---|
| **收**：读 I/O 文件里的指令 | 它是唯一外部面 |
| **前置**：把上游返回的一大段内容变成多条指令 | 发生在指令进系统**之前** |
| **注册**：接受哪些指令类型 | 用户："指令类型注册" |

**它不判定权限**（那是工作空间/锁的事），
**不区分**谁写的（人类/模型/工具走同一个文件、同一套校验），
**不做时序决策**（那是 metronome 的事）。
"""

from __future__ import annotations

import json
from dataclasses import dataclass, field
from pathlib import Path
from typing import Protocol, runtime_checkable

from .types import (
    Instruction,
    InstructionKind,
    InstructionRegistry,
    InstructionVerb,
    Kind,
    Outcome,
    Slicing,
    digest,
)

__all__ = [
    "IoFile",
    "FakeIoFile",
    "FileIoFile",
    "IoError_",
    "PreprocessError",
    "slice_text",
    "parse_instructions",
    "default_registry",
]


class IoError_(Exception):
    """I/O 面出错。**显式抛出，不静默**。"""


class PreprocessError(Exception):
    """前置逻辑失败：内容截不出来 / 切不开 / 超限。"""


def default_registry() -> InstructionRegistry:
    """内置动词的注册表。"""
    return InstructionRegistry()


@runtime_checkable
class IoFile(Protocol):
    """I/O 文件的契约。**外部世界只能碰这个。**"""

    def read_instructions(self, after_seq: int) -> list[Instruction]: ...

    def append_outcome(self, outcome: Outcome) -> None: ...

    def fingerprint(self) -> str: ...


# --------------------------------------------------------------------------
# 前置：截取 / 切分 / 截断
# --------------------------------------------------------------------------


def slice_text(raw: str, slicing: Slicing) -> list[str]:
    """**把上游返回的一大段内容切成若干块。**

    用户 2026-10-25 确认：**定位 + 切分 + 截断，三件事都要。**

    顺序很重要：

    1. **定位**：``locate`` 非空时，只取它包起来的部分。
       这是"返回里前面有解释性文字"的情形。
    2. **切分**：``split`` 非空时，按它切多条。
    3. **截断**：单块超 ``max_bytes`` → **拒绝，不是静默截断**。

    ## 为什么超限要拒绝

    静默截断会让"模型说了一半的指令"被当成完整指令执行。
    那比报错危险得多——**报错至少能看到**。

    ## 为什么定位不到要报错而不是当空

    "没找到指令区域"和"指令区域是空的"是两件事。
    混在一起的话，模型返回格式错乱会被当成"这轮没有指令"。
    """
    text = raw
    if slicing.locate:
        text = _extract_region(raw, slicing.locate)
    chunks = _split(text, slicing.split)
    for chunk in chunks:
        size = len(chunk.encode("utf-8"))
        if size > slicing.max_bytes:
            raise PreprocessError(
                f"单条指令 {size} 字节，超过上限 {slicing.max_bytes}。"
                "拒绝执行——静默截断会把半条指令当成完整的。"
            )
    return chunks


def _extract_region(raw: str, marker: str) -> str:
    """取出第一个成对的 ``marker`` 之间的内容。"""
    parts = raw.split(marker)
    if len(parts) < 3:
        raise PreprocessError(
            f"找不到成对的标记 {marker!r}——"
            "返回里没有指令区域。不把'找不到'当成'没有指令'。"
        )
    return parts[1]


def _split(text: str, sep: str) -> list[str]:
    """按分隔符切，**每块去掉首尾空白**，丢掉空块。

    即使 ``sep=""``（"只有一条"）也要 strip——
    否则标记之间的换行会留在内容里，变成内容的一部分。
    """
    if not sep:
        stripped = text.strip()
        return [stripped] if stripped else []
    return [c.strip() for c in text.split(sep) if c.strip()]


def parse_instructions(
    chunks: list[str],
    *,
    start_seq: int,
    registry: InstructionRegistry,
    origin: Kind,
    seen_at: float,
    user_id: str,
) -> list[Instruction]:
    """把切好的块解析成指令。

    每块是一行 JSON。**未知动词在这里就被拒绝**——
    等到执行时才发现"这个动词我不认识"，那已经把记录写脏了。
    """
    out: list[Instruction] = []
    seq = start_seq
    for chunk in chunks:
        try:
            row = json.loads(chunk)
        except json.JSONDecodeError as exc:
            raise PreprocessError(f"指令块不是合法 JSON：{chunk[:80]!r}") from exc

        name = str(row.get("verb", ""))
        if not registry.accepts(name):
            raise PreprocessError(
                f"未注册的指令 {name!r}；已注册：{registry.names}"
            )
        seq += 1
        out.append(
            Instruction(
                seq=seq,
                verb=InstructionVerb(name),
                target=str(row.get("target", "")),
                origin=origin,
                seen_at=float(row.get("seen_at", seen_at)),
                user_id=str(row.get("user_id", user_id)),
                arg=dict(row.get("arg", {})),
            )
        )
    return out


# --------------------------------------------------------------------------
# 假实现
# --------------------------------------------------------------------------


@dataclass
class FakeIoFile:
    """内存 I/O 文件。**测试用，不接触文件系统。**"""

    instructions: list[Instruction] = field(default_factory=list)
    outcomes: list[Outcome] = field(default_factory=list)
    registry: InstructionRegistry = field(default_factory=default_registry)

    def read_instructions(self, after_seq: int) -> list[Instruction]:
        return [i for i in self.instructions if i.seq > after_seq]

    def append_outcome(self, outcome: Outcome) -> None:
        self.outcomes.append(outcome)

    def fingerprint(self) -> str:
        return digest(
            {
                "instructions": [i.to_json() for i in self.instructions],
                "outcomes": [o.to_json() for o in self.outcomes],
            }
        )

    def write(self, instruction: Instruction) -> None:
        self.instructions.append(instruction)


# --------------------------------------------------------------------------
# 真实文件
# --------------------------------------------------------------------------


@dataclass
class FileIoFile:
    """真实文件。**一行一条 JSON（JSON Lines）。**

    这是"特定文件中发生"的那个文件。
    **它直接做文件 I/O**，其余模块一律不许。
    """

    path: str

    def _lines(self) -> list[dict[str, object]]:
        p = Path(self.path)
        if not p.exists():
            raise IoError_(f"I/O 文件不存在：{self.path}")
        out: list[dict[str, object]] = []
        for lineno, raw in enumerate(p.read_text(encoding="utf-8").splitlines(), 1):
            line = raw.strip()
            if not line:
                continue
            try:
                out.append(json.loads(line))
            except json.JSONDecodeError as exc:
                raise IoError_(f"{self.path}:{lineno} 不是合法 JSON：{exc}") from exc
        return out

    def read_instructions(self, after_seq: int) -> list[Instruction]:
        out: list[Instruction] = []
        for row in self._lines():
            if row.get("kind") != "instruction":
                continue
            seq = int(str(row["seq"]))
            if seq > after_seq:
                out.append(Instruction.from_json(row))
        return out

    def append_outcome(self, outcome: Outcome) -> None:
        row = {"kind": "outcome", **outcome.to_json()}
        with Path(self.path).open("a", encoding="utf-8") as fh:
            fh.write(json.dumps(row, ensure_ascii=False, sort_keys=True) + "\n")

    def fingerprint(self) -> str:
        p = Path(self.path)
        if not p.exists():
            raise IoError_(f"I/O 文件不存在：{self.path}")
        return digest(p.read_text(encoding="utf-8"))

    def append_raw(self, rows: list[dict[str, object]]) -> None:
        """把上游原样写的若干行追加进去。

        用于"上游还没切好、先原样落到文件里"的情形。
        """
        with Path(self.path).open("a", encoding="utf-8") as fh:
            for row in rows:
                fh.write(json.dumps(row, ensure_ascii=False, sort_keys=True) + "\n")
