# ReAssay Roadmap

Living task list derived from the owner's recent design prompts (2026-12-07/08). Docs are the law; this file is navigation + work tracking, not a second constitution.

## Design ideas

- **Minimal substrate.** Reject complexity that does not buy capability. Grow by composing a few primitives, not by accumulating harness surface.
- **`taste + model + scaffold`.** Human taste is the scarce observation/feedback layer; the model is the reasoner; the scaffold turns text into execution. Taste exists but should be compressed over time.
- **`goal + eval + policy`.** Goal anchors the work without becoming rigid; eval must resist Goodhart and adversarial feedback; policy is the optimized object with a huge discrete space.
- **Agent architecture as an extreme development paradigm.** More than XP: foundation, commitments, guardrails, self-damage limits, and compatibility for adoption/data.
- **`6+3+2`.** Six objects: `filesystem`, `workspace`, `session`, `history`, `workflow`, `experiment`. Three cross-cutting docs: `authority`, `concurrency`, `traceability`. Two surfaces: `human_interface`, `model_actuation`.
- **Session is virtual; context is real.** `session` is an append-only list of pointers; `context` is the real event stream and exact model window.
- **Full visibility.** Every recorded decision input/output is inspectable or explicitly marked as an omission, truncation, redaction, unrecorded, or unavailable gap. No hidden reasoning, no invented facts, no silent effects.
- **Append-only canonical history.** Corrections append; no fake undo; conflicts fail closed.
- **Safe regex only.** Go/Rust native safe engines; reject exponential-backtracking patterns after AST analysis.
- **No pipeline DSL.** Compose primitives explicitly; no hidden pipeline syntax.
- **Authority is a capability/ownership problem.** Root sovereignty, monotonic downward grants, explicit reversible/irreversible classes, no permission from prose or trace.
- **UI is a first-class surface.** Full visibility, three-column clarity, normal density, and game-like engagement are design goals; production changes stay minimal until the design is pinned.

## Current state

- Core docs live at `docs/` top level: 6 objects + 3 cross-cutting + 2 surfaces + index.
- `docs/context.md` was renamed to `docs/session.md`; the `context` object was not renamed or merged.
- `docs/trace.md` was renamed to `docs/traceability.md`; all references updated.
- Implementation contracts moved back under `docs/engineering/`: `api_contract.md`, `schema_and_contracts.md`.
- Root `README.md` and `docs/README.md` are navigation-only.
- `docs/session.md` now models `session` as a virtual append-only pointer list over a real `context` stream.
- Backend Phase-1 store/RPC exists; targeted `internal/store` and `internal/manifest` tests pass. Full-suite baseline is not clean and must be tracked separately.
- `main` is ahead of `origin/main`; push is currently blocked by network/proxy.

## Tasks

### Phase 0 — Docs and repo hygiene

- [x] Rename `docs/context.md` to `docs/session.md`; keep `context` as the real object.
- [x] Rename `docs/trace.md` to `docs/traceability.md`; update references.
- [x] Move `api_contract.md` and `schema_and_contracts.md` back under `docs/engineering/`.
- [x] Make root `README.md` and `docs/README.md` navigation-only.
- [x] Sync the `docs-6-3-2` documentation set into `main` without merging unrelated code.
- [x] Update `.gitignore` for scratch and test artifacts; commit all current work.
- [ ] Slim the remaining core docs one by one: remove duplication, filler, and ambiguity; preserve decisions.
- [ ] Reconcile every core doc with the final `session`/`context` model.
- [ ] Verify all links after renames and moves; no stale `context.md`, `trace.md`, or top-level contract paths.
- [ ] Decide archive semantics: `session.archive` (display prune + teardown + reclaim) vs `context.archive` (seal stream).
- [ ] Decide the final core operation set: `create`, `append`, `archive`, `read`, `grep`; `session` adds `glob`.
- [ ] Decide where higher-order composites live: `session.compact`, configuration changes, multi-session retry, child spawn.

### Phase 1 — Substrate

- [ ] `filesystem`: real host-tree bytes, paths, metadata, recorded reversible mutations.
- [ ] `workspace`: virtual mounts/root sets, app-provided domains, discovery scopes, toolchain slots, shims.
- [ ] `history`: append-only events, snapshots, forward/backward ops, reconstruct/diff/fork/rewind.
- [ ] `session`/`context`: virtual pointer list + real event stream; clear ownership and operation split.
- [ ] `authority`: root sovereignty, read/write/exec permission, ownership, attenuation, irreversible authorization.
- [ ] `concurrency`: HLC ordering, expiring claims, OCC read/write sets, scoped branch halt, fail-closed conflict.
- [ ] Remove dead code and keep the backend aligned with the docs.

### Phase 2 — Workflow and OTel

- [ ] Design `workflow` properly, using mature systems (n8n, Temporal) under the `6+3+2` and minimalism constraints.
- [ ] Define durable steps, retries, timeouts, cancellation, error routes, human gates, replay/versioning, compensation, and `fanout all|race`.
- [ ] Reconcile `workflow.*` span reservations in the schema and `traceability` vocabulary.
- [ ] Integrate OTel through a custom append-only span writer; no sampling gaps, explicit overflow, no second source of truth.
- [ ] Keep workflow canonical history independent of trace data.

### Phase 3 — Experiment

- [ ] Make `experiment` executable: restricted language, legal versioned instruction replacement, disabled features, binary/bind boundary.
- [ ] Prioritize A/B test, backtest, and benchmark compatibility.
- [ ] Define pinned specs, cells, read-only oracles, repeated trials, confidence intervals, and promotion gates.
- [ ] Keep experiment separate from ordinary workflow execution.

### Phase 4 — UI

- [ ] Full visibility and expandable inspection of model activity and decision inputs/outputs.
- [ ] Three-column layout: model left, tools center, human right; `trace` can mirror left/right.
- [ ] Normal density: compact dialog spacing, left `block + 2 offsets`, center `offset + block + offset`, right `2 offsets`.
- [ ] Use OpenUI as an exploration harness for multiple variants; keep production changes minimal until pinned.
- [ ] Decide the game-like engagement direction without breaking full visibility or minimal change.

### Phase 5 — Scale

- [ ] Extend authority toward multiplayer, multiagent, and multiplatform use.
- [ ] Decide whether the web surface needs a separate permission type.
- [ ] Define ownership as a heap/lease model: seize/return, standing grant, peer negotiation, conflict notice.
- [ ] Keep future direction in the roadmap, not back in frozen core docs.

## Open decisions

- Canonical noun in APIs: document is `session`, but the real object remains `context`. Confirm the public vocabulary.
- `session.archive` vs `context.archive`: one teardown path or orthogonal?
- `session.compact`: primitive or composite?
- Retry: workflow-level or multi-session composite?
- Model-parameter changes: confirm the new-session recipe is the only supported path; no in-place switching.
- `authority`: which mechanisms belong in the core doc vs lower-layer implementation? "Heap" is not yet defined.
- `experiment`: what exactly is a "legal versioned instruction" and which language features are disabled?
- `traceability`: define "full protection" as canonical history + provenance + recoverable source, with selective display/export curation.
- UI: what does "game-like / anti-pattern engagement" mean in verifiable terms?

## Verification

- No CJK in repo docs or code.
- Link check after every rename or move.
- `go test ./internal/store -run TestResolveSchemaDocFromRepoRoot`
- `go test ./internal/manifest`
- `pytest tests/backend/ddl` and `pytest tests/backend/rpc` when the binary and toolchain are available.
- Track the pre-existing full-suite baseline separately; do not claim a clean suite until it is clean.
