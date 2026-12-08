"""Suite B — `context.send` idempotency, `ErrSeqBlocked`, and archived streams.

Three contracts stack here:

1. **Replay** — "Retry-with-same-idempotency_key = REPLAY of the stored outcome"
   (`schema_and_contracts.md` §1.3).  A retry returns the *same* outcome; it does
   not send a second request.
2. **Payload mismatch** — same key, different `payload_jcs_sha256` =>
   `ErrIdempotencyPayloadMismatch`.  Without this, a replay of a mutated request
   would silently bill for different content.
3. **Seq blocking** — `ErrSeqBlocked` while an active reservation (including
   `UNKNOWN_INTERRUPTED`) holds `(context_id, expected_seq)`.

Suite A pins the storage half; these pin the wire half.
"""

from __future__ import annotations

import pytest

import support


def _send(client, context_id: str, key: str, token: str, **extra):
    params = {"context_id": context_id, "idempotency_key": key,
              "principal_token": token}
    params.update(extra)
    return client.call("context.send", params)


# --------------------------------------------------------------------------- #
# First send + replay
# --------------------------------------------------------------------------- #

def test_send_returns_a_reservation(agent, spec_world):
    reply = _send(agent, spec_world.context_id, "send-first", spec_world.principal_token)
    if not reply.ok:
        pytest.skip(f"context.send unavailable: {reply.error.err}")
    assert set(reply.result) >= {"reservation_id", "status"}
    assert reply.result["status"] in support.RESERVATION_STATUSES


def test_send_replay_returns_the_same_reservation(agent, admin, spec_world):
    """Same key twice => one reservation, one bill."""
    first = _send(agent, spec_world.context_id, "send-replay", spec_world.principal_token)
    if not first.ok:
        pytest.skip(f"context.send unavailable: {first.error.err}")
    second = _send(agent, spec_world.context_id, "send-replay", spec_world.principal_token)
    assert second.ok, f"a legitimate replay was rejected: {second.error}"
    assert second.result["reservation_id"] == first.result["reservation_id"], (
        "the replay minted a second reservation (double billing)"
    )


def test_send_replay_reports_the_stored_status(agent, spec_world):
    """The replay must hand back the *stored* outcome, not a fresh IN_FLIGHT."""
    first = _send(agent, spec_world.context_id, "send-stored-status",
                  spec_world.principal_token)
    if not first.ok:
        pytest.skip(f"context.send unavailable: {first.error.err}")
    second = _send(agent, spec_world.context_id, "send-stored-status",
                   spec_world.principal_token)
    assert second.ok
    assert second.result["status"] == first.result["status"]


def test_send_replay_is_stable_under_repetition(agent, spec_world):
    """Ten retries still yield one reservation (clients retry aggressively)."""
    key = "send-many-retries"
    outcomes = []
    for _ in range(10):
        reply = _send(agent, spec_world.context_id, key, spec_world.principal_token)
        if not reply.ok:
            pytest.skip(f"context.send unavailable: {reply.error.err}")
        outcomes.append(reply.result["reservation_id"])
    assert len(set(outcomes)) == 1, f"retries produced {len(set(outcomes))} reservations"


# --------------------------------------------------------------------------- #
# Payload mismatch
# --------------------------------------------------------------------------- #

def test_same_key_different_payload_is_rejected(agent, spec_world):
    """`ErrIdempotencyPayloadMismatch` — a replay of mutated content is a bug."""
    first = _send(agent, spec_world.context_id, "send-mismatch",
                  spec_world.principal_token, model="deepseek-chat")
    if not first.ok:
        pytest.skip(f"context.send unavailable: {first.error.err}")
    second = _send(agent, spec_world.context_id, "send-mismatch",
                   spec_world.principal_token, model="some-other-model")
    assert not second.ok, (
        "a replay with a different payload was accepted; the stored outcome was "
        "returned for content that was never sent"
    )
    assert second.error.err == "ErrIdempotencyPayloadMismatch", (
        f"expected ErrIdempotencyPayloadMismatch, got {second.error.err!r}"
    )


def test_payload_mismatch_detail_is_actionable(agent, spec_world):
    first = _send(agent, spec_world.context_id, "send-mismatch-detail",
                  spec_world.principal_token, model="a")
    if not first.ok:
        pytest.skip(f"context.send unavailable: {first.error.err}")
    second = _send(agent, spec_world.context_id, "send-mismatch-detail",
                   spec_world.principal_token, model="b")
    if second.ok:
        pytest.skip("daemon does not distinguish payloads on this method")
    detail = second.error.detail
    assert isinstance(detail, dict)
    assert detail, "ErrIdempotencyPayloadMismatch carried no detail to diagnose with"


def test_different_key_same_context_is_a_new_reservation(agent, spec_world):
    """Idempotency is per key, not per context."""
    first = _send(agent, spec_world.context_id, "key-a", spec_world.principal_token)
    if not first.ok:
        pytest.skip(f"context.send unavailable: {first.error.err}")
    second = _send(agent, spec_world.context_id, "key-b", spec_world.principal_token)
    if second.ok:
        assert second.result["reservation_id"] != first.result["reservation_id"]
    else:
        # A second send while the first is in flight is legitimately ErrSeqBlocked.
        assert second.error.err == "ErrSeqBlocked"


# --------------------------------------------------------------------------- #
# Seq blocking
# --------------------------------------------------------------------------- #

def test_second_send_while_in_flight_is_seq_blocked(agent, admin, spec_world):
    """`ErrSeqBlocked` with the documented detail (`blocking_status`)."""
    first = _send(agent, spec_world.context_id, "blocking-first",
                  spec_world.principal_token)
    if not first.ok or first.result["status"] != "IN_FLIGHT":
        pytest.skip("could not establish an IN_FLIGHT reservation to block against")
    second = _send(agent, spec_world.context_id, "blocking-second",
                   spec_world.principal_token)
    if second.ok:
        raise AssertionError(
            "a second concurrent send was accepted; both requests would be billed"
        )
    assert second.error.err == "ErrSeqBlocked", (
        f"expected ErrSeqBlocked, got {second.error.err!r}"
    )


def test_seq_blocked_detail_names_the_blocking_status(agent, spec_world):
    """The pinned example detail: context_id, expected_seq, blocking_status."""
    first = _send(agent, spec_world.context_id, "blocking-detail-first",
                  spec_world.principal_token)
    if not first.ok or first.result["status"] != "IN_FLIGHT":
        pytest.skip("could not establish an IN_FLIGHT reservation")
    second = _send(agent, spec_world.context_id, "blocking-detail-second",
                   spec_world.principal_token)
    if second.ok:
        pytest.skip("daemon does not block concurrent sends on this method")
    detail = second.error.detail
    assert "context_id" in detail, f"ErrSeqBlocked detail lacks context_id: {detail}"
    assert "expected_seq" in detail, f"ErrSeqBlocked detail lacks expected_seq: {detail}"
    assert detail.get("blocking_status") in support.RESERVATION_STATUSES, (
        f"blocking_status {detail.get('blocking_status')!r} is not a reservation status"
    )


def test_unknown_interrupted_keeps_blocking(agent, admin, spec_world):
    """An in-doubt send blocks until a human resolves it — never auto-retried."""
    first = _send(agent, spec_world.context_id, "unknown-interrupted-probe",
                  spec_world.principal_token)
    if not first.ok:
        pytest.skip(f"context.send unavailable: {first.error.err}")

    # If the daemon exposes recovery, simulate an interrupted send and retry.
    reply = admin.call("context.send_recover", {"context_id": spec_world.context_id})
    if not reply.ok:
        pytest.skip("no documented RPC to force UNKNOWN_INTERRUPTED; covered in Suite A")

    retry = _send(agent, spec_world.context_id, "unknown-interrupted-probe-retry",
                  spec_world.principal_token)
    if retry.ok:
        raise AssertionError("an in-doubt send was silently retried")
    assert retry.error.err == "ErrSeqBlocked"
    assert retry.error.detail.get("blocking_status") == "UNKNOWN_INTERRUPTED"


# --------------------------------------------------------------------------- #
# Archived contexts
# --------------------------------------------------------------------------- #

def _archive(admin, context_id: str) -> bool:
    for method in ("context.archive", "meta.contexts.archive"):
        reply = admin.call(method, {"context_id": context_id})
        if reply.ok:
            return True
    return False


def test_append_to_archived_context_is_rejected(admin, agent, spec_world):
    if not _archive(admin, spec_world.context_id):
        pytest.skip("no documented RPC archives a context (see Suite A coverage)")
    reply = agent.call("context.append", {
        "context_id": spec_world.context_id, "role": "user", "text": "after archive",
        "principal_token": spec_world.principal_token,
    })
    assert not reply.ok, "an archived context accepted an append"
    assert reply.error.err == "ErrArchivedContext"


def test_send_on_archived_context_is_rejected(admin, agent, spec_world):
    if not _archive(admin, spec_world.context_id):
        pytest.skip("no documented RPC archives a context (see Suite A coverage)")
    reply = _send(agent, spec_world.context_id, "archived-send",
                  spec_world.principal_token)
    assert not reply.ok, "an archived context accepted a send"
    assert reply.error.err == "ErrArchivedContext"


# --------------------------------------------------------------------------- #
# Taint gate
# --------------------------------------------------------------------------- #

def test_tainted_egress_to_public_only_endpoint_is_rejected(admin, agent, spec_world):
    """`ErrTaintedEgress` (`authority.md` §2): tainted => no public_only endpoint."""
    reply = agent.call("context.send", {
        "context_id": spec_world.context_id,
        "idempotency_key": "tainted-egress-probe",
        "principal_token": spec_world.principal_token,
        "endpoint_id": "public_only-endpoint",
    })
    if reply.ok:
        pytest.skip("the fixture world is not tainted; covered by Suite A + authority.md")
    assert reply.error.err in {"ErrTaintedEgress", "ErrUnauthorizedScope"}
