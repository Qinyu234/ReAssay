# F15 task registration

| 依赖 | 相关 |
|---|---|
| F01、F10 | [`open-questions.md`](../detail/open-questions.md) group G |

## 能力 · Capability

Land a task and **its declared full-chain checkpoint set** as an object on the chain, referable and
usable as the unit of A/B comparison; at registration time, verify on the spot that "the declared
checkpoints exist exactly as declared".

## 可证伪验收 · Falsifiable acceptance

- **Positive ①**: every declared checkpoint exists point by point on the chain; a single missing one fails the registration and lists the missing items.
- **Positive ②**: the chain is append-only, `prev_hash` / `hash` are contiguous, with no truncation or tampering (reusing the F01 check).
- **Positive ③**: **every script** the task involves is inside the `(path, bytes)` protected content / unified record protocol coverage; any script outside protection fails with its path listed.
- **Negative**: delete a declared checkpoint / cut a segment out of the chain / move a script out of the protected domain — each of the three cases must be refused, and no "roughly the same" conclusion may be given.

## Boundary

"Can be A/B" only means the task as a **shape of comparison unit**, not that A/B is unfrozen. The
carrier and format of checkpoint declarations, the granularity, and the enumeration rule for "all
scripts" are all still undecided (G1–G5); this item does not fix the wire shape.


需求：[R15](../requirements/features.md)
