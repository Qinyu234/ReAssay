# F27 Preset execution and clean acceptance

| 依赖 | 相关 |
|---|---|
| F22、F26、F10 | [`views.md`](../views.md) §2 |

## 能力 · Capability

A preset in Brief is a flowchart: **design → execute → accept**. Each of the three stages has its own
criterion:

1. Design gate (F25 / F26): execution is not allowed until the decisions are complete;
2. Execution arm: runs scripts and produces a series of instructions and records (its own process log stays on the chain but is not handed to the acceptance arm);
3. Acceptance arm: **it receives only two things — the acceptance criteria and the chain**. It cannot see the execution arm's reasoning, scripts, or intermediate output.

The acceptance verdict is written as a `verify/1` record: pass / fail per criterion, plus the chain
state before and after execution. "Clean" is not an adjective but a type: the struct handed to the
acceptance arm has no log field, so it cannot obtain one.

## 可证伪验收 · Falsifiable acceptance

- **Positive ①**: gate passes → execute → `verify/1` enters the chain, `verified=true`, and the payload does **not** contain the script source.
- **Negative ②**: a requirement has no decision → the execution arm does not start and no instruction is added to the chain.
- **Negative ③**: a denial occurs during execution → acceptance judges fail, and `verify/1` records the failed items.
- **Positive ④**: run the same preset again → a new `verify/1`, while the old one remains (verdicts accumulate and compare).

需求：[R27](../requirements/features.md)
