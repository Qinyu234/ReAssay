"""**mutation 第七批**：`parse_instructions` 的**缺键行**。

## 为什么这些变体一直存活

```text
-        name = str(row.get("verb", ""))
+        name = str(row.get("verb", None))
+        name = str(row.get("verb", "XXXX"))
...
-                target=str(row.get("target", "")),
+                target=str(row.get("target", "XXXX")),
```

现有测试喂给 `parse_instructions` 的**每一行都带 ``verb`` 和 ``target``**。
默认值是死代码——**从来没有一行缺过它们**。

## 缺键正是外部输入最真实的形态

`parse_instructions` 处理的是**上游写进 I/O 文件的内容**。
上游是模型，模型会漏字段。

| 缺什么 | ``""`` 时的行为 | ``"XXXX"``／``None`` 时的行为 |
|---|---|---|
| ``verb`` | 未注册 → **拒绝** | 还是拒绝，但错误信息里是个假名字 |
| ``target`` | 空目标 → 后续判定为范围外 | **一个叫 ``"XXXX"`` 的路径** |

第二行是危险的：一个编出来的路径会进入记录，
而"任何操作必须指认快照"要求路径是**真实存在**的那个。

## 一条判据：**缺信息就拒绝，不要编**

这与 `InstructionRegistry.register` 拒绝
``mutates_world=True`` + ``requires_lock_check=False`` 是同一条：
**宁可失败，也不能在无保护状态下继续。**
"""

from __future__ import annotations

import pytest

from reassay.io_gate import (
    PreprocessError,
    default_registry,
    parse_instructions,
    slice_text,
)
from reassay.types import InstructionVerb, Kind, Slicing


def _parse(chunks: list[str]):
    return parse_instructions(
        chunks,
        start_seq=0,
        registry=default_registry(),
        origin=Kind.MODEL,
        seen_at=1.0,
        user_id="tester",
    )


# ============================================ 缺 verb


class TestMissingVerb:
    """杀 ``parse_instructions__mutmut_{10,12,15}``。"""

    def test_missing_verb_is_rejected(self) -> None:
        """**缺 ``verb`` 必须拒绝**，而且错误信息里不能出现编造的名字。

        ``str(None)`` 是 ``"None"``，``"XXXX"`` 就是一个假名字。
        两者都会让错误信息指向一个**从未被写过的动词**。
        """
        with pytest.raises(PreprocessError) as exc:
            _parse(['{"target": "docs/a.md"}'])
        message = str(exc.value)
        assert "XXXX" not in message
        assert "'None'" not in message
        assert "未注册" in message

    def test_missing_verb_does_not_yield_an_instruction(self) -> None:
        """拒绝就是**一条都不产出**——不是"产出一条坏的"。"""
        with pytest.raises(PreprocessError):
            _parse(['{"target": "docs/a.md"}'])

    def test_unknown_verb_is_rejected_with_its_name(self) -> None:
        """写了但没注册 → 拒绝，**并且把那个名字说出来**（那是真实输入）。"""
        with pytest.raises(PreprocessError) as exc:
            _parse(['{"verb": "teleport", "target": "docs/a.md"}'])
        assert "teleport" in str(exc.value)


# ============================================ 缺 target


class TestMissingTarget:
    """杀 ``parse_instructions__mutmut_{40,42,45}``。"""

    def test_missing_target_becomes_empty_not_fake(self) -> None:
        """缺 ``target`` → **空串**，不是 ``"XXXX"`` 或 ``"None"``。

        空目标在后续判定里会落到 ``OUT_OF_SCOPE``（不碰任何真实路径）。
        编出来的 ``"XXXX"`` 则会成为一个**看起来合法的路径**。
        """
        [instruction] = _parse(['{"verb": "read"}'])
        assert instruction.target == ""
        assert instruction.target != "XXXX"
        assert instruction.target != "None"

    def test_missing_target_is_out_of_scope_downstream(self) -> None:
        """空目标进入节拍器后应当是**范围外**，而不是被当成合法路径。"""
        from reassay.io_gate import FakeIoFile
        from reassay.metronome import FakeClock, Metronome, VirtualText
        from reassay.types import Workspace

        [instruction] = _parse(['{"verb": "write", "arg": {"content": "x"}}'])
        io = FakeIoFile()
        io.write(instruction)
        m = Metronome(
            io=io,
            text=VirtualText(Workspace(name="w", paths=("docs/",))),
            clock=FakeClock(0.0),
            interval=0.0,
        registry=default_registry(),
        )
        m.tick()
        [entry] = m.record.entries()
        assert entry.target == "", "记录下来的目标必须是空串，不是编的路径"
        assert m.text.snapshot_state() == {}, "不该往任何路径写东西"


# ============================================ 其它缺键


class TestOtherMissingKeys:
    def test_missing_seen_at_uses_the_given_one(self) -> None:
        [instruction] = _parse(['{"verb": "read", "target": "docs/a.md"}'])
        assert instruction.seen_at == 1.0

    def test_missing_user_id_uses_the_given_one(self) -> None:
        [instruction] = _parse(['{"verb": "read", "target": "docs/a.md"}'])
        assert instruction.user_id == "tester"

    def test_missing_arg_is_empty_dict(self) -> None:
        [instruction] = _parse(['{"verb": "read", "target": "docs/a.md"}'])
        assert instruction.arg == {}

    def test_present_seen_at_wins(self) -> None:
        [instruction] = _parse(
            ['{"verb": "read", "target": "docs/a.md", "seen_at": 99.5}']
        )
        assert instruction.seen_at == 99.5


# ============================================ 坏 JSON 的截断


class TestBadJsonTruncation:
    """杀 ``parse_instructions__mutmut_6``：``chunk[:80]`` 不是 ``[:81]``。

    错误信息只截 80 个字符——那是**给人看的一瞥**，
    多一个字符就会把完整内容泄露到日志里。
    """

    def test_bad_json_message_truncates_to_80(self) -> None:
        long = "x" * 200
        with pytest.raises(PreprocessError) as exc:
            _parse([long])
        message = str(exc.value)
        assert "x" * 80 in message
        assert "x" * 81 not in message


# ============================================ 序号递增


class TestSequenceAllocation:
    def test_seq_starts_after_start_seq(self) -> None:
        out = parse_instructions(
            ['{"verb": "read", "target": "docs/a.md"}'] * 3,
            start_seq=10,
            registry=default_registry(),
            origin=Kind.MODEL,
            seen_at=1.0,
            user_id="t",
        )
        assert [i.seq for i in out] == [11, 12, 13]

    def test_verb_round_trips(self) -> None:
        [instruction] = _parse(['{"verb": "write", "target": "docs/a.md"}'])
        assert instruction.verb is InstructionVerb.WRITE
