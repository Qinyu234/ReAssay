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
| CHK-014 | PASS | `node tools/scan.mjs`, all counters + `--only`; `node tools/lint.mjs`; `tools/scan.mjs`, `tools/patterns.json`. |
| CHK-015 | PASS | `tools/gates.mjs` ordered gates; PASS/FAIL/NOT_RUN; `--only`; missing-tool `PATH=""` run; no skipped gate. |
| CHK-016 | PASS | `FUNCTION_LIMIT=80`, `COMPLEXITY_LIMIT=15`, `DEPTH_LIMIT=3`; synthetic reject/accept cases; repository lint clean; no limits raised. |
| CHK-017 | PARTIAL | Clippy `-D warnings`; injected `AppState`; scan test wall-clock 0; single `hlc::wall_ms`; but full reassay-fsatoms blocked `NOT_RUN oracle parity: sha256sum required`. Checkbox open. |
| CHK-018 | PASS | `allow_attr` rejects `#[allow(`/`#[allow (`; scan 0; `fsatoms::write::is_exec`, `set_exec`, `provider::ChatProvider` `#[expect(..., reason=...)]`; Clippy `-D warnings`. |
| CHK-019 | PASS | `ignore_attr` rejects `#[ignore]`, `#[ignore = ...]`, `#[ignore(...)]`; scan 0; test output `0 ignored`; missing external test `NOT_RUN` + reason + failure; no always-pass. |
| CHK-020 | PASS review / open checkbox | No production `expect` without named invariant; `expect_used=deny`; Clippy clean; no behavior change. Checkbox left open because roadmap says BLOCKED on Q5. |
| CHK-021 | PASS review / open checkbox | Print macro rejects `(`/`[`/`{`; only three prints in `crates/reassayd/src/main.rs`; no library printing; Clippy clean. Checkbox left open because roadmap says BLOCKED on Q6. |
| CHK-022 | PASS review / open checkbox | `style.md` + `lint.mjs` agree; no marker taxonomy; rustdoc retained; lint clean. Checkbox left open because roadmap says BLOCKED on Q3/Q4. |
| CHK-023 | PASS | `// note`, `////`, `/* */`, `//note` rejection; `///`, `//!` acceptance; block-comment scanner; repository lint + `git diff --check`. |
| CHK-024 | PASS | `crates/provider/src/{endpoint,ollama}.rs`; public API/constants/errors/timeouts retained; `cargo test -p reassay-provider`; lint + Clippy. |
| CHK-025 | PARTIAL | `handlers.rs` split; `cargo test -p reassay-rpc` 52; no originals lost; unresolved added `trace.get` payload change. Checkbox open. |
| CHK-026 | PARTIAL | `store` split; `cargo test -p reassay-store` 19; `schema.sql` unchanged; `insert_session` SQL fix + additive reads need reconciliation. Checkbox open. |
| CHK-027 | PASS | `read_workspace`, `read_fs`, `read_session`, `read_context`; originals preserved; no test merged/weakened; `cargo test -p reassay-rpc`. |
| CHK-028 | PASS | No `scripts/`, `.golangci.yml`, `app/`; local Markdown links `broken=0`; `node tools/lint.mjs`. |
| CHK-029 | PASS | `docs/engineering/backend_eval.md`; 37/37 acceptance targets name proof commands. |
| CHK-030 | PARTIAL | Seven gates registered; no silent skips; missing-tool NOT_RUN; Fuzz/Mutation/CRAP not fully re-run; test gate environment issue. Checkbox open. |
| CHK-031 | FAIL | Splits/refactors mostly clean, but added `trace.get` + `Store::read_trace` + `Store::latest_hlc` conflict no-new-instruction. Checkbox open. |
| CHK-049 | PASS | All RPC test `AppState` construction uses `new_with_clock` fixed `|| 1_000`; no test wall-clock; scan test `systemtime_now=0`, `instant_now=0`; `cargo test -p reassay-rpc`; production `AppState::new` `wall_ms`. |
| CHK-050 | PARTIAL | Scan; RPC 52; Clippy `-D warnings`; lint; fmt; `git diff --check`; workspace non-oracle passes; currently full workspace oracle `sha256sum required`. Checkbox open. |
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
