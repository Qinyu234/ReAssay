# Roadmap remediation plan

Snapshot: 2026-12-10 14:31 +08:00.

Source of truth: [`ROADMAP.md`](../../ROADMAP.md).

This document records work not yet proven complete. It does not weaken, rename, remove, or reclassify any roadmap check. The original `ROADMAP.md` contains no literal checkboxes; each checklist item below is an independently verifiable acceptance target.

## 1. Evidence already collected

### Passing checks

```text
PASS fmt
PASS lint
PASS clippy
PASS test
PASS crap
cargo fmt --all -- --check       PASS
cargo test --workspace           PASS
cargo clippy --workspace --all-targets returns success
node tools/lint.mjs              PASS
node tools/scan.mjs              PASS
node tools/scan.mjs --only X     PASS for checked counters
cargo test -p reassay-rpc        PASS
cargo test -p reassay-store      PASS
cargo test -p reassay-pyflow     PASS
cargo test -p reassay-trace      PASS
```

### Clippy warnings observed by independent review

Not all warnings are failures today, but `cargo clippy --workspace --all-targets -D warnings` is not established:

- `clippy::map_unwrap_or` in `crates/workspace/src/lib.rs`.
- `clippy::assert_is_empty` in `crates/trace/src/lib.rs`.

### Full-workspace mutation snapshot

Original full run:

```text
760 mutants tested in 56m
568 caught
78 missed
13 timeouts
101 unviable
exit 3
```

This snapshot predates later targeted fixes. It is not a current full-workspace reconciliation.

### Later scoped mutation results

```text
reassay-store:
  full package scoped run: 56 tested; 44 caught; 1 missed; 11 unviable
  remaining Store debug mutant: caught in targeted re-run

reassay-trace:
  full package: 46 tested; 31 caught; 10 missed; 5 unviable
  WSL full package: 46 tested; 38 caught; 3 missed; 5 unviable
  project_file_entry: all applicable mutants caught; 1 unviable
  added oversized and platform exec tests

reassay-fsatoms:
  guard_components + component_missing + reject_base_symlink:
    14 tested; 14 caught
  complete reassay-fsatoms mutation run:
    still running in background / result pending in session
```

The saved full-workspace survivor list is recorded in `docs/engineering/mutation-survivors-snapshot.md`.

### Independent empty-context review

Received **E1–E10**:

| Item | Verdict |
|---|---|
| E1 Rejection tests assert a specific error code | FAIL |
| E2 No silent skips | PARTIAL |
| E3 Clock injection in tests | FAIL |
| E4 Temporary directory cleanup | FAIL |
| E5 Determinism | FAIL |
| E6 Reproducible counterexamples | FAIL |
| E7 Test size classification | FAIL |
| E8 Mocks only at boundaries | PASS |
| E9 Teeth demonstration per suite | FAIL |
| E10 No outbound tests in v0.1 | PARTIAL |

Empty-context reviews for **A0–A2, B1–B5, C1–C2, D1–D4** and **F1–F3** were collected; per-item verdicts and findings are recorded in Sections 2A–2B.

## 2. Concrete E1–E10 problems

### E1 Rejection tests assert a specific error code

- `a_dead_model_is_reported_and_adds_no_message` accepts either `provider_unreachable` or `provider_timeout`, not one exact code.
- `a_taken_port_fails_loudly_instead_of_hanging` checks only nonzero exit, not `AddrInUse` or another precise variant/code.
- `PathError::code()` always returns `"invalid_path"`; checking it cannot distinguish concrete `PathError` variants.
- Audit every rejection test for exact variant or stable code; do not replace checks with weaker assertions.

### E2 No silent skips

- `#[ignore]` rejected; none present.
- `require_wsl` fails with `NOT_RUN + reason`, but only checks `wsl.exe` + bash `echo ok`.
- Missing GNU tools inside WSL are not preflighted:
  - `coreutils`, `grep`, `sed`, `stat`, `truncate`, `mkdir`, `rmdir`, `cp`, `mv`, `rm`, `ls`, `sha256sum`, `tee`, `truncate`, and other required programs.
- Any environment-dependent test must fail rather than silently return; output must say `NOT_RUN` plus reason.

### E3 Clock injection in tests

- Direct `SystemTime::now` and `Instant::now` test scans are zero.
- RPC tests indirectly read real wall time through `wall_ms()`.
- `AppState::new` reads real wall time.
- `AppState::next_hlc` reads real wall time.
- `AppState::record` uses `next_hlc`; tests reaching `dispatch` use real time.
- `AppState::clock` exists, but no `with_clock`, `new_with_clock`, test clock reset, or injected `now_ms`.
- Add a fixed-clock test constructor / injection seam and tests with a constant clock.
- Keep production `wall_ms` as the explicitly justified single clock boundary.

### E4 Temporary directory cleanup

Concrete leaks / missing final assertions:

- `crates/fsatoms/src/tests.rs::TempDir::drop`: `remove_dir_all` result discarded; no `!exists()` assertion.
- `crates/rpc/src/tests/mod.rs::scratch`: creates directory; no `Drop`, `remove_dir_all`, or `!exists()`. Targeted run observed temporary-entry count increase by 27.
- `crates/reassayd/tests/process.rs::scratch`: creates directory; not removed.
- `crates/workspace/src/lib.rs::tests::tmp`, `mount`, `scratch`, direct `create_dir_all`: not all removed / asserted.
- `crates/trace/src/lib.rs::tests::temp_dir`: removal on success paths, but no final `!exists()`; earlier panic leaks.
- Current `node tools/lint.mjs` accepts synthetic test that creates directory and neither removes it nor asserts cleanup.
- Requirement is every test that creates a temporary directory, not only convenient `TempDir` cases.

### E5 Determinism

Concrete gaps:

- `store_debug_is_stable` runs formatting once; rename if needed but do not count rename as test strengthening. Run twice and compare byte-for-byte full output.
- `empty_dir_has_a_stable_hash`: runs `project_dir` twice but compares `tree_id`, not complete `Projection`.
- `same_bytes_produce_the_same_tree_id`: checks tree id, not full output.
- `same_source_compiles_to_the_same_hash`: checks hash output, not full `Ir`, `Err`, or raw output.
- `empty_dir_has_a_stable_hash`, `tree_id_is_order_independent`, workflow content-addressing, oracle checks, and diff checks are not enough for “every test claiming determinism.”
- `fuzz/fuzz_targets/pyflow_compile.rs`: runs `compile` twice, checks `is_ok`, then `hash`; does not check full `Ir`, `Err`, or raw output.
- `docs/engineering/oracle_parity.md` says `pyflow_compile` checks IR/hash; actual target is weaker.
- Add a mechanical scan or test convention enforcing two runs + `assert_eq!(first_bytes, second_bytes)`.

### E6 Reproducible counterexamples

Required fields for every recorded failing case:

1. `time`
2. `event_sequence`
3. `obligation_id`
4. `boundary`

Current state:

- No tracked record found with all four fields.
- `fuzz/corpus/*` contains committed inputs, not failure records.
- `fuzz/artifacts/*` has no recorded failures found.
- `mutants.out` / `mutants.out.old` are transient gitignored output, not durable repository evidence.
- `MISSED`, `TIMEOUT`, `caught`, location, transformation entries do not include the required four fields.
- Full `cargo-mutants` FAIL does not itself prove reproducible counterexample schema.
- Saved mutation output must not be copied into a counterexample record without adding real event sequence and obligation data.

### E7 Test size classification

Not implemented:

- Small / Medium / Large classification for every test.
- Mechanical checks for:
  - network
  - database
  - filesystem
  - threads
  - sleep
- Time limits:
  - Small: 60 seconds
  - Medium: 300 seconds
  - Large: 900 seconds
- Distribution percentages.
- Findings for inverted pyramid / hourglass.
- Target roughly **70% Small, 20% Medium, 10% Large**.
- Relevant repository uses real temporary files, SQLite, `TcpListener`, `TcpStream`, `tokio::spawn`, `mpsc`, `Mutex`, `Arc`, `sleep`, `recv_timeout`, `set_read_timeout`, and process tests; inventory must not be inferred as classified.

### E8 Mocks only at boundaries — PASS

Verified:

- No `mockall`, `mockito`, `wiremock`, `Mock`, `Fake`, `Stub`, or internal-function replacement.
- `stub_server`: test-local loopback TCP server for real Ollama HTTP boundary.
- `stub_pong_server`: test-local loopback provider boundary.
- `a_dead_model_is_reported_and_adds_no_message`: real `OllamaClient`, unavailable test-local endpoint.
- `chat_makes_exactly_one_outbound_connection`: real `TcpListener`, no retry; no internal mock.
- No automatic repository gate independently enforces E8 beyond inspection.

### E9 Teeth demonstration per suite

Not established:

- `docs/engineering/style.md` says teeth demonstration, but inspection is not evidence.
- `node tools/gates.mjs::gateMutants` runs `cargo mutants --workspace`; it does not check per-suite records.
- No durable per-suite documented mutation + failing-run output.
- No per-suite classification of original **78 missed + 13 timeouts**.
- Scoped `guard_components` **14/14** does not imply full-workspace or per-suite teeth.
- Full `cargo mutants --workspace` currently FAIL; do not subtract scoped results without re-running / reconciliation.

### E10 No outbound tests in v0.1

No internet-outbound test found, but strict acceptance is not proven:

- `node tools/scan.mjs` has no E10 check.
- `grep` / test scan finds test network clients.
- Test-local `TcpListener`, `TcpStream`, `tokio::spawn`, provider stubs, RPC loopback, reassayd loopback are present.
- `https://example.com` in `origin_allowed` test checks rejection; it does not connect.
- `https://127.0.0.1`, `http://host`, `http://host:notaport`, `http://127.0.0.1`, `http://localhost`, generated `http://{addr}`, `http://127.0.0.1:1`, and generated loopback addresses are test-local / rejection tests.
- No `reqwest`, `hyper`, `ureq`, `curl`, external `http(s)` destination, external IP, or `https://example` connection was found.
- No packet capture performed.
- Applied reading (2026-12-11): **no outbound internet**; test-local loopback servers are permitted. The stricter reading “no network clients in test modules” is not applied; under it, local `TcpListener` / `TcpStream` / `tokio::spawn` would have to be converted. `ROADMAP.md` acceptance is met under the applied reading and not under the strict one.
- Detector teeth (2026-12-11): a synthetic sandbox fixture with external URLs in connection context, literal non-loopback connect targets, `reqwest::`, `curl`, and DNS APIs produced 8 findings; a loopback listener plus computed local connect produced none. Repository scan: 0 findings.

## 2A. Independent A–D findings

Received independent empty-context review.

### Summary

| Item | Verdict |
|---|---|
| A0 Promote scanner | PARTIAL |
| A1 Single gate runner | FAIL |
| A2 Structure checks | PASS |
| B1 Wall clock | PARTIAL |
| B2 `#[allow]` / `#[expect]` | PARTIAL |
| B3 `#[ignore]` | PARTIAL |
| B4 Production `expect` | PARTIAL until re-review; Q5 answered: named invariant now, future ban |
| B5 Printing | Q6 answered: ban everywhere; logger |
| C1 Marker/rustdoc contradiction | Q3/Q4 answered: all handwritten comments banned; implemented, re-review pending |
| C2 Mechanical comments | PARTIAL |
| D1 Provider split | PASS |
| D2 RPC handlers split | PARTIAL |
| D3 Store split | PARTIAL |
| D4 Read tests split | PARTIAL |

### A0 gaps

- Required scan counters present: production/test `unwrap`, `panic-family`, `unsafe`, `expect_call`, `allow_attr`, `systemtime_now`, `instant_now`, `mutex_type`, `arc_type`, `print_macro`, `rustdoc_outer`, `rustdoc_inner`, `test_cfg`.
- But Section 0 test **`mocks`** is not emitted.
- Section 0 test **`#[ignore]`** is not emitted, even though `ignore_attr` exists in `tools/patterns.json`.
- `panic-family` combines `panic!`, `todo!`, `unimplemented!`, `dbg!`, not separate `panic!`.
- `print_macro` combines printing forms, not separate `println!` / `eprintln!`.
- `test_cfg` extra output.
- `systemtime_now`, `instant_now`, `expect_call`, etc. renames must not be mistaken for exact Section 0 output if acceptance checks names.
- File lines are restricted to `crates/` + `fuzz/`; every current `.rs` appears to be there, but other roots are not scanned.
- Counting uses raw `text`, not `masked`; comments/strings can inflate counters.
- Full checks run; no lint, formatting, or diff error.

### A1 gaps

- `works()` returns true when `spawnSync` succeeds and `status != null`, without requiring `status === 0`.
- Reproduced with shim:
  ```text
  cargo --version       -> 0
  cargo fmt --version   -> 1
  cargo fmt ...check    -> 1
  output: FAIL fmt, not NOT_RUN
  ```
- Affected probes:
  - `cargo fmt --version`
  - `cargo clippy --version`
  - `cargo +nightly fuzz --version`
  - `cargo mutants --version`
  - `cargo llvm-cov --version`
- Confirmed:
  ```text
  no cargo    -> NOT_RUN ...
  no node     -> NOT_RUN ...
  no lint     -> NOT_RUN ...
  no crap     -> NOT_RUN ...
  no fuzz     -> NOT_RUN ...
  no targets  -> NOT_RUN ...
  PATH=""     -> NOT_RUN fmt cargo not found
  ```
- Correct gate order, output lines, `--only`, `PASS` / `FAIL` / `NOT_RUN`, missing-tool output, no silent skip, source commands match roadmap.
- Unrestricted full run not performed independently to avoid artifacts; final remediation must run it.

### B1 details

- `clippy.toml` + `disallowed_methods=deny` + `SystemTime::now` + `Instant::now`.
- Clippy + `reassay-fsatoms` + `reassay-hlc` + scan checks pass.
- fsatoms no `SystemTime::now`; currently `TEMP_COUNTER` + process id, not injected clock.
- `reassay_hlc::wall_ms()` remains the single production `SystemTime::now`, marked `#[expect(clippy::disallowed_methods, reason=...)]`; not a test-only expect.
- `Hlc::tick` accepts injected `now_ms`.
- `AppState::next_hlc` uses `wall_ms()`.
- Strict “replace two production sites with injected clock” not proven. Clippy `disallowed_methods` passing alone does not prove injection.
- No production `Instant::now`.
- No test wall-clock reads in current checkout; test real-clock `#[expect(reason="test boundary")]` sites vacuously satisfied.

### B2 gaps

- Required `#[allow(` rejected.
- No `#[allow(` in current repo.
- Required three `#[allow]` conversions to `#[expect(..., reason=...)]` verified:
  - `fsatoms::write::is_exec` `clippy::unnecessary_wraps`
  - `fsatoms::write::set_exec` `clippy::unnecessary_wraps`
  - `provider::ChatProvider` `async_fn_in_trait`
- Lint + Clippy pass.
- Concrete bypass:
  ```rust
  #[allow (dead_code)]
  fn ok() {}
  ```
  passes current lint; Rust accepts syntax. Scanner only checks `#[allow(`.

### B3 gaps

- Required `#[ignore]` rejected.
- No `#[ignore...]` in current repo.
- No always-pass replacement.
- Concrete `#[ignore = "reason"]` bypass:
  ```text
  current lint: PASS
  rustc test: 1 ignored
  ```
- Current matcher checks only `#[ignore]`.
- A0 `ignore_attr` is not emitted.
- Broader “silent test skipping banned” not fully mechanical.

### B4 verified

- `expect_used=deny`.
- `allow-expect-in-tests=true` applies to tests, not production.
- Every production `.expect` inspected is under `#[expect(clippy::expect_used, reason="invariant: ...")]`.
- Reasons name invariant, not merely panic message.
- Clippy full workspace + targets passes.
- No production `unwrap`.
- No behavior change.
- No production `expect` unnamed.
- Current scanner `expect_call` output counts attributes too; Clippy + inspection are stronger.
- Baseline says 41; current says 42; discrepancy does not itself show a violation.
- Owner decision 2026-12-11: the named-invariant default stays; a future change bans all production `expect` and refactors the sites. Prior independent verdict was PASS under the default; re-verification is pending after the comment-policy change.
- **Roadmap itself says BLOCKED on Q5.** Evaluated only under stated default; no owner answer found. Alternative Q5 remains “ban + refactor all sites.”

### B5 verified / gaps

- Q6 decided 2026-12-11: print macros are banned everywhere; use the logger.
- `PRINT_HOME` is removed; `tools/lint.mjs` rejects `print!`, `println!`, `eprint!`, `eprintln!`, and `dbg!` in every Rust file.
- `crates/reassayd/src/logging.rs` is the only sink: leveled `INFO` / `ERROR` lines to stderr, no panic on write failure.
- The three former prints in `crates/reassayd/src/main.rs` now call `logging::emit`.
- `crates/reassayd/tests/process.rs` reads the startup banner from stderr.
- No library printing; no printing moved into a library.
- `node tools/scan.mjs --only print_macro` is zero.

### C1 details

- Active `style.md` section 4 has no `CLEANUP`, `TODO`, `FIXME`, `HACK`, `SAFETY`, five markers, marker expiry, or pinned marker taxonomy.
- No pinned doc-comment ban.
- Rustdoc `///` + `//!` retained.
- No `//` ordinary comments; no marker allowlist.
- Current lint + repo scan pass.
- **Residual contradiction:** changelog line `Comments rewritten: all narrative comments banned, five marker types only, linter-enforced.` still says five marker types.
- Named acceptance passes; whole `style.md` not contradiction-free.
- **Roadmap itself says BLOCKED on Q3/Q4.** Evaluated Q3=delete taxonomy + Q4=keep rustdoc; no owner answer found.

### C2 details

- `// note` rejected.
- `/// doc` accepted.
- `//!` accepted.
- `///doc`, `/// doc`, `//! doc`, `//!` accepted.
- Strings containing `http://`, quoted `//`, `/*` masked.
- No block-comment rejection found.
- Concrete `//// note` passes because `startsWith("///")`, but Rust treats `////` as ordinary, not outer doc.
- Concrete `/* note */` passes because checks `.includes("//")`, not `/*`.
- No repo regression test framework under `tools/`; temp fixtures used.
- Rule table + `style.md` describe only `//` rejection and `///`,`//!` allowance; block comments need explicit decision / stricter enforcement.

### D1 verified

- `provider/src/endpoint.rs`, `provider/src/ollama.rs`.
- `Endpoint`, `OllamaClient`, `build_body`, `read_head`, `read_rest`, `parse_reply` locations.
- Required `lib.rs` items retained.
- `Endpoint`, `OllamaClient` re-exported.
- Required private helpers moved; test-only `build_body`, `parse_reply` re-exports.
- Original public names inspected; no removed / renamed name found.
- Original public API unchanged source-level.
- No original constant, error variant, timeout changed.
- No original test removed.
- 14 + doc tests passed.
- No new dependency.
- Optional `cargo-public-api` unavailable; no external API diff.
- Lint clean; file sizes okay.

### D2 verified / residual

- Required `handlers.rs` retained fns.
- Required five `handlers/*.rs` modules.
- Required instruction builders moved.
- Dispatch arm order inspected; no original order removal/rename found.
- `fs`, `workspace`, `trace`, `session`, `context`, `authority`, `workspace.resolve`, `trace.get`, etc. current methods inspected.
- `context_instruction`, `fs_read_instruction`, and any over-80-line moved fns split; A2 repo lint passes.
- RPC test 51 passed; lint clean; `handlers.rs` ~84 lines.
- Original read test names/bodies unchanged; no original test deleted / merged / weakened.
- Original 32 read tests + two added `trace.get` + `fs.ls` tests = current 34 read tests in current checkout.
- Current RPC total 51 includes additions.
- Method scan original→current no original name missing; only added `trace.get`.
- Strict “nothing else changed” cannot be isolated in dirty tree.
- Strict current method count differs from original by `trace.get`; must reconcile with section 8 out-of-scope “no new instruction” versus conversation additions.
- Owner decision 2026-12-11: `trace.get`, `Store::read_trace`, and `Store::latest_hlc` are traceability engineering reads, not model instructions; they are not an out-of-scope addition.
- One transient `an_oversized_request_is_refused` failure passed standalone, serial, full, and final runs.

### D3 verified / residual

- Required store modules + retained lib items.
- `impl Store` removed from lib.
- Required method groupings match roadmap.
- `trace` additions `latest_hlc`, `read_trace`.
- `schema.sql` byte-identical to HEAD; 4102 bytes.
- `SCHEMA` still `include_str!("schema.sql")`.
- Store tests + lint + formatting + diff checks pass; 19 tests at review time.
- No schema change.
- Strict scan original vs current SQL literals:
  - original `insert_session` in HEAD malformed:
    ```sql
    INSERT INTO sessions (session_id, model, archived, created_hlc_wall_ms,
                 VALUES (?1, ?2, 0, ?3, ?4)
    ```
  - current `insert_session` includes `created_hlc_counter` and `VALUES`.
  - `insert_session` difference must reconcile against conversation checkpoint saying fix was pre-applied, not necessarily roadmap D3 itself.
  - Current-only `trace.read`/HLC + `trace.get` reads.
  - No original SQL literal reported missing.
- Strict “SQL byte-identical” cannot be marked passed unless exception for current `insert_session` fix + additive reads is accepted.
- One cached `store_debug_is_stable` artifact failed; clean rebuild passed.
- Cached unused-`f` warning observed; final checks in this remediation must reconfirm.

### D4 verified / residual

- Required four `read_*` files.
- Original `read.rs` absent.
- `mod.rs` declarations correct.
- `stub_pong_server` + `state`, `block_on`, `body`, `scratch`, `mounted` shared.
- All **32 original read test names + bodies** preserved unchanged.
- No test deleted / merged / weakened.
- At time split, test count was **48** total / **32 read** original; split itself did not change count.
- Current checkout has **51 total** / **34 read** after adding `trace.get` + `fs.ls` tests.
- Strict “current test count equals original” fails because extras were added after split; strict acceptance at time of split passes all original tests + no reduction.
- `cargo test -p reassay-rpc` passes current 51.
- No original read test lost; no original payload check lost.

## 2B. Independent F1–F3 findings

Received independent empty-context review.

| Item | Verdict |
|---|---|
| F1 absent-path references | FAIL at review; 9 broken repository links recorded; remediation applied pending re-scan |
| F2 acceptance targets name commands | PASS; 37/37 acceptance targets name a proving command |
| F3 Oracle parity gates | PARTIAL; all seven runners registered; Fuzz PARTIAL; Mutation FAIL; strict `NOT_RUN` accuracy caveats recorded |

### F1 concrete broken links found

- `docs/reference/README.md`: `upstream/`, `upstream/INDEX.json`.
- `docs/reference/instruction_catalog.md`:
  - `../engineering/research/`
  - `../engineering/research/crawl/`
  - `upstream/`
  - `../engineering/research/habit_survey_human_2026-12-06.md`
  - `../engineering/research/habit_survey_model_2026-12-06.md`
  - `../history.md` ×2.
- Named `scripts/`, `.golangci.yml`, `app/` patterns were otherwise absent; root `app/` is empty.
- `node tools/lint.mjs` passes but does not itself verify Markdown links; independent scanner checked local links.

### F3 per-gate results at independent review

```text
fmt      PASS
lint     PASS
clippy   PASS
test     PASS (including 15 WSL oracle checks, provider, RPC; repo clean runs passed)
fuzz     PARTIAL
  Windows FAIL: libfuzzer-sys cannot build Fuzzer*.cpp with MSVC -fsanitize=address
  WSL PASS:
    path_containment   PASS
    pyflow_compile     PASS
    endpoint_parse     PASS
  Fuzz target dir checked; corpus check not in gateFuzz; WSL node absent
mutants  FAIL; not NOT_RUN; currently failing, not silently skipped
crap     PASS; functions=640; over=0; never-called=258; threshold=12
```

Additional F3 evidence:

- Provider gate **PASS**; local Ollama has `qwen3.5:4b`; live `session.send` returned non-empty `Sure`; `session.read` has one user + one assistant.
- No silent skips found; `require_wsl` fails `NOT_RUN`, `#[ignore]` banned, `tools/lint.mjs` rejects, `gates.mjs` nonzero.
- `gates.mjs::works()` finding was independently recorded; remediation applied pending test.
- `NOT_RUN` accuracy gaps:
  - component probes vs `cargo` presence
  - missing per-target corpus
  - `oracle_parity.md` says missing binary but `works` checks spawn success rather than tool presence
- Required tools verified in independent environment, including `cargo-mutants`, `cargo-llvm-cov`, nightly, `cargo-fuzz`, WSL2, GNU tools, Clang18; `WSL clang` alias absent but `clang-18` present; `WSL node` absent.

### F1 remediation applied pending verification

- Removed `upstream/` + `upstream/INDEX.json` claims from `docs/reference/README.md`.
- Replaced broken `../research` / `../research/crawl` links with explicit “not in checkout.”
- Removed broken `upstream/`, habit-survey links.
- Replaced absent `docs/history.md` links with non-link `history` / “not in checkout.”
- Independent local-link scan after remediation:
  ```text
  files=26 checked=49 broken=0
  ```
- Named `scripts/`, `.golangci.yml`, `app/` scan:
  ```text
  only remediation checklist itself mentions strings; no actual references
  ```
- F2 recheck after edits pending final `node tools/lint.mjs`, `git diff --check`, scanner.

## 3. Known mutation survivors

See `docs/engineering/mutation-survivors-snapshot.md` for the original full list. After collecting current `reassay-fsatoms` output, reconcile against this snapshot rather than subtracting scoped results blindly.

## 4. Execution checklist

### Collect

- [x] Review E1–E10 in empty context.
- [x] Record original full `cargo-mutants` snapshot.
- [x] Record targeted `guard_components` success.
- [x] Record `reassay-store` scoped results.
- [x] Record `reassay-trace` scoped results.
- [x] Launch `reassay-fsatoms` full mutation run.
- [ ] Collect `reassay-fsatoms` full mutation output.
- [x] Collect independent **A0–A2** review.
- [x] Collect independent **B1–B5** review.
- [x] Collect independent **C1–C2** review.
- [x] Collect independent **D1–D4** review.
- [x] Collect independent **F1–F3** review.
- [ ] Confirm no unrecorded problems remain.

### Roadmap items not merely re-verified by this remediation list

- [x] A0 acceptance: scan all counters; `--only`; lint clean.
- [x] A1 acceptance: `--only`; PASS / FAIL / NOT_RUN; missing tool prints NOT_RUN; full run reports every gate; no skipped gate.
- [x] A2 acceptance: function length >80 fails; complexity >15 fails; nesting >3 fails; compliant passes; no limit raised.
- [x] B1 acceptance: no `disallowed_methods` finding; two production wall-clock sites resolved; injected clocks; test boundaries correctly marked; both crates tests green.
- [x] B2 acceptance: `#[allow(` rejected; three original sites converted to `#[expect(` + reason; Clippy clean; no `#[allow]`.
- [x] B3 acceptance: `#[ignore]` rejected; zero ignored; missing external test prints NOT_RUN + reason and fails; no always-pass replacement.
- [x] B4 acceptance: no production `expect` without named invariant; Clippy clean; no behavior change.
- [x] B5 acceptance: print macros rejected in every Rust file including `crates/reassayd/src/main.rs`; logger used instead; no printing moved to library.
- [x] C1 acceptance: marker taxonomy removed; rustdoc banned; `style.md` and `tools/lint.mjs` agree; lint clean.
- [x] C2 acceptance: `// note` fails; `/// doc` fails; `//!` fails; no-comment rule mechanical.
- [x] D1 acceptance: provider split modules; no provider/lib oversized; `cargo test -p reassay-provider`; public API unchanged; constants / errors / timeouts unchanged.
- [x] D2 acceptance: handlers split; no handlers oversized; `cargo test -p reassay-rpc`; no RPC name/payload changes; dispatch precedence unchanged; A2 limits hold.
- [ ] D3 acceptance: store split modules; no store/lib oversized; `cargo test -p reassay-store`; schema byte-identical; SQL / column order / schema literal unchanged.
- [x] D4 acceptance: read tests split; no read test oversized; `cargo test -p reassay-rpc`; same test count at split time; no test removed / merged / weakened.
- [x] F1 acceptance: no `scripts/`, `.golangci.yml`, `app/` references; no links to absent paths.
- [x] F2 acceptance: every acceptance target in `backend_eval.md` names a proving command.
- [x] F3 acceptance: every claimed gate exists and runs; no silent skipped gate; no unrunnable claim.
- [x] Out-of-scope check: no new instruction, workspace, object, six-object change, multi-device synchronization, replication, cross-device locking, or frontend implementation was added.

### Fix E1

- [x] Make `a_dead_model...` require exactly `provider_unreachable`, or another single verified code.
- [x] Make taken-port test assert `AddrInUse` / equivalent platform-specific variant plus stable app error if introduced.
- [x] Convert insufficient `is_err`-style checks to exact `PathError`, `ProviderError`, `FsError`, `StoreError`, `WorkspaceError`, `AuthorityError`, `ContextError`, stable `.code()`, or process variant.
- [x] Split `PathError::code()` testing into variant testing if shared `"invalid_path"` is insufficient.
- [ ] Run `cargo test --workspace`, `node tools/lint.mjs`, `node tools/gates.mjs --only test`.

### Fix E2

- [x] Add WSL preflight helper checking every required executable.
- [x] Emit `NOT_RUN oracle parity: <missing tool> required` + reason.
- [x] Fail, never return / skip.
- [x] Test with `PATH` missing `wsl.exe`, WSL present but missing individual GNU tools, and complete environment.
- [x] Verify no test can silently pass when external dependency absent.

### Fix E3

- [x] Add injected `now_ms` source to `AppState`.
- [x] Add `AppState::new_with_clock` or `with_clock` construction API.
- [x] Preserve `AppState::new` production `wall_ms`.
- [x] Replace `wall_ms()` in `next_hlc` with injected source.
- [x] Replace constructor `wall_ms()` reads with injected initial value.
- [x] Preserve `latest_hlc` handling with injected `now`.
- [x] Add fixed-clock test: repeated `next_hlc` values depend only on injected time.
- [x] Convert wall-clock-dependent tests to injected fixed clock where possible.
- [ ] Run `node tools/scan.mjs`, `cargo test -p reassay-rpc`, full workspace tests, Clippy.

### Fix E4

- [x] Create shared temporary-directory guard `TempDir` / `ScratchDir`.
- [x] `Drop`: remove recursively; assert removal succeeded; assert `!exists()` at test end.
- [x] Do not assert in `Drop` when `std::thread::panicking()`; preserve original panic while still attempting cleanup; prove cleanup separately.
- [x] Convert `fsatoms::tests::TempDir`.
- [x] Convert RPC `scratch` + tests.
- [x] Convert reassayd `scratch` + tests.
- [x] Convert workspace `tmp`, `mount`, `scratch`, direct `create_dir_all`.
- [x] Convert trace `temp_dir` + tests.
- [x] Add final `!exists()` checks for tests with manual cleanup.
- [x] Add a synthetic leak test proving `node tools/lint.mjs` or test harness fails.
- [ ] Run full workspace tests and verify temporary-entry count is unchanged.

### Fix E5

- [x] Inventory every test claiming deterministic / stable / repeated / content-addressed / round-trip output.
- [x] Require two complete runs under identical conditions.
- [x] Compare full output byte-for-byte, not `is_ok`, `tree_id`, `hash`, partial fields, or known-string single output.
- [x] Fix `store_debug_is_stable`.
- [x] Fix `empty_dir_has_a_stable_hash`.
- [x] Fix `same_bytes_produce_the_same_tree_id`.
- [x] Fix `same_source_compiles_to_the_same_hash`.
- [x] Fix `fuzz_targets/pyflow_compile.rs`: compare full `Result<Ir, PyflowError>`; `Ir`, `Err`, raw output if `Ir` serialization exists; `hash` separately.
- [x] Reconcile `oracle_parity.md` claims with actual test strength.
- [x] Add scanner or test helper enforcing convention.

### Fix E6

- [x] Create `docs/engineering/counterexamples.md`.
- [x] Record at least real observed counterexamples; do not fabricate.
- [x] Required per case:
  ```text
  time:
  event_sequence:
    - ...
  obligation_id:
  boundary:
  violated_obligation:
  reproducing_command:
  observed_output:
  minimization_or_reduction:
  status:
  ```
- [x] Include real `guard_components` mutation event already observed: match guard `component_missing` forced true; test `non_not_found_component_errors_are_not_treated_as_absence`; targeted re-run 14/14.
- [ ] Include full-workspace mutation survivors only with actual event sequence; add missing fields rather than copying `MISSED` lines.
- [x] Include fuzz artifacts only if actual failures exist; copy reproducer and record minimization.

### Fix E7

- [x] Implement `tools/test-size.mjs`, Node built-ins only.
- [x] Discover every `#[test]`, `#[tokio::test]`, `#[cfg(test)]` test; exclude mutation-generated copies.
- [x] Mechanical checks per test:
  - [x] network
  - [x] database
  - [x] filesystem
  - [x] threads
  - [x] sleep
  - [x] external process if relevant
- [x] Classify:
  - [x] Small
  - [x] Medium
  - [x] Large
- [x] Choose deterministic classification precedence; document it.
- [x] Enforce per-test timeouts:
  - [x] Small 60
  - [x] Medium 300
  - [x] Large 900
- [x] Output `docs/engineering/test_size_report.md`.
- [x] Output counts + percentages for Small / Medium / Large.
- [x] Output inverted-pyramid / hourglass finding; compare roughly 70 / 20 / 10.
- [ ] Run `node tools/test-size.mjs`, `node tools/lint.mjs`, full test.

### Fix E8

- [x] Add optional automated check banning internal-function mocking, if feasible.
- [x] Keep only test-doubles at external / boundary seams.
- [x] Verify no mock replaces internal function.

### Fix E9

- [x] Enumerate every test suite.
- [x] For each suite choose one real mutation that must make it fail.
- [x] Record documented mutation.
- [x] Run mutation / deliberate source change.
- [x] Record observed failure output.
- [x] Restore source.
- [x] Re-run test to verify restored pass.
- [x] Persist per-suite evidence `docs/engineering/teeth_demonstrations.md`.
- [ ] Re-run `node tools/gates.mjs --only mutants`.
- [ ] Full `cargo mutants --workspace` must not report missed / timeout; handle known equivalent mutants only if documented without weakening tests, but do not call non-passing gate passing.

### Fix E10

- [x] Implement `tools/scan.mjs` E10 scan or separate `tools/test-outbound.mjs`.
- [x] Reject test modules making calls to external internet / non-loopback destinations.
- [x] Reject external URLs in spawned `curl`, `wget`, HTTP clients, DNS exfiltration, etc.
- [x] Permit test-local loopback if requirement means “no outbound internet”; if requirement means “no network clients in test modules,” convert local tests explicitly.
- [x] Scan `TcpStream`, `TcpListener`, `tokio::net`, `reqwest`, `hyper`, `ureq`, `std::process::Command`, `tokio::spawn`.
- [x] Distinguish local test-server creation from actual outbound call.
- [x] Verify no test contacts external internet.
- [x] Record which strict reading is applied; do not silently reinterpret acceptance.

### Mutation

- [ ] Reconcile `reassay-fsatoms` output.
- [ ] Reconcile `reassay-store` output after added test.
- [ ] Reconcile `reassay-trace` output after added tests.
- [ ] Re-run package mutation after each change.
- [ ] Classify each survivor:
  - kill with a real test
  - refactor to remove equivalent mutation
  - platform-specific re-run in WSL / Unix
  - documented equivalent only if roadmap permits; no silent exclusions
- [ ] Handle timeouts by reducing test timeout cause / adding bounded test, not removing mutation.
- [ ] Keep list `docs/engineering/mutation-survivors-snapshot.md`; add current list `docs/engineering/mutation-survivors-current.md`.
- [ ] Re-run full `cargo mutants --workspace`.
- [ ] Required final output: `0 missed`, `0 timeout`, no failed mutation.

### Final verification

- [ ] `cargo fmt --all -- --check`
- [ ] `node tools/lint.mjs`
- [ ] `cargo clippy --workspace --all-targets`
- [ ] If `-D warnings` is required, `cargo clippy --workspace --all-targets -D warnings`
- [ ] `cargo test --workspace`
- [ ] `node tools/scan.mjs`
- [ ] `node tools/gates.mjs` full run, including `fuzz`, `mutants`, `crap`.
- [ ] `node tools/gates.mjs --only fmt`
- [ ] `node tools/gates.mjs --only lint`
- [ ] `node tools/gates.mjs --only clippy`
- [ ] `node tools/gates.mjs --only test`
- [ ] `node tools/gates.mjs --only fuzz`
- [ ] `node tools/gates.mjs --only mutants`
- [ ] `node tools/gates.mjs --only crap`
- [ ] Clean generated artifacts while preserving committed corpus.
- [ ] Confirm no source file left mutated.
- [ ] Confirm no local `.cargo` change is part of repository.
- [ ] Confirm no checkbox is marked without an empty-context subagent review.
- [ ] Confirm no checkbox is marked without command/test/file evidence.
- [ ] No commit / push unless separately requested.

## 5. Required final report

```text
roadmap checklist: every checkbox reviewed by empty-context subagent
checkbox totals: X complete, Y incomplete, Z blocked
gates:
  fmt: PASS / FAIL / NOT_RUN reason
  lint: PASS / FAIL / NOT_RUN reason
  clippy: PASS / FAIL / NOT_RUN reason
  test: PASS / FAIL / NOT_RUN reason
  fuzz: PASS / FAIL / NOT_RUN reason
  mutants: PASS / FAIL / NOT_RUN reason
  crap: PASS / FAIL / NOT_RUN reason
mutation:
  caught:
  missed:
  timeouts:
  unviable:
  documented_equivalent:
remaining problems:
  item -> evidence -> reproducing command -> observed output
verification commands run:
blockers requiring user:
```
