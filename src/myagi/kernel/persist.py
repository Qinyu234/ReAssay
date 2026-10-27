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
from typing import Callable

from .budget import BudgetLedger
from .evidence import Verifier
from .facts import Fact, FactKind, FactLog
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
        """追加一条快照。**重复 id 幂等；乱序或断链直接拒绝。**"""
        last = self._current_last()
        if last is None:
            if snapshot.ordinal != 0 or snapshot.parent is not None:
                raise SnapshotLogError(
                    "空快照链只能从 ordinal 0、无父快照开始。"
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

    def load(self) -> tuple[StateSnapshot, ...]:
        if not self._path.exists():
            self._last = None
            self._loaded = True
            return ()
        snapshots: list[StateSnapshot] = []
        previous: str | None = None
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
                if snapshot.ordinal != len(snapshots):
                    raise SnapshotLogError(
                        f"{self._path}:{lineno} 序号应为 {len(snapshots)}，"
                        f"实际 {snapshot.ordinal}。"
                    )
                if snapshot.parent != previous:
                    raise SnapshotLogError(
                        f"{self._path}:{lineno} 父快照应为 {previous}，"
                        f"实际 {snapshot.parent}。"
                    )
                snapshots.append(snapshot)
                previous = snapshot.snapshot_id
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
        self, *, paths: tuple[str, ...], store: ObjectStore
    ) -> VersionedWorkspace:
        """从链恢复工作区。`store` 必须是 `ObjectStore`。"""
        try:
            return VersionedWorkspace.restore(
                paths=paths, store=store, snapshots=self.load()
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
    ) -> Fact:
        fact = super().append(
            kind=kind,
            subject=subject,
            snapshot=snapshot,
            trace_id=trace_id,
            payload=payload,
            at=at,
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


def open_kernel(
    *,
    paths: tuple[str, ...],
    objects_dir: str | Path,
    snapshots_path: str | Path,
    facts_path: str | Path,
    budget: BudgetLedger | None = None,
    clock: Callable[[], float] | None = None,
    verifier: Verifier | None = None,
) -> tuple[Kernel, SnapshotLog]:
    """打开/创建一个持久化内核。

    返回 `(kernel, snapshot_log)`。**写成功后要显式 `snapshot_log.append(...)`**；
    这一版不把快照追加塞进 Kernel，避免把"事务边界"藏起来。
    """
    store = LooseObjectStore(objects_dir)
    log = SnapshotLog(snapshots_path)
    workspace = log.restore(paths=paths, store=store)
    facts = PersistentFactLog(facts_path)
    kernel = Kernel(
        workspace,
        budget=budget,
        clock=clock,
        verifier=verifier,
        facts=facts,
    )
    log.ensure(workspace.current)
    return kernel, log
