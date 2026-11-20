# F13 (path, bytes) first difference + strict verification

| 依赖 | 相关 |
|---|---|
| F01 | [`0047`](../adr/0047-equivalence-and-observation.md) |

## 能力 · Capability

The comparison domain is the first difference of (path, bytes); zero scores, zero win/lose, zero
automatic actions.

## 可证伪验收 · Falsifiable acceptance

- **Positive**: the two arms are identical → no difference.
- **Positive**: one byte differs → the first differing path is reported, along with a strict equal / not-equal verification verdict.


需求：[R13](../requirements/features.md)
