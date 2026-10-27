"""事实链：**单一、有序、可重放。**

每次追加一条事实，就把上一条的摘要写进本条。改任何一条历史，后面的链
全部对不上——这不是防篡改的密码学证明（本机仍可重算整条链），
而是让"悄悄改一条旧记录"必须留下可见断点。

三类事实分开记：

| 类型 | 回答 | 不回答 |
|---|---|---|
| `OBSERVATION` | 看到了什么，基于哪个快照 | 看到的东西对不对 |
| `EXECUTION` / `FAILURE` | 做了什么，执行方报告了什么 | 是否达成目标（H3） |
| `VERIFICATION` | 独立证据核验了什么 | 没证据时不得出现 |

`EXECUTION` 的 `payload` 里**没有"success"字段**；成功是另一条
`VERIFICATION` 事实。这不是命名问题，是让两类事实在类型上无法合并。
"""

from __future__ import annotations

import hashlib
import json
from dataclasses import dataclass
from enum import Enum
from typing import Mapping

__all__ = ["FactKind", "Fact", "FactLog", "FactChainBroken"]


class FactKind(str, Enum):
    OBSERVATION = "observation"
    EXECUTION = "execution"
    FAILURE = "failure"
    AUTHORIZATION = "authorization"
    DENIAL = "denial"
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

    def to_json(self) -> dict[str, object]:
        return {
            "seq": self.seq,
            "kind": self.kind.value,
            "subject": self.subject,
            "snapshot": self.snapshot,
            "trace_id": self.trace_id,
            "payload": self.payload,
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
    ) -> Fact:
        if not subject:
            raise ValueError("事实必须有主体。")
        if not snapshot:
            raise ValueError("事实必须指认快照。")
        seq = len(self._facts) + 1
        previous = self._facts[-1].digest if self._facts else None
        digest = _digest(
            seq=seq,
            kind=kind,
            subject=subject,
            snapshot=snapshot,
            trace_id=trace_id,
            payload=payload,
            at=at,
            previous=previous,
        )
        fact = Fact(
            seq=seq,
            kind=kind,
            subject=subject,
            snapshot=snapshot,
            trace_id=trace_id,
            payload=payload,
            at=at,
            previous=previous,
            digest=digest,
        )
        self._facts.append(fact)
        return fact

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
) -> str:
    canonical = json.dumps(
        {
            "seq": seq,
            "kind": kind.value,
            "subject": subject,
            "snapshot": snapshot,
            "trace_id": trace_id,
            "payload": payload,
            "at": at,
            "previous": previous,
        },
        sort_keys=True,
        ensure_ascii=False,
        separators=(",", ":"),
    )
    return hashlib.sha256(canonical.encode("utf-8")).hexdigest()[:32]
