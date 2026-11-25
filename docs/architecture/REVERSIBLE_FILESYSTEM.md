# Pre-Registered Reversible `filesystem` Atomic Operations

[Back to Platform Architecture](../ARCHITECTURE.md) |
[Stable Contracts](../CONTRACTS.md)

Workspace mutations do not rely on Git or ad-hoc shell snapshots. They execute
through a closed vocabulary of 17 pre-registered primitives: 15 `fs.*` operations
and 2 `ext.*` external effect markers.

- Whole-file and byte-range writes: `fs.redirect`, `fs.redirect_append`,
  `fs.splice`, `fs.splice_restore`.
- Line-oriented edits: `fs.sed_subst`, `fs.sed_insert`, `fs.sed_delete`,
  `fs.sed_restore`.
- Path and tree mutations: `fs.rm`, `fs.rm_undo`, `fs.unlink`, `fs.cp`, `fs.mv`,
  `fs.mkdir`, `fs.rmdir`.
- External effect boundary markers: `ext.effect`, `ext.effect_undo`.

Every mutating instruction constructs an algebraic inverse pair `Pair{Do, Undo}`
before committing. Each committed record is appended to a hash-linked chain
independent of Git. Undo executes recorded inverse instructions in reverse order
and appends an undo record, preserving a tamper-evident history. Read operations
never write to the mutation chain.

The current substrate implements undo, not a separate redo API. The internal
package is named `world`; the public platform concept is the reversible
`filesystem` substrate.

The [Code Mode compiler](CODE_MODE.md) lowers composite expressions into these
primitives, while the [append-only Session](SESSION.md) remains decoupled from the
mutation chain.
