"""全覆盖：**把每个动词、每个分支都跑到。**

> 用户 2026-10-25：**"先写全覆盖测试(不要求完全单元)"**

这个是"补洞"文件，不是按判据组织的——它按**代码路径**组织，
把覆盖率报告里露出来的缺口逐条补掉。

判据层的测试在别的文件里。这里只保证：**没有一行代码是没人走过的。**

## 为什么"不要求完全单元"

有些东西只有在完整一拍里才有意义（例如 ``mkdir`` 之后 ``write`` 进去）。
硬拆成单元测试会写出假的用例。
"""

from __future__ import annotations

import pytest
from conftest import LOCKED_PATH, write

from myagi.io_gate import default_registry, FakeIoFile
from myagi.metronome import FakeClock, Metronome, VirtualText, handle_text_verb
from myagi.types import (
    Conflict,
    Instruction,
    InstructionVerb,
    Kind,
    Resolution,
    Status,
    Workspace,
)


def _text(**kw: object) -> VirtualText:
    return VirtualText(Workspace(name="w", paths=("docs/",), **kw))  # type: ignore[arg-type]


def _m(**kw: object) -> Metronome:
    io = kw.pop("io", None) or FakeIoFile()
    return Metronome(
        io=io,  # type: ignore[arg-type]
        text=_text(),
        clock=FakeClock(),
        interval=0,
        registry=default_registry(),
        **kw,  # type: ignore[arg-type]
    )


def _i(seq: int, verb: InstructionVerb, target: str = "docs/a.md", **arg: str) -> Instruction:
    return Instruction(
        seq=seq, verb=verb, target=target, origin=Kind.MODEL, seen_at=float(seq), arg=arg
    )


# ---------------------------------------------------- VirtualText 的零散方法


def test_fingerprint_of_a_path() -> None:
    text = _text()
    text.apply("docs/a.md", "内容")
    assert len(text.fingerprint("docs/a.md")) == 32


def test_remove_drops_the_path() -> None:
    text = _text()
    text.apply("docs/a.md", "内容")
    text.remove("docs/a.md")
    assert text.read("docs/a.md") == ""


def test_remove_of_missing_path_is_silent() -> None:
    """删不存在的路径不报错——``remove`` 是幂等的。"""
    _text().remove("docs/nope.md")


def test_exists_reports_membership() -> None:
    text = _text()
    assert text.exists("docs/a.md") is False
    text.apply("docs/a.md", "")
    assert text.exists("docs/a.md") is True


def test_exists_is_false_outside_workspace() -> None:
    assert _text().exists("src/a.py") is False


def test_last_checkpoint_tracks_history() -> None:
    text = _text()
    first = text.last_checkpoint
    text.checkpoint()
    assert text.last_checkpoint == first + 1


def test_metronome_repr() -> None:
    assert "Metronome(" in repr(_m())


# ------------------------------------------- 每个动词都要真的跑过一次


@pytest.mark.parametrize(
    ("verb", "target", "arg", "expect_changes"),
    [
        (InstructionVerb.READ, "docs/a.md", {}, False),
        (InstructionVerb.LIST, "docs", {}, False),
        (InstructionVerb.STAT, "docs/a.md", {}, False),
        (InstructionVerb.BASH, "docs", {"command": "ls"}, False),
        (InstructionVerb.WRITE, "docs/a.md", {"content": "x"}, True),
        (InstructionVerb.EDIT, "docs/a.md", {"old": "x", "new": "y"}, True),
        (InstructionVerb.MKDIR, "docs/new", {}, True),
        (InstructionVerb.REMOVE, "docs/a.md", {}, False),
        (InstructionVerb.MOVE, "docs/a.md", {"to": "docs/b.md"}, False),
        (InstructionVerb.COPY, "docs/a.md", {"to": "docs/c.md"}, True),
    ],
)
def test_every_verb_has_a_defined_summary(
    verb: InstructionVerb, target: str, arg: dict[str, str], expect_changes: bool
) -> None:
    """**每个动词都必须能被执行器处理，且摘要里带出关键信息。**

    这组是为了让"没有路径走过"变成不可能——
    以后加了新动词，这条会直接失败。
    """
    text = _text()
    text.apply("docs/a.md", "x")
    new_content, body = handle_text_verb(_i(1, verb, target, **arg), text)

    assert body.startswith(verb.value)
    assert (new_content is not None) is expect_changes


def test_stat_summary() -> None:
    _, body = handle_text_verb(_i(1, InstructionVerb.STAT, "docs/a.md"), _text())
    assert body == "stat docs/a.md"


def test_mkdir_produces_empty_content() -> None:
    new_content, body = handle_text_verb(_i(1, InstructionVerb.MKDIR, "docs/new"), _text())
    assert new_content == ""
    assert body == "mkdir docs/new"


def test_move_summary_names_the_destination() -> None:
    _, body = handle_text_verb(
        _i(1, InstructionVerb.MOVE, "docs/a.md", to="docs/b.md"), _text()
    )
    assert body == "move docs/a.md → docs/b.md"


def test_copy_reads_the_source() -> None:
    text = _text()
    text.apply("docs/a.md", "源内容")
    new_content, body = handle_text_verb(
        _i(1, InstructionVerb.COPY, "docs/a.md", to="docs/c.md"), text
    )
    assert new_content == "源内容"
    assert body == "copy docs/a.md → docs/c.md"


# ------------------------------------------------- 经节拍器走完每个动词


def test_mkdir_then_write() -> None:
    """``mkdir`` 真的会在文本区里留下一个空文件。"""
    io = FakeIoFile()
    m = _m(io=io)
    io.write(_i(1, InstructionVerb.MKDIR, "docs/new"))
    m.tick()

    assert m.text.exists("docs/new")


def test_remove_through_the_metronome() -> None:
    io = FakeIoFile()
    m = _m(io=io)
    io.write(_i(1, InstructionVerb.WRITE, "docs/tmp.md", content="临时"))
    m.tick()

    io.write(_i(2, InstructionVerb.REMOVE, "docs/tmp.md"))
    m.tick()

    assert m.text.exists("docs/tmp.md") is False


def test_move_through_the_metronome() -> None:
    io = FakeIoFile()
    m = _m(io=io)
    io.write(_i(1, InstructionVerb.WRITE, "docs/a.md", content="x"))
    m.tick()

    io.write(_i(2, InstructionVerb.MOVE, "docs/a.md", to="docs/b.md"))
    m.tick()

    assert m.text.exists("docs/a.md") is False
    assert m.text.exists("docs/b.md") is True


# -------------------------------------------- 冲突检测里的 remove / mkdir


def test_simulate_applies_remove_in_the_clone() -> None:
    """``_simulate`` 对 ``remove`` 也要真的生效。

    否则"各跑一次"看到的和原地一样，判定没有意义。
    """
    m = _m()
    m.text.apply("docs/a.md", "x")

    twin = m.text.clone()
    m._simulate(_i(1, InstructionVerb.REMOVE, "docs/a.md"), twin)

    assert twin.exists("docs/a.md") is False


def test_simulate_applies_mkdir_in_the_clone() -> None:
    m = _m()
    twin = m.text.clone()
    m._simulate(_i(1, InstructionVerb.MKDIR, "docs/new"), twin)

    assert twin.exists("docs/new") is True


def test_remove_and_write_conflict() -> None:
    """删掉 vs 写入同一路径 → 顺序不同结果不同 → 冲突。"""
    io = FakeIoFile()
    m = _m(io=io)
    m.text.apply("docs/a.md", "原")
    io.write(_i(1, InstructionVerb.REMOVE, "docs/a.md"))
    io.write(_i(2, InstructionVerb.WRITE, "docs/a.md", content="新"))

    tick = m.tick()

    assert [o.conflict for o in tick.outcomes] == [Conflict.STALE, Conflict.STALE]


# ------------------------------------------------- 可交换性检测的失败分支


def test_unrunnable_instruction_is_treated_as_possibly_conflicting() -> None:
    """执行器抛异常 → **保守判定为可能有冲突**。

    不知道它会不会影响结果时，宁可打扰人一次，也不能让它静默通过。
    """
    def boom(instruction: Instruction, text: VirtualText) -> tuple[str | None, str]:
        raise RuntimeError("执行器坏了")

    m = _m(executor=boom)
    a = _i(1, InstructionVerb.WRITE, "docs/a.md", content="甲")
    b = _i(2, InstructionVerb.WRITE, "docs/a.md", content="乙")

    assert m._overlap(a, b) is True


# ------------------------------------------------------- 路径规范化的边界


def test_un_normalisable_path_is_treated_as_possibly_intersecting() -> None:
    """规范化不了的路径（``..`` 逃出根）→ **当作可能相交**。

    快筛的目的是省代价，不是安全边界。
    拿不准的时候放过，让后面的副本对比去判。
    """
    from myagi.metronome import _may_intersect

    assert _may_intersect("../x", "docs/a.md") is True


def test_nested_paths_may_intersect() -> None:
    from myagi.metronome import _may_intersect

    assert _may_intersect("docs", "docs/a.md") is True
    assert _may_intersect("docs/a.md", "docs") is True
    assert _may_intersect("docs/a.md", "docs/b.md") is False


# --------------------------------------------- 回退：没有干净快照的分支


def test_rollback_always_finds_somewhere_to_go() -> None:
    """**回退永远有目标**——最差回到拍 0。

    上一版有过"没有可回退的干净快照"这条死路，
    现在 ``_latest_clean_tick`` 至少返回 0。
    """
    from myagi.types import Lock

    io = FakeIoFile()
    m = Metronome(
        io=io,
        text=VirtualText(
            Workspace(
                name="w",
                paths=("docs/",),
                locks=(Lock(LOCKED_PATH, "原始内容"),),
            )
        ),
        clock=FakeClock(),
        interval=0,
        registry=default_registry(),
    )
    io.write(write(1, LOCKED_PATH, "篡改"))
    tick = m.tick()

    entry = [e for e in tick.entries if e.conflict is Conflict.LOCKED][0]
    io.write(
        Instruction(
            seq=2,
            verb=InstructionVerb.RESOLVE,
            target="",
            origin=Kind.HUMAN,
            seen_at=3.0,
            arg={"entry": str(entry.seq), "resolution": Resolution.ROLLBACK.value},
        )
    )
    out = m.tick().outcomes[0]

    assert "回退到拍" in out.body
    assert "没有" not in out.body


# --------------------------------------------------------------- 记录面


def test_record_iterates() -> None:
    from myagi.record import Record

    from myagi.types import Provenance, Snapshot

    rec = Record()
    snap = Snapshot(1, "d", "w", 0)
    rec.append(
        "x",
        snapshot=snap,
        provenance=Provenance(origin=Kind.HUMAN, snapshot=snap.identity),
    )
    assert len(list(rec)) == 1


def test_record_by_status() -> None:
    from myagi.record import Record
    from myagi.types import Provenance, Snapshot

    rec = Record()
    snap = Snapshot(1, "d", "w", 0)
    rec.append(
        "x",
        snapshot=snap,
        provenance=Provenance(origin=Kind.HUMAN, snapshot=snap.identity),
    )
    assert len(rec.by_status(Status.PENDING)) == 1
    assert rec.by_status(Status.VERIFIED) == ()


# --------------------------------------------------------------- io_gate


def test_fake_io_raw_write() -> None:
    from myagi.io_gate import FakeIoFile

    io = FakeIoFile()
    io.write(_i(1, InstructionVerb.READ))
    assert [i.seq for i in io.read_instructions(0)] == [1]


def test_file_io_append_raw(tmp_path) -> None:
    from myagi.io_gate import FileIoFile

    p = tmp_path / "io.jsonl"
    p.write_text('{"kind":"meta"}\n', encoding="utf-8")
    io = FileIoFile(str(p))
    io.append_raw([{"kind": "instruction", "seq": 1}])

    assert "instruction" in p.read_text(encoding="utf-8")
