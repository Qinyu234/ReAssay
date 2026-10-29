"""**mutation 第三批**：`from_json` 的键名与默认值。

## 为什么前两批杀不掉这些

第一、二批跑完，`Outcome.from_json` 仍有 **15 个**存活，
`Instruction.from_json` 4 个，`Snapshot.from_json` 6 个，
`FileIoFile.append_raw` 10 个。

看它们的变异体，全部是**同一种形状**：

```text
-        content=data.get("content"),
+        content=data.get("CONTENT"),
...
-        body=str(data.get("body", "")),
+        body=str(data.get("body", "XXXX")),
```

## 根因：**round-trip 测试对键名错误免疫**

现有测试是这样写的：

```python
assert Outcome.from_json(o.to_json()) == o
```

`to_json` 用 `_wire_of` 生成字典，键名当然是对的。
把 `from_json` 里的 `"content"` 拼成 `"CONTENT"`，
取回来就是 `None`——**但没有任何用例有非空的 `content`**，
于是往返仍然相等，测试仍然绿。

**这是"测试复刻实现"的教科书案例**：
两边都由同一份实现决定，所以一起错也不会被发现。

## 唯一的解法：**手工构造字典**

下面每条测试都**手写**那个字典，键名字面量写死。
实现里任何一个键名拼错，字典里就取不到，测试立刻红。
"""

from __future__ import annotations

import pytest

from reassay.types import (
    DEFAULT_USER,
    Conflict,
    Instruction,
    InstructionVerb,
    Kind,
    Outcome,
    Snapshot,
    Status,
    digest,
    _wire_of,
)

# ============================================ Outcome.from_json


class TestOutcomeWireFormat:
    """**手工字典**，每个键都带一个**非默认值**。

    默认值的一个技巧：**别测默认值本身，测"默认值不是别的"**。
    如果字段默认是 `""`，测 `data.get(k, "")` 时用**非空**值，
    原实现与变异体才会分开。
    """

    #: 一条**每个字段都非默认**的结果。
    WIRE = {
        "instruction_seq": 7,
        "verb": "write",
        "conflict": "locked",
        "body": "正文在这里",
        "content": "内容指纹",
        "new_content": "内容原文",
    }

    def test_reads_every_field(self) -> None:
        """杀 ``Outcome.from_json__mutmut_{5,11,24,30,31,32,34..40}``。"""
        o = Outcome.from_json(self.WIRE)
        assert o.instruction_seq == 7
        assert o.verb is InstructionVerb.WRITE
        assert o.conflict is Conflict.LOCKED
        assert o.body == "正文在这里"
        assert o.content == "内容指纹"
        assert o.new_content == "内容原文"

    def test_content_none_means_no_change(self) -> None:
        """``content`` 是可选的 ``None``——"世界没变"。

        变异体把它改成 ``None`` 硬编码时，这条区分不出来；
        但配合上一条（非 None 且非空），两个方向都被钉住了。
        """
        wire = dict(self.WIRE)
        wire["content"] = None
        assert Outcome.from_json(wire).content is None

    def test_body_defaults_to_empty_string(self) -> None:
        """杀 ``{24,26,29}``：``body`` 缺省必须是 ``""``，不是 ``"XXXX"``。"""
        wire = dict(self.WIRE)
        del wire["body"]
        assert Outcome.from_json(wire).body == ""

    def test_new_content_defaults_to_empty_string(self) -> None:
        """杀 ``{34,35,37,38,39,40}``。"""
        wire = dict(self.WIRE)
        del wire["new_content"]
        assert Outcome.from_json(wire).new_content == ""

    def test_ok_is_true_only_for_none_conflict(self) -> None:
        wire = dict(self.WIRE)
        wire["conflict"] = "none"
        assert Outcome.from_json(wire).ok is True
        assert Outcome.from_json(self.WIRE).ok is False


# ============================================ Snapshot.from_json


class TestSnapshotWireFormat:
    WIRE = {
        "tick": 4,
        "io_digest": "abc",
        "workspace": "工作区",
        "read_seq": 9,
        "wall": 123.5,
        "conflicts": 3,
    }

    def test_reads_every_field(self) -> None:
        """杀 ``Snapshot.from_json__mutmut_{27,29,32,35,37,40}``。"""
        s = Snapshot.from_json(self.WIRE)
        assert s.tick == 4
        assert s.io_digest == "abc"
        assert s.workspace == "工作区"
        assert s.read_seq == 9
        assert s.wall == 123.5
        assert s.conflicts == 3

    def test_wall_defaults_to_zero(self) -> None:
        """``wall`` 缺省是 ``0.0``——**不是 ``1.0``**。"""
        wire = dict(self.WIRE)
        del wire["wall"]
        assert Snapshot.from_json(wire).wall == 0.0

    def test_conflicts_defaults_to_zero(self) -> None:
        """``conflicts`` 缺省是 ``0``——**不是 ``1``**。

        差 1 就意味着"干净的快照被当成有冲突"，
        ``_latest_clean_tick`` 会永远找不到可回退的点。
        """
        wire = dict(self.WIRE)
        del wire["conflicts"]
        assert Snapshot.from_json(wire).conflicts == 0
        assert Snapshot.from_json(wire).is_clean is True

    def test_identity_is_derived_from_all_fields(self) -> None:
        """改任一字段，身份就变——否则"指认快照"指不出东西。"""
        base = Snapshot.from_json(self.WIRE)
        for key, other in [
            ("tick", 5),
            ("io_digest", "xyz"),
            ("workspace", "别的工作区"),
            ("read_seq", 10),
            ("wall", 999.0),
            ("conflicts", 0),
        ]:
            wire = dict(self.WIRE)
            wire[key] = other
            assert Snapshot.from_json(wire).identity != base.identity, key


# ============================================ Instruction.from_json


class TestInstructionWireFormat:
    WIRE = {
        "seq": 11,
        "verb": "write",
        "target": "docs/a.md",
        "origin": "model",
        "seen_at": 42.0,
        "user_id": "someone",
        "arg": {"old": "甲", "new": "乙"},
    }

    def test_reads_every_field(self) -> None:
        """杀 ``Instruction.from_json__mutmut_{32,34,39,41}``。"""
        i = Instruction.from_json(self.WIRE)
        assert i.seq == 11
        assert i.verb is InstructionVerb.WRITE
        assert i.target == "docs/a.md"
        assert i.origin is Kind.MODEL
        assert i.seen_at == 42.0
        assert i.user_id == "someone"
        assert i.arg == {"old": "甲", "new": "乙"}

    def test_user_id_defaults_to_default_user(self) -> None:
        """``user_id`` 缺省是 ``DEFAULT_USER``，**不是 ``"None"``**。

        ``str(None)`` 是 ``"None"``——变异体让缺省变成那个字符串。
        一个叫 ``"None"`` 的用户会污染整个来源记录。
        """
        wire = dict(self.WIRE)
        del wire["user_id"]
        assert Instruction.from_json(wire).user_id == DEFAULT_USER
        assert Instruction.from_json(wire).user_id != "None"

    def test_arg_defaults_to_empty_dict(self) -> None:
        """``arg`` 缺省是 ``{}``——**不是 ``None``**，否则 ``dict(None)`` 崩。"""
        wire = dict(self.WIRE)
        del wire["arg"]
        assert Instruction.from_json(wire).arg == {}

    def test_arg_is_copied_not_aliased(self) -> None:
        """``dict(...)`` 必须是**拷贝**：别名会让后续修改污染已解析的指令。"""
        arg = {"old": "甲"}
        wire = dict(self.WIRE)
        wire["arg"] = arg
        parsed = Instruction.from_json(wire)
        arg["new"] = "乙"
        assert parsed.arg == {"old": "甲"}


# ============================================ _wire_of


class TestWireOf:
    """``_wire_of`` 决定**写出去**的键名。

    和 ``from_json`` 是同一枚硬币：一边错了，round-trip 仍然通。
    """

    def test_outcome_keys(self) -> None:
        """杀 ``_wire_of__mutmut_*``。"""
        wire = _wire_of(
            Outcome(
                instruction_seq=1,
                verb=InstructionVerb.WRITE,
                conflict=Conflict.NONE,
                body="b",
                content="c",
                new_content="n",
            )
        )
        assert set(wire) == {
            "instruction_seq",
            "verb",
            "conflict",
            "body",
            "content",
            "new_content",
        }
        assert wire["verb"] == "write"
        assert wire["conflict"] == "none"

    def test_snapshot_keys(self) -> None:
        wire = _wire_of(Snapshot(tick=1, io_digest="d", workspace="w", read_seq=2))
        assert set(wire) == {
            "tick",
            "io_digest",
            "workspace",
            "read_seq",
            "wall",
            "conflicts",
        }

    def test_instruction_keys(self) -> None:
        wire = _wire_of(
            Instruction(
                seq=1,
                verb=InstructionVerb.READ,
                target="docs/a.md",
                origin=Kind.HUMAN,
                seen_at=1.5,
            )
        )
        assert set(wire) == {
            "seq",
            "verb",
            "target",
            "origin",
            "seen_at",
            "user_id",
            "arg",
        }
        assert wire["origin"] == "human"


# ============================================ 往返仍然要测

#: 上一节是"手工字典"，这一节是"往返"。
#: **两者都要**：手工字典钉键名，往返钉一致性。
@pytest.mark.parametrize(
    "value",
    [
        Outcome(
            instruction_seq=1,
            verb=InstructionVerb.WRITE,
            conflict=Conflict.LOCKED,
            body="非空正文",
            content="非空指纹",
            new_content="非空原文",
        ),
        Outcome(
            instruction_seq=2,
            verb=InstructionVerb.READ,
            conflict=Conflict.NONE,
            body="",
            content=None,
            new_content="",
        ),
    ],
)
def test_outcome_round_trip(value: Outcome) -> None:
    assert Outcome.from_json(value.to_json()) == value


def test_snapshot_round_trip() -> None:
    value = Snapshot(
        tick=3, io_digest="d", workspace="w", read_seq=4, wall=9.5, conflicts=2
    )
    assert Snapshot.from_json(value.to_json()) == value
