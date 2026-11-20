# F12 Mid-point fork + record-level replay

| 依赖 | 相关 |
|---|---|
| F06、F11 | [`0048`](../adr/0048-command-level-replay.md)、[`0025`](../adr/0025-append-only-log-epov.md) |

## 能力 · Capability

Fork from the end of the common prefix; forward / inverse records take the other arm, **without
re-executing the program**.

## 可证伪验收 · Falsifiable acceptance

- **Positive**: the common prefix is byte-for-byte identical.
- **Negative**: after the fork only record fragments are replayed; no external re-execution is triggered.

## Boundary

The `S5 → S10` hard dependency is owned by [`features-modules.md`](../detail/features-modules.md) §4.


需求：[R12](../requirements/features.md)
