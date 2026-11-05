"""任务与执行记录：**task 只是人类可读的索引，不是授权。**

一条 instruction 对应一条 execution。`execution_id` 在提交入口生成，早于
授权判定，所以 denied 也有 id，也能挂回 task。task 不存状态，状态由它指向
的 execution 派生；denied/failed 算失败，hangup 是挂起而非失败。

存储是 append-only 的 `tasks.jsonl`：一行一个 task 或 execution。文件可 grep、
可直接读；加载时只做校验，不重写。

## `Binding`：task 作为**实验单元**的那一半（2026-11-05）

人类定调："**task 注册的是实验单元：scenario + 起止条件 + 用哪个 composition
脚本 + 哪个 projector 模式**"，并且"**两者分开注册、在 task 启动时绑定**"。

所以 `Task` 多了一个**可选**的 `binding`。它可选不是偷懒，是为了不破坏
既有记录：旧 `tasks.jsonl` 里没有这个字段，读出来是 `None`，语义是
"这个 task 只是个名字索引，不是实验单元"。把它当默认值填一个 Binding，
会让所有旧 task 悄悄变成"实验单元"，而那些从来没有脚本和 projector。

**绑定为什么是快照，不是引用**：`Binding` 里存的是 `composition_script_id`
（内容寻址的脚本 id），不是"当前最新的那个脚本"。于是"这个 task 当时用的是
哪份流程"永远可回答——脚本后来被改了，旧 task 仍然指向旧那份。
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
    "Binding",
    "BindingError",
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


class BindingError(TaskError):
    """task 的实验单元绑定不合法。"""


class ExecutionStatus(str, Enum):
    SUCCEEDED = "succeeded"
    FAILED = "failed"
    DENIED = "denied"
    HANGUP = "hangup"


@dataclass(frozen=True, slots=True)
class Binding:
    """**一个 task 作为实验单元时要定下来的四件事。**

    | 字段 | 回答 |
    |---|---|
    | `composition_script_id` | 用哪份流程（内容寻址，改不动历史） |
    | `projector_mode` | 回测时喂哪种来源的信息 |
    | `scenario` | 在什么场景里跑（给人看的自由标签，**不进指纹**） |
    | `start_when` / `stop_when` | 起止条件（**名字**，不是表达式） |

    ## 为什么 `start_when` / `stop_when` 是字符串，不是可调用对象

    与 `composition.Guard` 同一条纪律：注册面收**名字**，不收代码。
    一个能收 lambda 的注册面就是远程代码执行，而且脚本再也不能被内容寻址
    ——函数没有稳定的哈希。

    ## 为什么 `scenario` 不进指纹

    它是**人能读的标签**（"修一个 off-by-one"），不是判据。让它进指纹，
    改一个错别字就会让"同一份实验"变成两份。
    """

    composition_script_id: str
    projector_mode: str
    scenario: str = ""
    start_when: str = ""
    stop_when: str = ""

    def __post_init__(self) -> None:
        if not self.composition_script_id.strip():
            raise BindingError("实验单元必须绑定一份 composition 脚本。")
        if not self.projector_mode.strip():
            raise BindingError(
                "实验单元必须写明 projector_mode——"
                "否则「这次看到的到底是历史还是现生成的」事后答不了。"
            )

    def to_json(self) -> dict[str, object]:
        return {
            "composition_script_id": self.composition_script_id,
            "projector_mode": self.projector_mode,
            "scenario": self.scenario,
            "start_when": self.start_when,
            "stop_when": self.stop_when,
        }

    @classmethod
    def from_json(cls, data: Mapping[str, object]) -> Binding:
        if not isinstance(data, Mapping):
            raise BindingError("binding 必须是对象。")
        return cls(
            composition_script_id=str(data["composition_script_id"]),
            projector_mode=str(data["projector_mode"]),
            scenario=str(data.get("scenario", "")),
            start_when=str(data.get("start_when", "")),
            stop_when=str(data.get("stop_when", "")),
        )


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
    binding: Binding | None = None
    """**实验单元的那一半。** `None` = 这个 task 只是名字索引（旧记录都是）。"""

    def to_json(self) -> dict[str, object]:
        return {
            "kind": "task",
            "task_id": self.task_id,
            "name": self.name,
            "created_at": self.created_at,
            "binding": None if self.binding is None else self.binding.to_json(),
        }

    @classmethod
    def from_json(cls, data: Mapping[str, object]) -> Task:
        task_id = str(data["task_id"])
        name = str(data["name"])
        if not task_id.strip():
            raise TaskError("task_id 不能为空。")
        if not name.strip():
            raise TaskError("task 名不能为空。")
        raw_binding = data.get("binding")
        binding: Binding | None = None
        if raw_binding is not None:
            if not isinstance(raw_binding, Mapping):
                raise BindingError("binding 必须是对象。")
            binding = Binding.from_json(raw_binding)
        return cls(
            task_id=task_id,
            name=name,
            created_at=float(str(data["created_at"])),
            binding=binding,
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

    def create(
        self, name: str, *, now: float, binding: Binding | None = None
    ) -> Task:
        """建一个 task。**`binding` 可选**：不给就只是个名字索引。

        给了它就等于把这个 task 注册成**实验单元**：脚本 id + projector 模式
        在**这一刻**被钉住，之后改脚本不会回头改这个 task 记录。
        """
        cleaned = name.strip()
        if not cleaned:
            raise TaskError("task 名不能为空。")
        if len(cleaned) > 120:
            raise TaskError("task 名不能超过 120 个字符。")
        task = Task(
            task_id=f"task_{secrets.token_hex(6)}",
            name=cleaned,
            created_at=now,
            binding=binding,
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
