"""判据：**两段式历史——pending 与 verified 分开。**

> 用户 2026-10-25：**"执行 I/O 指令，进行更改，内部 log(pending, verified)。"**

## 两段的分界线在哪

```text
    执行了一条指令        → PENDING        （"有人声称做了什么"）
    拿到可指认的证据      → VERIFIED       （"这件事被确认了"）
```

**中间那一步没有实现**，因为没有"什么算证据"的判据。
这个文件既测"两段分开"，也测"第二段确实还没接"——
后者不是遗漏，是**故意拦着**。
"""

from __future__ import annotations

import dataclasses

import pytest
from conftest import LOCKED_PATH, cause_conflict, read, write

from myagi.io_gate import FakeIoFile
from myagi.judgment import EvidenceRuleMissing
from myagi.metronome import Metronome
from myagi.record import AlreadyFinal, NotVerified, Record, UnknownRef
from myagi.types import (
    Conflict,
    Evidence,
    Kind,
    Provenance,
    Ref,
    Snapshot,
    Status,
)


def _snap(tick: int = 1) -> Snapshot:
    return Snapshot(tick=tick, io_digest=f"d{tick}", workspace="myagi", read_seq=tick)


def _prov(tick: int = 1, origin: Kind = Kind.HUMAN) -> Provenance:
    return Provenance(origin=origin, snapshot=_snap(tick).identity)


def _add(rec: Record, payload: str = "x", tick: int = 1, **kw: object) -> object:
    return rec.append(
        payload,
        snapshot=_snap(tick),
        provenance=_prov(tick, kw.pop("origin", Kind.HUMAN)),  # type: ignore[arg-type]
        **kw,  # type: ignore[arg-type]
    )


# --------------------------------------------------- 第一段：一律 PENDING


def test_append_is_always_pending(record: Record) -> None:
    """判据 #1：提案不是事实。"""
    entry = _add(record, "我认为 X", origin=Kind.MODEL)
    assert entry.status is Status.PENDING
    assert entry.verified_by is None


def test_successful_instruction_is_still_pending(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**执行成功 ≠ 事情做对了。** 成功执行的产物也是 PENDING。"""
    io.write(write(1, "docs/new.md", "内容"))
    tick = metronome.tick()
    assert tick.entries[0].status is Status.PENDING


# ------------------------------------------------ 第二段：还没接


def test_verify_refuses_to_guess(record: Record) -> None:
    """``verify`` 的规则未定——**显式拒绝**。

    将来有人想让它"先返回 True"，这条会拦下来。
    """
    entry = _add(record, "我认为 X")
    evidence = Evidence(kind="exit-code", payload="0", snapshot=_snap().identity)

    with pytest.raises(EvidenceRuleMissing) as exc:
        record.verify(entry.ref, evidence)
    assert "未定" in str(exc.value)
    assert record.get(entry.ref).status is Status.PENDING


def test_verify_rejects_incomplete_evidence(record: Record) -> None:
    """形状先管住，哪怕规则还没定。"""
    entry = _add(record)
    with pytest.raises(NotVerified):
        record.verify(entry.ref, Evidence(kind="", payload="", snapshot=""))


def test_append_fills_every_field_from_its_arguments(record: Record) -> None:
    """**逐字段**验证 ``append`` 的构造。

    mutation 报告：``_build`` 有 16 个存活变体，全是"把 A 赋给 B"。
    只测"能取回来"杀不掉它们——必须断言**每个字段确实来自对应的入参**。

    这不是"把实现抄进测试"：它断言的是**契约**——
    "我给什么，就存什么"，而不是"函数里第几行写了什么"。
    """
    snap = _snap(3)
    prov = _prov(3, Kind.MODEL)
    e = record.append(
        "载荷内容",
        snapshot=snap,
        provenance=prov,
        instruction_seq=42,
        target="docs/x.md",
        content="写入的原文",
        conflict=Conflict.LOCKED,
    )

    assert e.payload == "载荷内容"
    assert e.provenance is prov
    assert e.provenance.origin is Kind.MODEL
    assert e.provenance.snapshot == snap.identity
    assert e.instruction_seq == 42
    assert e.target == "docs/x.md"
    assert e.content == "写入的原文"
    assert e.conflict is Conflict.LOCKED
    assert e.status is Status.PENDING
    assert e.supersedes is None
    assert e.verified_by is None


def test_append_defaults_are_all_neutral(record: Record) -> None:
    """省略参数时，每个字段**都**是中性默认值。"""
    e = record.append("p", snapshot=_snap(1), provenance=_prov(1))

    assert e.instruction_seq is None
    assert e.target == ""
    assert e.content == ""
    assert e.conflict is Conflict.NONE
    assert e.supersedes is None
    assert e.verified_by is None


def test_ref_fingerprint_depends_on_seq_payload_and_origin(record: Record) -> None:
    """指纹由 ``(seq, payload, origin)`` 决定——三者任一不同则指纹不同。"""
    a = _add(record, "同一句", tick=1)
    b = _add(record, "同一句", tick=1)          # 序号不同
    c = _add(record, "同一句", tick=1, origin=Kind.TOOL)  # 来源不同

    assert a.ref.ref != b.ref.ref
    assert b.ref.ref != c.ref.ref


def test_ref_fingerprint_matches_the_record(record: Record) -> None:
    """条目的 ``ref`` 与它自己的 ``seq`` 一致。"""
    e = _add(record, "x")
    assert e.ref.seq == e.seq == 1


# ------------------------------------------------------ 冲突进 PENDING


def test_conflict_entry_is_pending(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**冲突写进历史，状态 PENDING，进等人裁决的清单。**

    用户："不自动裁决，置为 pending 等人确认。"
    拒绝写入会让"发生过什么"丢掉，那是判据 #9 要挡的。
    """
    entry = cause_conflict(metronome, io, 1)
    assert entry.status is Status.PENDING
    assert entry.conflict is Conflict.LOCKED
    assert metronome.pending_conflicts() == (entry,)


def test_normal_entry_is_not_a_pending_conflict(
    metronome: Metronome, io: FakeIoFile
) -> None:
    io.write(read(1))
    metronome.tick()
    assert metronome.pending_conflicts() == ()


# ------------------------------------------------- 不可变与取代


def test_entry_is_immutable(record: Record) -> None:
    entry = _add(record)
    with pytest.raises(dataclasses.FrozenInstanceError):
        entry.payload = "偷偷改"  # type: ignore[misc]


def test_supersede_keeps_the_old_entry(record: Record) -> None:
    """判据 #9：取代**不删除**。"""
    old = _add(record, "原稿")
    new = record.supersede(old.ref, "改稿", snapshot=_snap(2), provenance=_prov(2))

    assert record.get(old.ref).payload == "原稿"
    assert record.get(old.ref).status is Status.SUPERSEDED
    assert record.get(new.ref).status is Status.PENDING
    assert len(record) == 2


def test_edit_only_touches_pending(record: Record) -> None:
    e = _add(record, "草稿")
    record._entries[e.seq] = dataclasses.replace(e, status=Status.VERIFIED)

    with pytest.raises(AlreadyFinal, match="不能再 edit"):
        record.edit(e.ref, "改", snapshot=_snap(2), provenance=_prov(2))


def test_void_marks_superseded_without_deleting(record: Record) -> None:
    e = _add(record, "将被作废")
    record.void([e.ref])
    assert record.get(e.ref).status is Status.SUPERSEDED
    assert len(record) == 1


def test_void_ignores_non_pending(record: Record) -> None:
    e = _add(record, "已经是终态")
    record._entries[e.seq] = dataclasses.replace(e, status=Status.VERIFIED)
    record.void([e.ref])
    assert record.get(e.ref).status is Status.VERIFIED


# ------------------------------------------------------- 寻址（#7 #5）


def test_ref_is_total(record: Record) -> None:
    a = _add(record, "一", tick=1)
    b = _add(record, "二", tick=2)
    _add(record, "三", tick=3)
    assert record.get(a.ref).payload == "一"
    assert record.get(b.ref).payload == "二"


def test_content_only_ref_resolves_to_latest(record: Record) -> None:
    e = _add(record, "同内容")
    assert record.get(Ref(ref=e.ref.ref)).seq == e.seq


def test_wrong_fingerprint_is_rejected(record: Record) -> None:
    e = _add(record)
    with pytest.raises(UnknownRef):
        record.get(Ref(ref="deadbeef", seq=e.seq))


def test_unknown_ref_raises(record: Record) -> None:
    with pytest.raises(UnknownRef):
        record.get(Ref(ref="nope", seq=99))


def test_by_seq_looks_up_without_a_ref(record: Record) -> None:
    """裁决指令只知道序号——**不要伪造一个 Ref 去查**。"""
    e = _add(record, "第一条")
    assert record.by_seq(e.seq) is e
    assert record.by_seq(999) is None


def test_every_entry_carries_snapshot(record: Record) -> None:
    entry = _add(record, tick=7)
    assert record.blame(entry.ref).snapshot == _snap(7).identity


def test_head_follows_latest(record: Record) -> None:
    assert record.head() is None
    e = _add(record)
    assert record.head() == e.ref


def test_sequence_numbers_are_contiguous(record: Record) -> None:
    a = _add(record, "一", tick=1)
    b = record.supersede(a.ref, "二", snapshot=_snap(2), provenance=_prov(2))
    c = _add(record, "三", tick=3)
    assert [a.seq, b.seq, c.seq] == [1, 2, 3]


def test_record_is_iterable_in_write_order(record: Record) -> None:
    payloads = ["一", "二", "三"]
    for i, p in enumerate(payloads, start=1):
        _add(record, p, tick=i)
    assert [e.payload for e in record] == payloads
