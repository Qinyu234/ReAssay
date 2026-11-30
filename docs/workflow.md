# `Workflow` (Page 3): Read-Only OTel Trace Graph and Open Choreography Explorations

> **Module Boundary**
> - **Owns**: Page 3 (`Workgraph / Trace`) read-only execution visualization built directly over the unified **`Snapshot + OpenTelemetry ES (Events & Spans)`** interface + **Langfuse** OTLP handoff (locked for Phase 1), plus **Open Design Explorations** for automated `Workflow` choreography, horizontal composite nodes, future Cloud remote execution, and distributed time-barrier protocols.
> - **Delegates To**: [`session.md`](session.md) (Phase-1 strictly vertical subagent tree with zero-merge Mode A / Mode B), [`backtracking.md`](backtracking.md) (unified `Snapshot + OTel ES` traceback contract), [`workspace.md`](workspace.md) (Nord theme & MIT graph/table stack), [`experiment.md`](experiment.md) (open evaluation & metrics design).

---

## 1. Phase 1 Scope (Locked): Read-Only Workgraph Over `Snapshot + OTel ES`

Before committing to a bespoke workflow authoring language, Page 3 projects the unified **`Snapshot + OpenTelemetry ES`** contract ([`backtracking.md`](backtracking.md), [`schema_and_contracts.md`](schema_and_contracts.md)) directly into a read-only execution trace UI:
- **Deterministic DAG Projection (`@xyflow/react` + `d3-dag` `sugiyama`)**:
  - Renders `trace.spans` (`parent_span_id -> span_id`) and `trace.span_events` for the vertical `Session` tree, isolated partitions, competition branches (highlighting the centrally adopted winning `candidate_snap_id`), and `Boxfile` probes onto a calm Nord Dark canvas with `nodesDraggable={false}`.
  - Each node displays status, principal badge, span event counts, and pinned `(input_snap_id, output_snap_id)` links.
- **Zero-Translation Langfuse OTLP Handoff**:
  - Because ReAssay adopts the OpenTelemetry Trace Data Model verbatim, raw `trace.spans` and `trace.span_events` export directly via OTLP to **Langfuse**. Clicking any node opens its deep span waterfall in Langfuse.
- **Snapshot-Pinned Run Table (`@tanstack/react-table`)**:
  - Lists historical runs with `(trace_id, input_snap_id, output_snap_id, tape_id, seq)` for side-by-side diff inspection in Page 1.

---

## 2. Open Architecture Explorations (Not Locked for Phase 1)

The topics below remain intentionally open until real local traces from Phase 1 provide empirical evidence:

### 2.1 Harness as Discrete Signal-Processing Feedback & Mode FSM
- Treating single-trajectory agent execution as a **Sampled-Data Feedback Loop / Mealy FSM**:
  - **Observation Pre-Filter $H(s_k)$**: Windowed `cat`/`grep` + single-root-cause compiler diagnostic extraction to curb context rot, paired with `/compact` as a state-observer reset.
  - **Mode-Scoped FSM States**: Explicit transitions (`Explore[RO] -> Patch[RW] -> Verify[Exec] -> Repair[RW]`) tightening instruction masks per phase, plus `(snap_hash, diag_hash)` cycle detection to break deterministic edit-error loops.

### 2.2 ECS (`Entity-Component-System`) Population Choreography
- Modeling batch domain pipelines (`AI4Math` lemma trees, `Deep Research` Two-Room evidence pipelines, `AI4Science` candidate screening, `Repo Migration` slices) as declarative TypeScript **ECS** worlds:
  - `Entities` = pure IDs; `Components` = snapshot-backed JSON slices (`ReadSet`/`WriteSet`); stateless `Systems` = bounded tick operators capped by `max_steps` and `max_fanout`.
- **Open Questions**: Restricted TypeScript subset vs. declarative manifest boundary; join-barrier semantics when dynamic fan-out yields empty lists; ergonomics for recursive tree decomposition.

### 2.3 Horizontal Multi-Agent Composite Nodes
- Phase 1 supports strictly **vertical** parent-child trees under zero-merge Mode A (`Isolated Partition`) and Mode B (`Central-Acceptance Competition`). Horizontal peer-to-peer patterns behave as stateful **complex composite nodes** with high noise and credit-assignment overhead; they remain out of scope for Phase 1.

### 2.4 Deferred Distributed & Storage Optimizations
1. **Cloud Remote Execution (`Cloud-is-All-Exec`)**: Offloading `OverlayFS` toolchains and heavy simulators to remote Linux workers hydrated via CAS snapshot deltas, enabling thin tablet/laptop clients.
2. **Distributed Time-Gate Extensions (`T_delivery_exp < T_commit_wait < T_watchdog_max` + Hiccup Meter)**: Deferred until multi-node remote workers introduce real network delivery jitter and partial omission faults.
3. **Multi-Stage `zstd` Cold-Tier Dictionary Compression (`hot -> day/week/month/year`)**: Deferred until local CAS disk footprint empirically justifies background tiering workers.
