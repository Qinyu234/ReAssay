# `trace`

- **Owns**: UI-facing execution visibility & strictly append-only local correlation tables (`trace_span_starts`, `trace_span_ends`, `trace_span_events`) using OpenTelemetry **`Events & Spans` (`ES`)** vocabulary.
- **Design References (Not Runtime Dependencies)**: **Langfuse** and **n8n** inform schema & step-inspection design only—zero external observability server required.
- **Links**: [`execution_history.md`](execution_history.md) · [`context.md`](context.md) · [`workspace.md`](workspace.md) · [`schema_and_contracts.md`](schema_and_contracts.md).

---

## 1. Three UI Perspectives of `trace`

`trace` is fundamentally a **UI / inspection design** exposing what happened from three complementary views (backed by local SQLite `trace_span_*` linking canonical `execution_history` and `context` IDs):

| UI Surface | What `trace` Shows | Design Note / Tradeoff |
|---|---|---|
| **1. `Workspace` View** | **How files were modified** (per-step diffs, changed paths, before/after views). | For **rendered files** (Markdown, HTML, diagrams, etc.), the displayed trace diff may be a rendered view rather than raw source text. |
| **2. `Session` / `context` View** | **Model first-person perspective**—clearly showing **what the model saw** (exact prompt/context/tool outputs) and **what the model did** (tool calls, reasoning, responses) step by step. | Directly reflects `context_events` without silently rewriting or hiding model-visible state. |
| **3. Global Time Tree** | The complete cross-object **time tree** spanning sessions, manual forks, subagents, tool executions, and snapshot boundaries. | *Open / Complex*: Rich temporal tree layout & filtering across parallel/forked timelines is non-trivial and will evolve empirically with real runs. |

---

## 2. Storage Boundary & Standard OTel `ES` Linkage

| Design Choice | Rule | Tradeoff / Open |
|---|---|---|
| **Link Stable IDs — Never Replace Canonical Stores** | References `context_id`/`seq`, `invocation_id`/`ast_sha256`, `tx_seq`, `wp_id`/`branch_id`/`input_snap_id`/`output_snap_id`, `principal_id`/`grant_id`/`turn_id`, and `experiment_id`. | **`execution_history` and `context` remain the sole canonical replay sources** (pure read/search over `execution_history` overlaps directly with `trace`). |
| **Strictly Append-Only Split Tables** | `trace_span_starts` + `trace_span_ends` + `trace_span_events` eliminate `UPDATE` statements; central 2-tuple HLC orders actual events while `parent_span_id` links causal trees. | Crucial for serious experiments (expensive runs, scarce test cases, ephemeral models/APIs); optional generic OTLP export stays taint-gated (`tainted_private`). |

- **Core OTel Attributes**: `reassay.input_snap_id`, `reassay.output_snap_id`, `reassay.context_id`, `reassay.context_seq`, `reassay.branch_id`, `reassay.tx_seq`, `reassay.invocation_id`, `reassay.principal_id`, `reassay.grant_id`, `reassay.preset_id`, `reassay.model.{provider,endpoint_id,id}`, `reassay.hlc.{wall_ms,counter}`, `reassay.concurrency.mode`.
- **Milestone Span Events (`trace_span_events`)**: `state.waiting_tool`, `state.waiting_human`, `gate.irreversible_wait_timeout`, `conflict.scoped_halt`, `concurrency.history_adjusted_view`, `probe.stale_verification`, `rewind.eh_fork`.
