# F17 Assay

| 依赖 | 相关 |
|---|---|
| F06、F07 | [`views.md`](../views.md)、[`0046`](../adr/0046-three-views.md) |

## 能力 · Capability

A read-only evidence stream; comparable / incomparable; writes no protected content.

## 可证伪验收 · Falsifiable acceptance

- **Positive**: compare the projections of both sides on the same machine.
- **Negative**: a missing field → `Incomparable` plus a missing list.
- **Negative**: zero scores, zero picking a winner.


需求：[R17](../requirements/features.md)
