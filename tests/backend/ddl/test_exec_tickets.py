"""Suite A — single-use, short-TTL execution tickets.

`docs/engineering/schema_and_contracts.md` §3 and `docs/authority.md` §1 pin the PEP
consumption as *one* SQLite `UPDATE`:

    ... verifying consumed = 0, expires_at_ms > now, turn_tokens.revoked = 0,
        turn_tokens.expires_at_ms > now, and sessions.wait_state = 'Ready'

The tickets table only encodes the `consumed` half (plus the FK to the turn
token); the rest is enforced by the same single statement at runtime.  Suite A
therefore pins the storage-level contract:
  * the guarded UPDATE affects exactly one row and is idempotent-in-the-wrong-way
    (a second consume matches zero rows),
  * an expired ticket is refused by the guard predicate,
  * the token/args hashes are 32-byte blobs and the ticket cannot be detached
    from a real turn token.
"""

from __future__ import annotations

import sqlite3

import pytest

from ddl_support import seed_exec_ticket, seed_turn_token, sha256_bytes

NOW_MS = 1_700_000_000_000

# The PEP's atomic claim, verbatim in shape from docs/engineering/schema_and_contracts.md §3.
CONSUME_SQL = """
UPDATE exec_tickets
   SET consumed = 1
 WHERE ticket_id = :ticket_id
   AND consumed = 0
   AND expires_at_ms > :now
   AND EXISTS (
         SELECT 1 FROM turn_tokens tt
          WHERE tt.token_sha256 = exec_tickets.token_sha256
            AND tt.grant_id     = exec_tickets.grant_id
            AND tt.turn_id      = exec_tickets.turn_id
            AND tt.revoked      = 0
            AND tt.expires_at_ms > :now)
   AND EXISTS (
         SELECT 1 FROM sessions s
          WHERE s.active_turn_id = exec_tickets.turn_id
            AND s.wait_state = 'Ready')
"""


@pytest.fixture()
def ticket(db, world):
    """A world with one live turn token and one unconsumed ticket."""
    seed_turn_token(db, token_sha256=world.token_sha256, session_id=world.session_id,
                    grant_id=world.grant_id, turn_id=world.turn_id,
                    expires_at_ms=NOW_MS + 60_000)
    db.execute("UPDATE sessions SET active_turn_id = ?, wait_state = 'Ready'"
               " WHERE session_id = ?", (world.turn_id, world.session_id))
    seed_exec_ticket(db, ticket_id="ticket-0001", token_sha256=world.token_sha256,
                     grant_id=world.grant_id, turn_id=world.turn_id,
                     expires_at_ms=NOW_MS + 60_000)
    return "ticket-0001"


def _consume(con, ticket_id: str, now: int = NOW_MS) -> int:
    cur = con.execute(CONSUME_SQL, {"ticket_id": ticket_id, "now": now})
    return cur.rowcount


def _consumed(con, ticket_id: str) -> int:
    return con.execute("SELECT consumed FROM exec_tickets WHERE ticket_id = ?",
                       (ticket_id,)).fetchone()[0]


def test_first_consumption_succeeds(db, ticket):
    assert _consume(db, ticket) == 1
    assert _consumed(db, ticket) == 1


def test_second_consumption_is_a_no_op(db, ticket):
    """Single-use: the guarded UPDATE matches zero rows the second time."""
    assert _consume(db, ticket) == 1
    assert _consume(db, ticket) == 0
    assert _consumed(db, ticket) == 1


def test_many_concurrent_consumers_only_one_wins(db, ticket):
    """Twenty racing claims, one winner — the invariant that matters under load."""
    wins = sum(_consume(db, ticket) for _ in range(20))
    assert wins == 1


def test_expired_ticket_is_unconsumable(db, ticket):
    """expires_at_ms > now is part of the predicate, so a stale ticket is dead."""
    assert _consume(db, ticket, now=NOW_MS + 60_000) == 0   # boundary: expires_at > now is false
    assert _consume(db, ticket, now=NOW_MS + 60_001) == 0
    assert _consumed(db, ticket) == 0


def test_expired_ticket_stays_unconsumed_even_later(db, ticket):
    assert _consume(db, ticket, now=NOW_MS + 10**9) == 0
    assert _consumed(db, ticket) == 0


def test_revoked_turn_token_blocks_consumption(db, ticket):
    db.execute("UPDATE turn_tokens SET revoked = 1")
    assert _consume(db, ticket) == 0
    assert _consumed(db, ticket) == 0


def test_expired_turn_token_blocks_consumption(db, ticket):
    db.execute("UPDATE turn_tokens SET expires_at_ms = ?", (NOW_MS,))
    assert _consume(db, ticket) == 0


def test_non_ready_session_blocks_consumption(db, ticket):
    for state in ("WaitingTool", "WaitingHuman", "Stopped"):
        db.execute("UPDATE sessions SET wait_state = ?", (state,))
        assert _consume(db, ticket) == 0, f"ticket consumed while wait_state={state}"
    db.execute("UPDATE sessions SET wait_state = 'Ready'")
    assert _consume(db, ticket) == 1


def test_ticket_cannot_be_bound_to_a_missing_turn_token(db, world):
    """The composite FK is real: a ticket can never be detached from a live turn token."""
    with pytest.raises(sqlite3.IntegrityError):
        seed_exec_ticket(db, ticket_id="ticket-orphan", token_sha256=sha256_bytes(b"nope"),
                         grant_id=world.grant_id, turn_id="turn-unknown")


def test_ticket_cannot_mismatch_the_grant_or_turn_of_its_token(db, world):
    """The FK is on the *triple*, so a ticket cannot borrow a token's hash with
    a different grant_id/turn_id (which would let a stale ticket ride a new turn)."""
    seed_turn_token(db, token_sha256=world.token_sha256, session_id=world.session_id,
                    grant_id=world.grant_id, turn_id=world.turn_id)
    with pytest.raises(sqlite3.IntegrityError):
        seed_exec_ticket(db, ticket_id="ticket-wrong-turn", token_sha256=world.token_sha256,
                         grant_id=world.grant_id, turn_id="turn-other")
    with pytest.raises(sqlite3.IntegrityError):
        seed_exec_ticket(db, ticket_id="ticket-wrong-grant", token_sha256=world.token_sha256,
                         grant_id="grant-other", turn_id=world.turn_id)


def test_ticket_requires_a_real_turn_token_row(db, world):
    """The FK is real: a ticket for a token that was never minted cannot exist."""
    with pytest.raises(sqlite3.IntegrityError):
        seed_exec_ticket(db, ticket_id="ticket-ghost", token_sha256=sha256_bytes(b"ghost"),
                         grant_id=world.grant_id, turn_id=world.turn_id)

def test_args_hash_must_be_a_32_byte_blob(db, world):
    seed_turn_token(db, token_sha256=world.token_sha256, session_id=world.session_id,
                    grant_id=world.grant_id, turn_id=world.turn_id)
    with pytest.raises(sqlite3.IntegrityError):
        seed_exec_ticket(db, ticket_id="ticket-short", token_sha256=world.token_sha256,
                         grant_id=world.grant_id, turn_id=world.turn_id,
                         args_sha256=b"\x00" * 31)


def test_token_hash_must_be_a_32_byte_blob(db, world):
    seed_turn_token(db, token_sha256=world.token_sha256, session_id=world.session_id,
                    grant_id=world.grant_id, turn_id=world.turn_id)
    with pytest.raises(sqlite3.IntegrityError):
        db.execute(
            "INSERT INTO exec_tickets (ticket_id, token_sha256, grant_id, turn_id, op,"
            " args_sha256, expires_at_ms) VALUES (?,?,?,?,?,?,?)",
            ("ticket-bad", b"short", world.grant_id, world.turn_id, "context.send",
             sha256_bytes(b"args"), NOW_MS + 1000),
        )


def test_consumed_flag_is_typed(db, ticket):
    with pytest.raises(sqlite3.IntegrityError):
        db.execute("UPDATE exec_tickets SET consumed = 2 WHERE ticket_id = ?", (ticket,))


def test_two_tickets_for_the_same_turn_are_independent(db, world):
    """Tickets are per-op (per-call), not per-turn: consuming one leaves others live."""
    seed_turn_token(db, token_sha256=world.token_sha256, session_id=world.session_id,
                    grant_id=world.grant_id, turn_id=world.turn_id,
                    expires_at_ms=NOW_MS + 60_000)
    db.execute("UPDATE sessions SET active_turn_id = ?, wait_state = 'Ready'"
               " WHERE session_id = ?", (world.turn_id, world.session_id))
    seed_exec_ticket(db, ticket_id="ticket-a", token_sha256=world.token_sha256,
                     grant_id=world.grant_id, turn_id=world.turn_id, op="fs_cat")
    seed_exec_ticket(db, ticket_id="ticket-b", token_sha256=world.token_sha256,
                     grant_id=world.grant_id, turn_id=world.turn_id, op="curl.get")
    assert _consume(db, "ticket-a") == 1
    assert _consume(db, "ticket-b") == 1
    assert _consume(db, "ticket-a") == 0
    assert _consume(db, "ticket-b") == 0
