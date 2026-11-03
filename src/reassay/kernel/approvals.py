"""待批准队列：**请求先落盘，人再对请求做决定。**

之前没有授权就 `denied`，然后结束。模型想写一个没授权的路径，只有"失败 → 人去改
`grants.jsonl` → 重试"这一条路。这里补的是中间那段：**请求活下来，等人回答**。

## 抄的是谁

`docs/research/evidence/p0-1-approval-queue.md` 比了五处一手实现（polkit、Kubernetes
CSR、GitHub Environments、Temporal、GCP Access Approval），对我们最贴合的是
**Kubernetes CSR 的形状**：

| 抄的 | 出处 |
|---|---|
| 批准对象是一个**持久化的请求**，先落盘再决定 | K8s CSR |
| 决定**不可撤销**，只能追加新的撤销事件；`approved`/`denied` 互斥 | K8s CSR `status.conditions` 原文 |
| 过期**在读取时判定**，不需要后台线程 | K8s 直接删、GCP 停在 `expired` |
| 决定必须**绑定指令摘要**（挡"批了 A、执行 B"） | 本项目判据，证据 §1.2 |
| 默认**禁止自我批准** | GitHub "Prevent self-review" |
| 决定前校验合法性，**校验失败不落盘** | Temporal Update 的 validator |

**不抄**：polkit 的 D-Bus / setuid helper 与阻塞式 `CheckAuthorization`（单进程会冻住
模型循环）；Temporal 的挂起工作流（要服务端 + 确定性约束）；GitHub 的 reviewer 配额与
wait timer（单机只有一个人）；OAuth 设备码的轮询（我们不需要轮询）。

## 状态不是字段，是投影

文件里只有三种事件，状态由它们算出来：

```text
（无）──requested──► pending ──approved──► approved ──consumed──► consumed（终）
                       │                      │
                       ├──denied──► denied（终）├──revoked──► revoked（终）
                       └──cancelled──► cancelled（终）

pending 且 now >= expires_at  →  expired（终，不落盘，读时算）
```

`approved` 只能用一次：消费后写一条 `consumed`，第二次重放直接返回既有结果。
这样"批一次、跑一次"不靠调用方自觉。

## 消费不是授权

批准**不等于**发 grant：它只允许**那一条指令**（`command_digest` 相同）执行一次。
执行时仍然走 `Kernel.submit`，只是带着这张"通行证"绕过 `GrantLedger`，并记一条
`AUTHORIZATION` 事实（`approval_id` 留在 payload 里）。所以授权表仍然回答"长期允许什么"，
审批记录回答"这一次为什么可以"。
"""

from __future__ import annotations

import hashlib
import json
import secrets
from dataclasses import dataclass, replace
from enum import Enum
from pathlib import Path
from typing import Mapping

__all__ = [
    "DEFAULT_APPROVAL_TTL",
    "ApprovalError",
    "ApprovalNotFound",
    "ApprovalState",
    "Approval",
    "ApprovalLog",
    "command_digest",
]

#: 15 分钟：K8s 是 1 小时、GCP 允许随时撤；单机等人点一下，15 分钟够，也不至于挂一天。
DEFAULT_APPROVAL_TTL = 15 * 60.0


class ApprovalError(Exception):
    """审批层的错误。**调用方拿到的都是 `ValueError` 的子类**，API 层翻成 4xx。"""


class ApprovalNotFound(ApprovalError):
    """没有这张审批单。**API 层翻成 404**。"""


class ApprovalState(str, Enum):
    PENDING = "pending"
    APPROVED = "approved"
    CONSUMED = "consumed"
    DENIED = "denied"
    REVOKED = "revoked"
    CANCELLED = "cancelled"
    EXPIRED = "expired"


def command_digest(command: str) -> str:
    """指令原文的摘要。**执行前比对它，挡"批了 A、执行 B"。**"""
    return hashlib.sha256(command.encode("utf-8")).hexdigest()


@dataclass(frozen=True, slots=True)
class Approval:
    """一条请求，加上它已经收到的决定与消费。**全部来自事件投影。**"""

    approval_id: str
    action_id: str
    command: str
    capability: str
    target: str
    subject: str
    requested_at: float
    expires_at: float
    reason: str = ""
    decision: str | None = None
    decided_by: str | None = None
    decided_at: float | None = None
    comment: str = ""
    consumed_at: float | None = None
    consume_result: str | None = None

    def __post_init__(self) -> None:
        if not self.approval_id or not self.subject:
            raise ApprovalError("approval_id 与 subject 都不能为空。")
        if not self.command.strip():
            raise ApprovalError("审批必须绑定一条指令原文。")
        if self.expires_at <= self.requested_at:
            raise ApprovalError("过期时间必须晚于请求时间。")

    @property
    def digest(self) -> str:
        return command_digest(self.command)

    def state_at(self, now: float) -> ApprovalState:
        """**投影**：文件的三种事件 + 当前时间，算出这一刻的状态。"""
        if self.consumed_at is not None:
            return ApprovalState.CONSUMED
        if self.decision == "denied":
            return ApprovalState.DENIED
        if self.decision == "cancelled":
            return ApprovalState.CANCELLED
        if self.decision == "revoked":
            return ApprovalState.REVOKED
        if self.decision == "approved":
            return (
                ApprovalState.EXPIRED
                if now >= self.expires_at
                else ApprovalState.APPROVED
            )
        return (
            ApprovalState.EXPIRED if now >= self.expires_at else ApprovalState.PENDING
        )

    def to_json(self, *, now: float) -> dict[str, object]:
        return {
            "approval_id": self.approval_id,
            "action_id": self.action_id,
            "command": self.command,
            "command_digest": self.digest,
            "capability": self.capability,
            "target": self.target,
            "subject": self.subject,
            "requested_at": self.requested_at,
            "expires_at": self.expires_at,
            "reason": self.reason,
            "state": self.state_at(now).value,
            "decision": self.decision,
            "decided_by": self.decided_by,
            "decided_at": self.decided_at,
            "comment": self.comment,
            "consumed_at": self.consumed_at,
            "consume_result": self.consume_result,
        }


class ApprovalLog:
    """`approvals.jsonl`：**只追加，状态靠投影**。

    三个事件类型：`requested` / `decided` / `consumed`。没有 `UPDATE`，也没有删除；
    过期不落盘（读时算），因为一旦写 `expired`，它就变成"可以争论"的状态字段。
    """

    def __init__(self, path: Path | None = None) -> None:
        self._path = path
        self._rows: dict[str, Approval] = {}
        if path is not None and path.exists():
            self._load(path)

    # ------------------------------------------------------------- 读

    @property
    def path(self) -> Path | None:
        return self._path

    def rows(self) -> tuple[Approval, ...]:
        return tuple(self._rows[key] for key in sorted(self._rows))

    def get(self, approval_id: str) -> Approval:
        found = self._rows.get(approval_id)
        if found is None:
            raise ApprovalNotFound(f"没有审批 {approval_id!r}。")
        return found

    def pending_for(self, *, subject: str, digest: str, now: float) -> Approval | None:
        """同一主体对同一指令还有**待处理**请求时复用它，不重复开单。

        模型失败重试是常态；每重试一次就多一条审批，人会被淹掉。
        只复用 `pending` / `approved`（已批未跑），其余状态不复用。
        """
        for approval in self._rows.values():
            if approval.subject != subject or approval.digest != digest:
                continue
            state = approval.state_at(now)
            if state in (ApprovalState.PENDING, ApprovalState.APPROVED):
                return approval
        return None

    def open(self, *, now: float) -> tuple[Approval, ...]:
        """还没结束的那些（pending / approved）。**模型可以轮询这个。**"""
        return tuple(
            approval
            for approval in self.rows()
            if approval.state_at(now)
            in (ApprovalState.PENDING, ApprovalState.APPROVED)
        )

    # ------------------------------------------------------------- 写

    def request(
        self,
        *,
        command: str,
        capability: str,
        target: str,
        subject: str,
        action_id: str,
        reason: str,
        now: float,
        ttl: float = DEFAULT_APPROVAL_TTL,
        approval_id: str | None = None,
    ) -> Approval:
        """开一张请求。**先落盘，再进内存**（同 `GrantLog` 的顺序）。"""
        if ttl <= 0:
            raise ApprovalError("ttl 必须是正数。")
        approval = Approval(
            approval_id=approval_id if approval_id is not None else _new_id(),
            action_id=action_id,
            command=command,
            capability=capability,
            target=target,
            subject=subject,
            requested_at=now,
            expires_at=now + ttl,
            reason=reason,
        )
        if approval.approval_id in self._rows:
            raise ApprovalError(f"审批 {approval.approval_id!r} 已存在。")
        self._append(
            {
                "kind": "requested",
                "approval_id": approval.approval_id,
                "action_id": approval.action_id,
                "command": approval.command,
                "capability": approval.capability,
                "target": approval.target,
                "subject": approval.subject,
                "requested_at": approval.requested_at,
                "expires_at": approval.expires_at,
                "reason": approval.reason,
            }
        )
        self._rows[approval.approval_id] = approval
        return approval

    def decide(
        self,
        approval_id: str,
        *,
        decision: str,
        by: str,
        now: float,
        comment: str = "",
    ) -> Approval:
        """对一张请求做决定。**校验失败不落盘**（Temporal Update 的 validator）。"""
        if decision not in ("approved", "denied", "cancelled", "revoked"):
            raise ApprovalError(f"未知决定 {decision!r}。")
        current = self.get(approval_id)
        state = current.state_at(now)
        if state is ApprovalState.EXPIRED:
            raise ApprovalError(f"审批 {approval_id!r} 已过期，不能{'批准' if decision == 'approved' else '处理'}。")
        if state is not ApprovalState.PENDING and state is not ApprovalState.APPROVED:
            raise ApprovalError(f"审批 {approval_id!r} 已经是终态 {state.value}。")
        if state is ApprovalState.APPROVED and decision != "revoked":
            raise ApprovalError(
                f"审批 {approval_id!r} 已经批准；只能撤销（revoked），不能改判。"
            )
        if state is ApprovalState.PENDING and decision == "revoked":
            raise ApprovalError(
                f"审批 {approval_id!r} 还没批准；要撤回请用 cancelled。"
            )
        if by == current.subject:
            raise ApprovalError("不能批准自己的请求（self-review）。")
        self._append(
            {
                "kind": "decided",
                "approval_id": approval_id,
                "decision": decision,
                "decided_by": by,
                "decided_at": now,
                "comment": comment,
            }
        )
        updated = replace(
            current,
            decision=decision,
            decided_by=by,
            decided_at=now,
            comment=comment,
        )
        self._rows[approval_id] = updated
        return updated

    def consume(
        self, approval_id: str, *, now: float, result: str
    ) -> Approval:
        """消费一次批准。**只有 approved 且未过期、未消费才行。**"""
        current = self.get(approval_id)
        state = current.state_at(now)
        if state is ApprovalState.CONSUMED:
            return current
        if state is not ApprovalState.APPROVED:
            raise ApprovalError(f"审批 {approval_id!r} 不是可执行状态（{state.value}）。")
        self._append(
            {
                "kind": "consumed",
                "approval_id": approval_id,
                "consumed_at": now,
                "result": result,
            }
        )
        updated = replace(current, consumed_at=now, consume_result=result)
        self._rows[approval_id] = updated
        return updated

    # ------------------------------------------------------------- 内部

    def _append(self, payload: Mapping[str, object]) -> None:
        if self._path is None:
            return
        self._path.parent.mkdir(parents=True, exist_ok=True)
        line = json.dumps(payload, ensure_ascii=False, sort_keys=True)
        with self._path.open("a", encoding="utf-8", newline="\n") as handle:
            handle.write(line + "\n")

    def _load(self, path: Path) -> None:
        text = path.read_text(encoding="utf-8")
        for lineno, raw in enumerate(text.splitlines(), start=1):
            if not raw.strip():
                continue
            try:
                data = json.loads(raw)
            except json.JSONDecodeError as exc:
                raise ApprovalError(f"{path}:{lineno} 不是 JSON：{exc}") from exc
            if not isinstance(data, dict):
                raise ApprovalError(f"{path}:{lineno} 不是 JSON 对象。")
            kind = data.get("kind")
            if kind == "requested":
                approval = Approval(
                    approval_id=str(data["approval_id"]),
                    action_id=str(data.get("action_id", "")),
                    command=str(data["command"]),
                    capability=str(data.get("capability", "")),
                    target=str(data.get("target", "")),
                    subject=str(data["subject"]),
                    requested_at=float(str(data["requested_at"])),
                    expires_at=float(str(data["expires_at"])),
                    reason=str(data.get("reason", "")),
                )
                if approval.approval_id in self._rows:
                    raise ApprovalError(
                        f"{path}:{lineno} 重复的 approval_id。"
                    )
                self._rows[approval.approval_id] = approval
            elif kind == "decided":
                approval_id = str(data["approval_id"])
                current = self._rows.get(approval_id)
                if current is None:
                    raise ApprovalError(
                        f"{path}:{lineno} 决定指向不存在的审批 {approval_id!r}。"
                    )
                self._rows[approval_id] = replace(
                    current,
                    decision=str(data["decision"]),
                    decided_by=str(data.get("decided_by", "")),
                    decided_at=float(str(data["decided_at"])),
                    comment=str(data.get("comment", "")),
                )
            elif kind == "consumed":
                approval_id = str(data["approval_id"])
                current = self._rows.get(approval_id)
                if current is None:
                    raise ApprovalError(
                        f"{path}:{lineno} 消费指向不存在的审批 {approval_id!r}。"
                    )
                self._rows[approval_id] = replace(
                    current,
                    consumed_at=float(str(data["consumed_at"])),
                    consume_result=str(data.get("result", "")),
                )
            else:
                raise ApprovalError(f"{path}:{lineno} 未知的 kind {kind!r}。")


def _new_id() -> str:
    return "ap_" + secrets.token_hex(8)
