"""Suite B — dual-plane authorization: human (admin token) vs agent (principal_token).

`docs/engineering/api_contract.md` splits methods by plane.  The agent plane carries a
turn-scoped `principal_token` inside `params`; the human plane carries the
per-boot admin token as a transport credential.  The contract only holds if the
split is enforced *server-side*: an agent that can reach `approval.decide` or
`meta.presets.create` can grant itself anything.

These tests therefore assert both directions:
  * agent-plane methods work for the agent and are refused for a bare admin client
    that presents no `principal_token`, and
  * human-plane methods are refused for an agent token presented as a principal.
"""

from __future__ import annotations

import pytest

import support

# §1.4 — human plane (admin token).
HUMAN_PLANE = [
    ("approval.list", {}),
    ("approval.decide", {"ticket_id": "t", "decision": "deny"}),
    ("session.grant.get", {"session_id": "s"}),
    ("meta.workspaces.list", {}),
    ("meta.presets.list", {}),
    ("meta.endpoints.list", {}),
    ("meta.app_connectors.list", {}),
]

# §1.2/§1.3 — methods that must be driven by a turn-scoped principal_token.
AGENT_PLANE = [
    ("context.append", {"role": "user", "text": "x"}),
    ("context.send", {"idempotency_key": "k"}),
    ("eh.fork", {"snap_id": "s", "target_mount_path": "m"}),
    ("eh.rollback_to", {"object": {"kind": "workspace", "ref": "r"},
                        "target": {"tx_seq": 1}}),
]


@pytest.mark.parametrize("method,params", HUMAN_PLANE)
def test_human_plane_requires_the_admin_token(daemon, method, params):
    anon = support.Client(host=daemon.host, port=daemon.port, admin_token=None)
    reply = anon.call(method, params)
    assert not reply.ok, f"{method} answered with no admin token"
    assert reply.status in (401, 403) or reply.error.err


@pytest.mark.parametrize("method,params", HUMAN_PLANE)
def test_human_plane_accepts_the_admin_token(admin, method, params):
    """The admin token is the only thing standing between the two, so it must work."""
    reply = admin.call(method, params)
    # A missing ticket/session is a domain error, not an auth error: what matters
    # is that the request got *past* the plane check.
    if not reply.ok:
        assert reply.error.err not in {"ErrUnauthorizedScope"}, (
            f"{method} rejected the admin token as unauthorized: {reply.error}"
        )
        assert reply.status not in (401, 403), (
            f"{method} rejected the admin token with HTTP {reply.status}"
        )


@pytest.mark.parametrize("method,params", AGENT_PLANE)
def test_agent_plane_rejects_a_missing_principal_token(admin, spec_world, method, params):
    """No principal_token anywhere => the agent plane must refuse."""
    call_params = dict(params)
    call_params.setdefault("context_id", spec_world.context_id)
    reply = admin.call(method, call_params)
    assert not reply.ok, f"{method} succeeded with no principal_token (admin-only client)"


def test_agent_plane_accepts_the_real_principal_token(agent, spec_world):
    """The mirror guard: a genuine turn token must be accepted."""
    reply = agent.call("context.append", {
        "context_id": spec_world.context_id,
        "role": "user",
        "text": "hello from the agent plane",
        "principal_token": spec_world.principal_token,
    })
    if not reply.ok:
        # ErrArchivedContext / ErrTaintedEgress are domain errors, not auth errors.
        assert reply.error.err not in {"ErrUnauthorizedScope"}, (
            f"a real principal_token was refused: {reply.error}"
        )
        assert reply.status not in (401, 403)
    else:
        assert "seq" in reply.result


def test_admin_token_is_not_a_valid_principal_token(admin, spec_world):
    """The planes are disjoint: the admin secret must not act as a turn token."""
    reply = admin.call("context.append", {
        "context_id": spec_world.context_id,
        "role": "user",
        "text": "x",
        "principal_token": admin.admin_token,
    })
    assert not reply.ok, "the admin token was accepted as a principal_token"


def test_principal_token_is_not_a_valid_admin_token(daemon, spec_world):
    """...and the reverse."""
    forged_admin = support.Client(host=daemon.host, port=daemon.port,
                                  admin_token=spec_world.principal_token)
    reply = forged_admin.call("approval.list", {})
    assert not reply.ok, "a principal_token was accepted as the admin token"


def test_expired_or_forged_principal_token_is_rejected(admin, spec_world):
    for bogus in ("", "forged-token", spec_world.principal_token + "x"):
        reply = admin.call("context.append", {
            "context_id": spec_world.context_id, "role": "user", "text": "x",
            "principal_token": bogus,
        })
        assert not reply.ok, f"principal_token {bogus!r} was accepted"


def test_agent_plane_cannot_reach_meta_methods(agent, spec_world):
    """Grant escalation: the agent must not be able to write grant/preset rows."""
    escalations = [
        ("meta.presets.create", {"preset_id": "p", "name": "n", "system_prompt": "s",
                                 "tool_defs_json": "[]",
                                 "edit_lowering_adapter": "verbatim_replace",
                                 "created_at_ms": 1}),
        ("meta.endpoints.upsert", {"endpoint_id": "e", "wire_protocol": "openai_chat",
                                   "base_url": "http://x", "data_tier": "public_only"}),
        ("meta.workspaces.create", {"wp_id": "w", "name": "w", "boxfile_toml": "",
                                    "created_hlc_wall_ms": 1,
                                    "created_hlc_counter": 0}),
    ]
    for method, params in escalations:
        call_params = dict(params)
        call_params["principal_token"] = spec_world.principal_token
        reply = agent.call(method, call_params)
        assert not reply.ok, f"the agent plane reached {method} (privilege escalation)"


def test_agent_plane_cannot_decide_its_own_approval(agent, spec_world):
    """The whole gate is theatre if the requester can approve itself."""
    reply = agent.call("approval.decide", {
        "ticket_id": "any-ticket", "decision": "allow_once",
        "principal_token": spec_world.principal_token,
    })
    assert not reply.ok, "the agent plane decided an approval"
