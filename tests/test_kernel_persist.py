"""持久化：git 兼容对象库、快照链、事实文件。"""

from __future__ import annotations

import json
import shutil
import subprocess
from pathlib import Path

import pytest

from reassay.kernel import (
    ActionState,
    FactKind,
    Grant,
    LooseObjectStore,
    ObjectCorruption,
    PersistentActionJournal,
    PersistentFactLog,
    SnapshotLog,
    SnapshotLogError,
    VersionedWorkspace,
    open_kernel,
)


def _workspace(tmp_path: Path) -> tuple[VersionedWorkspace, LooseObjectStore]:
    store = LooseObjectStore(tmp_path / "objects")
    return VersionedWorkspace(paths=("docs/",), store=store), store


def test_loose_store_round_trip(tmp_path: Path) -> None:
    store = LooseObjectStore(tmp_path / "objects")
    blob = store.put(b"hello\n")
    assert blob.blob_id == "ce013625030ba8dba906f756967f9e9ca394464a"
    assert (tmp_path / "objects" / "ce" / blob.blob_id[2:]).exists()
    assert store.has(blob.blob_id)
    assert store.get(blob.blob_id) == blob


def test_loose_store_detects_corruption(tmp_path: Path) -> None:
    store = LooseObjectStore(tmp_path / "objects")
    blob = store.put(b"hello\n")
    (tmp_path / "objects" / "ce" / blob.blob_id[2:]).write_bytes(b"not zlib")
    with pytest.raises(ObjectCorruption):
        store.get(blob.blob_id)


def test_loose_store_is_git_compatible(tmp_path: Path) -> None:
    if shutil.which("git") is None:
        pytest.skip("git 不在 PATH")
    repo = tmp_path / "repo"
    subprocess.run(["git", "init", "-q", str(repo)], check=True)
    store = LooseObjectStore.at_git_dir(repo / ".git")
    blob = store.put(b"hello\n")

    hashed = subprocess.run(
        ["git", "hash-object", "--stdin"],
        input=b"hello\n",
        cwd=repo,
        capture_output=True,
        check=True,
    )
    assert hashed.stdout.decode("ascii").strip() == blob.blob_id

    shown = subprocess.run(
        ["git", "cat-file", "-p", blob.blob_id],
        cwd=repo,
        capture_output=True,
        check=True,
    )
    assert shown.stdout == b"hello\n"


def test_snapshot_log_round_trip_and_restore(tmp_path: Path) -> None:
    workspace, store = _workspace(tmp_path)
    log = SnapshotLog(tmp_path / "snapshots.jsonl")
    log.ensure(workspace.current)
    result = workspace.write(
        "docs/a.md",
        b"one",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=None,
    )
    log.append(workspace.current)

    loaded = log.load()
    assert len(loaded) == 2
    assert loaded[-1].snapshot_id == result.snapshot_id

    restored = log.restore(paths=("docs/",), store=store)
    assert restored.current.snapshot_id == result.snapshot_id
    assert restored.read("docs/a.md").data == b"one"


def test_snapshot_log_is_idempotent_for_same_id(tmp_path: Path) -> None:
    workspace, _ = _workspace(tmp_path)
    log = SnapshotLog(tmp_path / "snapshots.jsonl")
    log.append(workspace.current)
    log.append(workspace.current)
    assert len(log.load()) == 1


def test_snapshot_log_rejects_out_of_order(tmp_path: Path) -> None:
    workspace, _ = _workspace(tmp_path)
    log = SnapshotLog(tmp_path / "snapshots.jsonl")
    log.ensure(workspace.current)
    workspace.write(
        "docs/a.md",
        b"one",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=None,
    )
    first = workspace.current
    workspace.write(
        "docs/b.md",
        b"two",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=None,
    )
    with pytest.raises(SnapshotLogError):
        log.append(workspace.current)  # 跳过了 first
    assert len(log.load()) == 1


def test_restore_rejects_missing_objects(tmp_path: Path) -> None:
    workspace, _ = _workspace(tmp_path)
    log = SnapshotLog(tmp_path / "snapshots.jsonl")
    log.ensure(workspace.current)
    workspace.write(
        "docs/a.md",
        b"one",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=None,
    )
    log.append(workspace.current)

    empty_store = LooseObjectStore(tmp_path / "other-objects")
    with pytest.raises(SnapshotLogError):
        log.restore(paths=("docs/",), store=empty_store)


def test_persistent_fact_log_round_trip(tmp_path: Path) -> None:
    path = tmp_path / "facts.jsonl"
    log = PersistentFactLog(path)
    log.append(
        kind=FactKind.OBSERVATION,
        subject="alice",
        snapshot="s1",
        trace_id="t" * 32,
        payload='{"a":1}',
        at=1.0,
    )
    log.append(
        kind=FactKind.EXECUTION,
        subject="alice",
        snapshot="s2",
        trace_id="t" * 32,
        payload='{"b":2}',
        at=2.0,
    )

    loaded = PersistentFactLog(path)
    assert loaded.entries() == log.entries()
    loaded.verify()


def test_persistent_fact_log_detects_tampering(tmp_path: Path) -> None:
    path = tmp_path / "facts.jsonl"
    log = PersistentFactLog(path)
    log.append(
        kind=FactKind.OBSERVATION,
        subject="alice",
        snapshot="s1",
        trace_id="t" * 32,
        payload='{"a":1}',
        at=1.0,
    )
    rows = [json.loads(line) for line in path.read_text(encoding="utf-8").splitlines()]
    rows[0]["payload"] = '{"a":999}'
    path.write_text(
        json.dumps(rows[0], sort_keys=True) + "\n", encoding="utf-8"
    )
    with pytest.raises(Exception):
        PersistentFactLog(path)


def test_open_kernel_survives_restart(tmp_path: Path) -> None:
    options = {
        "paths": ("docs/",),
        "objects_dir": tmp_path / "objects",
        "snapshots_path": tmp_path / "snapshots.jsonl",
        "facts_path": tmp_path / "facts.jsonl",
        "clock": lambda: 100.0,
    }
    kernel, log = open_kernel(**options)
    kernel.issue_grant(
        Grant(
            grant_id="g1",
            subject="alice",
            capability="write",
            version=1,
            paths=("docs/",),
            issued_by="human:alice",
            issued_at=0.0,
            expires_at=1000.0,
        )
    )
    first = kernel.write(
        subject="alice",
        target="docs/a.md",
        data=b"one",
        base_snapshot=kernel.snapshot.snapshot_id,
        expected_blob=None,
    )
    assert first.status.value == "ok"
    log.append(kernel.snapshot)

    reopened, reopened_log = open_kernel(**options)
    assert reopened.workspace.current.snapshot_id == kernel.snapshot.snapshot_id
    assert reopened.read(subject="alice", target="docs/a.md").data == b"one"
    assert reopened_log.latest() == reopened.workspace.current
    reopened.facts.verify()


def test_open_kernel_restores_historical_reads(tmp_path: Path) -> None:
    options = {
        "paths": ("docs/",),
        "objects_dir": tmp_path / "objects",
        "snapshots_path": tmp_path / "snapshots.jsonl",
        "facts_path": tmp_path / "facts.jsonl",
        "clock": lambda: 100.0,
    }
    kernel, log = open_kernel(**options)
    kernel.issue_grant(
        Grant(
            grant_id="g1",
            subject="alice",
            capability="write",
            version=1,
            paths=("docs/",),
            issued_by="human:alice",
            issued_at=0.0,
            expires_at=1000.0,
        )
    )
    first = kernel.write(
        subject="alice",
        target="docs/a.md",
        data=b"one",
        base_snapshot=kernel.snapshot.snapshot_id,
        expected_blob=None,
    )
    log.append(kernel.snapshot)
    second = kernel.write(
        subject="alice",
        target="docs/a.md",
        data=b"two",
        base_snapshot=kernel.snapshot.snapshot_id,
        expected_blob=first.artifact,
    )
    log.append(kernel.snapshot)

    reopened, _ = open_kernel(**options)
    old = reopened.read(
        subject="alice", target="docs/a.md", snapshot=first.snapshot
    )
    assert old.data == b"one"
    assert second.status.value == "ok"


def _begin_action(journal: PersistentActionJournal, action_id: str = "a1") -> None:
    journal.begin(
        action_id=action_id,
        capability="write",
        target="docs/a.md",
        actor="alice",
        trace_id="t" * 32,
        snapshot="s1",
        now=1.0,
    )


def test_persistent_action_journal_keeps_pending_after_cancel(
    tmp_path: Path,
) -> None:
    path = tmp_path / "actions.jsonl"
    journal = PersistentActionJournal(path)
    _begin_action(journal)
    journal.cancel("a1", reason="timeout", now=2.0)

    reloaded = PersistentActionJournal(path)
    action = reloaded.get("a1")
    assert action.state is ActionState.PENDING
    assert action.note == "cancelled: timeout"
    assert [item.action_id for item in reloaded.pending()] == ["a1"]


def test_persistent_action_journal_records_terminal_state(tmp_path: Path) -> None:
    path = tmp_path / "actions.jsonl"
    journal = PersistentActionJournal(path)
    _begin_action(journal)
    journal.succeed("a1", result="ok", artifact="blob", after="s2", now=2.0)

    reloaded = PersistentActionJournal(path)
    action = reloaded.get("a1")
    assert action.state is ActionState.SUCCEEDED
    assert action.artifact == "blob"
    assert action.after == "s2"


def test_persistent_action_journal_rejects_terminal_rewrite(
    tmp_path: Path,
) -> None:
    path = tmp_path / "actions.jsonl"
    journal = PersistentActionJournal(path)
    _begin_action(journal)
    journal.succeed("a1", result="ok", now=2.0)

    rows = [json.loads(line) for line in path.read_text(encoding="utf-8").splitlines()]
    forged = dict(rows[-1])
    forged["result"] = "forged"
    rows.append(forged)
    path.write_text(
        "\n".join(json.dumps(row, sort_keys=True) for row in rows) + "\n",
        encoding="utf-8",
    )
    with pytest.raises(ValueError):
        PersistentActionJournal(path)


def test_persistent_action_journal_keeps_lease_after_restart(
    tmp_path: Path,
) -> None:
    path = tmp_path / "actions.jsonl"
    journal = PersistentActionJournal(path)
    _begin_action(journal)
    journal.claim("a1", owner="worker", lease_seconds=10.0, now=2.0)

    reloaded = PersistentActionJournal(path)
    action = reloaded.get("a1")
    assert action.state is ActionState.PENDING
    assert action.lease_owner == "worker"
    assert action.lease_until == 12.0
    assert [item.action_id for item in reloaded.expired(now=20.0)] == ["a1"]


def test_persistent_action_journal_rejects_unknown_pending_edit(
    tmp_path: Path,
) -> None:
    path = tmp_path / "actions.jsonl"
    journal = PersistentActionJournal(path)
    _begin_action(journal)
    journal.claim("a1", owner="worker", lease_seconds=10.0, now=2.0)

    rows = [json.loads(line) for line in path.read_text(encoding="utf-8").splitlines()]
    forged = dict(rows[-1])
    forged["target"] = "docs/other.md"
    rows.append(forged)
    path.write_text(
        "\n".join(json.dumps(row, sort_keys=True) for row in rows) + "\n",
        encoding="utf-8",
    )
    with pytest.raises(ValueError):
        PersistentActionJournal(path)


def test_open_kernel_restores_action_journal(tmp_path: Path) -> None:
    options = {
        "paths": ("docs/",),
        "objects_dir": tmp_path / "objects",
        "snapshots_path": tmp_path / "snapshots.jsonl",
        "facts_path": tmp_path / "facts.jsonl",
        "actions_path": tmp_path / "actions.jsonl",
        "clock": lambda: 100.0,
    }
    kernel, log = open_kernel(**options)
    kernel.issue_grant(
        Grant(
            grant_id="g1",
            subject="alice",
            capability="write",
            version=1,
            paths=("docs/",),
            issued_by="human:alice",
            issued_at=0.0,
            expires_at=1000.0,
        )
    )
    result = kernel.write(
        subject="alice",
        target="docs/a.md",
        data=b"one",
        base_snapshot=kernel.snapshot.snapshot_id,
        expected_blob=None,
    )
    kernel.journal.begin(
        action_id="manual",
        capability="write",
        target="docs/a.md",
        actor="alice",
        trace_id="t" * 32,
        snapshot=kernel.snapshot.snapshot_id,
        now=1.0,
    )
    log.append(kernel.snapshot)

    reopened, _ = open_kernel(**options)
    assert reopened.journal.get(result.action_id).state is ActionState.SUCCEEDED
    assert reopened.journal.get("manual").state is ActionState.PENDING
