# `concurrency`

- **Owns**: Central 2-tuple Hybrid Logical Clock (`HLC`) ordering, two-layer locking & fenced auto-expiring TTL leases, typed two-phase Optimistic Concurrency Control (`ReadSet ∪ WriteSet`), Scoped Branch Halt semantics, single-writer `context` leases + send reservations, and single-writer embedded SQLite (WAL) posture.
- **Does Not Own**: Snapshot blob storage ([`execution_history.md`](execution_history.md)), permission grants ([`authority.md`](authority.md)), or OS sandbox policy ([`workspace.md`](workspace.md)).

---

## 1. Vocabulary & Core Boundaries

| Term | Definition & Boundary |
|---|---|
| **Central 2-Tuple HLC** | `(hlc_wall_ms, hlc_counter)` assigning a strictly monotonic, unique total order to every committed event across the system, independent of task dependency order or OS clock jumps. |
| **Fenced TTL Lease** | Time-bounded auto-expiring write lease paired with a monotonic `lease_epoch` fencing token verified inside the database transaction. Permanent unbounded cross-agent blocking locks are forbidden. |
| **Typed `ReadSet` Predicates** | Turn-scoped read claims resolved to canonical OS paths (`host_path`): `ContentRead(os_path)`, `DirListing(os_dir)` (conflicts only on direct child create/delete/rename, never content-only sibling edits), and `GlobMatch(pattern, os_base_dir)`. |
| **Scoped Branch Halt** | Branch-local conflict recovery: records a version watermark halting new commits on the conflicting branch and cascading abort to sibling in-flight turns on that branch, while leaving the live OS tree and all other branches untouched. |

---

## 2. Core Protocol: Two-Phase Validation & Contention Modes

### Two-Phase Short Transaction Protocol (`Reversible-first`, Default)
1. **Phase 1 (Read Probe)**: Read against `base_snap_id`, record typed predicates in `staged_reads` (including negative absence reads), and release the database lock immediately.
2. **Compute Window**: Execute LLM turns or `Boxfile` runs with **zero open database write locks** under a `Watchdog` timeout, writing candidate file outputs into CAS storage rather than the `live` OS tree.
3. **Phase 2 (Atomic Batch Commit $\to$ Host Materialization)**: Inside an immediate write transaction, assert `lease_epoch` and `(ReadSet ∪ WriteSet) ∩ WritesSince(branch_id / overlapping OS root, base_snap_id) = ∅`.
   - **Disjoint**: Commit `snapshots` + `tx_log` batch, then atomically materialize to the `live` OS tree and advance `last_synced_snap_id`.
   - **Intersecting**: Trigger **Scoped Branch Halt** (`Stopped` state + `conflict.scoped_halt` span; live OS tree untouched).
4. **Irreversible External Boundary**: Branch-externalizing irreversible ops (`git push`, mutating apps, purge—excluding `context.send`, which serializes via send reservations) perform a bounded timeout wait for active mutating turns on the same branch/root followed by atomic post-wait revalidation.

*(Optional `History-adjusting` mode is deferred out of Phase 1 and modeled as a forward Jujutsu-style op-log projection over immutable `tx_log`.)*

---

## 3. Hard Invariants

1. **Zero Locks Across Long I/O**: Database write locks and in-process mutexes are never held across network LLM calls (`context.send`) or `Boxfile` subprocess runs.
2. **Fail-Closed Staged Reads**: Any mutating turn whose `staged_reads` row is missing or expired fails closed (`ErrStagedReadMissing`).
3. **Confirmed Process Death Before Slot Reuse**: A leased `Boxfile` staging slot is never re-allocated until the OS confirms total termination of the prior process group.
4. **Cascading Cancellation**: Cancelling or halting a session cascades down its `parent_session_id` process tree, revoking turn tokens, terminating active `Boxfile` jobs, and releasing leases atomically.

---

## 4. Delegated Engineering Specifications

- Physical concurrency tables (`staged_reads`, `context_send_reservations`, `tx_log` unique indexes) & SQLite WAL pragmas: [`engineering/schema_and_contracts.md`](engineering/schema_and_contracts.md)
- HLC algorithm (~200 LoC), PostgreSQL SSI rw-antidependency conflict matrix, and process-death confirmation: [`engineering/backend.md`](engineering/backend.md)
- Formal TLA+ verification records (`spec/OccCommit.tla`, `spec/SendReservations.tla`): [`engineering/verification.md`](engineering/verification.md)
