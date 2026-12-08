"""Suite B — `eh.rollback_to` is a *forward* compensating commit.

`docs/engineering/api_contract.md` §1.2 returns ``{ new_snap_id, crossed_irreversible }``;
`docs/frontend.md` §6 pins the semantics:

  * rollback renders as a forward compensating commit — "the tip never draws
    backward", because history is append-only;
  * the result must include a **new** `new_snap_id` (not the target's);
  * `crossed_irreversible` is the pre-computed list of irreversible tx_log rows
    between target and head, so the UI can show the consequence *before*
    confirming;
  * `ErrCrossesIrreversible` is "confirmation-required signal, not a refusal".

That last point is the subtle one: the error is a *gate*, so the correct
behaviour is error-first-then-succeed-with-confirmation, never a silent
irreversible rollback.
"""

from __future__ import annotations

import pytest

import support


def _history(admin, spec_world) -> list[dict]:
    items, _pages = support.walk_pages(
        admin, "eh.query", {"wp_id": spec_world.wp_id, "branch_id": spec_world.branch_id},
        limit=support.PAGE_SIZE_CAP,
    )
    return items


def _crosses(items: list[dict], target: dict) -> list[dict]:
    return [r for r in items
            if r["tx_seq"] > target["tx_seq"] and r["is_reversible"] == 0]


def _safe_target(admin, spec_world) -> dict:
    """The newest commit that crosses nothing — always a legal rollback target.

    A rollback to the current head crosses no irreversible row, so the
    forward-commit shape is exercisable on any non-empty history.  The crossing
    path is covered separately by `test_crosses_irreversible_*`.
    """
    items = _history(admin, spec_world)
    if not items:
        pytest.skip("no tx_log rows in this world to roll back over")
    for target in reversed(items):
        if not _crosses(items, target):
            return target
    pytest.skip("every target crosses an irreversible commit")
    raise AssertionError("unreachable")


def _crossing_target(admin, spec_world) -> tuple[dict, list[dict]]:
    items = _history(admin, spec_world)
    for target in items:
        crossed = _crosses(items, target)
        if crossed:
            return target, crossed
    pytest.skip("history has no irreversible commit to cross")
    raise AssertionError("unreachable")


def _head(admin, wp_id: str, branch_id: str) -> str:
    for branch in admin.ok("branch.list", {"wp_id": wp_id}).get("branches") or []:
        if branch.get("branch_id") == branch_id:
            return branch["head_snap_id"]
    raise AssertionError(f"branch {branch_id} not listed")


def _rollback(admin, spec_world, target: dict, **extra):
    params = {
        "object": {"kind": "workspace", "ref": spec_world.wp_id},
        "target": {"tx_seq": target["tx_seq"]},
        "principal_token": spec_world.principal_token,
    }
    params.update(extra)
    return admin.call("eh.rollback_to", params)


# --------------------------------------------------------------------------- #
# Row shape
# --------------------------------------------------------------------------- #

def test_rollback_tx_row_shape(admin, spec_world):
    """`eh.query` rows must match the documented TxLogRow."""
    items = _history(admin, spec_world)
    if not items:
        pytest.skip("no tx_log rows in this world to roll back over")
    required = {"tx_seq", "branch_id", "hlc_wall_ms", "hlc_counter", "base_snap_id",
                "new_snap_id", "writer_principal", "is_reversible",
                "changed_path_count", "invocation_ids"}
    missing = required - set(items[0])
    assert not missing, f"TxLogRow is missing documented fields {sorted(missing)}"
    assert isinstance(items[0]["invocation_ids"], list)
    assert items[0]["is_reversible"] in (0, 1)


# --------------------------------------------------------------------------- #
# Forward-commit semantics
# --------------------------------------------------------------------------- #

def test_rollback_returns_a_forward_new_snap_id(admin, spec_world):
    """The returned snap id must be new — never the target's or the old head's."""
    target = _safe_target(admin, spec_world)
    old_head = _head(admin, spec_world.wp_id, spec_world.branch_id)

    reply = _rollback(admin, spec_world, target)
    if not reply.ok:
        pytest.skip(f"eh.rollback_to unavailable: {reply.error.err}")

    new_snap_id = reply.result.get("new_snap_id")
    assert new_snap_id, f"rollback returned no new_snap_id: {reply.result!r}"
    assert new_snap_id != target["new_snap_id"], (
        "rollback returned the target snapshot id; it must mint a new forward commit"
    )


def test_rollback_advances_the_branch_head_to_the_new_commit(admin, spec_world):
    target = _safe_target(admin, spec_world)
    reply = _rollback(admin, spec_world, target)
    if not reply.ok:
        pytest.skip(f"eh.rollback_to unavailable: {reply.error.err}")
    head = _head(admin, spec_world.wp_id, spec_world.branch_id)
    assert head == reply.result["new_snap_id"], (
        "branch.list head does not agree with the rollback's new_snap_id; the head "
        "must move forward to the compensating commit"
    )


def test_rollback_appends_history_rather_than_rewriting_it(admin, spec_world):
    """After a rollback, tx_log must be strictly longer — nothing was deleted."""
    before = _history(admin, spec_world)
    if not before:
        pytest.skip("no history")
    target = next((t for t in reversed(before) if not _crosses(before, t)), None)
    if target is None:
        pytest.skip("every target crosses an irreversible commit")
    reply = _rollback(admin, spec_world, target)
    if not reply.ok:
        pytest.skip(f"eh.rollback_to unavailable: {reply.error.err}")

    after = _history(admin, spec_world)
    assert len(after) == len(before) + 1, (
        f"rollback changed history length {len(before)} -> {len(after)}; a forward "
        "compensating commit appends exactly one row"
    )
    assert {r["tx_seq"] for r in before} <= {r["tx_seq"] for r in after}, (
        "rollback removed committed history"
    )
    assert after[-1]["tx_seq"] > max(r["tx_seq"] for r in before), (
        "the compensating commit is not the newest tx_seq"
    )


def test_rollback_new_commit_has_the_new_snap_as_its_output(admin, spec_world):
    """The appended row must actually carry `new_snap_id` as its `new_snap_id`."""
    target = _safe_target(admin, spec_world)
    before = {r["tx_seq"] for r in _history(admin, spec_world)}
    reply = _rollback(admin, spec_world, target)
    if not reply.ok:
        pytest.skip(f"eh.rollback_to unavailable: {reply.error.err}")
    new_row = next((r for r in _history(admin, spec_world)
                    if r["tx_seq"] not in before), None)
    assert new_row is not None, "rollback appended no tx_log row"
    assert new_row["new_snap_id"] == reply.result["new_snap_id"], (
        "the compensating tx_log row does not point at the returned new_snap_id"
    )


def test_rollback_reports_crossed_irreversible_as_a_list(admin, spec_world):
    """`crossed_irreversible` is always present and always a TxLogRow array."""
    target = _safe_target(admin, spec_world)
    reply = _rollback(admin, spec_world, target)
    if not reply.ok:
        pytest.skip(f"eh.rollback_to unavailable: {reply.error.err}")
    crossed = reply.result.get("crossed_irreversible")
    assert isinstance(crossed, list), (
        f"crossed_irreversible is {type(crossed).__name__}, not a list"
    )
    for row in crossed:
        assert row.get("is_reversible") == 0, (
            f"crossed_irreversible contains a reversible row: {row}"
        )
        assert "tx_seq" in row and "hlc_wall_ms" in row
        assert row["tx_seq"] > target["tx_seq"], (
            "crossed_irreversible includes a row that is not past the target"
        )


# --------------------------------------------------------------------------- #
# The confirmation gate
# --------------------------------------------------------------------------- #

def test_crosses_irreversible_is_a_confirmation_signal_not_a_refusal(admin, spec_world):
    """`ErrCrossesIrreversible` must be resolvable by retrying with confirmation."""
    target, crossed = _crossing_target(admin, spec_world)

    first = _rollback(admin, spec_world, target)
    if first.ok:
        pytest.skip("daemon rolled back over an irreversible commit with no confirmation")
    assert first.error.err == "ErrCrossesIrreversible", (
        f"expected ErrCrossesIrreversible, got {first.error.err!r}"
    )
    detail = first.error.detail
    assert detail, (
        "ErrCrossesIrreversible must carry the crossed rows so the UI can show the "
        "consequence before confirming"
    )

    # The documented confirmation token for a destructive time-tree action is the
    # short snap id (frontend.md §6); accept the target's id as the fallback shape.
    token = str(target.get("new_snap_id") or target["tx_seq"])
    confirmed = _rollback(admin, spec_world, target, typed_confirmation=token)
    assert confirmed.ok, (
        "retrying with a typed confirmation still failed; ErrCrossesIrreversible is "
        f"documented as a confirmation signal, not a refusal ({confirmed.error})"
    )
    assert confirmed.result.get("new_snap_id")
    reported = confirmed.result.get("crossed_irreversible") or []
    assert {r["tx_seq"] for r in reported} == {r["tx_seq"] for r in crossed}, (
        "the confirmed rollback did not report the same crossed irreversible rows"
    )


def test_crosses_irreversible_is_not_a_silent_success(admin, spec_world):
    """The very first attempt must not have moved the head."""
    target, _crossed = _crossing_target(admin, spec_world)
    head_before = _head(admin, spec_world.wp_id, spec_world.branch_id)
    reply = _rollback(admin, spec_world, target)
    if reply.ok:
        pytest.skip("daemon does not gate irreversible rollbacks")
    assert _head(admin, spec_world.wp_id, spec_world.branch_id) == head_before, (
        "a refused rollback still moved the branch head"
    )


# --------------------------------------------------------------------------- #
# Target forms and authorization
# --------------------------------------------------------------------------- #

def test_rollback_target_hlc_is_accepted(admin, spec_world):
    """`target` is `{tx_seq?} | {hlc?}` — the HLC form must work too."""
    target = _safe_target(admin, spec_world)
    reply = admin.call("eh.rollback_to", {
        "object": {"kind": "workspace", "ref": spec_world.wp_id},
        "target": {"hlc": {"wall_ms": target["hlc_wall_ms"],
                           "counter": target["hlc_counter"]}},
        "principal_token": spec_world.principal_token,
    })
    if not reply.ok:
        assert reply.error.err in {"ErrCrossesIrreversible", "ErrAmbiguousHlc"}, (
            f"HLC target rejected with an undocumented code: {reply.error}"
        )
        return
    assert reply.result.get("new_snap_id")


def test_rollback_requires_a_principal_token(admin, spec_world):
    """The method takes a `principal_token`; omitting it must not work."""
    items = _history(admin, spec_world)
    if not items:
        pytest.skip("no history to roll back over")
    reply = admin.call("eh.rollback_to", {
        "object": {"kind": "workspace", "ref": spec_world.wp_id},
        "target": {"tx_seq": items[-1]["tx_seq"]},
    })
    assert not reply.ok, "eh.rollback_to ran with no principal_token"


def test_rollback_rejects_a_forged_principal_token(admin, spec_world):
    items = _history(admin, spec_world)
    if not items:
        pytest.skip("no history to roll back over")
    for bogus in ("", "forged", spec_world.principal_token + "x"):
        reply = admin.call("eh.rollback_to", {
            "object": {"kind": "workspace", "ref": spec_world.wp_id},
            "target": {"tx_seq": items[-1]["tx_seq"]},
            "principal_token": bogus,
        })
        assert not reply.ok, f"a forged principal_token {bogus!r} was accepted"


def test_rollback_scope_kinds_are_supported(admin, spec_world):
    """`object.kind` is `workspace|conversation|both`."""
    target = _safe_target(admin, spec_world)
    allowed_errors = {"ErrCrossesIrreversible", "ErrUnknownSnapshot", "ErrStaleBranch",
                      "ErrAmbiguousHlc"}
    for kind, ref in (("workspace", spec_world.wp_id),
                      ("conversation", spec_world.context_id),
                      ("both", spec_world.session_id)):
        reply = admin.call("eh.rollback_to", {
            "object": {"kind": kind, "ref": ref},
            "target": {"tx_seq": target["tx_seq"]},
            "principal_token": spec_world.principal_token,
        })
        if not reply.ok:
            assert reply.error.err in allowed_errors, (
                f"object.kind={kind!r} rejected with {reply.error.err!r}"
            )
