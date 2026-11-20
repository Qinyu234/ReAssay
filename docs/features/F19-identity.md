# F19 Identity and authorization

| 依赖 | 相关 |
|---|---|
| F09、F01 | [`can-op-v.md`](../detail/can-op-v.md) §4、[`contract.md`](../contract.md) §1 |

## 能力 · Capability

The kernel issues `u64` identities uniformly; one identity per interface; the kernel root is fixed and
cannot be applied for; human accounts must be obtained by authorization; model identities are derived
by **strict self-indentation progression** — every escalation is a new `user_id`, and **the old id's
permissions drop to zero immediately**; the authorization write itself enters the chain carrying its
`user_id`.

Granting permissions is **not a new record kind** but **an ordinary reversible write that modifies a
protected file**: a grant has an inverse (revocation), is replayable, and is diffable; the permission
table is a projection of `fold(chain)`, and decisions can only come from it.

## 可证伪验收 · Falsifiable acceptance

- **Positive ①**: an id that was never issued → refused at admission and auditable.
- **Positive ②**: the same interface is not issued twice, and the same person cannot appear twice in one batch.
- **Negative ③**: an issuance request aimed at the kernel root is refused.
- **Positive ④**: at authorization time, **instructions already issued are not retro-acted** (they are interpreted under the authorization in force when issued and complete as usual), while **instructions not yet issued stop** and wait until the authorization write lands on the chain.
- **Positive ⑤**: after escalation, any execution by the old id is refused, but history remains replayable under the old rights.
- **Positive ⑥**: undo that authorization write → the permission table returns field by field to its pre-authorization state.

## Open

Whether the `u64` issuance sequence itself also lands on the chain, and the silent scope (stop all
writes globally vs. stop only that user), are undecided; F19 neither lifts the A/B freeze nor changes
the current path×op gate of `acl`.


需求：[R19](../requirements/features.md)
