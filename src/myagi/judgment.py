"""judgment（行为判定）—— **本版只有接口，没有实现**。

对应 ``module-interfaces.md`` §6。承载判据 #2 #4 #15 #18。

## 为什么这里一行实现都没有

``module-interfaces.md`` §6 自己写着：

> **这是四条硬约束里唯一没有参照的部分。**

§11 又写着：

> **``authorize`` 的具体判定规则 —— 无参照，最需要从零设计**

那就不能顺手写一个。**写一个"看起来合理"的 ``authorize``，
比不写更危险**：它会给"目标正当"提供一条看起来能通过的路径，
而那正是判据 #2 (``Goal is not authorization``) 要挡的东西。

所以这里只有**类型**和**抛未实现的方法**。占位说明将来调用方怎么写，
但不替人类决定规则。

## 已经确定的、可以用代码表达的部分

有一条不是判定规则，是**结构约束**，可以直接写成类型：

> **只有用户能判定"可以执行了"**（``modules.md`` §3.4）

模型不能判（违反 #2），环境不能判（它只说世界是什么样）。
所以 ``Decision`` 的三种取值里，``NeedHuman`` **只能是人类给的**——
这条用 ``Decision.from_*`` 的工厂方法表达：没有 ``Decision.from_model()``。
"""

from __future__ import annotations

from dataclasses import dataclass
from enum import Enum
from typing import Any

from .types import Ref, Snapshot

__all__ = [
    "Decision",
    "DecisionKind",
    "Authorizer",
    "UserInteraction",
    "Violation",
    "Access",
    "Permission",
    "intent_config",
    "authorize",
    "check",
    "permission",
]


class DecisionKind(str, Enum):
    GRANTED = "granted"
    DENIED = "denied"
    NEED_HUMAN = "need_human"


@dataclass(frozen=True, slots=True)
class Decision:
    """授权判断的结果。

    **没有 ``Decision.from_model()``。** 这不是遗漏——
    判据 #2 说目标正当不等于有权执行，模型无法自证有权。
    """

    kind: DecisionKind
    scope: str = ""
    reason: str = ""
    question: str = ""

    @classmethod
    def granted(cls, scope: str) -> Decision:
        return cls(kind=DecisionKind.GRANTED, scope=scope)

    @classmethod
    def denied(cls, reason: str) -> Decision:
        return cls(kind=DecisionKind.DENIED, reason=reason)

    @classmethod
    def need_human(cls, question: str) -> Decision:
        """**只能由人类交互面产生。** 模型不能自己调用这个。"""
        return cls(kind=DecisionKind.NEED_HUMAN, question=question)


class UserInteraction:
    """用户交互面的抽象。

    **这是 ``Decision.need_human`` 的唯一合法来源。**
    把"谁在回答"显式化，是因为"只有用户能判定可以执行了"这条约束
    在实现上很容易被绕过——模型生成一句 ``question`` 再自己回答一遍，
    代码层面看不出来。类型层面能挡一部分。
    """

    def ask(self, question: str) -> str:
        raise NotImplementedError(
            "用户交互面未接。module-interfaces.md §0.1 定的是 TS UI 组件；"
            "本版是零 I/O 骨架，没有接任何 UI。"
        )


class Authorizer:
    """判定的承载者。

    ``authorize`` 的签名照抄 ``module-interfaces.md`` §6.2，便于将来实现时对齐。
    """

    def authorize(self, goal: str, snapshot: Snapshot, config: Any) -> Decision:
        raise NotImplementedError(
            "authorize 的判定规则未定（module-interfaces.md §11 第 3 项：无参照，"
            "最需要从零设计）。本仓库拒绝用占位实现代替判据——"
            "占位实现会让'目标正当'看起来能通过，那正是判据 #2 要挡的。"
        )

    def check(self, config: Any, snapshot: Snapshot) -> list[Violation]:
        raise NotImplementedError(
            "check 需要先知道'判据'如何被表示为数据（判据 #4）。未定。"
        )

    def permission(self, asset: str, actor: str, snapshot: Snapshot) -> Access:
        raise NotImplementedError(
            "permission 的四类（读/写/执行/管理，判据 #15）的落地形态未定。"
        )


@dataclass(frozen=True, slots=True)
class Violation:
    """判据被改动的一次具体记录。"""

    rule: str
    detail: str
    at: Ref | None = None


@dataclass(frozen=True, slots=True)
class Access:
    kind: str
    """``read`` | ``write`` | ``execute`` | ``manage``"""

    allowed: bool
    reason: str = ""


class Permission(str, Enum):
    READ = "read"
    WRITE = "write"
    EXECUTE = "execute"
    MANAGE = "manage"


def intent_config(business: str) -> Any:
    """判据 #18：意图配置 = 本质复杂度设置。**未实现**。

    用户 2026-10-25：bootstrap coding agent 如何产出意图配置，"还在具体思考"。
    """
    raise NotImplementedError(
        "intent_config 未实现：bootstrap agent 的形态用户仍在思考"
        "（module-interfaces.md §11 第 4 项）。"
    )


# 模块级便捷函数：签名固定，实现一律抛未实现，避免"看起来能用"
def authorize(goal: str, snapshot: Snapshot, config: Any) -> Decision:
    return Authorizer().authorize(goal, snapshot, config)


def check(config: Any, snapshot: Snapshot) -> list[Violation]:
    return Authorizer().check(config, snapshot)


def permission(asset: str, actor: str, snapshot: Snapshot) -> Access:
    return Authorizer().permission(asset, actor, snapshot)
