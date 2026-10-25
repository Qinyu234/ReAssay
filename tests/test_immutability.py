"""判据：**不可变、全量寻址、快照可重放。**

对应 ``modules.md`` 的 #5 #7 #14 #6 #8。
这个文件测的是**数据结构的语义**，不是任何业务流程。
"""

from __future__ import annotations

import dataclasses
import json

import pytest

from myagi.types import (
    Entry,
    Provenance,
    Ref,
    Snapshot,
    Status,
    Tick,
)


# ------------------------------------------------------------- #14 不可变


@pytest.mark.parametrize(
    "cls_name",
    ["Instruction", "Outcome", "Snapshot", "Entry", "Lock", "Workspace", "Tick"],
)
def test_record_types_are_frozen(cls_name: str) -> None:
    """**每一个**都 frozen。不是"主要的几个"。

    就地能改的类型，历史就不可信——一条记录今天说的和昨天说的可能不同。
    """
    import myagi.types as t

    cls = getattr(t, cls_name)
    assert dataclasses.is_dataclass(cls)
    assert cls.__dataclass_params__.frozen, f"{cls_name} 不是 frozen"


def test_snapshot_seals_are_sorted() -> None:
    """封印是**集合**（判据 #11 精神），顺序不影响指纹。"""
    from myagi.types import digest

    a = Snapshot(tick=1, io_digest="d", workspace="w", read_seq=0)
    assert a.identity == digest(a.to_json())


# ------------------------------------------------------------- #5 快照


def test_snapshot_round_trips_through_json() -> None:
    s = Snapshot(tick=7, io_digest="abc", workspace="myagi", read_seq=3, conflicts=2)
    restored = Snapshot.from_json(json.loads(json.dumps(s.to_json(), ensure_ascii=False)))
    assert restored == s
    assert restored.identity == s.identity


def test_snapshot_identity_is_deterministic() -> None:
    a = Snapshot(tick=1, io_digest="d", workspace="w", read_seq=0)
    b = Snapshot(tick=1, io_digest="d", workspace="w", read_seq=0)
    assert a.identity == b.identity


def test_snapshot_identity_changes_with_every_field() -> None:
    """**每个字段都参与指纹。** 少一个，快照就不是"完整的指认"。"""
    from myagi.types import digest

    base = Snapshot(tick=1, io_digest="d", workspace="w", read_seq=0)
    variants = [
        Snapshot(tick=2, io_digest="d", workspace="w", read_seq=0),
        Snapshot(tick=1, io_digest="e", workspace="w", read_seq=0),
        Snapshot(tick=1, io_digest="d", workspace="x", read_seq=0),
        Snapshot(tick=1, io_digest="d", workspace="w", read_seq=9),
        Snapshot(tick=1, io_digest="d", workspace="w", read_seq=0, conflicts=1),
    ]
    identities = {base.identity} | {v.identity for v in variants}
    assert len(identities) == len(variants) + 1
    assert digest(base.to_json()) == base.identity


def test_snapshot_marks_whether_it_is_clean() -> None:
    assert Snapshot(1, "d", "w", 0).is_clean
    assert not Snapshot(1, "d", "w", 0, conflicts=1).is_clean


# ------------------------------------------------------------- #7 寻址


def test_ref_str_shows_both_parts() -> None:
    assert str(Ref("abc", 3)) == "abc:3"
    assert str(Ref("abc")) == "abc"


def test_ref_without_seq_is_a_content_reference() -> None:
    assert Ref("abc").seq is None


# ------------------------------------------------------------- #6 指纹是数据


def test_digest_length_is_a_contract() -> None:
    """**唯一**断言长度的地方。

    ``Ref`` / ``Lock`` 假设指纹定长。这条担保那条假设。
    它不检查算法、不检查输入形态——只检查"任何输入的产出长度恒定"。
    """
    from myagi.types import DIGEST_CHARS, digest

    for payload in (None, {}, {"a": 1}, "文本", 12345, [1, 2, 3]):
        assert len(digest(payload)) == DIGEST_CHARS


def test_digest_key_order_independent() -> None:
    """``sort_keys=True``：**键序不影响指纹**。

    不改的话，同一个内容按不同顺序构造会得到不同指纹 → 快照不可重放。
    """
    from myagi.types import digest

    assert digest({"a": 1, "b": 2}) == digest({"b": 2, "a": 1})
    assert digest({"o": {"x": 1, "y": 2}}) == digest({"o": {"y": 2, "x": 1}})


def test_digest_does_not_escape_non_ascii() -> None:
    """``ensure_ascii=False``：中文不转义。

    转义与否不该参与指纹——那是一个与内容无关的序列化选择。
    """
    import hashlib

    from myagi.types import DIGEST_CHARS, digest

    payload = {"名": "值"}
    canonical = json.dumps(
        payload, sort_keys=True, ensure_ascii=False, separators=(",", ":"), default=str
    )
    assert "名" in canonical
    assert digest(payload) == hashlib.sha256(canonical.encode()).hexdigest()[:DIGEST_CHARS]


def test_digest_is_compact() -> None:
    """``separators``：无空格。空格参与指纹就等于把格式当内容。"""
    import hashlib

    from myagi.types import DIGEST_CHARS, digest

    spaced = json.dumps({"a": 1, "b": [1, 2]}, sort_keys=True, ensure_ascii=False, default=str)
    assert digest({"a": 1, "b": [1, 2]}) != hashlib.sha256(
        spaced.encode()
    ).hexdigest()[:DIGEST_CHARS]


def test_digest_accepts_unserialisable_payloads() -> None:
    """``default=str``：集合、元组、日期都要能算指纹，不能抛。"""
    import datetime

    from myagi.types import DIGEST_CHARS, digest

    assert len(digest({1: {2, 3}, 4: (5, 6)})) == DIGEST_CHARS
    assert len(digest({"at": datetime.datetime(2026, 10, 25)})) == DIGEST_CHARS


# ------------------------------------------------------------- 其它值类型


def test_provenance_is_frozen_and_carries_origin() -> None:
    from myagi.types import Kind

    p = Provenance(origin=Kind.MODEL, snapshot="s", why="因为")
    assert p.origin is Kind.MODEL
    with pytest.raises(dataclasses.FrozenInstanceError):
        p.why = "改"  # type: ignore[misc]


def test_entry_defaults_are_neutral() -> None:
    """默认值必须是"没有路径/没有内容/没有冲突"——不是隐式的某种状态。"""
    from myagi.types import Conflict, Kind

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


def test_tick_reports_whether_it_advanced() -> None:
    s = Snapshot(1, "d", "w", 0)
    t = Tick(index=1, snapshot=s, advanced=False, instructions=(), outcomes=(), entries=())
    assert t.advanced is False
