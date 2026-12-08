# Code Style & Quality-Gate Policy (Pinned)

> Applies to all first-party code: Go backend (`backend/`), TypeScript frontend (`app/`), test suites. Spec conflicts → this file loses to [`api_contract.md`](api_contract.md), [`schema_and_contracts.md`](schema_and_contracts.md), [`ui_design.md`](ui_design.md); it wins over every agent's taste.

## 0. Implementation form + cross-cutting safety

- **Design + programming form:** design docs name concrete types, modules, functions, interfaces, data flow, state transitions, construction/calls, ownership, errors, outputs, tests, and rendered results; OOP, FP, AOP, or any other programming paradigm is permitted. Principle-only design is insufficient where an implementable contract is required.
- **Regex safety:** regular expressions support only the native safe Go `regexp` and Rust `regex` versions, restricted to syntax/semantics those engines accept. **Exponential-backtracking regexes are absolutely unsupported**, including after AST analysis; reject patterns/features requiring backtracking instead of emulating them. Do not introduce `regexp2`, PCRE-style engines, `fancy-regex`, Oniguruma, or shelling out to another regex engine. Safe engine choice does not relax size/time input bounds; include adversarial regression/fuzz cases where matching is exposed.

## 1. Formatting (mechanical, zero discussion)

- **Go: `gofmt` (default settings) is law.** No custom `gofumpt`/`goimports` grouping beyond stdlib-first. Integration gate runs `gofmt -l .` — any listed file fails the gate. Formatting is never fixed by hand in review; it is fixed by running the tool.
- **TS: Prettier defaults** (2-space, single quote, no semicolon debate — follow the app scaffold's config). Same gate: `prettier --check`.
- **Markdown/docs**: English, ATX headings, no trailing whitespace; tables must render (the integration link/table checker runs over all `.md`).

## 2. Structure (the anti-complexity budget)

| Rule | Limit | Rationale |
|---|---|---|
| **No inheritance** — Go: no struct embedding *for reuse* (embedding to satisfy an interface is fine); TS: no class hierarchies beyond one React component base (none, in practice — function components only) | hard | Inheritance is the historical #1 source of hidden coupling; composition + small interfaces only. |
| **File length** | soft 400 lines, **hard 600** | A file longer than that holds more than one concept; split it. Generated code exempt (marked `// Code generated ... DO NOT EDIT.`). |
| **Function length** | soft 40 lines, **hard 80** | Aligns with the CRAP policy: long functions are where coverage goes to die. |
| **Cyclomatic complexity** | soft 10, **hard 15** per function (security-boundary: hard 8, matching CRAP ≤ 8) | Counted by the integration CRAP tool (gocyclo-class counting; ESTree equivalent for TS). |
| **Nesting depth** | 3 blocks (early returns over pyramids) | Readability; also keeps CC honest. |
| **Package/module size** | soft 20 files; split by concept, not by layer-cake | `internal/fsops` stays one package until it isn't. |
| **Public API per package** | exported names carry the contract in the NAME (`ValidateRelative`, `ConsumeTicketOnce`); prose doc comments are banned (§4) | The api_contract discipline applied inward, via naming. |

## 3. Dependency & direction rules

- **Stdlib-first**; external deps only per the pinned verdict table in [`backend.md`](backend.md) §1.5. A new dep requires a written verdict (COPY/WRAP + version pin + license) added to that table.
- **One-way dependencies**: `gateway → {history, fsops, store}`; `history → {cas, store}`; `fsops → {securepath}`; nothing imports upward; `internal/hlc` and `internal/securepath` import nothing first-party.
- **Interfaces are defined by the consumer** (Go idiom), kept ≤ 5 methods, and live next to their consumer.

## 4. Comments: Markers Only (linter-enforced)

**All narrative comments are deleted and banned** — no doc comments, no explanatory inline comments, no commented-out code, no changelog comments. The code says *what* (naming, structure, small functions); the spec docs say *why*; the tests say *prove it*. If a line needs prose, the line is wrong: rename, extract, or cite the spec in a marker.

**The only legal comments are the five markers** (machine-checkable metadata, not prose):
  - `// CLEANUP(<who>, YYYY-MM-DD): <what debt, why deferred>` — known inelegance with a paydown plan; **reviewed every integration**; older than 60 days → gate fails.
  - `// TODO(<who>, YYYY-MM-DD): ...` — planned work with a tracker/design link; no orphan TODOs.
  - `// FIXME(...)` — known defect; may not merge to main except behind a feature flag named in the comment.
  - `// HACK(...)` — works-around something external; must name the upstream cause and the removal condition.
  - `// SAFETY: <invariant-id>` — the line a security invariant depends on; the id references `authority.md`/`filesystem.md` (fuzz/mutation targets treat these as priority hints).
- **Enforcement**: `forbidigo` (Go) and an ESLint `no-warning-comments`+custom rule (TS) reject any comment not matching `^// (CLEANUP|TODO|FIXME|HACK|SAFETY)(\(|:)`. Generated code and `// Code generated ... DO NOT EDIT.` headers are exempt (linter `exclude` rules). Legal-but-expired markers (CLEANUP > 60 days) fail the nightly gate via `scripts/check_markers.ps1`.

## 5. Engineering Hygiene (traditional best practices, pinned)

1. **Errors**: errors are values — wrapped with context (`fmt.Errorf("...: %w")` / typed `cause`), never swallowed, never logged-and-returned (pick one); sentinel/typed errors map 1:1 to `api_contract.md` `data.err` codes at the gateway boundary and nowhere else.
2. **Fail fast at boundaries, trust inside**: validate at the process/trust boundary (gateway, fsops input, file parse); inside a package, program to invariants — no defensive re-checking of what the type system or an earlier gate already proved. Internal invariant violations = panic with the invariant named (they are bugs, not user input).
3. **Immutability by default**: values copied at package boundaries; shared mutable state requires a written justification; constructor validates and freezes.
4. **No magic numbers/strings**: named constants with units (`maxPageSize = 200`, `defaultApprovalTimeoutMs`).
5. **Dead code & YAGNI**: delete ruthlessly (git remembers); no "just in case" parameters, no speculative abstractions — three similar lines beat a premature helper (rule of three before extracting).
6. **Boy-scout rule**: leave every file cleaner than you found it — but in the same commit's scope; drive-by rewrites of untouched subsystems are rejected (they blur review and break blame).
7. **Logging**: structured, leveled, no secrets/tokens/PII ever (admin token prints once at boot, then never); log the *decision and its reason*, not noise.
8. **Time & randomness**: never call wall-clock/`rand` deep in logic — inject clocks and entropy sources (this is what makes HLC, fuzz determinism, and replay possible).
9. **Small, reviewable units**: a function does one thing at one abstraction level; a commit carries one concern; a PR fits in one review sitting.
10. **Configuration**: explicit over ambient — no env-var scavenger hunts; config parsed once, validated at boot, passed down as values.

## 6. Quality gates — ownership & automation

**The fuzz + mutation + CRAP automation suite is owned and guaranteed by the orchestrating agent (parent), not by any single build agent.** Build agents write targets and unit/property tests; the orchestrator:

1. **Fuzz**: every parser/matcher/serializer/validator has a native fuzz target (`testing.F` / fast-check) with a *semantic* invariant (containment, round-trip, no-skip/no-dup, inverse-equality, precedence). Gates: 30s per target at integration, corpus committed under `testdata/fuzz/` where seeds found bugs.
2. **Mutation**: run per package at integration (go-mutesting/gremlins; Stryker for TS). Security-boundary packages target **100% kill** with survivors documented as provably-equivalent; others ≥ 80%. Every suite ships a **teeth demonstration** (a deliberate mutation that must make it fail).
3. **CRAP**: computed at integration for every function: **security-boundary ≤ 8, everything else ≤ 30**; above-threshold functions are split or justified in `CRAP.md`.
4. **No fake tests**: semantic assertions only — exact sets, exact orderings, exact call sequences, exact rendered output. "Does not error" assertions are rejected on sight. Differential references (naive vs optimized) are the preferred anti-fake tool.

Gate order at integration: `gofmt -l` / prettier → **linters (§7)** → unit+property → fuzz (30s/target) → mutation → CRAP → behavior suites. A change that fails any gate does not merge, regardless of how green the others are.

## 7. Automation: Linters & Scheduled Execution

**Every rule in this document is machine-enforced. Nothing in §1–§5 relies on human review.**

| Rule | Go enforcement | TS enforcement |
|---|---|---|
| Formatting | `gofmt -l` (via golangci-lint `gofmt`) | `prettier --check` |
| Comment ban (markers only) | `forbidigo` + custom matcher: match comment lines with safe Go `regexp`, then check marker allowlist separately; no negative-lookahead / backtracking regex | ESLint custom rule `reassay/markers-only` + `no-warning-comments` off (markers legal) |
| File / function length | `funlen` (80 lines / 60 statements, soft-40 reported) | `max-lines` 600, `max-lines-per-function` 80 |
| Cyclomatic complexity / nesting | `gocyclo` (15; security packages 8 via path overrides), `nestif` 3 | `complexity` 15 (8 in approval/state/stream modules), `max-depth` 3 |
| Magic numbers | `mnd` (allowlist: 0, 1, 2, time units as named consts) | `no-magic-numbers` |
| No inheritance / embedding abuse | `revive` + `gocritic` (`embeddedStructInCheck`, `hugeParam`) | `@typescript-eslint/no-restricted-syntax`: ban `ClassDeclaration` outside theme/config |
| Error discipline | `errorlint` (`%w`), `wrapcheck`, `errcheck` (no swallowed errors) | `no-floating-promises`, custom gateway-boundary error-mapping rule |
| Marker expiry | `scripts/check_markers.ps1` (CLEANUP > 60 days → fail) | same script (scans `.ts/.tsx`) |
| Dead code / unused | `unused`, `deadcode`, `unparam` | `no-unused-vars`, `ts-prune` |
| Immutability / globals | `gochecknoglobals` (allowlist: version var) | `no-let`-outside-module-scope preference via `functional/no-let` where sane |

**Execution cadence**:
1. **Pre-commit / integration** (orchestrator-run, per §4 gate order): `scripts/run_gates.ps1 -Fast` — format + lint + unit + property.
2. **CI** (when a remote CI exists): `scripts/run_gates.ps1` — full chain incl. fuzz 30s/target + mutation + CRAP.
3. **Nightly, scheduled even without CI**: Windows Task Scheduler registration via `scripts/register_nightly.ps1` → runs `scripts/run_gates.ps1 -Full` every night 03:30 local, writing timestamped reports to `reports/gates/YYYY-MM-DD/` (lint output, fuzz summaries, mutation scores, CRAP table, marker-expiry list). A red nightly report is treated as a P2 bug the next morning. Long fuzz sweeps (10 min/target) run **weekly** (Sunday night) via the same mechanism (`-FuzzLong`).

Linter configs live at `backend/.golangci.yml` and `app/eslint.config.js` — edits to them are spec changes (they ARE this document, executable).

## Changelog
- 2026-12-02: Initial pin (owner directives: orchestrator owns fuzz/mut/CRAP automation; no inheritance; file/function limits; gofmt law).
- 2026-12-02: Added §4 comment taxonomy and §5 engineering hygiene.
- 2026-12-02: §4 rewritten — all narrative comments banned, five marker types only, linter-enforced (owner directive). Added §7 full automation: golangci-lint/ESLint rule mapping, nightly scheduled gates via Task Scheduler + weekly long fuzz sweeps, reports under `reports/gates/`.
