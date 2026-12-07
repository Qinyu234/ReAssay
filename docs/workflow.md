# `workflow`

Standard shape: **Definition → Necessity → Supported → Basic / minimum units & syntax**.

Reference: [`reference/README.md`](reference/README.md). Upstream captures: [`reference/upstream/`](reference/upstream/).

## Definition

`workflow` is **durable recorded control + dataflow**, not merely recorded control flow over agent kicks. A run pins a workflow `spec`; `step`s receive explicit inputs, produce explicit outputs or artifacts, and are connected by `transition`s and data mappings. **Agent kicks are one step kind, not the only kind.** State is projected from `history`; no hidden supervisor or in-memory orchestration is canonical.

A step can be `agent`, `tool`, `human`, `code`, `subworkflow`, `event`, `wait`, `transform`, `condition`, or `terminal`, where supported. A `spawn_child` agent call is inside an `agent` or `subworkflow` step; it does not replace workflow scheduling, retries, dataflow, human gates, event waits, or recovery.

## Necessity

A single model turn or subagent cannot provide durable sequencing, checkpointing, replay, retries, timeouts, cancellation, error routing, typed data exchange, parallel joins, event waits, human gates, versioning, or child-run lifecycle. A bare CFG over agent kicks also omits payloads, output schemas, per-step authority, recorded attempts, and failure semantics.

Reuse proven definitions/designs from n8n-style node graphs, data mapping, error outputs, triggers, waits, subworkflows; Temporal-style durable execution, event replay, activities, retries/timeouts, signals, child workflows, cancellation, versioning; and other mature schedulers where compatible. Adapt them to canonical `step` / `transition` / `event` / `attempt` / `data` / `run` / `compensation`, under `authority`, `concurrency`, `trace`, history restoration, and simplicity; no incompatible new primitive, hidden supervisor, free-form second constitution, or runtime dependency. Bounded design keeps the kernel small.

## Supported

| Family | Required design |
|---|---|
| **Shapes** | `series(steps[])`; bounded `loop(body, check, max_iterations, ...)`; `fanout(branches[], mode=all|race, ...)`. `fanout --mode all|race` is the CLI rendering. `series`, `loop`, `fanout` are patterns lowered to `transition`s, not separate kernels. `chain`, `cycle`, `fork-join`, `fork_join`, `concu`, `all`, `parallel`, `race`, `first`, `first-winner` names, if exposed by an adapter, are aliases only; `all`, not `concu`, is canonical. |
| **Fanout** | `all` waits for every branch; `race` adopts the first valid winner. Branch inputs, outputs, ordering, cancellation, join policy, max-fan-out, concurrency, and loser effects are explicit. `all` outputs are keyed by branch id unless recorded otherwise; `race` records which branch won. `loop` and `fanout` are bounded; dynamic fanout has a max. Cancel losers when safe; never pretend already-started irreversible effects were rolled back. |
| **Control** | Conditions / switch, merge, series, loop, fanout, error routes / outputs, halt/fail/continue, event waits, timers, schedules, triggers, cancellation, child workflows, subworkflows, human gates. No unbounded `while true`. Cycles require exit + budget; retry is separate from workflow cycle retry. |
| **Step contract** | Id, kind, input/output schema, input mapping, output mapping, artifact/reference outputs, authority scope, timeout, cancellation, retry policy, error policy, compensation policy, idempotency key where relevant, version. A `kick` is not just an agent prompt; it is a recorded activity invocation. |
| **Data** | Typed dataflow; explicit transformations; references to `history`, blobs, context, workspace, artifacts; per-step inspectable input/output; schemas validated at boundaries. Hidden globals, silent mutation, and unrecorded side channels are forbidden. Agent output must satisfy its declared contract. |
| **Reliability** | Retry policy: max attempts, retryable vs permanent failure, backoff, jitter, retry budget. Timeouts: schedule-to-start, start-to-close / execution, heartbeat, schedule-to-close / overall where applicable. Attempts are recorded. Retry only when safe; idempotency key + dedup + `max_wait`; uncertain irreversible outcome halts for human, never blind retry. |
| **Events / triggers** | Manual, app event, webhook, schedule / cron, polling, event subscription, subworkflow, agent trigger; event payload schema; event deduplication; scheduling timezone; cancellation. Triggering does not widen `authority`; runs record source and correlation. Host scheduling may be an adapter, not an extra kernel object. |
| **Human** | `human` gates / waits / signals / approvals; concrete operation + args; revision feedback; steer / interrupt / cancel; take back queued work. Human guard approves intent only; it is not batch authorization. Irreversible effects recheck `authority` at effect commit. |
| **Subagent** | Bounded child context, tools, preset, model, budget, output contract, retry, timeout, cancellation, result join. Child authority = parent ∩ request; revocation cascades; cancellation / parent stop cascades. Spawn/send/followup/interrupt/stop/wait/list/resume/join, when exposed, are recorded step operations, not hidden IPC. No unbounded inter-agent mesh. |
| **Replay / versioning** | Content-addressed `spec`; recorded commands/events/results; deterministic workflow logic; nondeterminism belongs in recorded activities; replay reconstructs state without re-running completed activities. `state_scrub` restores recorded state; `reexec` is honest re-execution in an isolated fork only when allowed and never as fake proof. In-flight runs pin recorded version or replay-compatible patch; breaking changes need versioning; reordered/added/removed durable calls need explicit version handling; editing a spec for new work mints a new hash; replay-test old histories. |
| **Compensation** | No distributed saga that fakes external undo. Reversible recorded effects may have explicit compensation; irreversible markers cannot be erased. Compensation is opt-in, authorized, ordered, recorded, and checks irreversible markers; failed compensation halts honestly. |
| **Observability** | Per-run, per-step, per-attempt status, timing, error, input/output references, cancellation, retry count, correlation. `trace` projects recorded `history`; it is not canonical workflow state. `experiment` may evaluate workflow runs but does not redefine workflow semantics. `human_interface` full visibility can expand concrete/rewritten args, accepted calls, instructions/context supplied, authority checks + constraints, provenance, model/preset, outputs/results/artifacts, errors, omissions/redactions; collapsed summaries hide no recorded decision-relevant facts. |

**Not compatible by design:** subagent-only orchestration; hidden in-memory supervisor; chat transcript as orchestrator; silent side effects; unrecorded nondeterminism; unbounded loops / fanout; silent irreversible retry; blanket plan approval; mid-run silent spec edits; fake undo; pure-copy visual DAG; layout-only versioning. A visual DAG may render a canonical recorded spec, but free-form canvas editing does not replace type checks, boundedness, authority, recorded data, or replay-compatible versioning.

## Basic / minimum units & syntax

**Units:** **spec** → **step** → **transition** → **event** → **attempt** → **data** → **run** → **compensation**.

**Retained primitive:**

```text
transition <from> -> <to>
  --guard auto|human|counter|error|event
  --kick <step>
  --in <mapping>
  --out <mapping>
  --on-error halt|fail|continue|<node>
```

The currently minimal accepted form remains `transition <from> -> <to> --guard auto|human|counter --kick <step>`; added clauses above name required semantics, not claim implemented vendor parity. `<from>` / `<to>` are node ids; initial node is `s0`; a node with no outgoing edge ends its branch. Budgets on `WorkflowSpec` are implicit `counter` guards on every transition. A fork-join / fanout `kick` is a bounded batch; `all` / `race`, concurrency, cancellation, and result join semantics are explicit. `guard` checks are separate from per-step retry.

**Shorthands lowering to `transition`:**

```text
series(steps[])
loop(body, check, max_iterations, ...)
fanout(branches[], mode=all|race, ...)
fanout --mode all|race ...
```

**Evaluation:**

1. On every taken transition, evaluate guard, check `authority`, `concurrency`, inputs, cancellation, and budgets.
2. Kick a bounded activity with recorded inputs; record attempts, outputs, errors, retries, timing, cancellation, and result references.
3. Apply output mapping; route success / error / event / human outcomes; checkpoint from `history`; recover by replay, not rebuilding hidden memory.
4. On `series`, proceed in recorded order; on `loop`, iterate only while check holds and budget remains; on `fanout mode=all`, wait all; on `fanout mode=race`, accept first valid winner and cancel losers when safe.
5. Before an irreversible effect, verify concrete authorization, rewritten arguments, ownership, ordering, idempotency / dedup, `max_wait`, cancellation, and irreversible-marker checks. If outcome is uncertain, halt.
6. Re-check `authority` on every transition, session fork or rewind, child spawn, and effect commit; old approvals do not travel.

**State:** `state = (last event's `to`, that event's recorded coordinate vector, explicitly mapped data references, pinned spec version, pending waits/timers, attempts, cancellation, budgets)`. Coordinates include `snap_id`, `ctx_seq`, blob/artifact ids, context ids, child run ids, event ids when present. No private supervisor memory. References passed between transitions are recorded, never side channels. Editing a spec mints a new hash for new runs; changing in-flight runs requires recorded replay-compatible patching, not silent mutation.
