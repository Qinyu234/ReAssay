# `traceability`

Cross-cutting observability and recoverability document. Not a tool schema and not canonical storage.

**Naming:** `traceability` is the concept and filename; `trace` is the short alias and projection name. Renaming the CLI is a separate alias migration and is not implied.

**Owns:** the OTel schema and span vocabulary shared with `experiment`, plus the read-only projections used by the time scrubber and human views. `history` borrows the row shape for correlation; its semantics stay time travel, not telemetry.
**Does not own:** context or effect history, permission decisions, rollback, or the UI information architecture.

## Definition

`trace` is the **read-only OTel projection** over canonical records. It fixes the vocabulary: `trace_id`, `span_id`, `parent_span_id`, span links, resource attributes, timing, status, span events, and evaluation events and metrics.

**Priority:** OTel is the highest-priority projection and vocabulary for workflow, experiment, and human-visible traces. Mock or injected events are beta and deferred; their OTel definition must be pinned before implementation. Canonical `history` remains the source of truth, and OTel never becomes a second one.

## Necessity

OTel already defines distributed correlation and the GenAI and evaluation conventions. Reusing that vocabulary keeps `history` and `experiment` native to any OTel backend without making observability a second source of truth. Trace links what happened; it never becomes what happened.

## Selective retention + honest limits

Agent data is expensive under **current pricing and available financial capacity**. Dropping repetitive junk from future model-facing context, generated scratch, duplicate output, or exported telemetry reduces spend and improves data use **only if** canonical history, provenance, and recoverable source remain; selective curation never erases canonical records. `compact` shapes what the model sees, not what happened. Failed cells, failed outputs, variance, environment, and timing stay recorded. **Full protection** means complete append-only provenance plus restoration for recorded reversible scope — not absolute permission or perfect recall.

Reconstruction is selective in practice. Unrecorded content, secrets and redactions, external changes, irreversible effects, unrecorded randomness, expired access, retention loss, sampling of exported telemetry, or insufficient snapshots leave explicit gaps. `reexec`, when separately allowed, can diverge through randomness, a changed environment, or concurrent ordering. Concurrency conflicts and irreversible or external effects can defeat compensation; no absolute undo is claimed. Missing and incomplete records stay visible rather than filled in.

## Supported

| Family | Current rule |
|---|---|
| Correlation | `trace_id`, `span_id`, `parent_span_id`; a fork, retry, or child session is linked, not guessed. |
| Experiment view | A cell is one trace, a workflow transition is one span, and oracles emit `gen_ai.evaluation.*` events; see **Span kinds**. |
| Projection | Facts are keyed by `(context_id, seq)` or `(snap_id, hlc)` / `read_time`; the client holds no private history math. |
| Full visibility | Expandable human views retrieve the recorded facts behind any card — instructions, accepted calls and rewritten args, tool results, authority checks, provenance, errors, model/preset, outputs, status, and correlation; collapsed summaries are not canonical, and omissions, truncation, redactions, or unavailable source are shown honestly. |
| Time scrub | The bottom scrubber selects a projection point; restore remains a [`history.md`](history.md) action. |
| Streaming | Notifications carry ids and HLC; payload-bearing stream deltas are the explicit exception; stream rendering cannot silently erase source or turn a gap into a filled fact. |
| Export | A future adapter may export the same rows; export is not a dependency of local history. |

**Not compatible by design:** trace as a canonical replay store; mutating history through a trace row; inferred client-side state; sampling away the local record needed to reconstruct; treating a UI card as the source of truth; inventing non-OTel ids for experiment runs; flattening a transition into an attribute of its kick.

## Basic / minimum units & syntax

**Units:** **trace** → **span** → **event** → **projection**.

| Unit | Role |
|---|---|
| **trace** | Correlated observation set for one run or turn. |
| **span** | Start/end row with status, timing, attributes, and parent/child correlation. |
| **event** | Point-in-time row attached to a span or trace. |
| **projection** | Re-queryable read model keyed by canonical ids and a consistent time point. |

### Span kinds

| Kind | Span name | Parent | Carries |
|---|---|---|---|
| `run` | `experiment.cell` or `workflow.run` | — | spec hash, assignment, repetition, environment fingerprint |
| `transition` | `workflow.transition` | `run` | `from`, `to`, `guard`, guard outcome |
| `kick` | `agent.kick` | `transition` | step id, input references (`snap_id` / `ctx_seq`) |
| `tool` | the tool name | `kick` | args reference, status, exit/signal, truncation |
| `oracle` | `experiment.oracle` | `run` | oracle id, input references, score |

A `transition` is a **span, not an attribute**, of a `kick`: the failing `tool` sits under a `kick` under a `transition`, so an experiment can read *why* a cell failed instead of inferring it.

### Experiment shape

```text
trace   cell: spec_id, assignment, repetition
├── span   transition  s0 -> s1
│     └── span   kick
│           └── span   tool
├── span   transition  s1 -> s2
│     └── span   kick
│           └── span   tool
└── event  oracle.result
```

1. **A cell is one trace.** `trace_id` is minted at cell start; `spec_id`, `assignment`, and `repetition` are resource attributes, not a separate id system.
2. **A transition is the unit an experiment compares.** Two cells with the same spec but different paths differ *at* transitions; `experiment.compare` aligns cells by **transition path**, not message order, and cells are path-comparable only when `spec_id` and the environment fingerprint match — otherwise the difference belongs to the environment, not the agent.
3. **An oracle result is an event with `gen_ai.evaluation.*` attributes** — `name`, `score.value`, `score.label`, `explanation` — so a generic OTel backend charts it without a custom schema.

**Current contract:** `context` and `history` stay canonical and `trace` only correlates and projects. One schema, three views: `history` adds snapshot anchors and tx order, `experiment` adds experiment and evaluation attributes, with no parallel id systems. Rows are append-only, so a correction is a new event, never an `UPDATE`. A view never invents state: it resolves canonical ids, `read_time`, or `(context_id, seq)`. Trace cannot grant permission, consume an authorization, or perform a rollback. Missing spans are shown as gaps, never filled by heuristics. Retention and sampling may reduce exported telemetry, but local reconstruction never depends on sampled data. Rows carry actor/source attributes so model, human, and tool effects stay distinguishable.

## Extension boundary

External OTel export, metrics, logs, sampling, retention tiers, and richer span schemas may be added; they must keep the projection read-only and canonical reconstruction possible without the trace backend. Process and resource attributes (exit code, signal, truncation, port and build-directory keys, container image) are candidates.

## Not owned

**Canonical conversation and effect records:** [`session.md`](session.md), [`history.md`](history.md). **Permission and approval:** [`authority.md`](authority.md). **Concurrency claims:** [`concurrency.md`](concurrency.md). **UI places, routes, and interaction:** [`human_interface.md`](human_interface.md).
