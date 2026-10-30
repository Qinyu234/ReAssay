"""内核会话：**一条请求如何经过授权、执行、记账。**

```text
Request
  │ 1. 解析能力、检查路径与静态范围
  │ 2. 读：钉住快照；写：必须给出基线与预期内容
  │ 3. 写：查 grant（没有就拒绝，不推断）
  │ 4. 计费调用：先报价、再预留（没有报价不提交）
  │ 5. begin(pending) → 执行 → succeed/fail
  │ 6. 记事实：观察 / 执行 / 失败；**不记"成功"**
  ▼
Result
```

`verify` 是**另一个入口**：它只接受独立证据，产出核验事实，
不改变动作状态（H3）。语义核验仍未实现。

这一层不碰磁盘、不启动进程、不调用模型；处理器由调用方注册。
"""

from __future__ import annotations

import json
import time
from dataclasses import dataclass
from enum import Enum
from typing import TYPE_CHECKING, Callable

from .actions import (
    Action,
    ActionJournal,
    ActionState,
    DuplicateAction,
)
from .budget import (
    BudgetExceeded,
    BudgetLedger,
    Quote,
    QuoteViolated,
    Reservation,
    UnpricedCall,
    UnknownReservation,
)
from .evidence import ArtifactVerifier, Evidence, Verification, Verifier
from .facts import FactKind, FactLog
from .grants import (
    Capability,
    CapabilityRegistry,
    Denial,
    Denied,
    Grant,
    GrantLedger,
    InvalidGrant,
    UnknownCapability,
)
from .state import (
    OutOfScope,
    StaleSnapshot,
    StateSnapshot,
    Superseded,
    UnknownPath,
    VersionedWorkspace,
)
from . import editing, tools
from .trace import TraceContext

__all__ = [
    "Source",
    "Pin",
    "Request",
    "ResultStatus",
    "Refusal",
    "FeedbackKind",
    "ConflictFeedback",
    "Result",
    "HandlerResult",
    "HandlerContext",
    "Handler",
    "Kernel",
    "ActionPending",
    "SnapshotPersistFailed",
    "UnknownCommand",
    "command_arguments",
    "tool_entry",
]


class Source(str, Enum):
    """请求来源。**只记录，不用于判定。**"""

    HUMAN = "human"
    MODEL = "model"
    TOOL = "tool"
    ENVIRONMENT = "environment"


class ResultStatus(str, Enum):
    OK = "ok"
    DENIED = "denied"
    FAILED = "failed"


class Refusal(str, Enum):
    """请求在动作发生前被拒绝的原因。"""

    NONE = "none"
    INVALID_REQUEST = "invalid_request"
    MISSING_SNAPSHOT = "missing_snapshot"
    STALE_SNAPSHOT = "stale_snapshot"
    SUPERSEDED = "superseded"
    CONFLICT = "conflict"
    OUT_OF_SCOPE = "out_of_scope"
    UNAUTHORIZED = "unauthorized"
    UNPRICED = "unpriced"
    BUDGET_EXCEEDED = "budget_exceeded"
    DUPLICATE_ACTION = "duplicate_action"


class FeedbackKind(str, Enum):
    """竞争反馈的种类。**默认回到发起方；不默认升级给人类。**"""

    STALE_SNAPSHOT = "stale_snapshot"
    SUPERSEDED = "superseded"
    CONFLICT = "conflict"


@dataclass(frozen=True, slots=True)
class ConflictFeedback:
    """一次竞争/冲突的可判定反馈。

    2026-10-29 用户补充：race 的默认接收者是**反馈**，不是人类；模型可以
    受理并重试。因此这里带齐重试所需的观察：期望值、实际值、基线快照和
    当前快照。它不写"人类待办"，也不按来源分叉（X-7）。
    """

    kind: FeedbackKind
    path: str
    base_snapshot: str
    current_snapshot: str
    expected_blob: str | None = None
    actual_blob: str | None = None
    retryable: bool = True
    detail: str = ""

    def to_json(self) -> dict[str, object]:
        return {
            "kind": self.kind.value,
            "path": self.path,
            "base_snapshot": self.base_snapshot,
            "current_snapshot": self.current_snapshot,
            "expected_blob": self.expected_blob,
            "actual_blob": self.actual_blob,
            "retryable": self.retryable,
            "detail": self.detail,
        }


class ActionPending(Exception):
    """动作还没收敛，不能核验。"""


class UnknownCommand(KeyError):
    """指令文本的前缀不在注册表里。**连参数都不解释**，不是授权问题。"""


class SnapshotPersistFailed(Exception):
    """状态已经在内存里前进，但没能写进**持久快照日志**（WAL）。

    **这不是"动作失败"**：内容确实变了，只是变在了进程内存里。此时既不能
    报告成功（重启后会消失），也不能静默重试（会再次改世界）。台账先把该
    动作记为 failed，然后把异常抛给调用方——由它决定停机、重建还是人工处理。

    注意：这里只要求快照进入 **WAL**（`SnapshotLog`），**不要求 git commit**。
    git commit 是全量快照链，按 checkpoint 批量写，不能每次心跳都提交。
    """


@dataclass(frozen=True, slots=True)
class Pin:
    """**一拍起跳时定下的基线。** 拍内所有动作都用它，不改。

    `snapshot` 是起跳时的当前快照；`read_seq` 是起跳时的读点（落地才前进）。
    """

    tick: int
    snapshot: str
    read_seq: int = 0


@dataclass(frozen=True, slots=True)
class Request:
    """统一请求信封。**来源只记录，不改变路径。**"""

    source: Source
    subject: str
    capability: str
    target: str = ""
    arguments: tuple[tuple[str, str], ...] = ()
    version: int | None = None
    trace: TraceContext | None = None
    snapshot: str | None = None
    expected_blob: str | None = None
    quote: Quote | None = None
    idempotency_key: str | None = None
    pin: Pin | None = None

    def __post_init__(self) -> None:
        if not self.subject.strip():
            raise ValueError("请求必须有主体。")
        if not self.capability.strip():
            raise ValueError("请求必须有能力的名字。")
        keys = [key for key, _ in self.arguments]
        if len(keys) != len(set(keys)):
            raise ValueError("请求参数不能有重复键。")

    def argument(self, name: str, default: str = "") -> str:
        for key, value in self.arguments:
            if key == name:
                return value
        return default


@dataclass(frozen=True, slots=True)
class HandlerResult:
    """处理器返回的东西。**`detail` 是执行方报告，不是核验结论。**"""

    detail: str
    data: bytes | None = None
    artifact: str | None = None
    cost: int = 0


Handler = Callable[["HandlerContext"], HandlerResult]


@dataclass(frozen=True, slots=True)
class HandlerContext:
    """处理器能看见的东西。**它拿不到 grant，也改不了账。**"""

    workspace: VersionedWorkspace
    request: Request
    capability: Capability
    base_snapshot: str
    trace: TraceContext

    def argument(self, name: str, default: str = "") -> str:
        return self.request.argument(name, default)


@dataclass(frozen=True, slots=True)
class Result:
    """一次提交的结果。**denied 表示动作没有发生。**"""

    status: ResultStatus
    trace: TraceContext
    snapshot: str
    action_id: str = ""
    execution_id: str = ""
    grant_id: str | None = None
    data: bytes | None = None
    artifact: str | None = None
    detail: str = ""
    refusal: Refusal = Refusal.NONE
    feedback: ConflictFeedback | None = None
    reason: str | None = None
    """机器可读的失败原因（目前是 `edit` 的 `edit_no_match` / `line_reversed` 等）。"""


def _payload(**fields: object) -> str:
    return json.dumps(
        fields, sort_keys=True, ensure_ascii=False, separators=(",", ":")
    )


if TYPE_CHECKING:
    from .command import Command


def command_arguments(command: "Command") -> tuple[str, tuple[tuple[str, str], ...]]:
    """把一条指令文本映射成 `(target, arguments)`。

    **查的是 `tools.DEFAULT`**——"有哪些前缀、参数怎么读"只有那一张表。
    **未知前缀在这里就拒绝**：表里没有的命令，连参数都不解释。
    参数个数不对是 `ValueError`（请求不合法），不是拒绝。

    元数据（`@replace_all` / `@mode`）一起交给表里那一行的解析器——它们是
    **同一条指令的一部分**，不是授权输入。
    """
    try:
        entry = tools.DEFAULT.get(command.name)
    except KeyError:
        raise UnknownCommand(command.name) from None
    try:
        return entry.translate(command.args, dict(command.meta))
    except TypeError:
        # 解析器不认元数据（read / write / insert）：元数据只从末尾剥掉，不参与翻译。
        return entry.translate(command.args)


def tool_entry(command: "Command") -> "tools.Tool":
    """这条指令在注册表里对应的工具。**调用方负责先确认它在表里。**"""
    return tools.DEFAULT.get(command.name)


class Kernel:
    """内存内核。**默认拒绝；所有动作都留下事实。**"""

    def __init__(
        self,
        workspace: VersionedWorkspace,
        *,
        budget: BudgetLedger | None = None,
        clock: Callable[[], float] | None = None,
        verifier: Verifier | None = None,
        facts: FactLog | None = None,
        journal: ActionJournal | None = None,
        persist_snapshot: Callable[[StateSnapshot], None] | None = None,
    ) -> None:
        self._workspace = workspace
        self._persist_snapshot = persist_snapshot
        self._budget = budget
        self._clock: Callable[[], float] = clock if clock is not None else time.time
        self._registry = CapabilityRegistry()
        # **能力从这里登记**：`tools` 表说有哪些前缀、改不改世界、有没有观察，
        # 这里只补内核需要的那部分（版本、逆元）。加一个前缀 = 表里加一行。
        for entry in tools.DEFAULT.all():
            self._registry.register(
                Capability(
                    name=entry.capability,
                    version=1,
                    mutates=entry.mutates,
                    observes=entry.observes,
                    inverse=entry.capability if entry.mutates else None,
                )
            )
        self._registry.finalize()
        self._ledger = GrantLedger(self._registry)
        self._journal = journal if journal is not None else ActionJournal()
        self._facts = facts if facts is not None else FactLog()
        self._verifier = (
            verifier
            if verifier is not None
            else ArtifactVerifier(workspace.store)
        )
        self._handlers: dict[tuple[str, int], Handler] = {
            ("read", 1): _handle_read,
            ("write", 1): _handle_write,
            ("edit", 1): _handle_edit,
            ("insert", 1): _handle_insert,
        }

    # ------------------------------------------------------------- 装配

    @property
    def workspace(self) -> VersionedWorkspace:
        return self._workspace

    @property
    def registry(self) -> CapabilityRegistry:
        return self._registry

    @property
    def journal(self) -> ActionJournal:
        return self._journal

    @property
    def facts(self) -> FactLog:
        return self._facts

    @property
    def budget(self) -> BudgetLedger | None:
        return self._budget

    def issue_grant(self, grant: Grant) -> Grant:
        """登记一条已发出的授权。**这里不判断该不该发。**"""
        return self._ledger.issue(grant)

    def register(self, capability: Capability, handler: Handler) -> Capability:
        """登记能力与处理器。**改世界的能力，其逆元必须先登记。**"""
        if capability.inverse is not None:
            try:
                inverse = self._registry.get(capability.inverse)
            except UnknownCapability as exc:
                raise InvalidGrant(
                    f"能力 {capability.name!r} 的逆元 "
                    f"{capability.inverse!r} 必须先登记。"
                ) from exc
            if not inverse.mutates:
                raise InvalidGrant(
                    f"能力 {capability.name!r} 的逆元 "
                    f"{capability.inverse!r} 不是改世界的能力。"
                )
        self._registry.register(capability)
        self._handlers[(capability.name, capability.version)] = handler
        return capability

    # ------------------------------------------------------------- 提交

    def submit(self, request: Request) -> Result:
        """一次提交 = **一拍里的一次动作**。

        带 `request.pin` 时（心跳起跳定过基线），**所有判定都用拍初快照**：
        写仍然对拍初快照做"必须是当前快照"的检查——这就是"**每次都看起跳**"：
        拍内第一条写会前进工作区，第二条写就会因为基线过期被拒（`stale_snapshot`），
        而不是偷偷改看新快照。没有 `pin` 时才退回"取当前快照"。
        """
        now = self._clock()
        trace = request.trace if request.trace is not None else TraceContext.new()
        snapshot = (
            request.pin.snapshot
            if request.pin is not None
            else (
                request.snapshot
                if request.snapshot is not None
                else self._workspace.current.snapshot_id
            )
        )
        try:
            capability = self._registry.get(request.capability, request.version)
        except UnknownCapability as exc:
            return self._deny(
                request,
                trace,
                snapshot,
                Refusal.INVALID_REQUEST,
                str(exc),
            )

        if not request.target:
            return self._deny(
                request,
                trace,
                snapshot,
                Refusal.INVALID_REQUEST,
                "请求必须指定目标路径。",
            )
        if not self._workspace.contains(request.target):
            return self._deny(
                request,
                trace,
                snapshot,
                Refusal.OUT_OF_SCOPE,
                f"{request.target} 不在工作区范围内。",
            )
        if not self._registry.permits(
            capability.name, request.target, version=capability.version
        ):
            return self._deny(
                request,
                trace,
                snapshot,
                Refusal.OUT_OF_SCOPE,
                f"{request.target} 不在能力 {capability.name} 的静态范围内。",
            )

        if capability.observes:
            return self._observe(request, capability, trace, snapshot, now)

        if capability.mutates:
            if request.snapshot is None:
                return self._deny(
                    request,
                    trace,
                    snapshot,
                    Refusal.MISSING_SNAPSHOT,
                    "写操作必须指认它所依据的快照（X-5）。",
                )
            # **每次都看起跳**（01 §6.1）：带 pin 时，基线是拍初快照，而不是
            # 装配时写进 request.snapshot 的值（那可能已经是当前快照）。
            baseline = (
                request.pin.snapshot if request.pin is not None else request.snapshot
            )
            if baseline != self._workspace.current.snapshot_id:
                current_snapshot = self._workspace.current.snapshot_id
                return self._deny(
                    request,
                    trace,
                    snapshot,
                    Refusal.STALE_SNAPSHOT,
                    f"基线 {baseline} 不是当前快照 {current_snapshot}。",
                    feedback=self._feedback_for(
                        kind=FeedbackKind.STALE_SNAPSHOT,
                        request=request,
                        base_snapshot=baseline,
                        current_snapshot=current_snapshot,
                        detail="写基线已过期；重读当前快照后再提交。",
                    ),
                )
            try:
                grant = self._ledger.authorize(
                    subject=request.subject,
                    capability=capability,
                    path=request.target,
                    cost=request.quote.amount if request.quote is not None else 0,
                    now=now,
                    snapshot=request.snapshot,
                )
            except Denied as exc:
                return self._deny(
                    request,
                    trace,
                    snapshot,
                    Refusal.UNAUTHORIZED,
                    str(exc),
                    denial=exc.denial,
                )
        else:
            grant = None

        reservation: Reservation | None = None
        if capability.priced or request.quote is not None:
            if self._budget is None:
                return self._deny(
                    request,
                    trace,
                    snapshot,
                    Refusal.UNPRICED,
                    "没有配置预算；计费调用不能提交。",
                )
            try:
                reservation = self._budget.reserve(request.quote, now=now)
            except UnpricedCall as exc:
                return self._deny(
                    request, trace, snapshot, Refusal.UNPRICED, str(exc)
                )
            except BudgetExceeded as exc:
                return self._deny(
                    request,
                    trace,
                    snapshot,
                    Refusal.BUDGET_EXCEEDED,
                    str(exc),
                )

        action_id = (
            request.idempotency_key
            if request.idempotency_key is not None
            else f"{trace.trace_id}:{trace.span_id}"
        )
        try:
            self._journal.begin(
                action_id=action_id,
                capability=capability.name,
                target=request.target,
                actor=request.subject,
                trace_id=trace.trace_id,
                snapshot=request.snapshot if request.snapshot is not None else snapshot,
                now=now,
            )
        except DuplicateAction as exc:
            if reservation is not None and self._budget is not None:
                self._budget.release(reservation.reservation_id)
            return self._deny(
                request, trace, snapshot, Refusal.DUPLICATE_ACTION, str(exc)
            )

        if grant is not None:
            self._facts.append(
                kind=FactKind.AUTHORIZATION,
                subject=request.subject,
                snapshot=snapshot,
                trace_id=trace.trace_id,
                payload=_payload(
                    grant_id=grant.grant_id,
                    capability=capability.name,
                    target=request.target,
                    source=request.source.value,
                ),
                at=now,
            )

        context = HandlerContext(
            workspace=self._workspace,
            request=request,
            capability=capability,
            base_snapshot=(
                request.snapshot if request.snapshot is not None else snapshot
            ),
            trace=trace,
        )
        before_snapshot = self._workspace.current.snapshot_id
        handler = self._handlers[(capability.name, capability.version)]
        try:
            outcome = handler(context)
        except Exception as exc:  # noqa: BLE001
            # **只有一条失败路径**：竞争多带一份反馈，其余异常只是文本；
            # 两者都落到同一个 `_abort`（记失败事实 + 收敛动作 + 退预扣）。
            conflict = (
                self._conflict(
                    exc,
                    request=request,
                    base_snapshot=request.snapshot or snapshot,
                )
                if isinstance(exc, (StaleSnapshot, Superseded))
                else None
            )
            return self._abort(
                action_id=action_id,
                request=request,
                trace=trace,
                capability=capability,
                grant_id=self._grant_id(grant),
                reservation=reservation,
                error=f"{type(exc).__name__}: {exc}",
                status=(
                    ResultStatus.DENIED
                    if conflict is not None or isinstance(exc, editing.EditError)
                    else ResultStatus.FAILED
                ),
                refusal=(
                    Refusal(conflict.kind.value)
                    if conflict is not None
                    else Refusal.INVALID_REQUEST
                    if isinstance(exc, editing.EditError)
                    else Refusal.NONE
                ),
                feedback=conflict,
                now=now,
                reason=(
                    exc.code if isinstance(exc, editing.EditError) else None
                ),
            )

        # 崩溃顺序：**快照先进 WAL，台账才允许说"发生过"。**
        # 否则一次崩溃会留下"账上有、WAL 里没有"的成功动作。
        # 这里**不提交 git**：commit 是全量快照链，按 checkpoint 批量写。
        after_snapshot = self._workspace.current.snapshot_id
        if self._persist_snapshot is not None and after_snapshot != before_snapshot:
            try:
                self._persist_snapshot(self._workspace.current)
            except Exception as exc:  # noqa: BLE001
                self._journal.fail(
                    action_id, error=f"snapshot persist failed: {exc}", now=now
                )
                self._facts.append(
                    kind=FactKind.FAILURE,
                    subject=request.subject,
                    snapshot=after_snapshot,
                    trace_id=trace.trace_id,
                    payload=_payload(
                        action_id=action_id,
                        capability=capability.name,
                        target=request.target,
                        source=request.source.value,
                        error=f"snapshot persist failed: {exc}",
                        persisted=False,
                    ),
                    at=now,
                )
                self._release(reservation)
                raise SnapshotPersistFailed(
                    f"动作 {action_id!r} 已改变内存状态（{after_snapshot}），"
                    f"但快照没能写入 WAL：{exc}。不要重试，先对账。"
                ) from exc

        self._journal.succeed(
            action_id,
            result=outcome.detail,
            artifact=outcome.artifact,
            after=self._workspace.current.snapshot_id,
            now=now,
        )
        self._facts.append(
            kind=FactKind.EXECUTION,
            subject=request.subject,
            snapshot=self._workspace.current.snapshot_id,
            trace_id=trace.trace_id,
            payload=_payload(
                action_id=action_id,
                capability=capability.name,
                target=request.target,
                source=request.source.value,
                reported=outcome.detail,
                artifact=outcome.artifact,
            ),
            at=now,
        )
        billing_error = self._settle(reservation, outcome.cost)
        if billing_error is not None:
            self._facts.append(
                kind=FactKind.FAILURE,
                subject=request.subject,
                snapshot=self._workspace.current.snapshot_id,
                trace_id=trace.trace_id,
                payload=_payload(
                    action_id=action_id,
                    capability=capability.name,
                    target=request.target,
                    source=request.source.value,
                    error=billing_error,
                ),
                at=now,
            )
            return Result(
                status=ResultStatus.FAILED,
                trace=trace,
                snapshot=self._workspace.current.snapshot_id,
                action_id=action_id,
                grant_id=self._grant_id(grant),
                detail=billing_error,
            )
        return Result(
            status=ResultStatus.OK,
            trace=trace,
            snapshot=self._workspace.current.snapshot_id,
            action_id=action_id,
            grant_id=self._grant_id(grant),
            data=outcome.data,
            artifact=outcome.artifact,
            detail=outcome.detail,
        )

    # ------------------------------------------------------------- 核验

    def verify(self, action_id: str, evidence: Evidence) -> Verification:
        """用独立证据核验动作。**不改变动作状态，也不写'成功'。**"""
        action = self._journal.get(action_id)
        if action.state is ActionState.PENDING:
            raise ActionPending(
                f"动作 {action_id!r} 仍是 pending；结果未知，不能核验。"
            )
        if evidence.action_id != action_id:
            raise ValueError(
                f"证据 {evidence.evidence_id!r} 指向动作 "
                f"{evidence.action_id!r}，不是 {action_id!r}。"
            )
        verification = self._verifier.verify(
            evidence,
            actor=action.actor,
            expected_blob=action.artifact,
            snapshot=action.after if action.after is not None else action.snapshot,
        )
        self._facts.append(
            kind=FactKind.VERIFICATION,
            subject=action.actor,
            snapshot=action.snapshot,
            trace_id=action.trace_id,
            payload=_payload(
                action_id=action_id,
                evidence_id=evidence.evidence_id,
                status=verification.status.value,
                detail=verification.detail,
            ),
            at=self._clock(),
        )
        return verification

    # ------------------------------------------------------------- 便捷

    def read(
        self,
        *,
        subject: str,
        target: str,
        source: Source = Source.HUMAN,
        trace: TraceContext | None = None,
        snapshot: str | None = None,
    ) -> Result:
        return self.submit(
            Request(
                source=source,
                subject=subject,
                capability="read",
                target=target,
                trace=trace,
                snapshot=snapshot,
            )
        )

    def write(
        self,
        *,
        subject: str,
        target: str,
        data: bytes,
        base_snapshot: str,
        expected_blob: str | None,
        source: Source = Source.HUMAN,
        trace: TraceContext | None = None,
        idempotency_key: str | None = None,
    ) -> Result:
        return self.submit(
            Request(
                source=source,
                subject=subject,
                capability="write",
                target=target,
                arguments=(("data", data.decode("utf-8")),),
                trace=trace,
                snapshot=base_snapshot,
                expected_blob=expected_blob,
                idempotency_key=idempotency_key,
            )
        )

    @property
    def snapshot(self) -> StateSnapshot:
        return self._workspace.current

    def blob_of(self, path: str) -> str | None:
        """当前快照里这条路径的 blob。**没有这条路径就是 `None`（应当不存在）。**

        这是给"指令文本不带快照"用的：前端只送 `user_id` 与文本，后端在
        **动手之前**用这里钉住基线，写进请求，再进授权（X-5）。
        """
        try:
            version = self._workspace.version_of(path)
        except (OutOfScope, UnknownPath):
            return None
        return None if version is None else version.blob

    # ------------------------------------------------------------- 内部

    def _deny(
        self,
        request: Request,
        trace: TraceContext,
        snapshot: str,
        refusal: Refusal,
        detail: str,
        *,
        denial: Denial | None = None,
        feedback: ConflictFeedback | None = None,
    ) -> Result:
        self._facts.append(
            kind=FactKind.DENIAL,
            subject=request.subject,
            snapshot=snapshot,
            trace_id=trace.trace_id,
            payload=_payload(
                capability=request.capability,
                target=request.target,
                source=request.source.value,
                refusal=refusal.value,
                denial=denial.value if denial is not None else None,
                detail=detail,
                feedback=None if feedback is None else feedback.to_json(),
            ),
            at=self._clock(),
        )
        return Result(
            status=ResultStatus.DENIED,
            trace=trace,
            snapshot=snapshot,
            detail=detail,
            refusal=refusal,
            feedback=feedback,
        )

    def _feedback_for(
        self,
        *,
        kind: FeedbackKind,
        request: Request,
        base_snapshot: str,
        current_snapshot: str,
        detail: str,
    ) -> ConflictFeedback:
        """从当前工作区补全反馈。**调用方拿它重试，不默认找人。**"""
        actual_blob: str | None = None
        try:
            version = self._workspace.version_of(
                request.target, snapshot_id=current_snapshot
            )
        except (OutOfScope, UnknownPath):
            version = None
        if version is not None:
            actual_blob = version.blob
        expected = (
            request.expected_blob
            if kind is FeedbackKind.SUPERSEDED
            else None
        )
        return ConflictFeedback(
            kind=kind,
            path=request.target,
            base_snapshot=base_snapshot,
            current_snapshot=current_snapshot,
            expected_blob=expected,
            actual_blob=actual_blob,
            retryable=True,
            detail=detail,
        )

    def _conflict(
        self,
        exc: StaleSnapshot | Superseded,
        *,
        request: Request,
        base_snapshot: str,
    ) -> ConflictFeedback:
        """竞争异常的反馈。**两种竞争的 kind 与异常名同源**，不另立映射表。"""
        kind = (
            FeedbackKind.SUPERSEDED
            if isinstance(exc, Superseded)
            else FeedbackKind.STALE_SNAPSHOT
        )
        return self._feedback_for(
            kind=kind,
            request=request,
            base_snapshot=base_snapshot,
            current_snapshot=self._workspace.current.snapshot_id,
            detail=f"{type(exc).__name__}: {exc}",
        )

    def _abort(
        self,
        *,
        action_id: str,
        request: Request,
        trace: TraceContext,
        capability: Capability,
        grant_id: str | None,
        reservation: Reservation | None,
        error: str,
        status: ResultStatus,
        refusal: Refusal,
        feedback: ConflictFeedback | None,
        now: float,
        reason: str | None = None,
    ) -> Result:
        """**处理器失败的唯一收口**：记失败事实 → 收敛动作 → 退预扣 → 回结果。

        `status` / `refusal` / `feedback` 由调用方定：竞争是 `denied`（动作没发生），
        其余是 `failed`（动作可能发生了）。快照取**失败之后**的当前值。
        """
        current_snapshot = self._workspace.current.snapshot_id
        self._journal.fail(action_id, error=error, now=now)
        self._facts.append(
            kind=FactKind.FAILURE,
            subject=request.subject,
            snapshot=current_snapshot,
            trace_id=trace.trace_id,
            payload=_payload(
                action_id=action_id,
                capability=capability.name,
                target=request.target,
                source=request.source.value,
                error=error,
                **({} if feedback is None else {"feedback": feedback.to_json()}),
            ),
            at=now,
        )
        self._release(reservation)
        return Result(
            status=status,
            trace=trace,
            snapshot=current_snapshot,
            action_id=action_id,
            grant_id=grant_id,
            detail=error,
            refusal=refusal,
            feedback=feedback,
            reason=reason,
        )

    @staticmethod
    def _grant_id(grant: Grant | None) -> str | None:
        return None if grant is None else grant.grant_id

    def _release(self, reservation: Reservation | None) -> None:
        if reservation is None or self._budget is None:
            return
        try:
            self._budget.release(reservation.reservation_id)
        except UnknownReservation:
            return

    def _settle(self, reservation: Reservation | None, cost: int) -> str | None:
        if reservation is None or self._budget is None:
            return None
        try:
            self._budget.settle(reservation.reservation_id, cost)
        except UnknownReservation:
            return None
        except QuoteViolated as exc:
            return str(exc)
        return None

    def _observe(
        self,
        request: Request,
        capability: Capability,
        trace: TraceContext,
        snapshot: str,
        now: float,
    ) -> Result:
        """只读观察：**不产生动作状态，只产生观察事实。**"""
        context = HandlerContext(
            workspace=self._workspace,
            request=request,
            capability=capability,
            base_snapshot=snapshot,
            trace=trace,
        )
        handler = self._handlers[(capability.name, capability.version)]
        try:
            outcome = handler(context)
        except (OutOfScope, StaleSnapshot, Superseded, UnknownPath) as exc:
            self._facts.append(
                kind=FactKind.FAILURE,
                subject=request.subject,
                snapshot=snapshot,
                trace_id=trace.trace_id,
                payload=_payload(
                    capability=capability.name,
                    target=request.target,
                    source=request.source.value,
                    error=f"{type(exc).__name__}: {exc}",
                ),
                at=now,
            )
            return Result(
                status=ResultStatus.FAILED,
                trace=trace,
                snapshot=snapshot,
                detail=f"{type(exc).__name__}: {exc}",
            )
        self._facts.append(
            kind=FactKind.OBSERVATION,
            subject=request.subject,
            snapshot=snapshot,
            trace_id=trace.trace_id,
            payload=_payload(
                capability=capability.name,
                target=request.target,
                source=request.source.value,
                reported=outcome.detail,
                artifact=outcome.artifact,
            ),
            at=now,
        )
        return Result(
            status=ResultStatus.OK,
            trace=trace,
            snapshot=snapshot,
            data=outcome.data,
            artifact=outcome.artifact,
            detail=outcome.detail,
        )


def _handle_read(context: HandlerContext) -> HandlerResult:
    result = context.workspace.read(
        context.request.target, snapshot_id=context.base_snapshot
    )
    return HandlerResult(
        detail=f"read {result.path} @ {result.snapshot_id}",
        data=result.data,
        artifact=result.version.blob,
        cost=0,
    )


def _handle_write(context: HandlerContext) -> HandlerResult:
    data = context.argument("data")
    if not data:
        data = context.argument("content")
    result = context.workspace.write(
        context.request.target,
        editing.normalize_newlines(data.encode("utf-8")),
        base_snapshot=context.base_snapshot,
        expected_blob=context.request.expected_blob,
    )
    return HandlerResult(
        detail=(
            f"write {result.path} -> {result.blob} "
            f"({'changed' if result.changed else 'unchanged'})"
        ),
        artifact=result.blob,
        cost=0,
    )


def _edit_source(context: HandlerContext) -> tuple[bytes, str | None]:
    """读出要改的那份内容。**`None` 表示这条路径还不存在**（可以新建）。"""
    try:
        result = context.workspace.read(
            context.request.target, snapshot_id=context.base_snapshot
        )
    except UnknownPath:
        return b"", None
    return result.data, result.version.blob


def _handle_edit(context: HandlerContext) -> HandlerResult:
    """`edit`：两种形态都先算出**整份**新内容，再走与 `write` 同一个 CAS。"""
    original, blob = _edit_source(context)
    text = original.decode("utf-8", errors="replace")
    line = context.argument("line")
    if line:
        outcome = editing.replace_lines(
            text,
            int(line),
            int(context.argument("to")),
            context.argument("data"),
        )
        summary = outcome.detail
    else:
        outcome = editing.replace_text(
            text,
            context.argument("old_string"),
            context.argument("new_string"),
            replace_all=context.argument("replace_all") == "true",
        )
        summary = outcome.detail
    result = context.workspace.write(
        context.request.target,
        outcome.data,
        base_snapshot=context.base_snapshot,
        expected_blob=blob,
    )
    return HandlerResult(
        detail=(
            f"edit {result.path} -> {result.blob} ({summary}"
            f"{'' if result.changed else '；内容未变'})"
        ),
        data=outcome.data,
        artifact=result.blob,
        cost=0,
    )


def _handle_insert(context: HandlerContext) -> HandlerResult:
    """`insert`：在第 `line` 行之后插一行——同样是算整份再 CAS。"""
    original, blob = _edit_source(context)
    text = original.decode("utf-8", errors="replace")
    outcome = editing.insert_line(
        text, int(context.argument("line")), context.argument("data")
    )
    result = context.workspace.write(
        context.request.target,
        outcome.data,
        base_snapshot=context.base_snapshot,
        expected_blob=blob,
    )
    return HandlerResult(
        detail=f"insert {result.path} -> {result.blob} ({outcome.detail})",
        data=outcome.data,
        artifact=result.blob,
        cost=0,
    )
