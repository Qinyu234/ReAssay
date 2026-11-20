# Minimum Working Scenario

Updated 2026-11-16. Definition of **basic work** and acceptance pointers. Binding rulings see [`decision-plan-build-reuse.md`](decision-plan-build-reuse.md) "Minimum working scenario".

## In one sentence

Each of the five languages does **2** **single-language** tasks (total **5×2**): ① one real thing on that language's **home turf** (not the same task translated five times); ② being able to build a minimal agent tool (`read` / `grep` / `glob` / `write` + rejecting `.env` etc.), **minimal is enough**. **Mixed cross-language / C ABI calls are deferred** and not implemented in this scenario. All ten cells are **tests**, not the kernel environment; the kernel is practised separately.

| Language | sweet: one cell on that language's home turf | Agent build task |
|---|---|---|
| Python | hand-written logistic regression (synthetic data · standardisation · SGD) → machine learning / scripting | `py/agent/tools.py` |
| Go | query gateway (routing · rate limiting · singleflight · fan-out · deadlines) → remote deployment / concurrency control | `go/agent` |
| TS | vnode → keyed diff → patch → apply → front-end framework | `ts/agent/tools.js` |
| Rust | fixed-length frames + ring backpressure, constant memory → memory safety / hardware control | `rs/agent/tools.rs` |
| Java | double-entry bookkeeping batch posting (array-style = BigDecimal-style) → pure-business cloud / GC | `jvm/agent/Tools.java` |

The five cells **each play their own home turf** (not the same task translated five times); the trade-off table see the [fixture README](../../fixtures/lang-tasks/README.md).

Fixture root: [`fixtures/lang-tasks/`](../../fixtures/lang-tasks/).

## In-repo agent chassis (a separate line, not mixed into 5×2)

| Block | Landing |
|---|---|
| Memory | `src/memory.rs` (0040) |
| Context / Model / Command | the existing three blocks; streaming / truncation deferred |
| Host ciphertext | **transitional wiring done**: `Capability::Confidential` + `secret::read_process` (`«secret:path»`); the **target** still see [`secrets-kernel.md`](secrets-kernel.md) (S1–S5 wire not ruled) |

## Verification tools (more important than the fixtures)

The centre of gravity in each language = **building the verification tools** (common + per-language adaptation). mut / fuzz / CRAP, formal methods, bit, staging, lint discipline, registration-script precompilation, **basic checkpoint ≈ performance (isomorphic with the mechanism)** — rulings see [`lang-verify-toolkit.md`](lang-verify-toolkit.md). This scenario **only fixes the shape**: host gates REUSE; per-language executors / F15 wire / completing precompilation for the five languages **do not start**.

## Acceptance

- `tests/min_work_scenario.rs`: memory / ABI symbols / command routing (ABI = the existing thin surface, **no mixed calls**).
- `cargo run --example lang5x2`: **ten-cell development session actually run** (five languages × sweet / agent). sweet goes through the same loop: a `sed -i` line replacement breaks it → it compiles/runs but produces no correct result → `sed -i` restores it → whole-line comparison → `undo` that instruction → the correct result disappears again; agent runs read on files and directories · grep · glob · write, rejecting ciphertext reads and writes. Each cell reports `PASS` / `FAIL` / `SKIP`: a missing toolchain is `SKIP` (exit code 3), not pretended to pass. After the run, four more mechanism criteria — `verify` (projection = disk), `chain`, `undo`, `reopen`. `tests/cli_development.rs` accepts the same loop once **going only through the CLI**.
- `tests/polyglot_lang_tasks.rs`: 5×2 writes + admission; if a toolchain exists, run one step each; each language's agent fixture rejects `.env` by itself. Probes ask each language for its own version verb (`go version`, not `go --version`).
- `tests/secret_kernel.rs`: host process substitution / Confidential plaintext.
