"""事实链：**单一、有序、可重放。**

每次追加一条事实，就把上一条的摘要写进本条。改任何一条历史，后面的链
全部对不上——这不是防篡改的密码学证明（本机仍可重算整条链），
而是让"悄悄改一条旧记录"必须留下可见断点。

三类事实分开记：

| 类型 | 回答 | 不回答 |
|---|---|---|
| `OBSERVATION` | 看到了什么，基于哪个快照 | 看到的东西对不对 |
| `EXECUTION` / `FAILURE` | 做了什么，执行方报告了什么 | 是否达成目标（H3） |
| `MODEL_CALL` | 问模型的那个请求（指纹），以及它的记录落在哪（`wire`） | 回答得好不好 |
| `VERIFICATION` | 独立证据核验了什么 | 没证据时不得出现 |

`MODEL_CALL` 与 `OBSERVATION` 是**同一个手法**（[04](../../docs/04-design.md) §4 的
④重放）：事实里只放落点（记录对象库里的 blob id），原件放在对象库里。
于是"这条历史里模型说过什么"可回放——不重新推理、不花推理费。
细节见 `modelwire.py`；这里只加一个 kind，不改任何判定。

`EXECUTION` 的 `payload` 里**没有"success"字段**；成功是另一条
`VERIFICATION` 事实。这不是命名问题，是让两类事实在类型上无法合并。

`evidence` 是**格式级** DSSE 信封（JSON 文本）。它不签名、不盖时间戳；
签名字段为空时仍表示"这条事实带了一份可被外部核验的声明"，但不表示
"已经有人核验过"。见 `docs/04-design.md` §8 的分期。
"""

from __future__ import annotations

import hashlib
import json
from dataclasses import dataclass
from enum import Enum
from typing import Mapping

__all__ = [
    "FactKind",
    "Fact",
    "FactLog",
    "FactChainBroken",
    "build_fact",
]


class FactKind(str, Enum):
    OBSERVATION = "observation"
    EXECUTION = "execution"
    FAILURE = "failure"
    AUTHORIZATION = "authorization"
    DENIAL = "denial"
    MODEL_CALL = "model_call"
    """**一次模型调用的记录落点**（`modelwire.ModelExchange`）。

    加它而不复用 `OBSERVATION`：`OBSERVATION` 的 `payload` 里 `capability` 是
    一个工具名，而"问模型"没有工具名；硬塞进去会让按能力筛观察的调用方
    （例如 `_observation_artifacts`）把模型调用当成一次工具读。"""
    VERIFICATION = "verification"


class FactChainBroken(Exception):
    """链断了。**后续事实不再可信，必须停。**"""

    def __init__(self, seq: int, message: str) -> None:
        super().__init__(f"事实链在第 {seq} 条断开：{message}")
        self.seq = seq


@dataclass(frozen=True, slots=True)
class Fact:
    """一条事实。`digest` 覆盖前一条的摘要，形成链。"""

    seq: int
    kind: FactKind
    subject: str
    snapshot: str
    trace_id: str
    payload: str
    at: float
    previous: str | None
    digest: str
    evidence: str | None = None

    def to_json(self) -> dict[str, object]:
        return {
            "seq": self.seq,
            "kind": self.kind.value,
            "subject": self.subject,
            "snapshot": self.snapshot,
            "trace_id": self.trace_id,
            "payload": self.payload,
            "evidence": self.evidence,
            "at": self.at,
            "previous": self.previous,
            "digest": self.digest,
        }

    @classmethod
    def from_json(cls, row: Mapping[str, object]) -> Fact:
        return cls(
            seq=int(str(row["seq"])),
            kind=FactKind(str(row["kind"])),
            subject=str(row["subject"]),
            snapshot=str(row["snapshot"]),
            trace_id=str(row["trace_id"]),
            payload=str(row["payload"]),
            evidence=None if row.get("evidence") is None else str(row["evidence"]),
            at=float(str(row["at"])),
            previous=None if row["previous"] is None else str(row["previous"]),
            digest=str(row["digest"]),
        )


class FactLog:
    """追加式事实链。**没有 update / delete。**"""

    def __init__(self) -> None:
        self._facts: list[Fact] = []

    def append(
        self,
        *,
        kind: FactKind,
        subject: str,
        snapshot: str,
        trace_id: str,
        payload: str,
        at: float,
        evidence: str | None = None,
    ) -> Fact:
        if not subject:
            raise ValueError("事实必须有主体。")
        if not snapshot:
            raise ValueError("事实必须指认快照。")
        seq = len(self._facts) + 1
        previous = self._facts[-1].digest if self._facts else None
        fact = build_fact(
            seq=seq,
            kind=kind,
            subject=subject,
            snapshot=snapshot,
            trace_id=trace_id,
            payload=payload,
            at=at,
            previous=previous,
            evidence=evidence,
        )
        self._facts.append(fact)
        return fact

    def _adopt(self, fact: Fact) -> None:
        """接受一条**已经落盘**的事实。只给存储适配器用。

        这里不重算 digest；适配器必须在写入前用 `build_fact` 算出它。
        """
        if self._facts:
            if fact.seq != self._facts[-1].seq + 1:
                raise FactChainBroken(
                    fact.seq,
                    f"序号应为 {self._facts[-1].seq + 1}，实际 {fact.seq}",
                )
            if fact.previous != self._facts[-1].digest:
                raise FactChainBroken(
                    fact.seq,
                    "previous 与内存链头不一致。",
                )
        elif fact.seq != 1:
            raise FactChainBroken(fact.seq, "空链的第一条事实序号必须是 1。")
        self._facts.append(fact)

    def verify(self) -> None:
        """重算整条链。**任何一条对不上就抛，并指出序号。**"""
        previous: str | None = None
        for fact in self._facts:
            expected = _digest(
                seq=fact.seq,
                kind=fact.kind,
                subject=fact.subject,
                snapshot=fact.snapshot,
                trace_id=fact.trace_id,
                payload=fact.payload,
                at=fact.at,
                previous=previous,
                evidence=fact.evidence,
            )
            if fact.previous != previous:
                raise FactChainBroken(
                    fact.seq,
                    f"previous 应为 {previous!r}，实际 {fact.previous!r}",
                )
            if fact.digest != expected:
                raise FactChainBroken(
                    fact.seq,
                    f"摘要应为 {expected}，实际 {fact.digest}",
                )
            previous = fact.digest

    def entries(self) -> tuple[Fact, ...]:
        return tuple(self._facts)

    def by_kind(self, kind: FactKind) -> tuple[Fact, ...]:
        return tuple(fact for fact in self._facts if fact.kind is kind)

    def last(self) -> Fact | None:
        return self._facts[-1] if self._facts else None

    def __len__(self) -> int:
        return len(self._facts)


def build_fact(
    *,
    seq: int,
    kind: FactKind,
    subject: str,
    snapshot: str,
    trace_id: str,
    payload: str,
    at: float,
    previous: str | None,
    evidence: str | None = None,
) -> Fact:
    """按链规则构造一条事实。**存储适配器与内存链共用同一公式。**"""
    if seq < 1:
        raise ValueError("事实序号从 1 开始。")
    if not subject:
        raise ValueError("事实必须有主体。")
    if not snapshot:
        raise ValueError("事实必须指认快照。")
    digest = _digest(
        seq=seq,
        kind=kind,
        subject=subject,
        snapshot=snapshot,
        trace_id=trace_id,
        payload=payload,
        at=at,
        previous=previous,
        evidence=evidence,
    )
    return Fact(
        seq=seq,
        kind=kind,
        subject=subject,
        snapshot=snapshot,
        trace_id=trace_id,
        payload=payload,
        evidence=evidence,
        at=at,
        previous=previous,
        digest=digest,
    )


def _digest(
    *,
    seq: int,
    kind: FactKind,
    subject: str,
    snapshot: str,
    trace_id: str,
    payload: str,
    at: float,
    previous: str | None,
    evidence: str | None = None,
) -> str:
    fields: dict[str, object] = {
        "seq": seq,
        "kind": kind.value,
        "subject": subject,
        "snapshot": snapshot,
        "trace_id": trace_id,
        "payload": payload,
        "at": at,
        "previous": previous,
    }
    # 兼容旧链：没有证据字段的旧事实按旧公式验，仍能通过。
    # 有证据时证据进哈希，删掉/改掉证据都会断链。
    if evidence is not None:
        fields["evidence"] = evidence
    canonical = json.dumps(
        fields,
        sort_keys=True,
        ensure_ascii=False,
        separators=(",", ":"),
    )
    return hashlib.sha256(canonical.encode("utf-8")).hexdigest()[:32]
