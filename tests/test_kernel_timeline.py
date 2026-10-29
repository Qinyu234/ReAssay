"""只读时间线：快照链 + 动作台账 + 事实链。"""

from __future__ import annotations

from pathlib import Path

import pytest

from reassay.kernel import (
    Grant,
    Timeline,
    open_kernel,
)


def _make_state(tmp_path: Path) -> dict[str, object]:
    options: dict[str, object] = {
        "paths": ("docs/",),
        "objects_dir": tmp_path / "objects",
        "snapshots_path": tmp_path / "snapshots.jsonl",
        "facts_path": tmp_path / "facts.jsonl",
        "actions_path": tmp_path / "actions.jsonl",
        "clock": lambda: 100.0,
    }
    kernel, log = open_kernel(**options)  # type: ignore[arg-type]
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
    assert result.status.value == "ok"
    log.append(kernel.snapshot)
    kernel.journal.begin(
        action_id="manual",
        capability="write",
        target="docs/a.md",
        actor="alice",
        trace_id="t" * 32,
        snapshot=kernel.snapshot.snapshot_id,
        now=1.0,
    )
    return options


def test_empty_timeline_does_not_create_files(tmp_path: Path) -> None:
    timeline = Timeline.open(state_dir=tmp_path, paths=("docs/",))
    summary = timeline.summary()
    assert summary.snapshots == 1  # 内存里的空基线，不落盘
    assert summary.pending == 0
    assert summary.facts == 0
    assert not (tmp_path / "snapshots.jsonl").exists()
    assert not (tmp_path / "facts.jsonl").exists()
    assert not (tmp_path / "actions.jsonl").exists()


def test_timeline_summary_history_and_pending(tmp_path: Path) -> None:
    _make_state(tmp_path)
    timeline = Timeline.open(state_dir=tmp_path, paths=("docs/",))
    summary = timeline.summary()
    assert summary.snapshots == 2
    assert summary.facts >= 2
    assert summary.pending == 1
    assert summary.current == timeline.current.snapshot_id
    assert [item.action_id for item in timeline.pending()] == ["manual"]

    history = timeline.history()
    assert [snapshot.ordinal for snapshot in history] == [0, 1]
    difference = timeline.latest_diff()
    assert difference is not None
    assert difference.paths == ("docs/a.md",)
    assert difference.changes[0].kind.value == "added"


def test_timeline_reads_historical_snapshot(tmp_path: Path) -> None:
    _make_state(tmp_path)
    timeline = Timeline.open(state_dir=tmp_path, paths=("docs/",))
    old = timeline.history()[0]
    with pytest.raises(Exception):
        timeline.read(old.snapshot_id, "docs/a.md")


def test_timeline_recent_facts_limit(tmp_path: Path) -> None:
    _make_state(tmp_path)
    timeline = Timeline.open(state_dir=tmp_path, paths=("docs/",))
    assert timeline.recent_facts(0) == ()
    assert len(timeline.recent_facts(1)) == 1
    with pytest.raises(ValueError):
        timeline.recent_facts(-1)
