"""git 存史：**快照链就是 commit 链，PG 只是索引镜像。**

设计见 `docs/04-design.md` §4/§5.1。这一层只落 time travel 脊柱里最硬的
两个原语：

- **指认**：快照 → git tree/commit（内容寻址、不可变、可 `git cat-file`）；
- **fork**：`git worktree add --detach <commit>`，从历史快照开独立工作区。

撤销/`--at-op` 的继续写语义还没有落；这里不假装有。commit 写入本身
是 fork 的前提，也是"权威方向 git → PG"的必然结果。

写顺序（§5.3）：先写 commit，再由调用方在 PG 单事务里写台账。崩溃只留
孤儿对象，不产生"指针写了一半"的状态。

依赖：`dulwich>=1.2.20`（纯 Python；Apache-2.0 OR GPL-2.0-or-later）。
git CLI 只用于 worktree，因为 `git worktree` 是成熟原语，dulwich 的
worktree 支持不是我们要重写的东西。
"""

from __future__ import annotations

import json
import shutil
import subprocess
from dataclasses import dataclass
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

from .objects import ObjectStore, git_blob_id
from .state import StateSnapshot

__all__ = [
    "GitUnavailable",
    "GitHistory",
    "SnapshotCommitIndex",
    "GitError",
    "SNAPSHOT_TRAILER",
    "SNAPSHOT_DATA_TRAILER",
]


SNAPSHOT_TRAILER = b"Reassay-Snapshot:"
SNAPSHOT_DATA_TRAILER = b"Reassay-Snapshot-Data:"
# 旧名（MyAgi）的 trailer 已进历史 commit；改名后**双读**，绝不静默放弃旧历史。
LEGACY_SNAPSHOT_TRAILER = b"MyAgi-Snapshot:"
LEGACY_SNAPSHOT_DATA_TRAILER = b"MyAgi-Snapshot-Data:"
_INDEX_NAME = "reassay-commits.jsonl"
_LEGACY_INDEX_NAME = "myagi-commits.jsonl"
_BRANCH = b"refs/heads/main"


class GitError(RuntimeError):
    """git 历史层错误。**不静默退回"没有历史"。**"""


class GitUnavailable(GitError):
    """没有 dulwich 或 git CLI。"""


def _require_dulwich() -> tuple[Any, Any, Any, Any]:
    try:
        from dulwich.objects import Blob, Commit, Tree  # noqa: PLC0415
        from dulwich.repo import Repo  # noqa: PLC0415
    except ModuleNotFoundError as exc:  # pragma: no cover - 环境分支
        raise GitUnavailable(
            "没有安装 dulwich；git commit/tree 写入不可用。"
            "安装：uv pip install 'dulwich>=1.2.20'"
        ) from exc
    return Repo, Blob, Tree, Commit


@dataclass(frozen=True, slots=True)
class _CommitRow:
    snapshot_id: str
    commit_id: str
    ordinal: int


class SnapshotCommitIndex:
    """快照 id → commit id 的**派生索引**。

    它不是权威：`GitHistory.rebuild_index()` 能从 commit trailer 重建它。
    允许重复 append 同一行；不同 commit 指向同一 snapshot 是错误。
    """

    def __init__(self, path: str | Path) -> None:
        self._path = Path(path)
        self._rows: dict[str, _CommitRow] = {}
        self._loaded = False

    @property
    def path(self) -> Path:
        return self._path

    def load(self) -> tuple[_CommitRow, ...]:
        if self._loaded:
            return tuple(self._rows.values())
        if not self._path.exists():
            self._loaded = True
            return ()
        with self._path.open("r", encoding="utf-8") as handle:
            for lineno, raw in enumerate(handle, 1):
                line = raw.strip()
                if not line:
                    continue
                try:
                    row = json.loads(line)
                except json.JSONDecodeError as exc:
                    raise GitError(
                        f"{self._path}:{lineno} 不是合法 JSON：{exc}"
                    ) from exc
                if not isinstance(row, dict):
                    raise GitError(f"{self._path}:{lineno} 不是 JSON 对象。")
                snapshot_id = str(row["snapshot_id"])
                commit_id = str(row["commit_id"])
                ordinal = int(str(row["ordinal"]))
                existing = self._rows.get(snapshot_id)
                if existing is not None and existing.commit_id != commit_id:
                    raise GitError(
                        f"快照 {snapshot_id} 同时指向两个 commit："
                        f"{existing.commit_id} 与 {commit_id}。"
                    )
                self._rows[snapshot_id] = _CommitRow(
                    snapshot_id=snapshot_id,
                    commit_id=commit_id,
                    ordinal=ordinal,
                )
        self._loaded = True
        return tuple(self._rows.values())

    def get(self, snapshot_id: str) -> str | None:
        self.load()
        row = self._rows.get(snapshot_id)
        return None if row is None else row.commit_id

    def record(self, snapshot: StateSnapshot, *, commit_id: str) -> None:
        self.load()
        existing = self._rows.get(snapshot.snapshot_id)
        if existing is not None:
            if existing.commit_id != commit_id:
                raise GitError(
                    f"快照 {snapshot.snapshot_id} 已指向 {existing.commit_id}，"
                    f"不能改成 {commit_id}。"
                )
            return
        row = _CommitRow(
            snapshot_id=snapshot.snapshot_id,
            commit_id=commit_id,
            ordinal=snapshot.ordinal,
        )
        self._path.parent.mkdir(parents=True, exist_ok=True)
        line = json.dumps(
            {
                "snapshot_id": row.snapshot_id,
                "commit_id": row.commit_id,
                "ordinal": row.ordinal,
            },
            sort_keys=True,
            ensure_ascii=False,
            separators=(",", ":"),
        )
        with self._path.open("a", encoding="utf-8") as handle:
            handle.write(line + "\n")
            handle.flush()
        self._rows[row.snapshot_id] = row

    def replace(self, rows: tuple[_CommitRow, ...]) -> None:
        """重建：先写临时文件，再一次替换。**索引损坏可以重来。**"""
        self._path.parent.mkdir(parents=True, exist_ok=True)
        tmp = self._path.with_suffix(".tmp")
        with tmp.open("w", encoding="utf-8") as handle:
            for row in sorted(rows, key=lambda item: item.ordinal):
                handle.write(
                    json.dumps(
                        {
                            "snapshot_id": row.snapshot_id,
                            "commit_id": row.commit_id,
                            "ordinal": row.ordinal,
                        },
                        sort_keys=True,
                        ensure_ascii=False,
                        separators=(",", ":"),
                    )
                    + "\n"
                )
            handle.flush()
        tmp.replace(self._path)
        self._rows = {row.snapshot_id: row for row in rows}
        self._loaded = True


class GitHistory:
    """一个 git 仓库上的快照 commit 写入与 fork。"""

    def __init__(self, repo_path: str | Path) -> None:
        Repo, _, _, _ = _require_dulwich()
        self._path = Path(repo_path)
        if (self._path / ".git").exists():
            self._repo = Repo(str(self._path))
        else:
            self._path.parent.mkdir(parents=True, exist_ok=True)
            self._repo = Repo.init(str(self._path), mkdir=True)
        self._index = SnapshotCommitIndex(self._index_path())

    def _index_path(self) -> Path:
        """新名索引；旧名索引存在而新名不存在时继续读旧名（派生索引，可重建）。"""
        index_path = self._path / _INDEX_NAME
        legacy = self._path / _LEGACY_INDEX_NAME
        if not index_path.exists() and legacy.exists():
            return legacy
        return index_path

    @property
    def path(self) -> Path:
        return self._path

    @property
    def objects_dir(self) -> Path:
        """git 的 loose object 目录。**工作区应直接用它，避免第二份对象库。**"""
        return self._path / ".git" / "objects"

    @property
    def index(self) -> SnapshotCommitIndex:
        return self._index

    def commit_for(self, snapshot_id: str) -> str | None:
        return self._index.get(snapshot_id)

    def commit_snapshot(
        self,
        snapshot: StateSnapshot,
        *,
        store: ObjectStore,
        at: datetime | float,
        message: str = "",
        author: str = "Reassay <reassay@localhost>",
    ) -> str:
        """写 tree/commit。**幂等：同一快照同一 commit 直接返回。**"""
        existing = self._index.get(snapshot.snapshot_id)
        if existing is not None:
            return existing
        _, Blob, Tree, Commit = _require_dulwich()
        for _, version in snapshot.versions:
            data = store.get(version.blob).data
            self._add_object(Blob.from_string(data))
        tree_id = self._write_tree(snapshot, Tree)
        parent = (
            None
            if snapshot.parent is None
            else self._index.get(snapshot.parent)
        )
        if snapshot.parent is not None and parent is None:
            raise GitError(
                f"快照 {snapshot.snapshot_id} 的父快照 {snapshot.parent} "
                "没有 commit；不能凭空接链。"
            )
        commit = Commit()
        commit.tree = tree_id
        if parent is not None:
            commit.parents = [parent.encode("ascii")]
        timestamp = _timestamp(at)
        identity = author.encode("utf-8")
        commit.author = identity
        commit.committer = identity
        commit.author_time = timestamp
        commit.commit_time = timestamp
        commit.author_timezone = 0
        commit.commit_timezone = 0
        trailer = SNAPSHOT_TRAILER + b" " + snapshot.snapshot_id.encode("ascii")
        data = _snapshot_payload(snapshot)
        data_blob = Blob.from_string(data)
        self._add_object(data_blob)
        data_trailer = (
            SNAPSHOT_DATA_TRAILER + b" " + data_blob.id
        )
        body = message.strip() or "snapshot"
        commit.message = (
            body.encode("utf-8")
            + b"\n\n"
            + trailer
            + b"\n"
            + data_trailer
            + b"\n"
        )
        self._repo.object_store.add_object(commit)
        self._repo.refs[_BRANCH] = commit.id
        commit_id = commit.id.decode("ascii")
        self._index.record(snapshot, commit_id=commit_id)
        return str(commit_id)

    def snapshot_from_commit(self, commit_id: str) -> StateSnapshot:
        """从 commit 消息里的 data blob 恢复**逐字快照**。

        这是"git 是权威存史"的可验证形式：只读 git 对象，不依赖
        `snapshots.jsonl` 或 PostgreSQL。
        """
        try:
            commit = self._repo[commit_id.encode("ascii")]
        except KeyError as exc:
            raise GitError(f"没有 commit {commit_id}。") from exc
        data_id = _snapshot_data_from_message(commit.message)
        if data_id is None:
            raise GitError(f"commit {commit_id} 没有快照数据 trailer。")
        try:
            raw = self._repo[data_id.encode("ascii")].data
        except KeyError as exc:
            raise GitError(
                f"commit {commit_id} 引用的快照数据 {data_id} 不存在。"
            ) from exc
        try:
            row = json.loads(raw)
        except json.JSONDecodeError as exc:
            raise GitError(f"快照数据 {data_id} 不是合法 JSON：{exc}") from exc
        if not isinstance(row, dict):
            raise GitError(f"快照数据 {data_id} 不是 JSON 对象。")
        snapshot = StateSnapshot.from_json(row)
        trailer = _snapshot_from_message(commit.message)
        if trailer is not None and trailer != snapshot.snapshot_id:
            raise GitError(
                f"commit {commit_id} 的 trailer {trailer} 与数据 "
                f"{snapshot.snapshot_id} 不符。"
            )
        return snapshot

    def rebuild_snapshots(self) -> tuple[StateSnapshot, ...]:
        """从 commit 链重建全部快照。**不读 JSONL、不读 PG。**"""
        try:
            head = self._repo.refs[_BRANCH]
        except KeyError:
            return ()
        snapshots: list[StateSnapshot] = []
        for entry in self._repo.get_walker(include=[head], reverse=True):
            commit = entry.commit
            if _snapshot_from_message(commit.message) is None:
                continue
            snapshots.append(
                self.snapshot_from_commit(commit.id.decode("ascii"))
            )
        return tuple(sorted(snapshots, key=lambda item: item.ordinal))

    def fork(self, snapshot_id: str, destination: str | Path) -> Path:
        """从历史快照开一个 detached worktree。**不复制对象库。**"""
        commit_id = self._index.get(snapshot_id)
        if commit_id is None:
            raise GitError(f"没有快照 {snapshot_id} 的 commit；不能 fork。")
        git = shutil.which("git")
        if git is None:
            raise GitUnavailable("git CLI 不在 PATH；git worktree 不可用。")
        target = Path(destination)
        if target.exists() and any(target.iterdir()):
            raise GitError(f"fork 目标 {target} 已存在且非空。")
        target.parent.mkdir(parents=True, exist_ok=True)
        completed = subprocess.run(
            [git, "-C", str(self._path), "worktree", "add", "--detach",
             str(target), commit_id],
            capture_output=True,
            text=True,
        )
        if completed.returncode != 0:
            raise GitError(
                "git worktree add 失败："
                f"{completed.stderr.strip() or completed.stdout.strip()}"
            )
        return target

    def rebuild_index(self) -> tuple[_CommitRow, ...]:
        """从 commit trailer 重建索引。**证明权威方向是 git → 索引。**"""
        rows: dict[str, _CommitRow] = {}
        try:
            head = self._repo.refs[_BRANCH]
        except KeyError:
            self._index.replace(())
            return ()
        walker = self._repo.get_walker(include=[head], reverse=True)
        ordinal = 0
        for entry in walker:
            commit = entry.commit
            snapshot_id = _snapshot_from_message(commit.message)
            if snapshot_id is None:
                continue
            rows[snapshot_id] = _CommitRow(
                snapshot_id=snapshot_id,
                commit_id=commit.id.decode("ascii"),
                ordinal=ordinal,
            )
            ordinal += 1
        ordered = tuple(sorted(rows.values(), key=lambda item: item.ordinal))
        self._index.replace(ordered)
        return ordered

    # ------------------------------------------------------------- 内部

    def _add_object(self, obj: Any) -> None:
        try:
            self._repo.object_store[obj.id]
        except KeyError:
            self._repo.object_store.add_object(obj)

    def _write_tree(self, snapshot: StateSnapshot, tree_cls: Any) -> bytes:
        root: dict[bytes, Any] = {}
        for path, version in snapshot.versions:
            parts = path.encode("utf-8").split(b"/")
            node = root
            for part in parts[:-1]:
                child = node.get(part)
                if child is None:
                    child = {}
                    node[part] = child
                if not isinstance(child, dict):
                    raise GitError(f"路径 {path!r} 同时是文件与目录。")
                node = child
            node[parts[-1]] = version.blob

        def write(node: dict[bytes, Any]) -> bytes:
            tree = tree_cls()
            for name in sorted(node):
                value = node[name]
                if isinstance(value, dict):
                    tree.add(name, 0o40000, write(value))
                else:
                    blob_id = value
                    if not isinstance(blob_id, str):
                        raise GitError("tree 叶节点必须是 blob id。")
                    tree.add(name, 0o100644, blob_id.encode("ascii"))
            self._repo.object_store.add_object(tree)
            return bytes(tree.id)

        return write(root)

    def verify_commit(self, commit_id: str) -> None:
        """确认 commit 与 tree 可读。**给测试与外部核对用。**"""
        try:
            commit = self._repo[commit_id.encode("ascii")]
        except KeyError as exc:
            raise GitError(f"没有 commit {commit_id}。") from exc
        try:
            self._repo[commit.tree]
        except KeyError as exc:
            raise GitError(f"commit {commit_id} 的 tree 不存在。") from exc

    def commit_datetime(self, commit_id: str) -> datetime:
        try:
            commit = self._repo[commit_id.encode("ascii")]
        except KeyError as exc:
            raise GitError(f"没有 commit {commit_id}。") from exc
        return datetime.fromtimestamp(int(commit.commit_time), tz=timezone.utc)


def _timestamp(at: datetime | float) -> int:
    if isinstance(at, datetime):
        return int(at.timestamp())
    return int(at)


def _snapshot_from_message(message: bytes) -> str | None:
    for key in (SNAPSHOT_TRAILER, LEGACY_SNAPSHOT_TRAILER):
        for line in message.splitlines():
            if line.startswith(key):
                value = line[len(key):].strip()
                return value.decode("ascii") if value else None
    return None


def _snapshot_data_from_message(message: bytes) -> str | None:
    for key in (SNAPSHOT_DATA_TRAILER, LEGACY_SNAPSHOT_DATA_TRAILER):
        for line in message.splitlines():
            if line.startswith(key):
                value = line[len(key):].strip()
                return value.decode("ascii") if value else None
    return None


def _snapshot_payload(snapshot: StateSnapshot) -> bytes:
    return json.dumps(
        snapshot.to_json(),
        sort_keys=True,
        ensure_ascii=False,
        separators=(",", ":"),
    ).encode("utf-8")


def default_commit_time() -> datetime:
    return datetime.now(timezone.utc)


# 让"未使用"的 git_blob_id 校验关系显式留在这里：tree 里存的 blob id
# 必须与对象库寻址公式一致，测试会 interop 核对。
_ = git_blob_id
