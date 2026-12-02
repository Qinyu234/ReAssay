"""Suite A — `tainted_private` is monotonic (0 -> 1 only), for sessions and contexts.

`docs/authority.md` §2 and `schema_and_contracts.md` §2.3 both call this out:
the flip happens synchronously pre-read and can never be undone, including
across `/compact`, preset switch and prefix fork.  The DDL enforces it with two
triggers (`trg_ctx_monotonic_taint`, `trg_session_monotonic_taint`).

The un-taint direction is the dangerous one (it would launder private bytes into
a public-egress session), so it is pinned explicitly in both directions.
"""

from __future__ import annotations

import sqlite3

import pytest

from ddl_support import seed_context, seed_session


def _set_taint_ctx(con, context_id: str, value: int) -> None:
    con.execute("UPDATE context_streams SET tainted_private = ? WHERE context_id = ?",
                (value, context_id))


def _set_taint_session(con, session_id: str, value: int) -> None:
    con.execute("UPDATE sessions SET tainted_private = ? WHERE session_id = ?",
                (value, session_id))


# --------------------------------------------------------------------------- #
# sessions
# --------------------------------------------------------------------------- #

def test_session_taint_0_to_1_is_allowed(db, world):
    _set_taint_session(db, world.session_id, 1)
    got = db.execute("SELECT tainted_private FROM sessions WHERE session_id = ?",
                     (world.session_id,)).fetchone()[0]
    assert got == 1


def test_session_taint_1_to_0_is_rejected(db, world):
    _set_taint_session(db, world.session_id, 1)
    with pytest.raises(sqlite3.IntegrityError):
        _set_taint_session(db, world.session_id, 0)
    got = db.execute("SELECT tainted_private FROM sessions WHERE session_id = ?",
                     (world.session_id,)).fetchone()[0]
    assert got == 1, "the refused un-taint must leave the row tainted"


def test_session_taint_stays_1_on_repeated_1_to_1(db, world):
    """Idempotent re-taint (a second private read) must not trip the trigger."""
    _set_taint_session(db, world.session_id, 1)
    _set_taint_session(db, world.session_id, 1)
    got = db.execute("SELECT tainted_private FROM sessions WHERE session_id = ?",
                     (world.session_id,)).fetchone()[0]
    assert got == 1


def test_session_taint_0_to_0_is_allowed(db, world):
    _set_taint_session(db, world.session_id, 0)
    got = db.execute("SELECT tainted_private FROM sessions WHERE session_id = ?",
                     (world.session_id,)).fetchone()[0]
    assert got == 0


def test_session_taint_only_accepts_0_or_1(db, world):
    with pytest.raises(sqlite3.IntegrityError):
        _set_taint_session(db, world.session_id, 2)


def test_session_taint_cannot_be_laundered_via_delete_and_reinsert(db, world):
    """DELETE is a legal cascade path for sessions, so the *only* laundering route
    is re-insert with tainted_private = 0.  A reused session_id must therefore
    be refused (PK) — the taint fact cannot be forgotten while the id lives."""
    _set_taint_session(db, world.session_id, 1)
    with pytest.raises(sqlite3.IntegrityError):
        seed_session(db, world.session_id, wp_id=world.wp_id,
                     context_id=world.context_id, branch_id=world.branch_id,
                     grant_id=world.grant_id, tainted_private=0)


def test_taint_is_inherited_by_child_session_insert(db, world):
    """Child sessions are seeded tainted explicitly; the parent's flag is not
    auto-copied by DDL, so the *insert* path must be allowed to set 1 outright."""
    seed_session(db, "session-0002", wp_id=world.wp_id, context_id=world.context_id,
                 branch_id=world.branch_id, grant_id=world.grant_id,
                 tainted_private=1, parent_session_id=world.session_id)
    got = db.execute("SELECT tainted_private FROM sessions WHERE session_id = ?",
                     ("session-0002",)).fetchone()[0]
    assert got == 1


# --------------------------------------------------------------------------- #
# context_streams
# --------------------------------------------------------------------------- #

def test_context_taint_0_to_1_is_allowed(db, world):
    _set_taint_ctx(db, world.context_id, 1)
    got = db.execute("SELECT tainted_private FROM context_streams WHERE context_id = ?",
                     (world.context_id,)).fetchone()[0]
    assert got == 1


def test_context_taint_1_to_0_is_rejected(db, world):
    _set_taint_ctx(db, world.context_id, 1)
    with pytest.raises(sqlite3.IntegrityError):
        _set_taint_ctx(db, world.context_id, 0)
    got = db.execute("SELECT tainted_private FROM context_streams WHERE context_id = ?",
                     (world.context_id,)).fetchone()[0]
    assert got == 1, "the refused un-taint must leave the stream tainted"


def test_context_taint_stays_1_on_repeated_1_to_1(db, world):
    _set_taint_ctx(db, world.context_id, 1)
    _set_taint_ctx(db, world.context_id, 1)
    got = db.execute("SELECT tainted_private FROM context_streams WHERE context_id = ?",
                     (world.context_id,)).fetchone()[0]
    assert got == 1


def test_context_taint_only_accepts_0_or_1(db, world):
    with pytest.raises(sqlite3.IntegrityError):
        _set_taint_ctx(db, world.context_id, 7)


def test_context_taint_survives_an_archived_flip(db, world):
    """Archiving a tainted stream must not reset the flag (archived rows are frozen)."""
    _set_taint_ctx(db, world.context_id, 1)
    with pytest.raises(sqlite3.IntegrityError):
        db.execute("UPDATE context_streams SET archived = 1, tainted_private = 0"
                   " WHERE context_id = ?", (world.context_id,))
    row = db.execute("SELECT archived, tainted_private FROM context_streams"
                     " WHERE context_id = ?", (world.context_id,)).fetchone()
    assert tuple(row) == (0, 1)


def test_taint_does_not_leak_between_contexts(db, world):
    """Monotonicity is per-row: tainting one stream leaves a sibling un-tainted."""
    seed_context(db, "ctx-0002", preset_id=world.preset_id)
    _set_taint_ctx(db, world.context_id, 1)
    other = db.execute("SELECT tainted_private FROM context_streams WHERE context_id = ?",
                       ("ctx-0002",)).fetchone()[0]
    assert other == 0
    _set_taint_ctx(db, "ctx-0002", 1)
    _set_taint_ctx(db, "ctx-0002", 1)
