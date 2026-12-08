# ReAssay Roadmap

Living task list derived from the owner's recent design prompts (2026-12-07/08). Docs are the law; this file is navigation + work tracking, not a second constitution.

## Design ideas

- **Minimal substrate.** Reject complexity that does not buy capability. Grow by composing a few primitives, not by accumulating harness surface.
- **`taste + model + scaffold`.** Human taste is the scarce observation/feedback layer; the model is the reasoner; the scaffold turns text into execution. Taste exists but should be compressed over time.
- **`goal + eval + policy`.** Goal anchors the work without becoming rigid; eval must resist Goodhart and adversarial feedback; policy is the optimized object with a huge discrete space.
- **Agent architecture is a three-way best-practice tension.** XP-style rapid development, massive extensibility, and compatibility with existing paradigms pull against each other. The architecture is the honest trade-off among them, plus the foundation, commitments, guardrails, and self-damage limits that keep the trade-off from collapsing.
- **`6+3+2`.** Six objects: `filesystem`, `workspace`, `session`, `history`, `workflow`, `experiment`. Three cross-cutting docs: `authority`, `concurrency`, `traceability`. Two surfaces: `human_interface`, `model_actuation`.
- **Session is virtual; context is real.** `session` is an append-only list of pointers; `context` is the real event stream and exact model window.
- **Full visibility.** Every recorded decision input/output is inspectable or explicitly marked as an omission, truncation, redaction, unrecorded, or unavailable gap. No hidden reasoning, no invented facts, no silent effects.
- **Append-only canonical history.** Corrections append; no fake undo; conflicts fail closed.
- **Safe regex only.** Go/Rust native safe engines; reject exponential-backtracking patterns after AST analysis.
- **No pipeline DSL.** Compose primitives explicitly; no hidden pipeline syntax.
- **Authority is a capability/ownership problem.** Root sovereignty, monotonic downward grants, explicit reversible/irreversible classes, no permission from prose or trace.
- **UI is a first-class surface.** Full visibility, one streaming transcript with three row alignments, normal density, and game-like engagement are design goals; build in the real app stack, not a separate design toy.

## Current state

- Core docs live at `docs/` top level: 6 objects + 3 cross-cutting + 2 surfaces + index.
- `docs/context.md` was renamed to `docs/session.md`; the `context` object was not renamed or merged.
- `docs/trace.md` was renamed to `docs/traceability.md`.
- Implementation contracts live under `docs/engineering/`.
- Root `README.md` and `docs/README.md` are navigation-only.
- `docs/session.md` models `session` as a virtual append-only pointer list over a real `context` stream.
- A2 slimmed the cross-cutting and surface docs without losing decisions.
- B1 landed one streaming transcript with model, tool, and human lanes; B2 is a CSS hook only.
- Backend Phase-1 store/RPC exists; targeted `internal/store` and `internal/manifest` tests pass. The full-suite baseline is not clean.
- Workflow has no final selection yet; D1 investigation + joint selection report is complete. Recommendation: minimal ReAssay durable workflow kernel + thin experiment matrix/script/evaluation layer; runner-up: Temporal + adapter. D2 waits for owner sign-off. See `docs/engineering/proposals/workflow_and_experiment_selection.md`.
- `main` is synchronized with `origin/main` after the latest pushed checkpoint; subsequent verification edits are checkpointed before push.

## Planning rules

1. A task starts only when every prerequisite is done.
2. Parallel work must not edit the same files.
3. Subagents do not commit; the driver reviews diffs and commits.
4. Docs are law. Backend work waits for the docs decisions it depends on.
5. Scratch experiments stay outside the repo, or under `docs/engineering/proposals/` if they are design records.

## Dependency graph

```text
A0 decisions (done)
 ├─> A1 object docs slimming ─┐
 ├─> A2 cross-cutting docs ───┼─> A3 link verification
 ├─> B1 transcript UI ─> B2 trace mirror ─> B3 engagement
 ├─> D1 joint workflow + experiment selection
 │     └─> D2 workflow kernel design ─> D3 workflow + OTel ─> E2 experiment runtime
 │                                    └─> E1 experiment model
 └─> C1 session/context + store ─> C2 filesystem/workspace/history
                                  └─> C3 authority/concurrency ─> F1 scale
```

Backend critical path: `A0 → A1/A2 → C1 → C2 → C3 → F1`.
Product critical path: `A0 → D1 → D2 → D3 → E2`.

Completed in current checkpoint: `A1`, `A2`, `B1` (basic transcript), `D1`.

Ready after this checkpoint: `B2`, `C1`, `C0` (with C1); `D2` waits for owner sign-off on `D1`. `B3` waits for owner input; `E1` waits for `D2`; `E2` waits for `E1` + `D3`.

`D1` is an investigation and selection gate, not a design. `D2` waits for owner sign-off on `D1`. `E1` cannot start before `D2` because experiment and workflow are selected jointly, workflow first.

## Lanes

### Lane A — Docs law

| ID | Task | Depends on | Files |
|---|---|---|---|
| A0 | Confirm session, archive, and composite decisions | — | `docs/session.md` (done) |
| A1 | Slim object docs: duplication, filler, ambiguity | A0 | `filesystem`, `workspace`, `history` (`experiment` waits for E1) |
| A2 | Slim cross-cutting and surface docs | A0 | `authority`, `concurrency`, `traceability`, `human_interface`, `model_actuation` |
| A3 | Verify links and stale paths after slimming | A1, A2 | repo-wide, read-only |

### Lane B — UI

| ID | Task | Depends on | Files |
|---|---|---|---|
| B1 | Three-row streaming transcript in the real app | A0 | `app/src/routes/SessionRoute.tsx`, `app/src/styles/app.css` |
| B2 | Trace mirrors left/right while tool stays center | B1 | same as B1 |
| B3 | Game-like engagement direction | B1, owner input | `docs/human_interface.md`, UI proposal |

### Lane C — Backend substrate

| ID | Task | Depends on | Files |
|---|---|---|---|
| C1 | Session/context model and store alignment | A1, A2 | `backend/internal/store` |
| C2 | `filesystem`, `workspace`, `history` substrate | C1 | backend |
| C3 | `authority`, `concurrency` substrate | C2 | backend |
| C0 | Remove dead code; keep backend aligned with docs | can run with C1 | backend |

### Lane D — Workflow and OTel

| ID | Task | Depends on | Files |
|---|---|---|---|
| D1 | Joint workflow + experiment investigation and selection | A2 vocabulary | `docs/engineering/proposals/workflow_and_experiment_selection.md` |
| D2 | Minimal workflow kernel design | D1, owner sign-off | `docs/workflow.md` revision + proposal |
| D3 | Workflow implementation + OTel span writer | D2 | backend, `docs/engineering/schema_and_contracts.md` |

### Lane E — Experiment

`experiment` is deliberately small: a **parameter matrix**, a **script**, and an **evaluation matrix**. The hard parts are setup, reuse of mature designs, permission safety under script registration, and the agent-system boundary.

| ID | Task | Depends on | Files |
|---|---|---|---|
| E1 | Experiment model: matrix + script + evaluation matrix; registration safety | D2 | `docs/engineering/proposals/experiment_model.md` |
| E2 | Executable experiment runtime | E1, D3 | backend |

### Lane F — Scale

| ID | Task | Depends on | Files |
|---|---|---|---|
| F1 | Multiplayer, multiagent, multiplatform authority | C3 | deferred |

## Tasks

### Phase 0 — Docs and repo hygiene

- [x] **A0** Rename `docs/context.md` to `docs/session.md`; keep `context` as the real object.
- [x] Rename `docs/trace.md` to `docs/traceability.md`; update references.
- [x] Move `api_contract.md` and `schema_and_contracts.md` back under `docs/engineering/`.
- [x] Make root `README.md` and `docs/README.md` navigation-only.
- [x] Sync the `docs-6-3-2` documentation set into `main` without merging unrelated code.
- [x] Update `.gitignore` for scratch and test artifacts; commit all current work.
- [x] **A0** Model `session` as a virtual append-only pointer list over a real `context` stream.
- [x] **A1** Slim object docs (`filesystem`, `workspace`, `history`); `experiment` waits for E1; preserve decisions.
- [x] **A2** Slim cross-cutting and surface docs; preserve decisions.
- [x] **A3** Verify repo-owned links after renames, moves, and slimming; no stale `context.md`, `trace.md`, or top-level contract paths. Vendor `docs/reference/upstream` and `docs/engineering/research` are not rewritten.
- [x] **A0** Archive semantics: `session.archive` (display prune + teardown + reclaim) and `context.archive` (seal stream) are orthogonal.
- [x] **A0** Core operation set: `create`, `append`, `archive`, `read`, `grep`; `session` adds `glob`.
- [x] **A0** Composite placement: `session.compact` is a session composite; retry is workflow; child spawn is workflow.

### Phase 1 — Substrate

- [ ] **C1** `session`/`context`: virtual pointer list + real event stream; clear ownership and operation split.
- [ ] **C2** `filesystem`: real host-tree bytes, paths, metadata, recorded reversible mutations.
- [ ] **C2** `workspace`: virtual mounts/root sets, app-provided domains, discovery scopes, toolchain slots, shims.
- [ ] **C2** `history`: append-only events, snapshots, forward/backward ops, reconstruct/diff/fork/rewind.
- [ ] **C3** `authority`: root sovereignty, read/write/exec permission, ownership, attenuation, irreversible authorization.
- [ ] **C3** `concurrency`: HLC ordering, expiring claims, OCC read/write sets, scoped branch halt, fail-closed conflict.
- [ ] **C0** Remove dead code and keep the backend aligned with the docs.

### Phase 2 — Workflow and OTel

- [x] **D1** Investigate existing paradigms and de facto specifications: durable execution, ETL orchestration, node graphs, agent orchestration, and experiment tooling.
- [x] **D1** Compare candidates on history automation, traceability, permission safety, compatibility, agent-system fit, operational cost, and minimal-substrate fit.
- [x] **D1** Select workflow + experiment jointly; workflow first. Produce a recommendation, runner-up, and evidence. Owner sign-off required before D2.
- [x] **D1** Define the agent-system boundary: what is a workflow step, what is agent-internal, and which authoring styles are compatible.
- [ ] **D2** After owner sign-off, design the minimal workflow kernel: steps, transitions, attempts, retries, timeouts, cancellation, error routes, human gates, replay/versioning, compensation, `fanout all|race`.
- [ ] **D3** Reconcile `workflow.*` span reservations in the schema and `traceability` vocabulary.
- [ ] **D3** Integrate OTel through a custom append-only span writer; no sampling gaps, explicit overflow, no second source of truth.
- [ ] **D3** Keep workflow canonical history independent of trace data.

### Phase 3 — Experiment

- [ ] **E1** Model `experiment` minimally: a parameter matrix, a script, and an evaluation matrix. Nothing more in the core.
- [ ] **E1** Define setup and reuse of mature designs instead of inventing an evaluation framework.
- [ ] **E1** Make script registration an authority operation: declared capabilities, no self-grant, no ambient authority, fail closed.
- [ ] **E1** Separate agent-system concerns from workflow and experiment concerns; document compatible authoring styles.
- [ ] **E2** Runtime: cells, read-only oracles, repeated trials, recorded environment, failed cells retained.
- [ ] **E2** Optional promotion is a separate authorized write-back; never implied by an experiment.

### Phase 4 — UI

- [ ] **B1** Full visibility and expandable inspection of model activity and decision inputs/outputs.
- [x] **B1** Use one plain streaming transcript. No custom grid, no fixed three-pane layout.
- [x] **B1** Only three row patterns:
  - `offset + block` (model, left)
  - `small offset + small block` (tool, center)
  - `block + offset` (human, right)
- [x] **B1** Rows append vertically while streaming; content height is natural; no truncation, fixed height, or hidden overflow.
- [ ] **B2** `trace` mirrors left/right while keeping tool center. CSS hook only; wiring pending.
- [x] **B1** Implement directly in `app/` with the existing React 18 + Vite stack and current CSS tokens. No OpenUI, no separate design system.
- [x] **B1** Copy established chat/transcript behavior instead of inventing a layout language.
- [ ] **B3** Decide the game-like engagement direction without breaking full visibility or minimal change.

### Phase 5 — Scale

- [ ] **F1** Extend authority toward multiplayer, multiagent, and multiplatform use.
- [ ] **F1** Decide whether the web surface needs a separate permission type.
- [ ] **F1** Define ownership as a heap/lease model: seize/return, standing grant, peer negotiation, conflict notice.
- [ ] **F1** Keep future direction in the roadmap, not back in frozen core docs.

## Decisions

Defaults below unblock work. The owner can veto any default; a veto re-opens the dependants.

- Archive semantics: `session.archive` and `context.archive` are orthogonal. Both append a marker; neither deletes canonical events.
- Core operations: `create`, `append`, `archive`, `read`, `grep`; `session` adds `glob`.
- `session.compact`: composite, not a core primitive.
- Retry: workflow-level, spanning multiple sessions.
- Model-parameter changes: new session only; no in-place switching.
- Public noun: documents say `session`; the real backend object remains `context`.
- `authority`: core doc keeps principles and selection criteria; heap/lease mechanics live in engineering.
- `experiment` core: parameter matrix + script + evaluation matrix. No separate evaluation framework.
- Workflow and experiment are selected jointly; workflow first. `D1` is investigation and selection, not a design.
- Script registration is an authority operation. Registration declares capabilities; runtime authority is evaluated per step/cell; scripts cannot self-grant.
- Agent-system boundary is explicit: model turn, session/context, tool calls, subagents, and presets are agent-internal; durable control and dataflow are workflow; matrix execution and grading are experiment.
- `traceability`: "full protection" means canonical history + provenance + recoverable source; display and export may be curated.
- UI: "game-like" is an open design question; it cannot break full visibility or minimal change.

## Verification

- No CJK added in changed repo docs or code.
- Link check after every rename, move, or doc slimming.
- `go test ./internal/store -run TestResolveSchemaDocFromRepoRoot`
- `go test ./internal/manifest`
- `cd app; npm run typecheck; npm test; npm run build` after UI changes.
- `pytest tests/backend/ddl` and `pytest tests/backend/rpc` when the binary and toolchain are available.
- Track the pre-existing full-suite baseline separately; do not claim a clean suite until it is clean.
