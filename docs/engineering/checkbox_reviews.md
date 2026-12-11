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
