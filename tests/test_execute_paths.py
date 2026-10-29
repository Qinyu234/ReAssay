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

from reassay.io_gate import default_registry, FakeIoFile
from reassay.metronome import FakeClock, Metronome, VirtualText
from reassay.types import (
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


# ============================================ 出口：世界不变（读）


class TestNoChangeOutcome:
    """``new_content is None`` 表示"世界不变"——现在只有 ``read`` 走这条。"""

    def test_read_keeps_identity(self) -> None:
        text = VirtualText(_ws())
        text.apply("docs/a.md", "内容")
        before = text.snapshot_state()

        ins = _ins(InstructionVerb.READ, "docs/a.md")
        outcome = _m(text=text)._execute(ins, None)  # type: ignore[arg-type]

        _assert_success_identity(outcome, ins)
        assert text.snapshot_state() == before, "读不该改世界"
        assert outcome.body == "read docs/a.md"

    def test_read_works_on_unwritten_path(self) -> None:
        """读一个没写过的路径：**空内容，不是崩**。"""
        text = VirtualText(_ws())
        ins = _ins(InstructionVerb.READ, "docs/never.md")
        outcome = _m(text=text)._execute(ins, None)  # type: ignore[arg-type]

        _assert_success_identity(outcome, ins)
        assert text.read("docs/never.md") == ""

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
