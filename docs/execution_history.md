# `execution_history`

- **Owns**: Renamed & generalized `Tape` substrate automatically hooked into all registered instructions & guard zones—**sole owner of ALL traceability, historical reconstruction, rollback (`eh.rollback_to`), independent copy (`eh.fork`), time-based diff (`eh.diff`), history search (`eh.query`), and replay (`eh.replay`) across the system** (including `context`, which is fundamentally a projection).
- **Links**: [`filesystem.md`](filesystem.md) · [`context.md`](context.md) · [`concurrency.md`](concurrency.md) · [`trace.md`](trace.md) · [`schema_and_contracts.md`](schema_and_contracts.md).

---

## 1. Core Mechanism & Design Tradeoffs

| Design Choice | Rule | Tradeoff / Open |
|---|---|---|
| **Auto-Hook + CAS/SQLite-First Post-Execution Batching** | Hooks automatically into every registered operator & guard zone. Operators compute outputs first (failed ops have **no effect**), write & `fsync` new CAS blobs, commit one batched `tx_log` row (`invocation_ids_json`) in SQLite Phase 2, and **only after SQLite commits** atomically materialize onto any `live` OS root (advancing `last_synced_snap_id`). External host edits are isolated during active runs; **on startup/restart, ReAssay runs a lightweight snapshot comparison** against the OS directory tree to detect/reconcile drift. | Eliminates failed-op clutter, amortizes SQLite writes, avoids per-turn host polling, and ensures crashes or Phase-2 OCC aborts never corrupt the OS directory tree; exact batch flush threshold remains open. |
| **Minimal Compensability (Not 1-to-1 Inverse Twins)** | Reuses standard `Filesystem` ops (e.g., winner promotion = `fs_rm_r`/`fs_rmdir` + `fs_mv`, no `adopt_winner`; append-only simply disables destructive write tools). File/namespace undo reduces to **3 CAS primitives**: `comp.rebind_path` (supporting both file blobs and directory `{kind:"dir", tree_sha256}` subtrees), `comp.set_dir`, `comp.set_branch_head`. | Every content/subtree rollback is a 32B $O(1)$ byte-exact CAS pointer rebind; metadata changes across `workspace`/`context`/`workflow`/`experiment` store compact prior tuples in `domain_compensations` linked to `tx_seq`. |
| **On-Disk CAS + Merkle Trees** | Pre/post contents live in write-once on-disk `file_blobs` (`zstd` deferred as future optimization) indexed by Merkle `file_trees` (~2 KB/edit vs. ~1.1 MB flat manifest). Physical purge uses mark-and-sweep reachability across all remaining `file_trees`. | $O(1)$ random snapshot access without cross-workspace purge corruption; retention/GC policy remains open. |
| **Central 2-Tuple HLC vs. SQL Links** | One central `(hlc_wall_ms, hlc_counter)` orders actual commits; SQL links invocations, ASTs, snapshots, and `tx_log` without acting as a second clock. | Strict causal order across OS clock jumps; optional `History-adjusting` views stay isolated in `derived_views` (storing `base_snap_id`) and never mutate `tx_log`. |
| **Honest Irreversibility (Local vs. External)** | External irreversible side effects (`git push`, mutating apps, purge) record `is_reversible = 0` + `new_snap_id = base_snap_id` + `descriptor_json` via `eh.record_irreversible`. Billed `context.send` calls are audited append-only in `context_events`/`trace` and **do not brick local code rollback**. | Never fabricates fake undo for external side effects while keeping local code rollback usable across normal LLM turns. |

---

## 2. Minimal API Surface (`eh.*`)

| Operation | Signature | Role & Tradeoff |
|---|---|---|
| `eh.commit_batch` *(alias `eh.commit`)* | `(branch_id, base_snap_id, records[], hlc) -> (tx_seq, new_snap_id)` | Commits one batched `tx_log` row (`invocation_ids_json`) + Merkle `file_trees` + `snapshots` row, then materializes to `live` host root. |
| `eh.record_irreversible` | `(branch_id, base_snap_id, invocation_ids[], descriptor_json, hlc) -> tx_seq` | Records authorized external irreversible boundary (`new_snap_id = base_snap_id`, `compensation_ops = []`). |
| `eh.reconstruct` | `(target, target_tx_seq \| target_hlc) -> snap_id \| ErrMissingHistory` | Resolves/verifies Merkle snapshot & blobs; fails closed (`ErrMissingHistory`) if missing. |
| `eh.rollback_to` | `(object_ref, target_hlc \| target_tx_seq) -> (new_snap_id, crossed_irreversible[])` | Rewinds a target object to time `T` via forward compensating commit: **files/subtrees** rebind CAS pointers (recreating missing parent dirs and reporting any crossed external irreversible markers for confirmation); **`context` / `Session`** performs **prefix-fork + archive** (`inherited_taint = old_ctx.tainted_private`, never mutating append-only `context_events`) and appends a `system_summary` `eh.diff` note on *conversation-only* rewind so the model sees current disk reality. |
| `eh.fork` | `(snap_id, target_mount_path?) -> new_copy_id` | Pulls out an **independent copy branch by default**, recorded in Run-Plane **`workspace_copy_mounts`** (never mutating Admin `meta_workspace_roots`) and exposed in `Workspace` under `target_mount_path`. |
| `eh.diff` | `(object_or_branch, t_a \| snap_a, t_b \| snap_b) -> Diff` | Time/snapshot diff in $O(\text{changed paths})$ for Page 1 & `experiment` `model_patch` export. |
| `eh.query` | `(scope, time_range?, filter?, limit) -> []HistoryEntry` | Optimized pure read/search over history (pure read/search mode overlaps directly with [`trace`](trace.md)). |
| `eh.replay` | `(scope, t_a, t_b, mode)` | Two explicit modes: **`state_scrub`** (deterministic zero-reexec playback of recorded `tx_log` CAS snapshots in HLC order) and **`reexec`** (best-effort re-run of `source_invocations` / `Boxfile` into an isolated `eh.fork` copy with external watchers stopped, returning `eh.diff` against the original snapshot). |

---

## 3. Compensation Coverage & Decoupled Time-Travel

- **Six Operational Concepts**: `Filesystem`/`execution_history` (`comp.rebind_path`, `comp.set_dir`, `comp.set_branch_head`), `workspace` (`comp.restore_workspace_scope`), `context` (`comp.select_context_prefix`), `workflow` (`comp.restore_workflow_state`), `experiment` (`comp.supersede_record`). Cross-cutting (`authority`/`concurrency`/`trace`) **never rewind to widen state**.
- **Scoped Branch Halt**: On conflict or `Watchdog` timeout, halts only the conflicting branch, restores leased staging mirror to `base_snap_id` with monotonic `mtime` bump, revokes `principal_token`, and emits `conflict.scoped_halt`.
- **Per-Page Time-Travel**: Page 1 (`Workspace`: `eh.diff` / `eh.fork` / `eh.rollback_to` files only); Page 2 (`Session`: explicit choice between *conversation only* vs. *conversation + workspace*); Page 3 (`Workflow / Trace`: read-only span & diff inspection).
