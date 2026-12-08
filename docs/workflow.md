# workflow

`workflow` is a runnable procedure. It answers: **what was done, in what order, with which inputs, and what came out.**

A workflow is the subject of an `experiment`. A single-session evaluation is a one-step workflow; `experiment` does not need a second execution engine.

## Source and version

A workflow is **code**, not a canvas document. The source is written in the restricted Python workflow API using `step`, `series`, bounded `loop`, and `fanout(all|race)`. It compiles to immutable graph IR.

The graph shown in the UI is a projection of that IR. Dragging nodes does not mutate a run; an edit produces new source and a new version. The version is the content hash of source plus compiled IR. The Python is never executed as arbitrary CPython; it is parsed and lowered by the Rust core.

## Units

| Unit | Role |
|---|---|
| `spec` | Immutable graph IR compiled from versioned workflow code: steps, edges, input/output references, budgets, and terminal conditions. An agent step references one versioned `agent_spec`; other steps are registered exec, human gate, wait, transform, or subworkflow. |
| `run` | One execution of one spec. Pins the spec hash, input snapshots, and authority scope. Returns `run_id`. |
| `step` | One attempt inside a run, with its own start, result or failure, and artifact references. |

A run is append-only. Its state is projected from recorded events and referenced `traceability` snapshots. Retry appends a new attempt; it never rewrites the failed one.

## Instructions

| Instruction | Contract |
|---|---|
| `workflow.define <spec:file>` | Compile workflow code to graph IR and register one immutable version. Returns `workflow_id`. |
| `workflow.start <workflow_id:char+> <input:file>` | Create a run from the spec and pinned input snapshots. Returns `run_id`. |
| `workflow.append <run_id:char+> <expected_seq:line> <event:file>` | Append one step, transition, result, failure, or terminal event. Fail closed on sequence mismatch or archived run. |
| `workflow.read <run_id:char+> [--from <seq:line>] [--to <seq:line>] [--limit <count:line>]` | Read recorded events in sequence order. |
| `workflow.archive <run_id:char+>` | Seal the run. Existing events remain readable. |
| `workflow.cancel <run_id:char+>` | Append a cancellation event; no new step starts. |
| `workflow.signal <run_id:char+> <signal:char+> <payload:file>` | Append an external signal event to the run. |
| `workflow.fork <run_id:char+> [--at <seq:line>]` | Create a new run from a recorded prefix; the source run stays unchanged. |

## Copy and fork

Copying a workflow spec is allowed: read the spec, optionally change it, then call `workflow.define`. Identical content produces the same content-addressed `workflow_id`; changed content produces a new `workflow_id`.

A run cannot be copied. `workflow.fork` creates a new run from a recorded prefix; it never duplicates live side effects or rewrites the source run.

## Graph and operators

A spec is a graph. Runtime reads only nodes, edges, events, and attempts.

| Layer | Constructs |
|---|---|
| Graph combinators (spec) | `series`, bounded `loop`, `fanout(all|race)` |
| Step policy (spec) | `retry`, `timeout`, `on_error` |
| Run control (runtime) | `cancel`, `signal`, `fork` |

Graph combinators build subgraphs; they are not runtime instructions. `loop` requires `max_iterations` and a budget. `fanout` requires an explicit join mode.

A checkpoint is `(run_id, seq, trace_id)`. It is a recorded boundary, not a second mutable state store. Resuming reads recorded events and referenced snapshots.

## Boundaries

- `workflow` executes and records. It does not grade or compare.
- `experiment` supplies assignments and repetitions, starts runs, and judges the recorded result.
- Session and exec permissions come from `authority`; a workflow cannot widen them.
- Workflow parameters live in the immutable spec. Changing a budget, retry rule, timeout, edge, or `agent_spec` requires a new `workflow.define`; existing runs are unaffected.
- File bytes belong to `filesystem`; snapshots and traces belong to `traceability`.







