"""Suite B — `approval.decide` and the tier-3 typed-confirmation requirement.

`docs/engineering/api_contract.md` §1.4: ``typed_confirmation?: string`` — "required iff
tier=3 or egress widening".  `docs/frontend.md` §7.2/§7.3 pin what must be
typed: the short snap id for a destructive time-tree action, the endpoint/app
name for egress widening.

This is the last line of defence in the three-tier gate: without it, an
approval card can be cleared by the same habitual keypress that approves a
write.  So both directions are pinned — missing/mismatched confirmation must be
refused with `ErrConfirmationMismatch`, and a correct one must actually decide.

Test hygiene note: `api_contract.md` exposes no RPC that *mints* an approval
ticket (see the spec-gap report), so these tests exercise whatever tickets the
daemon already has pending.  Tests that would consume a ticket skip when the
pool is exhausted, rather than depending on collection order.
"""

from __future__ import annotations

import pytest

import support


def _pending(admin) -> list[dict]:
    result = support.ok_or_skip_stub(
        admin, "approval.list", {"status": "pending", "limit": support.PAGE_SIZE_CAP},
    )
    return result.get("items") or []


def _fresh(admin, *, tier: int | None = None, max_tier: int = 3) -> dict:
    """An undecided ticket, or skip: deciding consumes it for the whole session."""
    for ticket in _pending(admin):
        if tier is not None and ticket.get("tier") != tier:
            continue
        if tier is None and ticket.get("tier", 0) > max_tier:
            continue
        return ticket
    pytest.skip(f"no undecided ticket available (tier={tier}, max_tier={max_tier})")


def _nonconsuming(admin, *, tier: int) -> dict:
    """A ticket used only for assertions that must NOT change its state."""
    for ticket in _pending(admin):
        if ticket.get("tier") == tier:
            return ticket
    pytest.skip(f"no pending tier-{tier} ticket in this daemon's world")


# --------------------------------------------------------------------------- #
# Ticket shape and listing
# --------------------------------------------------------------------------- #

def test_ticket_shape_matches_the_contract(admin):
    """`approval.list` rows must carry the documented Ticket fields."""
    items = _pending(admin)
    if not items:
        pytest.skip("no pending tickets in this daemon's world")
    required = {"ticket_id", "session_id", "op", "args_human", "args_sha256", "tier",
                "is_reversible", "tainted_private", "wp_scopes", "expires_at_ms"}
    missing = required - set(items[0])
    assert not missing, f"Ticket is missing documented fields {sorted(missing)}"
    assert items[0]["tier"] in support.TICKET_TIERS
    assert items[0]["is_reversible"] in (0, 1)
    assert items[0]["tainted_private"] in (0, 1)
    assert isinstance(items[0]["wp_scopes"], list)


def test_tier3_tickets_are_irreversible(admin):
    """Tier 3 is the destructive class: `is_reversible = 0` (`frontend.md` §7.2)."""
    for ticket in _pending(admin):
        if ticket.get("tier") == 3:
            assert ticket["is_reversible"] == 0, (
                f"tier-3 ticket {ticket['ticket_id']} claims is_reversible=1"
            )


def test_approval_list_status_filter(admin):
    for status in ("pending", "decided"):
        result = support.ok_or_skip_stub(
            admin, "approval.list", {"status": status, "limit": 50},
        )
        assert isinstance(result.get("items"), list)
    pending_ids = {t["ticket_id"] for t in _pending(admin)}
    decided = {t["ticket_id"] for t in support.ok_or_skip_stub(
        admin, "approval.list", {"status": "decided", "limit": 200},
    )["items"]}
    assert not (pending_ids & decided), (
        f"tickets listed as both pending and decided: {sorted(pending_ids & decided)}"
    )


# --------------------------------------------------------------------------- #
# Non-tier-3 path
# --------------------------------------------------------------------------- #

def test_plain_decision_needs_no_typed_confirmation(admin):
    """A tier-0/1/2 ticket decides with a bare `decision`."""
    ticket = _fresh(admin, max_tier=2)
    reply = admin.call("approval.decide",
                       {"ticket_id": ticket["ticket_id"], "decision": "deny"})
    assert reply.ok, f"a non-destructive ticket refused a plain deny: {reply.error}"


# --------------------------------------------------------------------------- #
# Tier 3: typed confirmation is mandatory
# --------------------------------------------------------------------------- #

def test_tier3_without_typed_confirmation_is_rejected(admin):
    """The headline gate: tier 3 cannot be cleared by a bare decision."""
    ticket = _nonconsuming(admin, tier=3)
    reply = admin.call("approval.decide",
                       {"ticket_id": ticket["ticket_id"], "decision": "allow_once"})
    assert not reply.ok, (
        "a tier-3 (irreversible) approval was granted with no typed confirmation"
    )
    assert reply.error.err == "ErrConfirmationMismatch", (
        f"expected ErrConfirmationMismatch, got {reply.error.err!r}"
    )


def test_tier3_rejection_leaves_the_ticket_pending(admin):
    """A refused confirmation must not consume the ticket."""
    ticket = _nonconsuming(admin, tier=3)
    admin.call("approval.decide",
               {"ticket_id": ticket["ticket_id"], "decision": "allow_once"})
    still_pending = {t["ticket_id"] for t in _pending(admin)}
    assert ticket["ticket_id"] in still_pending, (
        "a refused typed confirmation consumed the ticket"
    )


@pytest.mark.parametrize("blank", ["", "   ", "\t", "\n"])
def test_tier3_with_blank_typed_confirmation_is_rejected(admin, blank):
    """Whitespace is not a typed confirmation."""
    ticket = _nonconsuming(admin, tier=3)
    reply = admin.call("approval.decide", {
        "ticket_id": ticket["ticket_id"], "decision": "allow_once",
        "typed_confirmation": blank,
    })
    assert not reply.ok, f"blank typed_confirmation {blank!r} was accepted"
    assert reply.error.err == "ErrConfirmationMismatch"


@pytest.mark.parametrize("wrong", ["yes", "allow", "ok", "true", "y"])
def test_tier3_with_wrong_typed_confirmation_is_rejected(admin, wrong):
    """Typing *something* is not enough: it must match the documented token."""
    ticket = _nonconsuming(admin, tier=3)
    reply = admin.call("approval.decide", {
        "ticket_id": ticket["ticket_id"], "decision": "allow_once",
        "typed_confirmation": wrong,
    })
    assert not reply.ok, f"typed_confirmation {wrong!r} was accepted for a tier-3 ticket"
    assert reply.error.err == "ErrConfirmationMismatch"


def test_tier3_with_wrong_ticket_id_as_confirmation_is_rejected(admin):
    """The typed token is ticket/op specific, not just 'some identifier'."""
    ticket = _nonconsuming(admin, tier=3)
    reply = admin.call("approval.decide", {
        "ticket_id": ticket["ticket_id"], "decision": "allow_once",
        "typed_confirmation": ticket["ticket_id"] + "-not-it",
    })
    assert not reply.ok
    assert reply.error.err == "ErrConfirmationMismatch"


def test_tier3_with_correct_confirmation_is_accepted(admin):
    """The positive direction: without this, the gate could just always refuse."""
    ticket = _fresh(admin, tier=3)
    reply = admin.call("approval.decide", {
        "ticket_id": ticket["ticket_id"], "decision": "allow_once",
        "typed_confirmation": ticket["ticket_id"],
    })
    if not reply.ok:
        assert reply.error.err != "ErrConfirmationMismatch", (
            "the ticket's own id was rejected as typed_confirmation; the documented "
            f"token must be derivable from the ticket ({reply.error.detail})"
        )
        pytest.skip(f"could not decide the ticket for another reason: {reply.error.err}")
    assert reply.result["status"] == "approved"


def test_tainted_private_ticket_needs_typed_confirmation(admin):
    """Egress widening from a tainted session is the other documented trigger."""
    ticket = next((t for t in _pending(admin) if t.get("tainted_private") == 1), None)
    if ticket is None:
        pytest.skip("no tainted ticket in this world")
    reply = admin.call("approval.decide",
                       {"ticket_id": ticket["ticket_id"], "decision": "allow_once"})
    assert not reply.ok, "a tainted-private approval was granted without typed confirmation"
    assert reply.error.err == "ErrConfirmationMismatch"


# --------------------------------------------------------------------------- #
# Typed decisions, expiry, single use
# --------------------------------------------------------------------------- #

def test_decision_values_are_typed(admin):
    ticket = _nonconsuming(admin, tier=3)
    for bogus in ("approve", "ALLOW", "allow", "true", ""):
        reply = admin.call("approval.decide",
                           {"ticket_id": ticket["ticket_id"], "decision": bogus})
        assert not reply.ok, f"decision {bogus!r} is not in the documented decision set"


def test_expired_ticket_resolves_to_deny(admin):
    """`ErrTicketExpired` — "expiry resolves to deny"."""
    expired = next((t for t in _pending(admin)
                    if isinstance(t.get("expires_at_ms"), (int, float))
                    and t["expires_at_ms"] < 0), None)
    if expired is None:
        pytest.skip("no expired ticket reachable via the documented RPCs")
    reply = admin.call("approval.decide",
                       {"ticket_id": expired["ticket_id"], "decision": "allow_once"})
    assert not reply.ok
    assert reply.error.err in {"ErrTicketExpired", "ErrTicketConsumed"}


def test_double_decide_reports_consumed(admin):
    """A decided ticket cannot be decided twice (`ErrTicketConsumed`)."""
    ticket = _fresh(admin, max_tier=2)
    first = admin.call("approval.decide",
                       {"ticket_id": ticket["ticket_id"], "decision": "deny"})
    if not first.ok:
        pytest.skip(f"could not decide the fixture ticket: {first.error.err}")
    second = admin.call("approval.decide",
                        {"ticket_id": ticket["ticket_id"], "decision": "deny"})
    assert not second.ok, "a ticket was decided twice"
    assert second.error.err == "ErrTicketConsumed"


def test_decide_response_shape(admin):
    ticket = _fresh(admin, max_tier=2)
    reply = admin.call("approval.decide",
                       {"ticket_id": ticket["ticket_id"], "decision": "deny"})
    if not reply.ok:
        pytest.skip(f"decide unavailable: {reply.error.err}")
    assert set(reply.result) >= {"ticket_id", "status"}
    assert reply.result["status"] in {"approved", "denied"}
    assert reply.result["status"] == "denied"
    assert reply.result["ticket_id"] == ticket["ticket_id"]


# --------------------------------------------------------------------------- #
# Grants
# --------------------------------------------------------------------------- #

def test_session_grant_get_is_append_only_newest_wins(admin, spec_world):
    result = admin.ok("session.grant.get", {"session_id": spec_world.session_id})
    grants = result.get("grants") or []
    assert isinstance(grants, list)
    for grant in grants:
        assert set(grant) >= {"grant_id", "class", "wp_scopes", "net_domains",
                              "allowed_endpoints", "allowed_apps"}
        assert grant["class"] in {0, 1, 2, 3}


def test_session_grant_get_requires_the_admin_token(daemon, spec_world):
    anon = support.Client(host=daemon.host, port=daemon.port, admin_token=None)
    reply = anon.call("session.grant.get", {"session_id": spec_world.session_id})
    assert not reply.ok, "session.grant.get answered with no admin token"
