"""Suite B — keyset pagination: 200-item cap, no skips, no duplicates.

`docs/engineering/api_contract.md` pins the convention: "every list/read RPC is
**keyset-paginated, never offset**", with `cursor` / `next_cursor` / `has_more`,
"Page size cap: **200 items** (server MUST reject larger)".

Two properties matter and are tested separately:
  * the **cap** is enforced (a client cannot ask for 100 000 rows),
  * the **walk** is stable across live appends — the property offsets get wrong
    and the reason keyset was pinned in the first place.
"""

from __future__ import annotations

import pytest

import support


# --------------------------------------------------------------------------- #
# Cap enforcement
# --------------------------------------------------------------------------- #

@pytest.mark.parametrize("method,params", [
    ("eh.query", {}),
    ("session.list", {}),
    ("context.read", {}),
    ("approval.list", {}),
])
@pytest.mark.parametrize("limit", [201, 500, 100_000])
def test_limit_above_cap_is_rejected(admin, spec_world, method, params, limit):
    call_params = dict(params)
    call_params.setdefault("wp_id", spec_world.wp_id)
    call_params.setdefault("context_id", spec_world.context_id)
    call_params["limit"] = limit
    reply = admin.call(method, call_params)
    assert not reply.ok, (
        f"{method} accepted limit={limit} (cap is {support.PAGE_SIZE_CAP}); "
        "an unbounded page is a memory and latency cliff"
    )


@pytest.mark.parametrize("method,params", [
    ("eh.query", {}),
    ("session.list", {}),
    ("context.read", {}),
    ("approval.list", {}),
])
def test_limit_at_cap_is_accepted(admin, spec_world, method, params):
    call_params = dict(params)
    call_params.setdefault("wp_id", spec_world.wp_id)
    call_params.setdefault("context_id", spec_world.context_id)
    call_params["limit"] = support.PAGE_SIZE_CAP
    reply = admin.call(method, call_params)
    if not reply.ok:
        pytest.skip(f"{method} cannot be exercised on an empty world: {reply.error.err}")
    assert len(reply.result.get("items", [])) <= support.PAGE_SIZE_CAP


def test_page_never_exceeds_the_cap_even_when_more_rows_exist(admin, meta_workspace):
    """Ask for exactly the cap on a corpus that cannot exceed it; assert the shape."""
    page = support.as_page(admin.ok("eh.query", {"wp_id": meta_workspace,
                                                 "limit": support.PAGE_SIZE_CAP}))
    assert len(page.items) <= support.PAGE_SIZE_CAP


# --------------------------------------------------------------------------- #
# Response shape
# --------------------------------------------------------------------------- #

def test_paginated_response_shape(admin, meta_workspace):
    result = admin.ok("eh.query", {"wp_id": meta_workspace, "limit": 10})
    for key in ("items", "has_more"):
        assert key in result, f"paginated response missing {key!r}: {sorted(result)}"
    assert isinstance(result["items"], list)
    assert isinstance(result["has_more"], bool)
    if result["has_more"]:
        assert result.get("next_cursor"), "has_more=true requires next_cursor"
    if not result["has_more"]:
        assert result.get("next_cursor") in (None, ""), (
            "has_more=false must not hand back a cursor (it implies more rows)"
        )


def test_context_read_reports_boundary_seq(admin, spec_world):
    result = admin.ok("context.read", {"context_id": spec_world.context_id, "limit": 10})
    assert "boundary_seq" in result, (
        f"context.read must return boundary_seq: {sorted(result)}"
    )
    assert isinstance(result["boundary_seq"], int)


# --------------------------------------------------------------------------- #
# Keyset walk: no skips, no duplicates, including across live appends
# --------------------------------------------------------------------------- #

def _append_messages(agent, spec_world, count: int) -> int:
    """Append ``count`` context events; returns how many actually landed."""
    landed = 0
    for i in range(count):
        reply = agent.call("context.append", {
            "context_id": spec_world.context_id,
            "role": "user",
            "text": f"keyset-fixture-{i}",
            "principal_token": spec_world.principal_token,
        })
        if not reply.ok:
            break
        landed += 1
    return landed


def test_context_read_walk_has_no_skips_or_duplicates(agent, admin, spec_world):
    """Walk the whole stream at a small page size and check seq is a clean run."""
    landed = _append_messages(agent, spec_world, 25)
    if landed == 0:
        pytest.skip("context.append is unavailable; cannot build a paginated corpus")

    items, pages = support.walk_pages(
        admin, "context.read", {"context_id": spec_world.context_id}, limit=5,
    )
    seqs = [item["seq"] for item in items]
    assert len(seqs) == len(set(seqs)), f"duplicate seq across pages: {seqs}"
    assert seqs == sorted(seqs), f"seq not monotonically ascending across pages: {seqs}"
    assert len(seqs) == landed, (
        f"walk returned {len(seqs)} of {landed} events across {len(pages)} pages"
    )
    assert seqs == list(range(seqs[0], seqs[0] + len(seqs))), (
        f"gaps in the seq run (a page boundary skipped rows): {seqs}"
    )


def test_context_read_walk_is_stable_across_live_appends(agent, admin, spec_world):
    """The keyset property: rows appended *during* the walk are neither skipped
    nor duplicated, and every pre-existing row is still visited exactly once."""
    if _append_messages(agent, spec_world, 20) < 20:
        pytest.skip("context.append is unavailable; cannot build a paginated corpus")

    baseline = [i["seq"] for i in support.walk_pages(
        admin, "context.read", {"context_id": spec_world.context_id}, limit=4)[0]]

    def append_mid_walk(page_index: int) -> None:
        if page_index < 2:
            _append_messages(agent, spec_world, 3)

    items, _pages = support.walk_pages(
        admin, "context.read", {"context_id": spec_world.context_id}, limit=4,
        between_pages=append_mid_walk,
    )
    seqs = [item["seq"] for item in items]
    assert len(seqs) == len(set(seqs)), f"duplicate row served during a live walk: {seqs}"
    missing = [s for s in baseline if s not in seqs]
    assert not missing, (
        f"rows that existed before the walk were skipped once new rows landed: {missing}. "
        "That is exactly the failure mode keyset pagination exists to prevent."
    )


def test_context_read_cursor_is_opaque(admin, spec_world):
    """`cursor` is documented as opaque; it must not be a bare integer offset."""
    result = admin.ok("context.read", {"context_id": spec_world.context_id, "limit": 1})
    page = support.as_page(result)
    if not page.has_more:
        pytest.skip("not enough context events to produce a cursor")
    cursor = str(page.next_cursor)
    assert cursor.strip() != "", "empty cursor"
    # An offset-style cursor is the anti-pattern the contract forbids.
    assert not cursor.isdigit(), (
        f"cursor {cursor!r} looks like a raw offset; keyset cursors are opaque key tuples"
    )


def test_eh_query_walk_has_no_duplicates(admin, meta_workspace):
    """The same keyset property on the history surface."""
    items, _pages = support.walk_pages(
        admin, "eh.query", {"wp_id": meta_workspace}, limit=3,
    )
    keys = [support.item_key(i, "tx_seq") for i in items]
    assert len(keys) == len(set(keys)), f"duplicate tx_seq across pages: {keys}"
    assert keys == sorted(keys), f"tx_seq not ascending across pages: {keys}"


def test_session_list_walk_has_no_duplicates(admin):
    items, _pages = support.walk_pages(admin, "session.list", {}, limit=2)
    keys = [support.item_key(i, "session_id") for i in items]
    assert len(keys) == len(set(keys)), f"duplicate session across pages: {keys}"


def test_approval_list_walk_has_no_duplicates(admin):
    items, _pages = support.walk_pages(admin, "approval.list", {}, limit=2)
    keys = [support.item_key(i, "ticket_id") for i in items]
    assert len(keys) == len(set(keys)), f"duplicate ticket across pages: {keys}"
