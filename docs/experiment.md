# experiment

`experiment` is an experiment instance: one workflow, its parameter assignment and environment, plus collected results. The minimum lifecycle is **instance → run → collect → analyze**.

The richer study schema below is an initial draft, not a fixed requirement. Do not add matrix or attribution machinery before the minimal loop needs it.

It does not execute steps itself. A cell starts or references one `workflow` run; the experiment records the cell, applies oracles, and compares results.

## Vocabulary

Use mature experiment-tracking terms. The object remains `experiment`, but its internals map to established vocabulary:

| ReAssay | Mature term | Meaning |
|---|---|---|
| `study` / instance | experiment, study | one configured experiment instance |
| `cell` | run, trial | one assignment and repetition |
| `assignment` | case, sample | one task input and parameter assignment |
| `oracle` | evaluator, scorer | read-only judgment producing metrics |
| `comparison` | report, analysis | aggregated metrics and variance |

Borrow shapes from MLflow runs/artifacts, Optuna study/trial, Ray Tune trial, and Inspect AI task/sample/scorer. Do not invent a new vocabulary where these already fit.

## Units

| Unit | Role |
|---|---|
| `study` | Immutable comparison protocol: baseline `workflow_id`, candidate `workflow_id`s, assignment matrix, repetitions `k`, oracle/metric matrix, and pinned environment snapshots. |
| `assignment` | One named input bundle and parameter assignment in the matrix. Materialized as a workflow input snapshot. |
| `cell` | One `assignment × repetition`. References exactly one workflow `run_id`; failed cells stay visible. |
| `oracle` | Registered read-only grader. It reads the run's recorded output snapshot and appends metric values; it never writes the graded lane. |
| `comparison` | Aggregation over cells of one study with the same environment fingerprint. It does not mutate runs or cells. |

## Minimal loop

| Step | Instruction | Result |
|---|---|---|
| Create instance | `experiment.define <study:file>` | `study_id` |
| Run | `experiment.run <study_id>` or repeated `experiment.run_cell` | workflow runs / cells |
| Collect | `experiment.oracle <cell_id> <oracle_id>` | metric result |
| Analyze | `experiment.compare <study_id>` | comparison |

## Study selection (initial draft)

A study compares a baseline workflow spec with one or more candidate specs. Each candidate must differ from the baseline on exactly one declared axis:

| Axis | What changes | What stays fixed |
|---|---|---|
| `agent_spec` | preset, model_spec, or auth_seed version | workflow graph, registered tools, assignments |
| `workflow` | graph topology or step policy | agent_specs, assignments, environment |
| `tool` | registered tool version or registration | workflow graph, agent_specs, assignments |
| `environment` | workspace or toolchain snapshot | workflow graph, agent_specs, assignments |

Changing more than one axis is still recorded, but the comparison is descriptive: it cannot attribute the result to one cause.

Default metrics are `task_score`, `duration`, `cost`, and `variance`. The experiment subject is the agent itself, so these four are compared before any aggregate score. Reliability studies use `k >= 3`; smoke studies may use `k = 1`. Oracles remain read-only and never write the graded lane.

## Instructions

| Instruction | Contract |
|---|---|
| `experiment.define <study:file>` | Register an immutable study. Returns `study_id`; `k >= 1`; pins baseline and candidate workflow versions and environment snapshots. |
| `experiment.run_cell <study_id:char+> <assignment_id:char+> <repetition:line>` | Start one workflow run for that cell; `0 <= repetition < k`. Returns `cell_id`. |
| `experiment.oracle <cell_id:char+> <oracle_id:char+>` | Run one registered read-only grader and append its result. |
| `experiment.compare <study_id:char+> [--metric <name:char+>]...` | Aggregate and compare cells with the same study and environment fingerprint. |
| `experiment.read <study_id:char+> [--assignment <assignment_id:char+>] [--limit <count:line>]` | Read study configuration and recorded cells. |
| `experiment.archive <study_id:char+>` | Seal the study. Existing cells and comparisons remain readable. |

## Composites

| Instruction | Contract |
|---|---|
| `experiment.run <study_id:char+> [--assignment <assignment_id:char+>]... [--repetition <line>]...` | Run selected pending cells; lowers to repeated `run_cell`. Fail closed on archived study. |
| `experiment.grade <study_id:char+> [--cell <cell_id:char+>]... [--oracle <oracle_id:char+>]...` | Run declared read-only oracles over recorded cells; lowers to repeated `oracle`. |
| `experiment.cancel <study_id:char+>` | Stop starting new cells; already started cells stay visible. |

## Boundaries

- `workflow` answers **how it ran**; `experiment` answers **what it is being compared against and how it is judged**.
- A study references a workflow definition, never an ad-hoc script embedded in the experiment.
- Exec registration and approval belong to `authority`. A study cannot grant execution rights.
- A mid-run edit creates a new workflow spec, study hash, or both. There is no in-place parameter or config mutation.
- The model under test never sees the study, assignments, oracles, metrics, or cell scores. It sees only its workflow input and projected context.
- File bytes belong to `filesystem`; snapshots and traces belong to `traceability`.
- Promotion is not part of `experiment`. It would be a separate authorized action and is never implied by a comparison.







