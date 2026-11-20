# Decision plan: BUILD / REUSE (decided + plain language)

Updated 2026-11-16. Written into this document **after the user rules**; only undecided items keep work stopped. Authoritative cross-references: [`features.md`](features.md), [`views.md`](../views.md), [`open-questions.md`](open-questions.md).

## 0. What you just decided (against the original 1–8)

| # | Your words (compressed) | Placement |
|---|---|---|
| 1 | Brief: **runtime** shows blocking; **build time** looks like bottling / modules / architecture / hardware design; reference the **n8n dotted grid canvas** | [`views.md`](../views.md); desktop Brief dual state; feature **F18** |
| 2 | Script **fails grammar/compilation** → go back and rewrite; do not force it into the chain | **F08 chooses "hard failure at the entry point"**; a syntax error ≠ writing a denial and muddling through |
| 3 | Observation specs can be done in parallel; **not important**; engineering sync is not an architecture problem | F04 does not block the main line; specs and supplemental tests can run in parallel |
| 4 | SQL **restricted grammar** is enough; tip assertions do not matter; pgsql download failure is a tool annoyance | SQL subset; **disk changes trust OS kernel interception** (see §tip) |
| 5 | Permissions preset by **path × operation**: read/write/execute + **monitoring point** + **history protection**; root = all permissions | **F09** → `src/acl.rs` |
| 6 | **There is no such thing as "fact collapse"**; end-to-end is probabilistic, and when the time comes you choose monitoring points yourself for backtest/A-B | **repeal the F11 "collapse" narrative** |
| 7 | **Write into features**; **plan in essence = port graph** | F16–F18; plan = port graph |
| 8′ | **task assembly** strictness **should not be high** (the model chooses information passing between modules); registration falsifiability still required | **F15 assembly loose / registration verifiable**; do not start work until group G is closed |

### Follow-up rulings (afternoon of 2026-11-16)

| # | Ruling |
|---|---|
| Disk | **trust OS kernel interception** for unauthorized writes; this repo does no tip/disk consistency assertion |
| Full-line alignment | F08 compile hard failure, F09 acl preset, docs / Brief / feature readings all land together |
| F15 | **assembly** does not raise the bar; the model is responsible for how information passes between modules |

---

## tip/disk consistency: what is not done

Once imagined: before appending, check "disk == fold(tip)".

**Your ruling**: disk modification is handed to **OS kernel interception**; this repo **does not implement** the tip assertion, nor treats it as an architecture gap.

---

## Decided details (implementation discipline)

### F08 — grammar/compile failure

- **Ruling**: failing grammar/compilation = **go back and rewrite**; do not treat "bad line stops, prefix enters the chain, one more denial recorded" as passing.
- **With 0016**: 0016's "per-line denial" **no longer covers the grammar layer**; a runtime capability refusal (e.g. missing Net) can still record a denial (F03). The grammar layer = compile time; if compilation fails, there is no "half-valid prefix treated as success".
- **Already landed**: `admit_compiled`／`run_planned` hard-fails at the entry point; `Unsupported` does **not** write a denial (see `src/machine.rs`, `tests/hostile.rs`).

### F04 — external observation

- **Ruling**: specs and tests can be added in parallel; **not promoted to an architecture gate**.

### SQL / B2

- **Ruling**: continue with the **restricted SQL subset**; do not open another "big protocol for SQL into the main chain" cut. pgsql not installable = a local/CI tooling problem, does not change the model.
- **tip assertion**: **STOP** (trust the OS).

### F09 — permission transition

- **Ruling**: preset `path × operation`; operations = read／write／execute／monitoring point／history protection; `permission_id=root` opens everything.
- **BUILD**: `src/acl.rs` (no suitable off-the-shelf ACL to REUSE; do not introduce a second runtime).

### Original "F11 collapse"

- **Ruling**: repeal the "fact collapse / arms share a fact" rhetoric.
- **Replacement reading**: end-to-end is probabilistic; when comparing/backtesting, **a human selects monitoring points** before backtest or A/B. The F11 row is rewritten as the capability to select monitoring points (see features); the strategic A/B schedule is not unfrozen.

### Three views + plan

- **Ruling**: register **F16 Edit / F17 Assay / F18 Brief**.
- Brief: **build state** = draw modules/architecture (bottling, hardware feel, n8n dotted grid); **run state** = show where blocking lands. Central canvas + peripheral parameter tuning/operations unchanged.
- **plan in essence = port graph**; the existing linear `Plan{steps: ordinal…}` is a transitional implementation and must not be turned around to have the final say.

### F15

- **Ruling**: **loose assembly** (the model chooses what passes between modules); **registration/checkpoint existence** still requires three falsifiable items. G1–G5 not fully answered = do not start, no temporary wire.

### This round's BUILD / REUSE

| Item | Verdict | Note |
|---|---|---|
| F08 `admit_compiled` | **BUILD** | changes entry-point semantics; no existing "compile gate" to borrow |
| F09 `acl` + write-path mounting | **BUILD (delivered)** | path×op table + `machine` gate; complete `can(op,V)` still deferred |
| tip assertion | **STOP** | trust the OS |
| F15 implementation | **STOP (for now)** | wire not closed; assembly reading already loosened |
| Brief dual-state UI | **BUILD (shell)** | desktop exists; form references n8n, does not pull in the n8n runtime |
| plan port-graph kernel | **BUILD (types delivered)** | [`PortGraph`](../../src/plan.rs); linear plan still transitional; execution layer／D1 not started |

---

## Discipline restored (mandatory)

From this paragraph on: **no implementation without a decision table**. Before each cut starts there must be one row:

| Item | BUILD / REUSE / STOP | What the off-the-shelf option fails to hold (or what is borrowed) | Explicitly not borrowed / not done |

Violation = work stops. A1 ([`12-evaluation-criteria.md`](12-evaluation-criteria.md)) = do not build by default.

---

## Minimum work scenario (user framing, 2026-11-16) + serious decision

**Scenario (after correction)**: **5×2 single-language tasks**—five languages each complete ① a **sweet-spot small project** ② a **minimal agent build** (`read`／`grep`／`glob`／`write` + refusing `.env` etc.). **Mixed cross-language tasks / collaboration via C ABI = out of scope, not implemented in this cut** (`src/abi.rs` thin surface may remain, call chain not expanded).

| Language | Sweet spot | Agent build | T0b |
|---|---|---|---|
| Python | small ML steps | four tools + ciphertext refusal | `python`／`uv` |
| Go | web／agile small services | same as above | `go` |
| TypeScript | modern UI models | same as above | `node` |
| Rust | performance-oriented small computation | same as above | `cargo`／`rustc` |
| Java | GC／OOP／legacy small layers | same as above | `java`／`javac` |

The in-repo agent chassis (memory／context／model／command) is a separate line; it is **not** "add tools to an existing Rust agent".

### Decision table (this scenario)

| Item | Verdict | What off-the-shelf fails to hold / what is borrowed | Not borrowed / not done |
|---|---|---|---|
| 5×2 write/compile/run | **REUSE T0b** + **BUILD fixtures** | the eight gates exist; missing a "sweet + agent" double sample per language | no second runtime; no cmake/clang |
| Same-contract agent four tools | **BUILD (implemented per language)** | no uniform cross-language sample | no Rust SDK; no external agent framework |
| Host ciphertext names (transition) | **BUILD (acl `is_secret_path` + `secret`)** | coarse gate: read passes → in-process substitution; write needs Confidential／root | **target shape see "Ciphertext / kernel"**; S1–S5 still open |
| Mixed / C ABI cross-language | **deferred** | `abi.rs` has thin symbols, **does not connect five-language calls** | no `.c`／`.cpp` in the repo; no mixed acceptance |
| Memory／Command thin surface | **delivered** | `memory`／`command_route` | streaming／F15／A/B still deferred |

### Delivery boundary for this cut (falsifiable)

1. Decision table + [`min-work-scenario.md`](min-work-scenario.md) re-ruled per 5×2.  
2. [`fixtures/lang-tasks/`](../../fixtures/lang-tasks/): per language `sweet/` + `agent/`.  
3. `tests/polyglot_lang_tasks.rs`: write + admission; runs if the toolchain is present; the agent refuses `.env`.  
4. acl ciphertext-name regression retained.  
**Not done**: mixed cross-language, C ABI interop, D1, F15 wire, A/B, streaming productization, C source.

### Per-language verification tools (user framing, 2026-11-16)

**Topic**: the most important thing for per-language development is **verification tool construction**—personalized, yet with commonalities and separate adaptation value.

| Item | Verdict | Summary |
|---|---|---|
| mut + fuzz + CRAP/coverage | **host REUSE**; per-language adaptation **deferred BUILD** | already have `scripts/mutate*.ps1`／`crap.ps1`／in-repo fuzz; see [`04b`](04b-evidence-and-gates.md) |
| formalization / bit / staging | **formalization unscheduled**; bit = `(path,bytes)` **REUSE**; staging = shadow narrative **REUSE** | no second truth; no YoloFS kernel |
| Lint discipline | **design BUILD**; executor **deferred** | comments deletable, one feature per file, inheritance can be banned on the verification side; **do not** harm Java sweet OOP |
| Registered-script precompile (FS／SQL effects enter protection) | **direction REUSE 0033／F08／T0b**; five-language completion **STOP this cut** | effects must be writable as registered primitives; outside the protection domain = failure |
| Checkpoints at the most basic = performance | **isomorphic to mechanism REUSE**; F15 wire **STOP** | performance observation ≠ wall-clock truth; do not start until G1–G5 are closed |

Full table and tension notes: [`lang-verify-toolkit.md`](lang-verify-toolkit.md).

### Ciphertext / secrets (user framing, 2026-11-16)

**The key** = **kernel management**, not "the agent refuses the file name itself".

| Item | Verdict | Summary |
|---|---|---|
| Project defines a "secret" permission type (referencing the NT object ACL narrative) | **principle decided**; wire **STOP** | do not borrow the whole Win32 security descriptor; do not raise `0044` Rights to a permission source |
| The kernel **substitutes** ciphertext content during the process | **principle decided**; substitute shape **STOP** | intermediate steps / logs / projections see the substitute; plaintext does not enter observation full text |
| Disclosure: sending to the end recipient (cannot pass through) or an authorized user | **principle decided**; pass-through criterion **STOP** | see [`secrets-kernel.md`](secrets-kernel.md) |
| Current `is_secret_path` | **transitional coarse gate REUSE** | target = secret objects + substitution channel; the coarse gate may coexist |
| Transitional implementation | **BUILD landed** | `Capability::Confidential` + `src/secret.rs` in-process replacement `«secret:path»`; the workspace allows ciphertext paths; S1／S2 final／S3 still STOP |

---

## Still not invented for you (shapes only, not "you didn't say")

These are things whose **principles you have decided**, but whose **concrete fields / file formats** are not yet fixed—before fixing them, do not smuggle in wire:

- What the F15 checkpoint declaration looks like (G1–G5); **whether performance is a default checkpoint kind** (depends on G2)
- How the **secret permission type** unifies with `permission_id`／F09／project settings; substitute/handle wire; the "cannot pass through" criterion; whether the root escape is cancelled (group S)
- Whether Lint enters CI, per-language parsers, whether it merges with CNL／group I
- The complete shape of the five-language compiler pre-substitution adapters (0033 narrative vs current T0b)
- The precise record shape of monitoring points on the chain (serving the new F11／A/B)
- Whether Brief "advance" writes protected content (D1)—build-state drawing vs run-state blocking view is decided; whether advance writes to disk is ruled separately
- The wire for Model **real streaming** and command stream truncation (this scenario only decides "do it / defer", does not invent a protocol)

---

## Historical acceptance surface (§1 still green)

Existing test evidence for F01–F03, F05–F07, F10, F13, T0/T0b etc. is unchanged; see git history and the `cargo test` gate.
