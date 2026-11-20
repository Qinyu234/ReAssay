# F26 Landing-phase source decision

| 依赖 | 相关 |
|---|---|
| F25 | [`02-priority.md`](../02-priority.md) |

## 能力 · Capability

At the landing stage only two answers remain: **BUILD** or **REUSE**. A design-phase `REFER` must
converge here — it either lands as "write it myself to that shape" (BUILD) or as "depend on it
directly" (REUSE); a third path has no executor.

`landing_gate` checks once before execution: if any requirement is still REFER or lacks a decision,
the execution arm does not start. The decision is likewise written as a `source/1` record, with a
`phase` field distinguishing design phase from landing phase.

## 可证伪验收 · Falsifiable acceptance

- **Positive ①**: design phase BUILD / REFER / REUSE → landing phase BUILD / BUILD / REUSE → the gate passes.
- **Negative ②**: REFER written at landing phase → refused, reporting "REFER must converge before landing".
- **Negative ③**: one missing at landing phase → refused, reporting the ID.
- **Positive ④**: a landing-phase decision that differs from the design phase (REFER→REUSE) → passes, and the chain shows this convergence.

需求：[R26](../requirements/features.md)
