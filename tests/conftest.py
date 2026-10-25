"""测试的公共夹具与构造器。

## 测试的组织原则（2026-10-25 全部重写）

**按判据分文件**，不按源码分文件。每个测试文件名就是一条设计约束：

| 文件 | 对应的东西 |
|---|---|
| ``test_drive_by_io.py`` | tick 由 I/O 文件变更驱动 |
| ``test_no_discrimination.py`` | 人类 / 模型 / 工具 / 环境走同一条路 |
| ``test_frozen_workspace.py`` | 工作空间冻结、锁、路径边界 |
| ``test_pending_log.py`` | 两段式历史 pending / verified |
| ``test_resolution.py`` | 冲突裁决只有两种选择 |
| ``test_text_ops.py`` | 操作文本：指令动词与执行 |
| ``test_immutability.py`` | 不可变、全量寻址 |
| ``test_contracts.py`` | digest 的四条契约、定长指纹 |
| ``test_no_disk_in_core.py`` | 节拍器不认识磁盘 |

这样"改了一条设计"能直接找到该改的测试文件，
而不是在 ``test_metronome.py`` 的 40 个函数里翻。

## 不碰真实世界

所有测试用 ``FakeIoFile``。唯一的真实文件测试在 ``test_text_ops.py``，
用 ``tmp_path``。
"""

from __future__ import annotations

import pytest

from myagi.io_gate import FakeIoFile
from myagi.metronome import Metronome, VirtualText
from myagi.record import Record
from myagi.types import (
    Instruction,
    InstructionVerb,
    Kind,
    Lock,
    Resolution,
    Workspace,
)

LOCKED_PATH = "docs/principles.md"
LOCKED_CONTENT = "原始内容"


@pytest.fixture
def workspace() -> Workspace:
    return Workspace(
        name="myagi",
        paths=("docs/",),
        locks=(Lock(path=LOCKED_PATH, content=LOCKED_CONTENT),),
    )


@pytest.fixture
def text(workspace: Workspace) -> VirtualText:
    return VirtualText(workspace)


@pytest.fixture
def io() -> FakeIoFile:
    return FakeIoFile()


@pytest.fixture
def record() -> Record:
    return Record()


@pytest.fixture
def metronome(io: FakeIoFile, text: VirtualText, record: Record) -> Metronome:
    return Metronome(io=io, text=text, record=record)


# --------------------------------------------------------------------------
# 指令构造器——测试里读起来像一句话
# --------------------------------------------------------------------------


def read(seq: int, target: str = "docs/a.md", origin: Kind = Kind.HUMAN) -> Instruction:
    return Instruction(seq=seq, verb=InstructionVerb.READ, target=target, origin=origin)


def list_(seq: int, target: str = "docs", origin: Kind = Kind.HUMAN) -> Instruction:
    return Instruction(seq=seq, verb=InstructionVerb.LIST, target=target, origin=origin)


def write(
    seq: int,
    target: str = "docs/a.md",
    content: str = "新内容",
    origin: Kind = Kind.HUMAN,
) -> Instruction:
    return Instruction(
        seq=seq,
        verb=InstructionVerb.WRITE,
        target=target,
        origin=origin,
        arg={"content": content},
    )


def edit(
    seq: int,
    target: str = "docs/a.md",
    old: str = "旧",
    new: str = "新",
    origin: Kind = Kind.HUMAN,
) -> Instruction:
    return Instruction(
        seq=seq,
        verb=InstructionVerb.EDIT,
        target=target,
        origin=origin,
        arg={"old": old, "new": new},
    )


def resolve(
    seq: int,
    entry_seq: int,
    resolution: Resolution,
    origin: Kind = Kind.HUMAN,
) -> Instruction:
    return Instruction(
        seq=seq,
        verb=InstructionVerb.RESOLVE,
        target="",
        origin=origin,
        arg={"entry": str(entry_seq), "resolution": resolution.value},
    )


def cause_conflict(
    m: Metronome, io: FakeIoFile, seq: int, content: str = "篡改"
) -> object:
    """制造一个冲突，返回那条冲突条目。"""
    io.write(write(seq, LOCKED_PATH, content))
    tick = m.tick()
    return tick.entries[0]
