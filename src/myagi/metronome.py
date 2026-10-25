"""节拍器（metronome）—— **I/O 文件变了，才走下一步**。

## 用户 2026-10-25 定的核心

> **"我认为 tick 是核心，但是准确说是根据 I/O 文件监听，如果 I/O 文件有变更，我们再下一步。"**
> **"下一步考虑操作文本。"**
> **"有点像虚拟机的样子。"**

所以一拍是：

```text
    tick()
      │
      ├─ 读 I/O 文件指纹 ── 和上一拍一样？──→ 不推进，advanced=False，返回
      │                                    （"没变更就不下一步"）
      ▼ 变了
    ┌─────────────────────────────────────┐
    │ 1. 推进拍号，生成 Snapshot           │
    │ 2. 从文件读出 read_seq 之后的新指令    │
    │ 3. 逐条执行（文本操作）               │
    │ 4. 校验：目标在被锁的范围内吗？        │
    │      被改了 → Conflict.LOCKED        │
    │      → **置 PENDING，不自动裁决**     │
    │ 5. 结果写回 I/O 文件                  │
    │ 6. 每条指令一条记录                    │
    └─────────────────────────────────────┘
      │
      ▼
    Tick(advanced=True, ...)
```

## 这个文件为什么能"零 I/O"

它**不做任何文件读写**。所有接触 IO 文件的动作都经过注入的 ``IoFile`` 协议：

- 生产：``FileIoFile``（真的读写磁盘）
- 测试：``FakeIoFile``（内存）

**节拍器自己不认识磁盘。** 这不是洁癖——用户 OS 类比的全部意义就在这：
内核不碰设备，只处理 trap；节拍器不碰磁盘，只处理指令。

``tests/test_metronome.py`` 会静态检查这个文件的 import。
"""

from __future__ import annotations

from dataclasses import dataclass, replace
from typing import Callable, Mapping

from .io_gate import IoFile
from .record import Record
from .types import (
    Conflict,
    Entry,
    Instruction,
    InstructionVerb,
    Kind,
    Outcome,
    Provenance,
    Snapshot,
    Tick,
    Workspace,
    digest,
)

__all__ = ["Metronome", "Executor", "NotFound", "VirtualText"]


class NotFound(KeyError):
    """目标不在虚拟文本区里。"""


class VirtualText:
    """**被操作的文本区。**

    ## 用户 2026-10-25

    > **"内部可编辑空间和选择工作空间就冻结。"**
    > **"如果检测到被锁的内容被更改，校验后按照内部快照更新"** ——
    > 确认后：不自动裁决，置 pending 等人确认。

    "冻结"在这里的落实：

    1. **``Workspace.paths`` 一次定死**——定了就不能追加（类型是 frozen）
    2. **范围外的写入直接 ``OUT_OF_SCOPE``**，不静默忽略
    3. **范围内被 ``Lock`` 覆盖的路径**，外部写入要过校验：
       内容与锁记录不一致 → ``LOCKED``，**不覆盖、不拒绝、置 pending**

    ## 为什么它不做 I/O

    这是"虚拟机的内存"。外部世界改不到它，**只能通过 Instruction 改**。
    真实的文件系统在 ``FileIoFile`` 那边。
    """

    def __init__(self, workspace: Workspace) -> None:
        self._workspace = workspace
        self._content: dict[str, str] = {
            lock.path: lock.content for lock in workspace.locks
        }

    @property
    def workspace(self) -> Workspace:
        return self._workspace

    def read(self, target: str) -> str:
        if not self._workspace.contains(target):
            raise NotFound(f"{target} 不在工作空间 {self._workspace.name} 内。")
        return self._content.get(target, "")

    def fingerprint(self, target: str) -> str:
        return digest(self.read(target))

    def check(self, target: str, new_content: str) -> Conflict:
        """判断一次写入能不能直接生效。**只判断，不改。**"""
        if not self._workspace.contains(target):
            return Conflict.OUT_OF_SCOPE
        lock = self._workspace.lock_for(target)
        if lock is None:
            return Conflict.NONE
        return Conflict.NONE if lock.matches(new_content) else Conflict.LOCKED

    def apply(self, target: str, new_content: str) -> None:
        """真正写入。**调用方必须先 ``check``。**"""
        self._content[target] = new_content


# 一个执行器：给定指令，返回 (新内容 | None, 摘要)
Executor = Callable[[Instruction], tuple[str | None, str]]


@dataclass(slots=True)
class _State:
    tick: int = 0
    io_digest: str = ""
    read_seq: int = 0


class Metronome:
    """**纯时序 + 调度决策器。** 不认识磁盘，不认识网络。

    ``io`` 是 I/O 文件的协议实现；``text`` 是被操作的文本区；
    ``record`` 是历史面。

    **它不持有执行器**——执行器由调用方给，因为"怎么执行一条指令"
    属于具体环境，不属于时序。
    """

    def __init__(
        self,
        *,
        io: IoFile,
        text: VirtualText,
        record: Record | None = None,
        executor: Executor | None = None,
    ) -> None:
        self._io = io
        self._text = text
        self._record = record if record is not None else Record()
        self._executor = executor if executor is not None else handle_text_verb
        self._state = _State()
        self._history: list[Tick] = []

    # ------------------------------------------------------------------ 拍

    def tick(self) -> Tick:
        """推进一拍。**前提是 I/O 文件变了。**

        文件没变 → 返回 ``advanced=False`` 的空拍，**不推进拍号、不执行任何指令**。
        这正是用户说的"如果 I/O 文件有变更，我们再下一步"。
        """
        current = self._io.fingerprint()
        if current == self._state.io_digest:
            return Tick(
                index=self._state.tick,
                snapshot=self.snapshot(),
                advanced=False,
                instructions=(),
                outcomes=(),
                entries=(),
            )

        self._state.tick += 1
        self._state.io_digest = current
        # **这一拍的快照在动手之前就定下来。**
        # 拍内的所有记录引用它；`read_seq` 在拍末才前进，
        # 所以"这一拍看到的起点"是确定的，可重放。
        snapshot = self.snapshot()

        pending = self._io.read_instructions(self._state.read_seq)
        outcomes: list[Outcome] = []
        entries: list[Entry] = []

        for instruction in pending:
            outcome = self._execute(instruction, snapshot)
            outcomes.append(outcome)
            self._io.append_outcome(outcome)
            entries.append(self._record_instruction(instruction, outcome, snapshot))

        self._state.read_seq = max(
            (i.seq for i in pending), default=self._state.read_seq
        )

        tick = Tick(
            # **一拍只有一个快照。** 记录里存的和 Tick 返回的必须是同一个，
            # 否则"每条记录指认快照"就变成"每条记录指认某个中间态"。
            index=self._state.tick,
            snapshot=snapshot,
            advanced=True,
            instructions=tuple(pending),
            outcomes=tuple(outcomes),
            entries=tuple(entries),
        )
        self._history.append(tick)
        return tick

    def snapshot(self) -> Snapshot:
        """当前快照。**由 I/O 文件的状态导出，不是独立时钟。**"""
        return Snapshot(
            tick=self._state.tick,
            io_digest=self._state.io_digest,
            workspace=self._text.workspace.name,
            read_seq=self._state.read_seq,
        )

    # --------------------------------------------------------------- 执行

    def _execute(self, instruction: Instruction, snapshot: Snapshot) -> Outcome:
        """执行一条指令。**这里没有任何按 origin 的分支。**

        人类、模型、工具、环境写的指令走**完全相同的**路径。
        用户 2026-10-25："权限上人类修改也是同理，不进行任意歧视。"

        > 如果有人在这里加一句 ``if instruction.origin is Kind.HUMAN: ...``，
        > 这条设计就破了。``tests/test_metronome.py`` 有一条测试盯着它。
        """
        new_content, body = self._executor(instruction)

        if new_content is None:
            return Outcome(
                instruction_seq=instruction.seq,
                verb=instruction.verb,
                conflict=Conflict.NONE,
                body=body,
            )

        conflict = self._text.check(instruction.target, new_content)
        if conflict is Conflict.NONE:
            self._text.apply(instruction.target, new_content)

        return Outcome(
            instruction_seq=instruction.seq,
            verb=instruction.verb,
            conflict=conflict,
            body=body,
            content=digest(new_content) if conflict is Conflict.NONE else None,
        )

    def _record_instruction(
        self, instruction: Instruction, outcome: Outcome, snapshot: Snapshot
    ) -> Entry:
        """把一条指令的产物记进历史。

        **一律 PENDING**——包括冲突。用户 2026-10-25：
        "不自动裁决，置为 pending 等人确认。"
        拒绝写入会让"发生过什么"丢掉，那是判据 #9 要挡的。
        """
        return self._record.append(
            outcome.body or f"{instruction.verb.value} {instruction.target}",
            snapshot=snapshot,
            provenance=Provenance(
                origin=instruction.origin,
                snapshot=snapshot.identity,
                why=f"instruction #{instruction.seq}",
            ),
            instruction_seq=instruction.seq,
            conflict=outcome.conflict,
        )

    # --------------------------------------------------------------- 只读

    @property
    def record(self) -> Record:
        return self._record

    @property
    def history(self) -> tuple[Tick, ...]:
        return tuple(self._history)

    def pending_conflicts(self) -> tuple[object, ...]:
        """**等人裁决的冲突。** 不自动裁决。"""
        return self._record.pending_conflicts()

    def __repr__(self) -> str:
        return (
            f"Metronome(tick={self._state.tick}, read_seq={self._state.read_seq}, "
            f"entries={len(self._record)})"
        )


# --------------------------------------------------------------------------
# 默认执行器：文本操作
# --------------------------------------------------------------------------


def handle_text_verb(instruction: Instruction) -> tuple[str | None, str]:
    """**默认执行器。** 把指令动词翻译成文本操作。

    返回 ``(新内容, 摘要)``。``新内容`` 为 ``None`` 表示**世界不变**（READ / LIST）。

    ## 为什么执行器是函数而不是节拍器的方法

    用户 2026-10-25："下一步考虑操作文本"——但"操作什么"属于**具体环境**。
    节拍器只管"何时"，执行器管"是什么"。
    把它做成参数，将来换一种文本操作就不动节拍器。
    """
    if instruction.verb is InstructionVerb.READ:
        return None, f"read {instruction.target}"
    if instruction.verb is InstructionVerb.LIST:
        return None, f"list {instruction.target}"
    if instruction.verb is InstructionVerb.WRITE:
        return instruction.arg.get("content", ""), f"write {instruction.target}"
    if instruction.verb is InstructionVerb.EDIT:
        old = instruction.arg.get("old", "")
        new = instruction.arg.get("new", "")
        return new, f"edit {instruction.target} ({old!r} → {new!r})"
    raise ValueError(f"未知动词 {instruction.verb}")
