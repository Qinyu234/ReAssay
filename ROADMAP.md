# ROADMAP

Executable work items for the Rust core and the repository tooling. Each item states the files, the commands, the acceptance check, and the boundaries. It is written so a small model can execute one item at a time without further context.

Frontend design and the prototype are not in this file; they live under [`frontend/`](frontend/README.md).

## How to execute

1. One item per commit. An item that cannot be proven by its acceptance command is not done.
2. Verify every edit: run the acceptance command before committing, and again after.
3. Never merge a red gate, and never make a gate pass by weakening it.
4. A tool that is missing must report `NOT_RUN <gate>: <reason>` and fail. Silent degradation is forbidden.
5. Do not change a threshold, a lint rule, or a workspace lint to make an item pass. If a threshold looks wrong, stop and raise it as a decision in section 1.
6. Do not touch files outside the item's stated scope.

## 0. Baseline, measured 2026-12-10

Re-measure before starting; the numbers below are the starting point, not a contract.

| Command | Result |
|---|---|
| `cargo fmt --all -- --check` | clean |
| `node tools/lint.mjs` | 4 problems: four files above 500 lines (section 5) |
| `node tools/crap.mjs cov.lcov --threshold 12` | needs a fresh `cargo llvm-cov --lcov` report |
| `cargo test --workspace` | run before starting |
| `cargo clippy --workspace --all-targets` | run before starting |

Production code, counted outside `#[cfg(test)]` modules:

| Counter | Count |
|---|---|
| `unwrap` | 0 |
| `panic!`, `todo!`, `unimplemented!`, `dbg!` | 0 |
| `unsafe` | 0 |
| `expect(` | 41 |
| `#[allow(` | 3 |
| `SystemTime::now` | 2 |
| `Instant::now` | 0 |
| `Mutex<` | 8 |
| `Arc<` | 1 |
| `println!` and `eprintln!` | Decided 2026-12-11: banned everywhere; leveled logger instead |
| rustdoc `///` lines | 246 |
| rustdoc `//!` lines | 72 |

Test code, counted inside `#[cfg(test)]` modules: `unwrap` 484, `expect` 15, `panic!` 3, `SystemTime::now` 2, `Instant::now` 1, `#[ignore]` 0, mocks 0.

Toolchain: `rustc 1.99.1`, `cargo 1.99.1`, `clippy 0.1.99`, `rustfmt 1.10.0`. Build with `CARGO_TARGET_DIR=C:\rt`.

## 1. Blocking decisions

These need the owner. Each item below that depends on one is marked BLOCKED until it is answered. The default is what an executor must do if no answer arrives.

| Id | Question | Options | Default if unanswered |
|---|---|---|---|
| Q1 | CRAP threshold | Single 12 for every function, or 8 on a security boundary and 30 elsewhere | Single 12, as the tool already does |
| Q2 | File length limit | 500 as the single hard limit, or soft 400 and hard 600 | 500, as the tool already does |
| Q3 | Marker comments | Re-admit the five markers in `tools/lint.mjs`, or delete the taxonomy from `style.md` | Delete the taxonomy; the linter stays as it is |
| Q4 | rustdoc | Keep `///` and `//!` as the published contract, or ban them and change the linter | Keep rustdoc |
| Q5 | `expect` in production code | Ban it and refactor 41 sites, or require every site to name the invariant it asserts | Require a named invariant; no refactor |
| Q6 | `println!` and `eprintln!` | Allow only in `crates/reassayd/src/main.rs`, or ban everywhere and use the logger | Allow only in that file |
| Q7 | Nightly gate scheduling | Reinstate a scheduler and reports, or drop the cadence | Drop the cadence |

## 2. Gates

### A0 Promote the scanner into the repository

- Why: the counts in section 0 came from a throwaway script in a gitignored directory. A repeated measurement must be a repository tool.
- Do: create `tools/scan.mjs` that counts, separately for production and test code, the counters listed in section 0, and prints one line per counter plus the line count of every `.rs` file. Accept `--only <counter>` to print a single counter.
- Acceptance: `node tools/scan.mjs` prints every counter in section 0; `node tools/scan.mjs --only unwrap` prints only that counter; `node tools/lint.mjs` stays clean.
- Do not: enforce anything. This tool measures; it does not fail a build.

### A1 Single gate entry point

- Why: every gate today is run by hand, and the previous runner script no longer exists.
- Do: create `tools/gates.mjs` that runs, in order, `cargo fmt --all -- --check`, `node tools/lint.mjs`, `cargo clippy --workspace --all-targets`, `cargo test --workspace`, each fuzz target for 30 seconds, `cargo mutants --workspace`, and the CRAP check. Accept `--only <gate>` with the gate names `fmt`, `lint`, `clippy`, `test`, `fuzz`, `mutants`, `crap`. Print one line per gate with `PASS`, `FAIL`, or `NOT_RUN <reason>`. Exit non-zero if any gate is `FAIL` or `NOT_RUN`.
- Acceptance: `node tools/gates.mjs --only lint` runs only the lint gate; a missing tool prints `NOT_RUN` and exits non-zero; a full run prints one line per gate.
- Do not: skip a gate, or continue past a failure without reporting it.

### A2 Enforce the structure rules that are currently review-only

- Why: function length, cyclomatic complexity, and nesting depth are pinned in `style.md` section 2 but no tool checks them.
- Do: add the three checks to `tools/lint.mjs` as hard failures at the pinned limits: function length 80, complexity 15, nesting depth 3. Use patterns from `tools/patterns.json`; add each new pattern with a `why`.
- Acceptance: `node tools/lint.mjs` reports a function above a limit and passes a compliant file; `node tools/lint.mjs` stays inside the Rust `regex` subset.
- Do not: raise a limit to make the current code pass. If the current code violates a limit, list the offenders and stop for a decision.

## 3. Banned features

### B1 Wall clock in production code

- Why: `style.md` section 5.8 requires injected clocks; two production sites read the wall clock.
- Do: add `clippy.toml` with `disallowed-methods` for `std::time::SystemTime::now` and `std::time::Instant::now`. Replace the two production sites (`crates/fsatoms/src/write.rs`, `crates/hlc/src/lib.rs`) with an injected clock. Test modules that need the real clock carry `#[expect(clippy::disallowed_methods, reason = "test boundary")]`.
- Acceptance: `cargo clippy --workspace --all-targets` passes with no `disallowed_methods` finding outside a test module; the two crates keep their tests green.
- Do not: widen the allow list to production code.

### B2 `#[allow]` is banned, `#[expect]` is required

- Why: an allow attribute hides a lint permanently; an expect attribute fails when it becomes unnecessary.
- Do: add a rule to `tools/lint.mjs` that rejects `#[allow(` in `.rs` files. Convert the three sites (`crates/fsatoms/src/write.rs` twice, `crates/provider/src/lib.rs` once) to `#[expect(` with a `reason`.
- Acceptance: `node tools/lint.mjs` fails on a file containing `#[allow(`; the three sites are converted; `cargo clippy --workspace --all-targets` passes.
- Do not: add a `#[allow]` to silence the new rule.

### B3 Silent test skipping is banned

- Why: an ignored test is a silent degradation; Emergence's testing rules require `NOT_RUN` plus a reason instead.
- Do: add a rule to `tools/lint.mjs` that rejects `#[ignore]`. For any test that cannot run in an environment, replace it with an explicit assertion that reports `NOT_RUN` and the reason.
- Acceptance: `node tools/lint.mjs` fails on a file containing `#[ignore]`; the current count of zero stays zero.
- Do not: convert an ignored test into a test that always passes.

### B4 `expect` in production code (Q5: named invariants now; ban later)

- Why: 41 production sites panic through `expect`.
- Do, default option: every site must name the invariant it asserts, as `#[expect(clippy::expect_used, reason = "invariant: ...")]` or an equivalent comment-free mechanism. If Q5 answers ban, refactor each site to return an error.
- Owner decision 2026-12-11: keep the named-invariant default now. A future change will ban all production `expect` and refactor every site when that mode is enabled; this is deliberately deferred, not dropped.
- Acceptance: no production `expect` without a named invariant; `cargo clippy --workspace --all-targets` passes.
- Do not: change behavior at a site; the default option is documentation of the invariant, not a rewrite.

### B5 Printing to stdout and stderr (Q6 decided: ban everywhere; logger)

- Why: `style.md` section 5.7 allowed the admin token to print once at boot; three sites printed.
- Owner decision 2026-12-11: ban `println!` and `eprintln!` everywhere and use the logger.
- Do: reject print macros in every Rust file and route the daemon messages through a leveled logger (`crates/reassayd/src/logging.rs`, stderr).
- Acceptance: `node tools/lint.mjs` fails on a print macro in any file, including `crates/reassayd/src/main.rs`; `node tools/scan.mjs --only print_macro` is zero; process tests read the startup banner from stderr.
- Do not: move printing into a library crate; the logger is the only sink.

## 4. Comment policy

### C1 Resolve the marker and rustdoc contradiction (Q3/Q4 decided)

- Why: `style.md` section 4 keeps a marker taxonomy that cannot exist under the linter, and a doc-comment ban that the linter contradicts.
- Owner decision 2026-12-11: every handwritten comment is banned, including `///` and `//!`. Marker taxonomy is deleted. API documentation is generated by rustdoc from the code and is not written into the source.
- Do: delete the marker taxonomy from `style.md`, reject `///` and `//!` in `tools/lint.mjs`, and remove the rustdoc lines from the Rust source.
- Acceptance: `style.md` section 4 and `tools/lint.mjs` state the same rule; `node tools/lint.mjs` passes on a source tree with no comments.
- Do not: leave both statements in place.

### C2 Keep the comment rule mechanical

- Why: a comment policy that needs a human is not a policy.
- Do: confirm that `tools/lint.mjs` rejects every comment in Rust source, including `//`, `///`, and `//!`. Add a regression test file under `tools/` only if a fixture mechanism already exists; otherwise record the behavior in the rule table.
- Acceptance: a file containing `// note` fails; a file containing `/// doc` fails.

## 5. File splits, the current lint failures

Each item is one commit. No behavior change, no new public API, no new dependency.

### D1 Split `crates/provider/src/lib.rs` (608 lines)

- Do: move `Endpoint` and its impl into `src/endpoint.rs`; move `OllamaClient`, its impls, and the free helpers `build_body`, `read_head`, `read_rest`, `parse_reply` into `src/ollama.rs`; keep constants, `Role`, `Message`, `ChatRequest`, `ChatReply`, `ProviderError`, the `ChatProvider` trait, and the test module in `lib.rs`; re-export the moved items from the crate root.
- Acceptance: `node tools/lint.mjs` no longer reports this file; `cargo test -p reassay-provider` passes; the crate's public items are unchanged.
- Do not: change a default constant, an error variant, or a timeout.

### D2 Split `crates/rpc/src/handlers.rs` (691 lines)

- Do: keep `dispatch`, `dispatch_inner`, `unsupported`, `resolve_target`, and `resolve_target_named` in `handlers.rs`; move the instruction builders into `src/handlers/workspace.rs`, `fs.rs`, `trace.rs`, `session.rs`, and `context.rs`; declare the modules from `handlers.rs` and import what `dispatch_inner` calls.
- Acceptance: `node tools/lint.mjs` no longer reports this file; `cargo test -p reassay-rpc` passes; no RPC method name or payload changes.
- Do not: reorder dispatch arms in a way that changes precedence.
- Owner decision 2026-12-11: `trace.get`, `Store::read_trace`, and `Store::latest_hlc` are traceability engineering reads, not model instructions; they are not an out-of-scope addition.

### D3 Split `crates/store/src/lib.rs` (532 lines)

- Do: keep `StoreError`, the row types, the `Store` struct, `to_array16`, `to_array32`, and the test module declaration in `lib.rs`; move the `impl Store` methods into `src/trace.rs`, `src/snapshots.rs`, `src/mounts.rs`, `src/sessions.rs`, and `src/context.rs`, grouped by the table each method touches.
- Acceptance: `node tools/lint.mjs` no longer reports this file; `cargo test -p reassay-store` passes; the schema string is byte-identical.
- Do not: change the schema, a column order, or a SQL literal.

### D4 Split `crates/rpc/src/tests/read.rs` (808 lines)

- Do: split the test functions by domain into `src/tests/read_workspace.rs`, `read_fs.rs`, `read_session.rs`, and `read_context.rs`; keep `stub_pong_server` and shared helpers in the parent test module.
- Acceptance: `node tools/lint.mjs` no longer reports this file; `cargo test -p reassay-rpc` passes with the same test count.
- Do not: delete, merge, or weaken a test.

## 6. Testing methods

Source: Emergence `large-models/post-model/engineering/testing.md` and `large-models/pre-model/foundations/big-tech-practices.md`.

### E1 Rejection tests assert a specific error code

- Why: an assertion on "any error" passes when the code fails for the wrong reason.
- Do: audit every test that expects a failure and make it assert the exact error variant or code.
- Acceptance: no test asserts only that a call returns `Err`; a list of the converted tests is in the commit message.
- Do not: weaken an assertion to make it pass.

### E2 No silent skips

- Do: any test that depends on a missing external tool must assert `NOT_RUN` plus the reason, and must fail rather than pass.
- Acceptance: no test passes when its external dependency is absent.

### E3 Clock injection in tests

- Do: tests must not read the wall clock; inject a fixed clock. The two test sites that call `SystemTime::now` and the one that calls `Instant::now` move to an injected value.
- Acceptance: `node tools/scan.mjs` reports zero wall-clock reads inside test modules.

### E4 Temporary directory cleanup

- Do: every test that creates a temporary directory asserts at the end that the directory is gone or is removed.
- Acceptance: a test that leaks a directory fails.

### E5 Determinism

- Do: every test that claims determinism runs its subject twice and compares the two results byte for byte.
- Acceptance: the comparison is an assertion in the test, not a comment.

### E6 Reproducible counterexamples

- Do: every recorded failing case states the time, the event sequence, the violated obligation id, and the boundary it crossed.
- Acceptance: each counterexample in the repository carries those four fields.

### E7 Test size classification

- Do: classify every test as Small, Medium, or Large by mechanical checks: network, database, filesystem, threads, and sleep. Enforce time limits of 60, 300, and 900 seconds. Report the distribution; a pyramid of roughly 70 percent Small, 20 percent Medium, 10 percent Large is the target, and an inverted or hourglass shape is a finding.
- Acceptance: a report exists with the classification and the distribution.

### E8 Mocks only at boundaries

- Do: a mock may stand in for an external tool, the clock, or the filesystem, and for nothing else.
- Acceptance: no mock replaces an internal function of the crate under test.

### E9 Teeth demonstration per suite

- Do: every suite ships a deliberate mutation that must make it fail.
- Acceptance: each suite has a documented mutation and a run showing the failure.

### E10 No outbound tests in v0.1

- Do: no test performs an outbound network call.
- Acceptance: `node tools/scan.mjs` and a grep for network clients in test modules report nothing.
- Applied reading (2026-12-11): no outbound internet; test-local loopback servers are permitted. The stricter reading “no network clients in test modules” is not applied and would require converting local listeners.

## 7. Documentation consistency

### F1 Remove references to paths that do not exist

- Why: `style.md` referenced four scripts and a linter config that no longer exist; other documents may do the same.
- Do: search every `.md` under `docs/` for `scripts/`, `.golangci.yml`, and `app/`, and either point at the real path or delete the reference.
- Acceptance: no document links to a path that is absent from the repository.

### F2 Align `docs/engineering/backend_eval.md` with the gates

- Do: every acceptance target in `backend_eval.md` names the command that proves it.
- Acceptance: no target is stated without a command.

### F3 Align `docs/engineering/oracle_parity.md` with the current harness

- Do: confirm that each gate described there still exists and runs; mark the ones that do not.
- Acceptance: no document claims a gate that cannot be run.

## 8. Out of scope

- Frontend implementation, which is specified under [`frontend/`](frontend/README.md).
- Any change to the six objects, the three cross-cutting documents, or the two pages under `docs/`.
- Adding a new object, a new workspace, or a new instruction.
- Multi-device synchronization, replication, and cross-device locking.
