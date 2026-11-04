"""持久化：**git 兼容的对象库 + 快照链 + 事实文件**。

这一层只解决"进程重启后还能不能指认同一段历史"，不解决并发与崩溃事务。

- `LooseObjectStore`：按 git loose object 格式落盘（`objects/ab/cdef…`，
  zlib 压缩，`blob <len>\\0` 头）。同一地址不会写第二份不同内容；
- `SnapshotLog`：快照链 JSONL。加载时重算快照 id 与父链，不信任文件里的值；
- `PersistentFactLog`：事实链 JSONL。每追加一条就落盘并 fsync；加载时验链。

**已知边界：** 写快照与写事实不是原子操作。崩溃可能留下"状态前进了、事实没写"
或反之。崩溃恢复/对账不在这一版；这里只保证**已落盘的内容可验证**。
"""

from __future__ import annotations

import json
import os
import tempfile
import zlib
from pathlib import Path
from typing import TYPE_CHECKING, Callable

from .actions import Action, ActionJournal, ActionState
from .approvals import ApprovalLog as _ApprovalLog
from .budget import BudgetLedger
from .evidence import Verifier
from .facts import Fact, FactKind, FactLog

if TYPE_CHECKING:
    from .secrets import SecretScope
from .objects import (
    Blob,
    ObjectCorruption,
    ObjectStore,
    UnknownObject,
    git_blob_id,
)
from .session import Kernel
from .state import StateError, StateSnapshot, VersionedWorkspace

__all__ = [
    "LooseObjectStore",
    "SnapshotLog",
    "SnapshotLogError",
    "PersistentFactLog",
    "PersistentActionJournal",
    "open_kernel",
]


class SnapshotLogError(Exception):
    """快照链不合法（序号、父链、id 或对象缺失）。"""


class LooseObjectStore:
    """git loose object 格式的只增对象库。

    `objects_dir` 通常是 `<repo>/.git/objects`。兼容 `git cat-file`。
    """

    def __init__(self, objects_dir: str | Path) -> None:
        self._root = Path(objects_dir)

    @classmethod
    def at_git_dir(cls, git_dir: str | Path) -> LooseObjectStore:
        return cls(Path(git_dir) / "objects")

    @property
    def root(self) -> Path:
        return self._root

    def put(self, data: bytes) -> Blob:
        blob_id = git_blob_id(data)
        path = self._path(blob_id)
        if path.exists():
            existing = self.get(blob_id)
            if existing.data != data:
                raise ObjectCorruption(
                    f"地址 {blob_id} 已存在且内容不同——对象库被改坏了。"
                )
            return existing

        payload = b"blob " + str(len(data)).encode("ascii") + b"\0" + data
        compressed = zlib.compress(payload)
        path.parent.mkdir(parents=True, exist_ok=True)
        fd, tmp_name = tempfile.mkstemp(
            dir=str(path.parent), prefix=blob_id[:8], suffix=".tmp"
        )
        try:
            with os.fdopen(fd, "wb") as handle:
                handle.write(compressed)
                handle.flush()
                os.fsync(handle.fileno())
            os.replace(tmp_name, path)
        except BaseException:
            if os.path.exists(tmp_name):
                os.unlink(tmp_name)
            raise
        return Blob(blob_id=blob_id, data=data)

    def get(self, blob_id: str) -> Blob:
        self._validate_id(blob_id)
        path = self._path(blob_id)
        if not path.exists():
            raise UnknownObject(f"没有地址为 {blob_id} 的对象。")
        try:
            raw = zlib.decompress(path.read_bytes())
        except zlib.error as exc:
            raise ObjectCorruption(
                f"对象 {blob_id} 不是合法的 zlib 数据。"
            ) from exc
        header, separator, body = raw.partition(b"\0")
        if not separator:
            raise ObjectCorruption(f"对象 {blob_id} 缺少头部终止符。")
        parts = header.split(b" ")
        if len(parts) != 2 or parts[0] != b"blob":
            raise ObjectCorruption(f"对象 {blob_id} 的头部不是 git blob。")
        try:
            declared_length = int(parts[1])
        except ValueError as exc:
            raise ObjectCorruption(f"对象 {blob_id} 的长度不是整数。") from exc
        if declared_length != len(body):
            raise ObjectCorruption(
                f"对象 {blob_id} 声明 {declared_length} 字节，实际 {len(body)}。"
            )
        if git_blob_id(body) != blob_id:
            raise ObjectCorruption(
                f"对象 {blob_id} 的内容哈希与地址不符。"
            )
        return Blob(blob_id=blob_id, data=body)

    def has(self, blob_id: str) -> bool:
        try:
            self._validate_id(blob_id)
        except ObjectCorruption:
            return False
        return self._path(blob_id).exists()

    def _path(self, blob_id: str) -> Path:
        return self._root / blob_id[:2] / blob_id[2:]

    @staticmethod
    def _validate_id(blob_id: str) -> None:
        if len(blob_id) != 40 or any(
            char not in "0123456789abcdef" for char in blob_id
        ):
            raise ObjectCorruption(f"不是合法的 git blob id：{blob_id!r}。")


class SnapshotLog:
    """快照链 JSONL。**每条快照一行；加载时验链。**"""

    def __init__(self, path: str | Path) -> None:
        self._path = Path(path)
        self._last: StateSnapshot | None = None
        self._loaded = False

    @property
    def path(self) -> Path:
        return self._path

    def append(self, snapshot: StateSnapshot) -> None:
        """追加一条快照。**重复 id 幂等；乱序或断链直接拒绝。**

        空文件的第一条由**调用方**决定：父线用 `ensure`（从 `ordinal 0`），
        fork 用 `anchor`（从分叉点）。这里对空文件保持父线语义——
        **fork 链头只能经 `anchor` 写入**，`append` 不做第二种解释。
        """
        last = self._current_last()
        if last is None:
            if snapshot.ordinal != 0 or snapshot.parent is not None:
                raise SnapshotLogError(
                    "空快照链只能从 ordinal 0、无父快照开始"
                    "（fork 链头请用 anchor）。"
                )
        else:
            if snapshot.snapshot_id == last.snapshot_id:
                return
            if snapshot.ordinal <= last.ordinal:
                raise SnapshotLogError(
                    f"快照序号 {snapshot.ordinal} 不大于上一条 {last.ordinal}。"
                )
            if snapshot.parent != last.snapshot_id:
                raise SnapshotLogError(
                    f"快照 {snapshot.snapshot_id} 的父快照不是 {last.snapshot_id}。"
                )
        self._path.parent.mkdir(parents=True, exist_ok=True)
        line = json.dumps(
            snapshot.to_json(),
            sort_keys=True,
            ensure_ascii=False,
            separators=(",", ":"),
        )
        with self._path.open("a", encoding="utf-8") as handle:
            handle.write(line + "\n")
            handle.flush()
            os.fsync(handle.fileno())
        self._last = snapshot

    def ensure(self, snapshot: StateSnapshot) -> None:
        """文件不存在或为空时，把当前快照作为链头。"""
        if not self._path.exists() or self._path.stat().st_size == 0:
            self.append(snapshot)

    def anchor(self, snapshot: StateSnapshot) -> None:
        """把**分叉点**写成一条 fork 链的第一行。**只给 fork 用。**

        父线的链从 `ordinal 0` 起（`append` 硬性要求），fork 的链没有 0..k-1
        那一段——它由 manifest 引用。所以 fork 链的头是"从第 k 条继续"，
        校验规则因此是：**第一条可以是任意 ordinal 的快照**，之后仍必须逐条相接。

        不放松 `append` 的任何一条：这里只处理"空文件 + 一条非零序号的链头"，
        其余仍走 `append`。「fork 不复制父线全量」就是靠它成立的
        （[00-product](../docs/00-product.md) §10.4）。
        """
        if self._path.exists() and self._path.stat().st_size > 0:
            raise SnapshotLogError(
                "anchor 只能写进空的 fork 链；已有内容请用 append。"
            )
        self._path.parent.mkdir(parents=True, exist_ok=True)
        line = json.dumps(
            snapshot.to_json(),
            sort_keys=True,
            ensure_ascii=False,
            separators=(",", ":"),
        )
        with self._path.open("a", encoding="utf-8") as handle:
            handle.write(line + "\n")
            handle.flush()
            os.fsync(handle.fileno())
        self._last = snapshot
        # **必须置 `_loaded`**：不然下一次 `append` 会重新从文件里读，把刚写的
        # 锚点当成"链头"，再对它做一次 `parent is None` 的校验而失败。
        self._loaded = True

    def load(self) -> tuple[StateSnapshot, ...]:
        """读出整条链。**父线从 0 起连续；fork 链从它的锚点起连续。**

        校验规则只有一条：**序号逐条 +1、父快照逐条相接**。起点由文件自己决定——
        父线的第一条是 `ordinal 0` 的空快照，fork 的第一条是分叉点（`anchor`）。
        这条规则比原来的"必须从 0 起"更宽，但**不更松**：链的连续性照样验，
        只是**链头**允许不是 0——否则 fork 必须把父线 0..k-1 抄一份，
        而那正是 [00-product](../docs/00-product.md) §10.4 明确不做的。
        """
        if not self._path.exists():
            self._last = None
            self._loaded = True
            return ()
        snapshots: list[StateSnapshot] = []
        previous: str | None = None
        expected: int | None = None
        with self._path.open("r", encoding="utf-8") as handle:
            for lineno, raw in enumerate(handle, 1):
                line = raw.strip()
                if not line:
                    continue
                try:
                    row = json.loads(line)
                except json.JSONDecodeError as exc:
                    raise SnapshotLogError(
                        f"{self._path}:{lineno} 不是合法 JSON：{exc}"
                    ) from exc
                if not isinstance(row, dict):
                    raise SnapshotLogError(
                        f"{self._path}:{lineno} 不是 JSON 对象。"
                    )
                try:
                    snapshot = StateSnapshot.from_json(row)
                except (KeyError, TypeError, ValueError) as exc:
                    raise SnapshotLogError(
                        f"{self._path}:{lineno} 快照不合法：{exc}"
                    ) from exc
                if expected is None:
                    expected = snapshot.ordinal
                if snapshot.ordinal != expected:
                    raise SnapshotLogError(
                        f"{self._path}:{lineno} 序号应为 {expected}，"
                        f"实际 {snapshot.ordinal}。"
                    )
                if snapshot.parent != previous:
                    raise SnapshotLogError(
                        f"{self._path}:{lineno} 父快照应为 {previous}，"
                        f"实际 {snapshot.parent}。"
                    )
                snapshots.append(snapshot)
                previous = snapshot.snapshot_id
                expected += 1
        self._last = snapshots[-1] if snapshots else None
        self._loaded = True
        return tuple(snapshots)

    def latest(self) -> StateSnapshot | None:
        return self._current_last()

    def _current_last(self) -> StateSnapshot | None:
        if not self._loaded:
            self.load()
        return self._last

    def restore(
        self,
        *,
        paths: tuple[str, ...],
        store: ObjectStore,
        clock: Callable[[], float] | None = None,
    ) -> VersionedWorkspace:
        """从链恢复工作区。`store` 必须是 `ObjectStore`。"""
        try:
            return VersionedWorkspace.restore(
                paths=paths, store=store, snapshots=self.load(), clock=clock
            )
        except StateError as exc:
            raise SnapshotLogError(str(exc)) from exc


class PersistentFactLog(FactLog):
    """事实链文件。**追加即落盘；加载即验链。**"""

    def __init__(self, path: str | Path) -> None:
        super().__init__()
        self._path = Path(path)
        if not self._path.exists() or self._path.stat().st_size == 0:
            return
        with self._path.open("r", encoding="utf-8") as handle:
            for lineno, raw in enumerate(handle, 1):
                line = raw.strip()
                if not line:
                    continue
                try:
                    row = json.loads(line)
                except json.JSONDecodeError as exc:
                    raise ValueError(
                        f"{self._path}:{lineno} 不是合法 JSON：{exc}"
                    ) from exc
                if not isinstance(row, dict):
                    raise ValueError(f"{self._path}:{lineno} 不是 JSON 对象。")
                self._facts.append(Fact.from_json(row))
        try:
            self.verify()
        except Exception:
            self._facts.clear()
            raise

    @property
    def path(self) -> Path:
        return self._path

    def append(
        self,
        *,
        kind: FactKind,
        subject: str,
        snapshot: str,
        trace_id: str,
        payload: str,
        at: float,
        evidence: str | None = None,
    ) -> Fact:
        fact = super().append(
            kind=kind,
            subject=subject,
            snapshot=snapshot,
            trace_id=trace_id,
            payload=payload,
            at=at,
            evidence=evidence,
        )
        try:
            self._write(fact)
        except BaseException:
            self._facts.pop()
            raise
        return fact

    def _write(self, fact: Fact) -> None:
        self._path.parent.mkdir(parents=True, exist_ok=True)
        line = json.dumps(
            fact.to_json(),
            sort_keys=True,
            ensure_ascii=False,
            separators=(",", ":"),
        )
        with self._path.open("a", encoding="utf-8") as handle:
            handle.write(line + "\n")
            handle.flush()
            os.fsync(handle.fileno())


class PersistentActionJournal(ActionJournal):
    """动作台账文件。**每次状态转移都落盘；加载时重放并验转移。**

    这样 pending 不会因为进程重启而消失——它只会在重启后仍然可查询。
    """

    def __init__(self, path: str | Path) -> None:
        super().__init__()
        self._path = Path(path)
        if not self._path.exists() or self._path.stat().st_size == 0:
            return
        loaded: dict[str, Action] = {}
        with self._path.open("r", encoding="utf-8") as handle:
            for lineno, raw in enumerate(handle, 1):
                line = raw.strip()
                if not line:
                    continue
                try:
                    row = json.loads(line)
                except json.JSONDecodeError as exc:
                    raise ValueError(
                        f"{self._path}:{lineno} 不是合法 JSON：{exc}"
                    ) from exc
                if not isinstance(row, dict):
                    raise ValueError(f"{self._path}:{lineno} 不是 JSON 对象。")
                try:
                    action = Action.from_json(row)
                except (KeyError, TypeError, ValueError) as exc:
                    raise ValueError(
                        f"{self._path}:{lineno} 动作不合法：{exc}"
                    ) from exc
                previous = loaded.get(action.action_id)
                if previous is None:
                    if action.state is not ActionState.PENDING:
                        raise ValueError(
                            f"{self._path}:{lineno} 动作第一次出现必须 pending。"
                        )
                else:
                    _validate_transition(previous, action, line=lineno)
                loaded[action.action_id] = action
        self._actions = loaded

    @property
    def path(self) -> Path:
        return self._path

    def begin(
        self,
        *,
        action_id: str,
        capability: str,
        target: str,
        actor: str,
        trace_id: str,
        snapshot: str,
        now: float,
        attempt: int = 1,
    ) -> Action:
        action = super().begin(
            action_id=action_id,
            capability=capability,
            target=target,
            actor=actor,
            trace_id=trace_id,
            snapshot=snapshot,
            now=now,
            attempt=attempt,
        )
        try:
            self._append(action)
        except BaseException:
            del self._actions[action_id]
            raise
        return action

    def succeed(
        self,
        action_id: str,
        *,
        result: str,
        artifact: str | None = None,
        after: str | None = None,
        now: float,
    ) -> Action:
        previous = self.get(action_id)
        action = super().succeed(
            action_id, result=result, artifact=artifact, after=after, now=now
        )
        if action == previous:
            return action
        try:
            self._append(action)
        except BaseException:
            self._actions[action_id] = previous
            raise
        return action

    def fail(self, action_id: str, *, error: str, now: float) -> Action:
        previous = self.get(action_id)
        action = super().fail(action_id, error=error, now=now)
        if action == previous:
            return action
        try:
            self._append(action)
        except BaseException:
            self._actions[action_id] = previous
            raise
        return action

    def cancel(self, action_id: str, *, reason: str, now: float) -> Action:
        previous = self.get(action_id)
        action = super().cancel(action_id, reason=reason, now=now)
        if action == previous:
            return action
        try:
            self._append(action)
        except BaseException:
            self._actions[action_id] = previous
            raise
        return action

    def claim(
        self,
        action_id: str,
        *,
        owner: str,
        lease_seconds: float,
        now: float,
    ) -> Action:
        previous = self.get(action_id)
        action = super().claim(
            action_id, owner=owner, lease_seconds=lease_seconds, now=now
        )
        if action == previous:
            return action
        try:
            self._append(action)
        except BaseException:
            self._actions[action_id] = previous
            raise
        return action

    def release_lease(self, action_id: str, *, now: float) -> Action:
        previous = self.get(action_id)
        action = super().release_lease(action_id, now=now)
        if action == previous:
            return action
        try:
            self._append(action)
        except BaseException:
            self._actions[action_id] = previous
            raise
        return action

    def _append(self, action: Action) -> None:
        self._path.parent.mkdir(parents=True, exist_ok=True)
        line = json.dumps(
            action.to_json(),
            sort_keys=True,
            ensure_ascii=False,
            separators=(",", ":"),
        )
        with self._path.open("a", encoding="utf-8") as handle:
            handle.write(line + "\n")
            handle.flush()
            os.fsync(handle.fileno())


def _validate_transition(previous: Action, action: Action, *, line: int) -> None:
    immutable = ("action_id", "capability", "target", "actor", "trace_id", "snapshot")
    for field in immutable:
        if getattr(previous, field) != getattr(action, field):
            raise ValueError(
                f"动作日志第 {line} 行改了不可变字段 {field}。"
            )
    if action.attempt != previous.attempt or action.created_at != previous.created_at:
        raise ValueError(f"动作日志第 {line} 行改了创建信息。")
    if action.updated_at < previous.updated_at:
        raise ValueError(f"动作日志第 {line} 行时间倒退。")
    if previous.terminal:
        if action != previous:
            raise ValueError(
                f"动作日志第 {line} 行试图改写终态 {previous.action_id}。"
            )
        return
    if action.state is ActionState.PENDING:
        if action == previous:
            return
        cancelled = action.note is not None and action.note.startswith("cancelled:")
        lease_changed = (
            action.lease_until != previous.lease_until
            or action.lease_owner != previous.lease_owner
        )
        if not cancelled and not lease_changed:
            raise ValueError(
                f"动作日志第 {line} 行是 pending→pending，"
                "但既不是取消也不是租约变化。"
            )
        return
    if action.state is ActionState.SUCCEEDED and action.result is None:
        raise ValueError(f"动作日志第 {line} 行成功却没有结果。")
    if action.state is ActionState.FAILED and action.error is None:
        raise ValueError(f"动作日志第 {line} 行失败却没有错误。")
    if action.lease_until is not None or action.lease_owner is not None:
        raise ValueError(f"动作日志第 {line} 行终态仍带租约。")


def open_kernel(
    *,
    paths: tuple[str, ...],
    objects_dir: str | Path,
    snapshots_path: str | Path,
    facts_path: str | Path,
    actions_path: str | Path | None = None,
    forward_path: str | Path | None = None,
    reverse_path: str | Path | None = None,
    approvals_path: str | Path | None = None,
    snapshot_every_write: bool = False,
    replay: bool = False,
    budget: BudgetLedger | None = None,
    clock: Callable[[], float] | None = None,
    verifier: Verifier | None = None,
    secrets: SecretScope | None = None,
) -> tuple[Kernel, SnapshotLog]:
    """打开/创建一个持久化内核。

    返回 `(kernel, snapshot_log)`。

    ## 三本记录，各管一件事（2026-11-03）

    | 文件 | 是什么 | 什么时候写 |
    |---|---|---|
    | `forward.jsonl` | **发生了什么**：指令原文 + 变更前后快照 | 每次成功的写 |
    | `reverse.jsonl` | **怎么撤回去**：执行时构造的逆指令 | 与 forward 同一刻、同一个 `action_id` |
    | `snapshots.jsonl` | 完整状态拷贝（**可选**） | **不是每步**：`snapshot_every_write=True` 才逐写落盘 |

    用户 2026-11-03：「是记录 forward 和 reverse 两张表」「snapshot 功能保留，
    但不是每一步必须储存」。所以默认**不**逐写落快照：两张指令表是主路径，
    快照只是可选的检查点/加速器（`Gateway.checkpoint` / `TimeTravel.commit`
    照旧可用）。

    **WAL 不是 git checkpoint**：git commit 是全量快照链，按 checkpoint 批量写，
    不能每次心跳都提交。
    """
    from .commands import CommandLog, JSONLCommandLog  # noqa: PLC0415
    from .secrets import SecretScope as _SecretScope  # noqa: PLC0415

    store = LooseObjectStore(objects_dir)
    log = SnapshotLog(snapshots_path)
    # **时钟一路传进去**：快照的 `at` 由工作区在抬高 `ordinal` 的那一下取，
    # 所以它必须和内核记账用的是**同一个时钟**，否则"快照的时间"与"执行的时间"
    # 会来自两个不同的表。
    workspace = log.restore(paths=paths, store=store, clock=clock)
    facts = PersistentFactLog(facts_path)
    journal = (
        PersistentActionJournal(actions_path)
        if actions_path is not None
        else None
    )
    commands: CommandLog = (
        JSONLCommandLog(forward_path, reverse_path)
        if forward_path is not None and reverse_path is not None
        else CommandLog()
    )
    kernel = Kernel(
        workspace,
        budget=budget,
        clock=clock,
        verifier=verifier,
        facts=facts,
        journal=journal,
        secrets=secrets if secrets is not None else _SecretScope.empty(),
        commands=commands,
        approvals=(
            _ApprovalLog(Path(approvals_path))
            if approvals_path is not None
            else None
        ),
        # **快照默认不逐写落盘**（用户 2026-11-03）：它是可选检查点，不是主路径。
        persist_snapshot=log.append if snapshot_every_write else None,
    )
    log.ensure(workspace.current)
    # **重建**：从最后一个快照往后重放 forward 表（P0-3，证据 p0-3）。
    # 只在显式要求时做——它是"打开"的一部分，不是每次写的代价。
    if replay and forward_path is not None:
        _replay_forward(kernel, Path(forward_path))
    return kernel, log


def _replay_forward(kernel: Kernel, forward_path: Path) -> int:
    """把 forward 表里"最后一个快照之后"的行重放一遍。**回不去就抛。**

    起点用 `snapshot_after` 找：最后一条产出了当前快照的行之后就是缺口。
    找不到任何匹配行时从第一条开始（空快照链的情形）。
    """
    from .commands import Forward  # noqa: PLC0415 - 与 open_kernel 同一个局部导入

    if not forward_path.exists():
        return 0
    rows = []
    for lineno, raw in enumerate(
        forward_path.read_text(encoding="utf-8").splitlines(), start=1
    ):
        if not raw.strip():
            continue
        try:
            data = json.loads(raw)
        except json.JSONDecodeError as exc:
            raise SnapshotLogError(
                f"{forward_path}:{lineno} 不是 JSON：{exc}"
            ) from exc
        if isinstance(data, dict):
            rows.append(Forward.from_json(data))

    current = kernel.snapshot.snapshot_id
    start = 0
    for index, row in enumerate(rows):
        if row.snapshot_after == current:
            start = index + 1
    replayed = 0
    for row in rows[start:]:
        expected = row.snapshot_after
        if expected == kernel.snapshot.snapshot_id:
            continue
        kernel.replay(row, expected=expected)
        replayed += 1
    return replayed
