"""工作契约：**Goal 说明要什么，Eval 说明怎么判，Policy 说明怎么做。**

三者是数据，不是代码路径（01 §6.4）。这一版只做四件事：

1. `Goal` 保留原始来源与未决假设；
2. `Eval` 允许 `scored=False`——评测未就绪时，**未评分要显式**，不能假装通过；
3. `GoalEvalMap` 检查每条判据是否挂在 Goal 上，暴露未覆盖项；
4. `EvaluationContract.pin` + `OptimizationRun` 让**同一次优化不能改判据**（H4）。

`IntentConfig` 的 `confirmed` **不是授权**：确认目标不等于允许执行任何动作（H2）。
真正的授权只在 `grants` 里。
"""

from __future__ import annotations

import hashlib
import json
from dataclasses import dataclass
from enum import Enum

__all__ = [
    "Goal",
    "EvalCriterion",
    "Eval",
    "GoalEvalMap",
    "Policy",
    "ConfigStatus",
    "IntentConfig",
    "EvaluationContract",
    "OptimizationRun",
    "ContractError",
    "ObjectiveRewrite",
    "EvaluationUndecided",
]


class ContractError(Exception):
    """契约层错误基类。"""


class ObjectiveRewrite(ContractError):
    """同一次优化里试图改掉 Goal/Eval。**H4 的直接违反。**"""


class EvaluationUndecided(ContractError):
    """评分规则/评测基础设施未就绪。**不返回 0 分，也不返回通过。**"""


@dataclass(frozen=True, slots=True)
class Goal:
    """最小启动条件。**不是授权。**"""

    statement: str
    source: str
    assumptions: tuple[str, ...] = ()

    def __post_init__(self) -> None:
        if not self.statement.strip():
            raise ValueError("Goal 不能为空。")
        if not self.source.strip():
            raise ValueError("Goal 必须保留来源；没有来源的目标无法追责。")


@dataclass(frozen=True, slots=True)
class EvalCriterion:
    """一条可测的成功条件。

    `scored=False` 表示"知道要看什么，但还没有评分办法"。
    这种条目必须显式存在，而不是从 Eval 里删掉。
    """

    criterion_id: str
    statement: str
    evidence_kind: str | None
    scored: bool = True

    def __post_init__(self) -> None:
        if not self.criterion_id.strip():
            raise ValueError("判据必须有 id。")
        if not self.statement.strip():
            raise ValueError(f"判据 {self.criterion_id!r} 不能为空。")
        if self.scored and not self.evidence_kind:
            raise ValueError(
                f"判据 {self.criterion_id!r} 标记为可评分却没有 evidence_kind；"
                "要么给出证据类型，要么明确 scored=False。"
            )


@dataclass(frozen=True, slots=True)
class Eval:
    """一组判据。**不假定它穷尽全部 Taste。**"""

    criteria: tuple[EvalCriterion, ...]

    def __post_init__(self) -> None:
        ids = [item.criterion_id for item in self.criteria]
        if len(ids) != len(set(ids)):
            raise ValueError("判据 id 不能重复。")

    @property
    def unscored(self) -> tuple[EvalCriterion, ...]:
        return tuple(item for item in self.criteria if not item.scored)


@dataclass(frozen=True, slots=True)
class GoalEvalMap:
    """判据到 Goal 条款的挂接。**覆盖检查，不是评分。**

    `links` 里第二项是 Goal 条款的引用（自由文本 id 或路径）。
    这一版只校验"判据存在"，不假装能判断语义是否真的对上。
    """

    goal: Goal
    eval: Eval
    links: tuple[tuple[str, str], ...]

    def __post_init__(self) -> None:
        known = {item.criterion_id for item in self.eval.criteria}
        for criterion_id, clause in self.links:
            if criterion_id not in known:
                raise ValueError(f"链接指向未知判据 {criterion_id!r}。")
            if not clause.strip():
                raise ValueError(f"判据 {criterion_id!r} 的 Goal 条款引用为空。")

    @property
    def uncovered(self) -> tuple[EvalCriterion, ...]:
        """没有被挂到 Goal 上的判据。**非空就不是完整覆盖。**"""
        linked = {criterion_id for criterion_id, _ in self.links}
        return tuple(
            item for item in self.eval.criteria if item.criterion_id not in linked
        )

    def require_covered(self) -> None:
        missing = self.uncovered
        if missing:
            names = ", ".join(item.criterion_id for item in missing)
            raise ContractError(f"这些判据没有挂到 Goal 上：{names}。")


@dataclass(frozen=True, slots=True)
class Policy:
    """可比较、可替换的行为选择。**不是事实。**"""

    name: str
    version: int
    params: tuple[tuple[str, str], ...] = ()

    def __post_init__(self) -> None:
        if not self.name.strip():
            raise ValueError("Policy 名不能为空。")
        if self.version < 1:
            raise ValueError("Policy 版本从 1 开始。")


class ConfigStatus(str, Enum):
    DRAFT = "draft"
    CONFIRMED = "confirmed"


@dataclass(frozen=True, slots=True)
class IntentConfig:
    """一次业务配置。**草案不等于确认，确认不等于授权。**"""

    goal: Goal
    eval: Eval
    policy: Policy | None = None
    sources: tuple[str, ...] = ()
    status: ConfigStatus = ConfigStatus.DRAFT
    confirmed_by: str | None = None
    confirmed_at: float | None = None

    def confirm(self, *, by: str, at: float) -> IntentConfig:
        if not by.strip():
            raise ValueError("确认必须有人/角色。")
        if self.status is ConfigStatus.CONFIRMED:
            raise ContractError("配置已经确认；再次确认不会改变任何事。")
        return IntentConfig(
            goal=self.goal,
            eval=self.eval,
            policy=self.policy,
            sources=self.sources,
            status=ConfigStatus.CONFIRMED,
            confirmed_by=by,
            confirmed_at=at,
        )

    @property
    def confirmed(self) -> bool:
        return self.status is ConfigStatus.CONFIRMED


@dataclass(frozen=True, slots=True)
class EvaluationContract:
    """一次优化开始时要钉住的评价标准。"""

    goal: Goal
    eval: Eval

    @property
    def pin(self) -> str:
        payload = json.dumps(
            {
                "goal": {
                    "statement": self.goal.statement,
                    "source": self.goal.source,
                    "assumptions": list(self.goal.assumptions),
                },
                "eval": [
                    {
                        "id": item.criterion_id,
                        "statement": item.statement,
                        "evidence_kind": item.evidence_kind,
                        "scored": item.scored,
                    }
                    for item in self.eval.criteria
                ],
            },
            sort_keys=True,
            ensure_ascii=False,
            separators=(",", ":"),
        )
        return hashlib.sha256(payload.encode("utf-8")).hexdigest()[:32]


class OptimizationRun:
    """一次 Policy 优化。**开始后不能换靶子。**"""

    def __init__(self, *, contract: EvaluationContract, policy: Policy) -> None:
        self._contract = contract
        self._pin = contract.pin
        self._policy = policy
        self._rejected: list[str] = []

    @property
    def pin(self) -> str:
        return self._pin

    @property
    def policy(self) -> Policy:
        return self._policy

    def assert_contract(self, contract: EvaluationContract) -> None:
        if contract.pin != self._pin:
            raise ObjectiveRewrite(
                "同一次优化里 Goal/Eval 变了；优化不能改自己的评价标准（H4）。"
            )

    def reject_attempt(self, why: str) -> None:
        """记录一次试图改判据的请求；**不改变任何状态**。"""
        self._rejected.append(why)

    @property
    def rejected(self) -> tuple[str, ...]:
        return tuple(self._rejected)

    @staticmethod
    def score(*, criterion: EvalCriterion, value: float) -> float:
        """评分入口。**这一版没有评分规则，所以拒绝。**"""
        del criterion, value
        raise EvaluationUndecided(
            "评分规则与评测基础设施未就绪（01 §2.3 / §8.1）；"
            "不返回 0 分，也不返回通过。"
        )
