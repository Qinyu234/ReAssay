"""L6 接入契约：**一条 instruction 进，一条记录出。**

01 §6.6 把交互留给"两种形式"，但没有留下第二套语义。这里的边界只有三件事：

```text
前端（TUI / web / 任何东西）
  │ 1. 把人的动作编译成 Instruction        ← 前端唯一的输出
  │ 2. 读 ViewState（当前、历史、待办、事实） ← 前端唯一的输入
  ▼
Kernel / Timeline / ActionJournal / FactLog
```

**前端不持有权威状态**（01 §7："让界面参与状态管理"是明确不做）。它可以把
`ViewState` 缓存一帧，但任何判断都回到这里重新读。web 端将来复用同一组
`Instruction` / `ViewState`，只是换传输方式。

`Instruction` 是 `Request` 的线上形态：字段一一对应，`trace` 用 W3C
`traceparent` 字符串。**解析严格**——未知字段整体失败，不猜、不忽略。
"""

from __future__ import annotations

import json
import re
import secrets
import time
from dataclasses import dataclass, replace
from pathlib import Path
from typing import Callable, Mapping

from .command import Command, CommandError, format_command, parse_command
from .grants import Grant, GrantError
from .session import (
    Kernel,
    Pin,
    Request,
    Result,
    ResultStatus,
    Source,
    UnknownCommand,
    command_arguments,
)
from .tick import Tick, TickLog
from .tasks import (
    Execution,
    ExecutionStatus,
    Task,
    TaskLog,
    task_status,
)
from .state import StateError
from .timeline import StatePaths
from .trace import InvalidTraceContext, TraceContext

__all__ = [
    "INSTRUCTION_CONTRACT",
    "InstructionError",
    "GrantFileError",
    "Instruction",
    "ChangeRow",
    "SnapshotRow",
    "PendingRow",
    "FactRow",
    "TaskRow",
    "ExecutionRow",
    "ForkRow",
    "ViewState",
    "Gateway",
    "result_to_json",
    "format_command",
    "parse_command",
    "Command",
    "CommandError",
    "UnknownCommand",
]


INSTRUCTION_CONTRACT = 1

_FORK_UNSAFE = re.compile(r"[^A-Za-z0-9._-]+")
_FORK_RESERVED = frozenset(
    {"CON", "PRN", "AUX", "NUL"}
    | {f"COM{i}" for i in range(1, 10)}
    | {f"LPT{i}" for i in range(1, 10)}
)

_KEYS = frozenset(
    {
        "contract",
        "source",
        "subject",
        "capability",
        "target",
        "arguments",
        "version",
        "snapshot",
        "expected_blob",
        "idempotency_key",
        "trace",
        "task_id",
        "command",
        "tick",
    }
)


class InstructionError(ValueError):
    """指令不合法。**整条拒绝，不部分执行。**"""


class GrantFileError(ValueError):
    """`grants.jsonl` 不合法。**整份拒绝，不跳过坏行。**"""


@dataclass(frozen=True, slots=True)
class Instruction:
    """**审计记录里的一条执行**，不是前端接口。

    前端只送 `user_id` + 指令文本（`command`）。这里其余字段都是后端从文本与
    当前状态装配出来的：`snapshot` 是**所依据的状态**，`expected_blob` 是 CAS 的
    预期内容，两者都不是"提示"，是判定输入。
    """

    source: Source
    subject: str
    capability: str
    target: str = ""
    arguments: tuple[tuple[str, str], ...] = ()
    version: int | None = None
    snapshot: str | None = None
    expected_blob: str | None = None
    idempotency_key: str | None = None
    trace: str | None = None
    task_id: str | None = None
    command: str | None = None
    tick: int | None = None
    contract: int = INSTRUCTION_CONTRACT

    def __post_init__(self) -> None:
        if self.contract != INSTRUCTION_CONTRACT:
            raise InstructionError(
                f"不支持的指令契约版本 {self.contract!r}；"
                f"本端只认 {INSTRUCTION_CONTRACT}。"
            )
        if not isinstance(self.source, Source):
            raise InstructionError("source 必须是 Source。")
        if not self.subject.strip():
            raise InstructionError("指令必须有主体。")
        if not self.capability.strip():
            raise InstructionError("指令必须有能力的名字。")
        keys = [key for key, _ in self.arguments]
        if len(keys) != len(set(keys)):
            raise InstructionError("指令参数不能有重复键。")
        if self.trace is not None:
            try:
                TraceContext.parse(self.trace)
            except InvalidTraceContext as exc:
                raise InstructionError(str(exc)) from exc

    # ------------------------------------------------------------- 线上形态

    def to_json(self) -> dict[str, object]:
        return {
            "contract": self.contract,
            "source": self.source.value,
            "subject": self.subject,
            "capability": self.capability,
            "target": self.target,
            "arguments": {key: value for key, value in self.arguments},
            "version": self.version,
            "snapshot": self.snapshot,
            "expected_blob": self.expected_blob,
            "idempotency_key": self.idempotency_key,
            "trace": self.trace,
            "task_id": self.task_id,
            "command": self.command,
            "tick": self.tick,
        }

    def to_json_text(self) -> str:
        return json.dumps(
            self.to_json(), sort_keys=True, ensure_ascii=False, separators=(",", ":")
        )

    @classmethod
    def from_json(cls, data: Mapping[str, object]) -> Instruction:
        unknown = sorted(set(data) - _KEYS)
        if unknown:
            raise InstructionError(f"指令含未知字段：{', '.join(unknown)}。")
        missing = sorted({"source", "subject", "capability"} - set(data))
        if missing:
            raise InstructionError(f"指令缺少字段：{', '.join(missing)}。")

        raw_source = data["source"]
        try:
            source = Source(str(raw_source))
        except ValueError as exc:
            raise InstructionError(f"未知来源 {raw_source!r}。") from exc

        raw_arguments = data.get("arguments", {})
        if raw_arguments is None:
            raw_arguments = {}
        if not isinstance(raw_arguments, Mapping):
            raise InstructionError("arguments 必须是对象。")

        raw_version = data.get("version")
        if raw_version is not None and not isinstance(raw_version, int):
            raise InstructionError("version 必须是整数或 null。")

        def optional(name: str) -> str | None:
            value = data.get(name)
            if value is None:
                return None
            if not isinstance(value, str):
                raise InstructionError(f"{name} 必须是字符串或 null。")
            return value

        return cls(
            source=source,
            subject=str(data["subject"]),
            capability=str(data["capability"]),
            target=optional("target") or "",
            arguments=tuple(
                (str(key), str(value)) for key, value in raw_arguments.items()
            ),
            version=raw_version,
            snapshot=optional("snapshot"),
            expected_blob=optional("expected_blob"),
            idempotency_key=optional("idempotency_key"),
            trace=optional("trace"),
            task_id=optional("task_id"),
            command=optional("command"),
            tick=(
                int(str(data["tick"]))
                if data.get("tick") is not None
                else None
            ),
            contract=int(str(data.get("contract", INSTRUCTION_CONTRACT))),
        )

    @classmethod
    def from_json_text(cls, text: str) -> Instruction:
        try:
            data = json.loads(text)
        except json.JSONDecodeError as exc:
            raise InstructionError(f"不是合法 JSON：{exc}") from exc
        if not isinstance(data, dict):
            raise InstructionError("指令必须是 JSON 对象。")
        return cls.from_json(data)

    # ------------------------------------------------------------- 进内核

    def to_request(self, *, pin: Pin | None = None) -> Request:
        """编译成内核请求。**这是唯一一条进入执行的路径。**

        `pin` 是这一拍起跳时定下的基线；给定时内核**只看起跳**，
        不再看 `self.snapshot`（那是装配时写下的值，用于审计）。
        """
        return Request(
            source=self.source,
            subject=self.subject,
            capability=self.capability,
            target=self.target,
            arguments=self.arguments,
            version=self.version,
            trace=(
                TraceContext.parse(self.trace) if self.trace is not None else None
            ),
            snapshot=self.snapshot,
            expected_blob=self.expected_blob,
            idempotency_key=self.idempotency_key,
            pin=pin,
        )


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


def _execution_row(item: Execution) -> ExecutionRow:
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


def _task_row(task: Task, executions: tuple[Execution, ...]) -> TaskRow:
    return TaskRow(
        task_id=task.task_id,
        name=task.name,
        created_at=task.created_at,
        status=task_status(tuple(item.status for item in executions)),
        executions=len(executions),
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
        "feedback": (
            None if result.feedback is None else result.feedback.to_json()
        ),
        "artifact": result.artifact,
        "data": data,
        "trace": {
            "trace_id": result.trace.trace_id,
            "span_id": result.trace.span_id,
        },
    }


class Gateway:
    """一个状态目录的接入点。**前端只跟它说话。**"""

    def __init__(
        self,
        kernel: Kernel,
        *,
        state_dir: Path,
        clock: Callable[[], float],
        tasks: TaskLog,
        ticks: TickLog | None = None,
    ) -> None:
        self._kernel = kernel
        self._state_dir = state_dir
        self._clock = clock
        self._tasks = tasks
        self._ticks = (
            ticks if ticks is not None else TickLog(state_dir / "ticks.jsonl")
        )

    @classmethod
    def open(
        cls,
        *,
        state_dir: str | Path,
        paths: tuple[str, ...],
        clock: Callable[[], float] | None = None,
        grants_path: str | Path | None = None,
    ) -> Gateway:
        """打开状态目录，并装入**已发出的** grant。

        `grants.jsonl` 是授权数据，不是前端状态：由人/策略引擎写，TUI 只读。
        文件不存在等于没有授权——默认拒绝，不自动发 grant（01 §6.3 未定）。
        """
        from .persist import open_kernel  # noqa: PLC0415

        layout = StatePaths(state_dir)
        kernel, _ = open_kernel(
            paths=paths,
            objects_dir=layout.objects,
            snapshots_path=layout.snapshots,
            facts_path=layout.facts,
            actions_path=layout.actions,
            clock=clock,
        )
        source = (
            Path(grants_path)
            if grants_path is not None
            else layout.root / "grants.jsonl"
        )
        for grant in _load_grants(source):
            kernel.issue_grant(grant)
        return cls(
            kernel,
            state_dir=layout.root,
            clock=clock if clock is not None else time.time,
            tasks=TaskLog(layout.tasks),
            ticks=TickLog(layout.root / "ticks.jsonl"),
        )

    def checkpoint(self, *, message: str = "checkpoint") -> str | None:
        """把 WAL 里尚未进 git 的快照**批量**提交成 commit 链。

        这是显式检查点，不是每次写入的自动动作：git commit 存的是全量
        快照树，按心跳逐个提交会制造大量无意义 commit。调用时机由前端/批
        边界/空闲决定（01 §6.1 的批参数仍未定，这里不预设立即）。

        返回当前快照的 commit id；没有任何快照时返回 `None`。需要
        `dulwich`，没有安装时抛 `GitUnavailable`。
        """
        from .git_history import GitHistory  # noqa: PLC0415

        git = GitHistory(self._state_dir / "repo")
        for snapshot in self._kernel.workspace.history():
            if git.commit_for(snapshot.snapshot_id) is None:
                git.commit_snapshot(
                    snapshot,
                    store=self._kernel.workspace.store,
                    at=self._clock(),
                    message=message,
                )
        return git.commit_for(self._kernel.snapshot.snapshot_id)

    @property
    def state_dir(self) -> Path:
        return self._state_dir

    @property
    def kernel(self) -> Kernel:
        return self._kernel

    def submit(self, instruction: Instruction) -> Result:
        """提交一条已装配的指令，并留下一条 execution 记录。

        这是**内部入口**：`Instruction` 的 `snapshot` / `expected_blob` 必须已经
        被装配好。外部只走 `accept()`——它收的是一段指令文本。
        """
        return self._submit(instruction)

    # ------------------------------------------------------------- 心跳

    def liftoff(self) -> Tick:
        """**起跳**：拍号 +1，把当前快照定成这一拍的基线。"""
        return self._ticks.liftoff(
            snapshot=self._kernel.snapshot.snapshot_id, now=self._clock()
        )

    def land(self, *, read_seq: int | None = None) -> Tick:
        """**落地**：收这一拍的结果，读点从这里才前进。"""
        return self._ticks.land(read_seq=read_seq, now=self._clock())

    def current_tick(self) -> Tick | None:
        """最近一跳（含未落地的半拍）。**"每次都看起跳"就是看它。**"""
        return self._ticks.current()

    def ticks(self) -> tuple[Tick, ...]:
        return self._ticks.ticks()

    def accept(
        self,
        text: str,
        *,
        user_id: str,
        source: Source = Source.HUMAN,
        task_id: str | None = None,
    ) -> Result:
        """**外部唯一的入口**：`user_id` + 一段指令文本进，一条结果出。

        五步，顺序固定：

        1. **解析**（纯函数）——语法不对就 `CommandError`，什么都没发生；
        2. **翻译**（查前缀表）——不在表里就 `UnknownCommand`，连参数都不解释；
        3. **看起跳**——有打开的拍就用**它起跳时定下的快照**做基线（01 §6.1：
           两次一组，每次看起跳）；没有打开的拍才退回"当前快照"；
        4. **`source` 由 user_id 推出**（`model:` 开头即模型），不做任何分叉（X-7）；
        5. 进内核：静态范围 → 授权（默认拒绝）→ 执行 → 记账。

        审计记录里存的是**指令文本本身**，所以"每一步可复原"从这一行就能重放。
        """
        command = parse_command(text)
        target, arguments = command_arguments(command)
        pin = self._pin()
        base = pin.snapshot if pin is not None else self._kernel.snapshot.snapshot_id
        instruction = Instruction(
            source=source,
            subject=user_id,
            capability=command.name,
            target=target,
            arguments=arguments,
            snapshot=base,
            expected_blob=self._blob_in(base, target),
            idempotency_key=command.value("idem"),
            trace=command.value("trace"),
            task_id=task_id,
            command=text,
            tick=pin.tick if pin is not None else None,
        )
        result = self._submit(instruction, pin=pin)
        if pin is not None:
            self._ticks.note(
                result.execution_id,
                status=result.status.value,
                refusal=result.refusal.value,
                now=self._clock(),
            )
        return result

    def _pin(self) -> Pin | None:
        open_tick = self._ticks.open_tick()
        if open_tick is None:
            return None
        return Pin(
            tick=open_tick.index,
            snapshot=open_tick.snapshot,
            read_seq=open_tick.read_seq,
        )

    def _blob_in(self, snapshot_id: str, path: str) -> str | None:
        """**指认快照里**这条路径的 blob——不是当前快照里的。"""
        try:
            version = self._kernel.workspace.version_of(path, snapshot_id=snapshot_id)
        except (StateError, KeyError):
            return None
        return None if version is None else version.blob

    def _submit(self, instruction: Instruction, *, pin: Pin | None = None) -> Result:
        execution_id = f"exec_{secrets.token_hex(8)}"
        task_id = instruction.task_id
        if task_id is not None:
            self._tasks.task(task_id)
        started = self._clock()
        try:
            result = self._kernel.submit(instruction.to_request(pin=pin))
        except Exception as exc:
            self._tasks.record(
                execution_id=execution_id,
                task_id=task_id,
                instruction=instruction.to_json(),
                status=ExecutionStatus.FAILED,
                refusal="exception",
                detail=f"{type(exc).__name__}: {exc}",
                action_id="",
                snapshot=self._kernel.snapshot.snapshot_id,
                at=started,
            )
            raise
        status = {
            ResultStatus.OK: ExecutionStatus.SUCCEEDED,
            ResultStatus.DENIED: ExecutionStatus.DENIED,
            ResultStatus.FAILED: ExecutionStatus.FAILED,
        }[result.status]
        self._tasks.record(
            execution_id=execution_id,
            task_id=task_id,
            instruction=instruction.to_json(),
            status=status,
            refusal=result.refusal.value,
            detail=result.detail,
            action_id=result.action_id,
            snapshot=result.snapshot,
            at=started,
        )
        return replace(result, execution_id=execution_id)

    def create_task(self, name: str) -> TaskRow:
        task = self._tasks.create(name, now=self._clock())
        return TaskRow(
            task_id=task.task_id,
            name=task.name,
            created_at=task.created_at,
            status="open",
            executions=0,
        )

    def task_detail(
        self, task_id: str
    ) -> tuple[TaskRow, tuple[ExecutionRow, ...]]:
        """一个 task 的**全部** execution，不受 view 的最近 50 条限制。"""
        task = self._tasks.task(task_id)
        items = self._tasks.executions(task_id=task_id)
        return (
            _task_row(task, items),
            tuple(_execution_row(item) for item in items),
        )

    def execution(self, execution_id: str) -> Execution:
        """执行审计：返回**完整 instruction**（含 arguments）。"""
        return self._tasks.execution(execution_id)

    def fork(self, snapshot_id: str, name: str | None = None) -> ForkRow:
        """把历史快照开成 `<state>/forks/<name>` 的 detached worktree。

        fork 前先 checkpoint，因为 worktree 需要 commit 作为树指针。目标
        严格落在 `<state>/forks/` 下；名字只保留安全字符，不做路径拼接。
        """
        from .git_history import GitError, GitHistory  # noqa: PLC0415

        self._kernel.workspace.snapshot(snapshot_id)
        clean = _fork_name(name, snapshot_id)
        self.checkpoint(message=f"fork {snapshot_id[:12]}")
        git = GitHistory(self._state_dir / "repo")
        forks_root = (self._state_dir / "forks").resolve()
        target = (forks_root / clean).resolve()
        if target.parent != forks_root:
            raise ValueError(f"fork 名 {clean!r} 不能逃出 forks 目录。")
        git.fork(snapshot_id, target)
        commit = git.commit_for(snapshot_id)
        if commit is None:
            raise GitError(f"fork 后仍没有快照 {snapshot_id} 的 commit。")
        return ForkRow(
            name=clean,
            snapshot_id=snapshot_id,
            commit=commit,
            path=str(target),
        )

    def read_text(self, snapshot_id: str, path: str) -> str:
        return self._kernel.workspace.read(
            path, snapshot_id=snapshot_id
        ).data.decode("utf-8", errors="replace")

    def diff(self, before: str, after: str) -> tuple[ChangeRow, ...]:
        difference = self._kernel.workspace.diff(before, after)
        return tuple(
            ChangeRow(
                kind=change.kind.value,
                path=change.path,
                before_blob=change.before.blob if change.before is not None else None,
                after_blob=change.after.blob if change.after is not None else None,
            )
            for change in difference.changes
        )

    def view(self, *, fact_limit: int = 20) -> ViewState:
        workspace = self._kernel.workspace
        history = workspace.history()
        snapshots: list[SnapshotRow] = []
        for snapshot in history:
            changes: tuple[ChangeRow, ...] = ()
            if snapshot.parent is not None:
                difference = workspace.diff(snapshot.parent, snapshot.snapshot_id)
                changes = tuple(
                    ChangeRow(
                        kind=change.kind.value,
                        path=change.path,
                        before_blob=(
                            change.before.blob if change.before is not None else None
                        ),
                        after_blob=(
                            change.after.blob if change.after is not None else None
                        ),
                    )
                    for change in difference.changes
                )
            snapshots.append(
                SnapshotRow(
                    ordinal=snapshot.ordinal,
                    snapshot_id=snapshot.snapshot_id,
                    parent=snapshot.parent,
                    paths=snapshot.paths,
                    versions=tuple(
                        (path, version.blob) for path, version in snapshot.versions
                    ),
                    changes=changes,
                )
            )
        pending = tuple(
            PendingRow(
                action_id=action.action_id,
                capability=action.capability,
                target=action.target,
                actor=action.actor,
                state=action.state.value,
                updated_at=action.updated_at,
                note=action.note,
            )
            for action in self._kernel.journal.pending()
        )
        facts = tuple(
            FactRow(
                seq=fact.seq,
                kind=fact.kind.value,
                subject=fact.subject,
                snapshot=fact.snapshot,
                at=fact.at,
                payload=fact.payload,
            )
            for fact in self._kernel.facts.entries()[-fact_limit:]
        )
        recent = self._tasks.executions(limit=50)
        executions = tuple(_execution_row(item) for item in recent)
        tasks = tuple(
            _task_row(
                task,
                self._tasks.executions(task_id=task.task_id),
            )
            for task in self._tasks.tasks()
        )
        return ViewState(
            current=workspace.current.snapshot_id,
            paths=workspace.paths,
            snapshots=tuple(snapshots),
            pending=pending,
            facts=facts,
            tasks=tuple(tasks),
            executions=executions,
            tick=self._ticks.current(),
        )


def _fork_name(name: str | None, snapshot_id: str) -> str:
    # 默认名带随机后缀：同一快照可以重复 fork 做对照，不会撞已有工作区。
    if name is not None and ("/" in name or "\\" in name):
        raise ValueError("fork 名不能含路径分隔符。")
    raw = (
        f"fork-{snapshot_id[:8]}-{secrets.token_hex(3)}"
        if name is None
        else name.strip()
    )
    if not raw:
        raise ValueError("fork 名不能为空。")
    clean = _FORK_UNSAFE.sub("-", raw).strip("-._")[:48]
    if not clean:
        raise ValueError("fork 名去掉非法字符后为空。")
    if clean.upper() in _FORK_RESERVED:
        clean = f"fork-{clean}"
    return clean


def _load_grants(path: Path) -> tuple[Grant, ...]:
    """逐行读取授权文件。**任何一行不合法，整份拒绝。**"""
    if not path.exists():
        return ()
    grants: list[Grant] = []
    with path.open("r", encoding="utf-8") as handle:
        for lineno, raw in enumerate(handle, 1):
            line = raw.strip()
            if not line:
                continue
            try:
                data = json.loads(line)
            except json.JSONDecodeError as exc:
                raise GrantFileError(
                    f"{path}:{lineno} 不是合法 JSON：{exc}"
                ) from exc
            if not isinstance(data, dict):
                raise GrantFileError(f"{path}:{lineno} 不是 JSON 对象。")
            try:
                grants.append(Grant.from_json(data))
            except (GrantError, KeyError, TypeError, ValueError) as exc:
                raise GrantFileError(
                    f"{path}:{lineno} grant 不合法：{exc}"
                ) from exc
    return tuple(grants)