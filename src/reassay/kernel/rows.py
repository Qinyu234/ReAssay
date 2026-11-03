"""只读的"行"：**`ViewState` 的全部内容，不碰判定、不碰执行。**

`interface.Gateway` 负责"世界 → 行"的装配；这里只放行的形状，以及它们到线上
JSON 的编码。拆开的原因很实际：`interface.py` 里一大半代码是这些 `to_json`，
而这一层只依赖行本身，不认识 `Gateway`。

**每一行的 `to_json` 就是线上形状**：改字段名等于改前端契约。
"""

from __future__ import annotations

from dataclasses import dataclass
from typing import Iterable

from .session import Result
from .state import Change
from .tasks import Execution, Task, task_status
from .tick import Tick

__all__ = [
    "GrantRow",
    "ChangeRow",
    "SnapshotRow",
    "PendingRow",
    "FactRow",
    "TaskRow",
    "ExecutionRow",
    "ForkRow",
    "ViewState",
    "result_to_json",
    "change_rows",
    "execution_row",
    "task_row",
]


@dataclass(frozen=True, slots=True)
class GrantRow:
    """`GET /v1/grants` 的一行：**授权本身 + 它现在还算不算数**。

    `revoked_at` 与 `active` 是**同一份数据的两面**：前者是事实（谁在什么时候撤的），
    后者是这一刻的判定。都放在一行里，前端不必自己算过期。
    """

    grant_id: str
    subject: str
    capability: str
    version: int
    paths: tuple[str, ...]
    issued_by: str
    issued_at: float
    expires_at: float
    max_cost: int
    snapshot: str | None
    revoked_at: float | None
    active: bool

    @classmethod
    def of(
        cls, grant: object, *, revoked_at: float | None, now: float
    ) -> "GrantRow":
        from .grants import Grant  # noqa: PLC0415 — 只在这一处认识 Grant

        if not isinstance(grant, Grant):  # pragma: no cover - 类型收窄
            raise TypeError("GrantRow.of 只接受 Grant。")
        return cls(
            grant_id=grant.grant_id,
            subject=grant.subject,
            capability=grant.capability,
            version=grant.version,
            paths=grant.paths,
            issued_by=grant.issued_by,
            issued_at=grant.issued_at,
            expires_at=grant.expires_at,
            max_cost=grant.max_cost,
            snapshot=grant.snapshot,
            revoked_at=revoked_at,
            active=revoked_at is None and now < grant.expires_at,
        )

    def to_json(self) -> dict[str, object]:
        return {
            "grant_id": self.grant_id,
            "subject": self.subject,
            "capability": self.capability,
            "version": self.version,
            "paths": list(self.paths),
            "issued_by": self.issued_by,
            "issued_at": self.issued_at,
            "expires_at": self.expires_at,
            "max_cost": self.max_cost,
            "snapshot": self.snapshot,
            "revoked_at": self.revoked_at,
            "active": self.active,
        }


@dataclass(frozen=True, slots=True)
class ChangeRow:
    kind: str
    path: str
    before_blob: str | None
    after_blob: str | None

    def to_json(self) -> dict[str, object]:
        return {
            "kind": self.kind,
            "path": self.path,
            "before_blob": self.before_blob,
            "after_blob": self.after_blob,
        }


@dataclass(frozen=True, slots=True)
class SnapshotRow:
    ordinal: int
    snapshot_id: str
    parent: str | None
    paths: tuple[str, ...]
    versions: tuple[tuple[str, str], ...]
    changes: tuple[ChangeRow, ...]
    at: float | None = None
    """这个快照被写出来的时刻。**旧快照没有，是 `None`**，前端显示"—"。"""

    def blob_of(self, path: str) -> str | None:
        for candidate, blob in self.versions:
            if candidate == path:
                return blob
        return None

    def to_json(self) -> dict[str, object]:
        return {
            "ordinal": self.ordinal,
            "snapshot_id": self.snapshot_id,
            "parent": self.parent,
            "at": self.at,
            "paths": list(self.paths),
            "versions": [
                {"path": path, "blob": blob} for path, blob in self.versions
            ],
            "changes": [change.to_json() for change in self.changes],
        }


@dataclass(frozen=True, slots=True)
class PendingRow:
    action_id: str
    capability: str
    target: str
    actor: str
    state: str
    updated_at: float
    note: str | None

    def to_json(self) -> dict[str, object]:
        return {
            "action_id": self.action_id,
            "capability": self.capability,
            "target": self.target,
            "actor": self.actor,
            "state": self.state,
            "updated_at": self.updated_at,
            "note": self.note,
        }


@dataclass(frozen=True, slots=True)
class FactRow:
    seq: int
    kind: str
    subject: str
    snapshot: str
    at: float
    payload: str

    def to_json(self) -> dict[str, object]:
        return {
            "seq": self.seq,
            "kind": self.kind,
            "subject": self.subject,
            "snapshot": self.snapshot,
            "at": self.at,
            "payload": self.payload,
        }


@dataclass(frozen=True, slots=True)
class TaskRow:
    task_id: str
    name: str
    created_at: float
    status: str
    executions: int

    def to_json(self) -> dict[str, object]:
        return {
            "task_id": self.task_id,
            "name": self.name,
            "created_at": self.created_at,
            "status": self.status,
            "executions": self.executions,
        }


@dataclass(frozen=True, slots=True)
class ExecutionRow:
    execution_id: str
    task_id: str | None
    capability: str
    target: str
    status: str
    refusal: str
    detail: str
    action_id: str
    snapshot: str
    at: float

    def to_json(self) -> dict[str, object]:
        return {
            "execution_id": self.execution_id,
            "task_id": self.task_id,
            "capability": self.capability,
            "target": self.target,
            "status": self.status,
            "refusal": self.refusal,
            "detail": self.detail,
            "action_id": self.action_id,
            "snapshot": self.snapshot,
            "at": self.at,
        }


@dataclass(frozen=True, slots=True)
class ForkRow:
    """一次 fork 的结果：**只暴露路径与指向的快照。**"""

    name: str
    snapshot_id: str
    commit: str
    path: str

    def to_json(self) -> dict[str, object]:
        return {
            "name": self.name,
            "snapshot_id": self.snapshot_id,
            "commit": self.commit,
            "path": self.path,
        }


def execution_row(item: Execution) -> ExecutionRow:
    return ExecutionRow(
        execution_id=item.execution_id,
        task_id=item.task_id,
        capability=str(item.instruction.get("capability", "")),
        target=str(item.instruction.get("target", "")),
        status=item.status.value,
        refusal=item.refusal,
        detail=item.detail,
        action_id=item.action_id,
        snapshot=item.snapshot,
        at=item.at,
    )


def task_row(task: Task, executions: tuple[Execution, ...]) -> TaskRow:
    return TaskRow(
        task_id=task.task_id,
        name=task.name,
        created_at=task.created_at,
        status=task_status(tuple(item.status for item in executions)),
        executions=len(executions),
    )


def change_rows(changes: Iterable[Change]) -> tuple[ChangeRow, ...]:
    """`Change` → `ChangeRow`。**`view()` 与 `diff()` 共用这一份**。返回元组，
    因为 `ViewState.snapshots` 里存的就是元组。"""
    return tuple(
        ChangeRow(
            kind=change.kind.value,
            path=change.path,
            before_blob=change.before.blob if change.before is not None else None,
            after_blob=change.after.blob if change.after is not None else None,
        )
        for change in changes
    )



@dataclass(frozen=True, slots=True)
class ViewState:
    """一帧可渲染的只读视图。**不含判定，也不含前端自己的状态。**"""

    current: str
    paths: tuple[str, ...]
    snapshots: tuple[SnapshotRow, ...]
    pending: tuple[PendingRow, ...]
    facts: tuple[FactRow, ...]
    tasks: tuple[TaskRow, ...] = ()
    executions: tuple[ExecutionRow, ...] = ()
    tick: "Tick | None" = None

    def to_json(self) -> dict[str, object]:
        return {
            "current": self.current,
            "paths": list(self.paths),
            "snapshots": [row.to_json() for row in self.snapshots],
            "pending": [row.to_json() for row in self.pending],
            "facts": [row.to_json() for row in self.facts],
            "tasks": [row.to_json() for row in self.tasks],
            "executions": [row.to_json() for row in self.executions],
            "tick": None if self.tick is None else self.tick.to_json(),
        }


def result_to_json(result: Result) -> dict[str, object]:
    """`Result` 的线上形态。

    `read` 的结果把字节解成文本放 `data`（二进制就不放，免得上线污染 JSON）；
    其余动作的 `data` 本来就没有。"读一个文件"和"改一个文件"是同一件事的两种答案，
    前端不需要为此走第二个端点。
    """
    data: str | None = None
    if result.data is not None:
        try:
            data = result.data.decode("utf-8")
        except UnicodeDecodeError:
            data = None
    return {
        "status": result.status.value,
        "snapshot": result.snapshot,
        "action_id": result.action_id,
        "execution_id": result.execution_id,
        "grant_id": result.grant_id,
        "detail": result.detail,
        "refusal": result.refusal.value,
        "reason": result.reason,
        "feedback": (
            None if result.feedback is None else result.feedback.to_json()
        ),
        "artifact": result.artifact,
        # **未授权时开的审批单号**（2026-11-03）：前端据此显示"已提交审批"，
        # 模型据此等待而不是重试。没有审批队列时是 None。
        "approval_id": result.approval_id,
        "data": data,
        "replay": None if result.replay is None else result.replay.to_json(),
        "trace": {
            "trace_id": result.trace.trace_id,
            "span_id": result.trace.span_id,
        },
    }
