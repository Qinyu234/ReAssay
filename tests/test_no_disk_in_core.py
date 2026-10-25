"""判据：**节拍器不认识磁盘、不认识时钟。**

> 用户 2026-10-25：**"根据 I/O 文件监听，如果 I/O 文件有变更，我们再下一步。"**

整条 OS 类比的意义就在这里：**内核不碰设备，节拍器不碰磁盘。**

这不是洁癖，是可测性的前提——如果节拍器自己会碰磁盘，
那"用假 I/O 文件跑完整拍"就不成立，所有测试都得挂真实环境。
"""

from __future__ import annotations

import ast
import pathlib

import pytest

FORBIDDEN = {
    "socket",
    "subprocess",
    "pathlib",
    "os",
    "io",
    "http",
    "urllib",
    "requests",
    "httpx",
    "time",
    "asyncio",
    "threading",
    "tempfile",
    "shutil",
}

SRC = pathlib.Path(__file__).resolve().parent.parent / "src" / "myagi"


def _imports(path: pathlib.Path) -> set[str]:
    tree = ast.parse(path.read_text(encoding="utf-8"))
    found: set[str] = set()
    for node in ast.walk(tree):
        if isinstance(node, ast.Import):
            found.update(a.name.split(".")[0] for a in node.names)
        elif isinstance(node, ast.ImportFrom) and node.module:
            found.add(node.module.split(".")[0])
    return found


def test_metronome_imports_nothing_that_touches_the_world() -> None:
    offenders = _imports(SRC / "metronome.py") & FORBIDDEN
    assert not offenders, (
        f"metronome.py 引入了 {sorted(offenders)}——"
        "节拍器必须只通过注入的 IoFile 看世界。"
    )


def test_record_imports_nothing_that_touches_the_world() -> None:
    offenders = _imports(SRC / "record.py") & FORBIDDEN
    assert not offenders, f"record.py 引入了 {sorted(offenders)}"


def test_types_imports_nothing_that_touches_the_world() -> None:
    offenders = _imports(SRC / "types.py") & FORBIDDEN
    assert not offenders, f"types.py 引入了 {sorted(offenders)}"


def test_judgment_imports_nothing_that_touches_the_world() -> None:
    offenders = _imports(SRC / "judgment.py") & FORBIDDEN
    assert not offenders, f"judgment.py 引入了 {sorted(offenders)}"


def test_only_io_gate_touches_the_filesystem() -> None:
    """**只有 io_gate 允许碰文件。**

    它是"特定文件中发生"的那个文件。其余模块一律不许——
    有第二条触碰路径，"唯一入口"就不成立了。
    """
    from pathlib import Path

    allowed = {"io_gate.py"}
    offending: dict[str, set[str]] = {}
    for path in SRC.glob("*.py"):
        if path.name in allowed:
            continue
        hits = _imports(path) & FORBIDDEN
        if hits:
            offending[path.name] = hits
    assert not offending, f"除 io_gate 外还有人碰世界：{offending}"


def test_metronome_has_no_timer_reference() -> None:
    """不许出现"定时"的痕迹。

    用户说的是"监听"，不是"轮询"。代码里若有 ``sleep`` / ``interval`` /
    ``schedule``，就说明有人想用定时代替监听。
    """
    source = (SRC / "metronome.py").read_text(encoding="utf-8")
    for banned in ("time.sleep", "setInterval", "schedule(", "interval"):
        assert banned not in source, f"metronome.py 里出现了 {banned!r}"


def test_metronome_does_not_read_a_clock() -> None:
    """节拍器不取时间。快照的 ``tick`` 是**推进的次数**，不是时刻。"""
    source = (SRC / "metronome.py").read_text(encoding="utf-8")
    for banned in ("datetime.now", "time.time", "monotonic", "perf_counter"):
        assert banned not in source


def test_io_gate_is_the_only_place_with_open() -> None:
    """``open()`` 只在 io_gate 里出现。"""
    for path in SRC.glob("*.py"):
        if path.name == "io_gate.py":
            continue
        source = path.read_text(encoding="utf-8")
        assert "open(" not in source or ".open(" in source, (
            f"{path.name} 里有裸的 open() 调用"
        )
