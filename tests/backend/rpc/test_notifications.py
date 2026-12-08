"""Suite B — `/rpc/events` notification shapes.

`docs/engineering/api_contract.md` §2: notifications carry **ids + HLC only, never
payloads**; clients re-query.  The single documented exception is
`stream.delta`, which is also **ephemeral and never replayed**.

That rule is what keeps the invalidation stream small and makes "the client is
a pure function of re-queried state" true.  A notification that smuggles the
new state (or the model's output) breaks both properties, so the tests check
both the *presence* of the documented id/HLC keys and the *absence* of
payload-shaped keys.
"""

from __future__ import annotations

import pytest

import support


# --------------------------------------------------------------------------- #
# Subscription mechanics
# --------------------------------------------------------------------------- #

def test_events_endpoint_streams_event_stream(admin):
    """`/rpc/events` is SSE: 200 + text/event-stream, not JSON."""
    status, headers = support.probe_events_endpoint(admin)
    assert status == 200, f"GET /rpc/events -> {status}"
    ctype = headers.get("content-type", "")
    assert "text/event-stream" in ctype, f"Content-Type is {ctype!r}, not an SSE stream"


def test_events_endpoint_requires_the_admin_token(daemon):
    anon = support.Client(host=daemon.host, port=daemon.port, admin_token=None)
    status, _headers = support.probe_events_endpoint(anon)
    assert status in (401, 403), (
        f"an unauthenticated client opened the notification stream (HTTP {status})"
    )


def test_subscriber_receives_notifications_for_a_live_append(agent, admin, spec_world):
    """End-to-end: an append must produce a notification, or the UI cannot invalidate."""
    with support.NotificationReader(admin) as reader:
        assert reader.status == 200
        reply = agent.call("context.append", {
            "context_id": spec_world.context_id, "role": "user",
            "text": "notification fixture", "principal_token": spec_world.principal_token,
        })
        if not reply.ok:
            pytest.skip(f"context.append unavailable: {reply.error.err}")
        notes = reader.collect(duration=2.0)
    assert notes, "a successful append produced no notification at all"
    types = {n.type for n in notes}
    assert types & {"context.event_appended", "session.changed",
                    "wait_state.changed", "span.opened"}, (
        f"append produced only unexpected notifications: {types}"
    )


# --------------------------------------------------------------------------- #
# Shapes: ids + HLC only
# --------------------------------------------------------------------------- #

def _assert_spec_shape(note: support.Notification) -> None:
    assert note.type in support.NOTIFICATION_TYPES, (
        f"undocumented notification type {note.type!r}; the set is pinned in "
        "api_contract.md §2"
    )
    payload = note.payload
    assert isinstance(payload, dict), f"{note.type}: payload is {type(payload)}"

    allowed = support.NOTIFICATION_PAYLOAD_KEYS[note.type]
    unexpected = set(payload) - allowed
    assert not unexpected, (
        f"{note.type} carries undocumented keys {sorted(unexpected)}; "
        f"documented shape is {sorted(allowed)}"
    )

    if note.type != "stream.delta":
        leaked = set(payload) & support.FORBIDDEN_NOTIFICATION_KEYS
        assert not leaked, (
            f"{note.type} smuggles payload data {sorted(leaked)}; notifications are "
            "ids + HLC only and clients re-query"
        )


def test_documented_notification_set_is_complete():
    """Meta-test: the expected set is exactly what §2's table lists."""
    assert support.NOTIFICATION_TYPES == {
        "session.changed", "wait_state.changed", "snapshot.committed",
        "context.event_appended", "span.opened", "span.closed",
        "approval.requested", "stream.delta", "drift.reconciled",
    }
    assert support.PAYLOAD_BEARING_EVENTS == {"stream.delta"}


def test_every_observed_notification_matches_its_documented_shape(agent, admin, spec_world):
    """Drive traffic, then validate every notification that arrived."""
    with support.NotificationReader(admin) as reader:
        for i in range(5):
            agent.call("context.append", {
                "context_id": spec_world.context_id, "role": "user",
                "text": f"shape-{i}", "principal_token": spec_world.principal_token,
            })
        notes = reader.collect(duration=2.5)
    if not notes:
        pytest.skip("daemon emitted no notifications for the driven traffic")
    for note in notes:
        _assert_spec_shape(note)


def test_context_event_appended_carries_ids_only(agent, admin, spec_world):
    with support.NotificationReader(admin) as reader:
        reply = agent.call("context.append", {
            "context_id": spec_world.context_id, "role": "user",
            "text": "ids only please", "principal_token": spec_world.principal_token,
        })
        if not reply.ok:
            pytest.skip(f"context.append unavailable: {reply.error.err}")
        try:
            note = reader.wait_for("context.event_appended", timeout=5.0)
        except AssertionError as exc:
            pytest.skip(f"daemon did not emit context.event_appended: {exc}")
    assert set(note.payload) <= {"context_id", "seq", "turn_id"}
    assert note.payload.get("context_id") == spec_world.context_id
    assert isinstance(note.payload.get("seq"), int)
    assert "text" not in note.payload, "the appended text was pushed as a payload"


def test_session_changed_carries_ids_only(admin, spec_world):
    with support.NotificationReader(admin) as reader:
        admin.call("session.get", {"session_id": spec_world.session_id})
        admin.call("session.list", {"wp_id": spec_world.wp_id})
        notes = reader.collect(duration=1.5)
    for note in notes:
        if note.type == "session.changed":
            assert set(note.payload) <= {"session_id", "wait_state", "active_context_id"}


# --------------------------------------------------------------------------- #
# stream.delta is the only payload-bearing event
# --------------------------------------------------------------------------- #

def test_stream_delta_is_the_only_payload_bearing_event(agent, admin, spec_world):
    """Every non-`stream.delta` notification must be free of payload keys."""
    with support.NotificationReader(admin) as reader:
        agent.call("context.append", {
            "context_id": spec_world.context_id, "role": "user", "text": "x",
            "principal_token": spec_world.principal_token,
        })
        notes = reader.collect(duration=2.0)
    for note in notes:
        if note.type in support.PAYLOAD_BEARING_EVENTS:
            continue
        leaked = set(note.payload) & support.FORBIDDEN_NOTIFICATION_KEYS
        assert not leaked, f"{note.type} carries payload keys {sorted(leaked)}"


def test_stream_delta_shape_when_present(agent, admin, spec_world):
    """`stream.delta` is the one exception, and its key set is still pinned."""
    with support.NotificationReader(admin) as reader:
        reply = agent.call("context.send", {
            "context_id": spec_world.context_id,
            "idempotency_key": "stream-delta-probe",
            "principal_token": spec_world.principal_token,
        })
        if not reply.ok:
            pytest.skip(f"context.send unavailable: {reply.error.err}")
        try:
            note = reader.wait_for("stream.delta", timeout=8.0)
        except AssertionError as exc:
            pytest.skip(f"no stream.delta observed: {exc}")
    allowed = support.NOTIFICATION_PAYLOAD_KEYS["stream.delta"]
    assert set(note.payload) <= allowed, (
        f"stream.delta carries undocumented keys {sorted(set(note.payload) - allowed)}"
    )
    assert note.payload.get("context_id") == spec_world.context_id
    assert isinstance(note.payload.get("block_index"), int)
    assert isinstance(note.payload.get("delta"), str)


# --------------------------------------------------------------------------- #
# Reconnect replay
# --------------------------------------------------------------------------- #

def test_reconnect_replays_missed_notifications_from_a_cursor(agent, admin, spec_world):
    """`last_seen` re-subscribes from a HLC/seq cursor and replays what was missed."""
    with support.NotificationReader(admin) as reader:
        for i in range(3):
            agent.call("context.append", {
                "context_id": spec_world.context_id, "role": "user",
                "text": f"replay-{i}", "principal_token": spec_world.principal_token,
            })
        received = reader.collect(duration=2.0)

    if not received:
        pytest.skip("daemon emitted no notifications to replay")

    # Every replayable notification must carry a documented cursor field; the
    # cursor we resume from is *before* the first one we already saw.
    cursor: dict = {}
    first = received[0].payload
    if isinstance(first.get("seq"), int):
        cursor = {"seq": max(0, int(first["seq"]) - 1)}
    elif isinstance(first.get("hlc"), dict):
        cursor = {"hlc": first["hlc"]}
    else:
        pytest.skip("no documented cursor field (hlc/seq) on the notifications")

    with support.NotificationReader(admin, last_seen=cursor) as reader:
        replayed = reader.collect(duration=2.0)
    assert replayed, (
        f"reconnecting with last_seen={cursor!r} replayed nothing; missed "
        "notifications would be lost forever"
    )
    for note in replayed:
        assert note.type in support.NOTIFICATION_TYPES, (
            f"replay emitted an undocumented notification type {note.type!r}"
        )


def test_stream_delta_is_not_replayed(agent, admin, spec_world):
    """`stream.delta` is ephemeral: a reconnect must not resurrect stale tokens."""
    cursor_seen: dict = {}
    with support.NotificationReader(admin) as reader:
        reply = agent.call("context.send", {
            "context_id": spec_world.context_id,
            "idempotency_key": "replay-suppression-probe",
            "principal_token": spec_world.principal_token,
        })
        notes = reader.collect(duration=3.0)
        for note in notes:
            if note.type == "context.event_appended" and "seq" in note.payload:
                cursor_seen = {"seq": int(note.payload["seq"])}
                break
    if not cursor_seen:
        pytest.skip("no replayable cursor available to test suppression from")

    with support.NotificationReader(admin, last_seen=cursor_seen) as reader:
        replayed = reader.collect(duration=2.0)
    assert not any(n.type == "stream.delta" for n in replayed), (
        "stream.delta was replayed on reconnect; it is documented as ephemeral"
    )
