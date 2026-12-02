# `workflow` (Page 3): Resumable Multi-Step Control, Read-Only OTel Trace View, and Semi-Clarified FSM Direction

> **Module Boundary**
> - **Owns**:
>   1. **Control Boundary (API & Grammar Open)**: Resumable multi-step control for work that cannot be expressed as one declarative `filesystem` instruction sequence or a single `context`/tool turn—coordinating conditional multi-step branching, delegation, waiting, cancellation, and resumption without duplicating simple Bash composition, `context`, or `execution_history`.
>   2. **Page 3 (`Workflow / Trace`) Read-Only Visualization (Locked for Phase 1–3)**: Read-only execution graph and run table projected directly from local SQLite `Snapshot + trace (OpenTelemetry ES)` via `@xyflow/react` + `d3-dag` + `@tanstack/react-table`.
>   3. **Semi-Clarified Future Control Direction (Phase 4, Evidence-Driven)**: Agent-Accommodating FSM, the **`Signal / Index Extraction`** bottleneck, Dynamic Entity + Communication View, declarative pattern/template-based extensibility, and deferred distributed infrastructure.
> - **Design References (Not Runtime Dependencies)**: **n8n** (node-item execution telemetry, step-level input/output inspection, and visual workflow patterns) and **Langfuse** (trace/observation hierarchy and experiment-run structure) are **design references** informing ReAssay's `workflow`, `experiment`, and `trace` architecture—not external services that ReAssay depends on or integrates with at runtime.
> - **Topology & Security Constraint**: API direction accommodates **multiagent + multiuser**; current runtime is **singleplayer + multiagent**. Every step passes through [`authority`](authority.md); composition must never widen a grant, and **resumed work must recheck authority** before executing. [`trace`](trace.md) records what happened.
> - **Delegates To**: [`context.md`](context.md) (Phase 1–2 strictly vertical zero-merge subagent modes), [`execution_history.md`](execution_history.md) (canonical snapshot reconstruction), [`trace.md`](trace.md) (local OTel `ES` linkage), [`workspace.md`](workspace.md) (Nord theme & MIT stack), [`experiment.md`](experiment.md) (open evaluation & benchmark ecosystem compatibility).

---

## 1. Phase 1–3 Scope (Locked): Read-Only Workgraph Over Local `Snapshot + trace (OTel ES)`

Before designing or committing to a workflow authoring DSL, graph editor, retry policy, or scheduler, Page 3 projects local [`trace`](trace.md) (`trace_span_starts` + `trace_span_ends` + `trace_span_events`) and pinned [`execution_history`](execution_history.md) snapshots directly into a calm read-only trace view:

- **Deterministic DAG Projection (`@xyflow/react` + `d3-dag` `sugiyama`)**:
  - Renders trace spans (`parent_span_id -> span_id`) and span events for the vertical `Session` tree, Mode A isolated partitions, Mode B competition branches (highlighting the centrally adopted winning `candidate_snap_id`), `Boxfile` probes, and external app calls on a Nord Dark canvas with `nodesDraggable={false}`.
  - Each node shows status, principal badge, span event counts, and pinned `(input_snap_id, output_snap_id)` links (drawing conceptually on n8n's step-item inspection and Langfuse's observation hierarchy without coupling to either external server).
- **Snapshot-Pinned Run Table (`@tanstack/react-table`)**:
  - Lists historical runs with `(trace_id, input_snap_id, output_snap_id, context_id, seq)` for side-by-side diff inspection in Page 1 (`Workspace`).

---

## 2. Semi-Clarified Future Direction (Phase 4): Agent-Accommodating FSM & Signal Extraction

`workflow` should only be added where declarative `filesystem` composition and `context` cycles leave a demonstrated empirical gap. Its API and grammar are **not frozen yet**, though the architectural direction is semi-clarified around an honest behavioral premise:

### 2.1 Premise: Models Are Passive "Kick-to-Move" Enumerators (`Ralph Loop` $\to$ FSM)
Autoregressive models have zero intrinsic drive—they only advance when externally stepped with fresh context (as in a Ralph loop). Raw loops and explicit state machines exhibit an **irreducible dual tradeoff**:
- **Raw Loops (e.g., Ralph Loop)**: Easy to start, but weak on **operability** (hard to tighten permissions per phase, bound retries, detect stalled oscillation, or hand control cleanly to humans).
- **Finite State Machines (FSM)**: Far stronger for **accommodating the agent** (explicit mode-scoped `authority` masks such as `Explore[RO] -> Patch[RW] -> Verify[Exec] -> Repair[RW]`, bounded retry budgets, deterministic exits), but weak on **static visualization** (non-trivial transition graphs rapidly turn into unreadable static spaghetti).

**Design Stance**: Accept that **no single static diagram solves both operability and visualization simultaneously**. Let execution control evolve toward an **agent-accommodating FSM**, and decouple human visualization into a live dynamic view (§2.3).

### 2.2 The Real Engineering Bottleneck: `Signal / Index Extraction`
Writing an FSM state table is straightforward; the true engineering difficulty is **extracting clean discrete signals and state indices** from raw, noisy execution artifacts:
- **Observation Pre-Filter $H(s_k)$**: Condensing large compiler errors, test logs, diffs, and tool outputs into exact discrete transition signals (e.g., `PASS`, `SYNTAX_ERR`, `TEST_FAIL_SAME_ROOT`, `BUDGET_EXHAUSTED`, `STALE_VERIFICATION`) without losing root-cause fidelity.
- **Cycle & Progress Indexing**: Constructing reliable state indices such as `(root_tree_sha256, normalized_diag_hash, failing_test_set)` so the controller detects deterministic oscillation / thrashing rather than burning tokens on identical retries.

### 2.3 Dynamic Entity + Communication View & Declarative Template Extensibility
Rather than forcing humans to stare at static FSM flowcharts, Page 3 may evolve toward a **Dynamic Entity + Communication View** driven directly by live `trace` OTel `ES` streams:
- **Entities**: Active `Session`s, vertical subagents, `Workspace` branches/snapshots, `Boxfile` probes, and external app connectors.
- **Communications**: Live messages, tool receipts, competition submissions, and `BlockingGate` escalations flowing between entities over time—aligning naturally with declarative **ECS** (`Entity-Component-System`) world hypotheses (`AI4Math`, `Deep Research`, `AI4Science`, `Repo Migration`) if batch choreography is added later.
- **Pattern-Matching + Template Extensibility**: Consistent with [`filesystem.md`](filesystem.md) §3.3, reusable workflow patterns and multi-step templates should extend via **declarative pattern matching + parameterized templates** rather than imperative runtime plugins.

### Compensation Boundary
Internal `workflow` control-state transitions (FSM state ID, retry budget counters, delegation/wait cursors) are infrequent and compensated via a single compact snapshot primitive (`comp.restore_workflow_state(prev_state_id, prev_cursor_json)` in `domain_compensations`; [`execution_history.md`](execution_history.md) §2). External side effects emitted by workflow steps are **not** compensable, and resuming after any compensation **must recheck `authority`**.

---

## 3. Deferred & Unresolved Scope

Do **not** infer a finalized workflow DSL, graph editor, scheduler, or automatic retry policy from this document. Explicitly deferred until empirical evidence justifies them:
1. **Task Dispatch at Blocked Points** & **Permission Semantics Across Delegation, Pause, and Resumption** (main unresolved constraint).
2. **Horizontal Multi-Agent Peer Meshes**: Phase 1–2 enforces strictly vertical zero-merge trees (Mode A & Mode B).
3. **Cloud Remote Execution (`Cloud-is-All-Exec`)**: Offloading `OverlayFS` toolchains and simulators to remote Linux workers hydrated via CAS deltas, enabling thin tablet/laptop clients.
4. **Distributed Time-Gate Extensions (`T_delivery_exp < T_commit_wait < T_watchdog_max` + Hiccup Meter)**: Deferred until multi-node remote workers introduce real network delivery jitter and partial omission faults.
5. **Multi-Stage `zstd` Cold-Tier Dictionary Compression (`hot -> day/week/month/year`)**: Deferred until local on-disk CAS `file_blobs` footprint empirically warrants background tiering workers.
