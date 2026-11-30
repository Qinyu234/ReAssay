# Cross-Cutting System: Backtracking, Forward/Backward Streams, and Time-Travel

> **Module Boundary**
> - **Owns**: System-wide append-only history rules, Copy-on-Branch (`抄写`) semantics, `Filesystem` `forward/backward` delta + snapshot hybrid mechanics, `Tape` lightweight `forward/backward` stream slicing, full-line halt recovery, and per-page decoupled rewind rules.
> - **Verified By**: [`../../spec/Spec_Storage.tla`](../../spec/Spec_Storage.tla), [`../../spec/Spec_TimeGate.tla`](../../spec/Spec_TimeGate.tla).

---

## 1. Core Law: Append-Only History + Copy-on-Branch

PostgreSQL revokes `UPDATE`, `DELETE`, and `TRUNCATE` from `role_runner` on `file.tx_log` and `tape.events`. Backtracking **never mutates or erases past records in place**; rewinding to an earlier point always **transcribes/copies** that prior state into a new branch cursor while leaving original lineage intact for post-hoc trace comparison.

---

## 2. Two Asymmetric `forward / backward` Substrates

`Filesystem` and `Tape` have fundamentally different mutation shapes, so their internal `forward/backward` representations are weighted accordingly:

### 2.1 `Filesystem`: Hybrid Periodic Snapshots + Exact Inverse Ledger
Files undergo in-place logical edits (`sed`), moves (`mv`), and deletions (`rm`). Internally, `Filesystem` combines periodic tree manifests (`file.snap_trees`) with a `forward/backward` instruction ledger (`file.tx_log`), while exposing **only immutable snapshots** externally:
- **`sed` (Byte/Logical-Line Splice)**: Records `(path, off, drop_len, ins_bytes, pre_sha256, post_sha256)`. Backward op swaps `ins_bytes` with the deleted slice—or runs `unlink(path, post_sha256)` if `sed` created a brand-new file.
- **`rm` $\leftrightarrow$ `rm_restore`**: `rm` removes `path` from the snapshot manifest while keeping `pre_sha256` inside `file.blobs`. `rm_restore` enforces the mandatory precondition **`path` must currently be absent**, preventing an old undo from silently clobbering a newly created file at the same path.
- **`mv` & `mkdir` / `rmdir`**: Non-overwriting `mv(src, dst)` inverts to `mv(dst, src)`; `mkdir` and `rmdir` invert each other on empty directories.
- **`checkout_copy(snap_k)`**: Copies `snap_k`'s manifest pointer in $O(1)$ to spawn a fresh writable branch cursor.

### 2.2 `Tape`: Ultra-Lightweight `forward / backward` Instruction Stream
Because autoregressive `Tape` cells `@ seq_1 .. seq_n` are strictly append-only and never edited in place, `Tape` requires **zero inverse byte patches**:
- **Forward**: `append` / `send` advances `seq -> seq + 1`.
- **Backward (Prefix Transcription)**: Rewinding `Tape_old` to `@ seq_m` calls `create(preset_id) -> Tape_branch` and copies `read(Tape_old, 1..m)` into `Tape_branch` (optionally archiving `Tape_old`). Because `Preset` and messages `1..m` remain byte-identical, provider prompt KV caches hit without recomputation.

---

## 3. Automatic Halt Restore vs. Deliberate Human Time-Travel

### 3.1 Automatic Full-Line Halt + Snapshot Restore
Instead of attempting fragile partial causal-cone rollback across coupled modern toolchains, any `ReadSet` conflict, nominal tardy `OmissionSignal`, or $T_{\text{watchdog\_max}}$ breach triggers an immediate **Full-Line Halt**:
1. Drops buffered irreversible egress still inside $T_{\text{commit\_wait}}$;
2. Discards uncommitted local `OverlayFS` `upperdir`s or `Windows Shim` staging buffers;
3. Restores `Workplace` cursors cleanly to pre-step `base_snap_id`.

### 3.2 Honest Per-Page Time-Travel & Explicit Side-Effect Decoupling
Each of the three frontend pages exposes backtracking native to its own domain object:

| Screen | Domain Object | Backtracking Action | Side-Effect Boundary |
|---|---|---|---|
| **Page 1 (`Workplace`)** | `Filesystem` Snapshot | Scrubber `diff(snap_a, snap_b)` + `checkout_copy(snap_k)` | Pure spatial file state; does not rewrite `Tape` transcripts. |
| **Page 2 (`Session`)** | `Session` (`mental_flow`) + `Tape` | Rewind from turn `@ seq_m` via `Tape` prefix copy | **Explicitly decoupled user choice**:<br>1. *Rewind conversation only* (keep current `Workplace` files);<br>2. *Rewind conversation & `checkout_copy(snap_k)`*. |
| **Page 3 (`Workgraph / Trace`)** | Execution Trace / Revision *(Open)* | Compare snapshot-pinned trace runs (`Workflow` & `Experiment` open in [`../open/workflow_and_experiment.md`](../open/workflow_and_experiment.md)) | Pinned per run alongside `(input_snap_id, output_snap_id)`. |
