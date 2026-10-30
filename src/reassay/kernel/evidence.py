"""证据与核验：**执行事实与核验事实分开。**

这一层只回答一个很窄的问题：**证据是否独立，产物字节是否与证据一致。**

它**不回答**"这个产物是否达成 Goal"。那需要评测规则，01 §2.3/§6.5 明说
基础设施未就绪。所以：

- `ArtifactVerifier` 只对 `ARTIFACT_DIGEST` 给出 `STRUCTURAL_MATCH` /
  `STRUCTURAL_MISMATCH`；
- 其他证据种类返回 `SEMANTIC_UNRESOLVED`，**不冒充通过**；
- `SemanticVerifier` 只抛 `EvidenceRuleMissing`，没有占位判断。

独立性规则（H1）：证据的 `producer` 不能就是执行动作的 `actor`。
模型说"我做完了"不能给自己作证；换一个执行者/观察者才行。
"""

from __future__ import annotations

from dataclasses import dataclass
from enum import Enum
from typing import Protocol

from .objects import ObjectStore

__all__ = [
    "EvidenceKind",
    "Evidence",
    "VerificationStatus",
    "Verification",
    "EvidenceError",
    "EvidenceRuleMissing",
    "IndependenceViolation",
    "ArtifactVerifier",
    "SemanticVerifier",
    "SemanticVerificationUndecided",
]


class EvidenceRuleMissing(NotImplementedError):
    """**判定规则未定**，所以不给判断。

    专用类型，不是裸 `NotImplementedError`：让调用方无法用
    `except NotImplementedError` 把它和"这个功能暂不支持"混在一起。
    它原本住在 `reassay.judgment`（原型），2026-10-30 原型删除后留在用到它的
    唯一位置——语义核验的占位。
    """


class EvidenceKind(str, Enum):
    ARTIFACT_DIGEST = "artifact_digest"
    EXTERNAL_OBSERVATION = "external_observation"
    HUMAN_REVIEW = "human_review"
    PROVIDER_USAGE = "provider_usage"


class VerificationStatus(str, Enum):
    STRUCTURAL_MATCH = "structural_match"
    STRUCTURAL_MISMATCH = "structural_mismatch"
    SEMANTIC_UNRESOLVED = "semantic_unresolved"


class EvidenceError(Exception):
    """证据层错误基类。"""


class IndependenceViolation(EvidenceError):
    """证据由动作执行者自己出具。**不能升格为核验。**"""


class SemanticVerificationUndecided(EvidenceError):
    """语义核验规则未定。**与 `EvidenceRuleMissing` 是两种不同的事**：
    一个是"我拒绝判断"，一个是"证据本身不成立"。"""


@dataclass(frozen=True, slots=True)
class Evidence:
    """一份独立观察。`payload` 的含义由 `kind` 决定。

    `producer` 是可追责的出证方；`snapshot` 是取证时所依据的状态。
    """

    evidence_id: str
    action_id: str
    kind: EvidenceKind
    producer: str
    snapshot: str
    observed_at: float
    payload: str

    def __post_init__(self) -> None:
        if not self.evidence_id or not self.action_id:
            raise ValueError("证据必须同时有 evidence_id 与 action_id。")
        if not self.producer:
            raise ValueError("证据必须有出证方。")
        if not self.snapshot:
            raise ValueError("证据必须指认快照。")
        if not self.payload:
            raise ValueError("证据内容不能为空。")


@dataclass(frozen=True, slots=True)
class Verification:
    """一次核验的结论。**`STRUCTURAL_MATCH` 不等于目标达成。**"""

    action_id: str
    evidence_id: str
    status: VerificationStatus
    detail: str

    @property
    def structural_match(self) -> bool:
        return self.status is VerificationStatus.STRUCTURAL_MATCH

    @property
    def goal_verified(self) -> bool:
        """**永远为 False。** 语义核验没有实现，不提供乐观默认值。"""
        return False


class Verifier(Protocol):
    """核验器契约。**输入是证据，不是模型的话。**"""

    def verify(
        self,
        evidence: Evidence,
        *,
        actor: str,
        expected_blob: str | None,
        snapshot: str | None = None,
    ) -> Verification: ...


class ArtifactVerifier:
    """结构核验器：证据里的 blob id 是否真的存在于对象库，且与预期一致。"""

    def __init__(self, store: ObjectStore) -> None:
        self._store = store

    def verify(
        self,
        evidence: Evidence,
        *,
        actor: str,
        expected_blob: str | None,
        snapshot: str | None = None,
    ) -> Verification:
        if evidence.producer == actor:
            raise IndependenceViolation(
                f"证据 {evidence.evidence_id!r} 由执行者 {actor!r} 自己出具；"
                "H1 要求证据独立于执行者。"
            )
        if snapshot is not None and evidence.snapshot != snapshot:
            return Verification(
                action_id=evidence.action_id,
                evidence_id=evidence.evidence_id,
                status=VerificationStatus.STRUCTURAL_MISMATCH,
                detail=(
                    f"证据指认快照 {evidence.snapshot}，"
                    f"核验要求 {snapshot}。"
                ),
            )
        if evidence.kind is not EvidenceKind.ARTIFACT_DIGEST:
            return Verification(
                action_id=evidence.action_id,
                evidence_id=evidence.evidence_id,
                status=VerificationStatus.SEMANTIC_UNRESOLVED,
                detail=(
                    f"证据种类 {evidence.kind.value} 没有结构核验规则；"
                    "语义核验未实现。"
                ),
            )
        if expected_blob is None:
            return Verification(
                action_id=evidence.action_id,
                evidence_id=evidence.evidence_id,
                status=VerificationStatus.STRUCTURAL_MISMATCH,
                detail="动作没有产物地址，却拿来了产物证据。",
            )
        if not self._store.has(evidence.payload):
            return Verification(
                action_id=evidence.action_id,
                evidence_id=evidence.evidence_id,
                status=VerificationStatus.STRUCTURAL_MISMATCH,
                detail=f"对象库没有证据指向的地址 {evidence.payload}。",
            )
        if evidence.payload != expected_blob:
            return Verification(
                action_id=evidence.action_id,
                evidence_id=evidence.evidence_id,
                status=VerificationStatus.STRUCTURAL_MISMATCH,
                detail=(
                    f"证据地址 {evidence.payload} 与动作产物 "
                    f"{expected_blob} 不一致。"
                ),
            )
        return Verification(
            action_id=evidence.action_id,
            evidence_id=evidence.evidence_id,
            status=VerificationStatus.STRUCTURAL_MATCH,
            detail=(
                f"产物 {evidence.payload} 存在且与证据一致；"
                "这只是结构核验，不代表目标达成。"
            ),
        )


class SemanticVerifier:
    """语义核验的占位。**没有规则就不产生判断。**"""

    def verify(
        self,
        evidence: Evidence,
        *,
        actor: str,
        expected_blob: str | None,
        snapshot: str | None = None,
    ) -> Verification:
        del evidence, actor, expected_blob, snapshot
        raise EvidenceRuleMissing(
            "语义核验规则未定（01 §2.3 / §6.5）；"
            "不提供'看起来通过'的占位实现。"
        )
