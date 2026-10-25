"""**mutation 第六批**：`_execute` 的**正常路径**分支。

## 为什么前几批没杀掉

`_execute` 有五个 return，代表五条出口：

| # | 出口 | 第二批覆盖了吗 |
|---|---|---|
| 1 | 撞锁 → ``LOCKED`` | ✅ |
| 2 | 范围外 → ``OUT_OF_SCOPE`` | ✅ |
| 3 | ``REMOVE`` 生效 | ❌ |
| 4 | ``MOVE`` 生效 | ❌ |
| 5 | 其余不变 / 写入 | ❌ |

存活变体全在 **3、4、5** 上——把它们的 ``instruction_seq`` / ``verb`` / ``body``
改成 ``None`` 或删掉，测试全绿。

这说明一件事，**比变体本身更重要**：

> 现有测试只在**出错**时候查结果的字段，
> **成功**时只查"文本变了没有"。

"成功时结果长什么样"从没被断言过。而 I/O 文件里写回去的，
**正是这个结果**——前端读的就是它。
"""

from __future__ import annotations

import pytest

from myagi.io_gate import default_registry, FakeIoFile
from myagi.metronome import FakeClock, Metronome, VirtualText
from myagi.types import (
    Conflict,
    Instruction,
    InstructionVerb,
    Kind,
    Lock,
    Workspace,
    digest,
)


def _ws(locks: tuple[Lock, ...] = ()) -> Workspace:
    return Workspace(name="w", paths=("docs/",), locks=locks)


def _ins(
    verb: InstructionVerb,
    target: str,
    arg: dict[str, str] | None = None,
    seq: int = 1,
) -> Instruction:
    return Instruction(
        seq=seq,
        verb=verb,
        target=target,
        origin=Kind.MODEL,
        seen_at=1.0,
        arg=arg if arg is not None else {},
    )


def _m(locks: tuple[Lock, ...] = (), text: VirtualText | None = None) -> Metronome:
    return Metronome(
        io=FakeIoFile(),
        text=text if text is not None else VirtualText(_ws(locks)),
        clock=FakeClock(0.0),
        interval=0.0,
        registry=default_registry(),
    )


def _assert_success_identity(outcome, instruction) -> None:
    """**成功出口的身份也必须完整。**"""
    assert outcome.instruction_seq == instruction.seq
    assert outcome.verb is instruction.verb
    assert outcome.conflict is Conflict.NONE
    assert outcome.body, "成功路径也要有可读的正文，不能是 None"


# ============================================ 出口 3：REMOVE


class TestRemoveOutcome:
    """杀 ``_execute__mutmut_{42,43,44,45,49}``。"""

    def test_remove_keeps_identity(self) -> None:
        text = VirtualText(_ws())
        text.apply("docs/a.md", "内容")
        ins = _ins(InstructionVerb.REMOVE, "docs/a.md")
        outcome = _m(text=text)._execute(ins, None)  # type: ignore[arg-type]

        _assert_success_identity(outcome, ins)
        assert "docs/a.md" not in text.snapshot_state(), "remove 必须真的删掉"

    def test_remove_body_names_verb_and_target(self) -> None:
        text = VirtualText(_ws())
        text.apply("docs/a.md", "x")
        ins = _ins(InstructionVerb.REMOVE, "docs/a.md")
        outcome = _m(text=text)._execute(ins, None)  # type: ignore[arg-type]
        assert outcome.body == "remove docs/a.md"


# ============================================ 出口 4：MOVE


class TestMoveOutcome:
    """杀 ``_execute__mutmut_{52,31,33,36}``。"""

    def test_move_keeps_identity(self) -> None:
        text = VirtualText(_ws())
        text.apply("docs/a.md", "内容")
        ins = _ins(InstructionVerb.MOVE, "docs/a.md", {"to": "docs/b.md"})
        outcome = _m(text=text)._execute(ins, None)  # type: ignore[arg-type]

        _assert_success_identity(outcome, ins)
        assert text.read("docs/b.md") == "内容"
        assert "docs/a.md" not in text.snapshot_state()

    def test_move_without_to_does_nothing(self) -> None:
        """``to`` 缺省是 ``""``——**不是 ``None``／``"XXXX"``**。

        ``""`` 不在工作区里，所以 move 什么也不做，**且不崩**。
        变异体给 ``None`` 时 ``workspace.contains(None)`` 会崩。
        """
        text = VirtualText(_ws())
        text.apply("docs/a.md", "内容")
        ins = _ins(InstructionVerb.MOVE, "docs/a.md")
        outcome = _m(text=text)._execute(ins, None)  # type: ignore[arg-type]

        _assert_success_identity(outcome, ins)
        assert text.read("docs/a.md") == "内容", "没给目标就不该动"

    def test_move_to_outside_workspace_does_nothing(self) -> None:
        """目标在工作区外 → 不搬，**但也不报错**（返回 NONE）。"""
        text = VirtualText(_ws())
        text.apply("docs/a.md", "内容")
        ins = _ins(InstructionVerb.MOVE, "docs/a.md", {"to": "etc/passwd"})
        outcome = _m(text=text)._execute(ins, None)  # type: ignore[arg-type]

        _assert_success_identity(outcome, ins)
        assert text.read("docs/a.md") == "内容"


# ============================================ 出口 5：世界不变


class TestNoChangeOutcome:
    """杀 ``_execute__mutmut_{69,70,72,78}``。

    ``new_content is None`` 表示"世界不变"——
    ``read`` / ``list`` / ``stat`` / ``bash`` 走这条。
    """

    @pytest.mark.parametrize(
        "verb,target",
        [
            (InstructionVerb.READ, "docs/a.md"),
            (InstructionVerb.LIST, "docs"),
            (InstructionVerb.STAT, "docs/a.md"),
        ],
    )
    def test_world_unchanged_keeps_identity(
        self, verb: InstructionVerb, target: str
    ) -> None:
        text = VirtualText(_ws())
        text.apply("docs/a.md", "内容")
        before = text.snapshot_state()

        ins = _ins(verb, target)
        outcome = _m(text=text)._execute(ins, None)  # type: ignore[arg-type]

        _assert_success_identity(outcome, ins)
        assert text.snapshot_state() == before, "这些动词不该改世界"

    def test_bash_without_executor_does_not_run(self) -> None:
        """默认执行器**只记录** ``bash``，不真的跑。

        ## 目标必须是工作区**内部的具体路径**

        ``bash`` 是触碰型动词，先过 ``check_touch``。
        目标写 ``"docs"``（目录本身）会落到 ``OUT_OF_SCOPE``——
        因为工作区的 ``paths`` 是 ``("docs/",)``，前缀要求 ``docs/`` 开头。

        那条路径是对的（判据：不碰范围外的东西），
        但这里要测的是**成功出口**，所以目标要选在范围内。
        """
        text = VirtualText(_ws())
        before = text.snapshot_state()
        ins = _ins(InstructionVerb.BASH, "docs/a.md", {"command": "rm -rf docs"})
        outcome = _m(text=text)._execute(ins, None)  # type: ignore[arg-type]

        _assert_success_identity(outcome, ins)
        assert text.snapshot_state() == before
        assert outcome.body == "bash rm -rf docs"


# ============================================ 出口 5b：真的写入


class TestWriteOutcome:
    """杀 ``_execute__mutmut_{83}``：``content`` 必须是**新内容**的指纹。"""

    def test_write_records_content_digest(self) -> None:
        """``content=digest(new_content)``，不是 ``digest(None)``。"""
        text = VirtualText(_ws())
        ins = _ins(InstructionVerb.WRITE, "docs/a.md", {"content": "新内容"})
        outcome = _m(text=text)._execute(ins, None)  # type: ignore[arg-type]

        _assert_success_identity(outcome, ins)
        assert outcome.content == digest("新内容")
        assert outcome.new_content == "新内容"
        assert text.read("docs/a.md") == "新内容"

    def test_locked_write_has_no_content_digest(self) -> None:
        """冲突时 ``content`` 必须是 ``None``——**没写进去，就没有指纹**。"""
        text = VirtualText(_ws((Lock(path="docs/a.md", content="锁住的"),)))
        ins = _ins(InstructionVerb.WRITE, "docs/a.md", {"content": "别的"})
        outcome = _m(text=text)._execute(ins, None)  # type: ignore[arg-type]

        assert outcome.conflict is Conflict.LOCKED
        assert outcome.content is None
        assert text.read("docs/a.md") == "锁住的", "冲突时不能改内容"

    def test_edit_uses_executor_result(self) -> None:
        """杀 ``_execute__mutmut_15``：执行器拿到的是**真实文本区**，不是 ``None``。

        变体给执行器传 ``None``——``handle_text_verb`` 对 ``edit`` 会调
        ``text.read``，于是 ``AttributeError`` 被 ``_overlap`` 的保底吞掉，
        最终结果看起来"没变化"。
        """
        text = VirtualText(_ws())
        text.apply("docs/a.md", "原文")
        ins = _ins(InstructionVerb.EDIT, "docs/a.md", {"old": "原", "new": "新"})
        outcome = _m(text=text)._execute(ins, None)  # type: ignore[arg-type]

        _assert_success_identity(outcome, ins)
        assert text.read("docs/a.md") == "新文"
