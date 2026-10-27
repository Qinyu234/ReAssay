"""预算与报价。**花得起，但不能花得不知道。**

X-12 要求：每次调用**提交前**能核算成本（无报价不提交），预算可追踪，
耗尽时拒绝并留记录。这里落三件事：

- `Quote`：供应商/执行方给出的**上限**。没有报价，`reserve` 直接拒绝；
- `BudgetLedger.reserve`：先占用，后执行；占用不到就不执行；
- `BudgetLedger.settle`：按实际结算，退回差额；实际超过报价是**报价违约**，
  照样记账，但显式失败。

金额用整数微单位，不用 float——浮点累加会让"刚好用完"变成"还差一点"。
这一层不调用供应商；报价从哪来是上游的事。
"""

from __future__ import annotations

from dataclasses import dataclass

__all__ = [
    "Quote",
    "Reservation",
    "BudgetLedger",
    "BudgetError",
    "UnpricedCall",
    "BudgetExceeded",
    "QuoteViolated",
    "UnknownReservation",
]


class BudgetError(Exception):
    """预算层错误基类。"""


class UnpricedCall(BudgetError):
    """没有报价就提交。**拒绝，不是按 0 计。**"""


class BudgetExceeded(BudgetError):
    """预算不够。**提交前失败，动作没有发生。**"""


class QuoteViolated(BudgetError):
    """实际成本超过报价。**这是报价方违约，必须显式记录。**"""


class UnknownReservation(BudgetError):
    """没有这张预留单，或已结算。"""


@dataclass(frozen=True, slots=True)
class Quote:
    """一次调用的成本上限。**没有这个对象就不能提交。**"""

    quote_id: str
    amount: int
    currency: str = "micro"

    def __post_init__(self) -> None:
        if not self.quote_id:
            raise ValueError("quote_id 不能为空。")
        if self.amount < 0:
            raise ValueError("报价不能为负。")
        if not self.currency:
            raise ValueError("币种/单位不能为空。")


@dataclass(frozen=True, slots=True)
class Reservation:
    """已占用的预算。结算前一直占着。"""

    reservation_id: str
    quote: Quote
    amount: int
    reserved_at: float


@dataclass(frozen=True, slots=True)
class _Settlement:
    reservation_id: str
    actual: int


class BudgetLedger:
    """一个共享预算。**先预留，再执行，最后结算。**"""

    def __init__(self, *, limit: int, spent: int = 0) -> None:
        if limit < 0:
            raise ValueError("预算上限不能为负。")
        if spent < 0 or spent > limit:
            raise ValueError("已花费必须在 [0, limit] 内。")
        self._limit = limit
        self._spent = spent
        self._reservations: dict[str, Reservation] = {}
        self._settled: dict[str, _Settlement] = {}
        self._seq = 0

    @property
    def limit(self) -> int:
        return self._limit

    @property
    def spent(self) -> int:
        return self._spent

    @property
    def reserved(self) -> int:
        return sum(item.amount for item in self._reservations.values())

    @property
    def remaining(self) -> int:
        return self._limit - self._spent - self.reserved

    def reserve(self, quote: Quote | None, *, now: float) -> Reservation:
        """占用报价上限。**没有报价、或余额不够，都在提交前失败。**"""
        if quote is None:
            raise UnpricedCall(
                "这次调用没有报价；按 X-12 不提交。拒绝的原因要能说清。"
            )
        if quote.amount > self.remaining:
            raise BudgetExceeded(
                f"预算不足：报价 {quote.amount}，可用 {self.remaining}。"
                "拒绝发生在提交前，动作没有发生。"
            )
        self._seq += 1
        reservation = Reservation(
            reservation_id=f"res-{self._seq}",
            quote=quote,
            amount=quote.amount,
            reserved_at=now,
        )
        self._reservations[reservation.reservation_id] = reservation
        return reservation

    def settle(self, reservation_id: str, actual: int) -> int:
        """按实际成本结算。**超过报价照样扣，但抛 `QuoteViolated`。**"""
        reservation = self._reservations.pop(reservation_id, None)
        if reservation is None:
            raise UnknownReservation(
                f"没有待结算的预留单 {reservation_id!r}。"
            )
        if actual < 0:
            raise ValueError("实际成本不能为负。")
        self._spent += actual
        self._settled[reservation_id] = _Settlement(
            reservation_id=reservation_id, actual=actual
        )
        if actual > reservation.quote.amount:
            raise QuoteViolated(
                f"预留单 {reservation_id} 报价 {reservation.quote.amount}，"
                f"实际 {actual}；报价违约，已按实际记账。"
            )
        return actual

    def release(self, reservation_id: str) -> None:
        """放弃预留（动作没有发生）。**不计成本。**"""
        if reservation_id not in self._reservations:
            raise UnknownReservation(
                f"没有待释放的预留单 {reservation_id!r}。"
            )
        del self._reservations[reservation_id]

    def settlements(self) -> tuple[_Settlement, ...]:
        return tuple(self._settled[key] for key in sorted(self._settled))
