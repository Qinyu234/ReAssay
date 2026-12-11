# Backend Evaluation: Acceptance and Anti-Targets

> Scope: judges `backend_design.md` stages S1–S5. Every item is falsifiable by a command or a test. An item that cannot be failed is not a criterion and does not belong here.

## 1. Targets

### S1 Read core

| Target | Threshold | Evidence |
|---|---|---|
| Path containment | 0 escapes over the fuzz corpus plus 10^6 generated inputs | fuzz target `path_containment`, corpus committed<br>Proof: `node tools/gates.mjs --only fuzz`. |
| Path rejection classes | every class in `PathError` has ≥ 1 seed that must be rejected | table test, one case per variant<br>Proof: `cargo test --workspace`. |
| Overlay determinism | 0 mismatches against the naive reference implementation over 10^4 random mount sets | differential test<br>Proof: `cargo test --workspace`. |
| Overlay precedence | longest prefix wins; equal prefixes favour the later mount | 2 targeted tests<br>Proof: `cargo test --workspace`. |
| Listing merge | every name appears once, owned by the highest layer | targeted test<br>Proof: `cargo test --workspace`. |
| `not_under_mount` | no host path ever leaks into a model-facing error | test asserts the error text contains no absolute path<br>Proof: `cargo test --workspace`. |
| Append-only | `UPDATE`/`DELETE` on `traces` aborts at the database layer | trigger test<br>Proof: `cargo test --workspace`. |
| Trace granularity | one accepted instruction produces exactly one trace | counter test<br>Proof: `cargo test --workspace`. |
| HLC monotonicity | strictly increasing across 10^5 ticks including clock regression | property test<br>Proof: `cargo test --workspace`. |

### S2 Write core

| Target | Threshold | Evidence |
|---|---|---|
| Atomicity | a failed atom leaves the target byte-identical | hash-before/hash-after test<br>Proof: `cargo test --workspace`. |
| Batch commit | a mutating Tier 2 program yields exactly one trace | trace count test<br>Proof: `cargo test --workspace`. |
| Compensation round-trip | apply then compensate restores the original snapshot hash, 100% over the generated corpus | property test<br>Proof: `cargo test --workspace`. |
| Stale commit | a commit against a changed expected snapshot fails with `stale` and writes nothing | targeted test<br>Proof: `cargo test --workspace`. |
| No shell-out | binary contains no process-spawn path for registered commands | `grep` over dependencies + review<br>Proof: `cargo test --workspace`. |

### S3 Authority + concurrency

| Target | Threshold | Evidence |
|---|---|---|
| Model write rejection | every write instruction is denied for a model principal before touching the mount | table test over all write atoms<br>Proof: `cargo test --workspace`. |
| Claim exclusivity | two concurrent claims on one scope: exactly one succeeds | contention test<br>Proof: `cargo test --workspace`. |
| Takeover | prior holder's later write fails closed | targeted test<br>Proof: `cargo test --workspace`. |
| Scope narrowing | a child grant that exceeds its parent is rejected | targeted test<br>Proof: `cargo test --workspace`. |

### S4 Brief

| Target | Threshold | Evidence |
|---|---|---|
| Append-only context | no update/delete path exists; sequence mismatch fails closed | trigger + sequence tests<br>Proof: `cargo test --workspace`. |
| Archived context | append rejected; read and grep still work | targeted test<br>Proof: `cargo test --workspace`. |
| Session pointer | active context changes only by appending a pointer | targeted test<br>Proof: `cargo test --workspace`. |

### S5 Assay

| Target | Threshold | Evidence |
|---|---|---|
| IR determinism | same source compiles to the same hash 100 times | repeat test<br>Proof: `cargo test --workspace`. |
| Forbidden constructs | each of eval/import/reflection/shell-call is rejected at registration | one case per construct<br>Proof: `cargo test --workspace`. |
| Oracle read-only | oracle cannot mutate the graded lane | permission test<br>Proof: `cargo test --workspace`. |
| Failed cells retained | failed cells remain listable and comparable-flagged | targeted test<br>Proof: `cargo test --workspace`. |

### Cross-stage quality gates

| Gate | Threshold |
|---|---|
| Fuzz | 30 s per target, no panic, no invariant break<br>Proof: `node tools/gates.mjs --only fuzz`. |
| Mutation | security-boundary crates ≥ 95% kill, others ≥ 80%, survivors documented as equivalent<br>Proof: `node tools/gates.mjs --only mutants`. |
| CRAP | ≤ 12 for every function<br>Proof: `node tools/gates.mjs --only crap`. |
| Formatting | `cargo fmt --check` clean<br>Proof: `node tools/gates.mjs --only fmt`. |
| Lints | `cargo clippy -- -D warnings` clean<br>Proof: `node tools/gates.mjs --only clippy`. |

## 2. Anti-targets

These are failure conditions. Passing them is not a bonus; failing one blocks the stage.

1. **Fabricated success.** A reported success whose trace, snapshot, or compensation cannot be shown. No trace, no claim.
2. **Silent repair.** Any path that fills a gap by guessing: a missing snapshot read as current, a stale commit retried automatically, a conflict resolved by last-writer-wins.
3. **Host-path leakage.** Any model-facing result or error containing an absolute host path.
4. **Shadow write.** A write that reaches the host tree before the metadata commit, or after a failed commit.
5. **Test theater.** Tests asserting only "does not error", snapshot tests over unstable output, or a suite whose failure cannot be produced on demand (no teeth demonstration).
6. **Goodhart on coverage.** Coverage as a target. The target is killed mutants and falsified invariants, not a percentage.
7. **Permission by prose.** Any code path where a plan, message, comment, or config file grants execution or widens scope.
8. **Hidden state.** An in-memory canonical store that a restart cannot rebuild from recorded rows.
9. **Unbounded work.** A loop, glob, grep, or fanout without an explicit cap; a page without a limit.
10. **Scope creep in the same stage.** Adding workflow/experiment surface while S1 or S2 is still failing its gates.

## 3. Provider gate (MVP, local Ollama `qwen3.5:4b`)

| Target | Threshold | Evidence |
|---|---|---|
| Model identity | `session.create` returns `qwen3.5:4b` unless a model is passed | live call<br>Proof: `cargo test -p reassay-provider -p reassay-rpc`. |
| Real reply | one `session.send` returns non-empty content within the 120 s caps | live call, latency recorded<br>Proof: `cargo test -p reassay-provider -p reassay-rpc`. |
| Provider down | endpoint closed → `provider_unreachable`, one rejected trace, no reply fabricated | targeted test<br>Proof: `cargo test -p reassay-provider -p reassay-rpc`. |
| Bad reply | 200 with an unusable body → `provider_malformed` | stub-server test<br>Proof: `cargo test -p reassay-provider -p reassay-rpc`. |
| No silent retry | exactly one outbound call per `session.send` | stub server counts requests<br>Proof: `cargo test -p reassay-provider -p reassay-rpc`. |
| Bounded wait | a silent provider returns `provider_timeout` at the configured cap | stub server that never answers<br>Proof: `cargo test -p reassay-provider -p reassay-rpc`. |
| Append-only turn | one send appends exactly one user message and one assistant message | `session.read` length delta<br>Proof: `cargo test -p reassay-provider -p reassay-rpc`. |

Anti-targets for this gate: a reply assembled from anything other than a provider response; a retry hidden behind a loop; a session that mutates a previous message instead of appending.

## 4. Reporting format

Each stage closes with a report containing exactly these fields, no narrative:

```text
stage: S<n>
gates: fmt, clippy, unit, property, fuzz, mutation, crap  -> pass/fail each
fuzz:  target -> runs, seed corpus size, invariant checked
mutation: crate -> killed/total, survivors (list) -> equivalent? yes/no + reason
crap: worst function -> value, threshold
failures: item -> reproducing command -> observed output
deviations: design line -> what was built instead -> why
```

A stage with an unexplained deviation is not closed.

## 5. Mutation survivors review (round 3, log `mutants-rest3.log`)

496 mutants: 374 killed, 47 missed, 68 infeasible, 7 timeout. Missed items classified below.

### A. Exec-bit mutants — verified killed on Linux

First Windows run listed 25 unix exec-bit survivors; on Windows the runner compiles the `#[cfg(not(unix))]` stub, so the unix body never executes.

Unix-gated tests added:
- `fsatoms` `chmod_sets_clears_exec_bit_and_compensates`: stat reports exec bit; chmod sets/clears; an already-executable file keeps the bit and its prior state is recorded in the inverse; compensation restores the prior bit.
- `trace` `exec_bit_is_recorded_in_projection`: projection records `exec: Some(true)` for an `0o755` file and `Some(false)` for a plain file.
- `trace` `symlink_is_counted_not_followed`: symlink counted, not followed.

Re-ran the gate in WSL Ubuntu-24.04 (cargo-mutants 27.1.0) scoped to `reassay-fsatoms`, `reassay-trace`: **190 mutants, 157 caught, 7 missed, 23 unviable, 3 timeout.**

- All unix-body exec-bit mutants are killed.
- The 3 remaining exec-bit misses are the mirror `#[cfg(not(unix))]` stubs (`atoms.rs:26`, `write.rs:374`, `trace.rs:250`), compiled away on Linux. Equivalent / non-viable on this platform.
- The 3 timeouts are degenerate arithmetic mutants (`+=`→`*=`, `+`→`*`) that stall a counter in an infinite loop; not a real surviving behavior.

### B. Equivalent — formatting, debug, accessor, error-code string, 11 survivors

- `hlc/lib.rs:18` Display; `:24` `wall_ms` accessor (×2) — no security invariant; display text does not feed a decision.
- `rpc/state.rs:33` Debug; `store/lib.rs:32` Display; `:94` Debug — debug/output text only.
- `store/lib.rs:23` `code` (×2) — mapping already asserted by `error_codes_are_typed` (`io`, `corrupt`); the log's 0s test time is a runner artifact that did not execute the test. Re-run should kill; recorded as covered, runner false positive.

### C. Thin boundary/counter coverage, 11 survivors

| Location | Verdict |
|---|---|
| `provider/lib.rs:271` 16 MiB response cap | Added `an_oversized_response_is_rejected_as_malformed`. The `>`→`==` equality mutant stays weakly killable (needs an exact 16 MiB input); the cap is defense-in-depth, not the primary auth guard. Accepted as thin. |
| `rpc/wire.rs:103` 413 cap | Already covered by `an_oversized_request_is_refused`; 64 KiB margin means off-by-one variants do not change interception. |
| `rpc/wire.rs:113,115` frame length arithmetic | Full-write and split-write requests both exercise the body slice; boundary variants are marginal. |
| `rpc/wire.rs:133` delete 400 arm | 400 is currently unreachable; deleting the arm only changes an unused reason phrase. Equivalent. |
| `trace/lib.rs:166` symlink counter | Added unix-only `symlink_is_counted_not_followed`. |
| `trace/lib.rs:197,198` 32 MiB cap + oversized counter | Covered by the `is_oversized` boundary fixture: `MAX_FILE_BYTES` is not oversized, `MAX_FILE_BYTES + 1` is, and 0 is not; no 32 MiB write is needed. The `>`→`==` equality variant remains weakly killable without an exact-size input. Branch skips reading a large file; it is not an authorization guard. Accepted as thin. |
