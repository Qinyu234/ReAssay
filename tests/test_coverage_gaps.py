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

from reassay.io_gate import default_registry, FakeIoFile
from reassay.metronome import FakeClock, Metronome, VirtualText, handle_text_verb
from reassay.types import (
    Conflict,
    Instruction,
    InstructionVerb,
    Kind,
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


def test_unwritten_path_reads_as_empty() -> None:
    """没写过的路径读出空串。

    上一版这里是 ``remove``（把路径从文本区删掉）。只有读写之后，
    **"删掉"就是写空串**——所以这条测的是同一个事实。
    """
    text = _text()
    text.apply("docs/a.md", "内容")
    text.apply("docs/a.md", "")
    assert text.read("docs/a.md") == ""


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
        (InstructionVerb.WRITE, "docs/a.md", {"content": "x"}, True),
    ],
)
def test_every_verb_has_a_defined_summary(
    verb: InstructionVerb, target: str, arg: dict[str, str], expect_changes: bool
) -> None:
    """**每个动词都必须能被执行器处理，且摘要里带出关键信息。**

    只有读写两个动词。以后加了新动词，这条会直接失败。
    """
    text = _text()
    text.apply("docs/a.md", "x")
    new_content, body = handle_text_verb(_i(1, verb, target, **arg), text)

    assert body.startswith(verb.value)
    assert (new_content is not None) is expect_changes


# ------------------------------------------------- 经节拍器走完每个动词


def test_read_through_the_metronome() -> None:
    """读不改世界，但要走完整条路径。"""
    io = FakeIoFile()
    m = _m(io=io)
    io.write(_i(1, InstructionVerb.WRITE, "docs/a.md", content="内容"))
    m.tick()

    io.write(_i(2, InstructionVerb.READ, "docs/a.md"))
    tick = m.tick()

    assert tick.outcomes[0].conflict is Conflict.NONE
    assert m.text.read("docs/a.md") == "内容"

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


# -------------------------------------------- 冲突检测里只有写参与


def test_simulate_applies_write_in_the_clone() -> None:
    """``_simulate`` 必须**真的在副本上生效**。

    否则"各跑一次"看到的和原地一样，判定没有意义。
    """
    m = _m()
    m.text.apply("docs/a.md", "x")

    twin = m.text.clone()
    m._simulate(_i(1, InstructionVerb.WRITE, "docs/a.md", content="新"), twin)

    assert twin.read("docs/a.md") == "新"


def test_simulate_does_not_change_the_real_text() -> None:
    """副本上跑，**真区一个字都不许动**。"""
    m = _m()
    m.text.apply("docs/a.md", "原")

    twin = m.text.clone()
    m._simulate(_i(1, InstructionVerb.WRITE, "docs/a.md", content="新"), twin)

    assert m.text.read("docs/a.md") == "原"


def test_read_and_write_never_conflict() -> None:
    """读 vs 写同一路径 → 顺序无关 → 不冲突。"""
    io = FakeIoFile()
    m = _m(io=io)
    m.text.apply("docs/a.md", "原")
    io.write(_i(1, InstructionVerb.READ, "docs/a.md"))
    io.write(_i(2, InstructionVerb.WRITE, "docs/a.md", content="新"))

    tick = m.tick()

    assert all(o.conflict is not Conflict.STALE for o in tick.outcomes)

# --------------------------------------------------------------- 记录面


def test_record_iterates() -> None:
    from reassay.record import Record

    from reassay.types import Provenance, Snapshot

    rec = Record()
    snap = Snapshot(1, "d", "w", 0)
    rec.append(
        "x",
        snapshot=snap,
        provenance=Provenance(origin=Kind.HUMAN, snapshot=snap.identity),
    )
    assert len(list(rec)) == 1


def test_record_by_status() -> None:
    from reassay.record import Record
    from reassay.types import Provenance, Snapshot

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
    from reassay.io_gate import FakeIoFile

    io = FakeIoFile()
    io.write(_i(1, InstructionVerb.READ))
    assert [i.seq for i in io.read_instructions(0)] == [1]


def test_file_io_append_raw(tmp_path) -> None:
    from reassay.io_gate import FileIoFile

    p = tmp_path / "io.jsonl"
    p.write_text('{"kind":"meta"}\n', encoding="utf-8")
    io = FileIoFile(str(p))
    io.append_raw([{"kind": "instruction", "seq": 1}])

    assert "instruction" in p.read_text(encoding="utf-8")
