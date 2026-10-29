"""git 存史：快照 → tree/commit；worktree fork；索引可从 git 重建。"""

from __future__ import annotations

import shutil
import subprocess
from pathlib import Path

import pytest

from reassay.kernel import (
    GitError,
    GitHistory,
    LooseObjectStore,
    SnapshotCommitIndex,
    VersionedWorkspace,
)


pytestmark = pytest.mark.skipif(
    shutil.which("git") is None, reason="git CLI 不在 PATH"
)


def _workspace(root: Path) -> tuple[VersionedWorkspace, LooseObjectStore]:
    store = LooseObjectStore(root / "objects")
    return VersionedWorkspace(paths=("docs/",), store=store), store


def _git(repo: Path, *args: str) -> str:
    completed = subprocess.run(
        ["git", "-C", str(repo), *args],
        capture_output=True,
        text=True,
    )
    assert completed.returncode == 0, completed.stderr
    return completed.stdout


def test_commit_is_git_readable_and_contains_snapshot(tmp_path: Path) -> None:
    workspace, store = _workspace(tmp_path)
    history = GitHistory(tmp_path / "repo")
    initial = history.commit_snapshot(workspace.current, store=store, at=100.0)
    workspace.write(
        "docs/a.md",
        b"one",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=None,
    )
    commit = history.commit_snapshot(workspace.current, store=store, at=101.0)
    assert commit != initial

    shown = _git(tmp_path / "repo", "cat-file", "-p", commit)
    assert "Reassay-Snapshot: " + workspace.current.snapshot_id in shown
    assert "docs" in _git(
        tmp_path / "repo", "cat-file", "-p", f"{commit}^{{tree}}"
    )
    assert (
        _git(tmp_path / "repo", "cat-file", "-p", f"{commit}:docs/a.md")
        == "one"
    )


def test_fork_creates_detached_worktree(tmp_path: Path) -> None:
    workspace, store = _workspace(tmp_path)
    history = GitHistory(tmp_path / "repo")
    history.commit_snapshot(workspace.current, store=store, at=100.0)
    workspace.write(
        "docs/a.md",
        b"one",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=None,
    )
    history.commit_snapshot(workspace.current, store=store, at=101.0)
    target = history.fork(workspace.current.snapshot_id, tmp_path / "fork")
    assert (target / "docs" / "a.md").read_bytes() == b"one"
    assert "detached" in _git(tmp_path / "repo", "worktree", "list")


def test_commit_is_idempotent(tmp_path: Path) -> None:
    workspace, store = _workspace(tmp_path)
    history = GitHistory(tmp_path / "repo")
    first = history.commit_snapshot(workspace.current, store=store, at=100.0)
    second = history.commit_snapshot(workspace.current, store=store, at=200.0)
    assert first == second


def test_parent_must_be_committed_first(tmp_path: Path) -> None:
    workspace, store = _workspace(tmp_path)
    history = GitHistory(tmp_path / "repo")
    workspace.write(
        "docs/a.md",
        b"one",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=None,
    )
    with pytest.raises(GitError):
        history.commit_snapshot(workspace.current, store=store, at=100.0)


def test_commit_contains_recoverable_snapshot(tmp_path: Path) -> None:
    workspace, store = _workspace(tmp_path)
    history = GitHistory(tmp_path / "repo")
    commit = history.commit_snapshot(workspace.current, store=store, at=100.0)
    restored = history.snapshot_from_commit(commit)
    assert restored == workspace.current
    assert history.rebuild_snapshots() == (workspace.current,)


def test_index_can_be_rebuilt_from_commit_trailers(tmp_path: Path) -> None:
    workspace, store = _workspace(tmp_path)
    history = GitHistory(tmp_path / "repo")
    history.commit_snapshot(workspace.current, store=store, at=100.0)
    workspace.write(
        "docs/a.md",
        b"one",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=None,
    )
    commit = history.commit_snapshot(workspace.current, store=store, at=101.0)
    (tmp_path / "repo" / "reassay-commits.jsonl").unlink()

    rebuilt = GitHistory(tmp_path / "repo")
    rows = rebuilt.rebuild_index()
    assert [row.snapshot_id for row in rows] == [
        snapshot.snapshot_id for snapshot in workspace.history()
    ]
    assert rebuilt.commit_for(workspace.current.snapshot_id) == commit


def test_index_rejects_two_commits_for_one_snapshot(tmp_path: Path) -> None:
    path = tmp_path / "index.jsonl"
    index = SnapshotCommitIndex(path)
    workspace, _ = _workspace(tmp_path)
    index.record(workspace.current, commit_id="a" * 40)
    with pytest.raises(GitError):
        index.record(workspace.current, commit_id="b" * 40)


def test_legacy_myagi_trailer_commit_is_readable(tmp_path: Path) -> None:
    """改名前的 commit 用 MyAgi-Snapshot 键；双读，绝不静默放弃旧历史。"""
    workspace, store = _workspace(tmp_path)
    history = GitHistory(tmp_path / "repo")
    commit = history.commit_snapshot(workspace.current, store=store, at=100.0)
    shown = _git(tmp_path / "repo", "cat-file", "-p", commit)
    data_line = next(
        line for line in shown.splitlines()
        if line.startswith("Reassay-Snapshot-Data: ")
    )
    blob_id = data_line.split(": ", 1)[1]
    legacy_msg = (
        "snapshot\n\n"
        f"MyAgi-Snapshot: {workspace.current.snapshot_id}\n"
        f"MyAgi-Snapshot-Data: {blob_id}\n"
    )
    _git(tmp_path / "repo", "config", "user.email", "test@example.com")
    _git(tmp_path / "repo", "config", "user.name", "Test")
    tree_id = _git(
        tmp_path / "repo", "rev-parse", f"{commit}^{{tree}}"
    ).strip()
    new_commit = _git(
        tmp_path / "repo", "commit-tree", tree_id, "-p", commit,
        "-m", legacy_msg,
    ).strip()
    _git(tmp_path / "repo", "update-ref", "refs/heads/main", new_commit)

    restored = GitHistory(tmp_path / "repo").snapshot_from_commit(new_commit)
    assert restored == workspace.current

    fresh = GitHistory(tmp_path / "repo")
    assert [row.snapshot_id for row in fresh.rebuild_index()] == [
        workspace.current.snapshot_id
    ]


def test_legacy_myagi_index_file_is_used(tmp_path: Path) -> None:
    """旧名索引文件存在而新名不存在时继续读旧名（派生索引，可重建）。"""
    workspace, store = _workspace(tmp_path)
    history = GitHistory(tmp_path / "repo")
    history.commit_snapshot(workspace.current, store=store, at=100.0)
    (tmp_path / "repo" / "reassay-commits.jsonl").rename(
        tmp_path / "repo" / "myagi-commits.jsonl"
    )

    reopened = GitHistory(tmp_path / "repo")
    assert reopened.commit_for(workspace.current.snapshot_id) is not None
