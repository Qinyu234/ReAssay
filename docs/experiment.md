# `experiment`

Standard shape: **Definition → Necessity → Supported → Basic / minimum units & syntax**.

Reference: [`reference/README.md`](reference/README.md). Upstream captures: [`reference/upstream/`](reference/upstream/).

## Definition

`experiment` is **reproducible evaluation with a minimal core**: a **parameter matrix**, a **script**, and an **evaluation matrix**. Cells run assignments from the parameter matrix; read-only oracles score outputs into evaluation results. Nothing else is in the core. It does not promise promotion.

## Necessity

Base models change quickly, agent changes are usually unproven, and model actions can be irreversible; honest, reproducible trials separate improvement from folklore. Model randomness is recorded as `k` trials rather than smoothed into fake determinism. Reuse mature evaluation definitions; **A/B test, backtest, and bench compatibility are priority**, without inventing a separate evaluation framework.

The hard parts are setup, reuse of mature designs, permission safety under script registration, and the agent-system boundary. `workflow` and `experiment` are selected jointly, **workflow first**; see [`D1`](engineering/proposals/workflow_and_experiment_selection.md). Agent-system concerns are model turn, session/context, tools, subagents, and presets; workflow owns durable control + dataflow; experiment only chooses matrix + script + evaluation.

## Supported

| Family | Supported examples (upstream) |
|---|---|
| Registered script | Pinned script or prebuilt artifact; reviewed adapter; explicit inputs/outputs; toolchain + environment; authority + reversibility; provenance + lifecycle; registration safety |
| Pin task | Golden, benchmark, regression, backtest, or evaluation case with recorded inputs |
| Vary one cluster | A/B test or ablation over model / preset / instructions / budget / pace / playbook |
| Repeat | pass@k, repeated trials, A/B test, backtest, bench; preserve environment + variance |
| Grade | test suites, golden diffs, LLM judges recorded as evaluation calls, regression/performance/scoring checks |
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
| **spec** | Content-addressed experiment: `parameter_matrix`, registered `script`, `evaluation_matrix`, `k`, policy, environment + provenance |
| **cell** | One `(assignment × repetition)` run of the agent configuration; exactly one [`trace`](traceability.md) |
| **oracle** | Read-only grader with identity and recorded input references |

**Form:** usage by family.

### Registered script (prerequisite)

`experiment.define` refers only to a registered script. Register id + version + source or prebuilt artifact + adapter + entrypoint + input/output schema + artifacts + pinned toolchain + recorded environment + required authority + reversibility + provenance + cleanup/lifetime; content-address what can be pinned. Registration is an **authority operation**. Declared capabilities are not self-granted; no ambient secrets; runtime authority is checked per cell; unknown or unpinned code is denied. Failed or rejected registration is recorded.

### Pin / vary / run

| Usage | Meaning |
|---|---|
| `experiment.define --k N <parameter_matrix> <script> <evaluation_matrix>` | Content-addressed spec; explicit assignments; `k ≥ 1` |
| `experiment.run_cell <spec_id> <assignment> <repetition>` | Run one `(assignment × repetition)` cell; `0 ≤ repetition < k` |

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
