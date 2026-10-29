"""判据：**两段式历史——pending 与 verified 分开。**

> 用户 2026-10-25：**"执行 I/O 指令，进行更改，内部 log(pending, verified)。"**

第二段**没有实现**，因为没有"什么算证据"的判据。
"""

from __future__ import annotations

import dataclasses

import pytest
from conftest import cause_conflict, read, write

from reassay.io_gate import FakeIoFile
from reassay.judgment import EvidenceRuleMissing
from reassay.metronome import Metronome
from reassay.record import AlreadyFinal, NotVerified, Record, UnknownRef
from reassay.types import (
    Conflict,
    Evidence,
    Kind,
    Provenance,
    Ref,
    Snapshot,
    Status,
)


def _snap(tick: int = 1) -> Snapshot:
    return Snapshot(tick=tick, io_digest=f"d{tick}", workspace="m", read_seq=tick, wall=0.0)


def _prov(tick: int = 1, origin: Kind = Kind.HUMAN) -> Provenance:
    return Provenance(origin=origin, snapshot=_snap(tick).identity)


def _add(rec: Record, payload: str = "x", tick: int = 1, **kw: object) -> object:
    return rec.append(
        payload,
        snapshot=_snap(tick),
        provenance=_prov(tick, kw.pop("origin", Kind.HUMAN)),  # type: ignore[arg-type]
        **kw,  # type: ignore[arg-type]
    )


def test_append_is_always_pending(record: Record) -> None:
    e = _add(record, "我认为 X", origin=Kind.MODEL)
    assert e.status is Status.PENDING
    assert e.verified_by is None


def test_successful_instruction_is_still_pending(
    metronome: Metronome, io: FakeIoFile
) -> None:
    io.write(write(1, "docs/new.md", "内容"))
    assert metronome.tick().entries[0].status is Status.PENDING


def test_verify_refuses_to_guess(record: Record) -> None:
    e = _add(record, "我认为 X")
    with pytest.raises(EvidenceRuleMissing) as exc:
        record.verify(e.ref, Evidence("k", "p", _snap().identity))
    assert "未定" in str(exc.value)
    assert record.get(e.ref).status is Status.PENDING


def test_verify_rejects_incomplete_evidence(record: Record) -> None:
    e = _add(record)
    with pytest.raises(NotVerified):
        record.verify(e.ref, Evidence("", "", ""))


def test_conflict_entry_is_pending(metronome: Metronome, io: FakeIoFile) -> None:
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


def test_entry_is_immutable(record: Record) -> None:
    e = _add(record)
    with pytest.raises(dataclasses.FrozenInstanceError):
        e.payload = "改"  # type: ignore[misc]


def test_supersede_keeps_old(record: Record) -> None:
    old = _add(record, "原稿")
    new = record.supersede(old.ref, "改稿", snapshot=_snap(2), provenance=_prov(2))
    assert record.get(old.ref).payload == "原稿"
    assert record.get(old.ref).status is Status.SUPERSEDED
    assert record.get(new.ref).status is Status.PENDING
    assert len(record) == 2


def test_edit_only_touches_pending(record: Record) -> None:
    e = _add(record)
    record._entries[e.seq] = dataclasses.replace(e, status=Status.VERIFIED)
    with pytest.raises(AlreadyFinal, match="不能再 edit"):
        record.edit(e.ref, "改", snapshot=_snap(2), provenance=_prov(2))


def test_void_marks_superseded(record: Record) -> None:
    e = _add(record, "将被作废")
    record.void([e.ref])
    assert record.get(e.ref).status is Status.SUPERSEDED
    assert len(record) == 1


def test_append_fills_every_field(record: Record) -> None:
    """**逐字段**验证构造——不这样的话"把 A 赋给 B"杀不掉。"""
    snap = _snap(3)
    prov = _prov(3, Kind.MODEL)
    e = record.append(
        "载荷",
        snapshot=snap,
        provenance=prov,
        instruction_seq=42,
        target="docs/x.md",
        content="原文",
        conflict=Conflict.LOCKED,
    )
    assert e.payload == "载荷"
    assert e.provenance is prov
    assert e.instruction_seq == 42
    assert e.target == "docs/x.md"
    assert e.content == "原文"
    assert e.conflict is Conflict.LOCKED
    assert e.status is Status.PENDING


def test_ref_is_total(record: Record) -> None:
    a = _add(record, "一", tick=1)
    b = _add(record, "二", tick=2)
    _add(record, "三", tick=3)
    assert record.get(a.ref).payload == "一"
    assert record.get(b.ref).payload == "二"


def test_content_only_ref(record: Record) -> None:
    e = _add(record, "同内容")
    assert record.get(Ref(ref=e.ref.ref)).seq == e.seq


def test_wrong_fingerprint_rejected(record: Record) -> None:
    e = _add(record)
    with pytest.raises(UnknownRef):
        record.get(Ref(ref="deadbeef", seq=e.seq))


def test_by_seq(record: Record) -> None:
    e = _add(record, "第一条")
    assert record.by_seq(e.seq) is e
    assert record.by_seq(999) is None


def test_head_follows_latest(record: Record) -> None:
    assert record.head() is None
    e = _add(record)
    assert record.head() == e.ref


def test_sequence_is_contiguous(record: Record) -> None:
    a = _add(record, "一", tick=1)
    b = record.supersede(a.ref, "二", snapshot=_snap(2), provenance=_prov(2))
    c = _add(record, "三", tick=3)
    assert [a.seq, b.seq, c.seq] == [1, 2, 3]
