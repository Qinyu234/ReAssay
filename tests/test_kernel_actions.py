"""动作三态：pending 可查询，终态不可回退，取消不等于失败。"""

from __future__ import annotations

import pytest

from reassay.kernel.actions import (
    ActionJournal,
    ActionState,
    DuplicateAction,
    IllegalTransition,
    LeaseHeld,
    UnknownAction,
)


def _begin(journal: ActionJournal, action_id: str = "a1") -> None:
    journal.begin(
        action_id=action_id,
        capability="write",
        target="docs/a.md",
        actor="alice",
        trace_id="t" * 32,
        snapshot="s1",
        now=1.0,
    )


def test_begin_is_pending() -> None:
    journal = ActionJournal()
    _begin(journal)
    action = journal.get("a1")
    assert action.state is ActionState.PENDING
    assert not action.terminal
    assert action.actor == "alice"


def test_succeed_records_artifact_and_after_snapshot() -> None:
    journal = ActionJournal()
    _begin(journal)
    action = journal.succeed(
        "a1", result="wrote", artifact="blob", after="s2", now=2.0
    )
    assert action.state is ActionState.SUCCEEDED
    assert action.artifact == "blob"
    assert action.after == "s2"
    assert action.updated_at == 2.0


def test_fail_records_error() -> None:
    journal = ActionJournal()
    _begin(journal)
    action = journal.fail("a1", error="boom", now=2.0)
    assert action.state is ActionState.FAILED
    assert action.error == "boom"


def test_cancel_stays_pending() -> None:
    journal = ActionJournal()
    _begin(journal)
    action = journal.cancel("a1", reason="user", now=2.0)
    assert action.state is ActionState.PENDING
    assert action.note == "cancelled: user"
    assert len(journal.pending()) == 1


def test_terminal_cannot_transition_again() -> None:
    journal = ActionJournal()
    _begin(journal)
    journal.succeed("a1", result="ok", now=2.0)
    with pytest.raises(IllegalTransition):
        journal.fail("a1", error="late", now=3.0)
    with pytest.raises(IllegalTransition):
        journal.cancel("a1", reason="late", now=3.0)


def test_failed_cannot_become_successful() -> None:
    journal = ActionJournal()
    _begin(journal)
    journal.fail("a1", error="boom", now=2.0)
    with pytest.raises(IllegalTransition):
        journal.succeed("a1", result="ok", now=3.0)


def test_success_is_idempotent_only_with_same_result() -> None:
    journal = ActionJournal()
    _begin(journal)
    first = journal.succeed("a1", result="ok", now=2.0)
    second = journal.succeed("a1", result="ok", now=3.0)
    assert first == second
    with pytest.raises(IllegalTransition):
        journal.succeed("a1", result="different", now=4.0)


def test_duplicate_action_id_is_rejected() -> None:
    journal = ActionJournal()
    _begin(journal)
    with pytest.raises(DuplicateAction):
        _begin(journal)


def test_unknown_action_is_explicit() -> None:
    with pytest.raises(UnknownAction):
        ActionJournal().get("nope")


def test_reconcile_requires_a_result() -> None:
    journal = ActionJournal()
    _begin(journal)
    action = journal.reconcile("a1", succeeded=True, detail="found", now=2.0)
    assert action.state is ActionState.SUCCEEDED
    assert action.result == "found"


def test_journal_has_no_delete() -> None:
    assert not hasattr(ActionJournal, "delete")
    assert not hasattr(ActionJournal, "remove")


def test_claim_sets_a_lease_and_blocks_another_owner() -> None:
    journal = ActionJournal()
    _begin(journal)
    claimed = journal.claim("a1", owner="worker-1", lease_seconds=10.0, now=2.0)
    assert claimed.lease_owner == "worker-1"
    assert claimed.lease_until == 12.0
    with pytest.raises(LeaseHeld):
        journal.claim("a1", owner="worker-2", lease_seconds=10.0, now=3.0)
    same = journal.claim("a1", owner="worker-1", lease_seconds=10.0, now=3.0)
    assert same.lease_until == 13.0


def test_expired_only_reports_leased_pending() -> None:
    journal = ActionJournal()
    _begin(journal, "a1")
    _begin(journal, "a2")
    journal.claim("a2", owner="worker", lease_seconds=10.0, now=2.0)
    assert [action.action_id for action in journal.expired(now=20.0)] == ["a2"]
    assert journal.expired(now=5.0) == ()


def test_reconcile_expired_requires_an_explicit_result() -> None:
    journal = ActionJournal()
    _begin(journal)
    journal.claim("a1", owner="worker", lease_seconds=1.0, now=2.0)
    resolved = journal.reconcile_expired(
        now=10.0, succeeded=False, detail="worker crashed"
    )
    assert len(resolved) == 1
    assert resolved[0].state is ActionState.FAILED
    assert resolved[0].error == "worker crashed"
    assert resolved[0].lease_owner is None


def test_terminal_action_has_no_lease() -> None:
    journal = ActionJournal()
    _begin(journal)
    journal.claim("a1", owner="worker", lease_seconds=10.0, now=2.0)
    done = journal.succeed("a1", result="ok", now=3.0)
    assert done.lease_owner is None
    assert done.lease_until is None
    with pytest.raises(IllegalTransition):
        journal.claim("a1", owner="worker", lease_seconds=10.0, now=4.0)


def test_release_lease_keeps_pending() -> None:
    journal = ActionJournal()
    _begin(journal)
    journal.claim("a1", owner="worker", lease_seconds=10.0, now=2.0)
    released = journal.release_lease("a1", now=3.0)
    assert released.state is ActionState.PENDING
    assert released.lease_owner is None
    assert released.lease_until is None
