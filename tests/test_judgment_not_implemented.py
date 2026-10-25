"""判据：**判定层还没有规则，所以它必须拒绝。**

> ``module-interfaces.md`` §6：**"这是四条硬约束里唯一没有参照的部分。"**
> §11：**"``authorize`` 的具体判定规则 —— 无参照，最需要从零设计。"**

这个文件**全部是"没实现"的断言**。听起来奇怪，但它是本仓库最重要的一组：

一个"看起来能判断"的占位实现，比不实现更危险——
它给"目标正当"提供了一条看起来能通过的路径，而那正是判据 #2 要挡的。
"""

from __future__ import annotations

import inspect

import pytest

from myagi import judgment
from myagi.judgment import Decision, DecisionKind, EvidenceRuleMissing
from myagi.record import Record
from myagi.types import Evidence, Kind, Provenance, Snapshot


# ------------------------------------------------------ 唯一的入口


def test_authority_is_unresolved_refuses() -> None:
    with pytest.raises(EvidenceRuleMissing):
        judgment.authority_is_unresolved()


def test_entry_point_takes_no_arguments() -> None:
    """**入口不接受参数。**

    ``authorize(goal, snapshot, config)`` 这种签名承诺了"给定目标、快照、配置，
    我能判断"，而它实际只用上了"我不判断"。**接收参数就是承诺。**
    """
    assert list(inspect.signature(judgment.authority_is_unresolved).parameters) == []


def test_only_one_public_entry() -> None:
    """``judgment`` 对外只有一件事：拒绝。

    **以 ``__all__`` 为准**，不看 ``dir()``——后者会带出
    ``Enum`` / ``dataclass`` 这类 import 进来的东西，那不是对外契约。
    """
    expected = {
        "Decision",
        "DecisionKind",
        "EvidenceRuleMissing",
        "authority_is_unresolved",
    }
    assert set(judgment.__all__) == expected, (
        f"对外契约多了或少了：{set(judgment.__all__) ^ expected}"
    )


def test_no_callable_except_the_refusal() -> None:
    """``__all__`` 里的可调用对象只有 ``authority_is_unresolved`` 和两个类型。"""
    callables = {
        name for name in judgment.__all__ if callable(getattr(judgment, name))
    }
    assert callables == {"Decision", "DecisionKind", "EvidenceRuleMissing",
                         "authority_is_unresolved"}


# ------------------------------------------------------ 不许有承载者


def test_no_authorizer_class() -> None:
    """没有可实例化的判定器——一个没有规则的东西不该有承载者。"""
    for name in ("Authorizer", "authorize", "check", "permission", "intent_config"):
        assert not hasattr(judgment, name)


def test_decision_has_no_positive_factories() -> None:
    """判据 #2：模型不能自证有权。**类型层面**成立。"""
    for forbidden in ("granted", "denied", "from_model", "from_environment"):
        assert not hasattr(Decision, forbidden), (
            f"Decision.{forbidden} 不该存在——能构造出'已授权'"
            "就意味着某处可以单方面授权"
        )


def test_need_human_is_the_only_factory() -> None:
    d = Decision.need_human("要把 X 写进 docs/ 吗？")
    assert d.kind is DecisionKind.NEED_HUMAN
    assert d.question


def test_decision_kind_has_three_values_but_only_one_constructible() -> None:
    """三种取值在类型里存在（将来要用），但只有一种有工厂。"""
    assert {k.value for k in DecisionKind} == {"granted", "denied", "need_human"}


# ------------------------------------------------------ 错误类型


def test_evidence_rule_missing_is_distinguishable() -> None:
    """**专用异常**——让调用方无法用裸 ``except NotImplementedError``
    把它和"这个功能暂未支持"混在一起。"""
    assert issubclass(EvidenceRuleMissing, NotImplementedError)

    with pytest.raises(EvidenceRuleMissing):
        judgment.authority_is_unresolved()


# ------------------------------------------------------ record.verify 同源


def test_verify_uses_the_same_refusal() -> None:
    """``record.verify`` 与 ``authorize`` 是同一问题的两面：

    **定义证据，就是定义什么算成功。**
    所以它抛同一个异常，而不是自己的。
    """
    rec = Record()
    snap = Snapshot(tick=1, io_digest="d", workspace="w", read_seq=0)
    e = rec.append(
        "x", snapshot=snap, provenance=Provenance(origin=Kind.HUMAN, snapshot=snap.identity)
    )
    with pytest.raises(EvidenceRuleMissing):
        rec.verify(e.ref, Evidence(kind="k", payload="p", snapshot=snap.identity))
