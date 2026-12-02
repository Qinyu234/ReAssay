# `trace`: Append-Only Event Linkage and OpenTelemetry `ES` Evidence

> **Module Boundary**
> - **Owns**: Append-only correlation and execution evidence answering **which `context`, compiled `execution_history` record, `workspace` boundary, `authority` decision, `concurrency` event, external app call, and `experiment` run** every action belongs to, using the **OpenTelemetry `Events & Spans` (`ES`)** vocabulary directly in local SQLite tables (`trace_span_starts`, `trace_span_ends`, `trace_span_events`) for Page 3 inspection and portable benchmark/trajectory analysis.
> - **Design References (Not Runtime Dependencies)**: **Langfuse** (trace/observation/experiment schema) and **n8n** (node-item execution telemetry) serve strictly as **design references** for shaping `workflow`, `experiment`, and `trace`—ReAssay does **not** require integrating or running an external Langfuse/n8n server.
> - **Excludes**: Workflow control ([`workflow.md`](workflow.md)), canonical model messages ([`context.md`](context.md)), and canonical filesystem reconstruction state ([`execution_history.md`](execution_history.md)).
> - **Delegates To**: [`execution_history.md`](execution_history.md) (snapshot reconstruction truth), [`context.md`](context.md) (canonical message/tool records), [`concurrency.md`](concurrency.md) (central 2-tuple HLC actual ordering), [`authority.md`](authority.md) (taint-gated export & secret redaction), [`schema_and_contracts.md`](schema_and_contracts.md) (`trace_span_starts`, `trace_span_ends`, `trace_span_events` DDL).

---

## 1. Link Stable Identifiers — Never Replace Canonical Source Stores

`trace` records lightweight, strictly append-only linkage across the system by referencing stable IDs rather than duplicating bulky payloads:

- **`context`**: `context_id`, `seq`, model calls (`model_spec`), `preset_id`, initialized tool definitions, `call_id`, compaction boundaries;
- **`execution_history` & `filesystem`**: source invocation & canonical AST digests (`invocation_id`, `ast_sha256`), compiled Tier-1 `tx_seq` records, `forward_ops`/`compensation_ops` boundaries, central 2-tuple HLC stamps (`hlc_wall_ms`, `hlc_counter`);
- **`workspace`**: `wp_id`, `branch_id`, `input_snap_id` / `output_snap_id`, and relevant `.gitignore` / discovery scope identity;
- **`authority`**: `principal_id`, `grant_id`, `turn_id`, allow/deny/revocation/taint gate decisions across `filesystem`, `allowed_endpoints`, and `allowed_apps` (never storing raw secret values);
- **`concurrency`, `workflow` & `experiment`**: concurrency mode (`reversible_first` vs. `history_adjusting`), conflicts/cancellations, `experiment_id`, `case_id`, `attempt_id`, vertical subagent mode (`isolated_partition` / `competition_candidate`), and background job handles.

### Canonical Store Boundary (Critical Rule)
- **OpenTelemetry (`ES`) provides clean standard span/event naming and portable trajectory interchange**, NOT the canonical replay database.
- Because telemetry pipelines may sample, redact, drop, or truncate payloads, **`execution_history` remains the sole canonical source for workspace snapshot reconstruction** and **`context` remains the sole canonical source for model message history**.
- **Strictly Append-Only (`trace_span_starts` + `trace_span_ends` + `trace_span_events`)**: Splitting span start and completion into separate append-only tables avoids `UPDATE` statements entirely; record corrections or late annotations strictly as newly appended events.
- **Actual Order vs. Dependency Links**: The central 2-tuple **HLC** orders actual committed events; `parent_span_id` and span links describe causal/dependency relationships.

---

## 2. Standard OpenTelemetry `ES` Attribute & Event Bindings

Every ReAssay execution step (`context.send`, `file.splice + fs.bind`, `boxfile.probe`, `app.browser_search`, `subagent.compete`, `authority.gate`, `halt`) emits an OTel-compliant Span pair (`trace_span_starts` + `trace_span_ends`) with typed foreign-key columns (`context_id`, `context_seq`, `tx_seq`, `input_snap_id`, `output_snap_id`) plus standard attributes:

- `reassay.input_snap_id` / `reassay.output_snap_id` (pinning spatial state to temporal spans)
- `reassay.context_id` / `reassay.context_seq` / `reassay.branch_id` / `reassay.tx_seq` / `reassay.invocation_id`
- `reassay.principal_id` / `reassay.grant_id` / `reassay.preset_id` / `reassay.edit_lowering_adapter`
- `reassay.model.provider` / `reassay.model.endpoint_id` / `reassay.model.id` / `reassay.model.thinking_effort`
- `reassay.app.id` / `reassay.app.kind` *(for browser search & external app calls)*
- `reassay.hlc.wall_ms` / `reassay.hlc.counter`
- `reassay.concurrency.mode` / `reassay.gate.outcome`

Structured **Span Events (`trace_span_events`)** capture discrete milestones:
- `gate.yielded_tool`
- `gate.blocked_human`
- `gate.irreversible_wait_timeout`
- `conflict.scoped_halt`
- `concurrency.history_adjusted_view`
- `competition.winner_adopted`
- `probe.stale_verification`
- `rewind.eh_fork`

---

## 3. Local-First Inspection, Optional Generic OTLP Export & Unresolved Scope
- **Local-First Trace Store**: Local SQLite `trace_span_*` tables power Page 3 ([`workflow.md`](workflow.md)) and portable benchmark trajectory exports standalone with zero external observability daemons.
- **Optional Generic OTLP Export (Taint-Gated)**: If a user later chooses to stream OTel spans to an external OTLP collector, every `trace_span_starts` row carries `tainted_private`, and external OTLP exporters **must block tainted spans** unless the target collector is `localhost`-only or explicitly approved as `private_approved` with secret/message redaction enabled ([`authority.md`](authority.md) §4.2).
- **Unresolved**: Retention windows, fine-grained redaction templates for external exports, event granularity bounds, intermediate pipeline stage trace granularity, and large artifact/payload reference storage remain open.
