# `execution_history`: Generalized `Tape` Substrate, Minimal Compensability, and Snapshot Reconstruction

> **Module Boundary**
> - **Terminology Lineage (`Tape` $\to$ `execution_history`)**: `execution_history` is the **renamed and generalized `Tape` abstraction**, intentionally extended **beyond model `context`** ([`context.md`](context.md)). Whereas `context` owns model input/response messages for Context Engineering, `execution_history` is the universal append-only instruction-effect stream recording compiled mutations, lean companion SQL AST records, and minimal **compensation records** for exact state reconstruction.
> - **Owns**: Append-only + Copy-on-Branch law, **Reversibility-as-Compensability** (minimal compensation basis + frequency-weighted memory budgeting across all operational concepts), the temporal Tier-1/Tier-2 operator basis (`eh.*`), explicit `forward_ops` + `compensation_ops` records (`tx_log`, `domain_compensations`), lean SQL AST persistence (`ast_programs`, `source_invocations`), Merkle snapshot reconstruction (`snapshots`, `file_trees`), central 2-tuple HLC actual ordering vs. SQL sequence linkage, Scoped Branch Halt clean restoration, and per-page decoupled Time-Travel semantics.
> - **Excludes**: Model message history & Context Engineering ([`context.md`](context.md)), spatial file/namespace primitives ([`filesystem.md`](filesystem.md)), and general telemetry/correlation evidence ([`trace.md`](trace.md)).
> - **Historical Reference**: Exploratory TLA+ models in [`../spec/Spec_Storage.tla`](../spec/Spec_Storage.tla) and [`../spec/Spec_Concurrency.tla`](../spec/Spec_Concurrency.tla) (retired as a required gate; see [`verification.md`](verification.md)).

---

## 1. Core Principle: Reversibility Means Minimal Compensability (Not 1-to-1 Inverse Pairing)

ReAssay does **not** define reversibility as creating a dedicated twin inverse operator for every forward command (`rm` $\leftrightarrow$ `rm_restore`, character-level un-delete, per-tool undo handlers). Instead:

1. **Compensability Over Pairing**: A forward operation is reversible iff a **small, closed, necessary set of compensation operators** can deterministically restore the prior observable state from captured pre-operation data—never guessed from the current host filesystem.
2. **Frequency-Weighted Memory & Storage Budget ("Infrequent Ops May Spend Slightly More Memory")**:
   - Do **not** optimize per-operation bytes at the cost of exploding the operator set.
   - **High-frequency operations** (routine code/file edits, namespace binds, `context.append`) use compact, low-memory compensations: because every immutable `File` blob is already retained in on-disk CAS, **every file content or namespace rollback is a single 32-byte $O(1)$ `comp.rebind_path(path, prev_blob_sha256_or_ABSENT, prev_exec_bit)`** (byte-exact for UTF-8, mixed CRLF/LF, missing EOF newlines, and binary files with zero hash-drift risk!).
   - **Low-frequency operations** (human character-level edits, workspace root/config changes, workflow state transitions, experiment config edits) are **subsumed by coarser primitives**—for example, infrequent human character-level forward edits are subsumed by logical line-level replacement (`file.line_replace`), and rare workspace/workflow/experiment metadata updates simply record the full compact prior tuple rather than introducing per-field micro-undo operators.
3. **Honest Irreversibility**: External/irreversible operations (e.g., billed remote LLM calls, external mutating app connectors, remote `git push`, deployment webhooks, physical purge) are recorded via `eh.record_irreversible` with `is_reversible = 0`, explicit `descriptor_json`, and **empty `compensation_ops` (no fabricated compensation)**.

---

## 2. Minimal Compensation Basis Across All Six Operational Concepts

Compensation spans all six operational concepts (`filesystem`, `execution_history`, `workspace`, `context`, `workflow`, `experiment`) via compact, closed primitives (`tx_log` for file/namespace commits and `domain_compensations` for workspace/context/workflow/experiment metadata), while cross-cutting systems (`authority`, `concurrency`, `trace`) enforce monotonic non-rewindable invariants:

| Concept | Minimal Compensation Primitive(s) | What Forward Ops It Subsumes | Frequency / Memory Tradeoff |
|---|---|---|---|
| **`File` + `Filesystem` + `execution_history`** | 1. `comp.rebind_path(path, prev_blob_sha256 \| ABSENT, prev_exec_bit)`<br>2. `comp.set_dir(dir_path, exists)`<br>3. `comp.set_branch_head(branch_id, prev_snap_id)` | `comp.rebind_path` subsumes **all file edits** (including `Preset` edits, `file.line_replace`, infrequent human char edits, `>>`, `truncate`, binary writes), create, overwrite, `fs.rm` *(no separate `fs.rm_restore` twin needed)*, `mv` (2 rebinds), `cp`, and `chmod +x`. `comp.set_dir` subsumes `mkdir`/`rmdir`/`rm -r`/`cp -r`. `comp.set_branch_head` subsumes `eh.fork`, `eh.adopt_winner`, and bulk `Boxfile` transforms. | Every content/namespace rollback is a 32-byte $O(1)$ byte-exact CAS pointer rebind; Merkle `file_trees` writes only $O(\text{depth})$ (~2 KB/commit) with zero full-manifest bloat. |
| **`workspace`** | `comp.restore_workspace_scope(prev_roots, prev_cwd, prev_scope)` + mirror re-sync to `base_snap_id` | Folder root add/remove, virtual `cwd` changes, `.gitignore` / discovery scope overrides, `Boxfile` staging dirtiness. | Infrequent $\to$ store full prior scope config directly (tiny JSON in `domain_compensations`). |
| **`context`** | `comp.select_context_prefix(prev_context_id, prev_seq)` | `append`, `/compact`, `Preset` switch, Context Engineering slicing/pruning, prefix fork. | High-freq `append` is $O(1)$ prefix pointer; rare heavy transforms (`/compact` summaries, projections) store full output artifact. |
| **`workflow`** | `comp.restore_workflow_state(prev_state_id, prev_cursor_json)` | Internal FSM state transitions, retry counter updates, delegation/wait cursors *(external side effects are NOT compensated; resumption rechecks `authority`)*. | Infrequent transitions $\to$ store full compact state tuple directly. |
| **`experiment`** | `comp.supersede_record(record_id, prev_version_ref)` | Case/arm/grader configuration & comparison selection edits *(executed live LLM trials are NOT un-run)*. | Infrequent metadata ops $\to$ append-only version supersession / tombstone. |
| **Cross-Cutting (`authority` / `concurrency` / `trace`)** | **Never rewound to widen state**: `comp.revoke_token` (`authority`), discard derived view (`concurrency`), append corrective event (`trace`). | Prevents privilege/taint rollback leaks, preserves central HLC actual order, and preserves audit trail integrity. | $O(1)$ append/flag cost. |

---

## 3. Two-Tier Temporal Operator Basis (`eh.*`)

Mirroring [`filesystem.md`](filesystem.md) §2, `execution_history` separates **Tier-1 definitional necessary operators** from **Tier-2 composable operators**. Because every snapshot already points to a content-addressed Merkle root (`snapshots.root_tree_sha256`), every committed snapshot is natively $O(1)$ random-accessible without separate full-manifest checkpoints:

### 3.1 Tier 1 — Definitional Necessary Operators (Minimal Temporal Basis)

| Primitive | Kind | Signature | Semantics & Invariants |
|---|---|---|---|
| `eh.commit` | Append Write | `(branch_id, base_snap_id, invocation_id, forward_ops, compensation_ops, read_set, write_set, hlc) -> (tx_seq, new_snap_id)` | Appends one atomic forward + compensation record stamped with central 2-tuple HLC, persists new Merkle `file_trees` nodes + `snapshots` row, and advances `branches.head_snap_id` after typed `(ReadSet ∪ WriteSet)` validation. |
| `eh.record_irreversible` | Append Write | `(branch_id, base_snap_id, invocation_id, descriptor_json, hlc) -> tx_seq` | Records an explicitly authorized irreversible boundary action (`is_reversible = 0`, empty `compensation_ops`, non-null `descriptor_json`); `new_snap_id = base_snap_id`; never fabricates compensation. |
| `eh.step_forward` | Pure Reconstruction | `(snap_id, tx_seq) -> next_snap_id` | Applies recorded `forward_ops` deterministically over `snap_id` (used to verify replay equivalence and backtests). |
| `eh.compensate` *(backward step)* | Pure Reconstruction | `(snap_id, tx_seq) -> prev_snap_id \| ErrIrreversible` | Applies recorded prior-state `compensation_ops` deterministically; fails closed if `is_reversible = 0`. |
| `eh.reconstruct` | Read / Materialize | `(branch_id, target_tx_seq \| target_hlc) -> snap_id \| ErrMissingHistory` | Resolves the Merkle `root_tree_sha256` at any historical boundary directly from `snapshots` (verifying every referenced `file_trees` and on-disk CAS `file_blobs` digest); returns `ErrMissingHistory` rather than guessing if any record/blob is absent. |
| `eh.fork` | Branch Op | `(snap_id, parent_branch_id?) -> new_branch_id` | $O(1)$ immutable Copy-on-Branch pointer creation sharing the Merkle root tree. |
| `eh.adopt_winner` | Branch Op | `(parent_branch_id, expected_base_snap_id, candidate_snap_id) -> new_head \| ErrParentBranchMoved` | Atomic single-winner pointer advance for Mode B vertical competition (**zero merging**). Fails closed (`ErrParentBranchMoved` $\to$ `BlockedHuman`) if `parent_branch.head_snap_id != expected_base_snap_id` (never silently spawns a detached branch). |

### 3.2 Tier 2 — Composable High-Leverage Operators

| Composable Operator | Built Over | Compositional Role |
|---|---|---|
| `eh.range_diff(snap_a, snap_b)` | `eh.reconstruct` + `fs.tree_diff_refs` + `file.diff` | Compares any two historical boundaries directly in $O(\text{changed paths})$ via Merkle hashes for Page 1 diff viewer and `experiment` inspection. |
| `eh.read_log(branch_id, from_seq, limit)` | `tx_log` + `source_invocations` + `ast_programs` | Structured inspection linking committed effects back to exact source invocations and canonical ASTs. |
| `eh.replay_deterministic(base_snap, tx_seq_range)` | `eh.step_forward` | Deterministic action backtest for [`experiment`](experiment.md) without invoking stochastic LLMs. |
| `eh.derive_adjusted_view(base_branch, plan)` *(Manual Opt-In Only)* | Separate `derived_views` record over immutable `tx_log` | Supports the manual opt-in **History-adjusting** concurrency switch ([`concurrency.md`](concurrency.md)) for automatic stale read-then-write rollback while keeping actual HLC `tx_log` records strictly immutable (explicit UB risk). |

---

## 4. Actual Execution Order (Central HLC) vs. SQL Sequence Links & Lean AST Storage

- **One Central 2-Tuple HLC Orders Actual Commits**: A single central Hybrid Logical Clock `(hlc_wall_ms, hlc_counter)` stamps every committed execution record (`UNIQUE (hlc_wall_ms, hlc_counter)` on `tx_log`) and establishes the canonical actual execution order across the system.
- **SQL Stores Sequence Relationships & Lean ASTs, Not a Second Clock**: Single-writer SQLite tables (`ast_programs`, `source_invocations`, `tx_log`, `domain_compensations`, `snapshots`, `branches`) link raw invocations, canonical deduplicated ASTs, compiled Tier-1 instructions, parent/child snapshots, and commits; SQL wall-clock timestamps **do not** establish a competing time order.
- **Canonical Store Boundary**: External surfaces navigate history via immutable **`Snapshot` (`snap_id`)** and [`trace`](trace.md) (`OTel ES`), while `execution_history` remains the sole canonical reconstruction truth (never replaced by sampled/redacted telemetry).
- **Immutable Actual Order vs. Optional Derived Logical View**: Actual committed execution history stays strictly intact and append-only. Any derived view created under the manual opt-in **History-adjusting** switch is stored separately in `derived_views` and **cannot rewrite actual HLC records**.

---

## 5. Scoped Branch Halt vs. Per-Page Decoupled Time-Travel

### 5.1 Automatic Scoped Branch Halt + Clean Restore
When a branch encounters a Phase-2 `(ReadSet ∪ WriteSet)` write conflict (under default **Reversible-first** mode) or a `Watchdog` timeout:
1. Only the **conflicting branch / turn** halts (unrelated sibling branches and human edits on other branches continue unaffected);
2. The leased per-slot staging mirror reverts cleanly to `base_snap_id` (restoring only modified paths and bumping restored `mtime = max(now, prev_mtime + 1s)` so build tools never reuse stale cached artifacts; see [`workspace.md`](workspace.md) §2.2);
3. The turn's `principal_token` is revoked immediately, no buffered irreversible egress is released, and a `conflict.scoped_halt` event is recorded in [`trace`](trace.md).

### 5.2 Honest Per-Page Decoupled Time-Travel
Each screen exposes backtracking native to its own domain object without hidden cross-domain side effects:

| Screen | Domain Object | Backtracking Action | Side-Effect Boundary |
|---|---|---|---|
| **Page 1 (`Workspace`)** | `Snapshot` (`snap_id`) via `execution_history` | Scrubber `eh.range_diff(snap_a, snap_b)` + `eh.fork(snap_k)` | Pure spatial file state; never rewrites `context` / `Session` history. |
| **Page 2 (`Session`)** | `Session` (`mental_flow`) + `context` | Fork new `context` from prefix `1..m` | **Explicitly decoupled user choice**:<br>1. *Rewind conversation only* (preserve current `Workspace` files);<br>2. *Rewind conversation & `eh.fork(snap_k)`* (align `Workspace` via `execution_history`). |
| **Page 3 (`Workflow / Trace`)** | `trace` OTel `ES` + Pinned `Snapshot`s | Inspect span tree, invocations, events, and compare `(input_snap_id, output_snap_id)` | Read-only local inspection linked directly to Page 1 diff viewer. |

---

## 6. Unresolved Design Details
Retention/archival policy (including whether future multi-stage `zstd` cold tiering is ever needed), external host edit detection/reconciliation, and the concrete reconciliation algorithm of any manual opt-in history-adjusted derived view remain open.
