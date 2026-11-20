# F03 Negative space in the chain

| 依赖 | 相关 |
|---|---|
| F01 | [`0025`](../adr/0025-append-only-log-epov.md) |

## 能力 · Capability

A refused operation also leaves a record; nothing is silently dropped.

## 可证伪验收 · Falsifiable acceptance

- **Positive**: after a refusal the chain grows by 1 and protected content is unchanged.
- **Positive**: replay reproduces the same refusal.

## Boundary

Only a refusal at the gate enters the denial stream; a process that ran but exited non-zero on its
own does not count ([`06-tools.md`](../detail/06-tools.md)).


需求：[R03](../requirements/features.md)
