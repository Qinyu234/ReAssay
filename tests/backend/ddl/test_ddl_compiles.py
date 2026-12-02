"""Suite A — the DDL law compiles and its object census is pinned.

A doc edit that drops a table, a trigger or an index must fail here, loudly,
before anyone can write backend code that quietly relies on the newer shape.
"""

from __future__ import annotations

import sqlite3

import pytest

from ddl_support import (
    EXPECTED_BLOCK_COUNT,
    count,
    extract_sql_blocks,
    explicit_index_names,
    table_names,
    trigger_names,
)

# --------------------------------------------------------------------------- #
# Pinned census — discovered from the current document, pinned on purpose.
# --------------------------------------------------------------------------- #

EXPECTED_TABLES = [
    "ast_programs",
    "branches",
    "context_events",
    "context_send_reservations",
    "context_streams",
    "derived_views",
    "domain_compensations",
    "exec_tickets",
    "file_blobs",
    "file_trees",
    "meta_app_connectors",
    "meta_endpoints",
    "meta_presets",
    "meta_workspace_roots",
    "meta_workspaces",
    "session_grants",
    "sessions",
    "snapshots",
    "source_invocations",
    "staged_reads",
    "trace_span_ends",
    "trace_span_events",
    "trace_span_starts",
    "turn_tokens",
    "tx_log",
    "workspace_copy_mounts",
]
EXPECTED_TABLE_COUNT = 26

EXPECTED_TRIGGERS = [
    "trg_ctx_archived_no_event",
    "trg_ctx_archived_no_send",
    "trg_ctx_archived_no_upd",
    "trg_ctx_monotonic_taint",
    "trg_no_del_ctx_events",
    "trg_no_del_grants",
    "trg_no_del_presets",
    "trg_no_del_trace_ends",
    "trg_no_del_trace_events",
    "trg_no_del_trace_starts",
    "trg_no_del_tx_log",
    "trg_no_upd_ctx_events",
    "trg_no_upd_grants",
    "trg_no_upd_presets",
    "trg_no_upd_trace_ends",
    "trg_no_upd_trace_events",
    "trg_no_upd_trace_starts",
    "trg_no_upd_tx_log",
    "trg_session_monotonic_taint",
]
EXPECTED_TRIGGER_COUNT = 19

# Only explicitly declared indexes; sqlite_autoindex_* are implied by constraints.
EXPECTED_EXPLICIT_INDEXES = [
    "idx_exec_tickets_token",
    "idx_snapshots_wp_hlc",
    "idx_staged_reads_expiry",
    "idx_staged_reads_turn",
    "idx_trace_starts_branch",
    "idx_trace_starts_session",
    "idx_turn_tokens_sess_active",
    "idx_tx_log_branch_seq",
    "uq_ctx_send_active",
    "uq_tx_log_reversible_base",
]
EXPECTED_EXPLICIT_INDEX_COUNT = 10


def test_schema_document_has_exactly_seven_sql_blocks(ddl_blocks):
    """The block count is pinned so a doc edit cannot silently drop DDL."""
    assert len(ddl_blocks) == EXPECTED_BLOCK_COUNT
    assert [b.index for b in ddl_blocks] == list(range(EXPECTED_BLOCK_COUNT))
    # Document order is a hard dependency: PRAGMAs first, triggers/indexes last.
    assert "PRAGMA foreign_keys" in ddl_blocks[0].text
    assert "CREATE TRIGGER" in ddl_blocks[-1].text
    assert "CREATE TABLE" not in ddl_blocks[0].text
    for block in ddl_blocks[1:-1]:
        assert "CREATE TABLE" in block.text, f"block #{block.index} declares no tables"


def test_extraction_is_deterministic(schema_doc):
    """Two independent extractions of the same document agree (no regex luck)."""
    first = extract_sql_blocks(schema_doc.read_text(encoding="utf-8"))
    second = extract_sql_blocks(schema_doc.read_text(encoding="utf-8"))
    assert [b.text for b in first] == [b.text for b in second]
    assert len(first) == EXPECTED_BLOCK_COUNT


def test_all_blocks_execute_in_document_order(ddl_blocks):
    """Each block executes on the state left by its predecessors — no reordering works."""
    con = sqlite3.connect(":memory:", isolation_level=None)
    try:
        for i, block in enumerate(ddl_blocks):
            try:
                con.executescript(block.text)
            except sqlite3.Error as exc:  # pragma: no cover - failure path
                pytest.fail(f"DDL block #{i} (doc line {block.first_line_no}) failed: {exc}")
    finally:
        con.close()


def test_table_census_is_pinned(db):
    assert table_names(db) == EXPECTED_TABLES
    assert len(EXPECTED_TABLES) == EXPECTED_TABLE_COUNT


def test_trigger_census_is_pinned(db):
    assert trigger_names(db) == EXPECTED_TRIGGERS
    assert len(EXPECTED_TRIGGERS) == EXPECTED_TRIGGER_COUNT


def test_explicit_index_census_is_pinned(db):
    assert explicit_index_names(db) == EXPECTED_EXPLICIT_INDEXES
    assert len(EXPECTED_EXPLICIT_INDEXES) == EXPECTED_EXPLICIT_INDEX_COUNT


def test_every_append_only_table_has_both_guards(db):
    """Append-only is only append-only if both UPDATE and DELETE are refused."""
    for table in ("tx_log", "context_events", "session_grants", "meta_presets",
                  "trace_span_starts", "trace_span_ends", "trace_span_events"):
        triggers = db.execute(
            "SELECT name FROM sqlite_master WHERE type='trigger' "
            "AND tbl_name = ? AND sql LIKE '%RAISE(ABORT%'",
            (table,),
        ).fetchall()
        names = [r[0] for r in triggers]
        assert len(names) >= 2, f"{table} has fewer than two guard triggers: {names}"
        joined = " ".join(
            db.execute("SELECT sql FROM sqlite_master WHERE name = ?", (n,)).fetchone()[0]
            for n in names
        ).upper()
        assert "BEFORE UPDATE" in joined, f"{table} has no BEFORE UPDATE guard"
        assert "BEFORE DELETE" in joined, f"{table} has no BEFORE DELETE guard"


def test_foreign_keys_are_enabled(db):
    """The PRAGMA block must actually take effect on the connection."""
    assert db.execute("PRAGMA foreign_keys").fetchone()[0] == 1


def test_seeded_world_is_accepted_by_the_schema(db, world):
    """The seed helpers produce rows every constraint accepts — the tests' own baseline."""
    assert world.wp_id
    for table in ("meta_workspaces", "meta_workspace_roots", "file_trees", "snapshots",
                  "branches", "meta_presets", "meta_endpoints", "session_grants",
                  "context_streams", "sessions"):
        assert count(db, table) >= 1, f"seed_world left {table} empty"
