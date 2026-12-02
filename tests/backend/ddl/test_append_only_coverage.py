"""Suite A — append-only coverage: what the DDL guards, and what it does not.

**KNOWN SPEC BUG (reported; `docs/` is not ours to edit).**

`schema_and_contracts.md` §2.1 states:

    Zero UPDATE/DELETE paths over `file_blobs`, `file_trees`, `snapshots`,
    `ast_programs`, `source_invocations`, `tx_log`, `domain_compensations`,
    `context_events`, `session_grants`, `meta_presets`, and `trace_span_*`
    (reinforced by SQLite triggers above).

The trigger block hedges ("representative set; Phase-0 migration covers all
immutable tables") — and the published DDL guards only **7 of the 13** named
tables.  The rest rely on foreign-key checking, which is not the same guarantee:
an FK refuses only while some *other* row still points at the row, and an
unguarded referrer can always be removed first.

Three demonstrable consequences, each pinned below:

1. `file_blobs` has no inbound FK at all => `DELETE FROM file_blobs` **always**
   succeeds.  A stray purge can drop a blob another workspace's tree still names
   by hash; the mark-and-sweep reachability rule exists only in prose.
2. `source_invocations`, `domain_compensations` delete freely; `ast_programs` is
   protected only by `source_invocations`' FK, so deleting invocations first
   releases it too.
3. `snapshots` + `file_trees` are protected only by `branches` and `tx_log`.  On
   a branch with no commits yet, deleting `sessions` then `branches` erases the
   whole snapshot tree with no trigger firing.  (A *committed* branch is
   protected — by the guarded `tx_log`, not by its own guard.)

The strict `xfail`s encode the invariant §2.1 *states*; they turn into an XPASS
failure when the DDL is fixed, which is the cue to delete the marker.
"""

from __future__ import annotations

import sqlite3

import pytest

from ddl_support import count, seed_snapshot, seed_tx

# §2.1's prose list plus the three trace tables (§1.5).  Sorted, transcribed once.
NAMED_APPEND_ONLY = [
    "ast_programs",
    "context_events",
    "domain_compensations",
    "file_blobs",
    "file_trees",
    "meta_presets",
    "session_grants",
    "snapshots",
    "source_invocations",
    "trace_span_ends",
    "trace_span_events",
    "trace_span_starts",
    "tx_log",
]

# What the published trigger block guards today, both verbs.
GUARDED_TODAY = [
    "context_events",
    "meta_presets",
    "session_grants",
    "trace_span_ends",
    "trace_span_events",
    "trace_span_starts",
    "tx_log",
]

UNGUARDED_TODAY = sorted(set(NAMED_APPEND_ONLY) - set(GUARDED_TODAY))


def _guarded_tables(con: sqlite3.Connection) -> list[str]:
    """Named append-only tables that carry *both* an UPDATE and a DELETE guard."""
    out = []
    for table in NAMED_APPEND_ONLY:
        if _trigger_verbs(con, table) >= {"UPDATE", "DELETE"}:
            out.append(table)
    return out


def _trigger_verbs(con: sqlite3.Connection, table: str) -> set[str]:
    """The DML verbs a table's RAISE(ABORT) triggers cover."""
    rows = con.execute(
        "SELECT sql FROM sqlite_master WHERE type='trigger' AND tbl_name = ?", (table,)
    ).fetchall()
    verbs: set[str] = set()
    for (sql,) in rows:
        flat = " ".join((sql or "").split()).upper()
        if "RAISE(ABORT" not in flat:
            continue
        if "BEFORE UPDATE" in flat:
            verbs.add("UPDATE")
        if "BEFORE DELETE" in flat:
            verbs.add("DELETE")
    return verbs


# --------------------------------------------------------------------------- #
# Census (non-strict: a drift alarm)
# --------------------------------------------------------------------------- #

def test_named_append_only_list_is_stable():
    """Meta-test: §2.1's list is transcribed once, here, and never grows silently."""
    assert len(NAMED_APPEND_ONLY) == 13
    assert NAMED_APPEND_ONLY == sorted(NAMED_APPEND_ONLY)
    assert {"tx_log", "file_blobs", "snapshots", "context_events"} <= set(NAMED_APPEND_ONLY)


def test_guarded_census_is_pinned(db):
    assert _guarded_tables(db) == GUARDED_TODAY, (
        "the set of guarded append-only tables changed. If the DDL was fixed, move "
        "tables from UNGUARDED_TODAY to GUARDED_TODAY and drop the xfail markers."
    )
    assert UNGUARDED_TODAY == ["ast_programs", "domain_compensations", "file_blobs",
                               "file_trees", "snapshots", "source_invocations"]


def test_guarded_tables_guard_both_verbs(db):
    """A table guarded against UPDATE but not DELETE is a rewrite hole."""
    for table in GUARDED_TODAY:
        assert _trigger_verbs(db, table) >= {"UPDATE", "DELETE"}, (
            f"{table} is only guarded against {_trigger_verbs(db, table)}"
        )


# --------------------------------------------------------------------------- #
# The gaps, demonstrated (non-strict)
# --------------------------------------------------------------------------- #

def test_file_blobs_accepts_delete(db, world):
    """No inbound FK, no guard: a raw DELETE always works on the CAS index."""
    db.execute(
        "INSERT INTO file_blobs (blob_sha256, raw_size, stored_size,"
        " created_hlc_wall_ms, created_hlc_counter) VALUES (?,?,?,?,?)",
        (b"\x5a" * 32, 3, 3, 1, 0),
    )
    assert count(db, "file_blobs") == 1
    db.execute("DELETE FROM file_blobs")
    assert count(db, "file_blobs") == 0


def test_source_invocations_and_domain_compensations_accept_delete(db, world):
    db.execute(
        "INSERT INTO domain_compensations (domain, entity_id, writer_principal,"
        " comp_op, prior_state_json, hlc_wall_ms, hlc_counter)"
        " VALUES ('context','e','p','comp.select_context_prefix','{}',9,0)"
    )
    db.execute(
        "INSERT INTO source_invocations (invocation_id, wp_id, principal_id,"
        " raw_source_text, cwd, scope_hash, compile_status, compile_error_json,"
        " hlc_wall_ms, hlc_counter)"
        " VALUES ('inv-x','wp-0001','p','ls','.',?,'SYNTAX_ERR','{}',1,0)",
        (b"\x66" * 32,),
    )
    for table in ("domain_compensations", "source_invocations"):
        assert count(db, table) == 1
        db.execute(f"DELETE FROM {table}")  # noqa: S608 - pinned list
        assert count(db, table) == 0


def test_ast_program_is_released_by_deleting_its_invocations(db, world):
    """`ast_programs`' only protection is source_invocations' FK — and that is unguarded."""
    ast = b"\x33" * 32
    db.execute("INSERT INTO ast_programs VALUES (?,?,?,?,?,?)", (ast, "g", "c", "{}", 1, 1))
    db.execute(
        "INSERT INTO source_invocations (invocation_id, wp_id, principal_id, ast_sha256,"
        " raw_source_text, cwd, scope_hash, compile_status, hlc_wall_ms, hlc_counter)"
        " VALUES ('i1','wp-0001','p',?,'ls','.',?,'OK',1,0)",
        (ast, b"\x44" * 32),
    )
    with pytest.raises(sqlite3.IntegrityError):
        db.execute("DELETE FROM ast_programs")  # FK holds while the invocation exists
    db.execute("DELETE FROM source_invocations")  # unguarded
    db.execute("DELETE FROM ast_programs")        # now released
    assert count(db, "ast_programs") == 0


def test_uncommitted_history_can_be_erased_with_no_trigger_firing(db, world):
    """The exploit: on a branch with no commits, nothing guards snapshots or trees.

    `sessions` and `branches` are outside §2.1's list, so neither has a guard;
    removing them releases the FKs that were the *only* protection.
    """
    seed_snapshot(db, world.wp_id, "snap-0002", world.tree_sha256,
                  parent_snap_id=world.snap_id, hlc_wall_ms=2)
    assert count(db, "snapshots") == 2

    db.execute("DELETE FROM sessions")
    db.execute("DELETE FROM branches")
    db.execute("DELETE FROM snapshots")
    db.execute("DELETE FROM file_trees")

    assert count(db, "snapshots") == 0
    assert count(db, "file_trees") == 0


def test_committed_history_is_protected_by_tx_log_not_by_its_own_guard(db, world):
    """Why the gap is *contained* today: the guarded `tx_log` pins the branch."""
    seed_tx(db, world)
    db.execute("DELETE FROM sessions")
    with pytest.raises(sqlite3.IntegrityError):
        db.execute("DELETE FROM branches")
    assert count(db, "branches") == 1


# --------------------------------------------------------------------------- #
# The invariant §2.1 states (strict xfail until the DDL is fixed)
# --------------------------------------------------------------------------- #

@pytest.mark.xfail(
    strict=True,
    reason="SPEC BUG: schema_and_contracts.md §2.1 names 13 append-only tables but "
           "only 7 have guard triggers.",
)
def test_every_named_append_only_table_is_guarded(db):
    missing = sorted(set(NAMED_APPEND_ONLY) - set(_guarded_tables(db)))
    assert not missing, (
        f"declared append-only in §2.1 but unguarded (UPDATE/DELETE silently "
        f"rewrites history): {missing}"
    )


@pytest.mark.xfail(
    strict=True,
    reason="SPEC BUG: file_blobs / source_invocations / domain_compensations accept "
           "DELETE even though no FK could protect them either.",
)
def test_unreferenced_append_only_rows_refuse_delete(db, world):
    """Tables with no inbound FK must be guarded by a trigger, or not at all."""
    db.execute(
        "INSERT INTO file_blobs (blob_sha256, raw_size, stored_size,"
        " created_hlc_wall_ms, created_hlc_counter) VALUES (?,?,?,?,?)",
        (b"\x77" * 32, 1, 1, 1, 0),
    )
    db.execute(
        "INSERT INTO domain_compensations (domain, entity_id, writer_principal,"
        " comp_op, prior_state_json, hlc_wall_ms, hlc_counter)"
        " VALUES ('context','e','p','comp.select_context_prefix','{}',9,0)"
    )
    db.execute(
        "INSERT INTO source_invocations (invocation_id, wp_id, principal_id,"
        " raw_source_text, cwd, scope_hash, compile_status, compile_error_json,"
        " hlc_wall_ms, hlc_counter)"
        " VALUES ('inv-y','wp-0001','p','ls','.',?,'SYNTAX_ERR','{}',1,0)",
        (b"\x67" * 32,),
    )
    for table in ("file_blobs", "domain_compensations", "source_invocations"):
        with pytest.raises(sqlite3.IntegrityError):
            db.execute(f"DELETE FROM {table}")  # noqa: S608 - pinned list
