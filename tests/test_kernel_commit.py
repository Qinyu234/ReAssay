"""持久化顺序：**快照先进 WAL，台账才允许说"发生过"。**"""

from __future__ import annotations

from pathlib import Path

import pytest

from reassay.kernel import (
    Action,
    ActionJournal,
    ActionState,
    SnapshotPersistFailed,
    FactKind,
    Grant,
    Kernel,
    VersionedWorkspace,
    open_kernel,
)


class _RecordingJournal(ActionJournal):
    def __init__(self, events: list[str]) -> None:
        super().__init__()
        self._events = events

    def succeed(
        self,
        action_id: str,
        *,
        result: str,
        artifact: str | None = None,
        after: str | None = None,
        now: float,
    ) -> Action:
        self._events.append("journal.succeed")
        return super().succeed(
            action_id,
            result=result,
            artifact=artifact,
            after=after,
            now=now,
        )


def _workspace() -> VersionedWorkspace:
    return VersionedWorkspace(paths=("docs/",))


def _grant(kernel: Kernel) -> None:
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


def _write(kernel: Kernel) -> None:
    version = kernel.workspace.version_of("docs/a.md")
    kernel.write(
        subject="alice",
        target="docs/a.md",
        data=b"one",
        base_snapshot=kernel.snapshot.snapshot_id,
        expected_blob=version.blob if version is not None else None,
    )


def test_snapshot_persist_happens_before_journal_says_succeeded() -> None:
    events: list[str] = []
    workspace = _workspace()
    kernel = Kernel(
        workspace,
        clock=lambda: 100.0,
        journal=_RecordingJournal(events),
        persist_snapshot=lambda snapshot: events.append(f"persist:{snapshot.ordinal}"),
    )
    _grant(kernel)

    _write(kernel)

    assert events == ["persist:1", "journal.succeed"]


def test_unchanged_write_does_not_persist() -> None:
    events: list[str] = []
    workspace = _workspace()
    kernel = Kernel(
        workspace,
        clock=lambda: 100.0,
        persist_snapshot=lambda snapshot: events.append(snapshot.snapshot_id),
    )
    _grant(kernel)
    _write(kernel)
    events.clear()
    _write(kernel)  # 同样内容：没有新快照，也就不该产生提交

    assert events == []


def test_persist_failure_fails_action_and_raises() -> None:
    workspace = _workspace()

    def broken_commit(snapshot: object) -> None:
        raise OSError("disk full")

    kernel = Kernel(workspace, clock=lambda: 100.0, persist_snapshot=broken_commit)
    _grant(kernel)

    with pytest.raises(SnapshotPersistFailed):
        _write(kernel)

    assert kernel.journal.pending() == ()
    failed = [
        item
        for item in kernel.journal.all()
        if item.state is ActionState.FAILED
    ]
    assert len(failed) == 1
    assert "snapshot persist failed" in (failed[0].error or "")

    failure = kernel.facts.entries()[-1]
    assert failure.kind is FactKind.FAILURE
    assert '"persisted":false' in failure.payload


def test_open_kernel_does_not_persist_every_write_by_default(
    tmp_path: Path,
) -> None:
    """**快照不是每步必须存**（用户 2026-11-03）。

    默认不逐写落盘：两张指令表（forward / reverse）是主路径，快照是可选的
    检查点。要旧行为就得**显式要**（`snapshot_every_write=True`）。
    """
    options = {
        "paths": ("docs/",),
        "objects_dir": tmp_path / "objects",
        "snapshots_path": tmp_path / "snapshots.jsonl",
        "facts_path": tmp_path / "facts.jsonl",
        "actions_path": tmp_path / "actions.jsonl",
        "clock": lambda: 100.0,
    }
    base = open_kernel(**options)
    kernel, log = base
    _grant(kernel)
    result = kernel.write(
        subject="alice",
        target="docs/a.md",
        data=b"one",
        base_snapshot=kernel.snapshot.snapshot_id,
        expected_blob=None,
    )
    assert result.status.value == "ok"
    # 写了，但快照链**没有**跟着长：默认不是每步都存。
    assert log.latest().snapshot_id != kernel.snapshot.snapshot_id
    # 两张表里已经有这一对了（那才是回滚依据）。
    assert len(kernel.commands) == 1
    assert kernel.commands.reverses()[0].command is not None


def test_open_kernel_persists_every_write_only_when_asked(tmp_path: Path) -> None:
    options = {
        "paths": ("docs/",),
        "objects_dir": tmp_path / "objects",
        "snapshots_path": tmp_path / "snapshots.jsonl",
        "facts_path": tmp_path / "facts.jsonl",
        "actions_path": tmp_path / "actions.jsonl",
        "clock": lambda: 100.0,
        "snapshot_every_write": True,
    }
    kernel, log = open_kernel(**options)
    _grant(kernel)
    result = kernel.write(
        subject="alice",
        target="docs/a.md",
        data=b"one",
        base_snapshot=kernel.snapshot.snapshot_id,
        expected_blob=None,
    )
    assert result.status.value == "ok"
    assert log.latest() == kernel.snapshot

    reopened, _ = open_kernel(**options)
    assert reopened.workspace.current.snapshot_id == kernel.snapshot.snapshot_id
    assert reopened.read(subject="alice", target="docs/a.md").data == b"one"
