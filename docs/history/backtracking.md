# Cross-Cutting System: `Backtracking` (Instruction Stream Internals & Unified `Snapshot + OTel ES` Interface)

> **Module Boundary**
> - **Owns**: System-wide append-only + Copy-on-Branch (`抄写`) law, internal `forward/backward` instruction-stream mechanics (`file.tx_log` & `tape.events`), **the unified public traceback interface (`Snapshot` + OpenTelemetry-aligned `Events & Spans`)**, Scoped Branch Halt recovery, and per-page decoupled Time-Travel.
> - **Verified By**: [`../spec/Spec_Storage.tla`](../spec/Spec_Storage.tla) (`RefinementMatchesOracle`, `BackwardInverseRestoresParent`, `RmRestoreNeverClobbersExisting`, `MvNeverClobbersExisting`, `BlobImmutability`), [`../spec/Spec_Concurrency.tla`](../spec/Spec_Concurrency.tla) (`NoLeakedEgressOnHalt`, `NoLostUpdate`).

---

## 1. Core Architectural Split: Internal Instruction Stream vs. Unified Public Interface (`Snapshot + ES`)

ReAssay separates **how traceback is computed internally** from **how external consumers read and navigate history**:

1. **Internal Engine — Append-Only Instruction Stream (`forward / backward`)**:
   - PostgreSQL revokes `UPDATE`, `DELETE`, and `TRUNCATE` from `role_runner` on `file.tx_log`, `file.blobs`, `file.snap_trees`, and `tape.events`.
   - **`File` + `Workspace` (`Filesystem`) internal stream**: Bottom-layer `File` blobs (`file.blobs`) are write-once immutable forever; the `Workspace` `Filesystem` layer pairs immutable tree manifests (`file.snap_trees`) with an exact algebraic inverse ledger (`file.tx_log`: `fs.bind` + `file.splice` inverse, `fs.rm` $\leftrightarrow$ `fs.rm_restore`, non-overwriting `fs.mv`, `fs.mkdir` $\leftrightarrow$ `fs.rmdir`).
   - **`Tape` internal stream**: Strictly append-only cells `@ seq_1..seq_n`; `forward` is `append`/`send` (`seq + 1`), `backward` is `create` + `read(1..m)` prefix transcription (zero inverse byte patches; preserves provider KV prompt caches).
2. **Unified Public Open Interface — Strictly `Snapshot` + OpenTelemetry `Events & Spans` (`ES`)**:
   - External surfaces (Page 1 `Workspace`, Page 2 `Session`, Page 3 `Workgraph`, **Langfuse**, and future `Workflow`/`Experiment` tooling) **never depend on internal `forward/backward` delta mechanics**.
   - Instead, ReAssay exposes exactly two unified public read/traceback abstractions:
     - **`Snapshot` (`snap_id`)**: Immutable state checkpoints supporting `checkout_copy(snap_id)` and `diff(snap_a, snap_b)`.
     - **`ES` (`Events & Spans` — Adopted Directly from OpenTelemetry)**: Adopts the standard **OpenTelemetry Trace Data Model** verbatim (`trace_id`, `span_id`, `parent_span_id`, `name`, `kind`, `start_time`/`end_time` + `hlc`, `attributes`, `events[]`, `status`) so internal traceback, Page 3 DAG visualization, and external **Langfuse** OTLP ingestion share **one identical schema with zero lossy translation**.

### Standard OTel `ES` Attribute Bindings
Every ReAssay execution step (turn, tool call, subagent spawn, competition winner adoption, `Boxfile` probe, halt) emits an OTel-compliant Span carrying:
- `reassay.input_snap_id` / `reassay.output_snap_id` (pinning spatial state to temporal spans)
- `reassay.tape_id` / `reassay.tape_seq` / `reassay.branch_id`
- `reassay.principal_id` / `reassay.grant_id` / `reassay.preset_id`
- `reassay.model.provider` / `reassay.model.id` / `reassay.model.thinking_effort`
- `reassay.hlc.wall_ms` / `reassay.hlc.counter`
- Structured Span **`Events`** for fine-grained milestones (`gate.yielded_tool`, `gate.blocked_human`, `conflict.scoped_halt`, `competition.winner_adopted`, `probe.stale_verification`, `rewind.checkout_copy`).

---

## 2. Scoped Branch Halt vs. Deliberate Human Time-Travel

### 2.1 Automatic Scoped Branch Halt + Clean Restore
When a branch encounters a Phase-2 `(ReadSet ∪ WriteSet)` conflict or a `Watchdog` timeout:
1. Only the **conflicting branch / turn** halts (unrelated sibling branches and user edits on other branches continue unaffected);
2. Uncommitted staging writes in the incremental local mirror revert cleanly to `base_snap_id` (touching only modified paths so untouched `mtime`s remain intact);
3. The turn's `principal_token` is revoked immediately, no buffered irreversible egress is released, and a `conflict.scoped_halt` OTel Span Event is emitted.

### 2.2 Honest Per-Page Decoupled Time-Travel
Each page exposes backtracking native to its own domain object over the unified `Snapshot + OTel ES` interface:

| Screen | Domain Object | Backtracking Action | Side-Effect Boundary |
|---|---|---|---|
| **Page 1 (`Workspace`)** | `Snapshot` (`snap_id`) | Scrubber `diff(snap_a, snap_b)` + `checkout_copy(snap_k)` | Pure spatial file state; never rewrites `Session` / `Tape` history. |
| **Page 2 (`Session`)** | `Session` (`mental_flow`) + `Tape` | Rewind from turn `@ seq_m` via `Tape` prefix transcription | **Explicitly decoupled user choice**:<br>1. *Rewind conversation only* (keep current `Workspace` files);<br>2. *Rewind conversation & `checkout_copy(snap_k)`*. |
| **Page 3 (`Workflow`)** | OTel `ES` Trace + Pinned `Snapshot`s | Inspect span tree, events, and compare `(input_snap_id, output_snap_id)` | Read-only trace inspection linked directly to Page 1 diff and Langfuse. |
