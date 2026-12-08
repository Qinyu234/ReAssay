# `workflow`

Standard shape: **Definition → Necessity → Supported → Basic / minimum units & syntax**.

Reference: [`reference/README.md`](reference/README.md). Upstream captures: [`reference/upstream/`](reference/upstream/).

## Definition

`workflow` is **durable recorded control + dataflow** over canonical [`history`](history.md). A run pins an immutable workflow `spec`; a `step` initializes one versioned agent profile with explicit input and records its output; `series`, bounded `loop`, and `fanout(all|race)` compose steps. State is projected from `history`; there is no hidden supervisor and no in-memory canonical orchestration.

A `step` is an **initialization leaf**, not an authoring system. It references a globally registered profile version and does not inline a second agent definition. Inputs are data, not configuration: a step does not override profile fields. The agent step may use tools, subagents, human approval, and memory internally; those are agent-system concerns, not new workflow primitives.

## Necessity

A single model turn or subagent cannot provide durable sequencing, checkpointing, replay, retries, timeouts, cancellation, error routes, typed data exchange, parallel joins, versioning, or child-run lifecycle. A bare control graph over agent kicks also omits payloads, output contracts, per-step authority, recorded attempts, and failure semantics.

Reuse proven designs from durable execution, node graphs, and schedulers: recorded attempts, retry/timeout, cancellation, child runs, event replay, versioning, explicit data mapping, and error routes. Adapt them to canonical `spec` / `step` / `attempt` / `event` / `data` / `run` / `compensation` under `authority`, `concurrency`, `traceability`, and history restoration. Do not add an incompatible primitive, hidden supervisor, free-form second constitution, or runtime dependency.

## Supported

| Family | Required design |
|---|---|
| **Operators** | Exactly three base operators: `series`, bounded `loop`, and `fanout(all\|race)`. Operator policy may be rich, but it does not add a base primitive. Other control shapes lower to `transition`; there is no pipeline DSL. `chain`, `cycle`, `fork-join`, `parallel`, `race`, `first-winner`, and similar adapter names are aliases only. |
| **`series`** | Runs child steps or operator trees in recorded order. Failure policy is explicit: halt, continue, or route to an error branch. A spec change interrupts the series: stop or restart with a new spec hash; never patch the in-flight spec. Client cooperation for steer, cancel, approval, and inspection is a recorded command, not hidden IPC. |
| **`loop`** | Requires a body, an explicit check, `max_iterations`, and a budget. Unbounded loops are forbidden. Each iteration re-initializes its profile and records its attempt and exit reason. A failed check is a recorded outcome, not an implicit exception. |
| **`fanout`** | `all` waits for every branch; `race` adopts the first valid winner. Branch outputs are keyed by branch id; `race` records the winner and cancels safe losers. Maximum fan-out and maximum concurrency are explicit. A branch is a nested operator tree, not a new primitive. Never describe an already-started irreversible effect as rolled back. |
| **Step contract** | Id, referenced `profile_id@version`, input reference/mapping, output contract, timeout, retry policy, cancellation, error policy, idempotency key where relevant, and version. No inlined profile and no per-step field override. |
| **Data** | Typed dataflow; explicit mappings; references to `history`, blobs, context, workspace, and artifacts; per-step inspectable input/output; schema validation at boundaries. Hidden globals, silent mutation, and unrecorded side channels are forbidden. Agent output must satisfy its declared contract. |
| **Reliability** | Retry: max attempts, retryable vs permanent failure, backoff, jitter, budget. Timeouts: schedule-to-start, execution, heartbeat, overall. Attempts are recorded. Retry only when safe; idempotency key + dedup + `max_wait`; an uncertain irreversible outcome halts for a human, never blind retry. |
| **Replay / versioning** | Content-addressed immutable `spec`; recorded commands, events, and results; deterministic workflow logic; nondeterminism belongs in recorded activities. Replay reconstructs state without re-running completed activities. `state_scrub` restores recorded state; `reexec` is honest isolated re-execution, never fake proof. A changed spec is a new hash and a new run. |
| **Compensation** | No saga that fakes external undo. Reversible recorded effects may have explicit, ordered, authorized compensation; irreversible markers cannot be erased. Failed compensation halts honestly. |
| **Observability** | Per-run, per-step, per-attempt status, timing, error, input/output references, cancellation, retry count, and correlation. OTel is the highest-priority projection vocabulary; `traceability` projects recorded `history` and is never canonical. `experiment` may evaluate workflow runs but does not redefine workflow semantics. |

**Deferred:** non-agent leaves (`tool`, `human`, `code`, `event`, `wait`, `transform`, `condition`, `terminal`) are not in the minimal kernel. An agent step carries those operations internally until a concrete need justifies a separate leaf. Mock or injected events are beta; their OTel definition must be pinned before implementation.

**Not compatible by design:** subagent-only orchestration; hidden in-memory supervisor; chat transcript as orchestrator; silent side effects; unrecorded nondeterminism; unbounded loops or fanout; silent irreversible retry; blanket plan approval; mid-run silent spec edits; fake undo; pure-copy visual DAG; a second workflow engine. A visual DAG may render a canonical recorded spec, but free-form canvas editing does not replace type checks, boundedness, authority, recorded data, or replay-compatible versioning.

## Basic / minimum units & syntax

**Units:** **spec** → **step** → **attempt** → **event** → **data** → **run** → **compensation**. `transition` is the lowered control edge, not an authoring primitive.

**Spec:** content-addressed operator tree plus step definitions and pinned `profile_id@version` references. The spec hash covers the operator tree, step contracts, profile versions, and declared environment references.

**Operators:**

```text
series(steps[])
loop(body, check, max_iterations, budget)
fanout(branches[], mode=all|race, max_concurrency)
```

**Evaluation:**

1. Start a run with a pinned spec hash and declared environment references.
2. Evaluate the operator tree. On `series`, proceed in recorded order. On `loop`, iterate only while the check holds and budget remains. On `fanout mode=all`, wait for every branch; on `fanout mode=race`, accept the first valid winner and cancel safe losers.
3. Initialize the step's `profile_id@version`, pass explicit input, and record the attempt, output, error, retry, timing, cancellation, and result references.
4. Check `authority` and `concurrency` on every step, retry, cancellation, child spawn, and effect commit. Old approvals do not travel.
5. Before an irreversible effect, verify concrete authorization, rewritten arguments, ownership, ordering, idempotency/dedup, `max_wait`, cancellation, and irreversible markers. If the outcome is uncertain, halt.
6. Recover by replay from `history`, never by rebuilding hidden supervisor memory.

**State:** `state = (current operator position, recorded data references, pinned spec version, pending attempts, cancellation, budgets)`. References include `snap_id`, `ctx_seq`, blob/artifact ids, context ids, child run ids, and event ids when present. No private supervisor memory. References passed between steps are recorded, never side channels.

**Environment:** a run or cell belongs to the set of `history` modules judged to carry the association. With no associated history, the environment is an explicit black box. See [`experiment.md`](experiment.md). Instruction files such as `AGENTS.md`, `CLAUDE.md`, and `GEMINI.md` are workspace facts, not workflow configuration or profile fields; they grant no permission.
