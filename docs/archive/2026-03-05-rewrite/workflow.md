# `workflow`

- **Owns**: Single-player recorded multi-step work across sessions and irreversible boundaries (`series`, `loop(counter)`, `fanout(concu | race)`), crash-recoverable span-driven step progression, and Surface 3 workflow execution semantics.
- **Does Not Own**: Configuration A/B comparison or winner promotion ([`experiment.md`](experiment.md)), low-level snapshot storage ([`execution_history.md`](execution_history.md)), or permission grants ([`authority.md`](authority.md)).

---

## 1. Vocabulary & Core Boundaries

| Term | Definition & Boundary |
|---|---|
| **`WorkflowSpec`** | Immutable content-addressed JSON specification defining steps, CAS input/output edges, pattern combinators (`series`, `loop`, `fanout`), and resource budgets (`wall`, `tokens`, `max_iterations`, `max_fan_out`). Editing a spec mints a new hash. |
| **`series`** | Default sequential chain: each step consumes the prior step's output **by CAS reference only** (zero inline bytes or side channels). First failure halts the chain. |
| **`loop(counter)`** | Bounded oracle retry loop: `act -> assert -> increment counter -> retry` up to `max_iterations`. Assertions emit structured `workflow.signal` oracle spans (`Boxfile` test exit or golden `eh.diff`), never unbounded `while true` or raw log grepping. |
| **`fanout(concu \| race)`** | Advanced parallel branch pattern over sibling `eh.fork` branches: `concu` awaits all branches and merges via standard OCC + test/oracle gate; `race` adopts the first acceptable branch and cancels remaining siblings. |

---

## 2. Core Primitives & Interfaces

- **Pattern Whitelist (Practice-Complete for Single-Player)**:
  1. `series(steps[])` — linear multi-step execution with optional human approval gates (`WaitingHuman`) at step boundaries.
  2. `loop(counter, max_iterations, body, oracle)` — bounded test/verify-until-pass loop.
  3. `fanout(mode: "concu" | "race", branches[], join_oracle?)` — optional bounded parallel delegation.
- **Refused Complexity**: Free-form visual DAG canvases (n8n-style), hidden-state retry schedulers (Temporal-style), distributed compensation sagas (violates honest external irreversibility), and chat transcripts acting as orchestration control planes.

---

## 3. Hard Invariants

1. **Zero Private Orchestrator State**: The workflow supervisor holds no private in-memory state across steps; every transition is a pure function of recorded `workflow.*` spans in `trace_span_*` (or writes an intent span before acting), guaranteeing deterministic `kill -9` crash recovery.
2. **CAS-Ref Edges Only**: Step-to-step data flow passes immutable CAS snapshot/blob references (`snap_id` / `blob_sha256`), never raw unrecorded payloads.
3. **Resume-Time Authority Re-Check**: On every step transition, delegation, or crash resume, the supervisor re-verifies the active `session_grants` and taint state (spawn-time authority $\neq$ resume-time authority).
4. **Honest Step Compensation**: Internal step rollback uses `eh.rollback_to` (`comp.restore_workflow_state`); external irreversible steps (`is_reversible = 0`) halt honestly at the boundary without fabricated undo.

---

## 4. Delegated Engineering Specifications

- Reserved `workflow.*` span namespace & `domain_compensations` (`comp.restore_workflow_state`): [`engineering/schema_and_contracts.md`](engineering/schema_and_contracts.md)
- Surface 3 (`Workflow / Experiment`) layout & disabled Phase 1–3 placeholder rules: [`engineering/frontend.md`](engineering/frontend.md) · [`engineering/ui_design.md`](engineering/ui_design.md)
