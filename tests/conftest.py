"""测试的公共夹具与构造器。

## 按判据分文件

| 文件 | 对应约束 |
|---|---|
| ``test_drive_by_io.py`` | 文件变了或到点了才推进（双触发） |
| ``test_clock.py`` | 本地时钟与主动节拍 |
| ``test_preprocess.py`` | 截取 / 切分 / 截断 |
| ``test_no_discrimination.py`` | 四种来源同一条路 |
| ``test_frozen_workspace.py`` | 工作空间冻结、锁、路径边界 |
| ``test_bash.py`` | bash 也要过锁 |
| ``test_stale_order.py`` | 同文件乱序 → 两者都 pending |
| ``test_pending_log.py`` | 两段式历史 |
| ``test_resolution.py`` | 冲突裁决只有两种选择 |
| ``test_text_ops.py`` | 操作文本 |
| ``test_immutability.py`` | 不可变、全量寻址、指纹契约 |
| ``test_judgment_not_implemented.py`` | 判定层必须拒绝 |
| ``test_no_disk_in_core.py`` | 节拍器不碰磁盘（但用时钟） |
"""

from __future__ import annotations

import pytest

from myagi.io_gate import FakeIoFile, default_registry
from myagi.metronome import FakeClock, Metronome, VirtualText
from myagi.record import Record
from myagi.types import (
    Instruction,
    InstructionRegistry,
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
def registry() -> InstructionRegistry:
    """**唯一的一份注册表。**

    用户 2026-10-26："注册通过 I/O 到配置里，都一样的。"

    所以 `io` / `metronome` 两个 fixture 都取这同一份——
    不是各自 new。`Metronome` 的 `registry` 参数是**必填**的，
    就是为了让"两份"这件事在类型上做不到。
    """
    return default_registry()


@pytest.fixture
def io(registry: InstructionRegistry) -> FakeIoFile:
    return FakeIoFile(registry=registry)


@pytest.fixture
def clock() -> FakeClock:
    return FakeClock(current=1000.0)


@pytest.fixture
def record() -> Record:
    return Record()


@pytest.fixture
def metronome(
    io: FakeIoFile,
    text: VirtualText,
    record: Record,
    clock: FakeClock,
    registry: InstructionRegistry,
) -> Metronome:
    """带假时钟、**不主动拍**的节拍器（``interval=0``）。

    多数测试只关心"文件变了就推进"，主动拍会引入额外变量。
    """
    return Metronome(
        io=io, text=text, record=record, clock=clock, interval=0, registry=registry
    )


@pytest.fixture
def metronome_ticking(
    io: FakeIoFile,
    text: VirtualText,
    record: Record,
    clock: FakeClock,
    registry: InstructionRegistry,
) -> Metronome:
    """主动节拍开启（每 10 秒一拍）。"""
    return Metronome(
        io=io, text=text, record=record, clock=clock, interval=10.0, registry=registry
    )


# --------------------------------------------------------------------------
# 指令构造器
# --------------------------------------------------------------------------


def read(
    seq: int,
    target: str = "docs/a.md",
    origin: Kind = Kind.HUMAN,
    seen_at: float = 0.0,
) -> Instruction:
    return Instruction(
        seq=seq,
        verb=InstructionVerb.READ,
        target=target,
        origin=origin,
        seen_at=seen_at,
    )


def list_(
    seq: int, target: str = "docs", origin: Kind = Kind.HUMAN, seen_at: float = 0.0
) -> Instruction:
    return Instruction(
        seq=seq,
        verb=InstructionVerb.LIST,
        target=target,
        origin=origin,
        seen_at=seen_at,
    )


def write(
    seq: int,
    target: str = "docs/a.md",
    content: str = "新内容",
    origin: Kind = Kind.HUMAN,
    seen_at: float = 0.0,
) -> Instruction:
    return Instruction(
        seq=seq,
        verb=InstructionVerb.WRITE,
        target=target,
        origin=origin,
        seen_at=seen_at,
        arg={"content": content},
    )


def edit(
    seq: int,
    target: str = "docs/a.md",
    old: str = "旧",
    new: str = "新",
    origin: Kind = Kind.HUMAN,
    seen_at: float = 0.0,
) -> Instruction:
    return Instruction(
        seq=seq,
        verb=InstructionVerb.EDIT,
        target=target,
        origin=origin,
        seen_at=seen_at,
        arg={"old": old, "new": new},
    )


def bash(
    seq: int,
    command: str = "ls",
    target: str = "docs",
    origin: Kind = Kind.HUMAN,
    seen_at: float = 0.0,
) -> Instruction:
    return Instruction(
        seq=seq,
        verb=InstructionVerb.BASH,
        target=target,
        origin=origin,
        seen_at=seen_at,
        arg={"command": command},
    )


def remove(
    seq: int,
    target: str = "docs/a.md",
    origin: Kind = Kind.HUMAN,
    seen_at: float = 0.0,
) -> Instruction:
    return Instruction(
        seq=seq,
        verb=InstructionVerb.REMOVE,
        target=target,
        origin=origin,
        seen_at=seen_at,
    )


def resolve(
    seq: int,
    entry_seq: int,
    resolution: Resolution,
    origin: Kind = Kind.HUMAN,
    seen_at: float = 0.0,
) -> Instruction:
    return Instruction(
        seq=seq,
        verb=InstructionVerb.RESOLVE,
        target="",
        origin=origin,
        seen_at=seen_at,
        arg={"entry": str(entry_seq), "resolution": resolution.value},
    )


def cause_conflict(
    m: Metronome, io: FakeIoFile, seq: int, content: str = "篡改"
) -> object:
    """制造一个冲突，返回那条冲突条目。"""
    io.write(write(seq, LOCKED_PATH, content))
    tick = m.tick()
    return tick.entries[0]
