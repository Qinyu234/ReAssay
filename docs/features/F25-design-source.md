# F25 Design-phase source decision

| 依赖 | 相关 |
|---|---|
| F24 | [`decision-plan-build-reuse.md`](../detail/decision-plan-build-reuse.md) |

## 能力 · Capability

At design time every requirement must answer once: **BUILD** (write it yourself), **REFER** (follow
it, but do not depend on it directly), **REUSE** (take it and use it directly). The decision, together
with its reason, is written as a `source/1` record; any value other than `BUILD` / `REFER` / `REUSE`
is refused.

Until the decisions are complete, the design is not complete: `design_gate` is red when any
requirement lacks a decision, and it lists which ones are missing. REFER is a legal design-phase
answer — it expresses "I write to this shape" — and it must converge before landing (see F26).

## 可证伪验收 · Falsifiable acceptance

- **Positive ①**: three requirements are decided BUILD / REFER / REUSE respectively → `design_gate` passes and all three records are on the chain.
- **Negative ②**: one is missing → refused, reporting the ID that lacks a decision.
- **Negative ③**: write a non-existent source value (such as `BUY`) → refused.
- **Positive ④**: change a decision (BUILD → REUSE) → the old decision remains replayable, and the new one is a later record.

需求：[R25](../requirements/features.md)
