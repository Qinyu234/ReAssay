"""Suite A — append-only tables refuse both UPDATE and DELETE.

`docs/engineering/schema_and_contracts.md` §1.6 declares the guard triggers and §2.1 states
the rule in prose ("Zero UPDATE/DELETE paths over ...").  A guard that only
covers one of the two verbs is a silent history-rewrite hole, so each table is
checked for both, and checked to still accept INSERTs (an over-eager trigger
that blocks appends is just as wrong).
"""

from __future__ import annotations

import sqlite3

import pytest

from ddl_support import (
    seed_context_event,
    seed_snapshot,
    seed_span_end,
    seed_span_event,
    seed_span_start,
    seed_tx,
)

APPEND_ONLY_TABLES = [
    "tx_log",
    "context_events",
    "session_grants",
    "meta_presets",
    "trace_span_starts",
    "trace_span_ends",
    "trace_span_events",
]

_UPDATE_SQL = {
    "tx_log": "UPDATE tx_log SET writer_principal = 'attacker'",
    "context_events": "UPDATE context_events SET role = 'system_summary'",
    "session_grants": "UPDATE session_grants SET max_depth = 99",
    "meta_presets": "UPDATE meta_presets SET system_prompt = 'pwned'",
    "trace_span_starts": "UPDATE trace_span_starts SET name = 'rewritten'",
    "trace_span_ends": "UPDATE trace_span_ends SET status_code = 'ERROR'",
    "trace_span_events": "UPDATE trace_span_events SET name = 'rewritten'",
}


@pytest.fixture()
def populated(db, world):
    """One row in every append-only table, all reachable from a seeded world."""
    seed_tx(db, world)
    seed_context_event(db, world.context_id, seq=1)
    seed_span_start(db, span_id="a" * 16, session_id=world.session_id)
    seed_span_end(db, span_id="a" * 16)
    seed_span_event(db, span_id="a" * 16)
    return db


@pytest.mark.parametrize("table", APPEND_ONLY_TABLES)
def test_update_is_rejected(populated, table):
    with pytest.raises(sqlite3.IntegrityError):
        populated.execute(_UPDATE_SQL[table])


@pytest.mark.parametrize("table", APPEND_ONLY_TABLES)
def test_delete_is_rejected(populated, table):
    with pytest.raises(sqlite3.IntegrityError):
        populated.execute(f"DELETE FROM {table}")  # noqa: S608


@pytest.mark.parametrize("table", APPEND_ONLY_TABLES)
def test_rows_survive_the_rejected_mutations(populated, table):
    """After both refusals, exactly the original rows are still there, unchanged."""
    before = [tuple(r) for r in populated.execute(f"SELECT * FROM {table}").fetchall()]  # noqa: S608
    assert before, f"{table} was not seeded"
    for stmt in (_UPDATE_SQL[table], f"DELETE FROM {table}"):  # noqa: S608
        with pytest.raises(sqlite3.IntegrityError):
            populated.execute(stmt)
    after = [tuple(r) for r in populated.execute(f"SELECT * FROM {table}").fetchall()]  # noqa: S608
    assert after == before


def _append_one(con, table: str, world) -> None:
    if table == "tx_log":
        # A second *reversible* commit needs its own base: the partial unique
        # index `uq_tx_log_reversible_base` forbids two reversible commits from
        # the same base_snap_id (that guard gets its own test below).
        seed_snapshot(con, world.wp_id, "snap-0002", world.tree_sha256,
                      parent_snap_id=world.snap_id, hlc_wall_ms=2)
        seed_snapshot(con, world.wp_id, "snap-0003", world.tree_sha256,
                      parent_snap_id="snap-0002", hlc_wall_ms=3)
        seed_tx(con, world, base_snap_id="snap-0002", new_snap_id="snap-0003")
    elif table == "context_events":
        seed_context_event(con, world.context_id, seq=2)
    elif table == "session_grants":
        con.execute(
            "INSERT INTO session_grants (grant_id, allowed_ops_json, wp_scopes_json, max_depth)"
            " VALUES ('grant-0002','[]','{}',0)"
        )
    elif table == "meta_presets":
        con.execute(
            "INSERT INTO meta_presets (preset_id, name, system_prompt, tool_defs_json,"
            " edit_lowering_adapter, created_at_ms) VALUES ('preset-0002','p2','s','[]','x',2)"
        )
    elif table == "trace_span_starts":
        seed_span_start(con, span_id="b" * 16, session_id=world.session_id)
    elif table == "trace_span_ends":
        seed_span_start(con, span_id="c" * 16, session_id=world.session_id)
        seed_span_end(con, span_id="c" * 16)
    elif table == "trace_span_events":
        seed_span_event(con, span_id="a" * 16, hlc=(9, 0))
    else:  # pragma: no cover
        raise AssertionError(table)


@pytest.mark.parametrize("table", APPEND_ONLY_TABLES)
def test_insert_is_still_allowed(populated, world, table):
    """Append-only must mean *append*: the guards cannot block the append path."""
    before = populated.execute(f"SELECT COUNT(*) FROM {table}").fetchone()[0]  # noqa: S608
    _append_one(populated, table, world)
    after = populated.execute(f"SELECT COUNT(*) FROM {table}").fetchone()[0]  # noqa: S608
    assert after == before + 1, f"{table} rejected a legal append"


def test_trace_end_requires_a_start(db):
    """`trace_span_ends` is a start's terminal record, not a free-standing row."""
    with pytest.raises(sqlite3.IntegrityError):
        db.execute(
            "INSERT INTO trace_span_ends (span_id, end_time_ns, hlc_wall_ms, hlc_counter,"
            " status_code) VALUES (?,?,?,?,?)",
            ("f" * 16, 1, 1, 0, "OK"),
        )


def test_trace_span_status_codes_are_typed(db, world):
    seed_span_start(db, span_id="d" * 16, session_id=world.session_id)
    with pytest.raises(sqlite3.IntegrityError):
        seed_span_end(db, span_id="d" * 16, status_code="MAYBE")
