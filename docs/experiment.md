# `experiment`

Standard shape: **Definition → Necessity → Supported → Basic / minimum units & syntax**.

Reference: [`reference/README.md`](reference/README.md). Upstream captures: [`reference/upstream/`](reference/upstream/).

## Definition

`experiment` is **reproducible agent evaluation**: pinned tasks, one varied agent variable cluster, `k` trials, read-only oracles, and accumulated comparison data. It does not promise promotion.

## Necessity

Base models change quickly, agent changes are usually unproven, and model actions can be irreversible. Honest, reproducible trials are how improvement is separated from folklore. Inherent model randomness is recorded as `k` trials rather than smoothed into fake determinism. Reuse mature evaluation definitions; **A/B test, backtest, and bench compatibility are priority**, while remaining inside `experiment` + `workflow`, `history`, `trace`, `authority`, `concurrency`, `context`, `model_actuation`, simplicity, and honest reproducibility rather than inventing a separate evaluation framework.

## Supported

| Family | Supported examples (upstream) |
|---|---|
| Register executable | Pinned task, workflow/agent, variant, hook, or oracle; valid restricted-language replacement; reviewed adapter; versioned source or prebuilt artifact; inputs/outputs; toolchain + environment; authority + reversibility; provenance + lifecycle |
| Pin task | Golden, benchmark, regression, backtest, or evaluation case with recorded inputs |
| Vary one cluster | A/B test or ablation over model / preset / instructions / budget / pace / playbook |
| Repeat | pass@k, repeated trials, A/B test, backtest, bench; preserve environment + variance |
| Grade | test suites, golden diffs, LLM judges billed as `context.send`, regression/performance/scoring checks |
| Compare | multi-lane views; A/B test, backtest, bench, accumulated metrics projected from recorded OTel rows (Langfuse/OTel as observability reference) |
| Backtest | pinned historical inputs/outputs + recorded chronological/split + leakage policy + scoring; corrections append; replayed history is not new proof |
| Bench | pinned benchmark tasks + metrics + repeated trials + environment fingerprint + resource budgets; retain failed cells + outputs + timing |
| Promote (optional) | an explicit, separately authorized write-back of a winning configuration; never implied |
| Accumulate | every cell keeps its specification, assignment, traces, and scores for later reuse |

**Not compatible by design:** silent memory writes as promotion; replaying a recorded trajectory as proof; mid-run edits of the same spec hash (Goodhart); oracles that write the graded lane; pruning failed cells; treating promotion as the purpose or guarantee of an experiment.

## Basic / minimum units & syntax

**Units:** **spec** → **cell** → **oracle**. Promotion is an optional downstream action, not a unit of the core.

| Unit | Role |
|---|---|
| **spec** | Content-addressed experiment: tasks, one variable cluster, `k`, policy |
| **cell** | One `(assignment × repetition)` run of the agent configuration; exactly one [`trace`](traceability.md) |
| **oracle** | Read-only grader with identity and recorded input references |

**Form:** usage by family.

### Register executables (prerequisite)

`experiment.define` refers only to registered executables. Register id + version + kind + source/prebuilt artifact + adapter + entrypoint + input/output schema + artifacts + pinned toolchain + recorded environment + required authority + reversibility/irreversibility + provenance + cleanup/lifetime; content-address what can be pinned. Registered executables include tasks, variant constructors, hooks, oracles, binary libraries, and language bindings; recorded environment + authority are part of reproducibility, not silent ambient access.

**Restricted-language variants.** Variables are explicit. Replacement may substitute registered valid versioned instructions/constructs with another registered valid version; invalid replacements are rejected. Unsupported or disabled language features are not silently emulated. Binary libraries + `bind` require pinned binaries + reviewed bindings or adapters + pinned ABI/toolchain + provenance; no silent rebuild from unpinned source. Agent execution can implement reviewed shims inside `authority`, `history`, `concurrency`, and recorded environments; implementation possibility is not verified compatibility.

### Pin / vary / run

| Usage | Meaning |
|---|---|
| `experiment.define --k N --cluster <one> <task...>` | Content-addressed spec; exactly one variable cluster; `k ≥ 1` |
| `experiment.run_cell <spec_id> <assignment> <repetition>` | Run one cell of the agent configuration; `0 ≤ repetition < k` |

### Grade / compare

| Usage | Meaning |
|---|---|
| `experiment.oracle <cell_id> <oracle_id>` | Read-only grader; records its input references |
| `experiment.compare <spec_id> [--metric name...]` | Project pass, cost, and time from recorded rows |

### Promote (optional)

| Usage | Meaning |
|---|---|
| `experiment.promote <spec_id> <winner>` | Explicit write-back under [`authority.md`](authority.md); not a guarantee of the experiment |

**Syntax:** mid-run edits mint a **new** spec hash. Every cell is one trace whose spans follow [`traceability.md`](traceability.md) **Span kinds** — a transition is a span, an oracle result is an event — and comparison aligns on the transition path, not on message order. Run the **task**; never replay a recorded trajectory as fake proof. Failed cells stay visible. Oracles never write the graded lane. Randomness is preserved as trials. Cells are comparable only when the environment fingerprint is pinned at cell start; otherwise variance belongs to the environment, not the agent. An experiment accumulates reproducible data; promotion happens only by an explicit, authorized action, and is never assumed.
