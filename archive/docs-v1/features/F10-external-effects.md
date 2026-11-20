# F10 Re-expressing external effects

| 依赖 | 相关 |
|---|---|
| F01、F08 | [`06-tools.md`](../detail/06-tools.md)、[`0032`](../adr/0032-reuse-boundaries-yolofs-wal-snapshot-sandbox.md) |

## 能力 · Capability

A real tool runs in a shadow and the difference is merged as restricted primitives; declared derived
surfaces record observations only and do not enter protected content.

## 可证伪验收 · Falsifiable acceptance

- **Positive**: every protected-content change left by the tool run is undoable.
- **Negative**: derived surfaces (build outputs and the like) do not appear in the protected-content difference.

## Boundary

Derived-surface declarations live only in the tool's adapter; caches and dependency trees belong to
the toolchain, not to world content ([`06-tools.md`](../detail/06-tools.md)).


需求：[R10](../requirements/features.md)
