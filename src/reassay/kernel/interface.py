"""L6 接入契约：**一条指令文本进，一条执行记录出。**

01 §6.6 把交互留给"两种形式"，但没有留下第二套语义。这里的边界只有两件事：

```text
前端（web GUI / 任何东西）
  │ 1. 把人的动作编译成指令文本            ← 前端唯一的输出
  │ 2. 读 ViewState（当前、历史、待办、事实） ← 前端唯一的输入
  ▼
Kernel / Timeline / ActionJournal / FactLog
```

**前端不持有权威状态**（01 §7："让界面参与状态管理"是明确不做）。它可以把
`ViewState` 缓存一帧，但任何判断都回到这里重新读。

## 这个文件只做"装配"

| 这里有什么 | 这里**没有**什么 |
|---|---|
| `Instruction`：审计记录的线上形状 | 行的形状与 `to_json`（在 `rows.py`） |
| `Gateway.accept()`：文本 → 五步 → `Result` | 路由、HTTP、socket（在 `server.py`） |
| `Gateway` 的其余方法：心跳、视图、fork、checkpoint | 授权判定（在 `grants.py` / `session.py`） |

`Instruction` 是 `Request` 的线上形态：字段一一对应，`trace` 用 W3C
`traceparent` 字符串。**解析严格**——未知字段整体失败，不猜、不忽略。
"""

from __future__ import annotations

import json
import re
import secrets
import time
from collections.abc import Sequence
from dataclasses import dataclass, replace
from pathlib import Path
from typing import TYPE_CHECKING, Callable, Mapping

from .command import parse_command
from .commands import CommandLog
from .grants import Grant, GrantError, GrantFileError, GrantLog
from .search import Hit, SearchIndex, open_index

if TYPE_CHECKING:
    from .approvals import Approval
    from .fork import ForkTree
    from .persist import SnapshotLog
    from .rollback import RollbackReport, RollbackStep
    from .secrets import SecretScope
from .rows import (
    ChangeRow,
    ExecutionRow,
    FactRow,
    ForkRow,
    GrantRow,
    PendingRow,
    SnapshotRow,
    TaskRow,
    ViewState,
    change_rows,
    execution_row,
    task_row,
)
from .pulse import Signal
from .session import (
    Kernel,
    Pin,
    Request,
    Result,
    ResultStatus,
    Source,
    check_content_refs,
    command_arguments,
)
from .state import StateError
from .tasks import Execution, ExecutionStatus, Task, TaskLog
from .tick import Tick, TickLog
from .timeline import StatePaths
from .trace import InvalidTraceContext, TraceContext

__all__ = [
    "INSTRUCTION_CONTRACT",
    "InstructionError",
    "GrantFileError",
    "Instruction",
    "Gateway",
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
            command=self.command,
        )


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
        grants: GrantLog | None = None,
        index: SearchIndex | None = None,
    ) -> None:
        self._kernel = kernel
        self._state_dir = state_dir
        self._clock = clock
        self._tasks = tasks
        self._ticks = (
            ticks if ticks is not None else TickLog(state_dir / "ticks.jsonl")
        )
        # **WAL 的写入口**：checkpoint 时把当前快照记成"重放起点"。
        # 不记的话，重启要从链头重放整段历史。
        self._snapshot_log: "SnapshotLog | None" = None
        # **授权的写入口**。没有它就只能读——`grants.jsonl` 从"人手工改的文件"
        # 变成"通过 API 追加的记录"，撤销也不再靠删行。
        self._grant_log = (
            grants
            if grants is not None
            else GrantLog(state_dir / "grants.jsonl")
        )
        # **检索索引**：派生缓存，删了可以重建（`search.py` 头注释）。
        # 给 `None` 就不索引（测试与只读宿主）。
        self._index = index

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

        `grants.jsonl` 是授权数据，不是前端状态：由人/策略引擎写，前端只读。
        文件不存在等于没有授权——默认拒绝，不自动发 grant（01 §6.3 未定）。
        """
        from .persist import open_kernel  # noqa: PLC0415

        layout = StatePaths(state_dir)
        secrets = _load_secrets(layout.root / "secrets.json")
        kernel, snapshot_log = open_kernel(
            paths=paths,
            objects_dir=layout.objects,
            snapshots_path=layout.snapshots,
            facts_path=layout.facts,
            actions_path=layout.actions,
            forward_path=layout.forward,
            reverse_path=layout.reverse,
            approvals_path=layout.approvals,
            # **快照只在检查点写，重启靠重放**（用户 2026-11-03："snapshot 功能
            # 保留，但不是每一步必须储存"）。逐写快照每写一次就往 `snapshots.jsonl`
            # 追加一整张"路径 → blob"表；有了 `replay`，这份体积可以省下来。
            snapshot_every_write=False,
            replay=True,
            clock=clock,
            secrets=secrets,
        )
        source = (
            Path(grants_path)
            if grants_path is not None
            else layout.root / "grants.jsonl"
        )
        grant_log = GrantLog(
            source, layout.root / "revocations.jsonl"
        )
        for grant in grant_log.load():
            kernel.issue_grant(grant)
        for revocation in grant_log.revocations():
            kernel.revoke_grant(
                str(revocation["grant_id"]), at=float(str(revocation["at"]))
            )
        gateway = cls(
            kernel,
            state_dir=layout.root,
            clock=clock if clock is not None else time.time,
            tasks=TaskLog(layout.tasks),
            ticks=TickLog(layout.root / "ticks.jsonl"),
            grants=grant_log,
            index=open_index(layout.root),
        )
        gateway._snapshot_log = snapshot_log
        return gateway

    @property
    def state_dir(self) -> Path:
        return self._state_dir

    @property
    def kernel(self) -> Kernel:
        return self._kernel

    @property
    def commands(self) -> CommandLog:
        """**两张表**（forward / reverse）：内核在执行时记下的那一对。"""
        return self._kernel.commands

    # ------------------------------------------------------------- 检索

    @property
    def index(self) -> SearchIndex | None:
        return self._index

    def search(
        self,
        text: str,
        *,
        limit: int = 20,
        tick_from: int | None = None,
        tick_to: int | None = None,
    ) -> tuple[Hit, ...]:
        """**查所有曾经存在过的内容**，按拍升序回坐标（U-3）。"""
        if self._index is None:
            raise ValueError("这个状态目录没有接检索索引。")
        return self._index.query(
            text, limit=limit, tick_from=tick_from, tick_to=tick_to
        )

    def rebuild_index(self) -> int:
        """**重建检索索引**：遍历全部快照，把看得见的每一版挂上去。

        返回写进去的坐标数。索引是缓存，所以这操作只影响"能不能搜到"，
        不碰任何历史。删掉 `<state>/index/search.db` 之后跑它一次即可复原。
        """
        if self._index is None:
            raise ValueError("这个状态目录没有接检索索引。")
        workspace = self._kernel.workspace
        written = 0
        # **只索引"这一拍变了什么"**，与实时写入同一口径：一次写一条坐标。
        # 遍历每个快照的全部可见文件会让同一份内容的坐标随拍数膨胀
        # （a.md 在第 1、2、3 拍都可见 = 三行），而 U-3 要的是"它出现在哪一刻"。
        for snapshot in workspace.history():
            parent = snapshot.parent
            if parent is None:
                pairs = list(snapshot.visible_versions())
            else:
                pairs = [
                    (change.path, change.after)
                    for change in workspace.diff(parent, snapshot.snapshot_id).changes
                    if change.after is not None and not change.after.deleted
                ]
            for path, version in pairs:
                if version is None:
                    continue
                body = workspace.read(
                    path, snapshot_id=snapshot.snapshot_id
                ).data
                self._index.index(
                    digest=version.blob,
                    body=body,
                    path=path,
                    tick=snapshot.ordinal,
                    snapshot=snapshot.snapshot_id,
                )
                written += 1
        return written

    def _index_write(
        self, instruction: Instruction, before: str, after: str
    ) -> None:
        """把这次改动新落的内容挂到索引上。**索引失败不影响写成功。**

        索引是派生物：它坏了，检索不准，但世界是对的。所以这里吞异常——
        让"检索坏了"变成"搜不到"，而不是"写不进去"。
        """
        if self._index is None:
            return
        try:
            changes = self._kernel.workspace.diff(before, after).changes
            # **坐标统一用快照序号**：它单调、可比较，与拍号全局化无关；
            # 重建时也只能拿到它（历史里没有每一条写对应的拍号）。
            tick = self._kernel.workspace.snapshot(after).ordinal
            for change in changes:
                version = change.after
                if version is None or version.deleted:
                    continue
                text = self._kernel.workspace.read(
                    change.path, snapshot_id=after
                ).data
                self._index.index(
                    digest=version.blob,
                    body=text,
                    path=change.path,
                    tick=tick,
                    snapshot=after,
                )
        except Exception:  # noqa: BLE001 - 索引是缓存，不配让写失败
            return

    # ------------------------------------------------------------- 审批

    @property
    def approvals(self) -> tuple["Approval", ...] | None:
        """**审批表的全部行**。没有接队列时是 `None`。"""
        queue = self._kernel.approvals
        return None if queue is None else queue.rows()

    def approval(self, approval_id: str) -> "Approval":
        queue = self._kernel.approvals
        if queue is None:
            raise ValueError("这个状态目录没有接审批队列。")
        return queue.get(approval_id)

    def decide_approval(
        self,
        approval_id: str,
        *,
        decision: str,
        by: str,
        comment: str = "",
    ) -> "Approval":
        """对一张请求做决定。**校验失败不落盘**（在 `ApprovalLog.decide` 里）。"""
        queue = self._kernel.approvals
        if queue is None:
            raise ValueError("这个状态目录没有接审批队列。")
        return queue.decide(
            approval_id,
            decision=decision,
            by=by,
            now=self._clock(),
            comment=comment,
        )

    def resume_approval(self, approval_id: str) -> Result:
        """**把批准过的那条指令原样再交一次。**

        - 指令原文来自审批记录，**不是调用方给的**（否则"批 A 跑 B"就有缝）；
        - 以**申请人**的身份执行（`subject` 取自审批记录）；
        - 执行仍然走 `Kernel.submit`，只是带一张通行证；授权表不参与，
          `AUTHORIZATION` 事实里记的是 `approval_id`；
        - 成功才算消费；失败留在 `approved`，可以再试。
        """
        queue = self._kernel.approvals
        if queue is None:
            raise ValueError("这个状态目录没有接审批队列。")
        approval = queue.get(approval_id)
        state = approval.state_at(self._clock())
        if state.value != "approved":
            raise ValueError(f"审批 {approval_id!r} 不是可执行状态（{state.value}）。")
        from .command import parse_command  # noqa: PLC0415

        command = parse_command(approval.command)
        target, arguments = command_arguments(command)
        check_content_refs(command)
        pin = self._pin()
        base = pin.snapshot if pin is not None else self._kernel.snapshot.snapshot_id
        instruction = Instruction(
            source=(
                Source.MODEL
                if approval.subject.startswith("model:")
                else Source.HUMAN
            ),
            subject=approval.subject,
            capability=command.name,
            target=target,
            arguments=arguments,
            snapshot=base,
            expected_blob=self._blob_in(base, target),
            idempotency_key=command.value("idem"),
            trace=command.value("trace"),
            command=approval.command,
            tick=pin.tick if pin is not None else None,
        )
        return self._submit(instruction, pin=pin, permit=approval)

    # ------------------------------------------------------------- 授权

    def grants(self) -> tuple["GrantRow", ...]:
        """**授权表**：已发的每一条 + 它现在还作不作数。

        读的是台账（内存），不是文件：`grants.jsonl` 是输入，文件被手改过也
        不会让这一层说谎——重启后才会按文件重建。
        """
        now = self._clock()
        return tuple(
            GrantRow.of(
                grant,
                revoked_at=self._kernel.grant_revoked_at(grant.grant_id),
                now=now,
            )
            for grant in self._kernel.grant_rows(now=now)
        )

    def issue_grant(
        self,
        *,
        subject: str,
        capability: str,
        paths: Sequence[str],
        issued_by: str,
        expires_in: float = 24 * 3600.0,
        max_cost: int = 0,
        snapshot: str | None = None,
    ) -> "Grant":
        """发一条授权。**先写文件，再进台账，最后留一条事实。**

        顺序不是随意的：文件是重启后的唯一来源，先落它，再让内存认；
        两者之间崩掉，最坏是"文件里有、内存没有"（重启即恢复），
        反过来则是"内存允许、重启后消失"，那是**权限凭空出现**。
        """
        if expires_in <= 0:
            raise ValueError("expires_in 必须是正数（秒）。")
        capability_obj = self._kernel.registry.get(capability)
        if not capability_obj.mutates:
            raise ValueError(
                f"能力 {capability!r} 是只读的；只读调用不需要授权。"
            )
        now = self._clock()
        grant = Grant(
            grant_id="g-" + secrets.token_hex(8),
            subject=subject,
            capability=capability,
            version=capability_obj.version,
            paths=tuple(paths),
            issued_by=issued_by,
            issued_at=now,
            expires_at=now + expires_in,
            max_cost=max_cost,
            snapshot=snapshot,
        )
        self._grant_log.append(grant)
        self._kernel.issue_grant(grant)
        self._kernel.note_authorization(
            grant_id=grant.grant_id,
            subject=grant.subject,
            capability=grant.capability,
            paths=grant.paths,
            action="issue",
            actor=issued_by,
            now=now,
        )
        return grant

    def revoke_grant(self, grant_id: str, *, by: str) -> "Grant":
        """撤一条授权。**不删行，追加一条撤销事件，并留一条事实。**"""
        grant = self._kernel.ledger_get(grant_id)
        now = self._clock()
        self._grant_log.revoke(grant_id, at=now, by=by)
        self._kernel.revoke_grant(grant_id, at=now)
        self._kernel.note_authorization(
            grant_id=grant_id,
            subject=grant.subject,
            capability=grant.capability,
            paths=grant.paths,
            action="revoke",
            actor=by,
            now=now,
        )
        return grant

    def rollback_plan(self, *, up_to: str | None = None) -> tuple["RollbackStep", ...]:
        """**只读**：逆序排好的回滚计划（每条都是可直接提交的指令文本）。"""
        from .rollback import RollbackEngine  # noqa: PLC0415 — 避免与 rollback 循环

        return RollbackEngine(self).plan(up_to=up_to)

    def rollback(
        self,
        *,
        up_to: str | None = None,
        dry_run: bool = False,
        user_id: str | None = None,
    ) -> "RollbackReport":
        """**回滚**：逆序把 reverse 表里的指令重新提交（同一条授权路径）。

        用户 2026-11-03 的两张表是这里唯一的依据；`up_to` 是"撤到这一条（含）为止"。
        """
        from .rollback import DEFAULT_ROLLBACK_SUBJECT, RollbackEngine  # noqa: PLC0415

        return RollbackEngine(self).run(
            up_to=up_to,
            dry_run=dry_run,
            user_id=user_id if user_id is not None else DEFAULT_ROLLBACK_SUBJECT,
        )

    def submit(self, instruction: Instruction) -> Result:
        """**按一条已装配的 `Instruction` 执行**，并留下一条 execution 记录。

        这是内部入口（测试、重放用）。`snapshot` / `expected_blob` 必须已经装配好；
        外部只走 `accept()`——它收的是一段指令文本。
        """
        return self._submit(instruction)

    # ------------------------------------------------------------- 心跳

    def pulse(self) -> Signal:
        """**中央处理**：一个入口收"有转变"的信号（用户 2026-11-01 续）。

        > **"只要中央的处理去发监听信号检测到转变，不论是指针还是读写锁变化。"**

        拿到它之后：`raise_()` = 第一个 +1，`settle()` = 第二个 +1。
        这不是第二套 tick 语义——`raise_/settle` 就是 `liftoff/land`。

        **去重与空拍都不在这里判断**：两者都需要"外部事件变没变 / 有没有活"
        的知识，而内核看不到工作区外面。调用方通过 `observation=` 把它知道的
        交进来；不给就**不去重、不判空**（宁可多跳一拍，也不吞真变更）。
        """
        return Signal(
            ticks=self._ticks,
            snapshot=lambda: self._kernel.snapshot.snapshot_id,
            clock=self._clock,
        )
    def liftoff(self, *, trigger: str | None = None) -> Tick:
        """**起跳**：拍号 +1，把当前快照定成这一拍的基线。

        `trigger` 记的是**是什么外部变更开了这一拍**（监听器检测到写锁→开锁时
        传 `"docs/a.md:write→open"` 这类字符串）。它只留痕，不参与判定。
        """
        return self._ticks.liftoff(
            snapshot=self._kernel.snapshot.snapshot_id,
            now=self._clock(),
            trigger=trigger,
        )

    def land(self, *, read_seq: int | None = None) -> Tick:
        """**落地**：收这一拍的结果（第二个 +1），读点从这里才前进。"""
        return self._ticks.land(read_seq=read_seq, now=self._clock())

    def current_tick(self) -> Tick | None:
        """最近一跳（含未落地的半拍）。**"每次都看起跳"就是看它。**"""
        return self._ticks.current()

    def beat_seq(self) -> int:
        """**当前拍序**：监听器的指针就是它（单调序号，见 `TickLog.beat_seq`）。"""
        return self._ticks.beat_seq()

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
        # **正文引用的语法**在碰快照之前查完（06 §4）：序号缺号、段数超限这类毛病
        # 是"指令写得不对"，在 HTTP 层就该是 400，不该落到内核里留一条拒绝记录。
        check_content_refs(command)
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

    def _submit(
        self,
        instruction: Instruction,
        *,
        pin: Pin | None = None,
        permit: "Approval | None" = None,
    ) -> Result:
        execution_id = f"exec_{secrets.token_hex(8)}"
        task_id = instruction.task_id
        if task_id is not None:
            self._tasks.task(task_id)
        started = self._clock()
        before = self._kernel.snapshot.snapshot_id
        try:
            result = self._kernel.submit(
                instruction.to_request(pin=pin), permit=permit
            )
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
        if result.status is ResultStatus.OK and result.snapshot != before:
            self._index_write(instruction, before, result.snapshot)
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
            replay=None if result.replay is None else result.replay.to_json(),
        )
        return replace(result, execution_id=execution_id)

    # ------------------------------------------------------------- 检查点与 fork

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
        # **检查点也是重放起点**：把 WAL 里还没有的快照按链序补进去，
        # 下次打开从最近那一条重放，而不是从链头。快照是缓存，多几条只省时间，
        # 不改变语义。**必须整段补**：只补当前快照会让 parent 指向上一条
        # 没落盘的快照，链验不过。
        if self._snapshot_log is not None:
            persisted = {
                snapshot.snapshot_id for snapshot in self._snapshot_log.load()
            }
            for snapshot in self._kernel.workspace.history():
                if snapshot.snapshot_id in persisted:
                    continue
                self._snapshot_log.append(snapshot)
        return git.commit_for(self._kernel.snapshot.snapshot_id)

    def export(self, snapshot_id: str, name: str | None = None) -> ForkRow:
        """把历史快照**铺成文件**：`<state>/exports/<name>` 的 detached worktree。

        ## 这不是 fork

        用户 2026-11-04：**"现有那个其实是'导出'。"**

        铺出来的是**一份文件副本**：它不能继续执行、没有自己的链、没有拍。
        真正的 fork 是 `/v1/backtests` 那条（manifest 引用、能重跑，H7）。
        两个概念共用一个词会一直要解释，所以这里改成 `export`。

        导出前先 checkpoint，因为 worktree 需要 commit 作为树指针。目标
        严格落在 `<state>/exports/` 下；名字只保留安全字符，不做路径拼接。
        """
        from .git_history import GitError, GitHistory  # noqa: PLC0415

        self._kernel.workspace.snapshot(snapshot_id)
        clean = _fork_name(name, snapshot_id)
        self.checkpoint(message=f"export {snapshot_id[:12]}")
        git = GitHistory(self._state_dir / "repo")
        exports_root = (self._state_dir / "exports").resolve()
        target = (exports_root / clean).resolve()
        if target.parent != exports_root:
            raise ValueError(f"导出名 {clean!r} 不能逃出 exports 目录。")
        git.fork(snapshot_id, target)
        commit = git.commit_for(snapshot_id)
        if commit is None:
            raise GitError(f"导出后仍没有快照 {snapshot_id} 的 commit。")
        return ForkRow(
            name=clean,
            snapshot_id=snapshot_id,
            commit=commit,
            path=str(target),
        )

    def open_fork_node(
        self, snapshot_id: str, name: str | None = None
    ) -> "ForkTree":
        """**从这一拍 fork 一条新线**：能继续执行的那个 `fork`（H7）。

        ## 与 `export` / `/v1/backtests` 的分工

        | | 做什么 | 能不能继续跑 |
        |---|---|---|
        | `export` | 把文件铺出来 | **不能**（只是副本） |
        | `open_fork_node`（这里） | 建一棵 manifest fork：自己的链、自己的拍 | **能**，而且是 `fork` 权威 |
        | `/v1/backtests` | 同上，再**重跑一段、diff、归因** | 能 |

        前端上的"回滚"用的是这一条：**从这里长一条新线，旧历史一个字节不动**。
        它不跑任何指令，所以不是在"改写历史"，只是多一棵树。

        ## 为什么分两步报告

        名字先校验（`check_fork_name`），磁盘确认写完 manifest 之后才返回——
        所以返回成功就等于树在。反过来"先报成功、再失败"会留下一个用户以为
        存在、其实没有的线。

        ## 父线**不打开**，只读它的 `objects/`

        这里不重开父网关：父线的 `objects/` 是只增不改的内容库（§10.4），
        新树通过 `StackedObjectStore` 只读引用它。新树自己有一个目录：
        `manifest.json` + 链头那一行（分叉点）+ 空的 `objects/`——
        因为它**能继续跑**，而不是"只写 manifest 的半个目录"。
        """
        from .fork import ForkError, StackedObjectStore, open_fork_tree  # noqa: PLC0415
        from .persist import (  # noqa: PLC0415
            LooseObjectStore,
            SnapshotLog,
            SnapshotLogError,
        )

        base = self._kernel.workspace.snapshot(snapshot_id)
        tree = open_fork_tree(
            parent_state=self._state_dir,
            base_snapshot=base,
            paths=self._kernel.workspace.paths,
            created_at=self._clock(),
            name=name,
        )
        try:
            # **形状校验**：父线的每个对象在这棵树里都取得到。取不到说明父线
            # 的对象库不完整——那时报出来，而不是交一棵读不出来的线。
            store = StackedObjectStore(
                own=LooseObjectStore(tree.root / "objects"),
                parent=LooseObjectStore(self._state_dir / "objects"),
            )
            missing = [
                version.blob
                for _, version in base.versions
                if not store.has(version.blob)
            ]
            # **分叉点先写进新线自己的链**：fork 目录因此自解释——只看这一份
            # 也知道它从哪来。走 `anchor`（fork 链头不是 ordinal 0），与
            # `backtest.open_fork` 同一个落点，只是这里不继续跑。
            log = SnapshotLog(tree.root / "snapshots.jsonl")
            log.anchor(base)
            (tree.root / "objects").mkdir(parents=True, exist_ok=True)
        except (SnapshotLogError, OSError, ValueError) as exc:
            raise ForkError(
                f"fork {tree.manifest.fork_id} 的内容不完整：{exc}"
            ) from exc
        if missing:
            raise ForkError(
                f"父线对象库里缺 {len(missing)} 个对象（例如 {missing[0]}）；"
                f"fork {tree.manifest.fork_id} 的内容不完整。"
            )
        return tree

    # ------------------------------------------------------------- 读

    def create_task(self, name: str) -> TaskRow:
        return task_row(self._tasks.create(name, now=self._clock()), ())

    def task_detail(
        self, task_id: str
    ) -> tuple[TaskRow, tuple[ExecutionRow, ...]]:
        """一个 task 的**全部** execution，不受 view 的最近 50 条限制。"""
        task = self._tasks.task(task_id)
        items = self._tasks.executions(task_id=task_id)
        return (
            task_row(task, items),
            tuple(execution_row(item) for item in items),
        )

    def execution(self, execution_id: str) -> Execution:
        """执行审计：返回**完整 instruction**（含 arguments）。"""
        return self._tasks.execution(execution_id)

    def read_text(self, snapshot_id: str, path: str) -> str:
        """读快照内文件。**走机密带**（H5），与 `read` 指令同一范围。"""
        from .secrets import SecretHit  # noqa: PLC0415

        self._kernel.secrets.check(path)
        return self._kernel.workspace.read(
            path, snapshot_id=snapshot_id
        ).data.decode("utf-8", errors="replace")

    def diff(self, before: str, after: str) -> tuple[ChangeRow, ...]:
        return change_rows(self._kernel.workspace.diff(before, after).changes)

    def view(self, *, fact_limit: int = 20) -> ViewState:
        workspace = self._kernel.workspace
        snapshots: list[SnapshotRow] = []
        for snapshot in workspace.history():
            snapshots.append(
                SnapshotRow(
                    ordinal=snapshot.ordinal,
                    snapshot_id=snapshot.snapshot_id,
                    parent=snapshot.parent,
                    paths=snapshot.paths,
                    # **看不见的不上线**：墓碑只活在快照身份与审计里。前端拿到完整
                    # 版本表会把删掉的文件当现存文件列出来（Brief 的文件列表就踩过）。
                    versions=tuple(
                        (path, version.blob)
                        for path, version in snapshot.visible_versions()
                    ),
                    changes=(
                        ()
                        if snapshot.parent is None
                        else change_rows(
                            workspace.diff(snapshot.parent, snapshot.snapshot_id).changes
                        )
                    ),
                    at=snapshot.at,
                )
            )
        return ViewState(
            current=workspace.current.snapshot_id,
            paths=workspace.paths,
            snapshots=tuple(snapshots),
            pending=tuple(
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
            ),
            facts=tuple(
                FactRow(
                    seq=fact.seq,
                    kind=fact.kind.value,
                    subject=fact.subject,
                    snapshot=fact.snapshot,
                    at=fact.at,
                    payload=fact.payload,
                )
                for fact in self._kernel.facts.entries()[-fact_limit:]
            ),
            tasks=tuple(
                task_row(task, self._tasks.executions(task_id=task.task_id))
                for task in self._tasks.tasks()
            ),
            executions=tuple(
                execution_row(item) for item in self._tasks.executions(limit=50)
            ),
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


def _load_secrets(path: Path) -> SecretScope:
    """读 `<state>/secrets.json`：`{"paths": ["keys", ".env"]}`。没有文件 = 空范围。"""
    from .secrets import SecretScope as _SecretScope  # noqa: PLC0415

    if not path.exists():
        return _SecretScope.empty()
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
    except json.JSONDecodeError as exc:
        raise GrantFileError(f"{path} 不是合法 JSON：{exc}") from exc
    if not isinstance(data, dict):
        raise GrantFileError(f"{path} 必须是 JSON 对象。")
    raw = data.get("paths", [])
    if not isinstance(raw, list):
        raise GrantFileError(f"{path} 的 paths 必须是数组。")
    try:
        return _SecretScope.from_paths(tuple(str(item) for item in raw))
    except ValueError as exc:
        raise GrantFileError(f"{path} 机密规则不合法：{exc}") from exc
