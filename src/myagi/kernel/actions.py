"""动作状态机：**已发出的动作必落三态之一。**

抄 durable execution 的 activity 语义，不抄它的持久化引擎：

```text
            begin
              │
              ▼
           PENDING ──succeed──→ SUCCEEDED
              │  └────fail────→ FAILED
              │
              └──cancel──→ 仍是 PENDING（副作用未知，附原因）
```

四条规矩：

1. 终态不可回退，也不能删除；
2. 同一 `action_id` 只能 begin 一次（幂等键，重放不产生第二个动作）；
3. 取消**不是**失败——副作用可能已经发生，必须留在 pending 等人对账；
4. `succeed` 只是"执行方报告完成"，**不是核验**（H3）。
"""

from __future__ import annotations

from dataclasses import dataclass, replace
from enum import Enum
from typing import Mapping

__all__ = [
    "ActionState",
    "Action",
    "ActionJournal",
    "ActionError",
    "DuplicateAction",
    "UnknownAction",
    "IllegalTransition",
]


class ActionError(Exception):
    """动作层错误基类。"""


class DuplicateAction(ActionError):
    """同一个 action_id 第二次 begin。**幂等键冲突是调用方错误。**"""


class UnknownAction(ActionError):
    """没有这个动作。"""


class IllegalTransition(ActionError):
    """终态不可回退，pending 才能收敛。"""


class ActionState(str, Enum):
    PENDING = "pending"
    SUCCEEDED = "succeeded"
    FAILED = "failed"


@dataclass(frozen=True, slots=True)
class Action:
    """一次已发出的动作。**`snapshot` 是它作用的状态。**"""

    action_id: str
    capability: str
    target: str
    actor: str
    state: ActionState
    trace_id: str
    snapshot: str
    created_at: float
    updated_at: float
    attempt: int = 1
    result: str | None = None
    artifact: str | None = None
    after: str | None = None
    error: str | None = None
    note: str | None = None

    @property
    def terminal(self) -> bool:
        return self.state is not ActionState.PENDING

    def to_json(self) -> dict[str, object]:
        return {
            "action_id": self.action_id,
            "capability": self.capability,
            "target": self.target,
            "actor": self.actor,
            "state": self.state.value,
            "trace_id": self.trace_id,
            "snapshot": self.snapshot,
            "created_at": self.created_at,
            "updated_at": self.updated_at,
            "attempt": self.attempt,
            "result": self.result,
            "artifact": self.artifact,
            "after": self.after,
            "error": self.error,
            "note": self.note,
        }

    @classmethod
    def from_json(cls, data: Mapping[str, object]) -> Action:
        def optional(name: str) -> str | None:
            value = data.get(name)
            return None if value is None else str(value)

        return cls(
            action_id=str(data["action_id"]),
            capability=str(data["capability"]),
            target=str(data["target"]),
            actor=str(data["actor"]),
            state=ActionState(str(data["state"])),
            trace_id=str(data["trace_id"]),
            snapshot=str(data["snapshot"]),
            created_at=float(str(data["created_at"])),
            updated_at=float(str(data["updated_at"])),
            attempt=int(str(data["attempt"])),
            result=optional("result"),
            artifact=optional("artifact"),
            after=optional("after"),
            error=optional("error"),
            note=optional("note"),
        )


class ActionJournal:
    """内存动作台账。**只增不改；状态单向。**"""

    def __init__(self) -> None:
        self._actions: dict[str, Action] = {}

    def begin(
        self,
        *,
        action_id: str,
        capability: str,
        target: str,
        actor: str,
        trace_id: str,
        snapshot: str,
        now: float,
        attempt: int = 1,
    ) -> Action:
        if not action_id:
            raise ValueError("action_id 不能为空。")
        if not actor:
            raise ValueError("动作必须有执行者。")
        if action_id in self._actions:
            raise DuplicateAction(
                f"动作 {action_id!r} 已存在；幂等键不能复用。"
            )
        action = Action(
            action_id=action_id,
            capability=capability,
            target=target,
            actor=actor,
            state=ActionState.PENDING,
            trace_id=trace_id,
            snapshot=snapshot,
            created_at=now,
            updated_at=now,
            attempt=attempt,
        )
        self._actions[action_id] = action
        return action

    def succeed(
        self,
        action_id: str,
        *,
        result: str,
        artifact: str | None = None,
        after: str | None = None,
        now: float,
    ) -> Action:
        action = self._require(action_id)
        if action.state is ActionState.SUCCEEDED:
            if action.result == result:
                return action
            raise IllegalTransition(
                f"动作 {action_id!r} 已以另一个结果完成，不能改写。"
            )
        if action.state is ActionState.FAILED:
            raise IllegalTransition(
                f"动作 {action_id!r} 已失败，不能改写成成功。"
            )
        updated = replace(
            action,
            state=ActionState.SUCCEEDED,
            result=result,
            artifact=artifact,
            after=after,
            updated_at=now,
        )
        self._actions[action_id] = updated
        return updated

    def fail(self, action_id: str, *, error: str, now: float) -> Action:
        action = self._require(action_id)
        if action.state is ActionState.FAILED:
            if action.error == error:
                return action
            raise IllegalTransition(
                f"动作 {action_id!r} 已以另一个错误失败，不能改写。"
            )
        if action.state is ActionState.SUCCEEDED:
            raise IllegalTransition(
                f"动作 {action_id!r} 已成功，不能再失败。"
            )
        updated = replace(
            action,
            state=ActionState.FAILED,
            error=error,
            updated_at=now,
        )
        self._actions[action_id] = updated
        return updated

    def cancel(self, action_id: str, *, reason: str, now: float) -> Action:
        """取消。**状态仍是 PENDING**——副作用是否发生还不知道。"""
        action = self._require(action_id)
        if action.terminal:
            raise IllegalTransition(
                f"动作 {action_id!r} 已是 {action.state.value}，不能再取消。"
            )
        updated = replace(
            action,
            note=f"cancelled: {reason}",
            updated_at=now,
        )
        self._actions[action_id] = updated
        return updated

    def reconcile(
        self, action_id: str, *, succeeded: bool, detail: str, now: float
    ) -> Action:
        """对账后收敛 pending。**必须给出结果，不能让它消失。**"""
        if succeeded:
            return self.succeed(
                action_id, result=detail, artifact=None, after=None, now=now
            )
        return self.fail(action_id, error=detail, now=now)

    def get(self, action_id: str) -> Action:
        return self._require(action_id)

    def pending(self) -> tuple[Action, ...]:
        return tuple(
            action
            for action in self._actions.values()
            if action.state is ActionState.PENDING
        )

    def all(self) -> tuple[Action, ...]:
        return tuple(self._actions[key] for key in self._actions)

    def _require(self, action_id: str) -> Action:
        found = self._actions.get(action_id)
        if found is None:
            raise UnknownAction(f"没有动作 {action_id!r}。")
        return found
