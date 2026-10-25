"""MyAgi 核心骨架。

这一版只做**零 I/O** 的三件：

    record     不可变记录面（判据 #1 #3 #5 #7 #9 #14）
    io_gate    唯一的外部接触点（用户的方法论：I/O 在特定文件中发生）
    metronome  纯时序决策器（内部零 I/O）

**没有实现的**（接口在，实现留给下一步）：

    judgment.authorize   ``module-interfaces.md`` §6 明说"无参照，最需要从零设计"
    docs                       用户明说"文本系统不需要现在实现"

设计判据见 ``docs/architecture/``。本包里的 "判据 #N" 一律指
``docs/architecture/modules.md`` §2 / §3 的编号。
"""

from __future__ import annotations

from . import io_gate, judgment, metronome, record
from .types import (
    Entry,
    Evidence,
    Kind,
    MetronomeState,
    Proposal,
    Provenance,
    Ref,
    Request,
    Result,
    Snapshot,
    Status,
    Tick,
)

__all__ = [
    "io_gate",
    "judgment",
    "metronome",
    "record",
    "Entry",
    "Evidence",
    "Kind",
    "MetronomeState",
    "Proposal",
    "Provenance",
    "Ref",
    "Request",
    "Result",
    "Snapshot",
    "Status",
    "Tick",
]
