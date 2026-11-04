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
from .approvals import Approval, ApprovalLog, ApprovalState, command_digest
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
    NotDeleted,
    OutOfScope,
    PathConflict,
    PathLocked,
    StaleSnapshot,
    StateError,
    StateSnapshot,
    Superseded,
    UnknownPath,
    Version,
    VersionedWorkspace,
)
from . import content_ref, editing, paths, permissions, replay, tools
from . import commands as kernel_commands
from .secrets import SecretScope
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


class RefusedContent(Exception):
    """**正文引用取不到**（`@from`，06 §4）。`code` 与 `edit` 的失败码同一套。

    它在**任何账目之前**抛出：调用方既不进执行，也不留一条"动作曾经开始"。
    与 `ValueError` 的分界是"世界到底是什么样"——这一条要和快照对照才知道。
    """

    def __init__(self, target: str, code: str, message: str) -> None:
        super().__init__(message)
        self.target = target
        self.code = code



class UnknownCommand(KeyError):
    """指令文本的前缀不在注册表里。**连参数都不解释**，不是授权问题。"""


#: **按内容地址寻址**的能力：它们的 `target` 是一个 blob id，不是工作区路径。
#: 现在只有 `stat_blob`。这个集合只在 `submit` 里用来跳过"必须在工作区内"的
#: 检查——它**不**跳过授权（这几项都是只读，本来就不需要 grant）。
_CONTENT_ADDRESSED = frozenset({"stat_blob"})

#: **以工作区根为对象**的能力：`list_dir .` 的 `.` 是根，而根不是一条路径
#: （它是整张版本表），所以 `workspace.contains(".")` 为假。这几项在这里放行，
#: 放行的理由写死成集合，**不是**"路径检查遇到点号就算了"。
_ROOT_ADDRESSED = frozenset({"list_dir", "stat_path"})


class ReplayDivergence(Exception):
    """重建与记录对不上。**这是内核的错误，不是调用方的**——停下来，别继续写。"""


class InverseMissing(Exception):
    """世界已经改变，却构造不出它的逆指令。

    用户 2026-11-03：「inverse 不允许缺失……因此 inverse 的任何缺失都是错误而非特性。」

    这不是一条"可以接受的洞"，而是**代码 bug**（某个工具的 `inverse` 漏了一种形状，
    或者既没写 `write` 又没写 `write_blob` 容器）。处理方式与
    `SnapshotPersistFailed` 同形：动作台账记为 failed、写一条失败事实，然后把异常
    抛给调用方——**不要重试**（重试会再改一次世界），先对账。
    """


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
    command: str | None = None
    """**这段指令的原文**（`accept()` 收到的那一段）。

    forward 表存的就是它——审计要的是"当时到底写了什么"，而不是由参数重建出来的
    近似文本（`@from`、引号、空参都没法从 `arguments` 无损还原）。"""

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
    replay: "replay.Replay | None" = None
    """**最小重放指令**（见 `replay.py`）。处理器算不出来就不给，`None`。"""

    mutation: "tools.Mutation | None" = None
    """**这次改动实际留下的事实**（前后正文、blob、路径原本存不存在、第二路径的旧内容）。

    **只有世界真的变了才给**：`no_change` 在这一层就被处理掉（用户 2026-11-03：
    「no_change 会在前面都处理掉」），所以两张表里不会出现"改了但没得撤"的行。
    给了它，`submit` 就必须构造出一条逆指令——构造失败是错误。"""


Handler = Callable[["HandlerContext"], HandlerResult]


@dataclass(frozen=True, slots=True)
class HandlerContext:
    """处理器能看见的东西。**它拿不到 grant，也改不了账。**"""

    workspace: VersionedWorkspace
    request: Request
    capability: Capability
    base_snapshot: str
    trace: TraceContext
    content_meta: tuple[content_ref.Segment, ...] = ()
    """**已经取好的正文段**（`@from`，06 §4）。空组 = 正文在指令文本里。

    在处理器之前取好、取不到就不进执行——所以处理器**不需要**处理"引用没取到"，
    它只负责把这些段拼起来。
    """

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
    replay: "replay.Replay | None" = None
    """**最小重放指令**：把这次改变重做一遍的最短指令（可能多条），
    加它依据的基线快照。只对改世界的动作有值（06 §9）。"""

    approval_id: str | None = None
    """未授权时开的审批单号。**没有审批队列 / 不是授权拒绝时为 `None`。**

    它是"这次被拒了，但可以等人批"的唯一凭据；批准后用
    `POST /v1/approvals/<id>/resume` 把**同一条指令**再交一次。
    """

    inverse: str | None = None
    """**逆指令文本**：执行那一刻由 `Tool.inverse` 构造出来的那条命令。

    `None` 只有一种含义：**这条指令没有改变世界**（`no_change` 在处理器里就被
    处理掉了，不进两张表）。改动了却没有逆指令是错误，不是这种 `None`。"""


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

    元数据（`@replace_all` / `@mode` / `@fromN`）一起交给表里那一行的解析器——
    它们是**同一条指令的一部分**，不是授权输入。要不要收元数据由注册表声明的
    **解析器身份**决定（`Tool.wants_meta`），不靠捕获 `TypeError` 去猜：
    解析器内部真的抛 `TypeError` 时，猜法会把它吞成"这个解析器不认元数据"。
    """
    try:
        entry = tools.DEFAULT.get(command.name)
    except KeyError:
        raise UnknownCommand(command.name) from None
    return entry.translate(command.args, dict(command.meta))


def check_content_refs(command: "Command") -> None:
    """**在碰世界之前**把正文引用查一遍（`@from`，06 §4）。

    `accept()` 在翻译之后、看快照之前调它。这样"序号缺号 / 段数超限 / 空值"
    这类**与快照无关**的毛病在 HTTP 层就是 `400 invalid_command`，而不是
    落到内核里变成一条"拒绝"记录。

    与快照有关的那部分（文件在不在、行号越界）只能在 `submit` 里判——那时才有
    拍初快照。所以这里只做**纯语法**检查。
    """
    try:
        entry = tools.DEFAULT.get(command.name)
    except KeyError:
        raise UnknownCommand(command.name) from None
    names = entry.content_meta
    if not names:
        return
    pieces = content_ref.select(command.meta, names)
    if not pieces:
        return
    content_ref.parse_meta(pieces)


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
        secrets: SecretScope | None = None,
        commands: "kernel_commands.CommandLog | None" = None,
        approvals: ApprovalLog | None = None,
    ) -> None:
        self._workspace = workspace
        # **待批准队列**：没有它时，未授权就是终态（旧行为，测试与 CLI 用）。
        # 给了它，未授权会先开一张请求，再把 `approval_id` 交回调用方。
        self._approvals = approvals
        self._persist_snapshot = persist_snapshot
        # **两张表**（用户 2026-11-03）：forward 记发生了什么，reverse 记怎么撤回去。
        # 记忆默认只在内存；落盘版本由 `persist.open_kernel` 传进来（两个 JSONL）。
        self._commands = (
            commands if commands is not None else kernel_commands.CommandLog()
        )
        self._budget = budget
        self._clock: Callable[[], float] = clock if clock is not None else time.time
        self._secrets = secrets if secrets is not None else SecretScope.empty()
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
            ("list_dir", 1): _handle_list_dir,
            ("stat_path", 1): _handle_stat_path,
            ("stat_blob", 1): _handle_stat_blob,
            ("delete_path", 1): _handle_delete,
            ("restore_path", 1): _handle_restore,
            ("move_path", 1): _handle_move,
            ("copy_path", 1): _handle_copy,
            ("write_blob", 1): _handle_write_blob,
            ("append", 1): _handle_append,
        }

    @property
    def secrets(self) -> SecretScope:
        return self._secrets

    @property
    def commands(self) -> "kernel_commands.CommandLog":
        """**两张表**：forward（发生了什么）与 reverse（怎么撤回去）。

        只增；回滚 = 把 reverse 表按写反过来的顺序读一遍。
        """
        return self._commands

    def _permission_deny(
        self,
        request: Request,
        capability: Capability,
        trace: TraceContext,
        snapshot: str,
    ) -> Result | None:
        """查注册表权限类 → `permissions.check`。拒绝则返回 Result，放行返回 None。"""
        try:
            entry = tools.DEFAULT.get(capability.name)
        except KeyError:
            return None
        policy = permissions.policy_for(
            permissions.PermissionClass(entry.permission.value),
            secrets=self._secrets,
        )
        # stat_blob 的 target 是内容地址，不是路径——机密范围按路径定，跳过。
        target = request.target if capability.name != "stat_blob" else ""
        verdict = policy.check(subject=request.subject, target=target or ".")
        if verdict.allowed:
            return None
        return self._deny(
            request,
            trace,
            snapshot,
            Refusal.INVALID_REQUEST,
            verdict.detail,
            reason=verdict.reason,
        )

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

    def revoke_grant(self, grant_id: str, *, at: float) -> None:
        """撤销一条授权。**grant 不删除，撤销时间留档。**

        `at` 是判定用的时间点：该时刻及之后的调用不再被这条 grant 覆盖，
        之前的调用仍可核验。这与 `GrantLedger.revoke` 是同一条路，这里只是
        让"撤权"也走内核这一层，免得调用方去够内部的台账。
        """
        self._ledger.revoke(grant_id, at=at)

    # ------------------------------------------------------------- 授权
    #
    # **发/撤授权也是一条事实**（`FactKind.AUTHORIZATION`，与"某次调用用了哪条
    # grant"同一种 kind）。不这么做的话，"谁在什么时候给了谁什么"只活在
    # `grants.jsonl` 里，而那个文件是**输入**，不是记录——谁都能在编辑器里改，
    # 改完还长得一模一样。事实链至少让它留下一条改不掉的痕迹。
    #
    # 授权事件不是一次请求，没有 W3C trace；`trace_id` 用 `authority:<grant_id>`
    # 作为关联键（同一条 grant 的发与撤因此能对上）。

    def grant_rows(self, *, now: float) -> tuple[Grant, ...]:
        """全部已发 grant。**判定仍是 `authorize()`，这里只给表。**"""
        return self._ledger.rows()

    def grant_revoked_at(self, grant_id: str) -> float | None:
        return self._ledger.revoked_at(grant_id)

    @property
    def approvals(self) -> ApprovalLog | None:
        """**待批准队列**。没有接时是 `None`（未授权就是终态）。"""
        return self._approvals

    def ledger_get(self, grant_id: str) -> Grant:
        """按 id 取一条已发 grant。**没有就抛 `InvalidGrant`。**"""
        return self._ledger.get(grant_id)

    def note_authorization(
        self,
        *,
        grant_id: str,
        subject: str,
        capability: str,
        paths: tuple[str, ...],
        action: str,
        actor: str,
        now: float,
    ) -> None:
        """把一次发/撤写进事实链。**调用方已经改完世界，这里只留痕。**"""
        self._facts.append(
            kind=FactKind.AUTHORIZATION,
            subject=actor,
            snapshot=self._workspace.current.snapshot_id,
            trace_id=f"authority:{grant_id}",
            payload=_payload(
                action=action,
                grant_id=grant_id,
                grantee=subject,
                capability=capability,
                paths=list(paths),
            ),
            at=now,
        )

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

    def submit(
        self,
        request: Request,
        *,
        permit: Approval | None = None,
        replay: bool = False,
    ) -> Result:
        """一次提交 = **一拍里的一次动作**。

        `permit` 是一张**已批准的审批单**：它替 `GrantLedger` 回答"这一次为什么可以"，
        但只对这一条指令（摘要相同）、这一个主体、一次有效。授权表仍然回答
        "长期允许什么"，两者不互相替代。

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
        # **按内容地址寻址的能力不走工作区范围**：`stat_blob` 的"目标"是一个
        # 40 位十六进制 blob id，它从来不在任何工作区路径下。对象库只增不改，
        # 所以这个例外不会 weaken CAS——它连写都不做。
        #
        # **根也不是一条路径**：`list_dir .` 的 `.` 是"整张版本表"，`contains(".")`
        # 为假；只有列目录/看根元数据的那两项能指它。解析在处理器里做（`paths.node_path`），
        # 这里只是**不拦**——不把 `.` 改写成什么别的路径，那会多出一个需要核对的形状。
        root_ref = capability.name in _ROOT_ADDRESSED and request.target.strip() in (
            ".",
            "./",
        )
        if (
            capability.name not in _CONTENT_ADDRESSED
            and not root_ref
            and not self._workspace.contains(request.target)
        ):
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

        # **I/O 指令清单 → 插入权限判断**（用户 2026-11-02）：表里每一行的
        # permission 类在动手前过 `permissions`；机密读拒绝落在 ReadPolicy。
        denied = self._permission_deny(request, capability, trace, snapshot)
        if denied is not None:
            return denied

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
            if replay:
                # **重建不是授权**：重放的是已经在 forward 表里的历史，
                # 不再问一遍 grant（那时可能已经撤销），也不写任何账。
                # 走错一步就是 `ReplayDivergence`，由调用方决定怎么办。
                grant = None
            elif permit is not None:
                # **一次批准只能用一次**，且必须对上：主体、能力、目标、指令摘要。
                # 少一项都算"批的是另一件事"，不执行。
                problem = self._permit_problem(permit, request, capability, now=now)
                if problem is not None:
                    return self._deny(
                        request,
                        trace,
                        snapshot,
                        Refusal.UNAUTHORIZED,
                        problem,
                        approval_id=permit.approval_id,
                    )
                grant = None
            else:
                try:
                    grant = self._ledger.authorize(
                        subject=request.subject,
                        capability=capability,
                        path=request.target,
                        cost=request.quote.amount if request.quote is not None else 0,
                        now=now,
                        snapshot=request.snapshot,
                        # **时间因果图**（人类 2026-11-04）：这次动作依据的状态
                        # 是什么时候产生的。授权必须签在它之前，否则它解释不了
                        # 一个自己没见过的世界。取不到时刻（老快照没有 `at`）
                        # 就传 `None`——那时不判这一项，而不是判失败。
                        snapshot_at=self._snapshot_moment(request.snapshot),
                    )
                except Denied as exc:
                    approval_id = self._request_approval(
                        request=request,
                        capability=capability.name,
                        reason=str(exc),
                        decision=exc.denial.value,
                        now=now,
                        action_id=self._action_id(request, trace),
                    )
                    return self._deny(
                        request,
                        trace,
                        snapshot,
                        Refusal.UNAUTHORIZED,
                        str(exc),
                        denial=exc.denial,
                        approval_id=approval_id,
                    )
        else:
            grant = None

        reservation: Reservation | None = None
        if not replay and (capability.priced or request.quote is not None):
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

        # **正文的引用要在这里落定**（`@from`，06 §4）：取不到就是不合法，
        # 排在任何账目之前。放到处理器里的话，动作已经 `begin`、授权事实已经
        # 写过一条，再来一句"什么都没发生"就与账对不上了。
        #
        # 认得的参数名由**表**里那一行声明（`Tool.content_meta`），内核不在这里
        # 硬编码哪个前缀有引用——那是注册表的知识。
        try:
            meta = self._resolve_content_meta(request, capability.name)
        except RefusedContent as exc:
            # **带码的拒绝**：路径不合 / 没这个文件 / 行号越界。与授权拒绝
            # （`unauthorized`）分开——这里改指令就行，不用去要授权。
            return self._deny(
                request,
                trace,
                snapshot,
                Refusal.INVALID_REQUEST,
                str(exc),
                reason=exc.code,
            )
        except ValueError as exc:
            return self._deny(
                request,
                trace,
                snapshot,
                Refusal.INVALID_REQUEST,
                str(exc),
            )

        action_id = (
            request.idempotency_key
            if request.idempotency_key is not None
            else f"{trace.trace_id}:{trace.span_id}"
        )
        try:
            if not replay:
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

        if not replay and (grant is not None or permit is not None):
            self._facts.append(
                kind=FactKind.AUTHORIZATION,
                subject=request.subject,
                snapshot=snapshot,
                trace_id=trace.trace_id,
                payload=_payload(
                    grant_id=grant.grant_id if grant is not None else None,
                    approval_id=(
                        permit.approval_id if permit is not None else None
                    ),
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
            content_meta=meta,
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
            # **"什么都没发生"的三种例外**：改不动、路径不合、两路相撞。
            # 它们都带机器可读的 `code`，都走 `denied / invalid_request`，
            # 与授权拒绝区分开（授权拒绝的 refusal 是 `unauthorized`）。
            coded = (
                exc
                if isinstance(exc, (editing.EditError, paths.PathError))
                else None
            )
            # **`PathLocked` 与 `NotDeleted` 也是"什么都没发生"**：墓碑占着的
            # 名字写不进去（用户 2026-11-01 的 rm 语义）。不放进 `coded` 的话
            # 它们会落到 `failed`——那对外说的是"执行坏了"，而实际是
            # "这条路径现在不接受写"。两者对调用方的意思完全不同。
            state_coded: tuple[str, str] | None = (
                ("path_locked", str(exc))
                if isinstance(exc, PathLocked)
                else ("not_deleted", str(exc))
                if isinstance(exc, NotDeleted)
                else None
            )
            if replay:
                # 重建时执行失败 = 历史与代码对不上。**不写账、不吞掉**。
                raise ReplayDivergence(
                    f"重放 {capability.name} {request.target!r} 失败："
                    f"{type(exc).__name__}: {exc}"
                ) from exc
            if conflict is not None:
                status, refusal = ResultStatus.DENIED, Refusal(conflict.kind.value)
            elif coded is not None or state_coded is not None:
                status, refusal = ResultStatus.DENIED, Refusal.INVALID_REQUEST
            elif isinstance(exc, PathConflict):
                status, refusal = ResultStatus.DENIED, Refusal.CONFLICT
            else:
                status, refusal = ResultStatus.FAILED, Refusal.NONE
            return self._abort(
                action_id=action_id,
                request=request,
                trace=trace,
                capability=capability,
                grant_id=self._grant_id(grant),
                reservation=reservation,
                error=f"{type(exc).__name__}: {exc}",
                status=status,
                refusal=refusal,
                feedback=conflict,
                now=now,
                reason=(
                    coded.code
                    if coded is not None
                    else state_coded[0]
                    if state_coded is not None
                    else "path_existing"
                    if isinstance(exc, PathConflict)
                    else None
                ),
            )

        # **逆元在这里构造**（用户 2026-11-03：「自动构建的逆元」「inverse 不允许缺失」）：
        # 世界已经变了，还没允许台账说"成功"。构造失败就是错误——此时既不能报成功
        # （撤不回去），也不能静默重试（会再改一次世界）。
        try:
            inverse_text = (
                None if replay else self._construct_inverse(capability, outcome)
            )
        except (tools.InverseError, InverseMissing) as exc:
            self._journal.fail(
                action_id, error=f"inverse missing: {exc}", now=now
            )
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
                    error=f"inverse missing: {exc}",
                ),
                at=now,
            )
            self._release(reservation)
            raise InverseMissing(
                f"动作 {action_id!r} 已改变世界，但构造不出逆指令：{exc}。"
                "逆元不允许缺失——写不成一条命令就换容器（write_blob）。"
                "不要重试，先对账。"
            ) from exc

        # 崩溃顺序：**快照先进 WAL，台账才允许说"发生过"。**
        # 否则一次崩溃会留下"账上有、WAL 里没有"的成功动作。
        # 这里**不提交 git**：commit 是全量快照链，按 checkpoint 批量写。
        after_snapshot = self._workspace.current.snapshot_id
        if (
            not replay
            and self._persist_snapshot is not None
            and after_snapshot != before_snapshot
        ):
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

        if not replay:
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
        billing_error = None if replay else self._settle(reservation, outcome.cost)
        # **两张表**：forward 记"发生了什么"，reverse 记"怎么撤回去"。
        # 只有真的改了世界才有这一对——`no_change` 在处理器里就不交 `Mutation`。
        if inverse_text is not None and not replay:
            self._commands.record(
                kernel_commands.Forward(
                    action_id=action_id,
                    snapshot_before=before_snapshot,
                    snapshot_after=self._workspace.current.snapshot_id,
                    capability=capability.name,
                    target=request.target,
                    subject=request.subject,
                    command=request.command,
                    at=now,
                    tick=request.pin.tick if request.pin is not None else None,
                ),
                kernel_commands.Reverse(
                    action_id=action_id,
                    snapshot_before=before_snapshot,
                    snapshot_after=self._workspace.current.snapshot_id,
                    at=now,
                    command=inverse_text,
                    tick=request.pin.tick if request.pin is not None else None,
                ),
            )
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
                inverse=inverse_text,
            )
        if permit is not None and self._approvals is not None:
            # **一次批准只消费一次**：成功才算用掉；失败留在 approved，可以再试。
            self._approvals.consume(
                permit.approval_id, now=now, result=outcome.detail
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
            replay=outcome.replay,
            inverse=inverse_text,
            approval_id=permit.approval_id if permit is not None else None,
        )

    # ------------------------------------------------------------- 重建

    def replay(self, row: "kernel_commands.Forward", *, expected: str) -> Result:
        """**重放一条已有的 forward 记录**（`persist` 在打开状态目录时用）。

        与正常提交的区别只有一处：**不写任何账、不问授权、不落快照**——
        这些事在第一次执行时已经发生过了。世界必须一步一步回到 `expected`；
        回不到就是 `ReplayDivergence`，由调用方决定停下还是报警。
        """
        from .command import parse_command  # noqa: PLC0415

        text = row.command
        if not text:
            raise ReplayDivergence(
                f"forward {row.action_id!r} 没有指令原文，无法重放。"
            )
        command = parse_command(text)
        target, arguments = command_arguments(command)
        check_content_refs(command)
        snapshot = self._workspace.current.snapshot_id
        try:
            version = self._workspace.version_of(target, snapshot_id=snapshot)
        except KeyError:
            version = None
        request = Request(
            source=Source.MODEL if row.subject.startswith("model:") else Source.HUMAN,
            subject=row.subject,
            capability=command.name,
            target=target,
            arguments=arguments,
            snapshot=snapshot,
            expected_blob=None if version is None else version.blob,
            command=text,
        )
        result = self.submit(request, replay=True)
        if result.status is not ResultStatus.OK:
            raise ReplayDivergence(
                f"重放 {row.action_id!r} 被拒（{result.refusal.value}）：{result.detail}"
            )
        if result.snapshot != expected:
            raise ReplayDivergence(
                f"重放 {row.action_id!r} 得到 {result.snapshot}，记录是 {expected}。"
            )
        return result

    # ------------------------------------------------------------- 审批

    def _action_id(self, request: Request, trace: TraceContext) -> str:
        """幂等键同名的那条 id。**审批与 forward 记录指向同一个 action。**"""
        if request.idempotency_key is not None:
            return request.idempotency_key
        return f"{trace.trace_id}:{trace.span_id}"

    def _request_approval(
        self,
        *,
        request: Request,
        capability: str,
        reason: str,
        decision: str,
        now: float,
        action_id: str,
    ) -> str | None:
        """未授权时开一张审批单。**同一主体对同一指令不重复开单。**"""
        if self._approvals is None:
            return None
        command = request.command or ""
        if not command.strip():
            # 没有指令原文就没法"重放原指令"——这种拒绝不该进审批队列。
            return None
        existing = self._approvals.pending_for(
            subject=request.subject, digest=command_digest(command), now=now
        )
        if existing is not None:
            return existing.approval_id
        approval = self._approvals.request(
            command=command,
            capability=capability,
            target=request.target,
            subject=request.subject,
            action_id=action_id,
            reason=f"{reason}（{decision}）",
            now=now,
        )
        return approval.approval_id

    def _permit_problem(
        self,
        permit: Approval,
        request: Request,
        capability: Capability,
        *,
        now: float,
    ) -> str | None:
        """检查这张审批单能不能替这次调用背书。**返回 `None` 才放行。**

        校验放在**执行之前**（Temporal Update 的 validator 那条），失败不写世界；
        其中摘要比对是硬的：批了 A 却拿来跑 B，哪怕同能力同路径也不行。
        """
        current = permit
        if self._approvals is not None:
            current = self._approvals.get(permit.approval_id)
        state = current.state_at(now)
        if state is not ApprovalState.APPROVED:
            return f"审批 {current.approval_id!r} 不是可执行状态（{state.value}）。"
        if current.subject != request.subject:
            return (
                f"审批属于 {current.subject!r}，这次调用是 {request.subject!r}。"
            )
        if current.capability != capability.name:
            return (
                f"审批的是能力 {current.capability!r}，这次是 {capability.name!r}。"
            )
        if current.target != request.target:
            return f"审批的是 {current.target!r}，这次是 {request.target!r}。"
        if current.digest != command_digest(request.command or ""):
            return "指令与审批时的那一条不一致（摘要不同）；批准一次只对那一条有效。"
        return None

    def _construct_inverse(
        self, capability: Capability, outcome: HandlerResult
    ) -> str | None:
        """拿这次改动的**事实**去问工具要逆指令。**纯构造，不碰世界。**

        返回 `None` 只有一种情形：处理器没交 `Mutation`——那意味着**世界没变**
        （`no_change` 在处理器里就被处理掉，用户 2026-11-03）。

        交了事实却造不出逆指令 = 错误（`InverseMissing`）。**没有"记一条理由"
        这一档**：写不成一条命令就换容器（内容地址 `write_blob`）。
        """
        if not capability.mutates:
            return None
        mutation = outcome.mutation
        if mutation is None:
            return None
        text = tools.DEFAULT.get(capability.name).inverse(mutation)
        if not text:
            raise InverseMissing(
                f"{capability.name}: 改动已经发生，但 inverse() 返回了空值。"
                "逆元不允许缺失——换一个容器把它包起来。"
            )
        return text

    # ------------------------------------------------------------- 正文引用

    def _resolve_content_meta(
        self, request: Request, capability: str
    ) -> tuple[content_ref.Segment, ...]:
        """把 `@fromN` 取成正文段。**取不到就是异常，世界不变。**

        - 哪些参数名是引用，由表里那一行声明（`Tool.content_meta`）；
        - 没声明这一项的能力**看到** `@from` 也不管它——`read p @from1=…` 的
          `@from1` 就是一条普通元数据，与在这里取内容没有关系；
        - 取用的是**拍初快照**：引用与判定必须看同一个世界（04 §5）。

        失败分两种，都还没记账：

        | 抛的 | 线上 |
        |---|---|
        | `ValueError`（序号不连续、段数超限…） | `400 invalid_command`——指令写得不对 |
        | `paths.PathError`（没这个文件 / 越界） | `denied + invalid_request + reason` |
        """
        names = content_ref.names_of(capability)
        if not names:
            return ()
        pieces = content_ref.select(request.arguments, names)
        if not pieces:
            return ()
        base = (
            request.pin.snapshot
            if request.pin is not None
            else (request.snapshot or self._workspace.current.snapshot_id)
        )
        unknown = sorted(name for name, _ in pieces if name not in names)
        if unknown:
            raise ValueError(
                f"`@{'` / `@'.join(unknown)}` 不是正文引用："
                f"最多 {len(names)} 段（@from1 … @from{len(names)}）。"
            )
        # **@from 取段也是读入口**（H5）：源路径过机密带，命中则什么都不取。
        from .secrets import SecretHit  # noqa: PLC0415

        for ref in content_ref.parse_meta(pieces):
            try:
                self._secrets.check(ref.path)
            except SecretHit as hit:
                raise RefusedContent(ref.path, hit.code, str(hit)) from hit
        try:
            return content_ref.resolve(self._workspace, snapshot=base, meta=pieces)
        except paths.PathError as exc:
            raise RefusedContent(request.target, exc.code, str(exc)) from exc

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
        reason: str | None = None,
        approval_id: str | None = None,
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
                reason=reason,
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
            reason=reason,
            approval_id=approval_id,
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

    def _snapshot_moment(self, snapshot_id: str | None) -> float | None:
        """这个快照**是什么时候产生的**。老记录没有 `at` 时返回 `None`。

        `None` 的含义是"不知道"，不是"它最早"——所以调用方拿到 `None` 就
        不判时间因果这一项（`grants.GrantLedger.authorize` 的 `snapshot_at`），
        而不是把它当成 0 或无穷大。宁可少判一项，不要编一个时刻。
        """
        if snapshot_id is None:
            return None
        try:
            return self._workspace.snapshot(snapshot_id).at
        except (StateError, KeyError):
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
        except (OutOfScope, StaleSnapshot, Superseded, UnknownPath, paths.PathError) as exc:
            # 只读观察**没有动作状态可收敛**，所以这里不调 `_abort`；但"为什么没读到"
            # 必须与改世界那边同形：有 `code` 就往 `reason` 里放，别让人去正则里抠。
            #
            # **`PathError` 是 `denied`，`UnknownPath` 仍是 `failed`**：前者是"这个请求
            # 不合法"（路径越界、问一个文件有没有孩子），后者是"这个世界里没有它"——
            # 那不是拒绝，是一次失败的观察。这两件事不能合并成一个状态。
            coded = exc if isinstance(exc, paths.PathError) else None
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
                status=(
                    ResultStatus.DENIED if coded is not None else ResultStatus.FAILED
                ),
                trace=trace,
                snapshot=snapshot,
                detail=f"{type(exc).__name__}: {exc}",
                refusal=(
                    Refusal.INVALID_REQUEST if coded is not None else Refusal.NONE
                ),
                reason=None if coded is None else coded.code,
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
    """`write`：正文要么在指令文本里，要么由 `@fromN` 多段拼成（06 §4）。

    **两种来源在这里汇成一份字节**，之后走同一个 CAS、算同一种重放——
    下游不需要知道正文是从哪来的。段**已经取好了**（`context.content_meta`）：
    取不到的话连这里都进不来。
    """
    if context.content_meta:
        # **段间直接粘，不插分隔符**（用户定）。换行来自源文件自己的行尾。
        data = "".join(piece.text for piece in context.content_meta)
        origin = " @from " + " + ".join(
            piece.ref.describe() for piece in context.content_meta
        )
    else:
        data = context.argument("data")
        if not data:
            data = context.argument("content")
        origin = ""
    normalized = editing.normalize_newlines(data.encode("utf-8"))
    before = _text_at(context)
    before_blob = _blob_at(context)
    result = context.workspace.write(
        context.request.target,
        normalized,
        base_snapshot=context.base_snapshot,
        expected_blob=context.request.expected_blob,
    )
    return HandlerResult(
        detail=(
            f"write {result.path} -> {result.blob} "
            f"({'changed' if result.changed else 'unchanged'}){origin}"
        ),
        artifact=result.blob,
        cost=0,
        replay=replay.replay_of_write(
            result.path,
            before=before,
            after=normalized.decode("utf-8", errors="replace"),
            base=context.base_snapshot,
            final=result.snapshot_id,
        ),
        mutation=(
            tools.Mutation(
                path=result.path,
                arguments=context.request.arguments,
                before=before or "",
                after=normalized.decode("utf-8", errors="replace"),
                existed=before is not None,
                before_blob=before_blob,
                after_blob=result.blob,
            )
            if result.changed
            else None
        ),
    )


def _text_at(context: HandlerContext) -> str | None:
    """这条路径在**拍初快照**里的正文；不存在就是 `None`。"""
    try:
        result = context.workspace.read(
            context.request.target, snapshot_id=context.base_snapshot
        )
    except (UnknownPath, OutOfScope):
        return None
    return result.data.decode("utf-8", errors="replace")


def _blob_at(context: HandlerContext) -> str | None:
    """这条路径在**拍初快照**里的 blob 内容地址；不存在就是 `None`。

    逆元在正文无法被文法携带时需要它（内容地址容器 `write_blob`）。
    """
    try:
        result = context.workspace.read(
            context.request.target, snapshot_id=context.base_snapshot
        )
    except (UnknownPath, OutOfScope):
        return None
    return result.version.blob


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
    line_no: int | None = None
    to_no: int | None = None
    if line:
        line_no = int(line)
        to_no = int(context.argument("to"))
        outcome = editing.replace_lines(
            text, line_no, to_no, context.argument("data")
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
        replay=replay.replay_of_edit(
            result.path,
            before=text,
            after=outcome.data.decode("utf-8", errors="replace"),
            base=context.base_snapshot,
            final=result.snapshot_id,
            line=line_no,
            to=to_no,
            data=context.argument("data") if line_no is not None else None,
        ),
        mutation=(
            tools.Mutation(
                path=result.path,
                arguments=context.request.arguments,
                before=text,
                after=outcome.data.decode("utf-8", errors="replace"),
                existed=blob is not None,
                before_blob=blob,
                after_blob=result.blob,
            )
            if outcome.changed
            else None
        ),
    )


def _handle_insert(context: HandlerContext) -> HandlerResult:
    """`insert`：新行成为第 `line` 行——同样是算整份再 CAS。"""
    original, blob = _edit_source(context)
    text = original.decode("utf-8", errors="replace")
    line = int(context.argument("line"))
    body = context.argument("data")
    outcome = editing.insert_line(text, line, body)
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
        replay=replay.replay_of_insert(
            result.path,
            line=line,
            data=body,
            base=context.base_snapshot,
            final=result.snapshot_id,
        ),
        mutation=(
            tools.Mutation(
                path=result.path,
                arguments=context.request.arguments,
                before=text,
                after=outcome.data.decode("utf-8", errors="replace"),
                existed=blob is not None,
                before_blob=blob,
                after_blob=result.blob,
            )
            if outcome.changed
            else None
        ),
    )


# ------------------------------------------------------------------ 只读：目录与元数据


def _versions_at(context: HandlerContext) -> tuple[tuple[str, Version], ...]:
    """**拍初快照**里看得见的那部分版本表。目录投影只在这张表上做。

    **墓碑不进投影**：一个被删的文件不该还让它的目录存在（用户 2026-11-01：
    "只是看不到"）。要查"它是不是被锁着"，用 `snapshot.holds(path)`。
    """
    return context.workspace.snapshot(context.base_snapshot).visible_versions()


def _bytes_of(context: HandlerContext, blob: str) -> int | None:
    """真实字节数。**对象库缺失时返回 `None`，不编一个数出来。**"""
    try:
        return len(context.workspace.store.get(blob).data)
    except Exception:  # noqa: BLE001 — 库坏了会让 verify 先报，这里只是元数据
        return None


def _handle_list_dir(context: HandlerContext) -> HandlerResult:
    """`list_dir`：**直接孩子**，按投影算（`paths.list_dir`）。"""
    listing = paths.list_dir(_versions_at(context), context.request.target)
    rows = [
        {**entry.to_json(), "size": _bytes_of(context, entry.blob)}
        if entry.blob is not None
        else entry.to_json()
        for entry in listing.entries
    ]
    payload = {
        "path": listing.path,
        "entries": rows,
        "total": listing.total,
    }
    return HandlerResult(
        detail=(
            f"list_dir {listing.path} -> {len(rows)} 项"
            f"（{len(listing.dirs)} 目录 / {len(listing.files)} 文件）"
        ),
        data=json.dumps(
            payload, sort_keys=True, ensure_ascii=False, separators=(",", ":")
        ).encode("utf-8"),
        cost=0,
    )


def _handle_stat_path(context: HandlerContext) -> HandlerResult:
    """`stat_path`：一条路径的元数据。**目录会给 `kind=dir`。**"""
    entry = paths.stat_path(_versions_at(context), context.request.target)
    size = _bytes_of(context, entry.blob) if entry.blob is not None else None
    payload = {**entry.to_json(), "size": size}
    return HandlerResult(
        detail=f"stat_path {entry.path} -> {entry.kind}",
        data=json.dumps(
            payload, sort_keys=True, ensure_ascii=False, separators=(",", ":")
        ).encode("utf-8"),
        artifact=entry.blob,
        cost=0,
    )


def _handle_stat_blob(context: HandlerContext) -> HandlerResult:
    """`stat_blob <ref>`：**按内容地址查对象库**。

    正文可以从来没有被写成文件（`@from` 要取的就是这种：某条 execution 曾写出的
    blob，或者一个只在对象库里的地址）。所以它不是 `stat_path`。

    对象库**只增不改**，所以在 = 内容永远不变；这也正是它能安全地只读的原因。
    """
    blob_id = context.request.target
    if not context.workspace.store.has(blob_id):
        raise paths.PathError("path_not_found", f"对象库里没有 {blob_id}。")
    data = context.workspace.store.get(blob_id).data
    payload = {"blob": blob_id, "size": len(data)}
    return HandlerResult(
        detail=f"stat_blob {blob_id} -> {len(data)} 字节",
        data=json.dumps(
            payload, sort_keys=True, ensure_ascii=False, separators=(",", ":")
        ).encode("utf-8"),
        artifact=blob_id,
        cost=0,
    )


# ------------------------------------------------------------------ 写：删、移、复制


def _handle_delete(context: HandlerContext) -> HandlerResult:
    """`delete_path`：删一个**文件**。目录是投影，删不掉（见 `paths.py`）。

    **先看它是什么，再删。** 直接 `workspace.delete` 会在"这其实是个目录前缀"
    时给出 `Superseded`（因为版本表里没有这条路径），那个理由会误导人。
    """
    versions = _versions_at(context)
    entry = paths.stat_path(versions, context.request.target)
    if entry.kind == "dir" and entry.path != paths.ROOT:
        raise paths.PathError(
            "delete_needs_file",
            f"{entry.path} 是目录（由文件投影出来，不是一个条目）；"
            "目录删不掉，请逐个删它下面的文件。",
        )
    result = context.workspace.delete(
        context.request.target,
        base_snapshot=context.base_snapshot,
        expected_blob=context.request.expected_blob,
    )
    removed = context.workspace.store.get(result.blob).data.decode(
        "utf-8", errors="replace"
    )
    return HandlerResult(
        detail=f"delete_path {result.path} (曾 {result.blob})",
        artifact=result.blob,
        cost=0,
        replay=replay.replay_of_delete(
            result.path,
            content=removed,
            base=context.base_snapshot,
            final=result.snapshot_id,
        ),
        mutation=tools.Mutation(
            path=result.path,
            arguments=context.request.arguments,
            before=removed,
            after="",
            existed=True,
            before_blob=result.blob,
            after_blob=None,
        ),
    )


def _handle_restore(context: HandlerContext) -> HandlerResult:
    """`restore_path`：把 `delete_path` 留下的墓碑揭掉。

    删除是"看不见 + 锁住"（用户 2026-11-01），所以**必须有一条恢复的路**——
    否则一个删掉的路径就永远占着名字。恢复用的是墓碑里存着的那个 blob，
    不是"恢复时刻的某个猜测"。

    与删除一样**先看它是什么**：没被删的路径是 `not_deleted`，看得见的文件是
    `path_not_found`（"看不见的才需要恢复"）。两个理由分开，因为要改的东西不同。
    """
    versions = _versions_at(context)
    try:
        paths.stat_path(versions, context.request.target)
    except paths.PathError:
        pass  # 看不见——**这正是预期**：它可能是墓碑
    else:
        raise paths.PathError(
            "not_deleted",
            f"{context.request.target} 看得见，没有被删；没有需要恢复的东西。",
        )
    try:
        result = context.workspace.restore_path(
            context.request.target, base_snapshot=context.base_snapshot
        )
    except NotDeleted as exc:
        # 既看不见、又不是墓碑：这条路径从来就没有过。
        raise paths.PathError("path_not_found", str(exc)) from exc
    return HandlerResult(
        detail=f"restore_path {result.path} ({result.blob})",
        artifact=result.blob,
        cost=0,
        mutation=tools.Mutation(
            path=result.path,
            arguments=context.request.arguments,
            before="",
            after=context.workspace.store.get(result.blob).data.decode(
                "utf-8", errors="replace"
            ),
            # 恢复之前这条路径**看不见**（墓碑），所以"改之前没有它"。
            existed=False,
            before_blob=None,
            after_blob=result.blob,
        ),
    )


def _handle_move(context: HandlerContext) -> HandlerResult:
    """`move_path <path> <to>`：**不覆盖**（`mv` 的默认语义），源与目标同时生效。

    `workspace.rename` 只搬版本表里的指针，不复制字节——内容寻址的好处之一。
    一次写入、一个新快照：不会出现"删了源、还没写目标"的中间态。

    **先看源是什么**：`workspace.rename` 在源不存在时会抛 `UnknownPath`，那会
    落到通用失败路径、没有机器可读的码。这里先 `stat_path`，让"没有这个文件"
    与"它是目录"各自有话说。
    """
    versions = _versions_at(context)
    source_entry = paths.stat_path(versions, context.request.target)
    if source_entry.kind == "dir":
        raise paths.PathError(
            "source_is_dir",
            f"{source_entry.path} 是目录（投影出来的前缀）；移动只认文件。",
        )
    destination = context.argument("to")
    if not destination:
        raise paths.PathError("path_not_found", "目标地址不能为空。")
    renamed = context.workspace.rename(
        context.request.target,
        destination,
        base_snapshot=context.base_snapshot,
        expected_blob=context.request.expected_blob,
        overwrite=False,
    )
    return HandlerResult(
        detail=f"move {renamed.path} -> {renamed.to} ({renamed.blob})",
        artifact=renamed.blob,
        cost=0,
        replay=replay.replay_of_move(
            renamed.path,
            renamed.to,
            base=context.base_snapshot,
            final=renamed.snapshot_id,
        ),
        mutation=tools.Mutation(
            path=renamed.path,
            arguments=context.request.arguments,
            before=context.workspace.store.get(renamed.blob).data.decode(
                "utf-8", errors="replace"
            ),
            # 搬走之后源名字看不见了（与删除一样是墓碑语义）。
            after="",
            existed=True,
            before_blob=renamed.blob,
            after_blob=None,
        ),
    )


def _handle_copy(context: HandlerContext) -> HandlerResult:
    """`copy_path <path> <to>`：**目标可以已存在**（复制过去覆盖是常规用法）。

    与 `move` 的差别只有一条：源留在原处。所以走两步——读出源在拍初快照里的
    内容，再走与 `write` **同一个** CAS 写到目标。仍然是一次写入。

    **源不存在就是 `path_not_found`。** 不能拿 `_edit_source` 的"空文件兜底"
    来复制：那会把 `copy_path nope.md x.md` 变成"创建一个空文件"，而调用方
    以为自己复制失败了——正是 04 §5 说的"一半的事实比没有更糟"。
    """
    destination = context.argument("to")
    if not destination:
        raise paths.PathError("path_not_found", "目标地址不能为空。")
    versions = _versions_at(context)
    try:
        target = paths.stat_path(versions, destination)
    except paths.PathError:
        target = None
    if target is not None and target.kind == "dir":
        raise paths.PathError(
            "target_is_dir",
            f"{target.path} 是目录（由文件投影出来的前缀），不能当文件目标。",
        )
    source_entry = paths.stat_path(versions, context.request.target)
    if source_entry.kind == "dir":
        raise paths.PathError(
            "source_is_dir",
            f"{source_entry.path} 是目录（投影出来的前缀）；复制只认文件，"
            "递归复制还没设计。",
        )
    data = context.workspace.store.get(source_entry.blob or "").data
    result = context.workspace.write(
        destination,
        data,
        base_snapshot=context.base_snapshot,
        expected_blob=None if target is None else target.blob,
    )
    return HandlerResult(
        detail=(
            f"copy {context.request.target} -> {result.path} ({result.blob}"
            f"{'' if result.changed else '；内容未变'})"
        ),
        # **不回传字节**：复制不是读。把整份内容塞进 `data` 会让"复制"变成一条
        # 绕过读入口的取正文旁路（H5 挡的是读，不是复制）。要内容就 `read`。
        artifact=result.blob,
        cost=0,
        replay=replay.replay_of_copy(
            context.request.target,
            result.path,
            base=context.base_snapshot,
            final=result.snapshot_id,
        ),
        mutation=(
            tools.Mutation(
                path=context.request.target,
                arguments=context.request.arguments,
                # 源没变：复制改的是**目标**，所以逆元需要的是目标之前的内容。
                before=data.decode("utf-8", errors="replace"),
                after=data.decode("utf-8", errors="replace"),
                existed=True,
                destination_before=(
                    None
                    if target is None
                    else context.workspace.store.get(
                        target.blob or ""
                    ).data.decode("utf-8", errors="replace")
                ),
                destination_before_blob=None if target is None else target.blob,
            )
            if result.changed
            else None
        ),
    )


def _handle_write_blob(context: HandlerContext) -> HandlerResult:
    """`write_blob <path> <blob>`：把对象库里已有的内容写到路径。

    **这是逆元用的容器**（用户 2026-11-03：「多指令选择一个容器包起来」）：一段正文
    同时含 `"` 与 `'` 时引号串装不下，但内容地址是十六进制，永远写得进一条命令。

    与 `copy_path` 同一类形状：**不回传字节**（那是读入口的事），走写权限 +
    目标路径的授权。CAS 基线仍是拍初的 `expected_blob`。
    """
    blob_id = context.argument("blob")
    if not context.workspace.store.has(blob_id):
        raise paths.PathError("path_not_found", f"对象库里没有 {blob_id}。")
    data = context.workspace.store.get(blob_id).data
    before = _text_at(context)
    before_blob = _blob_at(context)
    result = context.workspace.write(
        context.request.target,
        data,
        base_snapshot=context.base_snapshot,
        expected_blob=context.request.expected_blob,
    )
    return HandlerResult(
        detail=(
            f"write_blob {result.path} <- {blob_id} ({result.blob}"
            f"{'' if result.changed else '；内容未变'})"
        ),
        artifact=result.blob,
        cost=0,
        mutation=(
            tools.Mutation(
                path=result.path,
                arguments=context.request.arguments,
                before=before or "",
                after=data.decode("utf-8", errors="replace"),
                existed=before is not None,
                before_blob=before_blob,
                after_blob=result.blob,
            )
            if result.changed
            else None
        ),
    )


def _handle_append(context: HandlerContext) -> HandlerResult:
    """`append <path> "<text>"`：把正文接到文件末尾。

    空文件 / 不存在 → 等价于 write；已有内容 → 直接拼接（不插额外换行：
    换行由调用方写进正文）。CAS 基线仍是拍初的 expected_blob。
    """
    chunk = context.argument("data")
    existing = _text_at(context)
    before_blob = _blob_at(context)
    before = existing or ""
    combined = before + chunk
    normalized = editing.normalize_newlines(combined.encode("utf-8"))
    result = context.workspace.write(
        context.request.target,
        normalized,
        base_snapshot=context.base_snapshot,
        expected_blob=context.request.expected_blob,
    )
    return HandlerResult(
        detail=(
            f"append {result.path} -> {result.blob} "
            f"(+{len(chunk)} chars；"
            f"{'changed' if result.changed else 'unchanged'})"
        ),
        artifact=result.blob,
        cost=0,
        replay=replay.replay_of_write(
            result.path,
            before=before,
            after=normalized.decode("utf-8", errors="replace"),
            base=context.base_snapshot,
            final=result.snapshot_id,
        ),
        mutation=(
            tools.Mutation(
                path=result.path,
                arguments=context.request.arguments,
                before=before,
                after=normalized.decode("utf-8", errors="replace"),
                existed=existing is not None,
                before_blob=before_blob,
                after_blob=result.blob,
            )
            if result.changed
            else None
        ),
    )
