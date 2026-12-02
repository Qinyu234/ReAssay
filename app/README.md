# ReAssay Workbench — frontend prototype

A Vite + React 18 + TypeScript SPA for the ReAssay Host Gateway, built against a
mock JSON-RPC layer so the whole UI is clickable before the Go backend exists.

The app is a **pure read/projection client** (`docs/frontend.md` Hard Boundary):
no SQLite handle, no blob access, no history computation. Every rendered fact is a
projection of an `eh.*` result keyed by `(snap_id, hlc)`.

## Run

```bash
cd app
npm install
npm run dev        # http://localhost:5173
```

```bash
npm run build      # tsc -b && vite build  (must pass with zero errors)
npm run typecheck  # tsc -b
npm run format     # prettier --write .
```

Node 20+ / npm 10+ (developed on Node 24, npm 12, Windows).

The dev server boots with the mock gateway attached; the status bar shows
`mock` in its rightmost segment so the mock can never be mistaken for a live
gateway.

## Where to look first

| Surface          | URL                                                              | What it proves                                                                                |
| ---------------- | ---------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| Workspace        | `/w/files`                                                       | snapshot-pinned reads, lazy tree, CodeMirror, SCM groups, timeline scrub, unified/split diffs |
| Workspace pinned | `/w/files?at=snap_0018&path=harbor/fs_1/internal/wal/segment.go` | `?at=` is a shareable address                                                                 |
| Session flow     | `/s/s_01`                                                        | transcript, tool cards with durations, merged calls, span waterfall, `/compact` divider       |
| Approval gate    | `/s/s_04` · `/approvals`                                         | three tiers, countdown→deny, batch checklist, destructive modal                               |
| Time Tree        | `/tree`                                                          | lanes, circle/square glyphs, fork edges, density ribbon, minimap, A/B diff                    |
| Out of scope     | `/workflow` · `/experiment`                                      | disabled rail entries resolving to honest placeholders                                        |

Press `⌘K` / `Ctrl+K` for the command palette. On the Time Tree: `F` fork,
`R` rollback, `Shift+click` to set B, `Esc` to clear.

## What each file implements

Source is organised by the spec section it satisfies. One concept per file, under
the 400/600-line budget from `docs/engineering/style.md` §2.

### Shell and chrome — `docs/frontend.md` §0, §3 (F0)

| File                             | Spec                                                                               |
| -------------------------------- | ---------------------------------------------------------------------------------- |
| `src/main.tsx`                   | boot order: `installTheme()` before React, then dark→content fade (§5.1)           |
| `src/App.tsx`                    | activity rail, palette, notification bridge, corruption boundary, route cross-fade |
| `src/shell/ActivityBar.tsx`      | five rail entries + disabled Workflow/Experiment (§3)                              |
| `src/shell/StatusBar.tsx`        | the global cursor: `wp · branch · snap · hlc · taint`, pin/follow lock (§3, §4)    |
| `src/shell/CommandPalette.tsx`   | `⌘K` indexing files/sessions/branches/nodes (§3)                                   |
| `src/shell/PanelDock.tsx`        | dockview host, VS Code-shaped default layout, layout persistence                   |
| `src/shell/CrossFade.tsx`        | never-unmount-to-blank swaps (§5.2)                                                |
| `src/shell/CorruptionScreen.tsx` | hard error surface for a snapshot-cache violation (§5.1)                           |

### Theme — `docs/ui_design.md` §2, §3, §5

| File                        | Spec                                                                                                       |
| --------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `src/theme/tokens.ts`       | **the** token set: colours, type scale, spacing, radius, elevation, motion, density, boot/theme cross-fade |
| `src/theme/css.ts`          | token references for inline styles (so inline CSS re-themes too)                                           |
| `src/styles/app.css`        | app chrome, rows, dockview, cmdk, motion, anti-flash layers                                                |
| `src/styles/components.css` | session, approval, tree, dialog, corruption surfaces                                                       |

No literal colour, duration or z-index exists outside `tokens.ts`.

### Gateway / mock layer — `docs/api_contract.md`

| File                            | Spec                                                                   |
| ------------------------------- | ---------------------------------------------------------------------- |
| `src/gateway/types.ts`          | wire types, DDL column names, notification union, `data.err` codes     |
| `src/gateway/client.ts`         | `GatewayClient` — pinned method ids and `{items,next_cursor,has_more}` |
| `src/gateway/MockGateway.ts`    | in-memory RPC surface; validates at the boundary only                  |
| `src/gateway/mockHistory.ts`    | `eh.query` / `eh.diff` / `eh.fork` / `eh.rollback_to` projections      |
| `src/gateway/mockReads.ts`      | directory listing, line windows, hunk assembly                         |
| `src/gateway/mockApprovals.ts`  | the approval gate (expiry→deny, typed confirmation, tier 3 rules)      |
| `src/gateway/mockSimulation.ts` | timer-driven live notifications (ids + HLC only)                       |
| `src/gateway/pagination.ts`     | opaque keyset cursors, ≤200 cap enforced                               |
| `src/gateway/errors.ts`         | `{code:-32000, data:{err}}` envelope + human copy                      |
| `src/gateway/fixtures/`         | the seeded world (see below)                                           |

### Workspace — `docs/frontend.md` §4.1 (F1, F2, F6)

| File                                         | Spec                                                                  |
| -------------------------------------------- | --------------------------------------------------------------------- |
| `src/routes/workspace/WorkspaceRoute.tsx`    | owns `{cursor, selectedPath, mode, scrub}`; `?at=` and `?path=`       |
| `src/routes/workspace/MountTreePanel.tsx`    | `@pierre/trees`, one directory level per expansion, copy-mount badges |
| `src/routes/workspace/ChangedFilesPanel.tsx` | VS Code SCM: group header = `tx_log` row, +/- counts, local `viewed`  |
| `src/routes/workspace/DiffTimelineStrip.tsx` | HLC scrubber, circle/square ticks, keyboard scrubbing                 |
| `src/routes/workspace/FileViewPanel.tsx`     | stateless reader; cross-fade + hatched wash, never blank              |
| `src/routes/workspace/SourceView.tsx`        | CodeMirror 6 read-only, themed before instantiation                   |
| `src/routes/workspace/RenderedView.tsx`      | sandboxed double-buffered iframe, local markdown renderer             |
| `src/routes/workspace/DiffPanel.tsx`         | GitHub grammar in our tokens, unified/split, sticky file headers      |

### Session — `docs/frontend.md` §4.2, §8 (F3, F4)

| File                                      | Spec                                                               |
| ----------------------------------------- | ------------------------------------------------------------------ |
| `src/routes/session/SessionRoute.tsx`     | owns `sessionId`/`followLive`; wires the reconcile phase           |
| `src/routes/session/MentalFlowList.tsx`   | virtualized transcript, foldable turns, `committing…`, gap markers |
| `src/routes/session/ToolCallCard.tsx`     | name · full input · output · **duration always** · merged `×N`     |
| `src/routes/session/SpanTree.tsx`         | Langfuse-style indented waterfall with milestone events            |
| `src/routes/session/SessionInspector.tsx` | session list, context projection `1..BoundarySeq`, diff summary    |
| `src/routes/session/format.ts`            | duration/HLC/args formatting                                       |
| `src/state/stream.ts`                     | **hold / compare / flag** stream protocol (§8.1)                   |

### Approvals — `docs/frontend.md` §7 (F5)

| File                                      | Spec                                                                 |
| ----------------------------------------- | -------------------------------------------------------------------- |
| `src/routes/session/ApprovalCards.tsx`    | inline card, countdown hairline, destructive modal                   |
| `src/routes/session/approvalRules.ts`     | tier/batch predicates — no batch path can include an irreversible op |
| `src/routes/session/WaitStateSurface.tsx` | all four `wait_state` surfaces                                       |
| `src/routes/approvals/ApprovalsRoute.tsx` | inbox; `Approve all visible` disabled while destructive is in view   |

### Time Tree — `docs/frontend.md` §6 (F7, F8)

| File                                  | Spec                                                               |
| ------------------------------------- | ------------------------------------------------------------------ |
| `src/routes/tree/TimeTreeRoute.tsx`   | route, selection, keyboard, windowed fetch                         |
| `src/routes/tree/layout.ts`           | dagre layout, lane order, time-adaptive X scale, density buckets   |
| `src/routes/tree/treeFlowElements.ts` | pure graph → React Flow element mapping                            |
| `src/routes/tree/TreeNodes.tsx`       | glyphs: circle / hard square / fork diamond / lane band            |
| `src/routes/tree/TreeInspector.tsx`   | node detail + A/B changed-path preview                             |
| `src/routes/tree/TreeChrome.tsx`      | toolbar + canvas chrome                                            |
| `src/routes/tree/TreeDialogs.tsx`     | fork dialog, rollback with crossed-irreversible typed confirmation |

### State — `docs/frontend.md` §5

| File                     | Spec                                                               |
| ------------------------ | ------------------------------------------------------------------ |
| `src/state/gateway.tsx`  | query conventions; `snapKey`; notification → narrowest cache write |
| `src/state/stores.ts`    | cursor store + local view state                                    |
| `src/state/coherence.ts` | same-key/different-body detection; hard error, never repair        |
| `src/state/clock.ts`     | injected clock; countdown and elapsed hooks                        |
| `src/state/queries.ts`   | derived data hooks over the gateway port                           |

## Mock fixtures

`src/gateway/fixtures/` seeds one workspace with the semantics the DDL requires,
not a static JSON blob:

- **2 mounts** (`harbor/fs_1` live, nested `third_party/probe-kit`) plus one
  **copy mount** (`@fork-3f9c`) created by a fork.
- **3 branches / 38 `tx_log` rows**: 26 on `main` (including two
  `is_reversible = 0` rows with `descriptor_json`), 8 on `probe`, 5 on the fork.
- Snapshots are **derived by replaying `tx_log.forward_ops_json`**, so diffs,
  `fs_cat@snap` and directory listings agree by construction.
- **5 sessions** covering all four `wait_state` values, a `/compact` boundary, a
  merged run of identical `fs_cat` calls, an open `boxfile.run_probe` span, and
  4 pending `exec_tickets` (2 same-tier writes, 1 destructive delete, 1 typed
  egress).
- Every row carries the real column names from
  `docs/schema_and_contracts.md` §1.
- Reads are **keyset/windowed**: `fs_sed_r` caps at 2000 lines, list RPCs at 200
  items, history at an HLC window.

The live simulation emits `stream.delta`, `context.event_appended`,
`span.closed`, `wait_state.changed` and `snapshot.committed` on timers, so
streaming and live-tail follow are visible without touching the backend.

## Spec deviations and additions

Documented because the contract is the source of truth and these are gaps in it,
not liberties.

1. **`trace.query`, `tree.list`, `snapshot.get`, `branch.head`, `fs.grep` are
   EXTENSIONs.** `api_contract.md` §1 has no span or directory-listing method,
   but §1.2 references `TreeEntries` and F3/F7 need spans and lazy expansion.
   They are marked `EXTENSION` in `types.ts`/`client.ts` and stay inside the
   pinned envelope and pagination shape.
2. **`Ticket.egress` and `Ticket.affected` are EXTENSION fields** on the pinned
   `Ticket`. §7.3 requires a payload class, host list and typed token for egress
   widening, and §7.1's card subtitle needs affected file counts; neither is on
   the pinned type.
3. **`TxLogRow.summary` and `descriptor_json` are EXTENSION fields.** The pinned
   projection has `changed_path_count` but no human summary, and the destructive
   row's `descriptor_json` is needed to render "what cannot be undone" before a
   rewind. Both are additive; nothing pinned was renamed or removed.
4. **`eh.diff` hunks are computed client-side in the mock.** The contract makes
   hunks lazy (omitted above 50 changed paths), so the mock omits them the same
   way; the renderer is local rather than `@pierre/diffs` because the pinned
   hunk shape (`lines: string[]` with leading markers) is what the unified/split
   renderer consumes directly, and the library's own React components expect a
   different input object. `@pierre/trees` **is** used for the mount tree.
5. **The Time Tree X scale is domain-adaptive** (`CANVAS_WIDTH_PX / span`), not
   a fixed px/ms. §6.2 fixes X to real time but the fixture history spans ~40
   minutes; a constant scale made the default view unreadable at zoom 0.08.
   Ordering and ratios are still exactly real time.
6. **Session fixtures use optimistic `system_summary` HLCs.** `hlc` is an
   EXTENSION on `ContextEvent`; the pinned event carries `seq`, not a clock, so
   the mock supplies one for cross-surface time alignment.
7. **`wait_state` is mutable in the mock.** `sessions.wait_state` changes when the
   last pending ticket for a session is decided, and the mock emits
   `wait_state.changed`. The real gateway owns this transition.

## Corrected spec behaviours implemented

These were pinned after the first pass and are enforced structurally, not by
convention:

1. **§8.1 hold / compare / flag.** There is no atomic buffer swap.
   `context.event_appended` **retains** the buffer and shows `committing…`; the
   refetched event is reconciled by `(turn_id, block_index)`; deltas during the
   round trip go to a hold-over buffer merged in order; a late delta or an
   uncovered block index produces a visible **gap marker** plus a targeted tail
   refetch. Implemented in `src/state/stream.ts` as pure reducers, so the
   protocol is testable without a browser.
2. **§7.2 destructive tickets have no batch path.** `partitionTickets()` and
   `canApproveAllVisible()` are the only place the rule lives:
   `Approve all visible` operates on non-destructive same-tier selection and is
   **disabled while any destructive ticket is in view**. Tainted-session batches
   still require the typed token. Tier-3 approvals only exist through the modal.
3. **§5.1 catastrophic-corruption surface.** Every snapshot-pinned read goes
   through `observeSnapshotRead()`; a second, different body under one key raises
   `CorruptionScreen`, which blocks the app and offers only a reload. The pair
   (first digest, observed digest) is shown — it is never silently overwritten.

## Known gaps (not claimed)

- No tests are checked in yet; the pure modules (`stream.ts`, `approvalRules.ts`,
  `layout.ts`, `mockHistory.ts`) were written to be directly testable.
- The layout inside dockview is persisted per route in `localStorage`; there is no
  "reset layout" control yet (clear site data).
- `@pierre/diffs` is installed but unused; the unified/split renderer is local for
  the reason in deviation 4.
- The bundle is a single ~1.8 MB chunk; route-level code splitting is not wired.
