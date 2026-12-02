# `experiment`

- **Owns**: Defensible before/after evaluation when changing agent behavior or configuration (A/B & small-matrix comparisons, golden regression sentinels, approval-gated winner promotion), task-level reproducible benchmarking across language templates, and Surface 3 experiment comparison semantics.
- **Does Not Own**: Multi-step task execution ([`workflow.md`](workflow.md)), snapshot storage ([`execution_history.md`](execution_history.md)), or raw span recording ([`trace.md`](trace.md)).

---

## 1. Vocabulary & Core Boundaries

| Term | Definition & Boundary |
|---|---|
| **`ExperimentSpec`** | Immutable content-addressed specification pinning fixed tasks, `base_snap_id`, **one variable cluster** moved at a time, repetition count $k$, declared nondeterminism policy (`env_tier`, network, time), and evaluation oracles. Mid-run edits mint a new spec hash (anti-Goodhart). |
| **Variable Clusters** | The runtime knobs an operator or agent may compare: (A) Model/routing (`model_id`, `thinking_effort`, provider), (B) Persona/`Preset`, (C) Project teaching (`AGENTS.md`, skills, fixtures), (D) Budget/authority, (E) Pace/memory (`/compact` policy), (F) Playbook (`WorkflowSpec` hash). Build-time substrate invariants (DDL, OCC, auth algebra) are excluded. |
| **Cell (Lane Fork)** | One isolated `eh.fork` branch per $(\text{assignment} \times \text{repetition})$ where the task runs from `base_snap_id`. |
| **Oracle (`experiment.oracle`)** | Read-only grader emitting an audited verdict span carrying `oracle_id`, version, and input CAS refs (`Boxfile` test suite, golden `eh.diff`, or billed LLM-judge `context.send`). |
| **Promote** | Approval-gated write-back of a winning configuration into `Preset`, project instruction files, or budgets (`comp.supersede_record`). |

---

## 2. Core Primitives & Interfaces

- **Pattern Whitelist (Single-Player Self-Tuning)**:
  1. **A/B (or Small Matrix) Compare**: Run $k$ repetitions per candidate assignment on isolated lane forks; project pass rate, token cost, and wall time directly from `trace_span_*`.
  2. **Golden Regression Sentinel**: Re-run a pinned task set against a fixed `base_snap_id` after model or tooling upgrades.
  3. **Gated Promote**: Record and apply the winning configuration under human approval (or authorized capability grant).
- **Benchmark & Git Interop**: Standard `import_from_git(repo, commit_ish) -> snap_0` and unified diff export (`model_patch` via `eh.diff` / `export_to_git`) across TypeScript, Rust, Go, Python 3, and Java.

---

## 3. Hard Invariants (The Five Honesty Rules)

1. **Replay the Task, Never the Trajectory**: Reproduction re-runs the task from `base_snap_id` under the candidate config—never replaying a recorded action tape as fake proof.
2. **Declared Nondeterminism & Repetition ($k$)**: Single green runs are never treated as law; $k$ repetitions and environment tiers are explicit in `ExperimentSpec`.
3. **Audited Oracle Identity**: Every oracle verdict records its exact identity and inputs; LLM-judge calls are ordinary billed `context.send` turns under reservations.
4. **First-Class Negative Cells**: Failed cells and regressions remain permanently visible as Time Tree lanes and are never silently pruned.
5. **Read-Only Graders & Gated Promotion**: Oracles are strictly read-only on the graded lane; promoting a winner requires a recorded approval gate to prevent self-endorsement loops.

---

## 4. Delegated Engineering Specifications

- Reserved `experiment.*` span namespace & `domain_compensations` (`comp.supersede_record`): [`engineering/schema_and_contracts.md`](engineering/schema_and_contracts.md)
- Unified diff (`model_patch`) hunk format & Git interop: [`engineering/backend.md`](engineering/backend.md)
- **Surface 3 (`Workflow / Experiment`)** comparison view.
