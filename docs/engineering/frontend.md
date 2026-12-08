# `frontend` (Web SPA Workbench, Pages 1–3)

- **Owns**: The human-facing workbench — process boundary to the Host Gateway, information architecture, the three `trace` views, client state/versioning model, Global Time Tree interaction, `WaitingHuman` approval UX, streaming rules.
- **Hard Boundary**: The frontend is a **pure read/projection client**. No SQLite handle, no `file_blobs`, no history computation. Every rendered fact is a projection of a `history.*` result keyed by `(snap_id, hlc)`. Mutations are `history.*` / `context.*` / `fs_*` calls returning a new snapshot; the client re-projects.
- **Design rule**: copy proven market patterns; invent nothing except what `history` uniquely enables (snapshot/HLC pinning, fork/rollback). Each surface names its source. **Craft** lives in [`ui_design.md`](ui_design.md): vibe-working / **minimal** game-craft (convenient > easy > inclusive > beautiful), **Wuselfaktor** + Brilliant-class lesson loops, **habit compatibility** (big rewrites go unused unless clearly better), anti-Nord high-contrast light default—not gamification.
- **Links**: [`ui_design.md`](ui_design.md) · [`api_contract.md`](api_contract.md) · [`schema_and_contracts.md`](schema_and_contracts.md) · [`../traceability.md`](../traceability.md) · [`../workspace.md`](../workspace.md) · [`../session.md`](../session.md) · [`../history.md`](../history.md) · [`../authority.md`](../authority.md) · [`../../ROADMAP.md`](../../ROADMAP.md).

---

## 0. Copied Patterns (Source → Pattern → Adaptation)

| Surface | Copied from | Pattern | Adaptation for `execution_history` |
|---|---|---|---|
| Shell / IA | **VS Code** workbench | Activity bar + side bar + editor groups + bottom panel + **status bar**; docking, layout persistence, `⌘K` palette, breadcrumbs. | Editor groups host Workspace / Session / Time Tree panels. **Status bar is the global cursor**: `wp · branch · snap · hlc · taint`. |
| Shell / IA | **Zed** | Chrome-minimal, palette-first, no dashboard, instant panel switching. | Exactly five rail entries; no widget grid, no home screen. |
| Session | **Claude Code** / **Cursor** agent transcript | Collapsible card per tool call: tool name, **full input**, truncated expandable output, **duration**, status. Consecutive identical calls merge with a count. | Status/duration come from `trace_span_starts`/`trace_span_ends`, so a replayed session renders identically to a live one. Merge key = `(name, args_sha256)`. |
| Session | **OpenCode / Pi** (TUI) | Dense monospace metadata rows, `└` nesting, one-line-per-step summary at 80 cols. | Row grammar reused in `SpanTree` and collapsed turn summaries. |
| Session | **Claude.ai / ChatGPT** | Streaming into a reserved block; auto-follow that detaches on scroll with a "jump to latest" chip. | Detach keyed by `(contextId, seq)`; deep links stay pinned. |
| Workspace | **VS Code** SCM + Timeline | Changed-file list grouped by commit with +/-; timeline scrubber; click → that commit's diff. | Group header **is** a `tx_log` row; scrub position is an **HLC**; `?at=<snap\|hlc>` is a shareable address. |
| Workspace | **GitHub** diff UI | File sidebar with per-file counts, unified/split, sticky headers, collapse-unchanged, "viewed" ticks. | "Viewed" is local-only. **Per-hunk accept/reject is not copied** — there is no uncommitted tree; the verbs are `history.diff` / `history.rollback_to` / `history.fork`. |
| Workspace | **Obsidian / Typora** + sandboxed HTML renderers | Rendered reading surface with source toggle at identical scroll; scripts off in an isolated frame. | `LogicalLineSpan <-> VisualDOMBlock` keeps the toggle anchored; `sandbox` without `allow-scripts`/`allow-same-origin`, DOMPurify, 2 MiB cap. |
| Time Tree | **GitKraken / `git log --graph` / GitHub network graph** | Lane DAG: colored swimlanes per branch, merge/fork edges, ref badges, linear-run collapsing, topology overview. | **Chosen lineage = branch / `history` DAG only** (not the agent process tree / `parent_session_id`—see [`../session.md`](../session.md) §0). Lane = `branches.branch_id`; edge = `parent_branch_id` / `base_snap_id`; ref badge = `HEAD`/branch/copy-mount. Irreversible `tx_log` rows get a distinct cap (no Git analogue — the one honest addition). |
| Time Tree | **n8n** canvas | Pan/zoom, minimap, box-select, collapse-to-node, grouping. | Interaction chrome only, over the Git lane layout; minimap doubles as the HLC-range navigator. |
| Time Tree | **Langfuse** trace tree | Indented waterfall, duration bars, per-step input/output inspection. | Scoped to the `SpanTree` inspector — a waterfall cannot express forks, so it never becomes the global layout. |
| Approval | **Cline** / **Termdeck** agent-approval card | Exact command shown **in full above the buttons**; description = model intent, command = what runs; card docks above the composer; countdown defaulting to deny; `Approving…`/`Rejecting…` intermediate states. | Card renders the **rewritten concrete args** from the `exec_tickets` row, not model prose. Countdown = 5 min → deny, surfaced from `exec_tickets.expires_at_ms`. |
| Approval | **Three-tier gate** (Claude Code / Cursor) | read = grey & silent; write = blue, ask-each-time, optional always-allow; destructive = **red, ask every time, no always-allow, different dialog shape**. | Maps 1:1 to `session_grants` classes and `is_reversible = 0`. Shape change (typed confirmation, different layout) breaks muscle memory on the destructive tier. |
| Approval | **Cursor** batch review | Same-tier ops merge into one checklist approval; destructive items always listed alone. | Batching mirrors `exec_tickets`; one checklist row per ticket, destructive tickets never grouped. |

**Not copied**: chat-app shells (thread + composer as the product), per-hunk accept/reject, persistent "don't ask again" for destructive ops, any timeline that treats history as mutable.

---

## 1. Stack Decision

**Chosen: pure-web SPA served by the Go Host Gateway on `127.0.0.1`, running in the system browser.** TypeScript + React 18 + Vite. No Node runtime in production.

| Candidate | Verdict | Reason |
|---|---|---|
| **Pure web on loopback** | **Chosen for v1** | All heavy lifting is gateway-side; the browser is sufficient. Zero install tax, one security boundary (`Host`/`Origin` allowlist + per-boot admin token), instant reload, DevTools. |
| **Wails v3** | **Reserved for v2 packaging** | The Go-native counterpart to our backend (v3.0.0 stable on Win/macOS/Linux, Go 1.26+, ~10 MB binary, WebView2/WKWebView/WebKitGTK — same engines as Tauri, no Rust). Same SPA, zero frontend changes (Wails server build); adds multi-window, tray, streams, and `wails3 generate bindings` TS types. **Rule: the SPA must never call bound Go methods — it stays a pure JSON-RPC client** (bound methods are callable from any embedded iframe, which breaks our boundary). |
| **Tauri 2** | Alternative shell | Equivalent engines and footprint, but the backend language is Rust — no reason to pay for it when the backend is Go. |
| **Electron** | **Rejected** | 80–200 MB installer, 150–400 MB idle, and it buys only Chromium consistency — directly contradicts the footprint posture in `README.md` / `ROADMAP.md`. |
| **GPUI** (Zed) | **Watchlist** | GPU-accelerated Rust UI; standalone repo announced 2026-11, still pre-1.0 with breaking changes and no widget ecosystem (no React Flow equivalent, no diff components). Re-evaluate after 1.0 if native rendering performance ever becomes the bottleneck. |

**Benchmark caveat driving UI rules**: on 2026 IPC/JSON benchmarks the dominant cost is **large payloads** (a 50 MiB tool result), not call count. Therefore: never fetch a whole tree, never inline a whole tool result, always paginate + virtualize, and prefer many small range reads over one big one. This is why every surface below is windowed by `(hlc range | seq range | path range)`.

| Concern | Library | Note |
|---|---|---|
| Shell / docking | `dockview` | Panels are the future seam for browser/Docker panels; serializable layouts. |
| Virtualized lists | `@tanstack/react-virtual` | Variable-height, stable scroll anchoring for streaming. |
| Graph / Time Tree | `@xyflow/react` + **dagre** | React Flow render + dagre layered layout in a Web Worker. **ELK.js** only if orthogonal routing is later needed; **Sigma.js** (WebGL) deferred past v1. |
| Tables | `@tanstack/react-table` | Headless columns, composes with virtualization. |
| Workspace tree | `@pierre/trees` | Locked (`../workspace.md` §3). |
| Source view | CodeMirror 6 | Locked; `LogicalLineSpan` decorations. |
| Diffs | `@pierre/diffs` | Locked. |
| Palette / primitives | `cmdk`, `@radix-ui/primitives`, custom Wuselfaktor `RailIcons` | Locked (`ui_design.md` §5). |
| State | `@tanstack/query` + Zustand | Cache keyed by cursor; Zustand for ephemeral view state. No normalized mirror of SQLite. |
| Transport | JSON-RPC 2.0 over `fetch` + SSE notifications | Envelope fixed by `schema_and_contracts.md` §3; client types generated from the MCP `tools/list` manifest. |

---

## 2. Process & Transport Boundary

```text
Browser SPA ──JSON-RPC 2.0 (fetch)──▶ Host Gateway 127.0.0.1:<ephemeral>
            ◀──SSE notifications─────  ├─ Authorizer (admin token: meta_*, approvals)
                                       ├─ SQLite WAL (single writer)
                                       └─ history.* / context.* / fs_*
```

- **Human-plane** RPCs use the per-boot **admin token** (memory-only for the tab; re-fetched on reload). **Agent-plane** RPCs use `principal_token` and are never called by the UI. `Origin` + `Host` must match the loopback allowlist, else `403`.
- **Notifications** (`/rpc/events`): `session.changed`, `wait_state.changed`, `snapshot.committed`, `context.event_appended`, `span.opened`/`span.closed`, `approval.requested`, `stream.delta`. Except `stream.delta`, notifications carry **ids + HLC only, never payloads** — reconnect replays from `maxKnownSeq` / `maxKnownHlc` as pure queries.

---

## 3. Information Architecture

| Route | Surface | DDL binding | RPCs |
|---|---|---|---|
| `/w/:wpId/files` | **Page 1 — Workspace** | `snapshots`, `file_trees`, `tx_log`, `meta_workspace_roots`, `workspace_copy_mounts` | `workspace.list_roots`, `history.query`, `history.diff`, `history.reconstruct`, `history.fork`, `history.rollback_to`, `fs_cat`, `fs_sed_r` |
| `/w/:wpId/files?at=<snap\|hlc>` | Workspace, pinned historically | `snapshots`, `tx_log` | `history.reconstruct`, `history.diff` |
| `/s/:sessionId` | **Page 2 — Session** | `sessions`, `context_streams`, `context_events`, `context_send_reservations`, `trace_span_*` | `session.get/list`, `context.read/grep`, `context.send/append`, `history.diff`, `history.rollback_to`, `history.fork` |
| `/s/:sessionId/turn/:turnId` | Session scoped to a turn | `trace_span_starts`, `context_events` | `history.query`, `context.read` |
| `/tree` | **Page 3 — History** (Global Time Tree; secondary vs Session Trace) | `branches`, `snapshots`, `tx_log`, `workspace_copy_mounts`, `sessions` | `history.query`, `history.diff`, `history.fork`, `history.rollback_to`, `branch.list`, `session.list` |
| `/approvals` | Approval inbox (badge) | `sessions.wait_state='WaitingHuman'`, `exec_tickets`, `session_grants` | `approval.list`, `approval.decide`, `session.grant.get` |
| `/settings` | `meta_*` admin | `meta_workspaces`, `meta_workspace_roots`, `meta_presets`, `meta_endpoints`, `meta_app_connectors` | `meta.*` (admin token) |

**Three surfaces (owner IA)**: (1) **IDE/read** — L file tree · M file · R comment/analysis/diff · **bottom time scrubber**; (2) **Agent** — L sessions · M transcript · R pending approvals / approval workspace · **same bottom scrubber**; (3) **Workflow/Experiment** — L workflow · M view · R config icons/params · **same bottom scrubber**. Opening **edit** may substantially squeeze the read pane — acceptable, situational (`ui_design.md` §0.4).

**Navigation** (VS Code activity-bar shape): rail prioritizes the three surfaces — `Workspace`, `Sessions`, disabled `Workflow`/`Experiment`. **History** (`/tree`) and **Approvals** inbox (`/approvals`) are secondary deep-links (badge still useful); daily time = bottom scrubber, daily approvals = Agent right panel. Session Trace (Langfuse `SpanTree`) is a secondary tab beside Approvals, not the default right stage. `⌘K` indexes files, sessions, branches, tree nodes.

**Status bar = cursor**: `wp · branch · snap · hlc · Private badge` (DDL `tainted_private` in title). Each panel **pins** or **follows** it; the state shows as a lock icon so "what am I looking at" is never ambiguous.

**Agent-facing file ops (habit)**: chrome and tool cards show **Read / Edit / StringReplace** (and kin). Canonical `fs_sed` / `fs_sed_r` are internal Sigma / line-window lowering only — never teach sed as the product verb.

---

## 4. Component Trees & State Ownership

### 4.1 Page 1 — Workspace view

```text
WorkspaceRoute (owns: cursor{wpId,branchId,snapId,hlc}, selectedPath, mode=source|rendered)
├─ MountTreePanel        @pierre/trees (lazy: children fetched per directory, never the whole tree)
│   └─ CopyMountBadge    workspace_copy_mounts (forked copies distinguishable)
├─ ChangedFilesPanel     VS Code SCM shape: paths grouped per tx_log row, +/- counts, local "viewed"
├─ DiffTimelineStrip     owns scrubIndex; binds tx_log(branch_id) ordered by tx_seq
│   └─ SnapshotTick[]    one tick per tx_log row, colored by is_reversible
├─ FileViewPanel         stateless: props {path, snapId, diffAgainst?}
│   ├─ SourceView        CodeMirror 6 read-only, LogicalLineSpan 1..N   (line-window read)
│   ├─ RenderedView      sandboxed iframe / md; VisualDOMBlock ↔ LogicalLineSpan (`data-ll-*`)
│   │                    Source↔Rendered + edit-squeeze re-anchor by logical line (not scroll px)
│   └─ ChangeGutter      added/removed markers from history.diff
├─ DiffPanel             @pierre/diffs; history.diff(path, a, b), hunks lazy per file
└─ HistoryQueryPanel     history.query, virtualized @tanstack/react-table
```

**State ownership**: route owns `{cursor, selectedPath}`. Trees/diffs are derived queries — no local content copy. Mutable local state is limited to expansion sets, scroll offsets, `mode`, and the local-only `viewed` set.

**Layout note**: the commit-group list is VS Code's SCM list (header = writer principal, `hlc`, +/-); the scrubber is VS Code's Timeline (position = HLC); `DiffPanel` is GitHub's unified/split + sticky header + collapse-unchanged; `RenderedView` is Obsidian/Typora's reading surface. GitHub's per-hunk accept is deliberately absent — the only honest verbs are inspect / rewind / fork.

### 4.2 Page 2 — Session view

```text
SessionRoute (owns: cursor{sessionId, contextId, seq, turnId?}, followLive)
├─ SessionHeader            wait_state pill, model_spec, tainted_private, grant summary
├─ MentalFlowList           @tanstack/react-virtual over context_events (seq asc)
│   ├─ UserTurnBlock        role='user'
│   ├─ AssistantTurnBlock   role='assistant' -> blocks
│   │   ├─ StreamingText    live token buffer (§8)
│   │   ├─ ToolCallCard     name · full input · output (truncated, expandable) · DURATION · status
│   │   │                   -> deep link to Workspace @ input_snap_id / output_snap_id
│   │   └─ OpaqueBlockChip  provider_opaque_blocks: "reasoning (hidden)", reveal only if origin tag matches
│   ├─ ToolResultBlock      role='tool'; head N lines + "show all" (never the whole 50 MiB)
│   ├─ SummaryTurnBlock     role='system_summary' (/compact boundary + history.diff note)
│   ├─ CompactionDivider    archive/create fence between context_streams
│   └─ MergedToolCard       consecutive identical (name,args_sha256) calls collapsed with a count
├─ WaitStateSurface         switch(sessions.wait_state) -> §7
├─ RightInspector
│   ├─ SpanTree             trace_span_starts/events waterfall, Langfuse row grammar
│   ├─ ContextProjection    exact projected blocks 1..BoundarySeq of the last send
│   └─ DiffSummary          history.diff(input_snap_id, output_snap_id)
└─ Composer                 append user turn; /compact is observed, never invoked here
```

**State ownership**: `SessionRoute` owns `sessionId` + `followLive`. `MentalFlowList` owns scroll and `pinnedSeq` (scrolling up flips `followLive` off; a "jump to live" chip appears). Blocks are pure, receiving `(event, projectionCtx)`. Fold state is keyed by `seq` and stored locally — a fold is a view over history and survives reload without altering the record.

**Duration is mandatory**: every `ToolCallCard` renders elapsed time from `span.end_time_ns - span.start_time_ns`; while open, it ticks from `start_time_ns`. A 40 s `boxfile.run_probe` with no duration label reads as the model thinking, which is a lie — so the field is not optional even when the span is still open (`running · 12s`).

### 4.3 Page 3 — Global Time Tree

```text
TimeTreeRoute (owns: viewport{zoom,pan}, filter, selection, previewDiff)
├─ TimeTreeCanvas        @xyflow/react; dagre layout in a Web Worker (§6.2)
│   ├─ BranchLaneNode    one per branches.branch_id; children = tx_log nodes
│   ├─ TxNode            tx_log row; badge reversible / irreversible
│   ├─ SnapNode          snapshots row (deduped by root_tree_sha256)
│   ├─ SessionBand       sessions overlay from trace_span_starts turn spans
│   ├─ ForkGateNode      branch fork / workspace_copy_mounts point
│   └─ CollapsedCluster  summary node after collapse (§6.3)
├─ Minimap               n8n idiom, repurposed as HLC-range navigator
├─ TreeInspector         history.query(scope=node) + history.diff preview
├─ ForkDialog            snap_id, target_mount_path, grant preview
└─ RollbackDialog        object_ref, target, crossed irreversible confirmation
```

**State ownership**: route owns camera + filter. Layout is a pure `(graph) -> positions` function in a Web Worker; nodes are fetched lazily by `history.query(time_range)` on viewport entry. **Hard budget: ≤ 2–3k visible nodes.** Beyond that React Flow interaction degrades, so the node budget is enforced by collapsing + lazy loading, not by hoping.

---

## 5. Client-Side State & Versioning Model

### 5.1 Universal cursor

```ts
type Cursor = { wpId: string; branchId?: string;
                snapId?: string;                         // snapshot-pinned read
                hlc?: { wall: number; counter: number };  // time-pinned read
                contextId?: string; seq?: number };       // context-pinned read
```

- **`snapId` is the default pin.** Snapshots are immutable, so `queryKey = ['history', op, snapId, args]` is permanently cacheable — never invalidated, only LRU'd. Historical views cost zero invalidation because history cannot change. **Caveat (TLA+ `spec/ui/CacheCoherence.tla`)**: this rests *entirely* on the backend's `snapshots`/`tx_log` append-only contract (trigger-enforced, `schema_and_contracts.md` §2). No cache-local invariant can distinguish a backend history-rewrite from a client mis-keying — both leave exactly one body under the key. The client therefore treats any observed same-key/different-content as **catastrophic backend corruption** (hard error surface, not a cache repair) and otherwise detects nothing — by design.
- **Live views bind to `branchId` + `head_snap_id`.** The head pointer is the only mutable thing; when it advances, the query's base advances and a new immutable entry is created.
- `hlc` appears for time-based reads (`history.diff(t_a,t_b)`, `history.query(time_range)`) and is displayed everywhere as the tiebreaker, so two surfaces can name the same instant.

### 5.2 Cache map

| Cache | Key | Invalidated by |
|---|---|---|
| Snapshot-pinned reads (reconstruct, diff@snap, file@snap) | `(snapId, args)` | **never** |
| Branch head pointer | `(branchId)` | `snapshot.committed` → refetch head only |
| Session row | `(sessionId)` | `session.changed`, `wait_state.changed` |
| Context events page | `(contextId, seqRange)` | append-only: fetch `seq > maxKnownSeq`; never refetch the prefix |
| Trace spans | `(sessionId\|branchId, timeRange)` | `span.opened`/`span.closed` appends |
| Directory listing | `(snapId, dirPath)` | only that directory on `snapshot.committed` |

```text
on snapshot.committed{branchId, newSnapId, txSeq, hlc}
  -> update head pointer (one small write)
  -> never touch snapId-keyed caches
  -> bump live-tail token for panels following that branch
on context.event_appended{contextId, seq}
  -> append if seq == maxKnown+1, else mark tail dirty (gap -> refetch tail window)
on stream.delta{contextId, turnId, delta}
  -> merge into ephemeral buffer (NOT the query cache)
```

### 5.3 Live sync without flicker

1. **Never unmount on new data.** Follow panels render `{previousData}` while `{nextData}` is in flight (`keepPreviousData`). Swaps are no-ops when `root_tree_sha256` is unchanged.
2. **Per-path reconciliation.** `@pierre/trees` receives `Map<path, {blobRev, exec}>`; a 20k-file tree with one edit re-renders one node. Directories are fetched lazily — the payload lesson from §1.
3. **Coalesce to the HLC.** Notifications buffer ~16 ms and dedupe by `(branchId, hlc)`; a burst collapses to the latest head. Expansion and scroll are keyed by path, so they survive.

External host edits are **not** streamed in v1 (isolated during runs, reconciled on restart per `../workspace.md`). The UI shows a non-blocking `drift detected — reconciled at hlc X` banner, never a live re-layout.

---

## 6. Global Time Tree — Interaction Design

### 6.1 Node vocabulary

```text
BranchLane   = branches row            (parent_branch_id -> edge)
TxNode       = tx_log row              (base_snap_id -> new_snap_id edge)
SnapNode     = snapshots row           (dedupe by root_tree_sha256)
ForkEdge     = workspace_copy_mounts   (source_snap_id -> copy branch, dashed)
SessionBand  = sessions row            (turn spans from trace_span_starts)
ApprovalMark = trace_span_events 'state.waiting_human' (marker on the owning lane)
```

A `TxNode` carries `tx_seq`, `hlc`, writer principal, changed-path count, `is_reversible`, `invocation_id`s. Irreversible rows render with a **hard-fill left cap** — visually non-rewindable, making the honest-irreversibility contract from `../execution_history.md` legible.

### 6.2 Layout

**Lineage (Time Tree only): Git lane DAG (GitKraken / `git log --graph`), laid out by dagre, rendered by React Flow.** This is workspace/branch/`history` history—not agent process lineage (`sessions.parent_session_id`).

Rejected: free-form **n8n canvas** (no canonical x — history would read differently for two users and has no stable deep-link coordinate); **Langfuse waterfall** (nesting without forks or merges); unconstrained Sugiyama (minimizes crossings by lying about x, the one property we cannot trade).

- **X = real time** from `hlc_wall_ms` (`hlc_counter` sub-order). Not `tx_seq` — gaps from other workspaces would compress unrelated lanes and misrepresent concurrency.
- **Y = lanes**, one per `branch_id`, ordered by the x of `fork_snap_id` so a fork always sits below its parent. Ref badges (`HEAD`, branch id, copy-mount id) are Git's ref chips.
- **dagre** runs constrained: topological layering only, crossing minimization on y, with x fixed by time. **ELK.js** is the escape hatch if orthogonal edge routing becomes necessary; **Sigma.js** WebGL only if the node budget below proves too tight in real use (deferred past v1).
- **Windowed fetch**: only the visible HLC range ±20% is queried. Pan triggers a debounced 120 ms refetch; during fetch the canvas shows a hatched ghost region, never a jump.
- **Node budget (hard)**: collapse and lazy-load until visible nodes ≤ 2–3k. At zoom < 0.35 individual `TxNode`s become a **tx-density ribbon** per lane per minute bucket — the same idea as `git log --graph` collapsing a linear run to one glyph. Hover expands in place.

### 6.3 Collapsing

| Axis | Control | Effect |
|---|---|---|
| **Lane** | lane header chevron | Hides non-head nodes; keeps fork anchors and head |
| **Time** | box-select → "Collapse range" | Replaces the range with a cluster node (`N tx, M paths, ±taint`); expands in place without re-laying out the world |
| **Session** | legend chip | Toggles session bands and their nodes; lane skeleton stays |

Defaults on load: collapse ranges > 6 h with no session activity, and lanes with `version_seq` growth but no session in 24 h. Collapse state is view-only — nothing is written back.

### 6.4 Selection, diff preview, fork, rollback

**Selection**: `A` anchor + `B` compare, each a `SnapNode` or `TxNode`.

- One node → inspector shows `history.query` detail.
- `Shift`-click a second → canvas highlights the shared ancestor path; inspector shows `history.diff(object, snap_a, snap_b)` (changed paths only, `O(changed paths)`).
- Diff preview is a virtualized path list; rows expand into `@pierre/diffs` hunks loaded per row. A scrubber drags the right edge of the window with 120 ms debounce, so you can watch a file evolve across a fork.
- Renderable files preview **rendered at A and B side by side** in script-stripped sandboxed frames — "the diagram broke" becomes a diff of pictures.

**Fork** (`history.fork`):

1. `F` / context menu on a node → `ForkDialog`.
2. Prefilled `snap_id` (read-only), suggested `target_mount_path` = `<parent_mount>/@fork-<short-snap>` (collision-checked against `meta_workspace_roots` + `workspace_copy_mounts`), and a **grant preview** showing attenuated authority for the child branch. Text states plainly: writes Run-Plane `workspace_copy_mounts` only, Admin mount unchanged.
3. Confirm → new lane animates in below the source node with a dashed fork edge; the Workspace view gains a copy-mount badge; the new lane is auto-selected.

**Rollback** (`history.rollback_to`):

1. Allowed only on the current branch head lane; another branch's node is disabled with tooltip "fork instead".
2. Dialog shows `object_ref`, target `(tx_seq | hlc)`, and the **crossed irreversible markers**, pre-computed by `history.query(scope=branch, time_range=(target_hlc, head_hlc], filter=is_reversible:0)` so the consequence is visible *before* confirming. Non-empty → typed confirmation (type the short snap id) and a **red, different dialog shape** per the three-tier gate.
3. Rollback renders as a **forward compensating commit**: the head pointer animates *forward* to `new_snap_id` with a "rewound from X" ghost line. The tip never draws backward — that would misrepresent append-only history.
4. Scope radio when invoked on a session lane: `workspace only`, `conversation only` (prefix-fork + archive + `system_summary` `history.diff` note), `both`. Default `both`.

---

## 7. `WaitingHuman` Approval & Authority Gate

### 7.1 Card anatomy (Cline / Termdeck)

Docked **above the composer** during `WaitingHuman`, inline in the transcript at the exact request point:

```text
┌ intent (model prose, one line) ─────────────────────────────┐
│ $ fs_rm_r project_name/fs_1/dist        [write tier · blue] │
│ paths: dist/** (2,431 files) · wp_scopes: repo/dist         │
│ expires in 04:37                          [Deny] [Allow]    │
└─────────────────────────────────────────────────────────────┘
```

- **The command is shown in full above the buttons.** Description is the model's intent; the command line is what actually runs. Never compress the command behind "show details".
- Intermediate `Approving…` / `Rejecting…` states are rendered in-place; the card cannot be double-submitted and does not vanish until the RPC returns.
- Content is built from the `exec_tickets` row + pending `session_grants` delta: `op`, `args_sha256` **and** human-readable rewritten args, `wp_scopes`, `data_tier`, taint state.
- **Countdown**, 5 minutes by default, from `exec_tickets.expires_at_ms`, expiring to **deny** (never to allow). The countdown is visible, not a silent timeout.

### 7.2 Three-tier gate (maps onto `session_grants` classes)

| Tier | Reversible reads | Write / compensable | Destructive / irreversible |
|---|---|---|---|
| Color | grey | blue | **red** |
| Prompting | silent, no card | ask each time; optional *always allow for this turn* | **ask every time, no always-allow** |
| Shape | n/a | standard card | **different dialog shape** + typed confirmation |
| Backing | Class 0 `fs_*` reads | Class 1 `fs_*` writes, Class 2 `boxfile.*` (always asks — `exempt_exec` runs repo code, so never "always allow") | Class 3: `git push`, purge, mutating apps, `net_domains` widening → `is_reversible = 0` |

Class 2 is the awkward middle: it is compensable at snapshot boundaries but executes arbitrary repo code. Rule: **write tier for color, destructive tier for repeatability** — it always asks, and a tainted Windows `Boxfile` run upgrades fully to the destructive shape (§7.3).

The shape change is deliberate: a destructive approval must not be reachable by muscle memory from a write approval. "Don't ask again" exists only in the write tier and only for the current turn — widening is a settings action minting a new `grant_id` (grants are append-only).

**Batch review (Cursor)**: same-tier pending tickets in a session merge into one **checklist** card (one row per `exec_ticket`, with per-row include/exclude). Destructive tickets are always listed **alone**, never in a batch — there is **no** "approve all" path that can include an `is_reversible = 0` op, typed confirmation or not: `Approve all visible` operates only on the non-destructive same-tier selection and is **disabled** while any destructive ticket is in view (TLA+ `spec/ui/ApprovalGate.tla`; resolves the former self-contradictory clause). `Approve all visible` on a `tainted_private = 1` session still requires typed confirmation.

**Keyboard**: `J/K` between cards, `Enter` allow, `Shift+Enter` allow-for-turn, `X` deny, `D` expand raw args — but a destructive card ignores `Enter` and requires the typed token, by design.

### 7.3 Typed egress prompts

Egress widening (raw `net_domains`, `public_only` endpoint, mutating `allowed_apps`) or a Windows-tainted `Boxfile` run upgrades to the destructive shape:

- Header states the invariant verbatim (`Tainted session may not egress to public_only endpoint`).
- Payload class shown explicitly: endpoint `data_tier`, host list, connector `access_mode`.
- Confirmation requires typing the **endpoint/app name**, so a habitual keypress cannot clear a taint boundary.
- Recorded as `trace_span_events.name='state.waiting_human'`; after the decision the card collapses to a **one-line audit row** in the flow — approvals are part of the narrative, never a disappearing toast.

**Stopped** recovery uses the same card family: `Stopped -> Ready` is an explicit human action showing `wait_reason_json` and, for a scoped branch halt, the linked `conflict.scoped_halt` span. No auto-resume.

---

## 8. Streaming Model

### 8.1 Tokens

- `stream.delta {contextId, turnId, callId, blockIndex, delta}` lands in a **Zustand ephemeral buffer**, never in the query cache.
- `AssistantTurnBlock` renders `[...committedBlocks, <LiveBlock/>]`. **The buffer is never "atomically swapped" — that is impossible**: `context.event_appended` carries ids only (ids+HLC rule, §2), so the swap necessarily spans a refetch round trip while deltas keep arriving (TLA+ `spec/ui/StreamBuffer.tla`). The protocol is three separate obligations:
  1. **Hold** — on `context.event_appended`, the buffer is *retained* (not cleared); the turn shows `committing…`. Discarding early (`eagerClear`) is dishonest *in principle*: it deletes the evidence needed to detect its own lost tokens.
  2. **Compare** — the refetched committed event is reconciled against the held buffer by `(turn_id, block_index)`: render the committed event; deltas arriving during the round trip go to a hold-over buffer and are merged in order.
  3. **Flag** — a delta for an already-committed turn, or a `(block_index)` the committed event does not cover, surfaces as an explicit **gap marker** + targeted tail refetch. Never silently dropped, never silently rendered twice.
- The live block is last and height-reserved, so the hold→compare handoff causes no layout shift.
- `MentalFlowList` auto-scrolls only while `pinnedSeq === max(seq)`; token growth uses `overflow-anchor` + a `ResizeObserver` bottom pin, never `scrollToIndex` per token. Scrolling up flips `followLive` off and shows `N new tokens ⌄`.
- Opaque blocks are not streamed into the narrative; they render as a chip with a live token count and expand only when `opaque_origin_tag` matches the current endpoint (`../session.md` §3).

### 8.2 Tool calls

- A card appears when the call block is complete, not on partial JSON; partial arguments render as a monospace tail with a spinner.
- Lifecycle derives from spans, not timers: `issued → running (span open) → done | error (status_code)`. **Duration always shown** (§4.2).
- Consecutive identical calls (`name`, `args_sha256`) merge into one card with a count and an expandable list — the Claude Code / Cursor merge rule.
- **`WaitingTool`** (`boxfile.run_probe` detached) becomes a persistent strip with elapsed time, a detach affordance, and a `stale_verification` chip when the span says the branch head moved. It never blocks the panel.
- Output is fetched paginated (`fs_sed_r` line windows); a large result shows head N lines + "show all", which pages rather than pulling 50 MiB in one response.
- On completion the card gains `open diff` / `open file @ output_snap_id`, deep-linking into the Workspace view pinned to exactly that snapshot.

### 8.3 `/compact`

`/compact` is never blocking. A `CompactionDivider` appears optimistically and ticks `append → send → read → memory-file → commit` as spans open and close. Failure turns the divider into an inline retriable row naming the phase reached — no modal, no lost turn. The new `context_id` arrives via `session.changed`; scroll position is preserved by mapping the old `seq` to the divider anchor. No "compact now?" prompts; at most an advisory chip (`context 78% of window`).

---

## 9. Out of Scope for Frontend v1

- **`workflow` / `experiment` UIs** — disabled nav entry, placeholder panel only.
- **Browser panel** and **Dockerized environment panels** — `dockview` reserves a `panelKind: 'external'` seam (host-provided iframe URL or log stream); v1 ships neither.
- **Direct DB access, SQL console, blob browsing** — forbidden by the Anti-CAS-Oracle rule; **multi-user / remote access** and any auth beyond the per-boot admin token — loopback only.
- **Live inotify host-edit watching** — restart-diff banner only.
- **`history.replay` orchestration** — `state_scrub` appears only as a read-only scrub mode on the Time Tree; no `reexec` UI.
- **History-adjusting mode / `derived_views`** — no UI.
- **Per-hunk accept/reject** — no staging area exists; verbs are diff / rollback / fork.
- **Rendered arbitrary HTML with scripts** — sandboxed and script-stripped, always.
- **Editing** — reader-first; human edit → `fs_sed` lowering is Phase 3 polish behind a flag.
- **Theming beyond the anti-Nord Light / Motorways Dark pair (`ui_design.md` §4)**, i18n, mobile layouts, accessibility beyond Radix defaults, OS notifications.
- **Visual Preset / Skill authoring** — settings are minimal forms over `meta_*`.
- **Sigma.js WebGL rendering, ELK.js routing** — deferred until the node budget or edge density demonstrably requires them.

---

## 10. Build Order

| Phase | Deliverable | Validates |
|---|---|---|
| **F0 — Skeleton + RPC** | Vite SPA, `dockview` shell, VS Code-shaped rail + status-bar cursor, admin-token handshake, typed JSON-RPC client, SSE pipe, client types from the `tools/list` manifest. | The Gateway contract is sufficient for a UI. |
| **F1 — Workspace read** | `MountTreePanel` (lazy directories) + `FileViewPanel` (source) + status bar, all reads at `snap_id`. | Snapshot-pinned caching; two-tree mounts; line-span math; payload paging. |
| **F2 — Timeline + diff** | `ChangedFilesPanel` + `DiffTimelineStrip` over `tx_log`, `DiffPanel` via `history.diff`, live-tail follow. | Flicker-free live sync; `history.diff` cost; the "views are `execution_history`" thesis. |
| **F3 — Session first-person** | `MentalFlowList`, `ToolCallCard` **with duration**, merged-call cards, `SpanTree`, all four `wait_state`s. | Whether `context_events` + `trace_span_*` alone tell a complete first-person story. |
| **F4 — Streaming + `/compact`** | `stream.delta` buffer, span lifecycle, `WaitingTool` strip, `CompactionDivider` phases. | No flicker, no scroll-yank, compact observability. |
| **F5 — Approvals** | Three-tier cards, docking above composer, countdown-to-deny, batch checklist, destructive shape change, typed egress. | The gate is livable without being bypassable. |
| **F6 — Rendered views** | Source ↔ Rendered toggle, sandboxed frames, rendered side-by-side diff. | `LogicalLineSpan <-> VisualDOMBlock` and preview safety. |
| **F7 — Time Tree static** | Windowed fetch, dagre in worker, lanes, density ribbon, minimap-as-range-navigator, inspector. | Layout performance and legibility under the 2–3k node budget. |
| **F8 — Time Tree actions** | Collapsing (3 axes), A/B scrubber, `history.fork` dialog, `history.rollback_to` with crossed-irreversible typed confirm and scope radio. | The hardest interaction: a reversible state machine made legible. |
| **F9 — Polish / seams** | `cmdk` indexing, layout persistence, drift banner, external-panel slot, keyboard contracts, Wails v3 packaging spike (SPA unchanged, pure JSON-RPC client). | Extension seams without committing to them. |

**Kill criteria** (stop and revisit if any fails):
- F2: a 1k-commit branch pans/scrubs at 60 fps with `keepPreviousData`.
- F3: a 200-turn session mounts in < 300 ms without full event hydration.
- F7/F8: 2k nodes lay out in < 150 ms in the worker and stay legible at 0.35 zoom.
- F5: a write-tier decision is reachable in ≤ 2 keystrokes; a destructive one is **not**.
