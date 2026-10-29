"""证据格式：**DSSE 信封 + in-toto Statement + SLSA provenance 字段语义**。

这一层只定义**格式**，不签名、不盖时间戳、不验证布局。设计分期的理由见
`docs/04-design.md` §8：进程内判定点已经存在；签名/时间戳/布局验证管线
要等"这条事实拿给外部看"的真实需求。

为什么抄格式而不是自造：

- DSSE 规定 PAE（``DSSEv1 <len(type)> <type> <len(payload)> <payload>``）
  作为签名输入，**拒绝规范化**——自研签名格式最经典的坑就是重排字段后验签失败；
- in-toto Statement 把"被证明的东西"与"证明本身"分开；
- SLSA provenance v1.2 的 ``subject + digest`` 与
  ``resolvedDependencies`` 正好对应 X-3"每条记录自带完整来源"。

**这里没有信任判断。** `Envelope` 里的签名只是字节；谁的信、能不能信，
是验证平面的事，不是格式层的事（H1：证据独立于模型陈述）。
"""

from __future__ import annotations

import base64
import binascii
import json
from dataclasses import dataclass, field
from typing import Mapping

__all__ = [
    "PAE_PREFIX",
    "pae",
    "Signature",
    "Envelope",
    "Subject",
    "ResourceDescriptor",
    "Provenance",
    "Statement",
    "AttestationError",
    "STATEMENT_TYPE",
    "PROVENANCE_TYPE",
    "IN_TOTO_PAYLOAD_TYPE",
    "DEFAULT_BUILD_TYPE",
]


PAE_PREFIX = b"DSSEv1 "
STATEMENT_TYPE = "https://in-toto.io/Statement/v1"
PROVENANCE_TYPE = "https://slsa.dev/provenance/v1"
IN_TOTO_PAYLOAD_TYPE = "application/vnd.in-toto+json"
DEFAULT_BUILD_TYPE = "https://reassay.local/build/v1"


class AttestationError(ValueError):
    """信封或 Statement 不合法。**格式错误不降级为'没有证据'。**"""


def pae(payload_type: str, payload: bytes) -> bytes:
    """DSSE Pre-Authentication Encoding。

    规范 v1.0.2：四段用空格分隔，长度是 ASCII 十进制字节数。
    """
    if not payload_type:
        raise AttestationError("payloadType 不能为空。")
    encoded_type = payload_type.encode("utf-8")
    return (
        PAE_PREFIX
        + str(len(encoded_type)).encode("ascii")
        + b" "
        + encoded_type
        + b" "
        + str(len(payload)).encode("ascii")
        + b" "
        + payload
    )


@dataclass(frozen=True, slots=True)
class Signature:
    """一条签名。``sig`` 是原始签名字节，JSON 里用 base64 表示。"""

    keyid: str
    sig: bytes

    def __post_init__(self) -> None:
        if not self.keyid:
            raise AttestationError("签名必须有 keyid。")
        if not self.sig:
            raise AttestationError("签名不能为空。")

    def to_json(self) -> dict[str, str]:
        return {
            "keyid": self.keyid,
            "sig": base64.b64encode(self.sig).decode("ascii"),
        }

    @classmethod
    def from_json(cls, row: Mapping[str, object]) -> Signature:
        raw = str(row.get("sig", ""))
        try:
            sig = base64.b64decode(raw, validate=True)
        except (binascii.Error, ValueError) as exc:
            raise AttestationError(f"签名不是合法 base64：{exc}") from exc
        return cls(keyid=str(row["keyid"]), sig=sig)


@dataclass(frozen=True, slots=True)
class Envelope:
    """DSSE 信封。**`payload` 是字节，解析前的内容才是可重放的。**"""

    payload_type: str
    payload: bytes
    signatures: tuple[Signature, ...] = ()

    def __post_init__(self) -> None:
        if not self.payload_type:
            raise AttestationError("payloadType 不能为空。")
        if not self.payload:
            raise AttestationError("payload 不能为空。")

    @property
    def pae(self) -> bytes:
        return pae(self.payload_type, self.payload)

    def to_json(self) -> dict[str, object]:
        return {
            "payloadType": self.payload_type,
            "payload": base64.b64encode(self.payload).decode("ascii"),
            "signatures": [signature.to_json() for signature in self.signatures],
        }

    def to_json_text(self) -> str:
        return json.dumps(
            self.to_json(),
            sort_keys=True,
            ensure_ascii=False,
            separators=(",", ":"),
        )

    @classmethod
    def from_json(cls, row: Mapping[str, object]) -> Envelope:
        raw = str(row.get("payload", ""))
        try:
            payload = base64.b64decode(raw, validate=True)
        except (binascii.Error, ValueError) as exc:
            raise AttestationError(f"payload 不是合法 base64：{exc}") from exc
        signatures = row.get("signatures", [])
        if not isinstance(signatures, list):
            raise AttestationError("signatures 必须是数组。")
        parsed: list[Signature] = []
        for item in signatures:
            if not isinstance(item, Mapping):
                raise AttestationError("signature 必须是对象。")
            parsed.append(Signature.from_json(item))
        return cls(
            payload_type=str(row["payloadType"]),
            payload=payload,
            signatures=tuple(parsed),
        )

    def statement(self) -> Statement:
        """解析 payload。**只解析，不判断 payload 是否可信。**"""
        try:
            row = json.loads(self.payload)
        except json.JSONDecodeError as exc:
            raise AttestationError(f"payload 不是合法 JSON：{exc}") from exc
        if not isinstance(row, Mapping):
            raise AttestationError("payload 必须是 JSON 对象。")
        return Statement.from_json(row)


@dataclass(frozen=True, slots=True)
class Subject:
    """被证明的产物：名字 + 摘要集合。"""

    name: str
    digest: tuple[tuple[str, str], ...]

    def __post_init__(self) -> None:
        if not self.name:
            raise AttestationError("subject.name 不能为空。")
        if not self.digest:
            raise AttestationError("subject.digest 不能为空。")
        keys = [key for key, _ in self.digest]
        if len(keys) != len(set(keys)):
            raise AttestationError("subject.digest 不能有重复算法。")

    def to_json(self) -> dict[str, object]:
        return {"name": self.name, "digest": dict(self.digest)}

    @classmethod
    def from_json(cls, row: Mapping[str, object]) -> Subject:
        digest = row.get("digest")
        if not isinstance(digest, Mapping):
            raise AttestationError("subject.digest 必须是对象。")
        return cls(
            name=str(row["name"]),
            digest=tuple(sorted((str(key), str(value)) for key, value in digest.items())),
        )


@dataclass(frozen=True, slots=True)
class ResourceDescriptor:
    """SLSA 的 resolvedDependency 形状：名字 + 可选摘要。"""

    name: str
    digest: tuple[tuple[str, str], ...] = ()
    uri: str | None = None

    def to_json(self) -> dict[str, object]:
        row: dict[str, object] = {"name": self.name}
        if self.digest:
            row["digest"] = dict(self.digest)
        if self.uri is not None:
            row["uri"] = self.uri
        return row

    @classmethod
    def from_json(cls, row: Mapping[str, object]) -> ResourceDescriptor:
        raw_digest = row.get("digest", {})
        if not isinstance(raw_digest, Mapping):
            raise AttestationError("resource.digest 必须是对象。")
        return cls(
            name=str(row["name"]),
            digest=tuple(
                sorted((str(key), str(value)) for key, value in raw_digest.items())
            ),
            uri=None if row.get("uri") is None else str(row["uri"]),
        )


@dataclass(frozen=True, slots=True)
class Provenance:
    """SLSA provenance v1.2 的**字段语义**，不是完整实现。

    ``builder_id`` 抄字段，但**不引入信任集中点**：H1 要的是
    "签名者 ≠ 被证明的陈述者"，不是"相信某个 builder"。
    """

    build_type: str = DEFAULT_BUILD_TYPE
    external_parameters: Mapping[str, object] = field(default_factory=dict)
    internal_parameters: Mapping[str, object] = field(default_factory=dict)
    resolved_dependencies: tuple[ResourceDescriptor, ...] = ()
    builder_id: str | None = None
    invocation_id: str | None = None

    def to_json(self) -> dict[str, object]:
        build_definition: dict[str, object] = {
            "buildType": self.build_type,
            "externalParameters": dict(self.external_parameters),
            "internalParameters": dict(self.internal_parameters),
            "resolvedDependencies": [
                dependency.to_json() for dependency in self.resolved_dependencies
            ],
        }
        run_details: dict[str, object] = {}
        if self.builder_id is not None:
            run_details["builder"] = {"id": self.builder_id}
        if self.invocation_id is not None:
            run_details["metadata"] = {"invocationId": self.invocation_id}
        return {
            "buildDefinition": build_definition,
            "runDetails": run_details,
        }

    @classmethod
    def from_json(cls, row: Mapping[str, object]) -> Provenance:
        build = row.get("buildDefinition", {})
        if not isinstance(build, Mapping):
            raise AttestationError("buildDefinition 必须是对象。")
        external = build.get("externalParameters", {})
        internal = build.get("internalParameters", {})
        if not isinstance(external, Mapping) or not isinstance(internal, Mapping):
            raise AttestationError("externalParameters/internalParameters 必须是对象。")
        raw_dependencies = build.get("resolvedDependencies", [])
        if not isinstance(raw_dependencies, list):
            raise AttestationError("resolvedDependencies 必须是数组。")
        dependencies = tuple(
            ResourceDescriptor.from_json(item)
            for item in raw_dependencies
            if isinstance(item, Mapping)
        )
        run = row.get("runDetails", {})
        if not isinstance(run, Mapping):
            raise AttestationError("runDetails 必须是对象。")
        builder = run.get("builder", {})
        metadata = run.get("metadata", {})
        if not isinstance(builder, Mapping) or not isinstance(metadata, Mapping):
            raise AttestationError("runDetails.builder/metadata 必须是对象。")
        return cls(
            build_type=str(build.get("buildType", DEFAULT_BUILD_TYPE)),
            external_parameters=dict(external),
            internal_parameters=dict(internal),
            resolved_dependencies=dependencies,
            builder_id=(
                None if builder.get("id") is None else str(builder["id"])
            ),
            invocation_id=(
                None if metadata.get("invocationId") is None
                else str(metadata["invocationId"])
            ),
        )


@dataclass(frozen=True, slots=True)
class Statement:
    """in-toto Statement：**把'证明什么'与'怎么证明'分开。**"""

    subject: tuple[Subject, ...]
    predicate_type: str = PROVENANCE_TYPE
    predicate: Provenance = field(default_factory=Provenance)
    type: str = STATEMENT_TYPE

    def __post_init__(self) -> None:
        if not self.subject:
            raise AttestationError("Statement 至少需要一个 subject。")
        if not self.type or not self.predicate_type:
            raise AttestationError("Statement 的 type/predicateType 不能为空。")

    def to_json(self) -> dict[str, object]:
        return {
            "_type": self.type,
            "subject": [subject.to_json() for subject in self.subject],
            "predicateType": self.predicate_type,
            "predicate": self.predicate.to_json(),
        }

    def payload(self) -> bytes:
        return json.dumps(
            self.to_json(),
            sort_keys=True,
            ensure_ascii=False,
            separators=(",", ":"),
        ).encode("utf-8")

    def envelope(self, signatures: tuple[Signature, ...] = ()) -> Envelope:
        """生成未签名或已带签名的信封。**这里不产生签名。**"""
        return Envelope(
            payload_type=IN_TOTO_PAYLOAD_TYPE,
            payload=self.payload(),
            signatures=signatures,
        )

    @classmethod
    def from_json(cls, row: Mapping[str, object]) -> Statement:
        raw_subjects = row.get("subject", [])
        if not isinstance(raw_subjects, list):
            raise AttestationError("Statement.subject 必须是数组。")
        subjects = tuple(
            Subject.from_json(item)
            for item in raw_subjects
            if isinstance(item, Mapping)
        )
        predicate = row.get("predicate", {})
        if not isinstance(predicate, Mapping):
            raise AttestationError("Statement.predicate 必须是对象。")
        return cls(
            subject=subjects,
            predicate_type=str(row.get("predicateType", PROVENANCE_TYPE)),
            predicate=Provenance.from_json(predicate),
            type=str(row.get("_type", STATEMENT_TYPE)),
        )
