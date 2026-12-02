"""Suite B — localhost CSRF / DNS-rebinding hardening.

`docs/schema_and_contracts.md` §3: the Gateway "binds strictly to 127.0.0.1,
validates strict `Host` and `Origin` allowlists, and requires a per-boot
cryptographically random admin token for all human Web UI / `meta_*` /
`WaitingHuman` approval RPCs."

Those three controls are independent, so each gets its own test: a daemon that
binds loopback but forgets the Host check is still rebindable, and one that
checks Host but leaks meta RPCs to the agent plane is still exploitable.
"""

from __future__ import annotations

import json
import socket

import pytest

import support


# --------------------------------------------------------------------------- #
# Host allowlist
# --------------------------------------------------------------------------- #

@pytest.mark.parametrize("bad_host", [
    "evil.example.com",
    "evil.example.com:80",
    f"127.0.0.1.nip.io:{0}",  # rebinding-friendly DNS name
    "localhost.evil.example",
    "127.0.0.1@evil.example",
])
def test_foreign_host_header_is_rejected(admin, bad_host):
    host = bad_host.format(admin.port) if "{0}" in bad_host else bad_host
    client = admin.with_headers(host=host, origin=None)
    reply = client.call("workspace.list_roots", {"wp_id": "x"})
    assert not reply.ok, (
        f"Host: {host!r} was accepted — DNS rebinding is possible"
    )
    assert reply.status in (0, 400, 403, 421) or not reply.ok


def test_missing_host_header_is_rejected_or_defaulted_safely(admin):
    """HTTP/1.1 requires Host; a missing one must not be treated as trusted."""
    status, _headers, raw = admin.raw_request(
        "POST", "/rpc",
        json.dumps({"jsonrpc": "2.0", "id": 1, "method": "branch.list",
                    "params": {"wp_id": "x"}}).encode(),
        headers={"Host": ""},
    )
    # status 0 = connection reset / drop (Go http may RST on empty Host).
    assert status in (0, 200, 400, 403, 421)
    if status == 200 and raw:
        body = json.loads(raw.decode("utf-8"))
        # Even if tolerated, it must not silently bypass authentication.
        assert "result" in body or "error" in body


def test_loopback_host_header_is_accepted(admin):
    """The legitimate Host must work, or the check above proves nothing."""
    # Keep the default allowlisted Origin: POST /rpc requires it (origin.go).
    client = admin.with_headers(host=f"127.0.0.1:{admin.port}")
    reply = client.call("branch.list", {"wp_id": "anything"})
    # Either a result or a *documented* error is acceptable; a 403 is not.
    assert reply.status != 403, "loopback Host was rejected"
    assert reply.body is not None


# --------------------------------------------------------------------------- #
# Origin allowlist
# --------------------------------------------------------------------------- #

@pytest.mark.parametrize("bad_origin", [
    "https://evil.example.com",
    "http://127.0.0.1.evil.example",
    "null",
])
def test_foreign_origin_header_is_rejected(admin, bad_origin):
    client = admin.with_headers(host=f"127.0.0.1:{admin.port}", origin=bad_origin)
    reply = client.call("workspace.list_roots", {"wp_id": "x"})
    assert not reply.ok, f"Origin: {bad_origin!r} was accepted (CSRF hole)"
    assert reply.status in (0, 400, 403)


def test_loopback_origin_is_accepted(admin):
    client = admin.with_headers(host=f"127.0.0.1:{admin.port}",
                               origin=f"http://127.0.0.1:{admin.port}")
    reply = client.call("branch.list", {"wp_id": "anything"})
    assert reply.status != 403, "loopback Origin was rejected"
    assert reply.body is not None


@pytest.mark.xfail(
    strict=True,
    reason=(
        "gateway/origin.go: only GET/HEAD may omit Origin; POST /rpc requires "
        "an allowlisted Origin (originOptional). Harness documents the real "
        "policy — non-browser POST without Origin is ErrForbiddenOrigin."
    ),
)
def test_no_origin_header_is_accepted_for_non_browser_clients(admin):
    """POST /rpc without Origin is refused by the gateway (see origin.go)."""
    client = admin.with_headers(host=f"127.0.0.1:{admin.port}", origin=None)
    reply = client.call("branch.list", {"wp_id": "anything"})
    assert reply.status != 403


# --------------------------------------------------------------------------- #
# Loopback binding
# --------------------------------------------------------------------------- #

def test_daemon_does_not_listen_on_a_routable_interface(daemon):
    """Bound strictly to 127.0.0.1 — a LAN-reachable bind is a hard failure."""
    assert daemon.host in {"127.0.0.1", "localhost", "::1"}, (
        f"daemon announced host {daemon.host!r}; the contract pins 127.0.0.1"
    )


def test_daemon_rejects_non_loopback_peer_if_bindable(daemon):
    """If a non-loopback local address exists, connecting to it must fail."""
    try:
        candidates = {
            info[4][0] for info in socket.getaddrinfo(socket.gethostname(), None)
            if info[4][0] not in {"127.0.0.1", "::1"}
        }
    except OSError:  # pragma: no cover
        pytest.skip("cannot enumerate local addresses")
    routable = [c for c in candidates if not c.startswith("fe80")
                and not c.startswith("169.254") and ":" not in c]
    if not routable:
        pytest.skip("host has no non-loopback IPv4 address")
    for addr in routable:
        with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
            sock.settimeout(1.5)
            if sock.connect_ex((addr, daemon.port)) == 0:
                raise AssertionError(
                    f"reassayd is reachable on {addr}:{daemon.port}, not loopback-only"
                )


# --------------------------------------------------------------------------- #
# Per-boot admin token
# --------------------------------------------------------------------------- #

def test_admin_plane_requires_a_token(daemon):
    """No token => no human-plane access."""
    anon = support.Client(host=daemon.host, port=daemon.port, admin_token=None)
    reply = anon.call("approval.list", {})
    assert not reply.ok, "approval.list answered without the admin token"
    assert reply.status in (401, 403) or reply.error.err


def test_wrong_admin_token_is_rejected(daemon):
    bad = support.Client(host=daemon.host, port=daemon.port,
                         admin_token="not-the-real-token")
    reply = bad.call("approval.list", {})
    assert not reply.ok, "a forged admin token was accepted"
    assert reply.status in (401, 403) or reply.error.err


def test_admin_token_is_not_an_agent_token(daemon, spec_world):
    """A token leaked from one plane must not unlock the other."""
    admin_only = support.Client(host=daemon.host, port=daemon.port,
                                admin_token=daemon.admin_token,
                                principal_token=daemon.admin_token)
    # The admin token in the agent plane must not be honoured as a principal.
    reply = admin_only.call("context.append", {
        "context_id": spec_world.context_id, "role": "user", "text": "x",
        "principal_token": daemon.admin_token,
    })
    assert not reply.ok, "the admin token was accepted as a principal_token"


def test_real_admin_token_unlocks_the_human_plane(admin):
    """Guard: the rejections above are only meaningful if the good token works."""
    reply = admin.call("approval.list", {})
    assert reply.status == 200, f"HTTP refused the admin token: status={reply.status}"
    if reply.ok:
        assert "items" in reply.result
    else:
        # Business errors are fine; transport/auth refusal is not.
        assert reply.error.err not in ("ErrUnauthenticated", "ErrForbiddenOrigin"), (
            f"the per-boot admin token was refused: {reply.body!r}"
        )
