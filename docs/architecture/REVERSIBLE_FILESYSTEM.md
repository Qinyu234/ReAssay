# Pre-Registered Reversible `filesystem` Atomic Operations

[Back to Platform Architecture](../ARCHITECTURE.md) | [Stable Contracts](../CONTRACTS.md)

Workspace mutations do not rely on Git or ad-hoc shell snapshots. Instead, all mutations execute through a closed vocabulary of 17 pre-registered primitives (15 `fs.*` atomic `filesystem` operations and 2 `ext.*` external effect markers):

- Whole-file and byte-range writes: `fs.redirect`, `fs.redirect_append`, `fs.splice`, `fs.splice_restore`
- Line-oriented edits: `fs.sed_subst`, `fs.sed_insert`, `fs.sed_delete`, `fs.sed_restore`
- Path and tree mutations: `fs.rm`, `fs.rm_undo`, `fs.unlink`, `fs.cp`, `fs.mv`, `fs.mkdir`, `fs.rmdir`
- External effect boundary markers: `ext.effect`, `ext.effect_undo`

Every mutating instruction constructs an algebraic inverse pair `Pair{Do, Undo}` (stored as `Forward` and `Inverse` operations) before committing. Each committed record is appended to a hash-linked chain (`PrevHash` -> `Hash`) independent of Git. Undoing an operation or command group executes the recorded `Undo` instructions in reverse order and appends the undo record itself to the hash chain, preserving a complete, tamper-evident audit history. Read operations change nothing and never write to the mutation chain.

The [Code Mode compiler](CODE_MODE.md) lowers composite surface expressions into these primitives, while the [append-only Session](SESSION.md) remains decoupled from the workspace mutation chain.
