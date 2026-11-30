# Cross-Cutting System: Concurrency, Locks, and Time Gates

> **Module Boundary**
> - **Owns**: System-wide concurrency control across vertical subagents, human edits, local `Boxfile` toolchains, and background compression—specifically Two-Phase `ReadSet`/`WriteSet` validation, HLC + Three-Tier Time Barriers, `Tape` single-writer leases, blob `FOR SHARE`/`SKIP LOCKED` locks, and `YieldedTool` async detach.
> - **Verified By**: [`../../spec/Spec_TimeGate.tla`](../../spec/Spec_TimeGate.tla), [`../../spec/Spec_SingleWriterTape.tla`](../../spec/Spec_SingleWriterTape.tla), [`../../spec/Spec_Storage.tla`](../../spec/Spec_Storage.tla).

---

## 1. Local Bounded Concurrency & Four Non-Blocking Protocols

Phase 1 runs entirely on the **local host**: heavy `Boxfile` toolchains execute under a bounded local worker semaphore (trading parallel speed for zero cloud/VM complexity), while database transactions never remain open across `30s–120s` LLM calls or local builds:

| Resource | Contention Pattern | Protocol | Conflict / Timeout Outcome |
|---|---|---|---|
| **`Filesystem` Snapshots** | Concurrent vertical subagents and human cursor/paste edits | Two-Phase Short SQL Transactions + FDB/SSI `ReadSet ∩ WriteSet` check | Full-line halt + clean snapshot restore (`ErrReadConflict`). |
| **`Tape` Sequence Cells** | Multi-principal turn taking (`Human`, `Scheduler`, `Enumerator`, `Tool`) | Per-`(tape_id, expected_seq)` single-writer lease | Immediate fast fail (`ErrStale` / `ErrLeaseMismatch`). |
| **CAS `file.blobs` Compression** | Foreground `cat` readers vs. background `zstd` hot/cold workers | Reader `SELECT ... FOR SHARE` vs. Worker `FOR UPDATE SKIP LOCKED` | Zero blocking: tier worker skips active blobs and retries next sweep. |
| **Long Local Builds / Verifiers** | Slow local `cargo test`, `pytest`, or `lake build` runs | Async detach onto `PendingToolGate` (`YieldedTool`) | Zero idle wait: session parks cleanly while other ready branches proceed. |

---

## 2. Two-Phase Short SQL Transactions (`ReadSet` / `WriteSet`)

1. **Phase 1 — Read Probe Transaction**: Executes `cat` / `ls` / `grep` / `diff` (or human buffer open) against `base_snap_id`, records `(tx_id, wp_id, base_snap_id, read_set_hashes)` in `run.staged_reads`, and commits immediately.
2. **Lock-Free Execution**: Runs external `Tape.send`, local `Boxfile` sandboxed toolchains, or `reassay_shim` scripts with zero open SQL locks.
3. **Phase 2 — `SERIALIZABLE` Commit Transaction**: Checks all `file.tx_log` entries committed on `wp_id` strictly after `base_snap_id`. If `Union(committed_write_sets) ∩ read_set_hashes = ∅`, commits `WriteSet` and advances head; otherwise aborts and triggers full-line halt (preventing **Write Skew**).

---

## 3. HLC and Three-Tier Time-Gate Protocol

- **Hybrid Logical Clock `HLC(wall_ms, counter, node_id)`**: Stamps monotonic causal order across `tx_log`, `tape.events`, `snap_trees`, and `last_accessed_hlc` immune to wall-clock rollback.
- **OS Monotonic Clock (`CLOCK_MONOTONIC`)**: Governs the three-tier barrier:
  $$T_{\text{delivery\_exp}} < T_{\text{commit\_wait}} < T_{\text{watchdog\_max}}$$
  1. **Expected Delivery Window ($T_{\text{delivery\_exp}} \ge 100\text{ms}$)**: Messages missing $T_{\text{delivery\_exp}}$ become explicit **`OmissionSignal`**s rather than merging out of order.
  2. **In-Process Hiccup Meter**: Distinguishes host OS/GC/`fsync` global timer stalls (soft warning) from single-path tardy faults (hard halt).
  3. **Irreversible Commit Barrier ($T_{\text{commit\_wait}} \ge T_{\text{delivery\_exp}} + \varepsilon_{\text{check}}$)**: Buffers irreversible `Tape.send` egress until upstream conflict/omission checks settle.
  4. **Watchdog Ceiling ($T_{\text{watchdog\_max}}$)**: Terminates wedged steps cleanly.
