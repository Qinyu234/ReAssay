"""MyAgi kernel v0：可运行的语义内核。

这不是完整框架，是 02 §7 生长顺序第 1、2 步的最小实现：

- 统一请求信封与来源记录；
- 显式 grant（默认拒绝），目标不是授权；
- 内容寻址、版本化快照、CAS 写入；
- pending / succeeded / failed 动作三态；
- 执行事实与核验事实分开；
- 成本先报价、预算先预留。

**留白**：授权策略、语义核验、评分、bootstrap、time travel、TUI。
详见 `docs/03-kernel.md`。
"""

from __future__ import annotations

from .actions import (
    Action,
    ActionJournal,
    ActionState,
    DuplicateAction,
    IllegalTransition,
    UnknownAction,
)
from .budget import (
    BudgetExceeded,
    BudgetLedger,
    Quote,
    QuoteViolated,
    Reservation,
    UnpricedCall,
)
from .contracts import (
    ConfigStatus,
    Eval,
    EvalCriterion,
    EvaluationContract,
    EvaluationUndecided,
    Goal,
    GoalEvalMap,
    IntentConfig,
    ObjectiveRewrite,
    OptimizationRun,
    Policy,
)
from .evidence import (
    ArtifactVerifier,
    Evidence,
    EvidenceKind,
    IndependenceViolation,
    SemanticVerificationUndecided,
    SemanticVerifier,
    Verification,
    VerificationStatus,
)
from .facts import Fact, FactChainBroken, FactKind, FactLog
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
from .objects import (
    Blob,
    MemoryObjectStore,
    ObjectCorruption,
    ObjectStore,
    UnknownObject,
    git_blob_id,
)
from .persist import (
    LooseObjectStore,
    PersistentActionJournal,
    PersistentFactLog,
    SnapshotLog,
    SnapshotLogError,
    open_kernel,
)
from .session import (
    ActionPending,
    Handler,
    HandlerContext,
    HandlerResult,
    Kernel,
    Refusal,
    Request,
    Result,
    ResultStatus,
    Source,
)
from .state import (
    Change,
    ChangeKind,
    OutOfScope,
    ReadResult,
    SnapshotDiff,
    StaleSnapshot,
    StateSnapshot,
    Superseded,
    UnknownPath,
    Version,
    VersionedWorkspace,
    WriteResult,
)
from .timeline import StatePaths, Timeline, TimelineSummary
from .trace import InvalidTraceContext, TraceContext

__all__ = [
    "Action",
    "ActionJournal",
    "ActionPending",
    "ActionState",
    "ArtifactVerifier",
    "Blob",
    "BudgetExceeded",
    "BudgetLedger",
    "Capability",
    "CapabilityRegistry",
    "Change",
    "ChangeKind",
    "ConfigStatus",
    "Denial",
    "Denied",
    "DuplicateAction",
    "Eval",
    "EvalCriterion",
    "EvaluationContract",
    "EvaluationUndecided",
    "Evidence",
    "EvidenceKind",
    "Fact",
    "FactChainBroken",
    "FactKind",
    "FactLog",
    "Goal",
    "GoalEvalMap",
    "Grant",
    "GrantLedger",
    "Handler",
    "HandlerContext",
    "HandlerResult",
    "IllegalTransition",
    "IndependenceViolation",
    "IntentConfig",
    "InvalidGrant",
    "InvalidTraceContext",
    "Kernel",
    "LooseObjectStore",
    "MemoryObjectStore",
    "ObjectCorruption",
    "ObjectStore",
    "ObjectiveRewrite",
    "OptimizationRun",
    "OutOfScope",
    "PersistentActionJournal",
    "PersistentFactLog",
    "Policy",
    "Quote",
    "QuoteViolated",
    "ReadResult",
    "Refusal",
    "Request",
    "Reservation",
    "Result",
    "ResultStatus",
    "SemanticVerificationUndecided",
    "SemanticVerifier",
    "SnapshotDiff",
    "SnapshotLog",
    "SnapshotLogError",
    "Source",
    "StaleSnapshot",
    "StatePaths",
    "StateSnapshot",
    "Superseded",
    "Timeline",
    "TimelineSummary",
    "TraceContext",
    "UnknownAction",
    "UnknownCapability",
    "UnknownObject",
    "UnknownPath",
    "UnpricedCall",
    "Verification",
    "VerificationStatus",
    "Version",
    "VersionedWorkspace",
    "WriteResult",
    "git_blob_id",
    "open_kernel",
]
