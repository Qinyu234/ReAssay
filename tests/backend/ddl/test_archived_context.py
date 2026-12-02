"""Suite A — an archived `context_stream` is frozen: no appends, no sends.

`docs/context.md` and the DDL comments ("archived context_stream is immutable")
make archiving the terminal state of a conversation.  Three triggers enforce it
(`trg_ctx_archived_no_upd`, `trg_ctx_archived_no_event`,
`trg_ctx_archived_no_send`), i.e. all three write paths are separately guarded —
so a forgotten guard on one of them is a real hole and gets its own test.
"""

from __future__ import annotations

import sqlite3

import pytest

from ddl_support import seed_context, seed_context_event, seed_reservation


@pytest.fixture()
def archived(db, world):
    """A world whose active context stream is archived (and has one event)."""
    seed_context_event(db, world.context_id, seq=1)
    db.execute("UPDATE context_streams SET archived = 1 WHERE context_id = ?",
               (world.context_id,))
    return world


def test_archive_transition_succeeds(db, world):
    """Archiving an un-archived stream is legal, and leaves it frozen."""
    seed_context_event(db, world.context_id, seq=1)
    db.execute("UPDATE context_streams SET archived = 1 WHERE context_id = ?",
               (world.context_id,))
    row = db.execute("SELECT archived FROM context_streams WHERE context_id = ?",
                     (world.context_id,)).fetchone()
    assert row[0] == 1


def test_append_to_archived_context_is_rejected(db, archived):
    with pytest.raises(sqlite3.IntegrityError):
        seed_context_event(db, archived.context_id, seq=2)


def test_send_on_archived_context_is_rejected(db, archived):
    with pytest.raises(sqlite3.IntegrityError):
        seed_reservation(db, reservation_id="res-1", context_id=archived.context_id,
                         expected_seq=2, idempotency_key="idem-1", status="IN_FLIGHT")


def test_archived_context_row_cannot_be_updated_at_all(db, archived):
    """`trg_ctx_archived_no_upd` freezes every column, not just `archived`.

    Un-archiving is therefore impossible through UPDATE: a future unarchive path
    must be an explicit, separate operation rather than a casual column write.
    """
    for stmt, params in [
        ("UPDATE context_streams SET archived = 0 WHERE context_id = ?", (archived.context_id,)),
        ("UPDATE context_streams SET current_seq = 99 WHERE context_id = ?", (archived.context_id,)),
        ("UPDATE context_streams SET active_lease = 'x' WHERE context_id = ?", (archived.context_id,)),
        ("UPDATE context_streams SET tainted_private = 1 WHERE context_id = ?", (archived.context_id,)),
        ("UPDATE context_streams SET preset_id = preset_id WHERE context_id = ?", (archived.context_id,)),
    ]:
        with pytest.raises(sqlite3.IntegrityError):
            db.execute(stmt, params)


def test_archive_does_not_affect_a_sibling_context(db, archived):
    """Freezing is per-stream."""
    seed_context(db, "ctx-0002", preset_id=archived.preset_id)
    seed_context_event(db, "ctx-0002", seq=1)
    seed_reservation(db, reservation_id="res-2", context_id="ctx-0002",
                     expected_seq=2, idempotency_key="idem-2", status="IN_FLIGHT")


def test_existing_events_survive_archiving(db, archived):
    n = db.execute("SELECT COUNT(*) FROM context_events WHERE context_id = ?",
                   (archived.context_id,)).fetchone()[0]
    assert n == 1


def test_append_rejection_happens_before_row_is_written(db, archived):
    """The trigger is BEFORE INSERT: nothing is appended, not even a partial row."""
    before = db.execute("SELECT COUNT(*) FROM context_events").fetchone()[0]
    with pytest.raises(sqlite3.IntegrityError):
        seed_context_event(db, archived.context_id, seq=2, idempotency_key="k2")
    after = db.execute("SELECT COUNT(*) FROM context_events").fetchone()[0]
    assert after == before


def test_send_rejection_happens_before_row_is_written(db, archived):
    before = db.execute("SELECT COUNT(*) FROM context_send_reservations").fetchone()[0]
    with pytest.raises(sqlite3.IntegrityError):
        seed_reservation(db, reservation_id="res-1", context_id=archived.context_id,
                         expected_seq=2, idempotency_key="idem-1", status="IN_FLIGHT")
    after = db.execute("SELECT COUNT(*) FROM context_send_reservations").fetchone()[0]
    assert after == before
