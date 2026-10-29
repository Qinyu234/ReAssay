"""time travel 编排：commit → fork → undo；git 是权威指针。"""

from __future__ import annotations

import shutil
from pathlib import Path

import pytest

from reassay.kernel import (
    GitHistory,
    LooseObjectStore,
    SnapshotLog,
    TimeTravel,
    UndoRejected,
    VersionedWorkspace,
)


pytestmark = pytest.mark.skipif(
    shutil.which("git") is None, reason="git CLI 不在 PATH"
)


def _travel(tmp_path: Path) -> TimeTravel:
    store = LooseObjectStore(tmp_path / "objects")
    workspace = VersionedWorkspace(paths=("docs/",), store=store)
    snapshots = SnapshotLog(tmp_path / "snapshots.jsonl")
    git = GitHistory(tmp_path / "repo")
    travel = TimeTravel(
        workspace=workspace,
        snapshots=snapshots,
        git=git,
        store=store,
        clock=lambda: 100.0,
    )
    travel.commit(message="initial")
    return travel


def test_commit_writes_pointer_then_indexes(tmp_path: Path) -> None:
    travel = _travel(tmp_path)
    travel.workspace.write(
        "docs/a.md",
        b"one",
        base_snapshot=travel.workspace.current.snapshot_id,
        expected_blob=None,
    )
    commit = travel.commit_current(message="write")
    assert travel.snapshots.latest() == travel.workspace.current
    assert travel.commit_for(travel.workspace.current.snapshot_id) == commit


def test_undo_creates_new_snapshot_and_keeps_history(tmp_path: Path) -> None:
    travel = _travel(tmp_path)
    initial = travel.workspace.current
    travel.workspace.write(
        "docs/a.md",
        b"one",
        base_snapshot=initial.snapshot_id,
        expected_blob=None,
    )
    travel.commit_current(message="write")
    undone = travel.undo()
    assert undone.parent == travel.workspace.history()[-2].snapshot_id
    assert travel.workspace.current == undone
    assert undone.version_of("docs/a.md") is None
    assert len(travel.history()) == 3
    assert travel.commit_for(undone.snapshot_id) is not None


def test_undo_rejects_non_head_snapshot(tmp_path: Path) -> None:
    travel = _travel(tmp_path)
    first = travel.workspace.current
    travel.workspace.write(
        "docs/a.md",
        b"one",
        base_snapshot=first.snapshot_id,
        expected_blob=None,
    )
    travel.commit_current()
    current_version = travel.workspace.current.version_of("docs/a.md")
    assert current_version is not None
    travel.workspace.write(
        "docs/a.md",
        b"two",
        base_snapshot=travel.workspace.current.snapshot_id,
        expected_blob=current_version.blob,
    )
    travel.commit_current()
    with pytest.raises(UndoRejected):
        travel.undo(first.snapshot_id)


def test_fork_from_historical_snapshot_does_not_copy_objects(tmp_path: Path) -> None:
    travel = _travel(tmp_path)
    initial = travel.workspace.current.snapshot_id
    travel.workspace.write(
        "docs/a.md",
        b"one",
        base_snapshot=initial,
        expected_blob=None,
    )
    travel.commit_current()
    target = travel.fork(initial, tmp_path / "fork")
    assert target.exists()
    assert not (target / "docs" / "a.md").exists()


def test_open_uses_git_object_store_as_the_only_store(tmp_path: Path) -> None:
    travel = TimeTravel.open(
        state_dir=tmp_path / "state",
        paths=("docs/",),
        clock=lambda: 100.0,
    )
    stored = travel.workspace.store.put(b"one")
    travel.workspace.write(
        "docs/a.md",
        b"one",
        base_snapshot=travel.workspace.current.snapshot_id,
        expected_blob=None,
    )
    travel.commit_current()
    assert (tmp_path / "state" / "repo" / ".git" / "objects").joinpath(
        stored.blob_id[:2], stored.blob_id[2:]
    ).exists()
    assert not (tmp_path / "state" / "objects").exists()
