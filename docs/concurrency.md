# Cross-Cutting System: `Concurrency` (HLC, Two-Phase SSI, Zero-Merge Isolation, and Leases)

> **Module Boundary**
> - **Owns**: Single-machine bounded concurrency across vertical subagents, human edits, and local `Boxfile` runs—specifically **Hybrid Logical Clock (`HLC`)** causal ordering, Two-Phase short SQL transactions with `(ReadSet ∪ WriteSet)` conflict validation, zero-merge vertical coordination (statically isolated partitions + atomic `adopt_winner_snap`), non-blocking read-only probe verification, per-`(tape_id, seq)` single-writer `Tape` leases, `YieldedTool` async detach, and `Watchdog` timeout.
> - **Verified By**: [`../spec/Spec_Concurrency.tla`](../spec/Spec_Concurrency.tla) (`NoLostUpdate`, `SerializabilityNoWriteSkew`, `HlcMonotonicity`, `NoLeakedEgressOnHalt`, `ProbesNeverMutateHead`), [`../spec/Spec_SingleWriterTape.tla`](../spec/Spec_SingleWriterTape.tla) (`SingleWriterPerSeq`, `NoLeaseWhileParkedOrHalted`, `NoWriteWhileBlockedOrHalted`).

---

## 1. Local-First Concurrency Posture & Why We Keep Only `HLC`

Phase 1 runs on a **single local host** backed by local PostgreSQL. Database transactions **never** stay open across `30s–120s` LLM calls or local `cargo`/`pytest` builds.

- **Pure `File` vs. Contended `Workspace` (`Filesystem`)**: Because bottom-layer **`File`** operations (`file.read`, `file.grep`, `file.diff`, `file.splice`) are pure functions over write-once immutable blobs ([`file.md`](file.md)), they incur **zero locks and zero write contention**. All storage concurrency occurs strictly at the **`Workspace` `Filesystem` binding layer** (`fs.bind`, `fs.rm`, `fs.mv`, `fs.mkdir`, `fs.rmdir`, `fs.adopt_winner_snap`), making `(PathReadSet ∪ PathWriteSet)` effect footprints exact.
- **Kept: `HLC(wall_ms, counter, node_id)`**: Lightweight, simple (`time + logical counter`), guaranteeing strict monotonic causal timestamps across `file.tx_log`, `file.blobs`, `tape.events`, and OpenTelemetry spans even across OS wall-clock jumps or sub-millisecond local commits.
- **Deferred (Removed from Phase 1)**: Distributed time-barrier machinery (`T_delivery_exp`, `T_commit_wait`, `Hiccup Meter`) is deferred to [`workflow.md`](workflow.md) for future multi-node cloud execution.

| Contention Domain | Protocol | Outcome on Conflict / Long Execution |
|---|---|---|
| **Same-Branch `Filesystem` Writes** (e.g., human edit vs. active agent on same branch) | Two-Phase Short SQL Transactions checking **`(ReadSet ∪ WriteSet) ∩ WritesSince(base_snap_id) = ∅`** | **Scoped Branch Halt** (`ErrWriteConflict`) + clean pre-step snapshot restore; unrelated branches continue uninterrupted. |
| **Vertical Subagents — Mode A (`Isolated Partition`)** | Read-only (`RO`) OR shared `branch_id` with statically disjoint `path_prefixes` enforced at `Authority` PDP | Commits directly onto shared `branch_id` with zero branch fork and **zero merging**. |
| **Vertical Subagents — Mode B (`Competition`)** | $N$ isolated `checkout_copy(base_snap_id)` branches $\to$ parent runs **`adopt_winner_snap`** on 1 winner | Atomic single-winner pointer advance (checked against `base_snap_id`); losing branches stay append-only; **zero merging**. |
| **Read-Only `Boxfile` Probes** (`cargo test`, `pytest`, `tsc --noEmit`) | Non-blocking execution on `base_snap_id`; tagged with `verified_against_snap_id` | Never halts concurrent writers; flags result `stale_verification` if branch head moved during test. |
| **Long Local Builds / Verifiers** | Local bounded worker semaphore + async detach onto `YieldedTool` | Frees session turn immediately; other ready branches proceed within local concurrency cap. |
| **`Tape` Sequence Cells** | Per-`(tape_id, expected_seq)` single-writer lease | Immediate fast fail (`ErrStale` / `ErrLeaseMismatch`). |
| **`file.blobs` Storage** | Write-once immutable `zstd` level 3 | Zero read locks; zero reader/compactor contention. |

---

## 2. Two-Phase Short SQL Transactions (Preventing Both Write Skew and Lost Update)

1. **Phase 1 — Short Read Probe Transaction**:
   - Executes `cat` / `ls` / `grep` / `diff` (or opens a CodeMirror 6 human buffer) against `base_snap_id`.
   - Records `(tx_id, branch_id, base_snap_id, read_set_paths)` in `run.staged_reads` (including negative reads—verifying a path is absent before `mkdir` or `mv`) and commits immediately.
2. **Lock-Free Compute Window**:
   - Runs `Tape.send`, model inference, or local `Boxfile` codegen with **zero open SQL locks**, bounded by a simple `Watchdog` timeout (`max_step_duration_ms`).
3. **Phase 2 — `SERIALIZABLE` Commit Validation**:
   - Inside a short PostgreSQL `SERIALIZABLE` transaction on `branch_id`, computes `WritesSince(branch_id, base_snap_id)` = union of all `WriteSet` paths committed on `branch_id` strictly after `base_snap_id`.
   - **Strict Disjointness Check**:
     $$(\text{ReadSet} \cup \text{WriteSet}) \cap \text{WritesSince}(\text{branch\_id}, \text{base\_snap\_id}) = \emptyset$$
   - Checking **both** `ReadSet` and `WriteSet` prevents **Write Skew** *and* **Lost Update**.
   - If disjoint: advances `branch_head_snap_id`, stamps next `HLC`, commits `file.tx_log`.
   - If intersecting: aborts cleanly, discards uncommitted staging writes, and triggers a **Scoped Branch Halt** (leaving all other branches untouched).

---

## 3. Non-Blocking Probes & Atomic Single-Winner Adoption

### 3.1 Decoupling Read-Only Verifiers from Write Conflicts
- Pure verification commands (`cargo test`, `pytest`, `tsc --noEmit`, `go test`) declare `is_probe = true` and **never commit file writes**.
- They run asynchronously under `YieldedTool` against immutable `base_snap_id` and return `(exit_code, diagnostics, verified_against_snap_id)`.
- If `branch.head_snap_id != verified_against_snap_id` upon completion, the result is tagged `stale_verification` instead of aborting unrelated edits.

### 3.2 `adopt_winner_snap(parent_branch_id, expected_base_snap_id, winning_candidate_snap_id)`
- In **Mode B (Central-Acceptance Competition)**, the parent never merges competing branches.
- Once the central acceptor selects **one** winning `candidate_snap_id` meeting the explicit acceptance criteria, `adopt_winner_snap` atomically verifies `parent_branch.head_snap_id == expected_base_snap_id` (or creates a new branch pointer if the parent moved) and advances the parent cursor cleanly to `winning_candidate_snap_id` in $O(1)$, recording the selection as an OpenTelemetry Span Event.
