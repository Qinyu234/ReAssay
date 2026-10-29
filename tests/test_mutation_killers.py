"""针对 **mutation 存活变体** 的测试。

## 这个文件为什么存在

按用户 2026-10-25 的判决：

> **"只要有存活变体就红，agent 只是解释。"**

**解释不能变绿。** 唯一能让变体变绿的是**一个新测试真的杀掉了它**。
所以这里每条测试都对应一组**具体的存活变体**，docstring 写明是哪几个。

## 存活变体暴露的根本原因：**Outcome 的身份字段从未被断言**

第一轮跑完，存活变体反复在**同一件事**上：

```text
-                instruction_seq=instruction.seq,
+                instruction_seq=None,
```

同样的改写出现在 `_execute`、`_resolve`、`_do_rollback`、`_do_baseline`、
`_stale_outcome` 五个函数里，**每个都存活**。

原因很直接：现有测试查的是 ``outcome.conflict``，
**没人查过 ``outcome.instruction_seq``**——而它正是
"这条结果是谁产生的"的唯一连接。

那意味着：如果实现真的把这个字段写成 ``None``，
**整套测试不会发现**。这就是 mutation 要回答的问题。

## 第二类：`arg.get` 的默认值

`instruction.arg.get("resolution", "")` 被改成 `None` / `"XXXX"` / 删参数，
测试全绿——因为**从来没构造过缺 ``arg`` 的指令**。

## 第三类：`rstrip("/")` 是空操作

`touching_lock` 用 `lock.path.rstrip("/") + "/"` 做前缀，
但现有测试的锁路径**都带不上尾斜杠**，`rstrip` 就是空操作——
把它改成 `lstrip` 或删掉，结果全一样。
"""

from __future__ import annotations

import pytest

from reassay.io_gate import default_registry, FakeIoFile
from reassay.metronome import FakeClock, Metronome, VirtualText, handle_text_verb
from reassay.types import (
    Conflict,
    Instruction,
    InstructionVerb,
    Kind,
    Lock,
    Outcome,
    Provenance,
    Slicing,
    Workspace,
    digest,
)
from reassay.io_gate import slice_text

# ------------------------------------------------------------------ 帮助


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


def _metronome() -> Metronome:
    return Metronome(
        io=FakeIoFile(), text=VirtualText(_ws()), clock=FakeClock(0.0), interval=0.0, registry=default_registry()
    )


def _assert_outcome_identity(outcome, instruction) -> None:
    """**一次断言三件事**：seq、verb、conflict 都不是 ``None``。

    这是本文件的核心断言。存活变体把其中任何一个改成 ``None``，
    这一句就会红。
    """
    assert outcome.instruction_seq == instruction.seq, "结果没记住是哪条指令"
    assert outcome.verb is instruction.verb, "结果没记住动词"
    assert outcome.conflict is not None, "结果没记住冲突类别"


# ============================================= A. Outcome 的身份字段


class TestOutcomeIdentity:
    """杀五处 ``instruction_seq=instruction.seq`` → ``None`` 的存活变体。"""

    def test_execute_locked_keeps_identity(self) -> None:
        """写被锁住的内容 → ``LOCKED``，且结果仍带身份。

        ``BASH`` 删掉后，碰锁的唯一途径是**写**：``WRITE`` 永远知道内容，
        所以 ``check`` 能直接判，不再需要"不知道内容、先拦一道"的触碰检查。
        """
        ws = _ws((Lock(path="docs/p.md", content="原始"),))
        ins = _ins(InstructionVerb.WRITE, "docs/p.md", {"content": "篡改"})
        m = Metronome(
            io=FakeIoFile(), text=VirtualText(ws), clock=FakeClock(0.0), interval=0.0, registry=default_registry()
        )
        _assert_outcome_identity(m._execute(ins, None), ins)  # type: ignore[arg-type]

    def test_execute_out_of_scope_keeps_identity(self) -> None:
        """写工作区外的路径 → ``OUT_OF_SCOPE``，且结果仍带身份。"""
        ins = _ins(InstructionVerb.WRITE, "etc/passwd", {"content": "x"})
        m = _metronome()
        _assert_outcome_identity(m._execute(ins, None), ins)  # type: ignore[arg-type]
    def test_stale_outcome_keeps_identity(self) -> None:
        """``_stale_outcome__mutmut_{1,2,4,8,9}``。"""
        ins = _ins(InstructionVerb.WRITE, "docs/a.md", {"content": "x"})
        _assert_outcome_identity(_metronome()._stale_outcome(ins), ins)

    def test_stale_outcome_body_names_the_instruction(self) -> None:
        """结果正文必须**说清是哪一条**——否则 pending 清单无法读。"""
        ins = _ins(InstructionVerb.WRITE, "docs/a.md", {"content": "x"})
        outcome = _metronome()._stale_outcome(ins)
        assert "docs/a.md" in outcome.body
        assert "@seen_at=" in outcome.body
        assert "待裁决" in outcome.body


# ============================================= B. arg 缺键


class TestMissingArgDefaults:
    """**``arg`` 缺键时不能崩，也不能编出一个值。**"""

    def test_write_without_content_writes_empty(self) -> None:
        """缺 ``content`` 就是写空串——不编内容，也不崩。"""
        new_content, body = handle_text_verb(
            _ins(InstructionVerb.WRITE, "docs/a.md"), VirtualText(_ws())
        )
        assert new_content == ""
        assert body == "write docs/a.md"

    def test_read_ignores_arg(self) -> None:
        """读不看 ``arg``：给多少都不影响结果。"""
        _, body = handle_text_verb(
            _ins(InstructionVerb.READ, "docs/a.md", {"content": "无关"}), VirtualText(_ws())
        )
        assert body == "read docs/a.md"

# ============================================= C. 锁路径尾斜杠


class TestLockPathTrailingSlash:
    """**锁路径带不带尾斜杠，判定必须一样。**

    `touching_lock` 里写 `lock.path.rstrip("/") + "/"`。
    现有测试的锁路径全都不带尾斜杠，于是 `rstrip` 是**空操作**——
    改成 `lstrip` 或删掉，**测试全绿**。

    这条给锁路径**加上尾斜杠**，让 `rstrip` 真的有活要干。
    """

    @pytest.mark.parametrize("path", ["docs/principles.md", "docs/principles.md/"])
    @pytest.mark.parametrize(
        "target,expected",
        [
            ("docs/principles.md", True),
            ("docs/principles.md/sub", True),
            ("docs", True),
            ("docs/other.md", False),
        ],
    )
    def test_trailing_slash_does_not_change_verdict(
        self, path: str, target: str, expected: bool
    ) -> None:
        """杀 ``touching_lock__mutmut_{7,8,9,10,13,14,15}``。"""
        ws = _ws((Lock(path=path, content="原文"),))
        assert (ws.touching_lock(target) is not None) is expected


# ============================================= D. 记录与快照


class TestRecordCarriesProvenance:
    """杀 ``_record_instruction__mutmut_{1,2,4,11,15,18,19,23,24,27}``。"""

    def _one_entry(self, ins: Instruction, outcome=None):
        m = _metronome()
        snap = m.snapshot()
        return m._record_instruction(ins, outcome or m._execute(ins, snap), snap)

    def test_entry_keeps_instruction_seq(self) -> None:
        ins = _ins(InstructionVerb.WRITE, "docs/a.md", {"content": "x"}, seq=7)
        entry = self._one_entry(ins)
        assert entry.instruction_seq == 7

    def test_entry_keeps_snapshot(self) -> None:
        """``snapshot=None`` 会让"每条记录指认快照"失效。"""
        m = _metronome()
        snap = m.snapshot()
        ins = _ins(InstructionVerb.WRITE, "docs/a.md", {"content": "x"})
        entry = m._record_instruction(ins, m._execute(ins, snap), snap)
        assert entry.provenance.snapshot == snap.identity

    def test_entry_keeps_provenance_fields(self) -> None:
        """``why`` / ``user_id`` / ``seen_at`` 都不是 ``None``，且值对。"""
        ins = Instruction(
            seq=3,
            verb=InstructionVerb.WRITE,
            target="docs/a.md",
            origin=Kind.TOOL,
            seen_at=123.5,
            user_id="u1",
            arg={"content": "x"},
        )
        entry = self._one_entry(ins)
        assert entry.provenance.origin is Kind.TOOL
        assert entry.provenance.why == "instruction #3"
        assert entry.provenance.user_id == "u1"
        assert entry.provenance.seen_at == 123.5

    def test_entry_body_falls_back_to_verb_and_target(self) -> None:
        """``outcome.body or f"{verb} {target}"`` 是 **or**，不是 **and**。

        变体把它改成 ``and``——body 为空时得到空串而不是兜底文本。
        条目上的字段叫 ``payload``（判据 #1：它是待验证的载荷，不是事实）。
        """
        m = _metronome()
        snap = m.snapshot()
        ins = _ins(InstructionVerb.WRITE, "docs/a.md", {"content": "x"})
        empty = Outcome(
            instruction_seq=ins.seq,
            verb=ins.verb,
            conflict=Conflict.NONE,
            body="",
        )
        entry = m._record_instruction(ins, empty, snap)
        assert entry.payload == "write docs/a.md"

    def test_entry_keeps_target(self) -> None:
        """条目必须记住它作用在哪个路径——否则事后没法指认。

        上一版这里是"裁决类条目不占路径"的三元表达式；``resolve`` 删掉后
        那个分支不存在了，``target`` 一律照抄指令。
        """
        m = _metronome()
        snap = m.snapshot()
        ins = _ins(InstructionVerb.WRITE, "docs/a.md", {"content": "x"})
        entry = m._record_instruction(ins, m._execute(ins, snap), snap)
        assert entry.target == "docs/a.md"


# ============================================= E. 指纹与寻址


class TestDigest:
    """``digest`` 必须区分不同输入——否则"指纹定位内容"是假的。"""

    @pytest.mark.parametrize(
        "a,b",
        [("", " "), ("a", "A"), ("a/b", "a\\b"), ("x", "xx"), ("1", "١")],
    )
    def test_digest_distinguishes(self, a: str, b: str) -> None:
        assert digest(a) != digest(b)

    def test_digest_is_stable(self) -> None:
        assert digest("x") == digest("x")

    def test_digest_length(self) -> None:
        from reassay.types import DIGEST_CHARS

        assert len(digest("anything")) == DIGEST_CHARS
        assert digest("") is not None


# ============================================= F. 预处理


class TestPreprocess:
    """杀 ``slice_text`` / ``_extract_region`` 的存活变体。"""

    def test_split_without_separator_returns_one_chunk(self) -> None:
        """``_split__mutmut_*``：``split=""`` 时必须整段返回且 strip。"""
        assert slice_text("  abc  ", Slicing(locate="", split="", max_bytes=99)) == ["abc"]

    def test_empty_after_strip_gives_no_chunks(self) -> None:
        assert slice_text("   \n  ", Slicing(locate="", split="", max_bytes=99)) == []

    def test_region_takes_first_pair(self) -> None:
        """``_extract_region__mutmut_*``：多对标记时取**第一个**中间段。"""
        raw = "前言```第一```中间```第二```后记"
        assert slice_text(raw, Slicing(locate="```", split="", max_bytes=99)) == ["第一"]
