"""Suite A — the anti-double-billing contract (`context_send_reservations`).

`docs/engineering/schema_and_contracts.md` §1.3 spells out the reservation protocol and
`docs/concurrency.md` §3 ("context Cells & LLM Egress") depends on it: two
concurrent sends for the same `(context_id, expected_seq)` must never both be
in flight, because both would bill the provider.

The partial unique index is the whole contract::

    CREATE UNIQUE INDEX uq_ctx_send_active
      ON context_send_reservations(context_id, expected_seq)
      WHERE status IN ('IN_FLIGHT', 'COMMITTED', 'UNKNOWN_INTERRUPTED');

`FAILED` is deliberately *outside* the predicate so a failed send does not brick
the sequence, while `UNKNOWN_INTERRUPTED` is deliberately *inside* it so an
in-doubt egress blocks until a human resolves it.
"""

from __future__ import annotations

import sqlite3

import pytest

from ddl_support import seed_context, seed_reservation

BLOCKING_STATUSES = ["IN_FLIGHT", "COMMITTED", "UNKNOWN_INTERRUPTED"]


# --------------------------------------------------------------------------- #
# The core collision
# --------------------------------------------------------------------------- #

def test_two_in_flight_reservations_for_same_seq_is_rejected(db, world):
    """The headline case: concurrent duplicate billing must be impossible."""
    seed_reservation(db, reservation_id="res-1", context_id=world.context_id,
                     expected_seq=1, idempotency_key="idem-1", status="IN_FLIGHT")
    with pytest.raises(sqlite3.IntegrityError):
        seed_reservation(db, reservation_id="res-2", context_id=world.context_id,
                         expected_seq=1, idempotency_key="idem-2", status="IN_FLIGHT")
    n = db.execute("SELECT COUNT(*) FROM context_send_reservations").fetchone()[0]
    assert n == 1


@pytest.mark.parametrize("first_status", BLOCKING_STATUSES)
@pytest.mark.parametrize("second_status", BLOCKING_STATUSES)
def test_every_blocking_status_pair_collides(db, world, first_status, second_status):
    """All 3x3 combinations of the partial index predicate are mutually exclusive."""
    seed_reservation(db, reservation_id="res-1", context_id=world.context_id,
                     expected_seq=1, idempotency_key="idem-1", status=first_status)
    with pytest.raises(sqlite3.IntegrityError):
        seed_reservation(db, reservation_id="res-2", context_id=world.context_id,
                         expected_seq=1, idempotency_key="idem-2", status=second_status)


def test_unknown_interrupted_blocks_the_seq(db, world):
    """An in-doubt send must keep blocking until a human resolves it.

    Letting UNKNOWN_INTERRUPTED escape the predicate would re-open the
    double-bill window, so it is pinned as a first-class blocker.
    """
    seed_reservation(db, reservation_id="res-1", context_id=world.context_id,
                     expected_seq=7, idempotency_key="idem-1", status="UNKNOWN_INTERRUPTED")
    with pytest.raises(sqlite3.IntegrityError):
        seed_reservation(db, reservation_id="res-2", context_id=world.context_id,
                         expected_seq=7, idempotency_key="idem-2", status="IN_FLIGHT")


def test_failed_releases_the_seq(db, world):
    """FAILED is outside the predicate: after a failure the same seq is retryable."""
    seed_reservation(db, reservation_id="res-1", context_id=world.context_id,
                     expected_seq=3, idempotency_key="idem-1", status="FAILED")
    seed_reservation(db, reservation_id="res-2", context_id=world.context_id,
                     expected_seq=3, idempotency_key="idem-2", status="IN_FLIGHT")
    statuses = [r[0] for r in db.execute(
        "SELECT status FROM context_send_reservations WHERE expected_seq = 3"
        " ORDER BY reservation_id").fetchall()]
    assert statuses == ["FAILED", "IN_FLIGHT"]


def test_failed_can_be_inserted_twice_for_the_same_seq(db, world):
    """Multiple historical failures leave an audit trail without blocking."""
    for i in range(3):
        seed_reservation(db, reservation_id=f"res-{i}", context_id=world.context_id,
                         expected_seq=5, idempotency_key=f"idem-{i}", status="FAILED")
    n = db.execute("SELECT COUNT(*) FROM context_send_reservations").fetchone()[0]
    assert n == 3


def test_committed_blocks_everything(db, world):
    """Once committed, the seq is spent — no re-send, no second bill."""
    seed_reservation(db, reservation_id="res-1", context_id=world.context_id,
                     expected_seq=9, idempotency_key="idem-1", status="COMMITTED")
    with pytest.raises(sqlite3.IntegrityError):
        seed_reservation(db, reservation_id="res-2", context_id=world.context_id,
                         expected_seq=9, idempotency_key="idem-2", status="IN_FLIGHT")
    with pytest.raises(sqlite3.IntegrityError):
        seed_reservation(db, reservation_id="res-3", context_id=world.context_id,
                         expected_seq=9, idempotency_key="idem-3", status="UNKNOWN_INTERRUPTED")
    with pytest.raises(sqlite3.IntegrityError):
        seed_reservation(db, reservation_id="res-4", context_id=world.context_id,
                         expected_seq=9, idempotency_key="idem-4", status="COMMITTED")
    # ...but FAILED still slips in, since it is outside the predicate by design.
    seed_reservation(db, reservation_id="res-5", context_id=world.context_id,
                     expected_seq=9, idempotency_key="idem-5", status="FAILED")


def test_resolution_to_failed_frees_the_seq(db, world):
    """Human resolution of UNKNOWN_INTERRUPTED -> FAILED must actually free it."""
    seed_reservation(db, reservation_id="res-1", context_id=world.context_id,
                     expected_seq=11, idempotency_key="idem-1", status="UNKNOWN_INTERRUPTED")
    with pytest.raises(sqlite3.IntegrityError):
        seed_reservation(db, reservation_id="res-2", context_id=world.context_id,
                         expected_seq=11, idempotency_key="idem-2", status="IN_FLIGHT")
    db.execute("UPDATE context_send_reservations SET status = 'FAILED'"
               " WHERE reservation_id = ?", ("res-1",))
    seed_reservation(db, reservation_id="res-2", context_id=world.context_id,
                     expected_seq=11, idempotency_key="idem-2", status="IN_FLIGHT")


def test_failed_to_in_flight_reclaims_the_seq(db, world):
    """The documented retry-after-failure path: FAILED -> IN_FLIGHT on the same row."""
    seed_reservation(db, reservation_id="res-1", context_id=world.context_id,
                     expected_seq=12, idempotency_key="idem-1", status="FAILED")
    db.execute("UPDATE context_send_reservations SET status = 'IN_FLIGHT'"
               " WHERE reservation_id = ?", ("res-1",))
    got = db.execute("SELECT status FROM context_send_reservations"
                     " WHERE reservation_id = ?", ("res-1",)).fetchone()[0]
    assert got == "IN_FLIGHT"


def test_in_flight_to_committed_is_allowed(db, world):
    seed_reservation(db, reservation_id="res-1", context_id=world.context_id,
                     expected_seq=13, idempotency_key="idem-1", status="IN_FLIGHT")
    db.execute("UPDATE context_send_reservations SET status = 'COMMITTED'"
               " WHERE reservation_id = ?", ("res-1",))
    got = db.execute("SELECT status FROM context_send_reservations"
                     " WHERE reservation_id = ?", ("res-1",)).fetchone()[0]
    assert got == "COMMITTED"


def test_unknown_interrupted_to_committed_is_allowed(db, world):
    """The other human resolution: reconciling with the provider confirms COMMITTED."""
    seed_reservation(db, reservation_id="res-1", context_id=world.context_id,
                     expected_seq=14, idempotency_key="idem-1", status="UNKNOWN_INTERRUPTED")
    db.execute("UPDATE context_send_reservations SET status = 'COMMITTED'"
               " WHERE reservation_id = ?", ("res-1",))
    got = db.execute("SELECT status FROM context_send_reservations"
                     " WHERE reservation_id = ?", ("res-1",)).fetchone()[0]
    assert got == "COMMITTED"


# --------------------------------------------------------------------------- #
# Idempotency key uniqueness (the replay contract's storage half)
# --------------------------------------------------------------------------- #

def test_same_idempotency_key_cannot_be_reinserted(db, world):
    """Replay is a *lookup*, never a second row (gateway returns the stored outcome)."""
    seed_reservation(db, reservation_id="res-1", context_id=world.context_id,
                     expected_seq=1, idempotency_key="same-key", status="COMMITTED")
    with pytest.raises(sqlite3.IntegrityError):
        seed_reservation(db, reservation_id="res-2", context_id=world.context_id,
                         expected_seq=2, idempotency_key="same-key", status="IN_FLIGHT")


def test_same_idempotency_key_blocked_even_after_failure(db, world):
    """A failed send's key is still spent: the caller retries the *same* row."""
    seed_reservation(db, reservation_id="res-1", context_id=world.context_id,
                     expected_seq=1, idempotency_key="same-key", status="FAILED")
    with pytest.raises(sqlite3.IntegrityError):
        seed_reservation(db, reservation_id="res-2", context_id=world.context_id,
                         expected_seq=1, idempotency_key="same-key", status="IN_FLIGHT")


def test_idempotency_key_is_scoped_per_context(db, world):
    """UNIQUE(context_id, idempotency_key): two contexts may reuse a key."""
    seed_context(db, "ctx-0002", preset_id=world.preset_id)
    seed_reservation(db, reservation_id="res-1", context_id=world.context_id,
                     expected_seq=1, idempotency_key="shared", status="IN_FLIGHT")
    seed_reservation(db, reservation_id="res-2", context_id="ctx-0002",
                     expected_seq=1, idempotency_key="shared", status="IN_FLIGHT")


# --------------------------------------------------------------------------- #
# Fingerprint + shape
# --------------------------------------------------------------------------- #

def test_payload_fingerprint_is_not_null(db, world):
    """The mismatch check is meaningless without a stored fingerprint."""
    with pytest.raises(sqlite3.IntegrityError):
        seed_reservation(db, reservation_id="res-1", context_id=world.context_id,
                         expected_seq=1, idempotency_key="idem-1",
                         payload_jcs_sha256=None)


def test_status_is_typed(db, world):
    with pytest.raises(sqlite3.IntegrityError):
        seed_reservation(db, reservation_id="res-1", context_id=world.context_id,
                         expected_seq=1, idempotency_key="idem-1", status="PENDING")


def test_reservation_requires_a_known_context(db, world):
    with pytest.raises(sqlite3.IntegrityError):
        seed_reservation(db, reservation_id="res-1", context_id="ctx-does-not-exist",
                         expected_seq=1, idempotency_key="idem-1")


def test_reservation_requires_a_known_endpoint(db, world):
    with pytest.raises(sqlite3.IntegrityError):
        seed_reservation(db, reservation_id="res-1", context_id=world.context_id,
                         expected_seq=1, idempotency_key="idem-1",
                         endpoint_id="endpoint-nope")


def test_different_seqs_do_not_collide(db, world):
    """The index is on (context_id, expected_seq), not on context alone."""
    for seq in (1, 2, 3):
        seed_reservation(db, reservation_id=f"res-{seq}", context_id=world.context_id,
                         expected_seq=seq, idempotency_key=f"idem-{seq}", status="IN_FLIGHT")
    n = db.execute("SELECT COUNT(*) FROM context_send_reservations").fetchone()[0]
    assert n == 3


def test_same_seq_across_contexts_does_not_collide(db, world):
    seed_context(db, "ctx-0002", preset_id=world.preset_id)
    seed_reservation(db, reservation_id="res-1", context_id=world.context_id,
                     expected_seq=1, idempotency_key="idem-1", status="IN_FLIGHT")
    seed_reservation(db, reservation_id="res-2", context_id="ctx-0002",
                     expected_seq=1, idempotency_key="idem-2", status="IN_FLIGHT")
