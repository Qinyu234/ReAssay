# Open Architecture Explorations: `Workflow`, `Experiment`, Cloud Exec, and Extensions

> **Status: Open Design Problems (Not Locked for Phase 1)**
> Unlike the settled local-first core (`Filesystem`, `Boxfile`, `Tape`, Three Nord Screens, and the three cross-cutting systems `Authority / Concurrency / Backtracking`), the topics in this document remain under active architectural exploration.

---

## 1. Open Problem A: `Workflow` Choreography & Harness Formalisms

How multi-step automated pipelines should be authored, typed, and visualized on Page 3 remains open along three candidate directions:

### 1.1 Harness as Discrete Signal-Processing Feedback & Mode FSM
- Modeling single-trajectory "harness engineering" as a **Sampled-Data Feedback Loop / Mealy FSM**:
  - **Observation Pre-Filter $H(s_k)$**: Windowed `cat`/`grep` + single-root-cause `SourceMap` residual extraction to suppress context noise, paired with `/compact` as state-observer compression.
  - **Mode-Scoped FSM States**: Explicit transitions (`Explore[RO] -> Patch[RW] -> Verify[Exec] -> Repair[RW]`) masking instruction grants per state, plus state/diagnostic hash checks (`(snap_hash, diag_hash)`) to detect deterministic limit cycles.

### 1.2 ECS (`Entity-Component-System`) Population Choreography
- Expressing batch/domain workflows (`AI4Math` lemma trees, `Deep Research` Two-Room evidence pipelines, `AI4Science` candidate screening, `Repo Migration` slices) as declarative TypeScript **ECS** worlds where `Entities` hold pure IDs, `Components` map to snapshot JSON slices (`ReadSet`/`WriteSet`), and stateless `Systems` run over `boundedLoop` ticks with `max_steps` + `max_fanout` caps.
- **Open Questions**: Exact restricted TypeScript grammar vs. DSL boundary, join-barrier ergonomics, and whether static ECS queries cover recursive proof/research decomposition cleanly without dynamic graph rewrites.

### 1.3 Horizontal Multi-Agent Composite Nodes
- Phase 1 supports **strictly Vertical Hierarchical Subagents** (`Parent -> Child` tree). Horizontal peer-to-peer multi-agent patterns (peer critique, ring/mesh handoffs, consensus) behave as stateful **complex composite nodes** with non-trivial termination and credit-assignment semantics, requiring dedicated future design before consideration.

---

## 2. Open Problem B: `Experiment` Metrics, Statistical Analysis & Grading

While Phase 1 records passive `(input_snap_id, output_snap_id, tape_id, seq)` lineage and exports raw OTLP spans to **Langfuse**, the active `Experiment` layer remains open:
- **Metric & Variance Analysis**: How to aggregate multi-trial outcomes (`pass@k` vs. `pass^k`, token/latency/halt distributions, paired diff significance) without misleading single-run noise.
- **Domain-Agnostic `Grader` Isolation**: How external evaluators, benchmarks, and human rubrics mount read-only snapshots and report multi-dimensional scores without coupling domain test logic into the ReAssay kernel.

---

## 3. Deferred Infrastructure & Post-Proof Extensions

1. **Cloud Remote Execution (`Cloud-is-All-Exec`)**:
   - Phase 1 restricts execution strictly to the **local host** (trading slower bounded concurrency for zero distributed-worker complexity). Offloading `OverlayFS` toolchains and heavy simulators to remote Linux cloud workers hydrated by CAS snapshot deltas remains a long-term target enabling thin tablet/laptop clients.
2. **Gated Destructive Operations**:
   - Allowing users to register irreversible external or host mutations once [`../systems/authority.md`](../systems/authority.md) and its principal-token + `HumanGate` proofs are complete.
