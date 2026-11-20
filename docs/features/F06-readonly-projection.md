# F06 Read-only projection

| 依赖 | 相关 |
|---|---|
| F05 | [`0045`](../adr/0045-projection-first.md)、[`0048`](../adr/0048-command-level-replay.md) |

## 能力 · Capability

Emit the minimal field set that suffices to decide "can the next step be taken" — the starting seal,
addressable protected content, verbs and their inverses, the denial list; human reading and machine
reading share one source.

## 可证伪验收 · Falsifiable acceptance

- **Positive (cold-start resumption)**: run for a while → kill the process → keep only the chain → a new process continues from the projection alone → the final protected content is byte-for-byte identical to running one process to the end.

## Boundary

A projection is an observation, not a comparator ([`0045`](../adr/0045-projection-first.md) §1).


需求：[R06](../requirements/features.md)
