# F08 Syntax-level admission

| 依赖 | 相关 |
|---|---|
| F01 | [`0025`](../adr/0025-append-only-log-epov.md)、[`0049`](../adr/0049-grammar-and-proof.md) |

## 能力 · Capability

Illegal shapes are **inexpressible** (a compile / grammar failure means going back to rewrite); there
is exactly one legal criterion — whether the whole effect of the operation on protected content can
be written as registered primitives.

## 可证伪验收 · Falsifiable acceptance

- **Positive**: every effect of a legal command is attributable to a registered primitive.
- **Negative**: an inexpressible command **hard-fails at admission**, **produces no denial, and leaves no "half prefix counted as success"**.
- **Boundary**: a runtime capability refusal still belongs to F03 and is not merged into this item.

## Open

Pre-substitution still happens at execution time, but admission itself is now a hard failure: an
inexpressible script runs nothing and writes no denial (the B8 verdict in
[`features-build-reuse.md`](../detail/features-build-reuse.md) §2.5; the 2026-11-15 inventory row in
[`features-modules.md`](../detail/features-modules.md) §5.1 predates that delivery).


需求：[R08](../requirements/features.md)
