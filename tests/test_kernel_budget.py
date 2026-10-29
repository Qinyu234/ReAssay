"""预算：没有报价不提交，超限在提交前失败。"""

from __future__ import annotations

import pytest

from reassay.kernel.budget import (
    BudgetExceeded,
    BudgetLedger,
    Quote,
    QuoteViolated,
    UnknownReservation,
    UnpricedCall,
)


def test_unpriced_call_is_refused() -> None:
    ledger = BudgetLedger(limit=100)
    with pytest.raises(UnpricedCall):
        ledger.reserve(None, now=1.0)


def test_reserve_holds_budget_until_settled() -> None:
    ledger = BudgetLedger(limit=100)
    reservation = ledger.reserve(Quote("q1", 30), now=1.0)
    assert ledger.reserved == 30
    assert ledger.remaining == 70
    assert ledger.spent == 0
    ledger.settle(reservation.reservation_id, 20)
    assert ledger.spent == 20
    assert ledger.reserved == 0
    assert ledger.remaining == 80


def test_exceeding_budget_fails_before_reservation() -> None:
    ledger = BudgetLedger(limit=10)
    with pytest.raises(BudgetExceeded):
        ledger.reserve(Quote("q1", 11), now=1.0)
    assert ledger.reserved == 0
    assert ledger.spent == 0


def test_two_reservations_share_the_limit() -> None:
    ledger = BudgetLedger(limit=100)
    ledger.reserve(Quote("q1", 60), now=1.0)
    with pytest.raises(BudgetExceeded):
        ledger.reserve(Quote("q2", 41), now=2.0)


def test_actual_cost_above_quote_is_recorded_and_reported() -> None:
    ledger = BudgetLedger(limit=100)
    reservation = ledger.reserve(Quote("q1", 10), now=1.0)
    with pytest.raises(QuoteViolated):
        ledger.settle(reservation.reservation_id, 15)
    assert ledger.spent == 15


def test_release_returns_capacity() -> None:
    ledger = BudgetLedger(limit=100)
    reservation = ledger.reserve(Quote("q1", 40), now=1.0)
    ledger.release(reservation.reservation_id)
    assert ledger.remaining == 100
    assert ledger.spent == 0


def test_unknown_reservation_is_explicit() -> None:
    ledger = BudgetLedger(limit=100)
    with pytest.raises(UnknownReservation):
        ledger.settle("res-999", 1)
    with pytest.raises(UnknownReservation):
        ledger.release("res-999")


def test_negative_quote_is_rejected() -> None:
    with pytest.raises(ValueError):
        Quote("q1", -1)
    with pytest.raises(ValueError):
        Quote("", 1)
    with pytest.raises(ValueError):
        Quote("q1", 1, currency="")


def test_invalid_ledger_limits_are_rejected() -> None:
    with pytest.raises(ValueError):
        BudgetLedger(limit=-1)
    with pytest.raises(ValueError):
        BudgetLedger(limit=10, spent=-1)
    with pytest.raises(ValueError):
        BudgetLedger(limit=10, spent=11)


def test_settlements_are_kept() -> None:
    ledger = BudgetLedger(limit=100)
    first = ledger.reserve(Quote("q1", 10), now=1.0)
    second = ledger.reserve(Quote("q2", 20), now=2.0)
    ledger.settle(first.reservation_id, 9)
    ledger.settle(second.reservation_id, 19)
    assert len(ledger.settlements()) == 2
