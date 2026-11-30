# `Workflow` (Page 3): Read-Only OTel Trace Graph and Semi-Clarified FSM Control Architecture

> **Module Boundary**
> - **Owns**: Page 3 (`Workgraph / Trace`) read-only execution visualization built over the unified **`Snapshot + OpenTelemetry ES (Events & Spans)`** interface + **Langfuse** OTLP handoff (locked for Phase 1), plus the **Semi-Clarified `Workflow` Design**: Agent-Accommodating FSM control, the **`Signal / Index Extraction`** bottleneck, Dynamic Entity + Communication visualization, and deferred distributed extensions.
> - **Delegates To**: [`session.md`](session.md) (Phase-1 strictly vertical subagent tree with zero-merge Mode A / Mode B), [`backtracking.md`](backtracking.md) (unified `Snapshot + OTel ES` traceback contract), [`workspace.md`](workspace.md) (Nord theme & MIT graph/table stack), [`experiment.md`](experiment.md) (open evaluation & metrics design).

---

## 1. Phase 1 Scope (Locked): Read-Only Workgraph Over `Snapshot + OTel ES`

Before committing to a workflow authoring DSL, Page 3 projects the unified **`Snapshot + OpenTelemetry ES`** contract ([`backtracking.md`](backtracking.md), [`schema_and_contracts.md`](schema_and_contracts.md)) directly into a read-only trace view:
- **Deterministic DAG Projection (`@xyflow/react` + `d3-dag` `sugiyama`)**:
  - Renders `trace.spans` (`parent_span_id -> span_id`) and `trace.span_events` for the vertical `Session` tree, isolated partitions, competition branches (highlighting the centrally adopted winning `candidate_snap_id`), and `Boxfile` probes onto a calm Nord Dark canvas with `nodesDraggable={false}`.
  - Each node displays status, principal badge, span event counts, and pinned `(input_snap_id, output_snap_id)` links.
- **Zero-Translation Langfuse OTLP Handoff**:
  - Raw `trace.spans` and `trace.span_events` export directly via OTLP to **Langfuse**. Clicking any node opens its deep span waterfall in Langfuse.
- **Snapshot-Pinned Run Table (`@tanstack/react-table`)**:
  - Lists historical runs with `(trace_id, input_snap_id, output_snap_id, tape_id, seq)` for side-by-side diff inspection in Page 1.

---

## 2. Semi-Clarified `Workflow` Direction: Agent-Accommodating FSM & Signal Extraction

Unlike `Experiment` (still fully open), the core direction of `Workflow` is **semi-clarified** around an honest behavioral premise:

### 2.1 Premise: Models Are Passive "Kick-to-Move" Enumerators (`Ralph Loop` $\to$ FSM)
Autoregressive models have zero intrinsic drive—they only advance when externally stepped with fresh context (as in a Ralph loop). However, raw loops and explicit state machines exhibit an **irreducible dual tradeoff**:
- **Raw Loops (e.g., Ralph Loop)**: Simple to start, but weak on **operability** (hard to tighten permissions per phase, bound retries, detect stalled oscillation, or hand control cleanly to humans).
- **Finite State Machines (FSM)**: Far stronger for **accommodating the agent** (explicit mode-scoped `Authority` masks like `Explore[RO] -> Patch[RW] -> Verify[Exec] -> Repair[RW]`, bounded retry budgets, deterministic exits), but weak on **static visualization** (non-trivial transition graphs rapidly become unreadable static spaghetti).

**Design Stance**: Accept that **no single static diagram solves both operability and visualization simultaneously**. Let execution control use an **agent-accommodating FSM**, and decouple human visualization into a live dynamic view (§2.3).

### 2.2 The Real Engineering Bottleneck: `Signal / Index Extraction`
Building an FSM's state table is trivial; the true logical complexity lies in **extracting clean discrete signals and state indices** from raw, noisy execution artifacts:
- **Observation Pre-Filter $H(s_k)$**: Condensing megabytes of compiler errors, test logs, diffs, and tool outputs into exact discrete transition signals (e.g., `PASS`, `SYNTAX_ERR`, `TEST_FAIL_SAME_ROOT`, `BUDGET_EXHAUSTED`, `STALE_VERIFICATION`) without losing root-cause fidelity.
- **Cycle & Progress Indexing**: Constructing reliable state indices such as `(snap_tree_hash, normalized_diag_hash, failing_test_set)` so the FSM detects deterministic oscillation / thrashing rather than burning tokens on identical retries.

### 2.3 Dynamic Entity + Communication View (Exploratory Page 3 Evolution)
Rather than forcing users to stare at a static FSM transition flowchart, Page 3 may evolve toward a **Dynamic Entity + Communication View** driven directly by live OTel `ES` streams:
- **Entities**: Active `Session`s, vertical subagents, `Workspace` branches/snapshots, and `Boxfile` probes.
- **Communications**: Live messages, tool receipts, competition submissions, and `BlockingGate` escalations flowing between entities over time—aligning naturally with declarative **ECS** (`Entity-Component-System`) world hypotheses (`AI4Math`, `Deep Research`, `AI4Science`, `Repo Migration`) if batch choreography is added later.

---

## 3. Deferred Explorations & Distributed Infrastructure

1. **Horizontal Multi-Agent Composite Nodes**: Phase 1 enforces strictly vertical zero-merge trees (Mode A `Isolated Partition` & Mode B `Central-Acceptance Competition`); horizontal peer meshes remain out of scope.
2. **Cloud Remote Execution (`Cloud-is-All-Exec`)**: Offloading `OverlayFS` toolchains and simulators to remote Linux workers hydrated via CAS deltas, enabling thin tablet/laptop clients.
3. **Distributed Time-Gate Extensions (`T_delivery_exp < T_commit_wait < T_watchdog_max` + Hiccup Meter)**: Deferred until multi-node remote workers introduce real network delivery jitter and partial omission faults.
4. **Multi-Stage `zstd` Cold-Tier Dictionary Compression (`hot -> day/week/month/year`)**: Deferred until local `file.blobs` footprint empirically warrants background tiering workers.
