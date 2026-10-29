"""time travel 语义编排：**指认 → fork → 撤销**。

设计见 `docs/04-design.md` §4。这里把已经落地的零件接成一条可验证的
最小路径：

```text
commit(snapshot)  → git tree/commit（权威指针）
                  → snapshot JSONL（本地索引）
                  → PG snapshots（查询镜像，可选）

fork(snapshot)    → git worktree add --detach

undo(current)     → 新快照恢复父快照的内容（不移动链头、不删历史）
                  → 再 commit 成新的 commit
```

**没有假装实现的部分**：重算（依赖 provider 与 batch invariance）、
补偿执行（需要真实外部副作用）、冲突仲裁（`暂停 + 双方审计` 的编排）。
撤销只做本地状态；外部副作用的逆元执行仍走 L4 的授权与补偿路径。
"""

from __future__ import annotations

from datetime import datetime, timezone
from pathlib import Path
from typing import Callable

from .git_history import GitHistory
from .ledger_pg import PgSnapshotIndex
from .objects import ObjectStore
from .persist import SnapshotLog
from .state import StateError, StateSnapshot, VersionedWorkspace

__all__ = ["TimeTravel", "TimeTravelError", "UndoRejected"]


class TimeTravelError(StateError):
    """time travel 编排错误。"""


class UndoRejected(TimeTravelError):
    """撤销只能作用于当前快照；历史分叉要先 fork。"""


class TimeTravel:
    """把工作区、快照链、git 存史与 PG 索引接起来。"""

    def __init__(
        self,
        *,
        workspace: VersionedWorkspace,
        snapshots: SnapshotLog,
        git: GitHistory,
        store: ObjectStore | None = None,
        pg_snapshots: PgSnapshotIndex | None = None,
        clock: Callable[[], float] | None = None,
    ) -> None:
        self._workspace = workspace
        self._snapshots = snapshots
        self._git = git
        self._store = store if store is not None else workspace.store
        self._pg = pg_snapshots
        self._clock: Callable[[], float] = (
            clock if clock is not None else lambda: datetime.now(
                timezone.utc
            ).timestamp()
        )

    @classmethod
    def open(
        cls,
        *,
        state_dir: str | Path,
        paths: tuple[str, ...],
        pg_snapshots: PgSnapshotIndex | None = None,
        clock: Callable[[], float] | None = None,
        message: str = "initial",
    ) -> TimeTravel:
        """打开一个状态目录：**git 对象库就是工作区对象库**。

        布局：``<state>/repo`` 是 git 仓库，``<state>/snapshots.jsonl``
        是本地派生索引。没有第二份 ``objects/``，避免两个对象库漂移。
        """
        from .persist import LooseObjectStore  # noqa: PLC0415

        root = Path(state_dir)
        root.mkdir(parents=True, exist_ok=True)
        git = GitHistory(root / "repo")
        store = LooseObjectStore(git.objects_dir)
        snapshots = SnapshotLog(root / "snapshots.jsonl")
        workspace = snapshots.restore(paths=paths, store=store)
        travel = cls(
            workspace=workspace,
            snapshots=snapshots,
            git=git,
            store=store,
            pg_snapshots=pg_snapshots,
            clock=clock,
        )
        travel.commit(message=message)
        return travel

    @property
    def workspace(self) -> VersionedWorkspace:
        return self._workspace

    @property
    def git(self) -> GitHistory:
        return self._git

    @property
    def snapshots(self) -> SnapshotLog:
        return self._snapshots

    def commit(
        self,
        snapshot: StateSnapshot | None = None,
        *,
        message: str = "",
        at: float | None = None,
    ) -> str:
        """先写 git commit，再写本地/PG 索引。**返回 commit id。**"""
        target = snapshot if snapshot is not None else self._workspace.current
        moment = self._clock() if at is None else at
        commit_id = self._git.commit_snapshot(
            target, store=self._store, at=moment, message=message
        )
        # 崩溃点：commit 已写、索引没写。commit 是权威指针，索引可重建。
        self._snapshots.append(target)
        if self._pg is not None:
            self._pg.record(
                target,
                commit_id=commit_id,
                at=_as_datetime(moment),
            )
        return commit_id

    def commit_current(self, *, message: str = "", at: float | None = None) -> str:
        return self.commit(message=message, at=at)

    def fork(self, snapshot_id: str, destination: str | Path) -> Path:
        """从历史快照开独立工作区。**不复制对象库。**"""
        return self._git.fork(snapshot_id, destination)

    def undo(self, snapshot_id: str | None = None) -> StateSnapshot:
        """撤销当前快照这一条写入。**历史只作废不删除。**

        只允许撤销当前快照：撤销历史中间节点会与后续写入冲突，应该先
        `fork` 到独立工作区再处理（01 §6.2 冲突 = 暂停 + 双方审计）。
        """
        current = self._workspace.current
        target_id = current.snapshot_id if snapshot_id is None else snapshot_id
        if target_id != current.snapshot_id:
            raise UndoRejected(
                f"只能撤销当前快照 {current.snapshot_id}；"
                f"{target_id} 不是链头。先 fork 再处理。"
            )
        if current.parent is None:
            raise UndoRejected("初始快照没有可撤销的父快照。")
        snapshot = self._workspace.rewind_to(current.parent)
        self.commit(snapshot, message="undo")
        return snapshot

    def history(self) -> tuple[StateSnapshot, ...]:
        return self._workspace.history()

    def commit_for(self, snapshot_id: str) -> str | None:
        return self._git.commit_for(snapshot_id)


def _as_datetime(moment: float) -> datetime:
    return datetime.fromtimestamp(moment, tz=timezone.utc)
