# Empty-context checkbox reviews

Each checkbox in `remediation_plan.md` must receive an independent empty-context
reviewer verdict (`PASS`, `FAIL`, or `PARTIAL`) plus concrete command/test/file
evidence before it is checked. Verdicts received in conversation are recorded
here when marking a checkbox. `FAIL`/`PARTIAL` items remain unchecked.

| Checkbox | Verdict | Evidence |
|---|---|---|
| CHK-042 | PASS | Empty-context E3 review: `crates/rpc/src/state.rs` `pub now_ms`, `next_hlc` uses injected clock; `cargo test -p reassay-rpc` = 52 passed. |
| CHK-043 | PASS | Empty-context E3 review: `AppState::new_with_clock(store, token, now_ms)`; `AppState::new` delegates; `cargo test -p reassay-rpc`. |
| CHK-044 | PASS | Empty-context verdict + `crates/rpc/src/state.rs`: `AppState::new` delegates `Self::new_with_clock(store, token, wall_ms)`. |
| CHK-045 | PASS | Empty-context verdict + `next_hlc`: `clock.tick((self.now_ms)())`; constructor no longer reads `wall_ms()`. |
| CHK-046 | PASS | Empty-context E3 review: constructor captures `let now = now_ms();`, `Hlc::starting_at(now)`. |
| CHK-047 | PASS | Empty-context E3 review: `latest_hlc` handling preserved via `clock.observe(latest, now)`. |
| CHK-048 | PASS | `hlc_uses_injected_fixed_clock`; fixed `|| 1_000`, repeated `next_hlc`; `cargo test -p reassay-rpc hlc_uses_injected_fixed_clock`. |
| CHK-032 | PASS | `a_dead_model_is_reported_and_adds_no_message`; exactly `provider_unreachable`; no timeout alternative; no message appended; `cargo test -p reassay-rpc a_dead_model...`. |
| CHK-033 | PASS | `a_taken_port_fails_loudly_instead_of_hanging`; real `TcpListener`; `AddrInUse`, `Address already in use`, `address in use`, `10048`; bounded `recv_timeout`; nonzero; no app error introduced. |
| CHK-034 | PASS | No insufficient `is_err`/`unwrap_err`; exact PathError/ProviderError/FsError/StoreError/WorkspaceError/AuthorityError/ContextError + other exact variants/stable `.code()`; scan + targeted tests. |
| CHK-035 | PASS | `PathError::code()` shared `invalid_path`, but per-variant tests cover all 12 variants + messages; `cargo test -p reassay-path`. |
| CHK-036 | FAIL | Re-review 2026-12-11: `node tools/lint.mjs` passes; `cargo test --workspace` fails in the independent environment, `reassay-fsatoms` 55 passed / 15 failed with `NOT_RUN oracle parity: bash required`; `node tools/gates.mjs --only test` = FAIL. From pwsh, `wsl.exe -- bash -lc "command -v bash"` returns `/usr/bin/bash`, yet Rust-spawned `wsl.exe` gets nonzero; same environmental contradiction class as `sha256sum`. Tests fail closed; checkbox open. |
| CHK-037 | PASS | `crates/fsatoms/src/tests/oracle.rs:28-53` `wsl_check_with` checks every executable invoked: bash, sha256sum, cat, ls, sed, mv, rm, stat, cp, touch, truncate, mkdir, rmdir, grep; `require_wsl` panics with `NOT_RUN ... required` instead of skipping. |
| CHK-038 | PASS | `NOT_RUN oracle parity: <missing tool> required` + reason; `wsl.exe required`; `panic!`, no skip/return; `wsl_preflight...`. |
| CHK-039 | PASS | `require_wsl` panic; `wsl_check_with` `Err`; no silent return; no `#[ignore]`; scan `ignore_attr=0`. |
| CHK-040 | PASS | `oracle.rs:65-101` tests each individual missing tool, `wsl.exe` absent (`None`), and complete environment; `:103-121` repeats wsl.exe-missing, sha256sum-missing, complete; `cargo test -p reassay-fsatoms wsl_preflight` = 2 passed. Scenarios use injected runner, not real PATH mutation. |
| CHK-041 | PASS | no silently passed absence; `NOT_RUN` + test failure; real output assertions; no always-pass replacement; scan/lint/no-mocks/outbound; known contradiction CHK-036/087. |

| CHK-014 | PASS | `node tools/scan.mjs`, all counters + `--only`; `node tools/lint.mjs`; `tools/scan.mjs`, `tools/patterns.json`. |
| CHK-015 | PASS | `tools/gates.mjs` ordered gates; PASS/FAIL/NOT_RUN; `--only`; missing-tool `PATH=""` run; no skipped gate. |
| CHK-016 | PASS | `FUNCTION_LIMIT=80`, `COMPLEXITY_LIMIT=15`, `DEPTH_LIMIT=3`; synthetic reject/accept cases; repository lint clean; no limits raised. |
| CHK-017 | PASS | Re-review: Clippy `-D warnings` exit 0; scan systemtime_now production 1 / test 0 (the single `hlc::wall_ms` boundary), instant_now 0; baseline had two production reads, `write_atomic` now uses `TEMP_COUNTER`; `AppState::new_with_clock`/`now_ms`/`next_hlc`; rpc 52 passed; reassayd 6 + 5 passed; test clock reads 0. |
| CHK-018 | PASS | `allow_attr` rejects `#[allow(`/`#[allow (`; scan 0; `fsatoms::write::is_exec`, `set_exec`, `provider::ChatProvider` `#[expect(..., reason=...)]`; Clippy `-D warnings`. |
| CHK-019 | PASS | `ignore_attr` rejects `#[ignore]`, `#[ignore = ...]`, `#[ignore(...)]`; scan 0; test output `0 ignored`; missing external test `NOT_RUN` + reason + failure; no always-pass. |
| CHK-020 | PASS | Re-review 2026-12-11 after Q5 decision: `ROADMAP.md:109-115` records named-invariant default + deferred ban; `Cargo.toml:45` `expect_used=deny`; every production `#[expect(clippy::expect_used)]` names an `invariant:` reason; scan production `expect_call 42`; `cargo clippy --workspace --all-targets -- -D warnings` passes. |
| CHK-021 | PASS | Re-review after Q6 decision: no `PRINT_HOME`; print_macro rule covers print/println/eprint/eprintln/dbg with `(`/`[`/`{` in every file; `logging.rs` is the only sink (leveled stderr, write failure ignored); main.rs routes three former prints through `logging::emit`; process banner read from stderr; scan 0; reassayd 7 + 5 passed; Clippy clean. |
| CHK-022 | PASS | Re-review after Q3/Q4 decision: `style.md:76,111` bans all comments including `///`/`//!`, API docs rustdoc-only; `tools/lint.mjs:160-161` rejects every masked `//`; `scan.mjs` rustdoc_outer/inner = 0; `node tools/lint.mjs` clean. |
| CHK-023 | PASS | Re-review: no-comment rule mechanical; `// note`, `/// doc`, `//!` all fail; block comments fail via `findBlockCommentLine`; `maskStringsAndChars` avoids `http://` false positives; no fixture mechanism, behavior recorded in rule table; lint clean. |
| CHK-024 | PASS | `crates/provider/src/{endpoint,ollama}.rs`; public API/constants/errors/timeouts retained; `cargo test -p reassay-provider`; lint + Clippy. |
| CHK-025 | PASS | Re-review: handlers.rs 83 lines; largest handler module 197 < 500; lint clean; rpc 52 passed; baseline 43 → current 44 RPC methods, only added `trace.get`, no original missing; param keys unchanged except trace_id for trace.get; all pre-split string literals present; dispatch precedence identical. `trace.get` reconciled by the owner traceability decision. |
| CHK-026 | PARTIAL | Re-review: store modules split; lib 129 lines; lint clean; store 19 passed; schema byte-identical (hash `3dd5063...`); 22 baseline SQL statements present except the baseline's malformed `insert_session` literal, now completed to include `created_hlc_counter` (column order matches schema). Additive `read_trace`/`latest_hlc` do not alter existing SQL; 12 → 19 tests, none weakened. `git diff --check` clean. “SQL literal unchanged” clause is not met by the necessary bug fix. Checkbox open. |
| CHK-026 | PARTIAL | `store` split; `cargo test -p reassay-store` 19; `schema.sql` unchanged; `insert_session` SQL fix + additive reads need reconciliation. Checkbox open. |
| CHK-027 | PASS | `read_workspace`, `read_fs`, `read_session`, `read_context`; originals preserved; no test merged/weakened; `cargo test -p reassay-rpc`. |
| CHK-028 | PASS | No `scripts/`, `.golangci.yml`, `app/`; local Markdown links `broken=0`; `node tools/lint.mjs`. |
| CHK-029 | PASS | `docs/engineering/backend_eval.md`; 37/37 acceptance targets name proof commands. |
| CHK-030 | PARTIAL | Seven gates registered; no silent skips; missing-tool NOT_RUN; Fuzz/Mutation/CRAP not fully re-run; test gate environment issue. Checkbox open. |
| CHK-031 | PASS | Re-review after owner decision: only new instruction is `trace.get`, now classified as a traceability engineering read, not a model instruction; same 14 crates; six-object docs and frontend unchanged since baseline; no replication/multi-device/cross-device code; `git diff --check` clean; no tests removed. |
| CHK-049 | PASS | All RPC test `AppState` construction uses `new_with_clock` fixed `|| 1_000`; no test wall-clock; scan test `systemtime_now=0`, `instant_now=0`; `cargo test -p reassay-rpc`; production `AppState::new` `wall_ms`. |
| CHK-050 | PARTIAL | Scan; RPC 52; Clippy `-D warnings`; lint; fmt; `git diff --check`; workspace non-oracle passes; currently full workspace oracle `sha256sum required`. Checkbox open. |
| CHK-051 | PASS | `test-support/src/lib.rs:27` `TempDir`, `:86` `ScratchDir`; dev-dependency in fsatoms/rpc/reassayd/workspace/trace. |
| CHK-052 | PASS | `test-support/src/lib.rs:66-83`: `remove_dir_all`, assert removal ok, assert `!exists()`. |
| CHK-053 | PASS | Removal attempted before `panicking()` early return; `panicking_drop_still_removes_the_directory` proves cleanup separately; targeted fsatoms directory tests 7 passed. |
| CHK-054 | PASS | No local `TempDir` under `crates`; fsatoms imports shared guard; 72 uses; `cargo test -p reassay-fsatoms` 55 passed + 15 oracle env failures. |
| CHK-055 | PASS | `rpc/src/tests/mod.rs:32-36` `scratch() -> ScratchDir`; 17 call sites; `cargo test -p reassay-rpc` 52 passed. |
| CHK-056 | PASS | `reassayd/tests/process.rs:6-10` `scratch() -> ScratchDir`; 4 uses; reassayd 6 unit + 5 process passed. |
| CHK-057 | PASS | `workspace/src/lib.rs:193-197` `tmp() -> ScratchDir`; no remaining `scratch`/`create_dir_all`; `cargo test -p reassay-workspace` 12 passed. |
| CHK-058 | PASS | `trace/src/lib.rs:263-267` `temp_dir() -> ScratchDir`; all dir tests use it; `cargo test -p reassay-trace` 14 passed. |
| CHK-059 | PASS | Re-check: `fsatoms/src/tests.rs:39` now asserts `!path.exists()` after manual cleanup; the other manual test and `TempDir::drop` already check; targeted test passes. |
| CHK-060 | PASS | `fsatoms/src/tests.rs:30-39` synthetic leak test asserts a failed cleanup panics; passes; lint has no temp-dir rule, test-harness branch proven. |
| CHK-061 | PARTIAL | `cargo test --workspace --no-fail-fast` exits 101: fsatoms 15 oracle failures `NOT_RUN oracle parity: bash required`; all other suites pass; `%TEMP%` count 6667 before/after, no new entries, no `target/reassay-test-temp`. Checkbox open due to the full-workspace failure. |
| CHK-062 | PASS | `determinism_inventory.md` inventories claims + exclusions; `node tools/scan.mjs --only determinism` gaps 0; `node tools/test-determinism.mjs` clean. |
| CHK-063 | PASS | Inventory requires two complete runs; verified in store/trace/pyflow/workflow tests and pyflow fuzz target; scan rejects single-run claim tests. |
| CHK-064 | PASS | Re-check: trace test compares canonical sorted JSON and ties `tree_id` to its sha256; fsatoms compensation compares full tree snapshot (path, bytes, exec) + hash; store compares complete rows. Targeted tests 19 + 14 + 1 passed; determinism + lint clean. |
| CHK-065 | PASS | `store/src/tests.rs:383-389` formats twice and asserts full debug bytes equal; `cargo test -p reassay-store --lib` 19 passed. |
| CHK-066 | PASS | `trace/src/lib.rs:284-292` projects twice and asserts full `Projection` debug bytes; `cargo test -p reassay-trace --lib` 14 passed. |
| CHK-067 | PASS | `trace/src/lib.rs:294-302` two content-identical dirs, full `Projection` debug bytes; trace 14 passed. |
| CHK-068 | PASS | `pyflow/src/lib.rs:172-185` 100 compiles, full `Ir` + hash equality; `cargo test -p reassay-pyflow --lib` 11 passed. |
| CHK-069 | PASS | `fuzz/fuzz_targets/pyflow_compile.rs:11-16` full `Result<Ir, PyflowError>` equality + separate hash; `Ir` has no `Serialize`; source review. |
| CHK-070 | PASS | `oracle_parity.md:38` matches strengthened target; `:23-29` matches 15 GNU comparisons; `:37-39` fuzz targets; `:15` matches gates corpus NOT_RUN; partial claims downgraded. |
| CHK-071 | PASS | `tools/scan.mjs:249-307` determinism scan (inventory membership, repeated call, `assert_eq!`); `node tools/test-determinism.mjs` clean. |
| CHK-101 | PASS | `tools/scan.mjs` E10 `scanOutbound` + `tools/test-outbound.mjs` gate; `--only outbound` 0 findings; gate clean. |
| CHK-102 | PASS | Raw source slices; non-loopback URL only in connection context plus literal non-loopback `TcpStream`/`UdpSocket::connect`; sandbox fixture yields external findings; repo 0. Heuristic ±160 char context documented. |
| CHK-103 | PASS | `curl`/`wget`, `reqwest::`/`hyper::`/`ureq::`, DNS APIs detected on raw text; sandbox 8 findings; repo 0. Residual `UdpSocket::send_to` / `dig` not covered, no repo use. |
| CHK-104 | PASS | Applied reading: no outbound internet, loopback servers permitted; recorded in `tools/scan.mjs:198-202`, `test-outbound.mjs:5-7`, `ROADMAP.md`, `remediation_plan.md`. |
| CHK-105 | PASS | `TcpStream`/`TcpListener`/`tokio::net`/`Command::new`/`tokio::spawn` counted; client crates flagged; repo counts Command 2, TcpListener 10, tokio::net 2, tokio::spawn 6, TcpStream 3. |
| CHK-106 | PASS | Local binds counted, not findings; computed connect accepted only with a loopback bind in the same slice; sandbox local cases 0 findings; assumption documented. |
| CHK-107 | PASS | Static verification: every client endpoint is a `127.0.0.1` listener or `http://127.0.0.1:1`; `https://example.com` only passed to `origin_allowed`; no external resolution/connection; no packet capture. |
| CHK-108 | PASS | Applied reading recorded in `ROADMAP.md` and `remediation_plan.md`; stricter “no network clients” reading explicitly not applied; detector teeth recorded; lint clean. |
| CHK-091 | PASS | `teeth_demonstrations.md:16-32` lists exactly 15 suites (13 crate lib + reassayd bin + process integration); matches `Cargo.toml`, the only integration target, and test-size inventory. |
| CHK-092 | PASS | 15/15 records have a mutation and each mutated construct exists in restored source (atoms 272, path 173, hlc 36, authority 73, context 74, experiment 110, provider 27, pyflow 109, workflow 178, workspace 74, store 32, trace 82, rpc 40, reassayd 42 and 79). |
| CHK-093 | PASS | Every record has `mutation:` and `file:line:` (file plus function/branch); resolves to the verified sites. |
| CHK-094 | PASS | Every record has a command and `observed_failure: exit 101`; passed+failed counts match suite totals (rpc 37+15=52, store 18+1=19, reassayd bin 4+2=6, process 2+3=5). |
| CHK-095 | PASS | Each failure includes exit code, counts, and failing test names or panic assertion. |
| CHK-096 | PASS | `git status`/`git diff --stat` showed only the teeth document when reviewed; zero source files; no mutation left. |
| CHK-097 | PASS | Every record has `restored_command` and `restored_result: pass` with suite total; spot-check hlc 7 and path 13 passed. |
| CHK-098 | PASS | `teeth_demonstrations.md` 15/15 complete; `node tools/lint.mjs` clean; `node tools/test-size.mjs` 265 (141/120/4) not-inverted. |
| CHK-030 | PASS | Re-review: `tools/gates.mjs` seven gates, all with real runners; `--only fmt/lint/clippy` PASS; empty PATH → `NOT_RUN fmt cargo not found`; unknown gate → `NOT_RUN bogus unknown gate`; `--only test` honestly FAILs on the WSL oracle conflict; no `#[ignore]`; long gates map to real installed tools and were not executed because they write artifacts / take long. |
| CHK-078 | PASS | `tools/test-size.mjs`; Node built-ins only; `node tools/test-size.mjs`; `node tools/test-size.mjs --check`; lint clean; output currently equal. |
| CHK-079 | PASS | `#[test]`, `#[tokio::test]`, `#[tokio::test(...)]`, `#[cfg(test)]`, extra attrs; nested block comments; raw strings; escaped quotes; `parse_error_is_reported` restored; no test removed/weakened; HEAD→current 262→263 added-only. |
| CHK-080 | PASS | `flags()` mechanical checks `network`, `database`, `filesystem`, `threads`, `sleep`, `external_process`; synthetic checks; report `External process`. |
| CHK-081 | PASS | Small/Medium/Large; Small synthetic; Medium network/database/filesystem/threads/external_process; Large sleep; generated 141/119/3. |
| CHK-082 | PASS | Deterministic precedence Large sleep; else Medium network/database/filesystem/threads/external process; else Small; documented. |
| CHK-083 | PASS | `tools/run-sized-tests.mjs`; Small 60 / Medium 300 / Large 900; per-test `spawnSync` timeout; real ETIMEDOUT shim; `gates --only test --sized`. |
| CHK-084 | PASS | `docs/engineering/test_size_report.md`; generated `tests=263`; `node tools/test-size.mjs`. |
| CHK-085 | PASS | totals + percentages Small 141 (53.6%) / Medium 119 (45.2%) / Large 3 (1.1%). |
| CHK-086 | PASS | `shapeFinding` `pyramid`, `hourglass`, `inverted-pyramid`, `not-inverted`; current `not-inverted`; roughly 70/20/10. |
| CHK-087 | PARTIAL | Conflicting evidence: local `cargo test --workspace`, `node tools/gates.mjs --only test`, test-size/lint/scan/no-mocks, `git diff`, full Clippy all PASS in this checkout; all 13 WSL GNU tools verified `/usr/bin`. Independent empty-context review in its environment got `NOT_RUN oracle parity: sha256sum required`; verdict FAIL/PARTIAL, checkbox open. |

| CHK-088 | PASS | `tools/test-no-internal-mocks.mjs`; `mocks production=0 test=0`; rejects `mockall`, `mockito`, `wiremock`, `Mock`, `Fake`, `Stub`. |
| CHK-089 | PASS | `stub_server`, `stub_pong_server`, test-local provider servers at external boundary; no test-doubles replace internals; scan clean. |
| CHK-090 | PASS | no mock replaces internal function; `mocks` scan 0; `test-no-internal-mocks`; no tests weakened. |
| CHK-072 | PASS | `docs/engineering/counterexamples.md` exists (64 lines; CE-2026-12-10-001/002). |
| CHK-073 | PASS | CE-001 backed by real `fsatoms/src/tests/write.rs:25` and scoped 14/14; CE-002 matches saved MISSED/TIMEOUT snapshot; no fabrication. |
| CHK-074 | PASS | Both cases carry all nine labels; CE-001 exact timestamp; CE-002 date-only with “exact clock time was not retained”. |
| CHK-075 | PASS | `counterexamples.md:5-37` records `component_missing` forced true, named test, 14 mutants / 14 caught; targeted test passes in WSL. |
| CHK-076 | PARTIAL | `counterexamples.md:39-64` has only aggregate event sequence; survivors are copied MISSED/TIMEOUT lines with no per-survivor sequence or fields. Checkbox open. |
| CHK-077 | PASS | `fuzz/artifacts` 0 files, no crash/timeout/leak/oom artifacts; no fuzz failure claimed or fabricated. |
