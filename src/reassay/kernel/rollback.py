"""回滚：**把 reverse 表按写反过来的顺序，一条一条重新提交。**

用户 2026-11-03 定了两张表（`commands.py`），这里是把它们**用起来**的那一层。
回滚不是"恢复一份快照"，也不是"对两次状态做 diff"，而是一次**重放**：

```text
forward: write  docs/a.md "one"      reverse: delete_path docs/a.md
forward: write  docs/a.md "two"      reverse: write docs/a.md "one"
                                        ↓ 逆序执行
              write docs/a.md "one"  →  delete_path docs/a.md
```

三条纪律：

1. **逆序**：后来的改动先撤（否则前一条的逆会撞上后一条留下的内容）；
2. **走同一个入口**：每条逆指令都经 `Gateway.accept()`——所以它**同样**过静态范围、
   权限与授权。回滚不是特权通道，没授权就是撤回不去（`denied`），这是对的；
3. **一次改动也是一条记录**：逆指令被提交时，自己也会进 forward / reverse 两张表
   （它的逆就是"重做"）。于是"撤回撤销"天然可用，不需要另一套机制。

出错就**停在那一步**，剩下的标记 `skipped` 并把报告交回去——"一半的回滚"比"悄悄
继续"诚实：调用方要知道世界停在哪里。
"""

from __future__ import annotations

from dataclasses import dataclass, replace
from typing import TYPE_CHECKING, Callable

from .commands import Reverse
from .session import ResultStatus

if TYPE_CHECKING:  # pragma: no cover - 只为类型
    from .interface import Gateway

__all__ = [
    "RollbackEngine",
    "RollbackReport",
    "RollbackStep",
    "DEFAULT_ROLLBACK_SUBJECT",
]

#: 回滚用的主体。**它是一个普通的 subject**：授权仍按它判，不享受豁免。
DEFAULT_ROLLBACK_SUBJECT = "human:rollback"


@dataclass(frozen=True, slots=True)
class RollbackStep:
    """计划里的一步（执行后带结果）。"""

    action_id: str
    command: str
    status: str = "planned"
    """`planned` / `ok` / `denied` / `failed` / `skipped`。"""

    detail: str = ""
    undo_action_id: str = ""
    """这次逆指令自己变成的那条动作 id（它自己也有逆元 = 重做）。"""

    def to_json(self) -> dict[str, object]:
        return {
            "action_id": self.action_id,
            "command": self.command,
            "status": self.status,
            "detail": self.detail,
            "undo_action_id": self.undo_action_id,
        }


@dataclass(frozen=True, slots=True)
class RollbackReport:
    """一次回滚（或预演）的结果。**没执行的部分明确写着 `skipped`。**"""

    requested: str | None
    dry_run: bool
    steps: tuple[RollbackStep, ...]

    @property
    def complete(self) -> bool:
        """计划里的每一步都执行成功（空计划也算完成：没什么要撤）。"""
        return all(step.status == "ok" for step in self.steps)

    @property
    def executed(self) -> tuple[RollbackStep, ...]:
        return tuple(step for step in self.steps if step.status == "ok")

    @property
    def blocked_at(self) -> RollbackStep | None:
        """停在哪一步（全部成功则 `None`）。"""
        for step in self.steps:
            if step.status in ("denied", "failed"):
                return step
        return None

    def to_json(self) -> dict[str, object]:
        return {
            "requested": self.requested,
            "dry_run": self.dry_run,
            "complete": self.complete,
            "blocked_at": (
                None if self.blocked_at is None else self.blocked_at.action_id
            ),
            "steps": [step.to_json() for step in self.steps],
        }


class RollbackEngine:
    """把 `undo_plan()` 变成一次真的重放。**唯一依赖是 `Gateway.accept`。**"""

    def __init__(
        self,
        gateway: "Gateway",
        *,
        submit: Callable[[str, str], object] | None = None,
    ) -> None:
        self._gateway = gateway
        # 注入点只为测试便利：默认就是 `gateway.accept`（**唯一入口**）。
        self._submit = submit

    # ------------------------------------------------------------- 计划

    def plan(self, *, up_to: str | None = None) -> tuple[RollbackStep, ...]:
        """按逆序排出要执行的逆指令。**只读，不动世界。**"""
        rows: tuple[Reverse, ...] = self._gateway.commands.undo_plan(up_to=up_to)
        return tuple(
            RollbackStep(action_id=row.action_id, command=row.command) for row in rows
        )

    # ------------------------------------------------------------- 执行

    def run(
        self,
        *,
        up_to: str | None = None,
        dry_run: bool = False,
        user_id: str = DEFAULT_ROLLBACK_SUBJECT,
    ) -> RollbackReport:
        """执行（或预演）回滚。**遇到拒绝/失败就停下来。**"""
        plan = self.plan(up_to=up_to)
        if dry_run:
            return RollbackReport(requested=up_to, dry_run=True, steps=plan)

        done: list[RollbackStep] = []
        for index, step in enumerate(plan):
            result = self._submit_one(step.command, user_id)
            status = _status_of(result)
            done.append(
                replace(
                    step,
                    status=status,
                    detail=str(getattr(result, "detail", "")),
                    undo_action_id=str(getattr(result, "action_id", "")),
                )
            )
            if status != "ok":
                # **停在这里**：剩下的没执行，明说 skipped。
                rest = tuple(replace(item, status="skipped") for item in plan[index + 1 :])
                return RollbackReport(
                    requested=up_to, dry_run=False, steps=tuple(done) + rest
                )
        return RollbackReport(requested=up_to, dry_run=False, steps=tuple(done))

    def _submit_one(self, command: str, user_id: str) -> object:
        if self._submit is not None:
            return self._submit(command, user_id)
        return self._gateway.accept(command, user_id=user_id)


def _status_of(result: object) -> str:
    status = getattr(result, "status", None)
    if status is ResultStatus.OK:
        return "ok"
    if status is ResultStatus.DENIED:
        return "denied"
    return "failed"
