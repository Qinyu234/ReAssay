"""证据 bundle：**把一批事实的 DSSE 信封装配成可交付件。**

设计见 [04-design.md](../04-design.md) §8。这里落三件事：

1. 从 `FactLog` 收集带 `evidence` 的事实，解析 DSSE 信封；
2. 对整批记录做一次摘要（subject），而不是逐条盖戳；
3. 签名是**可注入的 seam**：`sign(signer, keyid)` / `verify(verifier)`。
   没有安装 sigstore、没有 verifier 时，`verify` 显式报"无法验证"，
   **不把'有签名字节'说成'已验证'**。

**没做**：sigstore 证书/OIDC、RFC 3161 时间戳、in-toto layout 验证。
这些是步骤 8 的配件，等真实外部审计需求。
"""

from __future__ import annotations

import hashlib
import json
from dataclasses import dataclass, replace
from typing import Callable, Mapping

from .attestation import AttestationError, Envelope, Signature, Subject
from .facts import Fact, FactLog

__all__ = [
    "BundleError",
    "BundleVerificationUnavailable",
    "EvidenceBundle",
    "Signer",
    "Verifier",
]


class BundleError(ValueError):
    """bundle 不合法或摘要不符。"""


class BundleVerificationUnavailable(BundleError):
    """有签名但没有 verifier。**不冒充已验证。**"""


Signer = Callable[[bytes], bytes]
Verifier = Callable[[bytes, Signature], bool]


@dataclass(frozen=True, slots=True)
class EvidenceBundle:
    """一批证据的可交付件。**签名覆盖的是整批摘要，不是逐条。**"""

    name: str
    created_at: float
    subject: Subject
    envelopes: tuple[Envelope, ...]
    signatures: tuple[Signature, ...] = ()
    timestamp: str | None = None

    def __post_init__(self) -> None:
        if not self.name:
            raise BundleError("bundle 必须有名字。")
        if not self.envelopes:
            raise BundleError("bundle 至少需要一个证据信封。")

    @classmethod
    def from_facts(
        cls,
        facts: FactLog,
        *,
        name: str,
        created_at: float,
        algorithm: str = "sha256",
    ) -> EvidenceBundle:
        """从带 evidence 的事实装配。**没有证据的事实不进入 bundle。**"""
        envelopes: list[Envelope] = []
        digests: list[str] = []
        for fact in facts.entries():
            if fact.evidence is None:
                continue
            try:
                row = json.loads(fact.evidence)
            except json.JSONDecodeError as exc:
                raise BundleError(
                    f"事实 {fact.seq} 的 evidence 不是合法 JSON：{exc}"
                ) from exc
            if not isinstance(row, Mapping):
                raise BundleError(f"事实 {fact.seq} 的 evidence 不是 JSON 对象。")
            try:
                envelopes.append(Envelope.from_json(row))
            except AttestationError as exc:
                raise BundleError(
                    f"事实 {fact.seq} 的 DSSE 信封不合法：{exc}"
                ) from exc
            digests.append(fact.digest)
        if not envelopes:
            raise BundleError("没有带证据的事实；不能生成 bundle。")
        content = hashlib.sha256("".join(digests).encode("utf-8")).hexdigest()
        digest = tuple(((algorithm, content),))
        return cls(
            name=name,
            created_at=created_at,
            subject=Subject(name=name, digest=digest),
            envelopes=tuple(envelopes),
        )

    def payload(self) -> bytes:
        """签名/摘要覆盖的规范化字节。**不含 signatures 本身。**"""
        return json.dumps(
            {
                "name": self.name,
                "created_at": self.created_at,
                "subject": self.subject.to_json(),
                "envelopes": [envelope.to_json() for envelope in self.envelopes],
                "timestamp": self.timestamp,
            },
            sort_keys=True,
            ensure_ascii=False,
            separators=(",", ":"),
        ).encode("utf-8")

    @property
    def digest(self) -> str:
        return hashlib.sha256(self.payload()).hexdigest()

    def sign(self, signer: Signer, *, keyid: str) -> EvidenceBundle:
        """给整批摘要签名。**signer 决定信任模型，不是这里。**"""
        signature = Signature(keyid=keyid, sig=signer(self.payload()))
        return replace(self, signatures=self.signatures + (signature,))

    def verify(self, verifier: Verifier | None = None) -> None:
        """校验摘要与信封；有签名时必须给 verifier。"""
        for envelope in self.envelopes:
            envelope.statement()
        if self.signatures:
            if verifier is None:
                raise BundleVerificationUnavailable(
                    "bundle 带签名，但没有 verifier；不能声称已验证。"
                )
            for signature in self.signatures:
                if not verifier(self.payload(), signature):
                    raise BundleError(
                        f"签名 {signature.keyid!r} 验证失败。"
                    )

    def to_json(self) -> dict[str, object]:
        return {
            "name": self.name,
            "created_at": self.created_at,
            "subject": self.subject.to_json(),
            "envelopes": [envelope.to_json() for envelope in self.envelopes],
            "signatures": [
                signature.to_json() for signature in self.signatures
            ],
            "timestamp": self.timestamp,
            "digest": self.digest,
        }

    def to_json_text(self) -> str:
        return json.dumps(
            self.to_json(),
            sort_keys=True,
            ensure_ascii=False,
            separators=(",", ":"),
        )

    @classmethod
    def from_json(cls, row: Mapping[str, object]) -> EvidenceBundle:
        raw_envelopes = row.get("envelopes", [])
        raw_signatures = row.get("signatures", [])
        if not isinstance(raw_envelopes, list) or not isinstance(
            raw_signatures, list
        ):
            raise BundleError("envelopes/signatures 必须是数组。")
        subject_row = row.get("subject")
        if not isinstance(subject_row, Mapping):
            raise BundleError("subject 必须是对象。")
        bundle = cls(
            name=str(row["name"]),
            created_at=float(str(row["created_at"])),
            subject=Subject.from_json(subject_row),
            envelopes=tuple(
                Envelope.from_json(item)
                for item in raw_envelopes
                if isinstance(item, Mapping)
            ),
            signatures=tuple(
                Signature.from_json(item)
                for item in raw_signatures
                if isinstance(item, Mapping)
            ),
            timestamp=None if row.get("timestamp") is None else str(row["timestamp"]),
        )
        declared = row.get("digest")
        if declared is not None and str(declared) != bundle.digest:
            raise BundleError(
                f"bundle 摘要不符：声明 {declared}，重算 {bundle.digest}。"
            )
        return bundle


def facts_with_evidence(facts: FactLog) -> tuple[Fact, ...]:
    """辅助：列出带证据的事实。**只读。**"""
    return tuple(fact for fact in facts.entries() if fact.evidence is not None)
