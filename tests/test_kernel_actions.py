"""动作三态：pending 可查询，终态不可回退，取消不等于失败。"""

from __future__ import annotations

import pytest

from myagi.kernel.actions import (
    ActionJournal,
    ActionState,
    DuplicateAction,
    IllegalTransition,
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
