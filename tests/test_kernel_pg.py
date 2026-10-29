r"""PostgreSQL 台账：真库集成测试（没有 DSN 时显式跳过）。

运行方式：

```powershell
$env:REASSAY_TEST_PG_DSN = "postgresql://postgres@127.0.0.1:5432/postgres"
.\.venv\Scripts\python.exe -m pytest tests/test_kernel_pg.py -q
```
"""

from __future__ import annotations

import os
import uuid
from pathlib import Path
from typing import Iterator

import pytest

psycopg = pytest.importorskip("psycopg")

from reassay.kernel import (  # noqa: E402
    FactKind,
    Grant,
    LedgerUnavailable,
    PgLedger,
    Quote,
    open_pg_kernel,
)


def _dsn() -> str:
    value = os.environ.get("REASSAY_TEST_PG_DSN", "")
    if not value:
        pytest.skip("没有设置 REASSAY_TEST_PG_DSN；PostgreSQL 集成测试跳过。")
    return value


@pytest.fixture()
def ledger() -> Iterator[PgLedger]:
    dsn = _dsn()
    schema = f"reassay_test_{uuid.uuid4().hex[:12]}"
    instance = PgLedger(dsn, schema=schema)
    instance.initialize()
    try:
        yield instance
    finally:
        instance.connection.execute(f"DROP SCHEMA IF EXISTS {schema} CASCADE")
        instance.connection.commit()
        instance.close()


def test_schema_has_partitions(ledger: PgLedger) -> None:
    partitions = ledger.fact_partitions()
    assert "facts_default" in partitions
    assert any(name.startswith("facts_") and name != "facts_default" for name in partitions)


def test_facts_append_reload_and_verify(ledger: PgLedger) -> None:
    facts = ledger.facts()
    first = facts.append(
        kind=FactKind.OBSERVATION,
        subject="alice",
        snapshot="s1",
        trace_id="t" * 32,
        payload='{"a":1}',
        at=1.0,
    )
    second = facts.append(
        kind=FactKind.VERIFICATION,
        subject="bob",
        snapshot="s1",
        trace_id="t" * 32,
        payload='{"ok":true}',
        at=2.0,
        evidence='{"payloadType":"x","payload":"eA==","signatures":[]}',
    )
    assert second.previous == first.digest

    reloaded = ledger.facts()
    assert reloaded.entries() == facts.entries()
    reloaded.verify()


def test_facts_chain_tamper_is_detected(ledger: PgLedger) -> None:
    facts = ledger.facts()
    facts.append(
        kind=FactKind.OBSERVATION,
        subject="alice",
        snapshot="s1",
        trace_id="t" * 32,
        payload='{"a":1}',
        at=1.0,
    )
    ledger.connection.execute(
        f"UPDATE {ledger.schema}.facts SET payload_text = '{{\"a\":999}}'"
    )
    ledger.connection.commit()
    with pytest.raises(Exception):
        ledger.facts()


def test_actions_lease_and_reconcile(ledger: PgLedger) -> None:
    journal = ledger.actions()
    journal.begin(
        action_id="a1",
        capability="write",
        target="docs/a.md",
        actor="alice",
        trace_id="t" * 32,
        snapshot="s1",
        now=1.0,
    )
    claimed = journal.claim("a1", owner="worker-1", lease_seconds=10.0, now=2.0)
    assert claimed.lease_owner == "worker-1"
    with pytest.raises(Exception):
        journal.claim("a1", owner="worker-2", lease_seconds=10.0, now=3.0)
    assert [action.action_id for action in journal.expired(now=20.0)] == ["a1"]
    journal.reconcile_expired(now=20.0, succeeded=True, detail="found")

    reloaded = ledger.actions()
    action = reloaded.get("a1")
    assert action.state.value == "succeeded"
    assert action.lease_owner is None
    assert reloaded.pending() == ()


def test_budget_round_trip(ledger: PgLedger) -> None:
    budget = ledger.budget(limit=100)
    reservation = budget.reserve(Quote("q1", 30), now=1.0)
    assert budget.remaining == 70
    budget.settle(reservation.reservation_id, 20)
    assert budget.spent == 20
    assert budget.remaining == 80

    reopened = ledger.budget(limit=100)
    assert reopened.spent == 20
    assert reopened.remaining == 80


def test_budget_quote_violation_is_recorded(ledger: PgLedger) -> None:
    budget = ledger.budget(limit=100)
    reservation = budget.reserve(Quote("q1", 10), now=1.0)
    with pytest.raises(Exception):
        budget.settle(reservation.reservation_id, 20)
    reopened = ledger.budget(limit=100)
    assert reopened.spent == 20


def test_snapshot_index_records_commit(tmp_path: Path, ledger: PgLedger) -> None:
    from reassay.kernel import GitHistory, LooseObjectStore, VersionedWorkspace

    store = LooseObjectStore(tmp_path / "objects")
    workspace = VersionedWorkspace(paths=("docs/",), store=store)
    git = GitHistory(tmp_path / "repo")
    commit = git.commit_snapshot(workspace.current, store=store, at=1.0)
    index = ledger.snapshots()
    index.record(workspace.current, commit_id=commit, at=1.0)
    index.record(workspace.current, commit_id=commit, at=1.0)
    assert index.commit_for(workspace.current.snapshot_id) == commit
    assert index.load()[0] == workspace.current


def test_snapshot_index_rebuilds_from_git(tmp_path: Path, ledger: PgLedger) -> None:
    from reassay.kernel import GitHistory, LooseObjectStore, VersionedWorkspace

    store = LooseObjectStore(tmp_path / "objects")
    workspace = VersionedWorkspace(paths=("docs/",), store=store)
    git = GitHistory(tmp_path / "repo")
    git.commit_snapshot(workspace.current, store=store, at=1.0)
    workspace.write(
        "docs/a.md",
        b"one",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=None,
    )
    git.commit_snapshot(workspace.current, store=store, at=2.0)
    index = ledger.snapshots()
    index.rebuild_from_git(git)
    assert index.load() == workspace.history()


def test_open_pg_kernel_survives_restart(tmp_path: Path) -> None:
    dsn = _dsn()
    schema = f"reassay_kernel_{uuid.uuid4().hex[:12]}"
    state = tmp_path / "state"
    options = {
        "paths": ("docs/",),
        "state_dir": str(state),
        "dsn": dsn,
        "schema": schema,
        "limit_micro": 1000,
        "clock": lambda: 100.0,
    }
    kernel, log, ledger = open_pg_kernel(**options)
    try:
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
    finally:
        ledger.close()

    reopened, _, reopened_ledger = open_pg_kernel(**options)
    try:
        assert reopened.workspace.current.snapshot_id == kernel.snapshot.snapshot_id
        assert reopened.read(subject="alice", target="docs/a.md").data == b"one"
        reopened.facts.verify()
        assert reopened.journal.get(result.action_id).state.value == "succeeded"
    finally:
        reopened_ledger.connection.execute(
            f"DROP SCHEMA IF EXISTS {schema} CASCADE"
        )
        reopened_ledger.connection.commit()
        reopened_ledger.close()


def test_missing_psycopg_is_explicit(monkeypatch: pytest.MonkeyPatch) -> None:
    import builtins

    real_import = builtins.__import__

    def fail(name: str, *args: object, **kwargs: object) -> object:
        if name == "psycopg":
            raise ModuleNotFoundError("psycopg")
        return real_import(name, *args, **kwargs)

    monkeypatch.setattr(builtins, "__import__", fail)
    with pytest.raises(LedgerUnavailable):
        PgLedger("postgresql:///none", connect=False)
