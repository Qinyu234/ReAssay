# `workflow`

Standard shape: **Definition → Necessity → Supported → Basic / minimum units & syntax**.

Survey evidence: [`engineering/research/workflow_product_survey.md`](engineering/research/workflow_product_survey.md), [`engineering/research/microsoft_agent_survey.md`](engineering/research/microsoft_agent_survey.md). Upstream: [`engineering/reference/upstream/`](engineering/reference/upstream/).

## Definition

`workflow` is **recorded, agent-centric control**: a small whitelist of step patterns that kick an agent forward one step at a time, resumable after a crash.

## Necessity

A model has no autonomous, persistent control loop; it is kicked one step at a time. A durable workflow records the sequence, gates, retries, and budgets around those kicks without introducing a hidden supervisor.

## Supported

| Family | Supported examples (upstream) |
|---|---|
| Sequence | Plan/todo ordered steps; Temporal sequential activities |
| Retry until check | Fix-until-green; bounded test loops |
| Parallel try | Fan-out / race subagents; Magentic multi-agent (reference only); Temporal parallel shape |
| Gate human | Plan-exit confirm; Magentic co-planning and action guards; `WaitingHuman` |
| Resume | Durable history plus replay honesty (Temporal); kill-9 recovery via recorded events |
| Bound cost | Max iterations, fan-out, wall clock, tokens |

**Not compatible by design:** a free-form visual DAG as constitution; a hidden in-memory supervisor; orchestration stored only in chat; unbounded `while true`; distributed compensation sagas that fake external undo; requiring filesystem or workspace snapshots for every step.

## Basic / minimum units & syntax

**Units:** **spec** → **step** → **pattern** → **event**.

| Unit | Role |
|---|---|
| **spec** | Content-addressed `WorkflowSpec` (steps and budgets) |
| **step** | One recorded agent kick with optional input/output references |
| **pattern** | `series`, `loop`, or `fanout` only |
| **event** | Recorded row used for resume (no private supervisor memory) |

**Form:** whitelist patterns only. Usage by family.

### Sequence / retry / parallel

| Usage | Meaning |
|---|---|
| `series <step...>` | Sequential; first failure halts |
| `loop --max N <body> --oracle <id> [--counter start]` | Bounded act → oracle → retry |
| `fanout --mode all\|race <branch...> [--join-oracle id]` | Parallel branches; join all or take the first winner |

### Gate / resume / budgets

| Usage | Meaning |
|---|---|
| `gate <step_id>` | Human approval boundary → `WaitingHuman` |
| `resume <workflow_run_id>` | Pure function of recorded events (no private supervisor memory) |
| `budgets [--wall-ms N] [--tokens N] [--max-iterations N] [--max-fan-out N]` | On the `WorkflowSpec`; stop when a budget is exceeded |

**Syntax:** `workflow` is agent-centric and stays decoupled from `filesystem`, `workspace`, and snapshot layout. It orchestrates agent kicks and records their outcomes; a step may use those objects, but the pattern never requires them. Whitelist patterns only. Any reference passed between steps is recorded (`snap_id`, blob, or context id), never a side channel. On every resume or step, re-check [`authority.md`](authority.md) and [`concurrency.md`](concurrency.md); irreversible steps halt honestly. Editing a spec mints a new hash. A gate approves intent only; it never authorizes the irreversible steps inside the plan.
