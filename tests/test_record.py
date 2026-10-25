"""记录面：两段式 log（pending / verified）与不可变条目。"""

from __future__ import annotations

import dataclasses

import pytest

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


def _append(record: Record, payload: str = "x", tick: int = 1, **kw: object) -> object:
    return record.append(
        payload,
        snapshot=_snap(tick),
        provenance=_prov(tick, kw.pop("origin", Kind.HUMAN)),  # type: ignore[arg-type]
        **kw,  # type: ignore[arg-type]
    )


# ------------------------------------------------------- 判据 #14 不可变


def test_entry_is_immutable(record: Record) -> None:
    entry = _append(record)
    with pytest.raises(dataclasses.FrozenInstanceError):
        entry.payload = "偷偷改"  # type: ignore[misc]


def test_supersede_keeps_old_entry(record: Record) -> None:
    """旧条目留在库里，状态转 superseded，内容不变（判据 #9 + #14）。"""
    old = _append(record, "原稿")
    new = record.supersede(old.ref, "改稿", snapshot=_snap(2), provenance=_prov(2))

    assert record.get(old.ref).payload == "原稿"
    assert record.get(old.ref).status is Status.SUPERSEDED
    assert record.get(new.ref).status is Status.PENDING
    assert len(record) == 2


def test_edit_only_works_on_pending(record: Record) -> None:
    e = _append(record, "草稿")
    verified = dataclasses.replace(e, status=Status.VERIFIED)
    record._entries[e.seq] = verified

    with pytest.raises(AlreadyFinal, match="不能再 edit"):
        record.edit(e.ref, "改", snapshot=_snap(2), provenance=_prov(2))


# ------------------------------------------------------- 判据 #1 两段 log


def test_append_is_always_pending(record: Record) -> None:
    """**一律 PENDING。** 提案不是事实。"""
    entry = _append(record, "我认为 X", origin=Kind.MODEL)
    assert entry.status is Status.PENDING
    assert entry.verified_by is None


def test_verify_refuses_to_guess(record: Record) -> None:
    """``verify`` 的规则未定——**显式拒绝**，不许悄悄放行。

    这是本仓库第一个待定项。测试锁住它：
    将来有人想让它"先返回 True"，这条会拦下来。
    """
    from myagi.judgment import EvidenceRuleMissing

    entry = _append(record, "我认为 X")
    evidence = Evidence(kind="exit-code", payload="0", snapshot=_snap().identity)

    with pytest.raises(EvidenceRuleMissing) as exc:
        record.verify(entry.ref, evidence)
    assert "未定" in str(exc.value)
    assert record.get(entry.ref).status is Status.PENDING  # 没被动过


def test_verify_rejects_incomplete_evidence(record: Record) -> None:
    """形状先管住，哪怕规则还没定。"""
    entry = _append(record)
    with pytest.raises(NotVerified):
        record.verify(entry.ref, Evidence(kind="", payload="", snapshot=""))


# ------------------------------------------------- 冲突：置 pending 不裁决


def test_conflict_entry_is_pending_and_listed(record: Record) -> None:
    """**冲突写进历史，状态 PENDING，进等人裁决的清单。**

    用户 2026-10-25："不自动裁决，置为 pending 等人确认。"
    """
    entry = _append(record, "有人改了被锁的内容", conflict=Conflict.LOCKED)

    assert entry.status is Status.PENDING
    assert entry.conflict is Conflict.LOCKED
    assert record.pending_conflicts() == (entry,)


def test_no_conflict_is_not_in_the_pending_conflict_list(record: Record) -> None:
    _append(record, "正常写入")
    assert record.pending_conflicts() == ()


# ------------------------------------------------------- 判据 #5 #7 寻址


def test_every_entry_carries_snapshot(record: Record) -> None:
    entry = _append(record, tick=7)
    assert record.blame(entry.ref).snapshot == _snap(7).identity


def test_ref_is_total(record: Record) -> None:
    """全量寻址：拿着 Ref 就能取，不依赖父节点。"""
    a = _append(record, "一", tick=1)
    b = _append(record, "二", tick=2)
    _append(record, "三", tick=3)

    assert record.get(a.ref).payload == "一"
    assert record.get(b.ref).payload == "二"


def test_content_only_ref_resolves_to_latest(record: Record) -> None:
    e = _append(record, "同内容")
    assert record.get(Ref(ref=e.ref.ref)).seq == e.seq


def test_wrong_fingerprint_is_rejected(record: Record) -> None:
    e = _append(record)
    with pytest.raises(UnknownRef):
        record.get(Ref(ref="deadbeef", seq=e.seq))


def test_unknown_ref_raises(record: Record) -> None:
    with pytest.raises(UnknownRef):
        record.get(Ref(ref="nope", seq=99))


# ------------------------------------------------------- 无歧视


def test_origin_is_recorded_but_does_not_change_entry_shape() -> None:
    """**三种来源写出的条目形状完全相同**——只有 ``provenance.origin`` 不同。

    用户 2026-10-25："不进行任意歧视。"
    """
    shapes = []
    for origin in (Kind.HUMAN, Kind.MODEL, Kind.TOOL):
        rec = Record()
        e = _append(rec, "同一件事", origin=origin)
        shapes.append((e.status, e.conflict, e.payload, e.instruction_seq))
    assert len(set(shapes)) == 1


def test_sequence_numbers_are_contiguous(record: Record) -> None:
    a = _append(record, "一", tick=1)
    b = record.supersede(a.ref, "二", snapshot=_snap(2), provenance=_prov(2))
    c = _append(record, "三", tick=3)
    assert [a.seq, b.seq, c.seq] == [1, 2, 3]


def test_head_follows_latest(record: Record) -> None:
    assert record.head() is None
    e = _append(record)
    assert record.head() == e.ref


def test_record_is_iterable_in_write_order(record: Record) -> None:
    payloads = ["一", "二", "三"]
    for i, p in enumerate(payloads, start=1):
        _append(record, p, tick=i)
    assert [e.payload for e in record] == payloads
