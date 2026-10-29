"""判据：**人类 / 模型 / 工具 / 环境走同一条路，不歧视。**

> 用户 2026-10-25：**"权限上人类修改也是同理，不进行任意歧视。"**

三层验证：来源被记录、来源不影响执行路径、代码里没有按来源的分支。
"""

from __future__ import annotations

import ast
import pathlib

import pytest
from conftest import LOCKED_CONTENT, LOCKED_PATH, read, write

from reassay.io_gate import default_registry, FakeIoFile
from reassay.metronome import FakeClock, Metronome, VirtualText
from reassay.types import Conflict, Kind, Lock, Workspace

ALL_ORIGINS = [Kind.HUMAN, Kind.MODEL, Kind.TOOL, Kind.ENVIRONMENT]


def _text() -> VirtualText:
    return VirtualText(
        Workspace(
            name="reassay",
            paths=("docs/",),
            locks=(Lock(path=LOCKED_PATH, content=LOCKED_CONTENT),),
        )
    )


# ------------------------------------------------- 层次 1：来源被记录


@pytest.mark.parametrize("origin", ALL_ORIGINS)
def test_origin_is_recorded(metronome: Metronome, io: FakeIoFile, origin: Kind) -> None:
    io.write(read(1, origin=origin))
    tick = metronome.tick()
    assert metronome.record.blame(tick.entries[0].ref).origin is origin


# --------------------------------------------- 层次 2：不影响执行路径


def test_all_origins_produce_identical_outcomes(io: FakeIoFile) -> None:
    for seq, origin in enumerate(ALL_ORIGINS, start=1):
        io.write(read(seq, LOCKED_PATH, origin=origin))

    tick = Metronome(io=io, text=_text(), clock=FakeClock(), interval=0, registry=default_registry()).tick()
    assert len({(o.conflict, o.body) for o in tick.outcomes}) == 1


def test_all_origins_produce_identical_entries(io: FakeIoFile) -> None:
    for seq, origin in enumerate(ALL_ORIGINS, start=1):
        io.write(write(seq, f"docs/{origin.value}.md", "同一份内容", origin=origin))

    tick = Metronome(io=io, text=_text(), clock=FakeClock(), interval=0, registry=default_registry()).tick()
    assert len({(e.status, e.conflict, e.content) for e in tick.entries}) == 1


def test_a_human_write_is_locked_like_a_model_write(io: FakeIoFile) -> None:
    """**人类改被锁的内容，一样被拦。**

    这是"不歧视"最容易破的地方：很容易写成"人类绕过锁"。

    ## 两个来源要**分开跑**

    不能把它们放进同一批：两条 write 同一文件会先被
    "结果互相覆盖"判成 STALE，**遮住了锁检查**。
    这是两条独立的判据，不能互相掩盖。
    """
    outcomes = []
    for origin in (Kind.HUMAN, Kind.MODEL):
        one = FakeIoFile()
        one.write(write(1, LOCKED_PATH, f"{origin.value} 改的", origin=origin))
        outcomes.append(
            Metronome(io=one, text=_text(), clock=FakeClock(), interval=0, registry=default_registry())
            .tick()
            .outcomes[0]
            .conflict
        )

    assert outcomes == [Conflict.LOCKED, Conflict.LOCKED]
    assert outcomes[0] is outcomes[1]


# --------------------------------------- 层次 3：代码里没有按来源的分支


def _src(name: str) -> str:
    root = pathlib.Path(__file__).resolve().parent.parent
    return (root / "src" / "reassay" / name).read_text(encoding="utf-8")


@pytest.mark.parametrize("mod", ["metronome.py", "record.py"])
def test_no_branch_on_origin(mod: str) -> None:
    """**静态检查**：``If`` 的条件里不许出现 ``origin``。"""
    source = _src(mod)
    for node in ast.walk(ast.parse(source)):
        if isinstance(node, ast.If):
            seg = ast.get_source_segment(source, node.test) or ""
            assert "origin" not in seg, f"{mod} 里有按来源的分支：{seg}"


def test_kind_enum_does_not_confer_privilege() -> None:
    """``Kind`` 只是标签——**不该带权限语义**。"""
    extra = {n for n in set(dir(Kind)) - set(dir(str)) if not n.startswith("__")}
    assert extra == {"HUMAN", "MODEL", "TOOL", "ENVIRONMENT"}
    for origin in ALL_ORIGINS:
        assert not hasattr(origin, "can_write")
