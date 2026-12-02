# `workflow` (Page 3) *(Placeholder — Intentionally Undesigned)*

> **Status**: **Not designed yet.** `workflow` is deliberately left as a lightweight placeholder until real Phase 1–3 usage cases feed back concrete multi-step control requirements.

- **Design References (Not Runtime Dependencies)**: **n8n** and **Langfuse** serve only as conceptual references.
- **Links**: [`trace.md`](trace.md) · [`execution_history.md`](execution_history.md) · [`authority.md`](authority.md) · [`experiment.md`](experiment.md).

---

## Phase 1–3 Minimal Scope (Read-Only Trace View Only)
- Page 3 renders a calm read-only trace/time-tree & run table over local SQLite `trace_span_*` + pinned snapshots (`@xyflow/react` + `d3-dag` + `@tanstack/react-table`), linked to Page 1 diffs—zero authoring DSL, graph editor, or retry scheduler yet.

## Open Future Notes (To Be Refined From Real Cases)
- **Agent-Accommodating FSM & `Signal / Index Extraction`**: Moving beyond raw loops toward phase-scoped control with mandatory `authority` recheck on delegation/resumption, plus condensing raw diagnostics into discrete signals & cycle indices.
- **Dynamic Entity + Communication View & Declarative Templates**: Live entity/message view over `trace` streams and pattern/template-based reusable workflows (internal state compensated via `comp.restore_workflow_state`; external side effects never compensated).
- **Deferred**: Blocked-point dispatch, Cloud remote `OverlayFS` workers, distributed time barriers, and cold-tier `zstd` workers.
