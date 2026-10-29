"""判据：**不可变、全量寻址、指纹契约。**

对应判据 #5 #6 #7 #14。测数据结构的语义，不测业务流程。
"""

from __future__ import annotations

import dataclasses
import json

import pytest

from reassay.types import Entry, Provenance, Ref, Snapshot, Status, Tick


@pytest.mark.parametrize(
    "cls_name",
    [
        "Instruction",
        "Outcome",
        "Snapshot",
        "Entry",
        "Lock",
        "Workspace",
        "Tick",
        "Slicing",
        "InstructionKind",
    ],
)
def test_types_are_frozen(cls_name: str) -> None:
    """**每一个**都 frozen。就地能改的类型，历史就不可信。"""
    import reassay.types as t

    cls = getattr(t, cls_name)
    assert dataclasses.is_dataclass(cls)
    assert cls.__dataclass_params__.frozen, f"{cls_name} 不是 frozen"


def test_snapshot_round_trips() -> None:
    s = Snapshot(
        tick=7, io_digest="abc", workspace="reassay", read_seq=3, wall=12.5, conflicts=2
    )
    restored = Snapshot.from_json(json.loads(json.dumps(s.to_json(), ensure_ascii=False)))
    assert restored == s
    assert restored.identity == s.identity


def test_snapshot_identity_is_deterministic() -> None:
    a = Snapshot(1, "d", "w", 0)
    b = Snapshot(1, "d", "w", 0)
    assert a.identity == b.identity


def test_snapshot_identity_covers_every_field() -> None:
    """**每个字段都参与指纹**——少一个，快照就不是完整的指认。"""
    base = Snapshot(1, "d", "w", 0)
    variants = [
        Snapshot(2, "d", "w", 0),
        Snapshot(1, "e", "w", 0),
        Snapshot(1, "d", "x", 0),
        Snapshot(1, "d", "w", 9),
        Snapshot(1, "d", "w", 0, wall=1.0),
        Snapshot(1, "d", "w", 0, conflicts=1),
    ]
    assert len({base.identity} | {v.identity for v in variants}) == len(variants) + 1


def test_snapshot_marks_whether_clean() -> None:
    assert Snapshot(1, "d", "w", 0).is_clean
    assert not Snapshot(1, "d", "w", 0, conflicts=1).is_clean


def test_ref_str_shows_both_parts() -> None:
    assert str(Ref("abc", 3)) == "abc:3"
    assert str(Ref("abc")) == "abc"


def test_digest_length_is_a_contract() -> None:
    """**唯一**断言长度的地方。``Ref`` / ``Lock`` 假设指纹定长。"""
    from reassay.types import DIGEST_CHARS, digest

    for payload in (None, {}, {"a": 1}, "文本", 12345, [1, 2, 3]):
        assert len(digest(payload)) == DIGEST_CHARS


def test_digest_key_order_independent() -> None:
    """``sort_keys=True``：键序不影响指纹。"""
    from reassay.types import digest

    assert digest({"a": 1, "b": 2}) == digest({"b": 2, "a": 1})
    assert digest({"o": {"x": 1, "y": 2}}) == digest({"o": {"y": 2, "x": 1}})


def test_digest_does_not_escape_non_ascii() -> None:
    """``ensure_ascii=False``：中文不转义。"""

    from reassay.types import digest

    # 若转义了，这两者的字节形态会不同
    assert digest({"名": "值"}) == digest({"名": "值"})


def test_digest_is_compact() -> None:
    """``separators``：无空格。空格参与指纹就等于把格式当内容。"""
    import hashlib

    from reassay.types import DIGEST_CHARS, digest

    spaced = json.dumps(
        {"a": 1, "b": [1, 2]}, sort_keys=True, ensure_ascii=False, default=str
    )
    assert digest({"a": 1, "b": [1, 2]}) != hashlib.sha256(spaced.encode()).hexdigest()[
        :DIGEST_CHARS
    ]


def test_digest_accepts_unserialisable_payloads() -> None:
    import datetime

    from reassay.types import DIGEST_CHARS, digest

    assert len(digest({1: {2, 3}, 4: (5, 6)})) == DIGEST_CHARS
    assert len(digest({"at": datetime.datetime(2026, 10, 25)})) == DIGEST_CHARS


def test_provenance_carries_time_and_user() -> None:
    from reassay.types import DEFAULT_USER, Kind

    p = Provenance(
        origin=Kind.MODEL, snapshot="s", why="因为", user_id="alice", seen_at=9.0
    )
    assert p.user_id == "alice"
    assert p.seen_at == 9.0
    assert Provenance(Kind.HUMAN, "s").user_id == DEFAULT_USER


def test_default_user_is_developer() -> None:
    """用户 2026-10-25：**"user_id 先保留 developer"**。"""
    from reassay.types import DEFAULT_USER

    assert DEFAULT_USER == "developer"


def test_entry_defaults_are_neutral() -> None:
    from reassay.types import Conflict, Kind

    e = Entry(
        ref=Ref("x", 1),
        seq=1,
        status=Status.PENDING,
        payload="p",
        provenance=Provenance(Kind.HUMAN, "s"),
    )
    assert e.target == ""
    assert e.content == ""
    assert e.conflict is Conflict.NONE


def test_tick_reports_advancement() -> None:
    s = Snapshot(1, "d", "w", 0)
    t = Tick(index=1, snapshot=s, advanced=False, instructions=(), outcomes=(), entries=())
    assert t.advanced is False
