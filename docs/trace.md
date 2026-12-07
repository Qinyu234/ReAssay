# `traceability`

Cross-cutting observability + recoverability document. Not a tool schema and not canonical storage.

**Naming:** `traceability` is the accurate concept name; `trace` remains the short document / projection name. Renaming the file or CLI would require separate alias + link migration and is not implied. What matters is not merely emitting OTel events but preserving enough honest provenance + recorded facts + recovery references to reconstruct what can be reconstructed.

**Owns:** the OTel schema and the span vocabulary shared with `experiment`, plus the read-only projections used by the time scrubber and the human views. `history` borrows the row shape for correlation; it does not take its semantics from here — its purpose is time travel, not telemetry.
**Does not own:** context or effect history, permission decisions, rollback, or the UI information architecture.

## Definition

`trace` is the **read-only OTel projection** over canonical records. It fixes the vocabulary: `trace_id`, `span_id`, `parent_span_id`, span links, resource attributes, timing, status, span events, and evaluation events and metrics.

## Necessity

OTel already defines distributed correlation and the GenAI and evaluation conventions. Reusing that vocabulary keeps `history` and `experiment` native to any OTel backend without turning observability into a second source of truth. Trace links what happened; it never becomes what happened.

## Selective retention + honest limits

Under `taste + model + scaffold`, agent data is expensive because of **current pricing + available financial capacity**. Removing repetitive junk accumulation from future model-facing context, generated scratch, duplicate output, or exported telemetry can reduce spend + improve data use **only if** canonical history + provenance + recoverable source remain; selective curation does not erase canonical records. `compact` shapes what the model sees, not what happened. Failed cells + failed outputs + variance + environment + timing remain. Full protection means complete append-only provenance + restoration for recorded reversible scope, not absolute permission or perfect recall.

Protection + reconstruction are selective in practice. Unrecorded content, secrets + redactions, external changes, irreversible effects, unrecorded randomness, expired access, retention loss, sampling of exported telemetry, or insufficient snapshots leave explicit gaps. `reexec`, when separately allowed, can diverge because of inherent randomness, changed environment, or concurrent ordering. Concurrency conflicts + irreversible/external effects can defeat compensation; no absolute undo, no claim that concurrency compensation restores everything. Missing + incomplete records remain visible rather than filled in.

## Supported

| Family | Current rule |
|---|---|
| Schema | OTel spans, events, links, resources, and attributes; `history` and `experiment` reuse the same row shape. |
| Correlation | `trace_id`, `span_id`, `parent_span_id`; a fork, retry, or child session is linked, not guessed. |
| History view | `history` rows add snapshot anchors and tx order; `trace` projects them without owning them. |
| Experiment view | A cell is one trace; a workflow transition is one span; oracles emit `gen_ai.evaluation.*` events. See **Span kinds** and **Experiment shape** below. |
| Projection | Facts are keyed by `(context_id, seq)` or `(snap_id, hlc)` / `read_time`; the client holds no private history math. |
| Full visibility | Expandable human views can retrieve recorded instructions/context, accepted calls + concrete/rewritten args, tool calls/results, authority checks, constraints, provenance, errors, model/preset, outputs, status, correlation; collapsed summaries are not canonical; omissions/truncation/redactions/unavailable source are shown honestly. |
| Time scrub | The bottom scrubber selects a projection point; restore remains a [`history.md`](history.md) action. |
| Streaming | Notifications carry ids and HLC; payload-bearing stream deltas are the explicit exception; stream rendering cannot silently erase source or convert a gap into a filled fact. |
| Export | A future adapter may export the same rows; export is not a dependency of local history. |

**Not compatible by design:** trace as canonical replay store; mutating history through a trace row; inferred client-side state; sampling away the local record needed for reconstruct; treating a UI card as the source of truth; inventing non-OTel ids for experiment runs; flattening a transition into an attribute of its kick.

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

A `transition` is a **span, not an attribute** of a `kick`. This is what lets an experiment answer *why* a cell failed: the failing `tool` sits under a `kick` under a `transition`, so the path is read, not inferred.

### Experiment shape

```
trace   cell: spec_id, assignment, repetition
├── span   transition  s0 → s1
│     └── span   kick
│           └── span   tool
├── span   transition  s1 → s2
│     └── span   kick
│           └── span   tool
└── event  oracle.result
```

Three rules:

1. **A cell is one trace.** `trace_id` is minted at cell start; `spec_id`, `assignment`, and `repetition` are resource attributes, not separate id systems.
2. **A transition is a span.** It is the unit an experiment compares — two cells with the same spec but different paths differ *at* transitions.
3. **An oracle result is an event with `gen_ai.evaluation.*` attributes** — `name`, `score.value`, `score.label`, `explanation` — so a generic OTel backend charts it without a custom schema.

### Compare

`experiment.compare` aligns cells by **transition path**, not by message order. Cells are path-comparable only when `spec_id` and the environment fingerprint match; otherwise the difference belongs to the environment, not the agent.

### Current rules

1. `context` and `history` remain the canonical stores. `trace` only correlates and projects.
2. One schema, three views: `history` adds snapshot anchors and tx order to OTel rows; `experiment` adds experiment and evaluation attributes. No parallel id systems.
3. Trace rows are append-only; a correction is a new event, not an `UPDATE` that rewrites the past.
4. A view never invents state. It resolves canonical ids, `read_time`, or `(context_id, seq)`.
5. Trace cannot grant permission, consume an authorization, or perform a rollback.
6. Missing or incomplete spans are shown as gaps, never silently filled by heuristics.
7. Retention and sampling may reduce exported telemetry, but local reconstruction never depends on sampled data.
8. Rows carry actor/source attributes so model, human, and tool effects stay distinguishable.

## Extension boundary

External OTel export, metrics, logs, sampling, retention tiers, and richer span schemas may be added. They must keep the projection read-only and keep canonical reconstruction possible without the trace backend. Process and resource attributes (exit code, signal, truncation, port and build-directory keys, container image) are candidates.

## Not owned

- Canonical conversation and effect records: [`session.md`](session.md), [`history.md`](history.md)
- Permission and approval: [`authority.md`](authority.md)
- Concurrency claims: [`concurrency.md`](concurrency.md)
- UI places, routes, and interaction: [`human_interface.md`](human_interface.md)
