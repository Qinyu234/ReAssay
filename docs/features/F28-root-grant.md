# F28 Root account edits the permission table

| 依赖 | 相关 |
|---|---|
| F21、F19 | [`views.md`](../views.md) §3 |

## 能力 · Capability

The permission table is the protected content `acl/<id>` (F19), and registering root writes all four
items at once. F28 lets root **change it afterwards**, and leaves a trace of that change:

1. **Write the table**: `acl/<id>` is written to the actions the caller asks for — an ordinary protected write, with an inverse, revocable, replayable. So "revoking a right" is not a new mechanism, just writing the table as a shorter sequence.
2. **Leave a trace**: the same call also records a `grant/1` decision (who asked, what was written). `grant/1` is an audit, not a second copy of state: decisions and display read only `acl/<id>`.
3. **Only root may ask**: the caller must be a registered root account; the table write itself is still performed by the kernel (`acl/` is a reserved path and cannot be applied for). The chain therefore distinguishes "who asked" from "who wrote".

Once changed, the permissions are immediately real: remove `exec` and execute again, and
`engine.authorize(Exec)` refuses on the spot.

## 可证伪验收 · Falsifiable acceptance

- **Positive ①**: `acl/1` with four items → written to `write` only → `rights(1)` reads back one item, and the chain has a `grant/1` carrying
  `1\twrite\t1`.
- **Positive ②**: undo that `acl/1` write → back to four items, and the replay self-check still passes.
- **Negative ③**: the engine is not the kernel → the table write is refused (`PermissionDenied`), and the table is unchanged.
- **Negative ④**: an unregistered caller, an unregistered target, `id 0` → three kinds of refusal, and no extra record on the chain.
- **Negative ⑤**: after removing `exec`, `authorize(Exec)` fails while `authorize(Write)` still passes.

需求：[R28](../requirements/features.md)
