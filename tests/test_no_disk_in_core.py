"""判据：**节拍器不碰磁盘。**

> 用户 2026-10-25 确认：**时间也能触发推进**，
> 所以节拍器**现在会用本地时钟**——``time`` 不再被禁。

但"零磁盘"仍然成立：它只通过注入的 ``IoFile`` 看世界。
这样的好处是**测试可以完全脱离真实环境**——
把 ``FakeIoFile`` + ``FakeClock`` 塞进去就能跑完整拍。
"""

from __future__ import annotations

import ast
import pathlib

import pytest

# **放开了 time**——用户明确要求接入本地时钟。
# 仍然禁的是磁盘、网络、子进程。
FORBIDDEN = {
    "socket",
    "subprocess",
    "urllib",
    "requests",
    "httpx",
    "shutil",
    "tempfile",
}

# 这些模块会直接碰文件系统
FS_MODULES = {"pathlib", "os", "io"}

SRC = pathlib.Path(__file__).resolve().parent.parent / "src" / "reassay"


def _imports(path: pathlib.Path) -> set[str]:
    tree = ast.parse(path.read_text(encoding="utf-8"))
    found: set[str] = set()
    for node in ast.walk(tree):
        if isinstance(node, ast.Import):
            found.update(a.name.split(".")[0] for a in node.names)
        elif isinstance(node, ast.ImportFrom) and node.module:
            found.add(node.module.split(".")[0])
    return found


def test_metronome_touches_no_disk() -> None:
    offenders = _imports(SRC / "metronome.py") & (FORBIDDEN | FS_MODULES)
    assert not offenders, (
        f"metronome.py 引入了 {sorted(offenders)}——"
        "节拍器必须只通过注入的 IoFile 看世界。"
    )


def test_record_touches_no_disk() -> None:
    offenders = _imports(SRC / "record.py") & (FORBIDDEN | FS_MODULES)
    assert not offenders, f"record.py 引入了 {sorted(offenders)}"


def test_types_touches_no_disk() -> None:
    offenders = _imports(SRC / "types.py") & (FORBIDDEN | FS_MODULES)
    assert not offenders, f"types.py 引入了 {sorted(offenders)}"


def test_judgment_touches_no_disk() -> None:
    offenders = _imports(SRC / "judgment.py") & (FORBIDDEN | FS_MODULES)
    assert not offenders, f"judgment.py 引入了 {sorted(offenders)}"


def test_metronome_may_use_the_clock() -> None:
    """**反过来验**：节拍器确实用了 ``time``，因为用户要求接入本地时钟。

    这条不是防回归，是防"有人以为时钟该去掉"。
    """
    assert "time" in _imports(SRC / "metronome.py"), (
        "metronome.py 没有引入 time——但用户要求接入本地时钟"
    )


def test_only_io_gate_touches_the_filesystem() -> None:
    """**只有 io_gate 允许碰文件。** 它是"特定文件中发生"的那个文件。"""
    offending: dict[str, set[str]] = {}
    for path in SRC.glob("*.py"):
        if path.name == "io_gate.py":
            continue
        hits = _imports(path) & FS_MODULES
        if hits:
            offending[path.name] = hits
    assert not offending, f"除 io_gate 外还有人碰文件系统：{offending}"


def test_metronome_has_no_polling_loop() -> None:
    """节拍器**不轮询**——没有人该在它里面写 ``while True: sleep``。

    主动节拍是"到点了在 ``tick()`` 里推进"，不是"后台线程定时唤醒"。
    """
    source = (SRC / "metronome.py").read_text(encoding="utf-8")
    for banned in ("time.sleep", "threading", "asyncio"):
        assert banned not in source, f"metronome.py 里出现了 {banned!r}"


def test_core_is_testable_without_real_environment() -> None:
    """**能用假件跑完整拍**——这是零磁盘的全部意义。"""
    from reassay.io_gate import FakeIoFile, default_registry
    from reassay.metronome import FakeClock, Metronome, VirtualText
    from reassay.types import Instruction, InstructionVerb, Kind, Workspace

    io = FakeIoFile()
    io.write(
        Instruction(
            seq=1,
            verb=InstructionVerb.WRITE,
            target="docs/a.md",
            origin=Kind.HUMAN,
            seen_at=1.0,
            arg={"content": "x"},
        )
    )
    m = Metronome(
        io=io,
        text=VirtualText(Workspace(name="w", paths=("docs/",))),
        clock=FakeClock(),
        interval=0,
        registry=default_registry(),
    )
    tick = m.tick()

    assert tick.advanced is True
    assert len(tick.entries) == 1
