# F07 Restorable / incomparable

| 依赖 | 相关 |
|---|---|
| F06 | [`0047`](../adr/0047-equivalence-and-observation.md) |

## 能力 · Capability

Given two chains, output either "restorable" or "incomparable + missing list"; do not fill in the
gaps for the other side and do not give approximate conclusions.

## 可证伪验收 · Falsifiable acceptance

- **Positive**: a complete projection → judged restorable.
- **Negative**: any required field missing → judged incomparable and the missing items are listed.
- **Negative**: must not produce "roughly the same".


需求：[R07](../requirements/features.md)
