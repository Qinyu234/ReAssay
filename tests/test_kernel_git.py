"""git 存史：快照 → tree/commit；worktree fork；索引可从 git 重建。"""

from __future__ import annotations

import shutil
import subprocess
from pathlib import Path

import pytest

from myagi.kernel import (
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
    assert "MyAgi-Snapshot: " + workspace.current.snapshot_id in shown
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
    (tmp_path / "repo" / "myagi-commits.jsonl").unlink()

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
