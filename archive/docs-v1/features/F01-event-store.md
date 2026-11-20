# F01 Record chain

| 依赖 | 相关 |
|---|---|
| — | [`contract.md`](../contract.md) |

## 能力 · Capability

An append-only record chain: every state change first lands an immutable record; all of it can be
recomputed from the start; tampering afterwards is detectable.

## 可证伪验收 · Falsifiable acceptance

- **Positive**: protected content recomputed from the start == the original protected content (byte for byte).
- **Negative**: change any single byte in the chain → verification fails.

## Boundary

The shape of the chain and what the hash covers live only in [`contract.md`](../contract.md); this
page states observable behaviour only.


需求：[R01](../requirements/features.md)
