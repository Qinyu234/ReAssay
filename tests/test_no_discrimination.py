"""判据：**人类 / 模型 / 工具 / 环境走同一条路，不歧视。**

> 用户 2026-10-25：**"权限上人类修改也是同理，不进行任意歧视。"**

这条判据有三个层次，每一层都要单独验：

1. **来源被记录**（要能事后追责，否则不是"不歧视"是"不知道"）
2. **来源不影响执行路径**（运行时行为逐字段相同）
3. **代码里没有按来源的分支**（静态检查，连"写了没走到"也抓）

第 3 层最严——它是唯一能保证未来不会被悄悄破坏的一层。
"""

from __future__ import annotations

import ast
import pathlib

import pytest
from conftest import LOCKED_PATH, read, resolve, write

from myagi.io_gate import FakeIoFile
from myagi.metronome import Metronome, VirtualText
from myagi.types import Conflict, Kind, Resolution, Status, Workspace

ALL_ORIGINS = [Kind.HUMAN, Kind.MODEL, Kind.TOOL, Kind.ENVIRONMENT]


# ------------------------------------------------- 层次 1：来源被记录


@pytest.mark.parametrize("origin", ALL_ORIGINS)
def test_origin_is_recorded_on_the_entry(
    metronome: Metronome, io: FakeIoFile, origin: Kind
) -> None:
    io.write(read(1, origin=origin))
    tick = metronome.tick()

    assert metronome.record.blame(tick.entries[0].ref).origin is origin


# --------------------------------------------- 层次 2：不影响执行路径


def test_all_origins_produce_identical_outcomes(io: FakeIoFile) -> None:
    """四种来源写同一条 READ，``conflict`` 与 ``body`` 必须逐字段相同。"""
    text = _text()
    for seq, origin in enumerate(ALL_ORIGINS, start=1):
        io.write(read(seq, LOCKED_PATH, origin=origin))

    tick = Metronome(io=io, text=text).tick()
    shape = {(o.conflict, o.body) for o in tick.outcomes}
    assert len(shape) == 1, f"来源影响了结果：{shape}"


def test_all_origins_produce_identical_entries(io: FakeIoFile) -> None:
    """条目形状也相同——只有 ``provenance.origin`` 不同。"""
    text = _text()
    for seq, origin in enumerate(ALL_ORIGINS, start=1):
        io.write(write(seq, f"docs/{origin.value}.md", "同一份内容", origin=origin))

    tick = Metronome(io=io, text=text).tick()
    shapes = {
        (e.status, e.conflict, e.content) for e in tick.entries
    }
    assert len(shapes) == 1, f"来源影响了条目形状：{shapes}"


def test_a_human_write_is_locked_exactly_like_a_model_write(io: FakeIoFile) -> None:
    """**人类改被锁的内容，一样被拦。**

    这条是"不歧视"最容易破的地方：很容易写成"人类绕过锁"。
    """
    text = _text()
    io.write(write(1, LOCKED_PATH, "人类改的", origin=Kind.HUMAN))
    io.write(write(2, LOCKED_PATH, "模型改的", origin=Kind.MODEL))

    tick = Metronome(io=io, text=text).tick()
    assert [o.conflict for o in tick.outcomes] == [Conflict.LOCKED, Conflict.LOCKED]


def test_resolution_from_any_origin_takes_the_same_path() -> None:
    """**裁决也不歧视。**"""
    bodies = []
    for i, origin in enumerate([Kind.HUMAN, Kind.MODEL, Kind.TOOL], start=1):
        io = FakeIoFile()
        io.write(write(1, LOCKED_PATH, "篡改", origin=origin))
        m = Metronome(io=io, text=_text())
        entry = m.tick().entries[0]

        io.write(resolve(2, entry.seq, Resolution.ROLLBACK, origin=origin))
        bodies.append(m.tick().outcomes[0].body)

    assert len(set(bodies)) == 1, f"来源影响了裁决：{bodies}"


# --------------------------------------- 层次 3：代码里没有按来源的分支


def _metronome_source() -> str:
    here = pathlib.Path(__file__).resolve().parent.parent
    return (here / "src" / "myagi" / "metronome.py").read_text(encoding="utf-8")


def test_no_branch_on_origin_in_metronome() -> None:
    """**静态检查**：``If`` 的条件里不许出现 ``origin``。

    比运行时测试更狠——连"写了但当前走不到"的分支也能抓出来。
    """
    source = _metronome_source()
    for node in ast.walk(ast.parse(source)):
        if isinstance(node, ast.If):
            seg = ast.get_source_segment(source, node.test) or ""
            assert "origin" not in seg, f"按来源分支：{seg}"


def test_no_branch_on_origin_in_record() -> None:
    here = pathlib.Path(__file__).resolve().parent.parent
    source = (here / "src" / "myagi" / "record.py").read_text(encoding="utf-8")
    for node in ast.walk(ast.parse(source)):
        if isinstance(node, ast.If):
            seg = ast.get_source_segment(source, node.test) or ""
            assert "origin" not in seg, f"按来源分支：{seg}"


def test_kind_enum_does_not_confer_privilege() -> None:
    """``Kind`` 只是一个标签——**它不该带任何权限语义**。

    检查的是**类上**有没有多出来的方法（``str`` 自带的那一堆不算），
    以及实例上有没有 ``can_write`` 之类的东西。

    如果将来有人给它加 ``.can_write()``，这条会失败。
    """
    extra = {
        n for n in set(dir(Kind)) - set(dir(str)) if not n.startswith("__")
    }
    assert extra == {"HUMAN", "MODEL", "TOOL", "ENVIRONMENT"}, (
        f"Kind 多了成员 {extra}——来源不该携带权限语义"
    )
    for origin in ALL_ORIGINS:
        assert not hasattr(origin, "can_write")
        assert not hasattr(origin, "can_execute")


def _text() -> VirtualText:
    from myagi.types import Lock

    return VirtualText(
        Workspace(
            name="myagi",
            paths=("docs/",),
            locks=(Lock(path=LOCKED_PATH, content="原始内容"),),
        )
    )
