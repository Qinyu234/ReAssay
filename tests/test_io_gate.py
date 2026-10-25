"""I/O 文件面：唯一的外部接触点。"""

from __future__ import annotations

import pytest
from conftest import read, write

from myagi.io_gate import FileIoFile, FakeIoFile, IoError_, IoFile
from myagi.types import (
    Conflict,
    Instruction,
    InstructionVerb,
    Kind,
    Outcome,
)


def test_fake_satisfies_protocol(io: FakeIoFile) -> None:
    assert isinstance(io, IoFile)


def test_read_returns_only_new_instructions(io: FakeIoFile) -> None:
    for s in (1, 2, 3):
        io.write(read(s))
    assert [i.seq for i in io.read_instructions(0)] == [1, 2, 3]
    assert [i.seq for i in io.read_instructions(2)] == [3]
    assert io.read_instructions(3) == []


def test_read_does_not_consume(io: FakeIoFile) -> None:
    """**只读，不改状态。** 消费位置由快照持有——这样同一份文件可重放。"""
    io.write(read(1))
    a = io.read_instructions(0)
    b = io.read_instructions(0)
    assert [i.seq for i in a] == [i.seq for i in b] == [1]


def test_outcomes_are_appended(io: FakeIoFile) -> None:
    io.append_outcome(
        Outcome(instruction_seq=1, verb=InstructionVerb.READ, conflict=Conflict.NONE)
    )
    assert len(io.outcomes) == 1


def test_fingerprint_changes_only_when_file_changes(io: FakeIoFile) -> None:
    """**指纹就是"有没有变更"的判据。**"""
    base = io.fingerprint()
    assert io.fingerprint() == base

    io.write(read(1))
    after_instruction = io.fingerprint()
    assert after_instruction != base

    io.append_outcome(
        Outcome(instruction_seq=1, verb=InstructionVerb.READ, conflict=Conflict.NONE)
    )
    assert io.fingerprint() != after_instruction


# ------------------------------------------------------- 真实文件实现


def test_file_io_round_trips(tmp_path) -> None:
    """真实文件：写指令 → 读回来 → 写结果 → 读回来。"""
    p = tmp_path / "io.jsonl"
    p.write_text('{"kind":"meta","workspace":"myagi"}\n', encoding="utf-8")

    import json

    with p.open("a", encoding="utf-8") as fh:
        fh.write(
            json.dumps(
                {
                    "kind": "instruction",
                    "seq": 1,
                    "verb": "read",
                    "target": "docs/a.md",
                    "origin": "model",
                    "arg": {},
                }
            )
            + "\n"
        )

    io = FileIoFile(str(p))
    got = io.read_instructions(0)
    assert [i.seq for i in got] == [1]
    assert got[0].origin is Kind.MODEL
    assert got[0].verb is InstructionVerb.READ

    io.append_outcome(
        Outcome(instruction_seq=1, verb=InstructionVerb.READ, conflict=Conflict.NONE, body="x")
    )
    # 写完结果，再读指令不受影响（行式格式的好处）
    assert [i.seq for i in io.read_instructions(0)] == [1]


def test_missing_file_is_an_explicit_error(tmp_path) -> None:
    io = FileIoFile(str(tmp_path / "nope.jsonl"))
    with pytest.raises(IoError_, match="不存在"):
        io.fingerprint()


def test_bad_json_names_the_line(tmp_path) -> None:
    p = tmp_path / "bad.jsonl"
    p.write_text('{"kind":"meta"}\nnot json\n', encoding="utf-8")
    io = FileIoFile(str(p))
    with pytest.raises(IoError_, match=r"bad\.jsonl:2"):
        io.read_instructions(0)


def test_instruction_round_trips_through_json() -> None:
    i = Instruction(
        seq=3,
        verb=InstructionVerb.EDIT,
        target="docs/a.md",
        origin=Kind.TOOL,
        arg={"old": "x", "new": "y"},
    )
    assert Instruction.from_json(i.to_json()).to_json() == i.to_json()
