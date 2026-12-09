# Engineering Practices (Pinned Rule Mapping)

This page records which ReAssay rules are already pinned in [style.md](../engineering/style.md), and how to check each one. It does not collect external surveys, language comparisons, or source catalogs; those research inputs live in the Emergence knowledge base (gitignored). A practice becomes a ReAssay rule only after it is pinned in `style.md` or a concept document.

## Pinned rules

| ReAssay rule | Anchor | What it enforces | How to check | Status |
|---|---|---|---|---|
| Small, reviewable, single-concern units | [style.md](../engineering/style.md) sections 2 and 5.9 | One concern per commit; one abstraction level per function; a review fits one sitting | File length by `node tools/lint.mjs`; the rest by review | Partly ENFORCED |
| Real assertions, not "does not error" | [style.md](../engineering/style.md) section 6, no fake tests | Exact sets, orderings, call sequences, rendered output; a teeth demonstration per suite | Review; a suite without a teeth demonstration is rejected | REVIEW |
| Property tests, fuzz targets, mutation gates | [style.md](../engineering/style.md) section 6 | Semantic invariants at trust boundaries; fuzz targets parsers and buffers; mutation kill thresholds | `cargo test --workspace`, `cargo +nightly fuzz run <target>`, `cargo mutants --workspace` | ENFORCED |
| Immutability by default | [style.md](../engineering/style.md) section 5.3 | Values copied at crate boundaries; shared mutable state needs a written justification | Review | REVIEW |
| Fail fast at trust boundaries | [style.md](../engineering/style.md) section 5.2 | Validate at the process or trust boundary; trust invariants inside | Review | REVIEW |
| Inject clocks and entropy | [style.md](../engineering/style.md) section 5.8 | No wall clock or randomness deep in logic; replay and fuzz stay deterministic | Review; `SystemTime::now` and `Instant::now` in production code are findings | REVIEW |
| Stdlib-first, YAGNI, dead code removed | [style.md](../engineering/style.md) sections 3 and 5.5 | Every new dependency carries a written verdict; no speculative abstraction | Review; `cargo clippy --workspace --all-targets` catches unused code | Partly ENFORCED |
| Error discipline at the boundary | [style.md](../engineering/style.md) section 5.1 | Wrap with context; never swallow; the boundary maps a closed set of error codes | Review | REVIEW |
| Explicit configuration | [style.md](../engineering/style.md) section 5.10 | Parsed once at boot, validated, and passed down as values | Review | REVIEW |
| No unsafe code | [style.md](../engineering/style.md) section 7 | `unsafe_code = "forbid"` in the workspace lints; the language guarantee is never traded for speed | `cargo clippy --workspace --all-targets` | ENFORCED |
| No narrative comments | [style.md](../engineering/style.md) section 4 | No `//` comments in Rust; rustdoc is the published contract | `node tools/lint.mjs` | ENFORCED |
| Linear-time regular expressions only | [style.md](../engineering/style.md) section 0 | Every pattern lives in `tools/patterns.json`, stays inside the Rust `regex` subset, and states its purpose; no backtracking engine may enter the graph | `node tools/lint.mjs` | ENFORCED |

A row marked REVIEW is a real rule with no tool behind it. A change that violates it is still rejected; the reviewer is the tool.

## Language roles in this stack

| Language | Role | Pinned discipline | Status |
|---|---|---|---|
| Rust | Core native binary: filesystem, workspace, HLC, snapshots, authority, concurrency, workflow IR, experiment records | Ownership and borrowing; `Send` and `Sync`; `Result<T, E>`; `cargo fmt --all -- --check`; `cargo clippy --workspace --all-targets` with `clippy::all = "deny"` and `clippy::pedantic = "warn"`; no unsafe | ENFORCED |
| TypeScript | Shim target only; the frontend is a specification plus one prototype | Toolchain and discipline are decided when an implementation is chosen | CONDITIONAL |
| Python 3 | Authoring and scripting surface; workflow source compiles to immutable graph IR | Restricted subset; AST and IR lowering owned by the core; mypy, Ruff, uv | CONDITIONAL |
| Go | Shim target and service-edge glue | Effective Go; small consumer-owned interfaces; stdlib `testing` and fuzz targets | CONDITIONAL |
| Java | Long-lived enterprise shim target | Small immutable types; composition over inheritance; mutation coverage with PIT | CONDITIONAL |

`clippy -D warnings` is not the pinned command: it would promote every `pedantic` warning to an error, which the workspace lints deliberately keep at warning level.

Out-of-stack languages (C, C++, C#, Swift, Kotlin) are not surveyed here. Their strength zones and the source trail are research notes in the Emergence knowledge base; revisit only when an actual shim or adapter decision arises.
