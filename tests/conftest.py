"""测试的公共夹具。

**本目录下的测试不接触文件系统、网络、子进程。**
节拍器全部通过 ``FakeIoFile`` 驱动——这正是用户 OS 类比的落地：
内核不碰设备，节拍器不碰磁盘。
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
    Workspace,
)


@pytest.fixture
def workspace() -> Workspace:
    return Workspace(
        name="myagi",
        paths=("docs/",),
        locks=(Lock(path="docs/principles.md", content="原始内容"),),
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


def read(seq: int, target: str = "docs/a.md", origin: Kind = Kind.HUMAN) -> Instruction:
    return Instruction(
        seq=seq, verb=InstructionVerb.READ, target=target, origin=origin
    )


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
