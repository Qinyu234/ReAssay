"""任务与执行记录：**task 只是人类可读的索引，不是授权。**

一条 instruction 对应一条 execution。`execution_id` 在提交入口生成，早于
授权判定，所以 denied 也有 id，也能挂回 task。task 不存状态，状态由它指向
的 execution 派生；denied/failed 算失败，hangup 是挂起而非失败。

存储是 append-only 的 `tasks.jsonl`：一行一个 task 或 execution。文件可 grep、
可直接读；加载时只做校验，不重写。
"""

from __future__ import annotations

import json
import os
import secrets
import threading
from collections.abc import Mapping
from dataclasses import dataclass
from enum import Enum
from pathlib import Path

__all__ = [
    "ExecutionStatus",
    "Task",
    "Execution",
    "TaskLog",
    "TaskError",
    "UnknownTask",
    "UnknownExecution",
    "task_status",
]


class TaskError(ValueError):
    """任务/执行记录不合法。"""


class UnknownTask(TaskError):
    """task_id 不存在。"""


class UnknownExecution(TaskError):
    """execution_id 不存在。"""


class ExecutionStatus(str, Enum):
    SUCCEEDED = "succeeded"
    FAILED = "failed"
    DENIED = "denied"
    HANGUP = "hangup"


def task_status(statuses: tuple[ExecutionStatus, ...]) -> str:
    """从 execution 派生 task 状态。**不存 task.status。**"""
    if not statuses:
        return "open"
    if ExecutionStatus.HANGUP in statuses:
        return "hangup"
    if (
        ExecutionStatus.DENIED in statuses
        or ExecutionStatus.FAILED in statuses
    ):
        return "failed"
    return "succeeded"


@dataclass(frozen=True, slots=True)
class Task:
    task_id: str
    name: str
    created_at: float

    def to_json(self) -> dict[str, object]:
        return {
            "kind": "task",
            "task_id": self.task_id,
            "name": self.name,
            "created_at": self.created_at,
        }

    @classmethod
    def from_json(cls, data: Mapping[str, object]) -> Task:
        task_id = str(data["task_id"])
        name = str(data["name"])
        if not task_id.strip():
            raise TaskError("task_id 不能为空。")
        if not name.strip():
            raise TaskError("task 名不能为空。")
        return cls(
            task_id=task_id,
            name=name,
            created_at=float(str(data["created_at"])),
        )


@dataclass(frozen=True, slots=True)
class Execution:
    execution_id: str
    task_id: str | None
    instruction: dict[str, object]
    status: ExecutionStatus
    refusal: str
    detail: str
    action_id: str
    snapshot: str
    at: float
    replay: dict[str, object] | None = None
    """**最小重放指令**（06 §9）：`{base, final, commands, steps}`。
    只对改世界的成功动作有值；旧记录里没有这个字段，读出来是 `None`。"""

    def to_json(self) -> dict[str, object]:
        return {
            "kind": "execution",
            "execution_id": self.execution_id,
            "task_id": self.task_id,
            "instruction": self.instruction,
            "status": self.status.value,
            "refusal": self.refusal,
            "detail": self.detail,
            "action_id": self.action_id,
            "snapshot": self.snapshot,
            "at": self.at,
            "replay": self.replay,
        }

    @classmethod
    def from_json(cls, data: Mapping[str, object]) -> Execution:
        raw_instruction = data.get("instruction")
        if not isinstance(raw_instruction, Mapping):
            raise TaskError("execution 缺少 instruction 对象。")
        task_id = data.get("task_id")
        raw_replay = data.get("replay")
        return cls(
            execution_id=str(data["execution_id"]),
            task_id=None if task_id is None else str(task_id),
            instruction={str(k): v for k, v in raw_instruction.items()},
            status=ExecutionStatus(str(data["status"])),
            refusal=str(data.get("refusal", "")),
            detail=str(data.get("detail", "")),
            action_id=str(data.get("action_id", "")),
            snapshot=str(data.get("snapshot", "")),
            at=float(str(data["at"])),
            replay=(
                {str(k): v for k, v in raw_replay.items()}
                if isinstance(raw_replay, Mapping)
                else None
            ),
        )


class TaskLog:
    """`tasks.jsonl` 的追加与投影。"""

    def __init__(self, path: str | Path) -> None:
        self._path = Path(path)
        self._lock = threading.Lock()
        self._tasks: dict[str, Task] = {}
        self._executions: list[Execution] = []
        self._by_id: dict[str, Execution] = {}
        self._load()

    @property
    def path(self) -> Path:
        return self._path

    def _load(self) -> None:
        if not self._path.exists() or self._path.stat().st_size == 0:
            return
        with self._path.open("r", encoding="utf-8") as handle:
            for lineno, raw in enumerate(handle, 1):
                line = raw.strip()
                if not line:
                    continue
                try:
                    data = json.loads(line)
                except json.JSONDecodeError as exc:
                    raise TaskError(
                        f"{self._path}:{lineno} 不是合法 JSON：{exc}"
                    ) from exc
                if not isinstance(data, dict):
                    raise TaskError(f"{self._path}:{lineno} 不是 JSON 对象。")
                kind = data.get("kind")
                if kind == "task":
                    task = Task.from_json(data)
                    if task.task_id in self._tasks:
                        raise TaskError(
                            f"{self._path}:{lineno} task 重复：{task.task_id}"
                        )
                    self._tasks[task.task_id] = task
                elif kind == "execution":
                    execution = Execution.from_json(data)
                    if execution.execution_id in self._by_id:
                        raise TaskError(
                            f"{self._path}:{lineno} execution 重复："
                            f"{execution.execution_id}"
                        )
                    self._executions.append(execution)
                    self._by_id[execution.execution_id] = execution
                else:
                    raise TaskError(
                        f"{self._path}:{lineno} 未知记录类型：{kind!r}"
                    )

    def create(self, name: str, *, now: float) -> Task:
        cleaned = name.strip()
        if not cleaned:
            raise TaskError("task 名不能为空。")
        if len(cleaned) > 120:
            raise TaskError("task 名不能超过 120 个字符。")
        task = Task(
            task_id=f"task_{secrets.token_hex(6)}",
            name=cleaned,
            created_at=now,
        )
        with self._lock:
            self._append(task.to_json())
            self._tasks[task.task_id] = task
        return task

    def record(
        self,
        *,
        execution_id: str,
        task_id: str | None,
        instruction: Mapping[str, object],
        status: ExecutionStatus,
        refusal: str,
        detail: str,
        action_id: str,
        snapshot: str,
        at: float,
        replay: Mapping[str, object] | None = None,
    ) -> Execution:
        if task_id is not None and task_id not in self._tasks:
            raise UnknownTask(f"没有 task {task_id!r}。")
        execution = Execution(
            execution_id=execution_id,
            task_id=task_id,
            instruction={str(k): v for k, v in instruction.items()},
            status=status,
            refusal=refusal,
            detail=detail,
            action_id=action_id,
            snapshot=snapshot,
            at=at,
            replay=None if replay is None else dict(replay),
        )
        with self._lock:
            self._append(execution.to_json())
            self._executions.append(execution)
            self._by_id[execution.execution_id] = execution
        return execution

    def _append(self, row: Mapping[str, object]) -> None:
        self._path.parent.mkdir(parents=True, exist_ok=True)
        line = json.dumps(
            row, sort_keys=True, ensure_ascii=False, separators=(",", ":")
        )
        with self._path.open("a", encoding="utf-8") as handle:
            handle.write(line + "\n")
            handle.flush()
            os.fsync(handle.fileno())

    def task(self, task_id: str) -> Task:
        found = self._tasks.get(task_id)
        if found is None:
            raise UnknownTask(f"没有 task {task_id!r}。")
        return found

    def tasks(self) -> tuple[Task, ...]:
        return tuple(self._tasks.values())

    def execution(self, execution_id: str) -> Execution:
        found = self._by_id.get(execution_id)
        if found is None:
            raise UnknownExecution(f"没有 execution {execution_id!r}。")
        return found

    def executions(
        self, *, task_id: str | None = None, limit: int | None = None
    ) -> tuple[Execution, ...]:
        selected = [
            item
            for item in self._executions
            if task_id is None or item.task_id == task_id
        ]
        if limit is not None:
            selected = selected[-limit:]
        return tuple(selected)
