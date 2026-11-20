# F02 Reversible paired records

| 依赖 | 相关 |
|---|---|
| F01 | [`open-questions.md`](../detail/open-questions.md) B1 |

## 能力 · Capability

Every record that changes protected content carries its own inverse; undo = append one compensating
record, and history is neither truncated nor deleted.

## 可证伪验收 · Falsifiable acceptance

- **Positive**: undo every record one at a time → protected content returns byte for byte to the starting point.
- **Positive**: the chain only grows — the undo is itself an append.

## Boundary

Binding the pre-image to the starting seal is B1 ([`features-build-reuse.md`](../detail/features-build-reuse.md) §2.3);
its current status is tracked in [`features-modules.md`](../detail/features-modules.md) §5.2.


需求：[R02](../requirements/features.md)
