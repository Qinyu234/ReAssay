# ReAssay Documentation Index (`6 + 3` Core Architecture + Delegated Engineering Specs)

- [`../README.md`](../README.md) 鈥?Top-level overview, motivation, design thesis, `6 + 3` architecture map, and repository entry points.
- [`../ROADMAP.md`](../ROADMAP.md) 鈥?Phased execution roadmap (Phase 0 $\to$ Phase 4), exit gates, and permanent non-goals.

---

## Top-Level `6 + 3` Constitutional Documents (`docs/`)

Top-level documents define **strict boundaries, aligned vocabulary, core primitive signatures, and hard invariants**. All concrete implementation details (SQLite DDL, JSON-RPC wire types, library versions, UI tokens, and quality gates) are delegated to [`docs/engineering/`](#delegated-engineering-specifications-docsengineering).

### Six Operational Concepts (`6`)
1. [`filesystem.md`](filesystem.md) 鈥?Exposed host OS **`Filesystem`** surface where all Bash commands are replaced by registered native `fs_*` operators (`Read`/`Edit`/`StringReplace` external lowering), zero-scripting syntax without pipelines (`|`), read-only-first default, CAS-first live sync, and race-free path confinement.
2. [`workspace.md`](workspace.md) 鈥?Two-tree **`Workspace`** view (`mount_path` $\leftrightarrow$ `host_path`), exclusive workbench live-sync posture with startup drift reconciliation, `.gitignore` != permission, `AGENTS.md`/`CLAUDE.md`/`GEMINI.md` discovery, `Boxfile` execution boundary, `QuarantineInbox` `curl`, and Surface 1 (`IDE / Read`) logical-line bridge.
3. [`context.md`](context.md) 鈥?Model-facing **Context Engineering projection** (6 core ops; all traceability owned by `execution_history`), the **`context 鈫?session 鈫?agent` stack**, `Preset` edit lowering, plain-doc Skills, Pi/OpenCode multi-provider wire adaptation, **`/compact` coupled with `Session` management (Session Epoch Rotation)**, vertical subagent delegation, and four session wait states.
4. [`execution_history.md`](execution_history.md) 鈥?Generalized **`Tape` substrate owning ALL traceability, reconstruction (`eh.reconstruct`), forward-compensating rollback (`eh.rollback_to`), independent copy branching (`eh.fork`), time/snapshot diffing (`eh.diff`), history search (`eh.query`), and replay (`eh.replay`)** via 3 CAS compensation primitives.
5. [`workflow.md`](workflow.md) 鈥?Single-player recorded multi-step work across sessions and irreversible boundaries: `series` chain, bounded `loop(counter)` oracle retries, and optional `fanout(concu | race)` over span-driven crash recovery (Phase 4).
6. [`experiment.md`](experiment.md) 鈥?Single-player before/after evaluation and approval-gated winner promotion: A/B config comparisons, golden regression sentinels, task-level replay honesty, and Git/benchmark interop (Phase 4).

### Three Cross-Cutting Planes (`3`)
7. [`concurrency.md`](concurrency.md) 鈥?Central 2-tuple HLC total order, fenced auto-expiring TTL leases, typed two-phase `(ReadSet 鈭?WriteSet)` OCC validation on canonical OS paths, Scoped Branch Halt watermark + sibling cascade, and single-writer SQLite (WAL) posture.
8. [`trace.md`](trace.md) 鈥?Append-only local OpenTelemetry `ES` correlation (`trace_span_*`), the **Three-Surface Workbench** (`IDE/Read` 路 `Agent/Session` 路 `Workflow/Experiment` + shared bottom time scrubber + secondary `/tree` Global Time Tree), streaming `Hold/Compare/Flag`, three-tier approvals, and the **UI craft discipline** (**鏋佺畝**, **Wuselfaktor** + **Brilliant** loops, **渚挎嵎 > 鏄撶敤 > 鍖呭 > 缇庤 + 鍏煎**, anti-Nord light default).
9. [`authority.md`](authority.md) 鈥?Four-layer resource authority model (no inter-process/IPC address book): immutable `session_grants`, vertical spawn attenuation ($\mathcal{C}_{\text{child}} = \mathcal{C}_{\text{parent}} \sqcap \mathcal{C}_{\text{req}}$, 鍙笅涓嶄笂), single-use `exec_tickets`, Two-Room monotonic taint (`*-property`), OS-keychain Secret broker, and audited destructive-ops gate.

---

## Delegated Engineering Specifications (`docs/engineering/`)

Consumed directly by build/test agent swarms and automated quality gates:

- [`engineering/schema_and_contracts.md`](engineering/schema_and_contracts.md) 鈥?**Physical Law**: Single-writer SQLite (WAL) DDL (26 tables, 19 triggers, 10 indexes), Host Gateway `Authorizer` PDP invariants, JSON-RPC 2.0 wire envelope, and Provider Adapter Wire Matrix.
- [`engineering/api_contract.md`](engineering/api_contract.md) 鈥?**The Pinned RPC Port**: Every Gateway method's params/result/error codes, keyset pagination convention ($\le 200$ items), and SSE `/rpc/events` notifications.
- [`engineering/backend.md`](engineering/backend.md) 鈥?**Backend Build Direction**: Pinned dependency verdicts, copy sources, Linux (`bwrap + cgroup v2` / `landlock`) & Windows Job Object supervision, `os.Root` `securepath`, and build order.
- [`engineering/frontend.md`](engineering/frontend.md) 鈥?**Frontend Implementation Spec**: Locked MIT stack, component hierarchies across the three surfaces + Global Time Tree, client cache map, `Hold/Compare/Flag` streaming protocol, and build phases (`F0鈥揊9`).
- [`engineering/ui_design.md`](engineering/ui_design.md) 鈥?**Visual & Interaction Craft Port**: Wuselfaktor + Brilliant design tokens, anti-Nord light/dark hex palettes, typography scale, motion timings, and anti-flash invariants (闂厜寮归槻鎶?.
- [`engineering/style.md`](engineering/style.md) 鈥?**Code Style & Quality Gates**: `gofmt` / Prettier law, structural size/complexity budgets, markers-only comment ban, and parent-owned `TEST 鈫?CODE 鈫?MUT` + fuzz + CRAP automation.
- [`engineering/verification.md`](engineering/verification.md) 鈥?**Verification & Literature**: Negative security test gates, TLC-verified TLA+ protocol models (`OccCommit`, `SendReservations`, `spec/ui/*`), and primary-source systems references.
- [`engineering/wheel_inventory.md`](engineering/wheel_inventory.md) & [`engineering/research/`](engineering/research/) 鈥?32-component wheel-reinvention audit and domain research verdicts.
- [`engineering/reference/README.md`](engineering/reference/README.md) 鈥?Curated 7-vendor model-visible tool comparison, capability inventory, and instruction catalog.
- [`engineering/agent_progress.md`](engineering/agent_progress.md) 鈥?Subagent handoff ledger and `TEST 鈫?CODE 鈫?MUT` slice queue.
