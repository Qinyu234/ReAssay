# F05 Pure derived views

| 依赖 | 相关 |
|---|---|
| F01 | [`0045`](../adr/0045-projection-first.md) |

## 能力 · Capability

A view = a result folded out of the record chain; it can be discarded, rebuilt, and carries no state
of its own.

## 可证伪验收 · Falsifiable acceptance

- **Positive**: delete every view cache → recompute → identical field by field to before the deletion.
- **Negative**: any implementation where "the view can only be read if it stored state itself" fails.


需求：[R05](../requirements/features.md)
