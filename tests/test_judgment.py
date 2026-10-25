"""行为判定：本版**只有拒绝**，测试锁住这件事。"""

from __future__ import annotations

import inspect

import pytest

from myagi import judgment
from myagi.judgment import Decision, DecisionKind, EvidenceRuleMissing


def test_authority_is_unresolved_refuses() -> None:
    with pytest.raises(EvidenceRuleMissing):
        judgment.authority_is_unresolved()


def test_entry_point_takes_no_arguments() -> None:
    """**入口不接受参数。**

    ``authorize(goal, snapshot, config)`` 这种签名承诺了"给定目标、快照、配置，
    我能判断"，而它实际只用上了"我不判断"。**接收参数就是承诺。**
    """
    sig = inspect.signature(judgment.authority_is_unresolved)
    assert list(sig.parameters) == []


def test_no_authorizer_class_exists() -> None:
    """没有可实例化的判定器——一个没有规则的东西不该有承载者。"""
    for name in ("Authorizer", "authorize", "check", "permission", "intent_config"):
        assert not hasattr(judgment, name), f"judgment.{name} 不该存在"


def test_decision_cannot_be_granted_or_denied() -> None:
    """判据 #2：模型不能自证有权。这条在**类型层面**成立。"""
    for forbidden in ("granted", "denied", "from_model", "from_environment"):
        assert not hasattr(Decision, forbidden)


def test_need_human_is_the_only_factory() -> None:
    d = Decision.need_human("要把 X 写进 docs/ 吗？")
    assert d.kind is DecisionKind.NEED_HUMAN
    assert d.question
