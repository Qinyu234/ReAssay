# `execution_history`

- **Owns**: The generalized `Tape` substrate automatically hooked into all registered instructions and guard zones—**sole owner of ALL traceability, snapshot reconstruction (`eh.reconstruct`), rollback (`eh.rollback_to`), independent copy branching (`eh.fork`), time/snapshot diffing (`eh.diff`), history search (`eh.query`), and replay (`eh.replay`)** across the entire system (including `context` projections).
- **Does Not Own**: Model inference projection ([`context.md`](context.md)), raw OS filesystem operators ([`filesystem.md`](filesystem.md)), or UI layout craft ([`trace.md`](trace.md)).

---

## 1. Vocabulary & Core Boundaries

| Term | Definition & Boundary |
|---|---|
| **`Snapshot` (`snap_id`)** | Immutable content-addressed Merkle root (`file_trees` + on-disk `file_blobs`) capturing the exact state of a workspace branch at an HLC instant. |
| **`tx_log` (`tx_seq`)** | Strictly append-only ledger recording each committed batch: `(base_snap_id -> new_snap_id)`, typed `ReadSet`/`WriteSet`, compiled forward ops, 3-primitive CAS compensations, `is_reversible` flag, and canonical 2-tuple HLC. |
| **3-Primitive CAS Compensation** | All file/directory undo reduces to three $O(1)$ CAS pointer operations: `comp.rebind_path` (file blob or directory subtree hash), `comp.set_dir`, and `comp.set_branch_head`. Metadata undo across `workspace`/`context`/`workflow`/`experiment` uses `domain_compensations`. |
| **Forward Compensating Rollback** | Rolling back never mutates or truncates `tx_log`; it appends a new forward transaction whose post-state restores the target snapshot/prefix. |

---

## 2. Core Primitives & Interfaces (`eh.*`)

- `eh.commit_batch(branch_id, base_snap_id, records[], hlc) -> (tx_seq, new_snap_id)` *(internal auto-hook)*
- `eh.record_irreversible(branch_id, base_snap_id, invocation_ids[], descriptor, hlc) -> tx_seq` *(internal auto-hook; `new_snap_id = base_snap_id`, `is_reversible = 0`)*
- `eh.reconstruct(snap_id, path?) -> { snap_id, tree?, file? }` — resolves Merkle tree or file content at `snap_id`; fails closed (`ErrUnknownSnapshot`) if missing.
- `eh.rollback_to(object: {kind: "workspace"|"conversation"|"both", ref}, target: {tx_seq? | hlc?}) -> { new_snap_id, crossed_irreversible[] }` — rewinds workspace files, session conversation (prefix-fork + archive + `eh.diff` summary note on conversation-only rewind), or both via forward compensating commit.
- `eh.fork(snap_id, target_mount_path) -> { branch_id, copy_mount_id, new_snap_id }` — creates an isolated Run-Plane copy branch (`workspace_copy_mounts`) mounted at `target_mount_path`.
- `eh.diff(object: {kind: "path"|"snapshot"|"workspace", ref}, a: SnapRef, b: SnapRef) -> { changed_paths[] }` — $O(\text{changed paths})$ unified diff between any two snapshots or HLC instants.
- `eh.query(wp_id, branch_id?, time_range?, scope?, filter?, cursor?, limit?) -> Page<TxLogRow>` — keyset-paginated history search ordered by `(hlc_wall_ms, hlc_counter, tx_seq)`.
- `eh.replay(scope, t_a, t_b, mode: "state_scrub" | "reexec")` — deterministic snapshot playback (`state_scrub`) or isolated fork re-execution (`reexec`).

---

## 3. Hard Invariants

1. **Failed Operations Leave Zero History Clutter**: Operators compute outputs first; failed or rejected invocations are logged in `source_invocations` for audit but never create `snapshots` or `tx_log` mutations.
2. **CAS/SQLite-First Commit Order**: Candidate CAS blobs are written and `fsync`ed to disk, and `tx_log` + `snapshots` are committed in SQLite Phase 2, **before** any change is atomically materialized onto a `live` OS host directory.
3. **Honest Irreversibility**: External world side effects (`git push`, mutating external apps, physical purge) record `is_reversible = 0`. Crossing an `is_reversible = 0` marker during `eh.rollback_to` surfaces `crossed_irreversible[]` and requires explicit human confirmation—never fabricating fake external undo. Billed `context.send` turns are audited in `context_events` without blocking local code rollback.
4. **Cross-Cutting Non-Widen Rule**: Rewinding operational state never rewinds `authority` grants, never clears `tainted_private`, and never deletes `trace_span_*` records.

---

## 4. Delegated Engineering Specifications

- Physical CAS/Merkle/history DDL (`file_blobs`, `file_trees`, `snapshots`, `branches`, `tx_log`, `domain_compensations`) & Git tree-entry sorting: [`engineering/schema_and_contracts.md`](engineering/schema_and_contracts.md)
- `eh.*`, `branch.*`, and `snapshot.get` RPC wire contracts: [`engineering/api_contract.md`](engineering/api_contract.md)
- `go-git` `EncodedObjectStorer` wrapper & `go-udiff` hunk math: [`engineering/backend.md`](engineering/backend.md)
- Shared bottom time scrubber & Global Time Tree (`/tree`) interaction rules: [`engineering/frontend.md`](engineering/frontend.md)
