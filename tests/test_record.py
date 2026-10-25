"""记录面：把判据 #1 #5 #7 #9 #14 变成能跑的断言。"""

from __future__ import annotations

import dataclasses

import pytest

from myagi.record import AlreadyFinal, NotVerified, Record, UnknownRef
from myagi.types import Evidence, Provenance, Ref, Snapshot, Status


def _snap(tick: int) -> Snapshot:
    return Snapshot(version="v0", tick=tick, now=float(tick), head=None)


# ---------------------------------------------------------------- 判据 #14


def test_entry_is_immutable(record: Record) -> None:
    """#14：条目不可变。frozen dataclass——就地改会抛。"""
    entry = record.append("提案", snapshot=_snap(1), actor="model")
    with pytest.raises(dataclasses.FrozenInstanceError):
        entry.payload = "偷偷改"  # type: ignore[misc]


def test_edit_produces_new_entry_and_keeps_old(record: Record) -> None:
    """#14 + #9：edit 产生新条目，旧条目**留在库里**，状态转 superseded。"""
    old = record.append("原稿", snapshot=_snap(1), actor="human")
    new = record.edit(old.ref, "改稿", snapshot=_snap(2), actor="human", why="措辞")

    assert new.ref != old.ref
    assert record.get(old.ref).payload == "原稿"  # 旧内容原样还在
    assert record.get(old.ref).status is Status.SUPERSEDED
    assert record.get(new.ref).status is Status.DRAFT
    assert record.get(new.ref).supersedes == old.ref
    assert len(record) == 2  # 没有删除


def test_superseded_entry_stays_addressable(record: Record) -> None:
    """#9：绝不静默替换——被取代的仍然能取回、能 blame。"""
    old = record.append("旧", snapshot=_snap(1), actor="human")
    record.edit(old.ref, "新", snapshot=_snap(2), actor="human")
    assert record.get(old.ref).payload == "旧"
    assert record.blame(old.ref).actor == "human"


# ---------------------------------------------------------------- 判据 #5


def test_every_entry_carries_snapshot(record: Record) -> None:
    """#5：任何操作必须指认快照。"""
    s = _snap(7)
    entry = record.append("写点东西", snapshot=s, actor="human")
    assert record.blame(entry.ref).snapshot == s.identity


def test_why_is_recorded_verbatim(record: Record) -> None:
    entry = record.append("x", snapshot=_snap(1), actor="tool", why="因为 y")
    assert record.blame(entry.ref).why == "因为 y"


# ---------------------------------------------------------------- 判据 #7


def test_ref_is_total_and_self_contained(record: Record) -> None:
    """#7：全量寻址——拿着 Ref 就能取，不依赖父节点。"""
    e1 = record.append("一", snapshot=_snap(1), actor="human")
    e2 = record.append("二", snapshot=_snap(2), actor="human")
    record.append("三", snapshot=_snap(3), actor="human")

    assert record.get(e1.ref).payload == "一"
    assert record.get(e2.ref).payload == "二"


def test_content_only_ref_resolves_to_latest(record: Record) -> None:
    """只拿内容指纹（没有 seq）也能定位——指向最新一条。"""
    e = record.append("同内容", snapshot=_snap(1), actor="human")
    ref_no_seq = Ref(ref=e.ref.ref)
    assert record.get(ref_no_seq).seq == e.seq


def test_wrong_content_fingerprint_is_rejected(record: Record) -> None:
    """seq 对但内容指纹不符 → 显式报错，不是返回错的东西。"""
    e = record.append("原文", snapshot=_snap(1), actor="human")
    forged = Ref(ref="deadbeef", seq=e.seq)
    with pytest.raises(UnknownRef):
        record.get(forged)


def test_unknown_ref_raises(record: Record) -> None:
    with pytest.raises(UnknownRef):
        record.get(Ref(ref="nope", seq=99))


# ---------------------------------------------------------------- 判据 #1


def test_append_always_starts_as_draft(record: Record) -> None:
    """#1：提案不是事实。append 出来的永远是 draft。"""
    entry = record.append("我认为 X", snapshot=_snap(1), actor="model")
    assert entry.status is Status.DRAFT
    assert entry.verified_by is None


def test_verify_is_not_implemented_and_says_why(record: Record) -> None:
    """verify 的判定规则未定——必须**显式拒绝**，不许悄悄放行。

    这是本仓库的第一个待定项。测试锁住它：
    将来有人想让它"先返回 True"，这条测试会拦下来。
    """
    entry = record.append("我认为 X", snapshot=_snap(1), actor="model")
    evidence = Evidence(kind="command-exit", payload="0", snapshot=_snap(1).identity)

    with pytest.raises(NotImplementedError) as exc:
        record.verify(entry.ref, evidence)
    assert "未定" in str(exc.value)
    assert record.get(entry.ref).status is Status.DRAFT  # 没有被动过


def test_verify_rejects_shape_only_evidence(record: Record) -> None:
    """证据必须三项俱全——形状先管住，哪怕规则还没定。"""
    entry = record.append("x", snapshot=_snap(1), actor="model")
    with pytest.raises(NotVerified):
        record.verify(entry.ref, Evidence(kind="", payload="", snapshot=""))


def test_verified_entry_cannot_be_edited_in_place(record: Record) -> None:
    """事实不能回头改；要改就叠一条新的记录。"""
    entry = record.append("旧事实", snapshot=_snap(1), actor="human")
    obj = dataclasses.replace(entry, status=Status.VERIFIED)
    record._entries[entry.seq] = obj  # 仅测试内部：伪造一条已验证条目
    with pytest.raises(AlreadyFinal):
        record.edit(entry.ref, "改", snapshot=_snap(2), actor="human")


# ---------------------------------------------------------------- 其它


def test_head_follows_last_append(record: Record) -> None:
    assert record.head() is None
    e = record.append("一", snapshot=_snap(1), actor="human")
    assert record.head() == e.ref


def test_head_scope_is_explicitly_unimplemented(record: Record) -> None:
    """作用域语义没定——显式拒绝，不静默忽略。"""
    with pytest.raises(NotImplementedError):
        record.head(scope="docs")


def test_entries_returns_copy_per_call(record: Record) -> None:
    record.append("一", snapshot=_snap(1), actor="human")
    a = record.entries()
    b = record.entries()
    assert a == b and a is not b


def test_actor_is_not_discriminated(record: Record) -> None:
    """human / model / tool 无歧视——三种都能写条目，没有特权通道。"""
    for actor in ("human", "model", "tool"):
        e = record.append(f"{actor} 写的", snapshot=_snap(1), actor=actor)
        assert record.get(e.ref).provenance.actor == actor


def test_record_is_iterable_in_write_order(record: Record) -> None:
    """``__iter__`` 等于 ``entries()``，顺序是写入顺序。

    mutation 报告 D-3：杀掉"迭代顺序错乱"的变异体。
    """
    payloads = ["一", "二", "三"]
    for i, p in enumerate(payloads):
        record.append(p, snapshot=_snap(i), actor="human")

    assert [e.payload for e in record] == payloads
    assert list(record) == list(record.entries())


def test_request_is_hashable_and_distinguishes_fields() -> None:
    """``Request`` 可作 dict/set 的键，且不同请求不撞。

    mutation 报告 D-4：杀掉"__hash__ 退化成常量"的变异体。
    反例搜索：若 hash 恒为同一值，两个不同 kind 的请求会落到同一个桶里——
    这里直接检查它们的 hash 不相等（在实际取值上足够）。
    """
    from myagi.types import Kind, Request

    a = Request(id="a", kind=Kind.MODEL, snapshot="s1")
    b = Request(id="b", kind=Kind.MODEL, snapshot="s1")
    c = Request(id="a", kind=Kind.ENVIRONMENT, snapshot="s1")

    assert hash(a) != hash(b)
    assert hash(a) != hash(c)
    assert len({a, b, c}) == 3
    assert {a: "x"}[a] == "x"
