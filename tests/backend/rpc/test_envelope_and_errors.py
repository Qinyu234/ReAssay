"""Suite B — JSON-RPC 2.0 envelope shape and the pinned error envelope.

`docs/engineering/api_contract.md` §3: the machine-readable contract is ``data.err``, and
``code`` is always ``-32000``.  Clients are told to treat an unknown ``err`` as
a fatal client bug, so the *server* half of that bargain is that every error it
emits is one of the documented strings.
"""

from __future__ import annotations

import json
import re

import pytest

import support


def test_success_envelope_echoes_jsonrpc_and_id(admin):
    reply = admin.call("branch.list", {"wp_id": "does-not-exist"})
    body = reply.body
    assert isinstance(body, dict), f"non-object JSON body: {reply.raw[:300]!r}"
    assert body.get("jsonrpc") == "2.0"
    assert "id" in body
    assert reply.request_id == body["id"]
    # Exactly one of result/error, never both.
    assert ("result" in body) ^ ("error" in body)


def test_success_has_no_error_key(admin):
    reply = admin.call("branch.list", {"wp_id": "does-not-exist"})
    if reply.ok:
        assert "error" not in reply.body
    else:
        # A missing workspace is a legitimate error; the point of this test is
        # only that a *successful* reply never carries an error object.
        assert "error" in reply.body and "result" not in reply.body


def test_error_envelope_shape(admin):
    """Every error carries jsonrpc, id, code, message and data.err."""
    reply = admin.call("workspace.list_roots", {"wp_id": "no-such-workspace"})
    assert not reply.ok
    body = reply.body
    assert body.get("jsonrpc") == "2.0"
    assert body.get("id") == reply.request_id
    error = body.get("error")
    assert isinstance(error, dict), f"error is not an object: {body!r}"
    assert error.get("code") == support.SERVER_ERROR_CODE, (
        f"code must always be -32000, got {error.get('code')!r}"
    )
    assert isinstance(error.get("message"), str) and error["message"]
    data = error.get("data")
    assert isinstance(data, dict), f"error.data is not an object: {data!r}"
    assert isinstance(data.get("err"), str), f"error.data.err missing: {data!r}"


def test_error_code_is_always_the_server_band(admin):
    """A handful of distinct failure modes all use -32000."""
    failures = [
        ("workspace.list_roots", {"wp_id": "nope-1"}),
        ("session.get", {"session_id": "nope-2"}),
        ("context.read", {"context_id": "nope-3"}),
        ("eh.query", {"wp_id": "nope-4"}),
        ("fs_cat", {"path": "nope", "base_snap_id": "nope"}),
        ("approval.decide", {"ticket_id": "nope-5", "decision": "deny"}),
    ]
    seen = []
    for method, params in failures:
        reply = admin.call(method, params)
        if reply.ok:
            continue  # a lenient method that returns an empty page is not an error case
        error = reply.error
        assert error.code == support.SERVER_ERROR_CODE, (
            f"{method}: code={error.code!r} (must be {support.SERVER_ERROR_CODE})"
        )
        seen.append(error.err)
    assert seen, "no failure mode produced an error envelope at all"


def test_error_codes_are_documented(admin, spec_world):
    """`data.err` must be drawn from the per-method sets in api_contract.md.

    Where the port is *silent* — a lookup by an id that does not exist, an
    unknown method — the test cannot demand a specific string without inventing
    contract text, so it demands only the documented *shape*: a stable,
    machine-readable `ErrXxx` code (clients switch on `data.err`, and "unknown
    err is a fatal client bug" only works if codes are drawn from a closed set).
    """
    probes = [
        ("workspace.list_roots", {"wp_id": "missing-wp"}),
        ("session.get", {"session_id": "missing-session"}),
        ("context.read", {"context_id": "missing-ctx"}),
        ("eh.query", {"wp_id": "missing-wp"}),
        ("eh.diff", {"object": {"kind": "snapshot", "ref": "missing"},
                     "a": {"snap_id": "missing"}, "b": {"snap_id": "missing"}}),
        ("eh.fork", {"snap_id": "missing", "target_mount_path": "x",
                     "principal_token": spec_world.principal_token}),
        ("context.append", {"context_id": spec_world.context_id, "role": "user",
                            "text": "x", "principal_token": "bogus"}),
        ("context.send", {"context_id": spec_world.context_id, "idempotency_key": "k",
                          "principal_token": "bogus"}),
        ("approval.decide", {"ticket_id": "missing", "decision": "deny"}),
    ]
    documented = support.ERROR_CODES | support.ERROR_CODES_EXTRA
    undocumented = []
    for method, params in probes:
        reply = admin.call(method, params)
        if reply.ok:
            continue
        err = reply.error.err
        if err is None:
            undocumented.append(f"{method} -> no data.err at all")
        elif err not in documented and not re.fullmatch(r"Err[A-Za-z0-9]+", err):
            undocumented.append(f"{method} -> {err!r} is not an ErrXxx code")
    assert not undocumented, (
        "errors are not machine-readable ErrXxx codes (api_contract.md §3 says clients "
        f"must treat unknown err values as fatal bugs): {undocumented}"
    )


def test_error_detail_is_an_object_when_present(admin):
    reply = admin.call("context.read", {"context_id": "missing-ctx"})
    if reply.ok:
        pytest.skip("context.read on a missing id did not error")
    detail = reply.error.detail
    assert isinstance(detail, dict)


def test_error_message_names_the_code(admin):
    """The pinned example uses the code as the message; at minimum it must echo it."""
    reply = admin.call("context.read", {"context_id": "missing-ctx"})
    if reply.ok:
        pytest.skip("context.read on a missing id did not error")
    error = reply.error
    assert error.err in error.message, (
        f"message {error.message!r} does not mention data.err {error.err!r}"
    )


def test_unknown_method_is_an_error(admin):
    reply = admin.call("no.such.method", {})
    assert not reply.ok, "an unknown method must not succeed"
    assert reply.error.code == support.SERVER_ERROR_CODE


def test_malformed_json_is_an_error(admin):
    status, _headers, raw = admin.raw_request("POST", "/rpc", b"{not json")
    assert status >= 400 or raw, "malformed JSON produced no response"
    if raw:
        body = json.loads(raw.decode("utf-8"))
        if "error" in body:
            assert body["error"].get("code") in {-32700, support.SERVER_ERROR_CODE}


def test_missing_jsonrpc_version_is_rejected_or_tolerated_consistently(admin):
    """Whatever the choice, it must not be a crash: response is a valid JSON-RPC object."""
    payload = json.dumps({"id": 1, "method": "branch.list", "params": {}}).encode()
    status, _headers, raw = admin.raw_request("POST", "/rpc", payload)
    assert raw, "no response body"
    body = json.loads(raw.decode("utf-8"))
    assert isinstance(body, dict)
    assert ("result" in body) ^ ("error" in body), body


def test_notifications_method_shape_if_present(admin):
    """If the daemon exposes a ping/health method, it must obey the envelope too."""
    for method in ("ping", "health", "status"):
        reply = admin.call(method, {})
        if reply.ok:
            assert reply.body.get("jsonrpc") == "2.0"
            return
    pytest.skip("daemon exposes no ping/health method")
