"""**mutation 第五批**：`Record` 的引用指纹与叠加。

## 存活变体的根因

`Record._build` 有 14 个存活，其中 8 个是这一种：

```text
-                    {"seq": seq, "payload": payload, "origin": provenance.origin.value}
+                    {"XXseqXX": seq, "payload": payload, "origin": provenance.origin.value}
+                    {"SEQ": seq, "payload": payload, "origin": provenance.origin.value}
```

**`Ref` 的指纹由三个键名决定**，但现有测试从不检查指纹的**具体值**——
只检查"同一个条目两次拿到同一个 ref"。
把键名改掉，指纹仍然稳定、仍然唯一，**测试全绿**。

## 为什么键名重要

判据 #7：**全量寻址**。``Ref`` 的指纹是"这一条记录"的身份。

- 键名变了 → **同一个 ``(seq, payload, origin)`` 算出不同指纹**
- 那意味着**跨版本、跨重启的引用会失效**

用户 2026-10-25：

> **"接口不变、指纹变、log记录"**

"接口不变"就是这条：**引用的构成不能悄悄变**。

下面每条测试都**手工算**出期望指纹，把键名钉死。
"""

from __future__ import annotations

import pytest

from reassay.io_gate import default_registry, FakeIoFile
from reassay.metronome import FakeClock, Metronome, VirtualText
from reassay.record import Record
from reassay.types import (
    Conflict,
    Kind,
    Provenance,
    Ref,
    Snapshot,
    Status,
    Workspace,
    digest,
)


@pytest.fixture()
def snapshot() -> Snapshot:
    return Snapshot(tick=1, io_digest="d", workspace="w", read_seq=1)


@pytest.fixture()
def prov(snapshot: Snapshot) -> Provenance:
    return Provenance(origin=Kind.MODEL, snapshot=snapshot.identity, why="test")


# ============================================ 引用指纹的**具体构成**


class TestRefFingerprintComposition:
    """``Ref.ref`` 必须等于 ``digest({"seq", "payload", "origin"})``。

    **手算期望值**，不用实现自己的函数——否则又变成"测试复刻实现"。
    """

    def test_ref_matches_manual_digest(
        self, snapshot: Snapshot, prov: Provenance
    ) -> None:
        """杀 ``_build__mutmut_{27,31,32,33,34,35,36,37}``。

        期望值手工写成 ``digest({"seq": 1, "payload": "载荷", "origin": "model"})``。
        实现里任何一个键名拼错，这一句就红。
        """
        record = Record()
        entry = record.append(
            "载荷", snapshot=snapshot, provenance=prov, instruction_seq=1
        )
        expected = digest({"seq": 1, "payload": "载荷", "origin": "model"})
        assert entry.ref.ref == expected

    def test_ref_changes_when_origin_changes(self, snapshot: Snapshot) -> None:
        """同样载荷、同样 seq，**来源不同 → 指纹不同**。"""
        record = Record()
        a = record.append(
            "同",
            snapshot=snapshot,
            provenance=Provenance(origin=Kind.MODEL, snapshot=snapshot.identity),
        )
        b = record.append(
            "同",
            snapshot=snapshot,
            provenance=Provenance(origin=Kind.HUMAN, snapshot=snapshot.identity),
        )
        assert a.ref.ref != b.ref.ref

    def test_ref_changes_when_payload_changes(self, snapshot: Snapshot, prov: Provenance) -> None:
        record = Record()
        a = record.append("甲", snapshot=snapshot, provenance=prov)
        b = record.append("乙", snapshot=snapshot, provenance=prov)
        assert a.ref.ref != b.ref.ref

    def test_ref_carries_seq(self, snapshot: Snapshot, prov: Provenance) -> None:
        """杀 ``_build__mutmut_{28,30}``：``Ref.seq`` 也要是真实序号。"""
        record = Record()
        record.append("一", snapshot=snapshot, provenance=prov)
        second = record.append("二", snapshot=snapshot, provenance=prov)
        assert second.ref.seq == 2
        assert second.seq == 2
        assert str(second.ref) == f"{second.ref.ref}:2"


# ============================================ 默认值与叠加


class TestBuildDefaults:
    """杀 ``_build__mutmut_{1,2,16,26}``。"""

    def test_target_defaults_to_empty(self, snapshot: Snapshot, prov: Provenance) -> None:
        """``target`` 缺省 ``""``——**不是 ``"XXXX"``**。

        多出来的路径会让 ``baseline`` 去 apply 一个不存在的路径。
        """
        entry = Record().append("x", snapshot=snapshot, provenance=prov)
        assert entry.target == ""

    def test_content_defaults_to_empty(self, snapshot: Snapshot, prov: Provenance) -> None:
        entry = Record().append("x", snapshot=snapshot, provenance=prov)
        assert entry.content == ""

    def test_supersedes_is_recorded(self, snapshot: Snapshot, prov: Provenance) -> None:
        """杀 ``_build__mutmut_{16,26}``：叠加来源必须留下。"""
        record = Record()
        first = record.append("原文", snapshot=snapshot, provenance=prov)
        second = record.supersede(
            first.ref, "新文", snapshot=snapshot, provenance=prov
        )
        assert second.supersedes == first.ref
        # 旧条目不删除，只改状态（判据 #9）
        assert record.get(first.ref).status is Status.SUPERSEDED


class TestEditGuards:
    """杀 ``edit__mutmut_{5,6,7,8,9,10,11,12}``。"""

    def test_edit_requires_pending(self, snapshot: Snapshot, prov: Provenance) -> None:
        """**只有 PENDING 的条目能被编辑**——已定论的不能改。"""
        record = Record()
        entry = record.append("x", snapshot=snapshot, provenance=prov)
        record.void([entry.ref])
        with pytest.raises(Exception) as exc:
            record.edit(entry.ref, "y", snapshot=snapshot, provenance=prov)
        assert "supersede" in str(exc.value), (
            "错误信息必须告诉人**该用 supersede**，否则调用方会去改旧条目"
        )

    def test_edit_creates_new_entry(self, snapshot: Snapshot, prov: Provenance) -> None:
        """**编辑产生新条目，旧条目不改**（判据 #14）。

        ## 这条一度写错，值得记下来

        第一版断言 ``edited.ref == entry.ref``——**错了**。
        Pi `durable` 的两条不变量是：

        > 1. 条目一旦写入，永不修改
        > 2. 所有改动表示为相对于某个条目的 edit

        所以 ``edit`` 必须**追加一条新记录**，用 ``supersedes`` 指回旧的。
        原地改 ref 会让"全量寻址"失去意义——
        同一个 ref 在不同时刻指向不同内容。
        """
        record = Record()
        entry = record.append("x", snapshot=snapshot, provenance=prov)
        edited = record.edit(entry.ref, "y", snapshot=snapshot, provenance=prov)

        assert edited.ref != entry.ref, "编辑必须产生新 ref，不能复用"
        assert edited.seq > entry.seq
        assert edited.payload == "y"
        # 旧条目仍然可以原样取回——**它没变**
        assert record.get(entry.ref).payload == "x"


# ============================================ 端到端：裁决后的引用


class TestResolutionRefs:
    """走真实节拍器，确认裁决产生的记录**能被引用取回**。"""

    def _metronome(self) -> Metronome:
        io = FakeIoFile()
        return Metronome(
            io=io,
            text=VirtualText(Workspace(name="w", paths=("docs/",))),
            clock=FakeClock(0.0),
            interval=0.0,
        registry=default_registry(),
        )

    def test_conflict_entries_have_distinct_refs(self) -> None:
        """两条冲突记录**指纹不能相同**——否则 pending 清单里分不清。"""
        from reassay.io_gate import default_registry, parse_instructions

        rows = [
            '{"verb": "write", "target": "docs/a.md", "arg": {"content": "甲"}}',
            '{"verb": "write", "target": "docs/a.md", "arg": {"content": "乙"}}',
        ]
        instructions = parse_instructions(
            rows,
            start_seq=0,
            registry=default_registry(),
            origin=Kind.MODEL,
            seen_at=1.0,
            user_id="t",
        )
        io = FakeIoFile()
        for i in instructions:
            io.write(i)
        m = Metronome(
            io=io,
            text=VirtualText(Workspace(name="w", paths=("docs/",))),
            clock=FakeClock(0.0),
            interval=0.0,
        registry=default_registry(),
        )
        m.tick()
        refs = [e.ref for e in m.record.entries()]
        assert len(refs) == 2
        assert refs[0].ref != refs[1].ref
        assert refs[0].seq != refs[1].seq
        for entry in m.record.entries():
            assert m.record.get(entry.ref).seq == entry.seq
