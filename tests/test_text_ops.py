"""判据：**操作文本——指令动词与执行。**

> 用户 2026-10-25：**"下一步考虑操作文本。"**
> **"最小功能是图灵机，也就是读，写。只考虑这两个相关，因为其他功能可以用这个组合出来。"**（2026-10-27）

测两件事：每个动词的语义，以及执行器**可替换**。
"""

from __future__ import annotations

import json

import pytest
from conftest import read, write

from reassay.io_gate import default_registry, FakeIoFile
from reassay.metronome import FakeClock, Metronome, VirtualText, handle_text_verb
from reassay.types import Instruction, InstructionVerb, Kind, Workspace


def _text() -> VirtualText:
    return VirtualText(Workspace(name="reassay", paths=("docs/",)))


# ------------------------------------------------------ 只有读写两个动词


def test_verb_set_is_exactly_read_and_write() -> None:
    """**最小功能是图灵机，也就是读，写**（用户 2026-10-27）。

    **不预先扩容**——多一个动词就多一条"能不能做"的判定路径。
    其余文件操作从这两个组合出来，不是单独实现的。
    """
    assert {v.value for v in InstructionVerb} == {"read", "write"}


# ------------------------------------------------------ 每个动词的语义


def test_read_does_not_change_the_world() -> None:
    new_content, body = handle_text_verb(read(1, "docs/a.md"), _text())
    assert new_content is None
    assert body == "read docs/a.md"


def test_write_returns_the_given_content() -> None:
    new_content, body = handle_text_verb(write(1, "docs/a.md", "内容"), _text())
    assert new_content == "内容"
    assert body == "write docs/a.md"


def test_write_uses_the_content_argument() -> None:
    i = Instruction(
        seq=1,
        verb=InstructionVerb.WRITE,
        target="docs/a.md",
        origin=Kind.HUMAN,
        seen_at=0.0,
        arg={"content": "正确的内容", "other": "干扰项"},
    )
    new_content, _ = handle_text_verb(i, _text())
    assert new_content == "正确的内容"


def test_write_without_content_writes_empty() -> None:
    i = Instruction(
        seq=1,
        verb=InstructionVerb.WRITE,
        target="docs/a.md",
        origin=Kind.HUMAN,
        seen_at=0.0,
    )
    assert handle_text_verb(i, _text())[0] == ""


def test_unknown_verb_is_refused() -> None:
    """**不认识的动词直接抛**——静默吞掉会让"没执行"看起来像"执行了但没变"（H3）。"""
    fake = Instruction(
        seq=1,
        verb=InstructionVerb.READ,
        target="docs/a.md",
        origin=Kind.HUMAN,
        seen_at=0.0,
    )
    object.__setattr__(fake, "verb", "teleport")
    with pytest.raises(ValueError, match="未知动词"):
        handle_text_verb(fake, _text())

# ------------------------------------------------------ 经节拍器执行


def test_write_visible_in_text(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(write(1, "docs/a.md", "写进去的"))
    metronome.tick()
    assert metronome.text.read("docs/a.md") == "写进去的"


def test_outcome_carries_fingerprint_and_text(
    metronome: Metronome, io: FakeIoFile
) -> None:
    io.write(write(1, "docs/a.md", "内容"))
    o = metronome.tick().outcomes[0]
    assert o.content is not None and len(o.content) == 32
    assert o.new_content == "内容"


def test_failed_write_has_no_fingerprint(
    metronome: Metronome, io: FakeIoFile
) -> None:
    io.write(write(1, "src/nope.py", "x"))
    o = metronome.tick().outcomes[0]
    assert o.content is None
    assert o.new_content == "x"


def test_executor_is_injectable(io: FakeIoFile) -> None:
    """**"怎么执行"属于具体环境，不属于时序。**"""
    seen: list[int] = []

    def custom(instruction: Instruction, text: VirtualText) -> tuple[str | None, str]:
        seen.append(instruction.seq)
        return "自定义结果", f"custom {instruction.seq}"

    io.write(write(1, "docs/a.md", "x"))
    m = Metronome(io=io, text=_text(), executor=custom, clock=FakeClock(), interval=0, registry=default_registry())
    tick = m.tick()

    assert seen == [1]
    assert tick.outcomes[0].new_content == "自定义结果"


def test_apply_only_when_no_conflict(
    metronome: Metronome, io: FakeIoFile, text: VirtualText
) -> None:
    """**冲突时不调用 ``apply``，正常时调用。**"""
    from conftest import LOCKED_CONTENT, LOCKED_PATH

    io.write(write(1, "docs/ok.md", "会生效", seen_at=1.0))
    io.write(write(2, LOCKED_PATH, "会冲突", seen_at=2.0))
    metronome.tick()

    assert text.read("docs/ok.md") == "会生效"
    assert text.read(LOCKED_PATH) == LOCKED_CONTENT


# ------------------------------------------------------ 真实文件


def test_file_io_reads_instructions_from_disk(tmp_path) -> None:
    from reassay.io_gate import FileIoFile

    p = tmp_path / "io.jsonl"
    p.write_text('{"kind":"meta","workspace":"demo"}\n', encoding="utf-8")
    with p.open("a", encoding="utf-8") as fh:
        fh.write(
            json.dumps(
                {
                    "kind": "instruction",
                    "seq": 1,
                    "verb": "write",
                    "target": "docs/a.md",
                    "origin": "model",
                    "seen_at": 5.0,
                    "arg": {"content": "来自磁盘"},
                },
                ensure_ascii=False,
            )
            + "\n"
        )

    io = FileIoFile(str(p))
    m = Metronome(io=io, text=_text(), clock=FakeClock(), interval=0, registry=default_registry())
    m.tick()

    assert m.text.read("docs/a.md") == "来自磁盘"


def test_appended_outcome_is_a_complete_json_line(tmp_path) -> None:
    """**写回的行必须能被原样读回。**"""
    from reassay.io_gate import FileIoFile
    from reassay.types import Conflict, Outcome

    p = tmp_path / "io.jsonl"
    p.write_text('{"kind":"meta"}\n', encoding="utf-8")
    io = FileIoFile(str(p))

    io.append_outcome(
        Outcome(
            instruction_seq=7,
            verb=InstructionVerb.WRITE,
            conflict=Conflict.LOCKED,
            body="write docs/a.md",
            content="指纹",
            new_content="原文",
        )
    )

    lines = p.read_text(encoding="utf-8").splitlines()
    assert len(lines) == 2
    row = json.loads(lines[1])
    assert row["kind"] == "outcome"
    assert row["instruction_seq"] == 7
    assert row["verb"] == "write"
    assert row["conflict"] == "locked"
    assert row["body"] == "write docs/a.md"
    assert row["content"] == "指纹"
    assert row["new_content"] == "原文"


def test_appended_outcome_round_trips(tmp_path) -> None:
    from reassay.io_gate import FileIoFile
    from reassay.types import Conflict, Outcome

    p = tmp_path / "io.jsonl"
    p.write_text('{"kind":"meta"}\n', encoding="utf-8")
    io = FileIoFile(str(p))

    original = Outcome(
        instruction_seq=1, verb=InstructionVerb.READ, conflict=Conflict.NONE, body="x"
    )
    io.append_outcome(original)

    rows = [json.loads(l) for l in p.read_text(encoding="utf-8").splitlines()]
    assert Outcome.from_json(rows[-1]) == original


def test_appending_does_not_disturb_existing_lines(tmp_path) -> None:
    """**追加**不改前面的行——行式格式的全部意义。"""
    from reassay.io_gate import FileIoFile
    from reassay.types import Conflict, Outcome

    p = tmp_path / "io.jsonl"
    p.write_text('{"kind":"meta"}\n', encoding="utf-8")
    io = FileIoFile(str(p))

    o = Outcome(instruction_seq=1, verb=InstructionVerb.READ, conflict=Conflict.NONE)
    io.append_outcome(o)
    first = p.read_text(encoding="utf-8")
    io.append_outcome(o)

    assert p.read_text(encoding="utf-8").startswith(first)
    assert len(p.read_text(encoding="utf-8").splitlines()) == 3


def test_bad_json_names_the_line(tmp_path) -> None:
    from reassay.io_gate import FileIoFile, IoError_

    p = tmp_path / "bad.jsonl"
    p.write_text('{"kind":"meta"}\nnot json\n', encoding="utf-8")
    with pytest.raises(IoError_, match=r"bad\.jsonl:2"):
        FileIoFile(str(p)).read_instructions(0)


def test_missing_file_is_explicit(tmp_path) -> None:
    from reassay.io_gate import FileIoFile, IoError_

    with pytest.raises(IoError_, match="不存在"):
        FileIoFile(str(tmp_path / "nope.jsonl")).fingerprint()


def test_instruction_round_trips() -> None:
    i = Instruction(
        seq=3,
        verb=InstructionVerb.WRITE,
        target="docs/a.md",
        origin=Kind.TOOL,
        seen_at=12.5,
        user_id="alice",
        arg={"content": "y"},
    )
    assert Instruction.from_json(i.to_json()).to_json() == i.to_json()
