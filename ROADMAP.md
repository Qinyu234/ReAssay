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
- B1 basic transcript, full expandable inspection, complete pagination drain, explicit gaps, and visible load errors are present. B2 is wired: the `Trace lanes` toggle applies `transcript-body--trace`, mirroring assistant/user lanes while the tool lane stays centered.
- C1 is implemented: append-only `session_entries`; session create/append/read/grep/glob/archive; context create/read/grep/archive; archived read/grep; context seal marker. Verified with backend `go test ./...`, app `typecheck`/`test`/`build`, focused Playwright inspection tests, and root `go test ./...`.
- C0 is complete: unreachable `history.replay`, `session.resume`, and `session.compact` dispatch cases and interface stubs are removed; `history_replay.go` remains as a documented reserved internal capability (`history.replay` is reserved and not registered). Backend `go test ./... -count=1` and `go vet ./...` pass.
- Workflow + experiment D1 is complete and the owner selected the in-house minimal kernel. The fixed shape is three operators (`series`, bounded `loop`, `fanout(all|race)`), steps as agent-profile initialization leaves, globally registered versioned initialization profiles, external authority, and environment as associated `history`. D2 design draft: `docs/engineering/proposals/workflow_kernel.md`; owner chose the initialization/default option for every open micro-decision on 2026-12-08. `docs/workflow.md`, `docs/experiment.md`, `docs/history.md`, and `docs/traceability.md` are reconciled; code follows after docs.
- B3 is a long-term research direction, not an immediate feature. A research note now covers game-engine-level streaming, game feel, `Wuselfaktor`, and candidate directions without selecting one: `docs/engineering/proposals/engagement_research.md`. Owner review is pending.
- `main` is synchronized with `origin/main`; C1 and B1 are committed and pushed. D2 design docs are pending owner review.

## Execution plan (docs-first, code-last)

Owner order 2026-12-08: finish documentation sync and slimming first; touch code last. Owner-judgment design questions are parked with explicit defaults. Work continues on everything else until the remaining list is done or parked.

| Order | Work | Gate | Status |
|---:|---|---|---|
| 0 | **Docs sync + slim**: reconcile `docs/workflow.md`, `docs/experiment.md`, `docs/history.md`, `docs/traceability.md`, and the pinned contract with the selected minimal kernel and environment semantics. No code. | D1 owner selection | next |
| 1 | **C0** dead-code and backend/docs alignment: remove unreachable `history.replay`, `session.resume`, `session.compact`; keep `history_replay` as documented reserved internal capability; verify reserved-field status. | Docs P0 | done; `go test ./...` and `go vet ./...` pass |
| 2 | **B2** trace mode mirrors left/right lanes while tool stays centered. | B1; docs P0 | done; app typecheck/test/build, eslint, prettier pass |
| 3 | **C2** substrate gaps in audit order. Slice 1 done: (a) dispatch/method-set drift verified; mount containment fail-closed for reads; `history.fork` documented copy-on-write identity; conversation rollback narrowed to reserved. Remaining: mount read gate (C3 authority), `fs_tee`, remaining fs writes, forward-ops, workspace bind/discover, OCC fail-closed write. `history.fork` snapshot identity and `conversation` rollback are resolved by documented reservation; `history.read_time` and `history.record_irreversible` are implemented. | C1; docs P0 | in progress |
| 4 | **C3** authority + concurrency substrate. | C2 | blocked by C2 |
| — | **D2 micro-decisions** (step override, per-iteration re-init, fanout branch shape, environment block list, client-cooperation boundary) | owner judgment | resolved by initialization default 2026-12-08 |
| — | **D3** workflow implementation + append-only OTel writer | D2 doc finalization | blocked by D2 docs |
| — | **E1** experiment model + registration safety | D2 doc finalization | blocked by D2 docs |
| — | **E2** experiment runtime | E1 + D3 | blocked by E1/D3 |
| — | **B3** long-term engagement research | owner direction | research note only |
| — | **F1** multiplayer/multiagent/multiplatform authority | C3 | blocked by C3 |

### Owner decisions by initialization default (2026-12-08)

Owner direction: choose the initialization/default option for every listed decision. These are now adopted, not parked; a later owner answer can still veto one and re-open only its dependants.

| Question | Adopted default | Dependants |
|---|---|---|
| May a `step` override profile fields? | No; inputs are data, not configuration. | D2 schema |
| Does `loop` re-initialize the profile each iteration? | Yes; reproducible per iteration. | D2 schema |
| Are `fanout` branches single steps or nested operator trees? | Nested operator trees. | D2 schema |
| Does interruption/restart belong only to `series`? | Yes. | D2 policy |
| Which `history` modules are the environment of a cell? | E1 must name them; unlisted means black box. | E1 |
| Client-cooperation boundary for human gate / cancel / steer? | Recorded commands, no hidden channel. | D2/D3 |
| Are non-agent step leaves (`tool`, `human`, `code`, wait) in the minimal kernel? | No; agent step carries them internally until a real need appears. | D2/D3 |
| B3 engagement direction | Research only; no selection. | B3 |

Completed: Phase 0 `A0`/`A1`/`A2`/`A3`; C1; B1 basic transcript and full inspection; D1 selection. The order above is execution order, not a claim of completion. Parallel rows must not edit the same files.

## Planning rules

1. Documentation corrections and owner sign-off precede implementation.
2. A task starts only when every prerequisite is done.
3. Parallel work must not edit the same files.
4. Subagents do not commit; the driver reviews diffs and commits.
5. Docs are law. Backend work waits for the docs decisions it depends on.
6. Scratch experiments stay outside the repo, or under `docs/engineering/proposals/` if they are design records.

## Slice definitions

These boundaries prevent parked or partial code from being described as complete.

| Slice | In scope | Explicitly out of scope |
|---|---|---|
| `C1` | Append-only `session_entries` pointer/state ledger; `sessions.active_context_id` as current cache; `session.create/append/read/grep/glob/archive`; `context.create/read/grep/archive`; context seal marker; read/grep on archived contexts; keyset pagination; safe RE2; contract and manifest alignment. | Authenticated principal attribution; permission enforcement; lease creation, renewal, expiry, or fencing; revocation/teardown/reclaim; `session.compact`; `session.resume`; retry; child spawn; non-text context grep. |
| `C2` | Real host-tree bytes and metadata; path and mount safety; recorded reversible mutations; workspace roots, domains, discovery scopes, toolchain slots, shims; append-only history events, snapshots, forward/backward ops, reconstruct/diff/fork/rewind. | Multi-principal authority; claims; network policy widening; irreversible-effect authorization. |
| `C3` | Root sovereignty; grant attenuation; authenticated principal mapping; `writer_principal` attribution; leases and fencing; expiring claims; OCC read/write sets; scoped branch halt; fail-closed conflict; revocation cascade; teardown/reclaim; irreversible authorization recheck. | Multiplayer/multiagent/multiplatform scaling (`F1`); workflow/experiment runtime (`D3`/`E2`). |
| `C0` | Remove genuinely dead code; align backend comments and tests with docs; review every reserved field and mark it **implemented** or **reserved**. | Deleting reserved substrate (`active_lease`, `lease_epoch`, `lease_expires_at_ms`, `forward_ops_json`, `domain_compensations`, `file_blobs`, `file_trees`, `staged_reads`) merely because C1 does not use it. |

A marker-only `session.archive` and a table-only `session_entries` are C1 deliverables, not the full archive or authority story. C3 owns the semantics that make them complete.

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

Completed: `A1`, `A2`, `C1`, and `B1` (basic transcript + full inspection). D1 investigation is complete, but selection is not.

Ready now: `C0`, `B2`, and `C2` (after C1). `D2` waits for owner selection after D1 paradigm review. `B3` is research-only until the owner chooses a long-term direction. `E1` waits for `D2`; `E2` waits for `E1` + `D3`.

`D1` is an investigation and owner-selection gate, not a design. D1 recommendation and runner-up are evidence, not a final choice. `D2` waits for owner selection. `E1` cannot start before `D2` because experiment and workflow are selected jointly, workflow first.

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
| B3 | Long-term engagement research | B1, owner input | `docs/engineering/proposals/engagement_research.md` |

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

- [x] **C1** `session`/`context`: virtual pointer list + real event stream; clear ownership and operation split.
- [ ] **C2** `filesystem`: real host-tree bytes, paths, metadata, recorded reversible mutations.
- [ ] **C2** `workspace`: virtual mounts/root sets, app-provided domains, discovery scopes, toolchain slots, shims.
- [ ] **C2** `history`: append-only events, snapshots, forward/backward ops, reconstruct/diff/fork/rewind.
- [ ] **C3** `authority`: root sovereignty, read/write/exec permission, ownership, attenuation, irreversible authorization.
- [ ] **C3** `concurrency`: HLC ordering, expiring claims, OCC read/write sets, scoped branch halt, fail-closed conflict.
- [x] **C0** Remove dead code and keep the backend aligned with the docs. Removed unregistered `history.replay`, `session.resume`, and `session.compact` dispatch/interface stubs; retained `history_replay.go` as reserved internal history capability.

### Phase 2 — Workflow and OTel

- [x] **D1** Investigate existing paradigms and de facto specifications: durable execution, ETL orchestration, node graphs, agent orchestration, and experiment tooling.
- [x] **D1** Compare candidates on history automation, traceability, permission safety, compatibility, agent-system fit, operational cost, and minimal-substrate fit.
- [x] **D1** Record owner direction: workflow operators are `series`, bounded `loop`, and `fanout(all|race)`; operator policy may be complex but no new base primitives. Agent profiles are globally registered and versioned initialization bundles with `preset`, `model_spec`, and `auth`; memory is a `preset` component with an append/inject interface; skills belong to the workspace/environment; permissions are external to the spec/profile. A spec change interrupts the workflow and belongs to `series` policy. An experiment environment is the associated `history` modules; without history it is an explicit black box. Mock events are deferred beta; OTel is the highest-priority projection.
- [x] **D1** Select workflow + experiment jointly; workflow first. Produce a recommendation, runner-up, and evidence. Owner selected the in-house minimal kernel on 2026-12-08; see [`workflow_and_experiment_selection.md`](docs/engineering/proposals/workflow_and_experiment_selection.md).
- [x] **D1** Define the agent-system boundary: what is a workflow step, what is agent-internal, and which authoring styles are compatible.
- [x] **D2** Design the minimal workflow kernel: steps, attempts, retries, timeouts, cancellation, error routes, replay/versioning, compensation, `fanout all|race`, `series`, bounded `loop`. Draft in [`workflow_kernel.md`](docs/engineering/proposals/workflow_kernel.md); owner chose the initialization/default option for every open decision on 2026-12-08. `docs/workflow.md` is reconciled to the minimal kernel.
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

- [x] **B1** Full visibility and expandable inspection of model activity and decision inputs/outputs.
- [x] **B1** Use one plain streaming transcript. No custom grid, no fixed three-pane layout.
- [x] **B1** Only three row patterns:
  - `offset + block` (model, left)
  - `small offset + small block` (tool, center)
  - `block + offset` (human, right)
- [x] **B1** Rows append vertically while streaming; content height is natural; no truncation, fixed height, or hidden overflow.
- [x] **B2** `trace` mirrors left/right while keeping tool center. Wired through an explicit `Trace lanes` toggle and `transcript-body--trace`; assistant/user lanes swap automatically, tool stays centered.
- [x] **B1** Implement directly in `app/` with the existing React 18 + Vite stack and current CSS tokens. No OpenUI, no separate design system.
- [x] **B1** Copy established chat/transcript behavior instead of inventing a layout language.
- [ ] **B3** Research a long-term game-like engagement direction: game-engine-level streaming rendering, game paradigms, and `Wuselfaktor`. No implementation and no gamification.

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
- Workflow and experiment are selected jointly; workflow first. `D1` is investigation and owner selection, not a design. The recommendation is provisional until the owner chooses.
- Script registration is an authority operation. Registration declares capabilities; runtime authority is evaluated per step/cell; scripts cannot self-grant.
- Agent-system boundary is explicit: model turn, session/context, tool calls, subagents, and presets are agent-internal; durable control and dataflow are workflow; matrix execution and grading are experiment.
- `traceability`: "full protection" means canonical history + provenance + recoverable source; display and export may be curated.
- UI: "game-like" is a long-term research question; it cannot break full visibility or minimal change and does not imply points, streaks, rewards, or invented games.
- C1 contract default: append-only `session_entries` for pointers; `sessions` stays mutable current-state metadata; `context.archive` appends a `system_summary` seal marker with a canonical text `archive_marker`; `context.grep` searches canonical text blocks; `session.grep` uses safe RE2; `session.glob` matches label/name.
- `session.archive` full semantics include teardown/reclaim/revocation, which remain C3 work. A marker-only implementation must not be described as complete.
- C0 reserved fields (`active_lease`, `forward_ops_json`, `domain_compensations`, `file_blobs`, staged reads) must be documented as implemented or explicitly reserved; do not silently delete them.

## Verification

- No CJK added in changed repo docs or code. Checked on the changed docs and code files.
- Link check after every rename, move, or doc slimming. Local links in the changed docs resolve.
- Backend: `cd backend; go test ./... -count=1` passed on 2026-12-08 after C0.
- `go vet ./...` and `gofmt -l .` in `backend` are clean.
- Root: `go test ./...` passed on 2026-12-08.
- App: `npm run typecheck`, `npm test` (32 passed), and `npm run build` passed on 2026-12-08 after B2.
- App lint: `npx eslint src --max-warnings 0` passed; `npx prettier --check` passed on the changed files.
- Focused Playwright: `npx playwright test e2e/inspection.spec.tsx e2e/pending-inspection.spec.ts` (8 passed) on 2026-12-08.
- `pytest tests/backend/ddl tests/backend/rpc` is not runnable in this environment: `python` resolves to the Windows Store stub and no `py` launcher is installed. Do not claim these passed.
- `git diff --check` passed after the code and docs changes.
