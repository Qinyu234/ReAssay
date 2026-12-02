# `concurrency`

- **Owns**: Central 2-tuple HLC ordering, two-layer locking & optional auto-expiring TTL leases, typed two-phase SQLite validation, Reversible-first vs. History-adjusting causal modes, non-blocking probes, single-writer `context` leases, and single-writer SQLite (WAL) posture.
- **Links**: [`execution_history.md`](execution_history.md) · [`filesystem.md`](filesystem.md) · [`authority.md`](authority.md) · [`schema_and_contracts.md`](schema_and_contracts.md).

---

## 1. Core Rules, Locking Posture & Storage Tradeoffs

| Design Choice | Rule | Tradeoff / Open |
|---|---|---|
| **Central 2-Tuple HLC** | `(hlc_wall_ms, hlc_counter)` orders actual commits (`UNIQUE` on `tx_log`); SQL links sequences without acting as a second clock. | Separates actual committed order from task dependency order. |
| **In-Process Thread Locks** | Standard OS/runtime RW locks (`sync.RWMutex`, SQLite WAL latch) protect short in-process critical sections only—never held across `5s–120s` LLM calls or builds. | Reuses proven OS/runtime primitives with zero custom lock machinery. |
| **Multi-Agent Locks & Auto-Expiring TTL Leases** | Permanent unbounded cross-agent blocking locks remain forbidden. Structural isolation uses `authority` boundaries (disjoint physical `path_prefixes`, `RO` grants, per-`context` leases), while **short time-bounded auto-expiring locks (TTL leases) are acceptable** when short write exclusion helps—**always paired with a monotonic `lease_epoch` fencing token** checked inside SQLite `BEGIN IMMEDIATE` (and for OS `Boxfile` slots, a slot is never re-leased until the prior Job Object / `bwrap` process group is confirmed dead). | *Tradeoff / Open*: Fencing epochs + confirmed process death prevent zombie-writer corruption after GC pauses or OS sleep; open choice remains between heartbeat renewal vs. active writer-process liveness watch (+ TTL ceiling backstop). |
| **Single-Writer SQLite (WAL)** | Embedded SQLite (WAL + `busy_timeout`; `synchronous = NORMAL` default, `FULL` optional for power-loss durability) is the Phase 1–3 primary store (SQLite WAL = engine crash durability only, never `execution_history`). | *Tradeoff*: Occasional brief write serialization (`< 1 ms`, batched post-exec) is negligible vs. 5–60s LLM turns while saving 300–500 MB disk, 150–300 MB RAM, and daemon ops. PostgreSQL remains optional for Phase-4 multiuser scaling. |
| **Cancellation Safety** | Cancellation cascades down the `parent_session_id` tree, revokes `turn_tokens`, kills active `Boxfile` jobs, and releases leases immediately—leaving zero committed effect or a clean committed prefix. | Deferred distributed time barriers (`T_delivery_exp`/`T_commit_wait`) wait for Phase-4 remote workers ([`workflow.md`](workflow.md)). |

---

## 2. Two User-Selected Concurrency Modes

| Mode | Mechanism | Tradeoff & Hard Limit |
|---|---|---|
| **Reversible-first *(Default)*** | CAS/SQLite-first batched `forward`/`backward` commits (host materialized only after commit); two-phase typed `(ReadSet ∪ WriteSet) ∩ WritesSince = ∅` validation on canonical physical paths (Scoped Branch Halt on conflict); **bounded timeout wait before branch-externalizing irreversible ops** (`git push`, mutating apps, purge—waiting only on active mutating turns on the same branch/host root, never on read-only probes or waiting ancestors, and **exempting `context.send`** which serializes via `context_send_reservations`), followed by atomic post-wait revalidation. | Reconstructible history does not guarantee semantic freshness; wait timeout must stop or escalate to `WaitingHuman`. |
| **History-adjusting *(Manual Opt-In)*** | Issues explicit **causal adjustments** (e.g., **instruction deduplication** or isolated historical rewrites) into separate `derived_views` carrying `base_snap_id`. Adopting a view runs a normal `tx_log` commit asserting `branches.head_snap_id == derived_views.base_snap_id` (`ErrStale` if branch moved) and notes the rewrite in attached sessions. | *Tradeoff*: Raw HLC `tx_log` stays strictly immutable; **not** a correctness guarantee—user explicitly accepts unresolved cases and **possible UB**. |

---

## 3. Typed Two-Phase Validation & Contention Matrix

### Typed `ReadSet` Predicates (`staged_reads`, Bound to Active `(principal_id, session_id, turn_id)` Lifetime — Fail Closed)
- **Canonical Physical Path & Prefix Containment**: All predicates resolve to canonical physical host paths (case-normalized on Windows/macOS). Any directory move/delete (`fs_mv`, `fs_rm_r`, `fs_rmdir`) on `D` conflicts with every predicate whose target equals `D` or has segment prefix `D + "/"`. Missing/expired `staged_reads` for a turn that issued reads **fails closed (`ErrStagedReadMissing`)**.
- **`ContentRead(physical_path)`**: Conflicts with any write (`fs_sed`, `fs_tee`, `fs_rm`, `fs_mv`, `fs_chmod`) on `physical_path` (or ancestor dir move/delete). Consulted `.gitignore` files and glob-expanded files are recorded as `ContentRead`.
- **`DirListing(physical_dir)`**: Conflicts **only** with direct child create/delete/rename or ancestor dir move/delete—never with content-only file edits *(prevents sibling livelocks from root `ls`)*.
- **`GlobMatch(pattern, physical_base_dir)`**: Conflicts with path create/delete/rename matching `pattern` or ancestor dir move/delete.

### Two-Phase Short SQLite Protocol (CAS/SQLite-First $\to$ Atomic Host Materialization)
1. **Phase 1 (Read Probe & Drift Check)**: Check `live` host `lstat`/hash drift (auto-committing a `host_external` snapshot if the human IDE edited disk), read against `base_snap_id`, record typed predicates in `staged_reads` (including negative absence reads), commit immediately.
2. **Compute Window**: Run LLM / `Boxfile` with **zero open SQLite write locks** under `Watchdog` timeout, writing candidate post-op bytes into `<data_dir>/blobs/` (`fsync` + atomic rename) rather than directly onto the `live` host tree.
3. **Phase 2 (`BEGIN IMMEDIATE` Batch Commit $\to$ Atomic Host Sync)**: Assert `lease_epoch` (if leased) and `(ReadSet ∪ WriteSet) ∩ WritesSince(branch_id / overlapping physical root, base_snap_id) = ∅`. Disjoint $\to$ commit Merkle `snapshots` + `tx_log` batch, then atomically materialize the delta to the `live` host tree (re-checking for concurrent IDE drift) and advance `last_synced_snap_id`. Intersecting $\to$ Scoped Branch Halt (live host disk untouched).

| Contention Domain | Protocol | On Conflict / Long Run |
|---|---|---|
| **Same-Branch / Overlapping `live` FS Writes** | Typed two-phase SQLite check on physical paths (+ optional fenced TTL write lease) | Scoped Branch Halt (Reversible-first; live disk clean) or `derived_views` causal adjustment (opt-in). |
| **Delegated Subagents (Semantic Instructions)** | Governed by explicit instruction semantics & scope (`RO`, disjoint physical `path_prefixes`, or manual `eh.fork` copy in `workspace_copy_mounts` promoted via `fs_rm_r`/`fs_rmdir` + `fs_mv`) | No artificial Mode A/B taxonomy; zero automatic code merging; zero `DirListing` livelock. |
| **`Boxfile` Probes (`exempt_exec`)** | Exclusive leased staging slot + partitioned `(taint_tier, wp_id)` cache + `WaitingTool` | Never blocks writers; tags `stale_verification` if head moved; slot never re-leased before process death. |
| **`context` Cells & LLM Egress** | Fenced per-`context_id` lease (`lease_epoch` + TTL) + `context_send_reservations` partial unique index (+ future auto-dedup) | Fast fail (`ErrStale`); blocks concurrent `append` while `IN_FLIGHT`; prevents duplicate concurrent billing & `FAILED`-send bricking. |
