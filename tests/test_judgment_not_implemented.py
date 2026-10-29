"""判据：**判定层还没有规则，所以它必须拒绝。**

> ``module-interfaces.md`` §6：**"这是四条硬约束里唯一没有参照的部分。"**

这个文件**全部是"没实现"的断言**。一个"看起来能判断"的占位实现，
比不实现更危险——它给"目标正当"提供了一条看起来能通过的路径。
"""

from __future__ import annotations

import inspect

import pytest

from reassay import judgment
from reassay.judgment import Decision, DecisionKind, EvidenceRuleMissing
from reassay.record import Record
from reassay.types import Evidence, Kind, Provenance, Snapshot


def test_authority_is_unresolved_refuses() -> None:
    with pytest.raises(EvidenceRuleMissing):
        judgment.authority_is_unresolved()


def test_entry_point_takes_no_arguments() -> None:
    """**入口不接受参数。** 接收参数就是承诺。"""
    assert list(inspect.signature(judgment.authority_is_unresolved).parameters) == []


def test_public_contract_is_minimal() -> None:
    expected = {
        "Decision",
        "DecisionKind",
        "EvidenceRuleMissing",
        "authority_is_unresolved",
    }
    assert set(judgment.__all__) == expected


def test_no_authorizer_class() -> None:
    for name in ("Authorizer", "authorize", "check", "permission", "intent_config"):
        assert not hasattr(judgment, name)


def test_decision_has_no_positive_factories() -> None:
    """判据 #2：模型不能自证有权。**类型层面**成立。"""
    for forbidden in ("granted", "denied", "from_model", "from_environment"):
        assert not hasattr(Decision, forbidden)


def test_need_human_is_the_only_factory() -> None:
    d = Decision.need_human("要把 X 写进 docs/ 吗？")
    assert d.kind is DecisionKind.NEED_HUMAN


def test_decision_kind_has_three_values() -> None:
    assert {k.value for k in DecisionKind} == {"granted", "denied", "need_human"}


def test_evidence_rule_missing_is_distinguishable() -> None:
    """专用异常——不能用裸 ``except NotImplementedError`` 混过去。"""
    assert issubclass(EvidenceRuleMissing, NotImplementedError)


def test_verify_uses_the_same_refusal() -> None:
    """``record.verify`` 与 ``authorize`` 是同一问题的两面。"""
    rec = Record()
    snap = Snapshot(1, "d", "w", 0)
    e = rec.append(
        "x",
        snapshot=snap,
        provenance=Provenance(origin=Kind.HUMAN, snapshot=snap.identity),
    )
    with pytest.raises(EvidenceRuleMissing):
        rec.verify(e.ref, Evidence("k", "p", snap.identity))
