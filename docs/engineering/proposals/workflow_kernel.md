# Minimal workflow kernel (D2 draft)

**Status:** D2 design after the owner selected the in-house minimal kernel on 2026-12-08 and chose the initialization/default option for every micro-decision. Documentation sync and slimming come first; schema and code follow. Not law until reconciled into `docs/workflow.md` (done) and the engineering contracts.

**Selected direction:** one native ReAssay kernel on canonical append-only `history`; no external durable runtime. `experiment` stays a thin parameter matrix + registered script + evaluation matrix over workflow cells.

## 1. Fixed boundaries

- **Exactly three base operators:** `series`, bounded `loop`, and `fanout(all|race)`. Operator policy may be rich; no new base primitive and no pipeline DSL.
- **A step is an initialization leaf.** One step initializes one versioned agent profile with explicit input and records its output contract. Established step definitions are copied, not invented.
- **A profile is a pure initialization bundle.** `preset`, `model_spec`, and `auth`. It is not a runtime system, behavior model, or hidden controller. Bottom-level versioning is increment by one.
- **Memory is a `preset` component.** The only interface is append and inject; storage and retrieval are implementation choices.
- **Skills and instruction files belong to the workspace/environment.** Progressive disclosure is the agent reading files at run time.
- **Permissions are external.** `auth` initializes a requested scope; the external authority enforces it.
- **Specs are immutable at run time.** A changed spec interrupts the workflow and belongs to `series` policy: stop/restart with a new spec hash, never an in-flight patch.
- **Environment is associated `history`.** For a run or cell, the environment is the set of `history` modules judged to carry the association. No associated history means an explicit black-box environment.

## 2. Minimal objects

| Object | Minimum meaning |
|---|---|
| `spec` | Content-addressed operator tree plus step definitions and profile references. Immutable. |
| `step` | One leaf: a profile ref (`profile_id@version`), input mapping, output contract, timeout, retry policy, cancellation, error policy, idempotency key where relevant. |
| `run` | One spec hash plus its associated environment refs and recorded state. |
| `attempt` | One recorded execution of a step. Retries create attempts, not silent overwrites. |
| `event` | Recorded transition, status, error, cancellation, or human action. |
| `data` | Typed references only: history, blobs, context, workspace, artifacts. No hidden globals. |
| `compensation` | Optional recorded inverse for reversible effects; never a fabricated external undo. |

Non-agent leaves (`tool`, `human`, `code`, waits, timers, triggers) are not in the minimal kernel. They remain candidates for later slices; an agent step may contain tool calls and human approval internally.

## 3. Operator policies

### `series`
- Runs child steps or operator trees in recorded order.
- Failure policy is explicit: halt, continue, or route to an error branch.
- A spec change interrupts the series; the new spec hash starts a new run. The old run remains visible.
- Client cooperation may be needed for steer, cancel, approval, and inspection; those commands are recorded, not hidden IPC.

### `loop`
- Requires a body, an explicit check, `max_iterations`, and a budget.
- Unbounded loops are forbidden.
- Each iteration records its attempt and exit reason.
- A failed check is a recorded outcome, not an implicit exception.

### `fanout`
- `all` waits for every branch; `race` adopts the first valid winner.
- Branch outputs are keyed by branch id. `race` records the winner; losers are cancelled when safe.
- Maximum fan-out and maximum concurrency are explicit.
- Starting an irreversible effect is never described as rolled back.

## 4. Lifecycle

1. Define a spec; it receives a content hash.
2. Start a run that pins the spec hash and its associated environment.
3. Evaluate the operator tree. A step initializes its profile version, passes explicit input, and receives an output that must satisfy the declared contract.
4. Record step status, attempts, timing, errors, retries, cancellation, and data references in `history`.
5. Recover by replay from `history`; never rebuild hidden supervisor memory.
6. On a spec change, interrupt the series and start a new run with a new hash.

## 5. OTel

- OTel is the highest-priority projection and vocabulary for workflow and experiment observability.
- Canonical `history` remains the source of truth; OTel never becomes a second source.
- Every step, attempt, transition, and operator outcome emits recorded spans or events with explicit gaps when data is absent.
- Mock or injected events are beta and deferred; their OTel definition should be pinned before any implementation.

## 6. Workspace fact templates

The code workspace has three instruction-file conventions: OpenAI Codex `AGENTS.md`, Anthropic Claude Code `CLAUDE.md`, and Google Gemini CLI `GEMINI.md`. These are environment facts, not agent-profile configuration.

- Discover hierarchically and record which file and directory supplied each instruction.
- Preserve provenance; do not translate one vendor format into another or silently merge them.
- Instruction files grant no permission and do not widen the profile.
- Skills follow the same rule: availability in the environment, not injected profile state.

## 7. Explicit non-goals

- No hidden supervisor or in-memory canonical orchestration.
- No pipeline DSL or free-form second constitution.
- No in-flight spec mutation or separate patch system.
- No mock-event implementation before the OTel definition.
- No experiment environment truth beyond associated `history`.
- No tool/human/code leaf kinds in the minimal kernel until a concrete need is shown.

## 8. Micro-decisions (resolved)

The owner chose the initialization/default option for every item on 2026-12-08.

1. A step may **not** override profile fields; inputs are data, not configuration.
2. Interruption/restart belongs to `series`.
3. `loop` re-initializes the profile each iteration for reproducibility.
4. `fanout` branches are nested operator trees.
5. Which `history` modules count as the environment for a cell belongs to E1 and must be explicit; unlisted means black box.
6. Client cooperation is recorded commands, with no hidden side channel.

## 9. Acceptance for D2

- `docs/workflow.md` is revised to match the selected minimal kernel.
- Spec hashing is stable and testable.
- `series`, bounded `loop`, and `fanout(all|race)` have recorded-policy tests, including failure, cancellation, and loser handling.
- Crash/replay tests recover from `history` without hidden memory.
- OTel emission tests cover step, attempt, transition, and explicit gaps.
- The owner accepted the initialization/default decisions on 2026-12-08. Schema and code work follows the docs-first plan, after documentation sync and slimming.
