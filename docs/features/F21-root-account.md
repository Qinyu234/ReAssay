# F21 Account registration

| 依赖 | 相关 |
|---|---|
| F19 | [`contract.md`](../contract.md) §1 |

## 能力 · Capability

On first use, register one account: the kernel issues the number (the first = `1`), writes every
action into `acl/1`, and records the `user/1` decision into the chain (`id`, name, whether root).
After that there is a **real identity** to use: every execution carries it, instead of the
transitional `kernel` (`0`).

Registration happens only once: registering again when the ledger already holds `user/1` is refused —
the root identity cannot be rebuilt, otherwise "who owns this repository" would become a rewritable
fact.

## 可证伪验收 · Falsifiable acceptance

- **Positive ①**: register in an empty workspace → the chain gains a `decision user/1`, `acl/1` holds four actions, and `accounts()` reads back id=1.
- **Negative ②**: register again in the same workspace → refused, and no second `user/1` is written.
- **Negative ③**: a non-kernel identity tries to register → refused (issuing numbers is the kernel's action).
- **Positive ④**: after registration, write a file as identity `1` → passes; as unregistered `2` → refused.

需求：[R21](../requirements/features.md)
