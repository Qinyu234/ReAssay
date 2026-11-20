# F09 Whether an operation is allowed

| 依赖 | 相关 |
|---|---|
| F06 | [`0045`](../adr/0045-projection-first.md)、[`contract.md`](../contract.md) §1 |

## 能力 · Capability

Decide first by the **path × operation** preset table (read / write / execute / checkpoint / history
protection); `root` = every permission. The target shape is a pure function of the current view,
`can(op,V)`, replayable and diffable.

## 可证伪验收 · Falsifiable acceptance

- **Positive**: the same path × operation decides the same way every time.
- **Positive**: `root` allows everything.
- **Negative**: a non-root lacking the right → refused with an explanation.

## Open

Hooking up the complete `can(op,V)` is still deferred; the table is in `src/acl.rs`, and deciding
from `V` is the target shape ([`can-op-v.md`](../detail/can-op-v.md)).


需求：[R09](../requirements/features.md)
