"""I/O 文件面（io_gate）—— **唯一的外部接触点**。

## 用户 2026-10-25 定的模型

> **"外部只能指令写入 I/O 文件，这边记录历史，然后调用快照也走这个面。权限上人类修改也是同理，不进行任意歧视。"**

所以这个模块只做一件事：
**把 I/O 文件里的指令读出来，把结果写回去。**

- 它**不判定**权限（判定在 workspace / lock 校验里）
- 它**不区分**谁写的（人类 / 模型 / 工具走同一个文件、同一套校验）
- 它**不做时序决策**（那是 metronome 的）

## 两种实现

| 实现 | 用途 |
|---|---|
| ``FakeIoFile`` | 内存里的一串指令与结果。测试用，**不碰文件系统** |
| ``FileIoFile`` | 真实文件。这是"特定文件中发生"的落点 |
"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Protocol, runtime_checkable

from .types import Instruction, Outcome, digest

__all__ = ["IoFile", "FakeIoFile", "FileIoFile", "IoError_"]


class IoError_(Exception):
    """I/O 面出错。**显式抛出，不静默**。"""


@runtime_checkable
class IoFile(Protocol):
    """I/O 文件的契约。**外部世界只能碰这个。**"""

    def read_instructions(self, after_seq: int) -> list[Instruction]:
        """读出 ``seq > after_seq`` 的指令，按 seq 升序。

        **只读，不改状态。** 消费位置由调用方（快照里的 ``read_seq``）持有——
        这样重放同一份文件能得到同一结果。
        """
        ...

    def append_outcome(self, outcome: Outcome) -> None:
        """把结果写回同一个文件。"""
        ...

    def fingerprint(self) -> str:
        """文件当前指纹。**这就是"文件有没有变更"的判据。**"""
        ...


# --------------------------------------------------------------------------
# 假实现
# --------------------------------------------------------------------------


@dataclass
class FakeIoFile:
    """内存 I/O 文件。**测试用，不接触文件系统。**

    它是节拍器可测的全部原因：把 ``FakeIoFile`` 塞进去，
    节拍器就能在完全不碰磁盘的情况下走完整拍。
    """

    instructions: list[Instruction] = field(default_factory=list)
    outcomes: list[Outcome] = field(default_factory=list)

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

    # 测试用的手：模拟"外部写了一件事"
    def write(self, instruction: Instruction) -> None:
        self.instructions.append(instruction)


# --------------------------------------------------------------------------
# 真实文件
# --------------------------------------------------------------------------


@dataclass
class FileIoFile:
    """真实文件实现。

    **格式**：一行一条 JSON（JSON Lines）。第一行是元信息，其余是指令与结果。

    ```text
    {"kind":"meta","workspace":"myagi"}
    {"kind":"instruction","seq":1,"verb":"read","target":"a.md","origin":"human"}
    {"kind":"outcome","instruction_seq":1,"verb":"read","conflict":"none"}
    ```

    为什么用行式：追加不需要读全文、不需要重写，
    且**一行坏了不影响其余行**——与 Pi `env` 的"输出受限必须告知"同一精神。

    ## 为什么它不在核心依赖里

    这个类**直接做文件 I/O**。它是"特定文件中发生"的那个文件，
    但它与节拍器之间只通过 ``IoFile`` 协议连接——
    节拍器的测试永远注入 ``FakeIoFile``。
    """

    path: str

    # ---- 读

    def _lines(self) -> list[dict[str, object]]:
        import json
        from pathlib import Path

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
        import json
        from pathlib import Path

        row = {"kind": "outcome", **outcome.to_json()}
        with Path(self.path).open("a", encoding="utf-8") as fh:
            fh.write(json.dumps(row, ensure_ascii=False, sort_keys=True) + "\n")

    def fingerprint(self) -> str:
        from pathlib import Path

        p = Path(self.path)
        if not p.exists():
            raise IoError_(f"I/O 文件不存在：{self.path}")
        return digest(p.read_text(encoding="utf-8"))
