# F18 Brief

| 依赖 | 相关 |
|---|---|
| F06 | [`views.md`](../views.md)、[`0046`](../adr/0046-three-views.md) |

## 能力 · Capability

A central n8n **dot-grid** canvas plus peripheral parameter tuning / operations. **Build state** =
modules / architecture / "bottled" design; **run state** = see where things are blocked. The graph =
fold, and it writes no local UI map file.

## 可证伪验收 · Falsifiable acceptance

- **Positive**: build / run can be switched.
- **Positive**: run state can mark the blocked nodes.
- **Negative**: tuning writes no chain; an operation that writes the chain needs a separate explicit decision.

## Boundary

The authoritative shape of a plan = a **port graph** (trigger / end-condition edges), not a linear
ordinal list.


需求：[R18](../requirements/features.md)
