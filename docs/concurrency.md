# `concurrency`: Central HLC, Permission-Only Agent Locks, Lock-Free Multi-Agent Concurrency, and Single-Writer SQL Posture

> **Module Boundary**
> - **Owns**: Bounded local concurrency across vertical subagents, human edits, and local `Boxfile` runs—specifically one **central 2-tuple Hybrid Logical Clock `(hlc_wall_ms, hlc_counter)`** establishing actual committed order (distinct from dependency/ideal order), a strict **two-layer locking rule** (standard OS/runtime thread-level RW locks only for short in-process protection; **at the multi-agent layer, locks may ONLY be authority/permission locks—no blocking cross-agent concurrency locks**), **lock-free multi-agent concurrency** via two-phase short SQLite transactions checking typed `(ReadSet ∪ WriteSet) ∩ WritesSince = ∅`, **two user-selected concurrency modes** (**Reversible-first** default with bounded timeout wait before irreversible ops vs. **History-adjusting** manual opt-in targeting automatic stale read-then-write rollback and lock-free multi-agent reconciliation with explicit UB disclosure), zero-merge vertical subagent coordination (`Isolated Partition` & `eh.adopt_winner`), non-blocking read-only probes (`stale_verification`), per-`(context_id, seq)` single-writer leases, `YieldedTool` async detach, `Watchdog` timeout, cancellation safety, and the **lean single-writer SQLite (WAL) storage posture**.
> - **Topology**: API direction is **multiagent + multiuser**; current runtime operates as **singleplayer + multiagent** on a single local host. Parallel execution is expected.
> - **Historical Reference**: Exploratory TLA+ models in [`../spec/Spec_Concurrency.tla`](../spec/Spec_Concurrency.tla) and [`../spec/Spec_SingleWriterTape.tla`](../spec/Spec_SingleWriterTape.tla) (retired as a required verification gate; see [`verification.md`](verification.md)).

---

## 1. Shared Concurrency Rules, Ordering Separation & Two-Layer Locking Rule

The concurrency model strictly distinguishes **actual execution order** from **dependency / ideal order**, and strictly separates **in-process thread locking** from **multi-agent concurrency**:

- **One Central 2-Tuple HLC Orders Actual Commits**: `HLC(hlc_wall_ms, hlc_counter)` guarantees strict monotonic causal ordering across `tx_log`, `file_blobs`, `context_events`, and `trace_span_*` even across OS wall-clock jumps or sub-millisecond local commits (`UNIQUE (hlc_wall_ms, hlc_counter)` on `tx_log`). HLC orders **actual committed events**—it does not encode task dependencies.
- **SQL Stores Sequence Relationships, Not a Second Clock**: Relational rows link source invocations, canonical ASTs, compiled instructions, parent/child snapshots, and commits; SQL timestamps do not replace or compete with the central HLC.
- **Pure `File` vs. Contended `Filesystem`**: Because bottom-layer **`File`** operations (`file.read`, `file.grep`, `file.diff`, `file.splice`) operate purely over write-once immutable on-disk CAS blobs ([`filesystem.md`](filesystem.md)), they incur **zero locks and zero write contention**. Every compiled operation exposes its exact typed `Filesystem` `(ReadSet, WriteSet)` footprint before authorization and commit.
- **Strict Two-Layer Locking Rule (OS Thread RW Locks vs. Permission-Only Agent Locks)**:
  1. **In-Process Thread Level (OS / Runtime Primitives)**: Standard OS/runtime thread-level reader/writer locks (e.g., OS rwlocks, Go `sync.RWMutex`, SQLite's internal WAL writer latch) are already well-engineered and are used strictly for short in-process memory/DB protection—**never held across `5s–120s` LLM calls or local builds**.
  2. **Multi-Agent / Task Level (Permission Locks Only — No Blocking Concurrency Locks)**: Cross-agent blocking concurrency locks are **forbidden** because concurrency-lock deadlocks across autonomous agents are extremely difficult to diagnose. At the multi-agent layer, **"locks" exist solely as [`authority`](authority.md) permission/scope boundaries** (e.g., disjoint `path_prefixes`, `RO` grants, per-`(context_id, seq)` single-writer leases). Multi-agent execution runs **lock-free** over immutable snapshots with optimistic conflict checks.
- **Cancellation Safety**: Cancellation releases any short in-process resources immediately and leaves either **no committed effect** or a **cleanly recorded committed prefix** in `execution_history`.
- **Deferred Distributed Barriers**: Multi-node time-barrier machinery (`T_delivery_exp`, `T_commit_wait`, `Hiccup Meter`) is deferred to [`workflow.md`](workflow.md) for future remote cloud workers.

---

## 2. Two User-Selected Concurrency Modes

ReAssay explicitly exposes **two user-selected concurrency modes** rather than hiding correctness tradeoffs:

| Mode | Behavior | Hard Limits & Risk Disclosure |
|---|---|---|
| **Reversible-first *(Default)*** | Record explicit `forward_ops` + `compensation_ops` in `execution_history`. Validate same-branch commits via lock-free two-phase typed `(ReadSet ∪ WriteSet) ∩ WritesSince = ∅` (Scoped Branch Halt on conflict). **Wait, with a strict timeout bound, before any irreversible operation.** | Reconstructible history does **not** by itself guarantee fresh reads or semantic correctness. Timeout on an irreversible wait **must halt/stop or escalate to the user (`BlockedHuman`)**. |
| **History-adjusting *(Manual Opt-In Switch)*** | Designed specifically for **automatic stale read-then-write rollback/reconciliation** and **lock-free multi-agent concurrency**: constructs a **separate, derived logical history view (`derived_views`)** instead of immediately halting or relying on deadlock-prone concurrency locks. | **Actual HLC history in `execution_history` remains immutable and unchanged.** Do **not** treat history adjustment as a correctness guarantee—it is a risk-bearing tradeoff where the user explicitly accepts unresolved cases and **possible undefined behavior (UB)**. |

---

## 3. Contention Domains & Two-Phase Short SQLite Validation

| Contention Domain | Protocol | Outcome on Conflict / Long Execution |
|---|---|---|
| **Same-Branch `Filesystem` Writes** (e.g., human edit vs. active agent on same branch) | Two-Phase Short `BEGIN IMMEDIATE` SQLite Transactions checking **typed `(ReadSet ∪ WriteSet) ∩ WritesSince(base_snap_id) = ∅`** | Under default **Reversible-first**: **Scoped Branch Halt** (`ErrWriteConflict`) + clean pre-step restore; unrelated branches continue uninterrupted. *(Under manual opt-in History-adjusting: explicit `derived_views` attempt with UB risk.)* |
| **Vertical Subagents — Mode A (`Isolated Partition`)** | Read-only (`RO`) OR shared `branch_id` with statically disjoint `path_prefixes` enforced at `authority` PDP | Commits directly onto shared `branch_id` with zero branch fork, **zero merging**, and non-livelocking typed `DirListing` conflict predicates. |
| **Vertical Subagents — Mode B (`Competition`)** | $N$ isolated `eh.fork(base_snap_id)` branches $\to$ parent runs **`eh.adopt_winner`** on 1 winner | Atomic single-winner pointer advance (`ErrParentBranchMoved` $\to$ `BlockedHuman` if parent moved); losing branches stay append-only; **zero merging**. |
| **Read-Only `Boxfile` Probes** (`cargo test`, `pytest`, `tsc --noEmit`, `go test`) | Non-blocking execution on exclusive leased staging slot for `base_snap_id`; tagged with `verified_against_snap_id` | Never halts concurrent writers; tags result `stale_verification` if branch head moved during probe. |
| **Long Local Builds / Verifiers** | Local bounded worker semaphore + async detach onto `YieldedTool` | Frees session turn immediately; other ready branches proceed within local concurrency cap. |
| **`context` Sequence Cells & LLM Egress** | Per-`(context_id, expected_seq)` single-writer lease + pre-egress `context_send_reservations` | Immediate fast fail (`ErrStale` / `ErrLeaseMismatch`); prevents duplicate concurrent LLM billing. |
| **`file_blobs` On-Disk CAS Storage** | Write-once immutable `zstd` level 3 files | Zero read locks; zero reader/writer contention. |

### Typed `ReadSet` Predicates (Preventing Both Write Skew and Mode-A Livelocks)
To prevent coarse directory reads (such as `ls` at repo root) from livelocking Mode-A siblings editing disjoint subdirectories, `staged_reads` tracks **typed predicates** scoped to `(principal_id, session_id, turn_id)` with an explicit TTL (`expires_at`):
1. **`ContentRead(path)`**: Conflicts with any write (`fs.bind`, `fs.rm`, `fs.mv`) targeting `path`.
2. **`DirListing(dir_path)`**: Conflicts **only** with direct child creation, deletion, or rename inside `dir_path`—**never** with content-only edits to existing files inside `dir_path` or nested subdirectories.
3. **`GlobMatch(pattern, base_dir)`**: Conflicts only with path creation/deletion/rename matching `pattern`.

### Two-Phase Short SQLite Protocol
1. **Phase 1 — Short Read Probe**: Executes `cat`/`ls`/`grep`/`diff` (or opens a human CodeMirror 6 buffer) against `base_snap_id`, records typed `ReadSet` predicates in `staged_reads` bound to `(principal_id, session_id, turn_id, branch_id, base_snap_id)` (including negative reads verifying path absence before `fs.mkdir`/`fs.mv`), and commits immediately.
2. **Lock-Free Compute Window**: Runs `context.send`, model inference, or local `Boxfile` execution with **zero open SQLite write transactions**, bounded by a `Watchdog` timeout (`max_step_duration_ms`).
3. **Phase 2 — Serialized `BEGIN IMMEDIATE` Commit Validation**: Inside a short `BEGIN IMMEDIATE` SQLite transaction on `branch_id`, computes `WritesSince(branch_id, base_snap_id)` from `tx_log` and checks typed predicate intersection:
   $$(\text{ReadSet} \cup \text{WriteSet}) \cap \text{WritesSince}(\text{branch\_id}, \text{base\_snap\_id}) = \emptyset$$
   - Checking **both** typed `ReadSet` and `WriteSet` prevents **Write Skew** *and* **Lost Update** without Mode-A livelocks.
   - If disjoint: persists new Merkle `file_trees` nodes + `snapshots` row, advances `branches.head_snap_id`, stamps next central 2-tuple `HLC`, appends `tx_log`, and clears turn-consumed `staged_reads`.
   - If intersecting: aborts cleanly, discards uncommitted staging writes, and triggers a **Scoped Branch Halt** (leaving unrelated branches untouched).

---

## 4. Non-Blocking Probes & Atomic Single-Winner Adoption

- **Non-Blocking Read-Only Probes**: Pure verification commands declare `is_probe = true`, never commit file writes, run asynchronously under `YieldedTool` inside an exclusive leased staging slot pinned to `base_snap_id`, and return `(exit_code, diagnostics, verified_against_snap_id)`. If `branches.head_snap_id != verified_against_snap_id` upon completion, the result is tagged `stale_verification` instead of aborting concurrent edits.
- **`eh.adopt_winner(parent_branch_id, expected_base_snap_id, winning_candidate_snap_id)`**: In Mode B (`Central-Acceptance Competition`), the parent never merges competing branches. Once the central acceptor picks **one** winning candidate meeting acceptance criteria, `eh.adopt_winner` atomically verifies `parent_branch.head_snap_id == expected_base_snap_id` and advances the parent cursor in $O(1)$ while recording `competition.winner_adopted` in [`trace`](trace.md). If the parent branch moved in the meantime, `eh.adopt_winner` **fails closed (`ErrParentBranchMoved`)** and escalates to `BlockedHuman` (offer explicit choice: inspect diff, fork, or re-verify) rather than silently spawning a detached branch.

---

## 5. Lean Storage Engine Posture: Single-Writer Embedded SQLite (WAL)

- **Phase 1–3 Primary Store — Embedded Single-Writer SQLite (`WAL` Mode + `busy_timeout`)**:
  - ReAssay intentionally slims its local Phase 1–3 database down to **embedded single-writer SQLite in WAL mode** inside the Go Gateway binary (paired with on-disk `zstd` CAS blobs and Merkle `file_trees`).
  - **Honest Blocking Tradeoff**: SQLite serializes all database writes to one active writer at a time, so concurrent local writers may experience brief microsecond-to-millisecond write queuing. Because local agent turns spend seconds to minutes in LLM inference or builds while SQLite commits take `< 1 ms`, **occasional short write blocking has negligible performance impact**—while eliminating PostgreSQL's 300–500 MB disk footprint, 150–300 MB idle RAM, and background daemon administration.
  - **Never confuse SQLite's engine WAL with application-level `execution_history`**: SQLite WAL only provides crash durability and concurrent readers; `execution_history` (`tx_log`, `snapshots`, `file_trees`, `file_blobs`) is the canonical application time-travel ledger.
- **Phase 4 Optional Multiuser Scaling**: PostgreSQL (`SERIALIZABLE` SSI + `ROLE`/`RLS`/`SECURITY DEFINER`) remains an optional Phase-4 backend strictly if multiuser networked server concurrency later requires multi-writer database scaling.
