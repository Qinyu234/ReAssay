"""判据：**操作文本——指令动词与执行。**

> 用户 2026-10-25：**"下一步考虑操作文本。"**
> **"有点像虚拟机的样子。"**

指令是**对文本的操作**。这个文件测两件事：

1. 每个动词的语义（READ 不改世界、WRITE 改、EDIT 替换……）
2. 执行器是**可替换的**——"怎么执行"属于具体环境，不属于时序

**不预先扩容动词**：每加一个动词就多一条需要判定"能不能做"的路径。
"""

from __future__ import annotations

import json

import pytest
from conftest import edit, list_, read, write

from myagi.io_gate import FakeIoFile
from myagi.metronome import Metronome, VirtualText, handle_text_verb
from myagi.types import (
    Instruction,
    InstructionVerb,
    Kind,
    Lock,
    Workspace,
)


# ------------------------------------------------------ 动词的语义


def test_read_does_not_change_the_world() -> None:
    new_content, body = handle_text_verb(read(1, "docs/a.md"))
    assert new_content is None
    assert body == "read docs/a.md"


def test_list_does_not_change_the_world() -> None:
    new_content, body = handle_text_verb(list_(1, "docs"))
    assert new_content is None
    assert body == "list docs"


def test_write_returns_the_given_content() -> None:
    new_content, body = handle_text_verb(write(1, "docs/a.md", "内容"))
    assert new_content == "内容"
    assert body == "write docs/a.md"


def test_edit_returns_the_new_text() -> None:
    new_content, body = handle_text_verb(edit(1, "docs/a.md", "旧", "新"))
    assert new_content == "新"
    assert body == "edit docs/a.md ('旧' → '新')"


def test_read_keeps_the_target_verbatim() -> None:
    """目标路径**原样**出现在摘要里，不被改写。"""
    _, body = handle_text_verb(read(1, "docs/sub/文件名.md"))
    assert body == "read docs/sub/文件名.md"


def test_write_uses_the_content_argument_not_something_else() -> None:
    """``WRITE`` 取的是 ``arg["content"]``——不是别的字段。"""
    i = Instruction(
        seq=1,
        verb=InstructionVerb.WRITE,
        target="docs/a.md",
        origin=Kind.HUMAN,
        arg={"content": "正确的内容", "other": "干扰项"},
    )
    new_content, _ = handle_text_verb(i)
    assert new_content == "正确的内容"


def test_write_without_content_writes_empty() -> None:
    i = Instruction(
        seq=1, verb=InstructionVerb.WRITE, target="docs/a.md", origin=Kind.HUMAN
    )
    new_content, _ = handle_text_verb(i)
    assert new_content == ""


def test_edit_takes_new_not_old() -> None:
    """``EDIT`` 返回的是 ``new``，不是 ``old``，也不拼接。"""
    new_content, _ = handle_text_verb(edit(1, "docs/a.md", "甲", "乙"))
    assert new_content == "乙"


def test_edit_without_args_is_empty() -> None:
    i = Instruction(
        seq=1, verb=InstructionVerb.EDIT, target="docs/a.md", origin=Kind.HUMAN
    )
    new_content, _ = handle_text_verb(i)
    assert new_content == ""


def test_resolve_summary_names_entry_and_resolution() -> None:
    from conftest import resolve as mk_resolve

    from myagi.types import Resolution

    new_content, body = handle_text_verb(mk_resolve(5, 3, Resolution.BASELINE))
    assert new_content is None
    assert body == "resolve 3 as baseline"


def test_unknown_verb_is_refused() -> None:
    """没有执行器认识的动词 → 明确报错，不猜。"""
    fake = Instruction(
        seq=1, verb=InstructionVerb.READ, target="docs/a.md", origin=Kind.HUMAN
    )
    object.__setattr__(fake, "verb", "teleport")
    with pytest.raises(ValueError, match="未知动词"):
        handle_text_verb(fake)


def test_verb_set_is_exactly_what_we_designed() -> None:
    """**不预先扩容。** 动词集合就是这五个。

    每加一个动词就多一条"能不能做"的判定路径。
    要加，先回来讨论。
    """
    assert {v.value for v in InstructionVerb} == {
        "read",
        "list",
        "write",
        "edit",
        "resolve",
    }


# ------------------------------------------------------ 经节拍器执行


def test_write_visible_in_text(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(write(1, "docs/a.md", "写进去的"))
    metronome.tick()
    assert metronome._text.read("docs/a.md") == "写进去的"


def test_read_leaves_text_alone(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(write(1, "docs/a.md", "原有"))
    metronome.tick()
    io.write(read(2, "docs/a.md"))
    metronome.tick()
    assert metronome._text.read("docs/a.md") == "原有"


def test_outcome_records_content_fingerprint(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """``Outcome.content`` 是**指纹**，不是内容。"""
    io.write(write(1, "docs/a.md", "内容"))
    tick = metronome.tick()
    assert tick.outcomes[0].content is not None
    assert len(tick.outcomes[0].content) == 32


def test_outcome_records_content_text_too(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """``Outcome.new_content`` 是**原文**——baseline 要靠它重放。"""
    io.write(write(1, "docs/a.md", "内容"))
    tick = metronome.tick()
    assert tick.outcomes[0].new_content == "内容"


def test_failed_write_has_no_content(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(write(1, "src/nope.py", "x"))
    tick = metronome.tick()
    assert tick.outcomes[0].content is None
    assert tick.outcomes[0].new_content == "x"


# ------------------------------------------------------ 执行器可替换


def test_executor_is_injectable(io: FakeIoFile) -> None:
    """**"怎么执行"属于具体环境，不属于时序。**

    换一个执行器，节拍器的时序行为完全不变。
    """
    seen: list[int] = []

    def custom(instruction: Instruction) -> tuple[str | None, str]:
        seen.append(instruction.seq)
        return "自定义结果", f"custom {instruction.seq}"

    io.write(write(1, "docs/a.md", "x"))
    m = Metronome(io=io, text=_text(), executor=custom)
    tick = m.tick()

    assert seen == [1]
    assert tick.outcomes[0].new_content == "自定义结果"


# ----------------------------------------- _execute 的三个判定点


def test_apply_is_called_only_when_there_is_no_conflict(
    metronome: Metronome, io: FakeIoFile, text: VirtualText
) -> None:
    """**冲突时不调用 ``apply``，正常时调用。**

    mutation 报告：``_execute`` 有 8 个存活变体，核心就是
    ``if conflict is Conflict.NONE`` 这个判断。要杀掉它，
    必须在**两种情形**下都验证文本区的最终内容。
    """
    io.write(write(1, "docs/ok.md", "会生效"))
    io.write(write(2, "docs/principles.md", "会冲突"))
    metronome.tick()

    from conftest import LOCKED_CONTENT

    assert text.read("docs/ok.md") == "会生效"          # apply 被调用了
    assert text.read("docs/principles.md") == LOCKED_CONTENT  # apply 没被调用


def test_non_writing_verb_never_calls_apply(
    metronome: Metronome, io: FakeIoFile, text: VirtualText
) -> None:
    """``READ`` 返回 ``None`` 新内容 → **不碰文本区**。"""
    io.write(write(1, "docs/a.md", "原有"))
    metronome.tick()
    io.write(read(2, "docs/a.md"))
    metronome.tick()
    assert text.read("docs/a.md") == "原有"


def test_outcome_conflict_is_recorded_per_instruction(
    io: FakeIoFile,
) -> None:
    """同一拍里不同指令的 conflict 分别记录，不混。"""
    from myagi.types import Conflict

    io.write(write(1, "docs/ok.md", "好"))
    io.write(write(2, "docs/principles.md", "坏"))
    m = Metronome(io=io, text=_text_with_lock())
    tick = m.tick()

    assert [o.conflict for o in tick.outcomes] == [Conflict.NONE, Conflict.LOCKED]


# ------------------------------------------------------ 真实文件


def test_file_io_reads_instructions_from_disk(tmp_path) -> None:
    from myagi.io_gate import FileIoFile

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
                    "arg": {"content": "来自磁盘"},
                }
            )
            + "\n"
        )

    io = FileIoFile(str(p))
    m = Metronome(io=io, text=_text())
    m.tick()

    assert m._text.read("docs/a.md") == "来自磁盘"
    assert [i.seq for i in io.read_instructions(0)] == [1]


def test_file_io_writes_outcomes_back(tmp_path) -> None:
    """结果**回到同一个文件**（用户："调用快照也走这个面"）。"""
    from myagi.io_gate import FileIoFile

    p = tmp_path / "io.jsonl"
    p.write_text('{"kind":"meta"}\n', encoding="utf-8")
    io = FileIoFile(str(p))

    io.append_outcome(_outcome())
    text = p.read_text(encoding="utf-8")
    assert "outcome" in text


def test_appended_outcome_is_a_complete_json_line(tmp_path) -> None:
    """**写回的行必须能被原样读回。**

    mutation 报告：``append_outcome`` 有 12 个存活变体——
    因为测试只查了 ``"outcome" in text``，那对"写了什么"几乎不约束。

    这里断言**逐字段**：写进去的每一个字段都能在文件里找到，
    并且整行是合法 JSON。
    """
    import json

    from myagi.io_gate import FileIoFile
    from myagi.types import Conflict, Outcome

    p = tmp_path / "io.jsonl"
    p.write_text('{"kind":"meta"}\n', encoding="utf-8")
    io = FileIoFile(str(p))

    outcome = Outcome(
        instruction_seq=7,
        verb=InstructionVerb.WRITE,
        conflict=Conflict.LOCKED,
        body="write docs/a.md",
        content="指纹",
        new_content="原文",
    )
    io.append_outcome(outcome)

    lines = p.read_text(encoding="utf-8").splitlines()
    assert len(lines) == 2                     # meta + 一行结果

    row = json.loads(lines[1])
    assert row["kind"] == "outcome"
    assert row["instruction_seq"] == 7
    assert row["verb"] == "write"
    assert row["conflict"] == "locked"
    assert row["body"] == "write docs/a.md"
    assert row["content"] == "指纹"
    assert row["new_content"] == "原文"


def test_appended_outcome_can_be_parsed_back(tmp_path) -> None:
    """写出去的结果能被 ``Outcome.from_json`` 还原——否则"写回"没有意义。"""
    import json

    from myagi.io_gate import FileIoFile
    from myagi.types import Conflict, Outcome

    p = tmp_path / "io.jsonl"
    p.write_text('{"kind":"meta"}\n', encoding="utf-8")
    io = FileIoFile(str(p))

    original = _outcome()
    io.append_outcome(original)

    rows = [json.loads(l) for l in p.read_text(encoding="utf-8").splitlines()]
    restored = Outcome.from_json(rows[-1])
    assert restored == original


def test_appending_does_not_disturb_existing_lines(tmp_path) -> None:
    """**追加**不改前面的行——行式格式的全部意义。

    换成"读全文、改、写回"的实现，一行的坏数据会毁掉整个文件。
    """
    from myagi.io_gate import FileIoFile

    p = tmp_path / "io.jsonl"
    p.write_text('{"kind":"meta"}\n', encoding="utf-8")
    io = FileIoFile(str(p))

    io.append_outcome(_outcome())
    first = p.read_text(encoding="utf-8")
    io.append_outcome(_outcome())

    assert p.read_text(encoding="utf-8").startswith(first)


def test_appended_line_ends_with_newline(tmp_path) -> None:
    """每行以换行结尾——否则下一次追加会粘在同一行上。"""
    from myagi.io_gate import FileIoFile

    p = tmp_path / "io.jsonl"
    p.write_text('{"kind":"meta"}\n', encoding="utf-8")
    io = FileIoFile(str(p))
    io.append_outcome(_outcome())
    io.append_outcome(_outcome())

    lines = p.read_text(encoding="utf-8").splitlines()
    assert len(lines) == 3     # meta + 两行，说明没粘在一起


def test_bad_json_names_the_line(tmp_path) -> None:
    from myagi.io_gate import FileIoFile, IoError_

    p = tmp_path / "bad.jsonl"
    p.write_text('{"kind":"meta"}\nnot json\n', encoding="utf-8")
    with pytest.raises(IoError_, match=r"bad\.jsonl:2"):
        FileIoFile(str(p)).read_instructions(0)


def test_missing_file_is_explicit(tmp_path) -> None:
    from myagi.io_gate import FileIoFile, IoError_

    with pytest.raises(IoError_, match="不存在"):
        FileIoFile(str(tmp_path / "nope.jsonl")).fingerprint()


# ------------------------------------------------------ 序列化往返


def test_instruction_round_trips() -> None:
    i = Instruction(
        seq=3,
        verb=InstructionVerb.EDIT,
        target="docs/a.md",
        origin=Kind.TOOL,
        arg={"old": "x", "new": "y"},
    )
    assert Instruction.from_json(i.to_json()).to_json() == i.to_json()


def test_outcome_round_trips() -> None:
    from myagi.types import Conflict, Outcome

    o = Outcome(
        instruction_seq=1,
        verb=InstructionVerb.WRITE,
        conflict=Conflict.NONE,
        body="write docs/a.md",
        content="abc",
        new_content="原文",
    )
    assert Outcome.from_json(o.to_json()).to_json() == o.to_json()


def _text() -> VirtualText:
    return VirtualText(Workspace(name="myagi", paths=("docs/",)))


def _text_with_lock() -> VirtualText:
    return VirtualText(
        Workspace(
            name="myagi",
            paths=("docs/",),
            locks=(Lock(path="docs/principles.md", content="原始内容"),),
        )
    )


def _outcome():
    from myagi.types import Conflict, Outcome

    return Outcome(
        instruction_seq=1, verb=InstructionVerb.READ, conflict=Conflict.NONE, body="x"
    )
