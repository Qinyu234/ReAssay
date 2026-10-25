"""judgment（行为判定）—— **未实现，且不允许被调用**。

## 唯一有确定语义的东西

``module-interfaces.md`` §6 自述"这是四条硬约束里唯一没有参照的部分"，
§11 又说 ``authorize`` 的判定规则"无参照，最需要从零设计"。

**没有判定规则就没有可判的行为。** 所以这里不写分支、不写默认值、
不写任何一条"看起来会做点什么"的路径。

上一版给每个方法写了完整签名（收 ``goal`` / ``snapshot`` / ``config``），
方法体是一句 ``raise``。mutation 测试在那里留下 51 个不可判分支。
当时的解释是"无害，因为什么都不做"——**那是错的**：

> **一个含 51 个不可判分支的模块，逻辑本身就有问题。**

缺陷不在测试覆盖，在**签名在撒谎**：签一个"给定目标、快照、配置我能判断"的函数，
实际只用上了"我不判断"。**接收参数就是承诺。**

## 本版形态

- **不接受用不上的参数**
- **没有分支**
- 只有一个异常类型，**只有一个入口**

真实签名等判定规则定下来再写。在那之前，写签名就是替人类拍板。
"""

from __future__ import annotations

from dataclasses import dataclass
from enum import Enum

__all__ = ["Decision", "DecisionKind", "EvidenceRuleMissing", "authority_is_unresolved"]


class EvidenceRuleMissing(NotImplementedError):
    """判定规则未定。**专用类型**——让调用方无法用裸 ``except NotImplementedError``
    把它和"这个功能暂未支持"混在一起。"""


class DecisionKind(str, Enum):
    """授权判断的三种结果。**本版只能构造 ``NEED_HUMAN``。**"""

    GRANTED = "granted"
    DENIED = "denied"
    NEED_HUMAN = "need_human"


@dataclass(frozen=True, slots=True)
class Decision:
    """授权判断的结果。

    **没有 ``granted`` / ``denied`` 工厂，也没有 ``from_model()``。**

    判据 #2：目标正当不等于有权执行；模型不能自证有权；环境只说世界是什么样。
    本版只保留 ``need_human``——那是唯一有确定语义的取值。
    """

    kind: DecisionKind
    question: str

    @classmethod
    def need_human(cls, question: str) -> Decision:
        """只有用户能判定"可以执行了"（``modules.md`` §3.4）。"""
        return cls(kind=DecisionKind.NEED_HUMAN, question=question)


def authority_is_unresolved() -> Decision:
    """**唯一入口。** 它拒绝给出任何授权判断。

    没有参数，因为**没有哪个参数能改变它的行为**——它永远表示"需要人来说"。

    为什么是函数不是类：没有状态可持有，没有配置可给。
    类会暗示"将来可以有实例"，而这件事的本质是**没有实例化空间**。
    """
    raise EvidenceRuleMissing(
        "授权判定规则未定（module-interfaces.md §11 第 3 项：无参照，最需要从零设计）。"
        "本仓库不提供占位判断——占位判断会让'目标正当'看起来能通过，"
        "而那正是判据 #2 要挡的。"
    )
