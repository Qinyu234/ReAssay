# Evidence, plans, and the run entry point (04 continued)

Updated 2026-11-14. Continues [`04-implementation-notes.md`](../archive/04-implementation-notes.md).

**14. `grep`'s "global" is the currently visible world, not the full history.**
Search looks only at the currently visible snapshot and does not flatten historical versions; do not build a separate history index for "global". Object-store search goes through `objects-grep` (content-addressed blobs), a separate facet from world `grep`.

**15. A bad line = `Step::Unsupported`, not a parse error.**
During parsing, only structural errors `Err` (unclosed `if`, stray `fi`); unknown verbs degrade to `Unsupported { line, command, reason }`, execution stops only when it reaches them and writes a denial, and prior steps stay in the chain. `parse(...)` returns `Ok` for unknown verbs; do not assert `is_err()`; judge by `report.ok`/`stopped_at`.

**17. plan retains only matching and attribution; decision events are no longer written.**
`decision` events once entered the chain and are no longer written ([`plan.rs`](../../src/plan.rs) does syntax matching only: `ordinal/path/verb/argv`). `reassay verify` still prints `decisions=`, but that is a counter left over from decoding old chains; new chains always show 0.

`if` branches, `sed` hits, and `grep` hits all **do not** need recording: the condition is a pure function of the world, and the world at instruction k can be rebuilt from the chain (the correction in [`0039`](../adr/0039-decision-points-in-chain.md)). plan now serves only two purposes: attribution of `ordinal/path → atom call id`, and the join with seq when assembling tables.

The execution entry point must still go through `run_planned`; do not use bare `machine::run`: `run_planned` allocates the `call_id` and hands it to `PlanMap`.

**18. Reads also enter the chain (`read/1`); outside the protected part only events are recorded.**
`cat/head/tail/wc/ls/grep/glob/find` write `read/1`: `{what}\t{digest16}\t{length}`; only the digest is recorded, not bytes. `diff` writes one row for each of its two operands. Build outputs, caches, and dependency trees are on disk but do not enter protected content—they are not the protected part, and `verify` does not look at them; one `external` event is enough ([`06`](06-tools.md)).

**19. Running a script is an escape hatch: scan the file first, then decide whether to spawn.**
`python FILE`/`node FILE`/`uv run … python FILE` are a gated surface, but scripts can start arbitrary processes; before running, statically scan for process-escape APIs, and on a hit refuse and write a denial. The scan is a denylist, not a sandbox: `getattr`/string concatenation can bypass it; the real boundary is still the process sandbox.

Known gap: only forms that **can name that file** are scanned. `node --test` and `uv run pytest` discover files themselves, so they cannot be scanned; these forms are currently blocked by the admission table (script paths only), not by scanning.

**20. Snapshots and instruction streams can coexist; gaps are explicit.**
A segment of the chain with no instruction records but with a snapshot is not an error, and no guessed records are backfilled. `verify` performs strict equality only over **recorded** intervals; at a gap the output explicitly says "this segment has no instruction records, only a snapshot"—a reminder, not pretending continuity. A snapshot is compensation, not an inverse instruction—it does not participate in per-instruction pairing.

**21. The inverse is not always preset: complete inverse, compensation, snapshot, three tiers.**
- **Complete inverse**: the one instruction computed from the pre-image (`rm` → remove the hidden marker; `echo >` → write the original bytes back). Holds only when the side effect is simple.
- **Compensation**: computed at undo time; the cost may be lower or more reliable than presetting an inverse instruction. **String replacement is the typical case**: the inverse of `s/a/b/` is **not** `s/b/a/`—pre-existing `b`s would be changed too. Only backfill the pre-image bytes of the affected interval; do not perform reverse substitution. `sed -i` already works this way.
- **Snapshot**: roll the whole segment back to a snapshot point, for cases where even compensation cannot be computed.

Compensation is not the same as a snapshot: **most instructions can determine an affected interval** (which file, which lines), and the inverse is found in that interval and backfilled in that interval. Line-level finds lines, file-level finds files; only when even the interval cannot be determined does it fall back to a snapshot.

Criterion: the more complex the side effect, the less one should expect a single preset inverse instruction to cover it. Rather record the pre-image, or fall back to a snapshot. Conversely, only operations with "no complex side effects at all" qualify for per-instruction complete inverse—which is also why `sed -i` lands as line-level `sed_subst` instead of a whole-file write.

**22. Tests in five layers, each with its own job.**
Unit tests give examples (readable, usable as documentation); `tests/workflows.rs` runs a multi-step script that would really be written (build a tree, conditionals, `tee`, undo, whole-chain replay)—this is the "complex business logic" in the default gate; `tests/hostile.rs` attacks the same surface with hostile input (`..`, absolute paths, symlinks, `;`/`$(`/backtick/bare `&`, unauthorized tools, overlong paths), each line only requiring **refusal with protected content unchanged**; `tests/property.rs` gives invariants (fixed-seed PRNG, failures print seed and input, reproducible; the generator must also self-check "neither accepts everything nor refuses everything", otherwise a degenerate sample means no test); `tests/doc_code.rs` turns documentation promises into assertions (instruction table ↔ `surface_verbs()` ↔ `parse`, git table ↔ `classify_git`, links and ADR numbers); mutation testing checks "whether the assertions really assert"—only surviving mutants expose gaps. Two sets: `scripts/mutants.ps1` uses cargo-mutants over eight targets (seven pure-function modules + `src/kernel/*.rs`; slow, `check.ps1 -Mutants`), and `scripts/mutate.ps1` is the handful of targeted ones in CI (anchors are single-line source text because the source is CRLF; each mutant has a 240-second wall-clock cap, and hanging counts as caught).

The three 4032-step Euler6 cases no longer enter the default gate: they cover the frozen `account.rs`, take a hundred seconds each, and do not touch the changed surface (FS verbs, lexing, chain) at all. They stay in `check.ps1 -Slow` as the manual setting for "deterministic load".

Mutant survival must be **judged once**: most are missing tests, a few are equivalent mutants (code changed, behavior unchanged). The three "replace `^` with `|`" cases in `src/sha256.rs` are the latter—bitwise OR and XOR agree on non-overlapping items, as noted in the source comment; do not add a test that can never go red.

Coverage and CRAP (`scripts/crap.ps1`, function-level, data source `cargo llvm-cov --json`) are **used only for ordering**; CI does not go red because of them: low-coverage `match` branches are often intentionally refused paths, and splitting functions is better than adding tests. What must be blocked is the **coverage floor** (85% lines) and the thing that must not appear below: **functions that are both complex and almost untested**—`C >= 6` and region coverage `< 50%`; only `crap.ps1 -Fail` treats that as a failure.

**23. Ideal execution time = each instruction's start HLC; only after-the-fact correction.**
The log is truth and the FS is a cache (see [`adr/0025`](../adr/0025-append-only-log-epov.md) and [`0043`](../adr/0043-reversibility-model-boundary.md)), but time is not in the chain—the same world must not be incomparable twice because of different wall clocks. So define a **canonical timeline**: each atom call's ideal instant defaults to its **start HLC**, and the canonical order = ascending τ, with ties on the same τ broken by seq.

Actual execution time may drift and need not match the ideal; **only after-the-fact correction is expected**—after the run, recompute on the canonical axis "what order this should have been, which pairs were originally commutative", rather than forcing synchronization during execution.

Reserved: there is a class of concurrency correctness that can only be defined by time **intervals** (a call is valid within `[start, end]`; conflict is only discussed when two intervals overlap). Interval endpoints also take HLC, and `end` may be missing (long-running/unfinished calls). Only the place is reserved now, not the decision implemented: first fix "ideal instant = start HLC", and add interval decisions on the same axis later; do not set up another time system.

**24. Network and interface: one grant + one event per call; refusals also leave a trace.**
`curl` is the sole exit for network and accepts only a read-only subset (GET/HEAD, exactly one http/https URL); it requires `Capability::Net`; each call records one `external` event (target, 16-digit digest, length) and does not record content. `start URL` hands the URL to the default browser: requires `Exec`, records one `ui/open` event, writes no protected content; **when the target is an external host it also needs `Net`** (that is the same outbound act, the same gate as `curl`); loopback (local development) does not count as outbound. A capability gate refusal likewise writes a denial—a silent refusal would make people reading the log think the script did nothing.
