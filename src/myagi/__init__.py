"""MyAgi 核心骨架。

## 这一版是什么（用户 2026-10-25 定）

> **"我认为 tick 是核心，但是准确说是根据 I/O 文件监听，如果 I/O 文件有变更，我们再下一步。"**
> **"下一步考虑操作文本。有点像虚拟机的样子。"**
> **"外部只能指令写入 I/O 文件，这边记录历史，然后调用快照也走这个面。权限上人类修改也是同理，不进行任意歧视。"**
> **"内部可编辑空间和选择工作空间就冻结。"**

```text
   外部（人类 / 模型 / 工具 / 环境）—— 不歧视，同一扇门
        │  只能写
        ▼
     I/O 文件 ←──────────────┐
        │ 变了才推进           │ 结果写回
        ▼                     │
      tick  ── 读指令 ── 执行（文本操作）── 校验锁 ── 记录
        │                                            │
        └────────────────────────────────────────────┘
                              log(pending, verified)
```

## 模块

| 模块 | 做什么 | 不做什么 |
|---|---|---|
| ``io_gate`` | I/O 文件面：读指令、写结果 | 不判定、不区分来源 |
| ``metronome`` | 文件变了才推进；执行指令；校验锁 | **不碰磁盘** |
| ``record`` | 两段式历史 pending/verified | 不判定真伪 |
| ``types`` | 不可变值类型 | 无逻辑 |
| ``judgment`` | 只有拒绝 | **规则未定，不实现** |
"""

from __future__ import annotations

from . import io_gate, judgment, metronome, record, types
from .types import (
    Conflict,
    Entry,
    Evidence,
    Instruction,
    InstructionVerb,
    Kind,
    Lock,
    Outcome,
    Provenance,
    Ref,
    Snapshot,
    Status,
    Tick,
    Workspace,
)

__all__ = [
    "io_gate",
    "judgment",
    "metronome",
    "record",
    "types",
    "Conflict",
    "Entry",
    "Evidence",
    "Instruction",
    "InstructionVerb",
    "Kind",
    "Lock",
    "Outcome",
    "Provenance",
    "Ref",
    "Snapshot",
    "Status",
    "Tick",
    "Workspace",
]
