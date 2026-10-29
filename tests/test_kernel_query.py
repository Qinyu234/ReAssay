"""只读对账层：DuckDB 查 JSONL；没有 duckdb 时显式跳过。"""

from __future__ import annotations

from pathlib import Path

import pytest

duckdb = pytest.importorskip("duckdb")

from reassay.kernel import (  # noqa: E402
    FactKind,
    LedgerQuery,
    PersistentActionJournal,
    PersistentFactLog,
    SnapshotLog,
    VersionedWorkspace,
)


def _state(tmp_path: Path) -> tuple[Path, Path]:
    facts_path = tmp_path / "facts.jsonl"
    facts = PersistentFactLog(facts_path)
    facts.append(
        kind=FactKind.OBSERVATION,
        subject="alice",
        snapshot="s1",
        trace_id="t" * 32,
        payload='{"a":1}',
        at=1.0,
    )
    facts.append(
        kind=FactKind.VERIFICATION,
        subject="bob",
        snapshot="s1",
        trace_id="t" * 32,
        payload='{"ok":true}',
        at=2.0,
    )
    actions_path = tmp_path / "actions.jsonl"
    actions = PersistentActionJournal(actions_path)
    actions.begin(
        action_id="a1",
        capability="write",
        target="docs/a.md",
        actor="alice",
        trace_id="t" * 32,
        snapshot="s1",
        now=1.0,
    )
    actions.claim("a1", owner="worker", lease_seconds=10.0, now=2.0)
    return facts_path, actions_path


def test_summary_and_pending(tmp_path: Path) -> None:
    facts_path, actions_path = _state(tmp_path)
    with LedgerQuery(facts_path=facts_path, actions_path=actions_path) as db:
        summary = db.summary()
        assert summary["facts"] == 2
        assert summary["actions"] == 1
        assert summary["pending"] == 1
        assert db.pending()[0]["action_id"] == "a1"
        assert db.pending()[0]["lease_owner"] == "worker"


def test_query_and_recent_facts(tmp_path: Path) -> None:
    facts_path, _ = _state(tmp_path)
    with LedgerQuery(facts_path=facts_path) as db:
        rows = db.query(
            "SELECT kind, count(*) AS n FROM facts GROUP BY kind ORDER BY kind"
        )
        assert rows == [
            {"kind": "observation", "n": 1},
            {"kind": "verification", "n": 1},
        ]
        recent = db.recent_facts(1)
        assert recent[0]["seq"] == 2


def test_empty_state_is_queryable(tmp_path: Path) -> None:
    with LedgerQuery(
        facts_path=tmp_path / "missing.jsonl",
        actions_path=tmp_path / "missing-actions.jsonl",
    ) as db:
        assert db.summary()["facts"] == 0
        assert db.pending() == []


def test_export_parquet(tmp_path: Path) -> None:
    facts_path, _ = _state(tmp_path)
    destination = tmp_path / "facts.parquet"
    with LedgerQuery(facts_path=facts_path) as db:
        db.export_parquet("SELECT * FROM facts", destination)
    assert destination.exists()
    assert destination.stat().st_size > 0
