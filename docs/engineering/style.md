# Code Style & Quality-Gate Policy (Pinned)

> Applies to all first-party code. It wins over every agent's taste.
>
> This revision re-targets the policy to the Rust workspace that exists today. Every rule carries an enforcement status, and every divergence from the previous pin is listed in section 8 with the decision it needs.
>
> Status legend:
>
> | Status | Meaning |
> |---|---|
> | ENFORCED | A tool fails the build. The command is given. |
> | REVIEW | No tool enforces it. A reviewer must check it by hand. |
> | SUSPENDED | The rule cannot hold under current tooling. A decision is open. |
> | CONDITIONAL | The rule applies only if a stated condition becomes true. |

## 0. Implementation form + cross-cutting safety

- **Design and programming form:** a design document names concrete types, modules, functions, interfaces, data flow, state transitions, construction and calls, ownership, errors, outputs, tests, and rendered results. Any programming paradigm is permitted. Principle-only design is insufficient where an implementable contract is required.
- **Regex safety:** regular expressions support only the native safe Rust `regex` engine, restricted to the syntax and semantics that engine accepts. Exponential-backtracking regexes are unsupported, including after AST analysis; reject a pattern that needs backtracking instead of emulating it. Do not introduce `fancy-regex`, Oniguruma, PCRE-style engines, `regexp2`, or a shell-out to another regex engine. A safe engine does not relax input size or time bounds; where matching is exposed, add adversarial regression or fuzz cases.
- **Single regex source:** every regular expression used by repository tooling lives in `tools/patterns.json`, and each entry must carry a `why`. ENFORCED by `node tools/lint.mjs`.

## 1. Formatting (mechanical, zero discussion)

| Target | Command | Failure | Status |
|---|---|---|---|
| Rust | `cargo fmt --all -- --check` | Non-zero exit; the tool lists the files it would change | ENFORCED |
| Rust settings | `rustfmt.toml`: edition 2021, `max_width = 100`, `hard_tabs = false`, `tab_spaces = 4`, `newline_style = "Unix"`, `reorder_imports = true`, `reorder_modules = true` | Changed settings are a spec change | ENFORCED |
| Markdown | English, ATX headings, no trailing whitespace, tables must render | No checker exists in this repository | REVIEW |
| Go | `gofmt -l .` lists a file and fails the gate | No first-party Go code exists today | CONDITIONAL |
| TypeScript | `prettier --check` | No first-party TypeScript code exists today | CONDITIONAL |

Formatting is never fixed by hand in review; it is fixed by running the tool.

## 2. Structure (the anti-complexity budget)

| Rule | Limit | Enforcement | Status |
|---|---|---|---|
| File length | 500 lines, hard | `node tools/lint.mjs` (`--max-lines`, default 500) | ENFORCED |
| File name | `snake_case` for `.rs` files | `node tools/lint.mjs` | ENFORCED |
| Crate directory | `kebab-case` | `node tools/lint.mjs` | ENFORCED |
| Function length | soft 40 lines, hard 80 | No tool | REVIEW |
| Cyclomatic complexity | soft 10, hard 15 per function; hard 8 on a security boundary | No tool | REVIEW |
| Nesting depth | 3 blocks; prefer early returns | No tool | REVIEW |
| Module size | soft 20 files; split by concept, not by layer | No tool | REVIEW |
| No inheritance | No hierarchy introduced for reuse; composition and small traits only | No tool | REVIEW |
| Public API naming | An exported name carries the contract in the name itself | No tool | REVIEW |

A file longer than the limit holds more than one concept and must be split into modules. Generated code is exempt only when it carries a generated-code header.

## 3. Dependency and direction rules

- **Stdlib-first.** A new external dependency needs a written verdict: copy or wrap, version pin, and license, recorded in the design record.
- **One-way dependencies.** The allowed edges are the ones below. Any edge not listed is a new decision and needs a written verdict.
- **Interfaces are defined by the consumer**, kept to five methods or fewer, and live next to their consumer.
- **No backtracking regex engine** may enter the dependency graph. ENFORCED by `node tools/lint.mjs`.

| Crate | May depend on |
|---|---|
| `path` | nothing first-party |
| `hlc` | nothing first-party |
| `context` | nothing first-party |
| `experiment` | nothing first-party |
| `pyflow` | nothing first-party |
| `authority` | `path` |
| `fsatoms` | `path` |
| `workspace` | `path` |
| `workflow` | `pyflow` |
| `trace` | `fsatoms`, `path` |
| `store` | `hlc` |
| `provider` | external only: `serde`, `tokio` |
| `rpc` | `authority`, `context`, `fsatoms`, `hlc`, `path`, `provider`, `store`, `workspace` |
| `reassayd` | `rpc`, `store` |

## 4. Comments

**Enforced reality.** `node tools/lint.mjs` rejects every `//` comment in a `.rs` file. `///` and `//!` rustdoc comments are allowed and are treated as the published contract, read by users rather than maintainers. The code says *what* through naming, structure, and small functions; the spec documents say *why*; the tests say *prove it*. If a line needs prose, the line is wrong: rename, extract, or cite the spec.

**Pinned marker taxonomy (SUSPENDED).** The previous pin allowed exactly five marker comments: `CLEANUP`, `TODO`, `FIXME`, `HACK`, and `SAFETY`, each with an owner and a date, enforced by a matcher and an expiry check. Every marker is a `//` comment, so no marker can exist under the current linter. The taxonomy is retained here as intent and is not operative.

**Pinned doc-comment ban (SUSPENDED).** The previous pin banned doc comments. The linter allows rustdoc. The two cannot both hold.

**Open decisions.** Two, both in section 8: re-admit the five markers in `tools/lint.mjs`, or delete the taxonomy; and keep rustdoc as the published contract, or ban it and change the linter.

## 5. Engineering hygiene (pinned)

1. **Errors are values.** Wrap with context; never swallow; never log and return at the same time. Sentinel or typed errors map one to one to the contract error codes at the boundary and nowhere else.
2. **Fail fast at boundaries, trust inside.** Validate at the process or trust boundary. Inside a crate, program to invariants and do not re-check what the type system or an earlier gate already proved. An internal invariant violation is a panic that names the invariant; it is a bug, not user input.
3. **Immutability by default.** Values are copied at crate boundaries. Shared mutable state needs a written justification. A constructor validates.
4. **No magic numbers or strings.** Named constants with units, for example `MAX_RESPONSE_BYTES`.
5. **Dead code and YAGNI.** Delete ruthlessly; git remembers. No just-in-case parameters, no speculative abstractions; three similar lines beat a premature helper.
6. **Boy-scout rule.** Leave a file cleaner than you found it, inside the same commit's scope. A drive-by rewrite of an untouched subsystem is rejected.
7. **Logging.** Structured and leveled; no secrets, tokens, or personal data. The admin token prints once at boot and never again. Log the decision and its reason.
8. **Time and randomness.** Never call the wall clock or a random source deep in logic; inject clocks and entropy. This is what makes HLC, fuzz determinism, and replay possible.
9. **Small, reviewable units.** A function does one thing at one abstraction level; a commit carries one concern; a change fits one review sitting.
10. **Configuration.** Explicit over ambient. No environment-variable scavenger hunts. Configuration is parsed once, validated at boot, and passed down as values.

## 6. Quality gates: ownership and automation

The fuzz, mutation, and CRAP suite is owned and guaranteed by the orchestrating agent, not by any single build agent. Build agents write targets and unit or property tests; the orchestrator runs the suite.

| Gate | Requirement | Command | Status |
|---|---|---|---|
| Fuzz | Every parser, matcher, serializer, and validator has a native fuzz target with a semantic invariant: containment, round trip, no skip, no duplicate, inverse equality, precedence. 30 seconds per target at integration. Corpus committed under `fuzz/corpus/`. | `cargo +nightly fuzz run <target> -- -max_total_time=30` | ENFORCED |
| Mutation | Run per crate at integration. Security-boundary crates target full kill with survivors documented as provably equivalent; others target 80 percent or better. Every suite ships a teeth demonstration: a deliberate mutation that must make it fail. | `cargo mutants --workspace` | ENFORCED |
| CRAP | Computed at integration for every function from measured coverage. | `cargo llvm-cov --lcov --output-path cov.lcov` then `node tools/crap.mjs cov.lcov --threshold 12` | ENFORCED |
| No fake tests | Semantic assertions only: exact sets, exact orderings, exact call sequences, exact rendered output. A does-not-error assertion is rejected. A differential reference, naive against optimized, is the preferred anti-fake tool. | Review | REVIEW |

Gate order at integration: format, then lint, then unit and property tests, then fuzz, then mutation, then CRAP, then behavior suites. A change that fails any gate does not merge, however green the others are.

## 7. Automation: what enforces this document today

| Rule | Enforcing tool | Command | Status |
|---|---|---|---|
| Formatting | rustfmt | `cargo fmt --all -- --check` | ENFORCED |
| Line width 100 | `tools/lint.mjs` | `node tools/lint.mjs --max-width 100` | ENFORCED |
| No tabs, no trailing whitespace, no trailing blank line at end of file | `tools/lint.mjs` | `node tools/lint.mjs` | ENFORCED |
| No `//` comments; rustdoc allowed | `tools/lint.mjs` | `node tools/lint.mjs` | ENFORCED |
| File length 500 | `tools/lint.mjs` | `node tools/lint.mjs --max-lines 500` | ENFORCED |
| File name and crate directory naming | `tools/lint.mjs` | `node tools/lint.mjs` | ENFORCED |
| Regex linear subset, stated purpose, no backtracking engine | `tools/lint.mjs` and `tools/patterns.json` | `node tools/lint.mjs` | ENFORCED |
| `unsafe_code = "forbid"` | workspace lints | `cargo clippy --workspace --all-targets` | ENFORCED |
| `clippy::all = "deny"`, `clippy::pedantic = "warn"` | workspace lints | `cargo clippy --workspace --all-targets` | ENFORCED |
| Unit and property tests | cargo | `cargo test --workspace` | ENFORCED |
| Fuzz | cargo-fuzz | `cargo +nightly fuzz run <target>` | ENFORCED |
| Mutation | cargo-mutants | `cargo mutants --workspace` | ENFORCED |
| CRAP threshold | `tools/crap.mjs` | `node tools/crap.mjs cov.lcov --threshold 12` | ENFORCED |
| Function length, complexity, nesting, module size | none | — | REVIEW |
| Marker expiry | none; the previous script does not exist | — | SUSPENDED |
| Single gate entry point | none; no runner script exists | — | SUSPENDED |
| Nightly scheduling and reports | none; no registration script exists | — | SUSPENDED |

Rust lints are declared in the workspace `Cargo.toml` under `[workspace.lints.*]`. Edits to them are spec changes: they are this document, executable.

## 8. Divergences and open decisions

| Pinned text | Enforced reality | Decision needed |
|---|---|---|
| File length soft 400, hard 600 | `tools/lint.mjs` fails above 500 | Confirm 500 as the single limit, or change the tool |
| CRAP: security boundary 8, everything else 30 | `tools/crap.mjs` uses one threshold, 12 | Confirm 12 for every function, or add a boundary-specific threshold |
| Five marker comments are the only legal comments | The linter rejects every `//` comment | Re-admit the markers in the linter, or delete the taxonomy |
| Doc comments are banned | The linter allows `///` and `//!` | Keep rustdoc as the published contract, or ban it and change the linter |
| Marker expiry after 60 days | No script exists | Reinstate an expiry check, or drop the rule |
| Gates run through a single runner script | No runner exists; each gate is run by hand | Build one entry point with a uniform flag |
| Nightly gate execution with reports | No scheduler registration exists | Reinstate scheduling, or drop the cadence |
| Dependency direction names Go packages | The workspace is 14 Rust crates | The crate table in section 3 replaces it |

## Changelog

- 2026-12-02: Initial pin: orchestrator owns fuzz, mutation, and CRAP automation; no inheritance; file and function limits; formatter law.
- 2026-12-02: Added the comment taxonomy and the engineering hygiene list.
- 2026-12-02: Comments rewritten: all narrative comments banned, five marker types only, linter-enforced. Added the automation mapping and nightly scheduling.
- 2026-12-10: Re-targeted to the Rust workspace. Every rule now carries an enforcement status and a command; the crate dependency table replaces the Go package graph; divergences between pinned text and enforced tooling are listed in section 8 as open decisions.
