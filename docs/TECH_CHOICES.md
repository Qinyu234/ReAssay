# Technology and Design Choices

This record separates decisions, working choices, and open questions. A working choice is a practical starting point and may be changed with evidence. It is not a hidden commitment.

## Current Choices

| Area | Choice | Status | Reason |
|---|---|---|---|
| Runtime memory target | Peak ReAssay-owned memory below 1 GB during representative use | Chosen target; measurement scope to confirm | The requirement is to stay below the current roughly 1 GB. This is not a goal to minimize memory without limit. |
| Implementation language | Go | Current default; retain unless evidence fails the target | Garbage collection is acceptable. Reconsider the language only if Go cannot meet the memory target or another required property. |
| Event time | Hybrid Logical Clock (HLC) | Chosen | Already used to timestamp and relate events across processes. It does not replace dependency ordering or write serialization. |
| Priority under concurrency | Permission and data security, then causal order correctness, then throughput | Chosen | Work is rejected or expires rather than weakening authorization or changing which Session events a send observes. |
| Session send boundary | Fixed committed-event sequence; stale dependent append is rejected | Working choice | A send uses only authorized events committed before its boundary. Late input does not get silently moved into that request or another turn. |
| Irreversible-action wait | One system-level causal wait limit; fail closed if predecessors are not confirmed | Working choice | The primary concurrency risk is applying an irreversible action before its causal inputs are known to be complete. |
| Trace correlation | W3C Trace Context | Chosen | Standard propagation format for connecting work across process and service boundaries. |
| Instrumentation API | OpenTelemetry traces | Chosen | Common instrumentation interface that avoids binding the application to one tracing product. |
| Local evidence | Keep authoritative Session and Workspace records locally | Chosen principle | Exported traces are for observation and evaluation; they are not a substitute for the Session tape or Workspace operation history. |
| Trace export | OTLP over HTTP as an optional exporter | Working choice | Supports sending traces to Langfuse and other compatible receivers without making Langfuse part of the core protocol. Export must be opt-in and subject to data filtering. |
| Event-history reference | Temporal Event History | Working choice | Use its event-history presentation as a reference for inspecting a Session's sequence and details. This does not adopt Temporal's workflow programming model. |
| Trace and evaluation reference | Langfuse | Working choice | Use its trace inspection, datasets, experiment comparison, and evaluation workflow as a reference. It is not the source of ReAssay's authoritative records. |

T3 Code is **not a selected UI reference**. The designer looked at it after hearing it was popular; no design choice follows from that visit.

Langfuse currently accepts traces using OTLP/HTTP. It supports trace ingestion, not general logs and metrics, so the design must not treat it as a complete operational telemetry backend: [Langfuse OTLP ingestion](https://langfuse.com/docs/api-and-data-platform/features/public-api), [supported OpenTelemetry signals](https://langfuse.com/faq/all/opentelemetry-logs-metrics-span-links).

## Recovered Earlier UI Research

Earlier UI research recorded these reference products and the areas to study:

| Product | Earlier reference area |
|---|---|
| VS Code | Workbench regions and navigation hierarchy |
| Finder | Visual separation between navigation and content |
| Obsidian | File-level incoming and outgoing references |
| Linear | Information density, hierarchy, and keyboard interaction |
| GitHub | File and line navigation for changes |
| n8n | Workflow graph display, limited to execution graphs |
| Temporal | Event history and expandable event details |
| LangSmith | Trace tree and selected-operation details |

These were a research list, not a selected UI, and the old document also contained bespoke colors, layouts, and interaction rules. Those details are not carried forward. The current direction is to select a proven product design and reuse it. No primary product or screen set has been selected yet. The specialist references above are recovered research candidates, not approved design choices.

“Reuse the design” means matching established information structure and interaction behavior. Do not copy product names, logos, or proprietary assets.

## Recovered Earlier OpenTelemetry State

The earlier trace design specified W3C Trace Context and the OpenTelemetry Trace API, with local JSONL span files. It explicitly deferred OTLP and remote collection. That was the previous state, not the current direction. The current working choice adds optional OTLP/HTTP export to support the stated interest in Langfuse-like industry practice while retaining local authoritative records.

## Still Open

- **Memory measurement:** define the representative workload and whether the <1 GB budget covers the server, frontend/client, adapters, or their combined ReAssay-owned processes. External agents and model providers are not part of ReAssay's own memory, but their resource use should be reported separately.
- **Concurrency:** dependency order with bounded waits is the initial proposal. Independent reversible work may run concurrently when it does not conflict. Irreversible operations wait for declared predecessors up to the unified limit and do not run after timeout. The duration and dependency-record format remain open.
- **Session storage:** SQL is under consideration; the database and schema are not selected.
- **Operation composition:** a restricted Bash-like surface is intended, but its grammar and semantics are not selected. Earlier shell operators were analogies only, not decisions or examples.
- **OTLP deployment:** decide whether to export directly to Langfuse, through a collector, or to multiple destinations. Keep credentials, sampling, retries, and payload filtering configurable.
- **Frontend:** no product design has been selected. T3 Code was viewed because it was popular, not selected as a reference. Choose a product and exact screens/interactions to reuse before implementing a client; measure the chosen client as part of the memory target.
- **Lang projects:** identify which project and components are under consideration before selecting a framework dependency. Their scope, operational cost, and compatibility with existing agents need comparison.

## Sources

- [W3C Trace Context](https://www.w3.org/TR/trace-context/)
- [OpenTelemetry context propagation](https://opentelemetry.io/docs/concepts/context-propagation/)
- [Langfuse evaluation overview](https://langfuse.com/docs/evaluation/overview)
- [Langfuse experiments](https://langfuse.com/docs/evaluation/experiments/experiments-via-ui)
- [Temporal Event History](https://docs.temporal.io/encyclopedia/event-history)
