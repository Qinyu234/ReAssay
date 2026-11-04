"""只读时间线：**把快照链、动作台账、事实链拼起来看。**

这一层没有判定，也没有写入。它只回答"现在在哪、经过了哪些状态、
哪些动作还没收敛、最近发生了什么"。前端只是它的一个消费方；
交互形态仍未定，所以这里先不造界面。
"""

from __future__ import annotations

from dataclasses import dataclass
from pathlib import Path

from .actions import Action, ActionJournal
from .facts import Fact, FactLog
from .persist import (
    LooseObjectStore,
    PersistentActionJournal,
    PersistentFactLog,
    SnapshotLog,
)
from .state import (
    StateSnapshot,
    SnapshotDiff,
    UnknownPath,
    VersionedWorkspace,
)

__all__ = ["StatePaths", "Timeline", "TimelineSummary"]


@dataclass(frozen=True, slots=True)
class StatePaths:
    """一个状态目录的固定布局。**文件名是契约，不随调用方改。**"""

    root: Path

    def __init__(self, root: str | Path) -> None:
        object.__setattr__(self, "root", Path(root))

    @property
    def objects(self) -> Path:
        return self.root / "objects"

    @property
    def snapshots(self) -> Path:
        return self.root / "snapshots.jsonl"

    @property
    def facts(self) -> Path:
        return self.root / "facts.jsonl"

    @property
    def actions(self) -> Path:
        return self.root / "actions.jsonl"

    @property
    def tasks(self) -> Path:
        return self.root / "tasks.jsonl"

    @property
    def forward(self) -> Path:
        """**forward 表**：每一行是一条改世界的指令（发生了什么）。"""
        return self.root / "forward.jsonl"

    @property
    def reverse(self) -> Path:
        """**reverse 表**：与 forward 同 `action_id` 的逆指令（怎么撤回去）。"""
        return self.root / "reverse.jsonl"

    @property
    def approvals(self) -> Path:
        """**待批准队列**：请求 / 决定 / 消费，三个事件只追加（2026-11-03）。"""
        return self.root / "approvals.jsonl"

    @property
    def ticks(self) -> Path:
        """**拍号**。一棵 fork 的拍号从 0 起，所以这是每棵树自己的文件
        （[00-product](../docs/00-product.md) §10.2）。"""
        return self.root / "ticks.jsonl"


@dataclass(frozen=True, slots=True)
class TimelineSummary:
    current: str
    snapshots: int
    pending: int
    facts: int
    paths: tuple[str, ...]


@dataclass(frozen=True, slots=True)
class Timeline:
    """只读视图。**不创建、不追加、不修改任何文件。**"""

    workspace: VersionedWorkspace
    actions: ActionJournal
    facts: FactLog

    @classmethod
    def open(cls, *, state_dir: str | Path, paths: tuple[str, ...]) -> Timeline:
        layout = StatePaths(state_dir)
        store = LooseObjectStore(layout.objects)
        workspace = SnapshotLog(layout.snapshots).restore(
            paths=paths, store=store
        )
        actions = (
            PersistentActionJournal(layout.actions)
            if layout.actions.exists()
            else ActionJournal()
        )
        facts = (
            PersistentFactLog(layout.facts)
            if layout.facts.exists()
            else FactLog()
        )
        return cls(workspace=workspace, actions=actions, facts=facts)

    @property
    def current(self) -> StateSnapshot:
        return self.workspace.current

    def history(self) -> tuple[StateSnapshot, ...]:
        return self.workspace.history()

    def diff(self, before: str, after: str) -> SnapshotDiff:
        return self.workspace.diff(before, after)

    def latest_diff(self) -> SnapshotDiff | None:
        history = self.history()
        if len(history) < 2:
            return None
        return self.diff(
            history[-2].snapshot_id, history[-1].snapshot_id
        )

    def read(self, snapshot_id: str, path: str) -> bytes:
        return self.workspace.read(path, snapshot_id=snapshot_id).data

    def pending(self) -> tuple[Action, ...]:
        return self.actions.pending()

    def recent_facts(self, limit: int = 20) -> tuple[Fact, ...]:
        if limit < 0:
            raise ValueError("limit 不能为负。")
        facts = self.facts.entries()
        return facts[-limit:] if limit else ()

    def summary(self) -> TimelineSummary:
        current = self.current
        return TimelineSummary(
            current=current.snapshot_id,
            snapshots=len(self.history()),
            pending=len(self.pending()),
            facts=len(self.facts),
            paths=current.paths,
        )

    def snapshot(self, snapshot_id: str) -> StateSnapshot:
        try:
            return self.workspace.snapshot(snapshot_id)
        except UnknownPath as exc:
            raise UnknownPath(f"没有快照 {snapshot_id}。") from exc

    # ------------------------------------------------------------- 按时间定位

    def snapshot_at(self, at: float) -> StateSnapshot:
        """那个时刻**世界是什么样**。见 `VersionedWorkspace.at_time`。"""
        return self.workspace.at_time(at)

    def snapshots_between(
        self, since: float | None = None, until: float | None = None
    ) -> tuple[StateSnapshot, ...]:
        """时间窗里的快照。**两端都含。**"""
        return self.workspace.moments(since=since, until=until)

    def locate(self, snapshot_id: str) -> float | None:
        """一条快照的时间。**反向换算**：有了 id 想知道"什么时候"。

        旧记录没有时间戳，给 `None`——不编一个出来。
        """
        return self.snapshot(snapshot_id).at
