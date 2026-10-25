"""行为判定：本版**只有接口**，测试锁住"还没实现"这件事。"""

from __future__ import annotations

import pytest

from myagi import judgment
from myagi.judgment import Decision, DecisionKind, UserInteraction
from myagi.types import Snapshot


def _snap() -> Snapshot:
    return Snapshot(version="v0", tick=1, now=0.0, head=None)


@pytest.mark.parametrize(
    "call",
    [
        lambda: judgment.authorize("做 X", _snap(), object()),
        lambda: judgment.check(object(), _snap()),
        lambda: judgment.permission("docs/", "model", _snap()),
        lambda: judgment.intent_config("这个业务"),
    ],
)
def test_every_judgment_entry_point_refuses_to_guess(call) -> None:  # type: ignore[no-untyped-def]
    """**未实现的必须显式拒绝。**

    写一个"看起来合理"的 authorize，比不写更危险——
    它给"目标正当"提供了一条看起来能通过的路径，而那正是判据 #2 要挡的。
    """
    with pytest.raises(NotImplementedError):
        call()


def test_decision_has_no_model_factory() -> None:
    """判据 #2：模型不能自证有权。

    这条在类型层面成立——``Decision`` 没有 ``from_model()``。
    """
    assert not hasattr(Decision, "from_model")
    assert not hasattr(Decision, "from_environment")


def test_need_human_is_the_only_escape() -> None:
    """只有用户能判定"可以执行了"（modules.md §3.4）。"""
    d = Decision.need_human("要把 X 写进 docs/ 吗？")
    assert d.kind is DecisionKind.NEED_HUMAN
    assert d.question


def test_user_interaction_is_not_wired() -> None:
    """用户交互面未接——显式抛，不假装有人在。"""
    with pytest.raises(NotImplementedError):
        UserInteraction().ask("可以执行了吗？")
