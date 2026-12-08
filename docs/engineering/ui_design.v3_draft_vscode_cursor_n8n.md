# UI Design v3 Draft: VSCode + Cursor + n8n Inspiration

**Version label:** `v3 draft` (not canonical; not pinned).
**Status:** draft inspiration; no pure-copy UI; no silent conflict resolution.
**Goal:** capture a `VScode + Cursor + n8n` copying approach as inspiration while preserving ReAssay's pinned information architecture, pinned contracts, shared scrubber, no-pure-copy rule, rounded UI if feasible, no-games rule, and frozen `6 + 3`.

This file is concise English. It does not copy VSCode/Cursor/n8n pixels, DOM, CSS, strings, icons, branding, command names, schema, or code verbatim. It does not edit `docs/engineering/ui_design_canonical.md`, `docs/engineering/ui_design.v1_pinned.md`, `docs/engineering/ui_design.v2_current.md`, `docs/engineering/ui_design.md`, `docs/engineering/frontend.md`, `docs/engineering/style.md`, `docs/traceability.md`, `docs/FROZEN.lock`, or frozen `6 + 3`. On conflict, preserve explicit versions; frozen core wins; pinned contracts are not silently changed.

## 1. Precedence

1. Frozen core `6 + 3` (`docs/FROZEN.lock`; includes `docs/traceability.md`) always wins; never edit.
2. Pinned interface contracts are not silently changed: `app/src/gateway/{types,client,errors,pagination,sseSubscribe}.ts`, `docs/engineering/api_contract.md`, `docs/engineering/schema_and_contracts.md`.
3. `docs/engineering/ui_design.v2_current.md` remains user-directed current; `docs/engineering/ui_design.v1_pinned.md` remains pinned baseline; `docs/engineering/ui_design_canonical.md` remains canonical non-core; this `v3 draft` is additive only.
4. Pinned information architecture is preserved; pixel styling is not copied. Fresh styling in app is not replaced by verbatim copying. `Rounded corners.` if feasible; concise readable surfaces. `No games.`
5. No `docs/traceability.md` changes; UI lives in `app/` + `docs/engineering/`, not `docs/traceability.md`. No repo CJK; no `README_zh.md`; no commit/push for this draft.

## 2. Pinned information architecture

Exactly three pinned primary surfaces; no fourth pinned panel.

| # | Surface | Route | Role in this draft |
|---|---|---|---|
| 1 | `IDE/Read` | `/w/files` | file tree; source/rendered; diffs; selection; read; in-place edit affordances; shared bottom scrubber |
| 2 | `Agent/Session` | `/s/:id` | first-person transcript; tools; approvals; changeset review; clarifying questions; queued/steering; shared bottom scrubber |
| 3 | `Workflow/Experiment` | `/workflow`, `/experiment` | `workflow`, `experiment`; runs; evaluation; n8n-style run inspection inside surface; shared bottom scrubber |

Secondary deep-links, not fourth primary surfaces: `/tree`, `/approvals`. Shared bottom time scrubber on every surface. `/tree` remains global time tree. `/approvals` remains approvals inbox.

Routes that must not change: `/w/files`, `/s/:id`, `/workflow`, `/experiment`, `/tree`, `/approvals`. Existing app redirects are not silently removed; no route renaming in this draft. `/tree` and `/approvals` do not become extra pinned primary surfaces.

## 3. Shared scrubber

- Shared bottom time scrubber on every surface. One shared `cursor`, not three independent clocks.
- Shared component + shared store sync; no scrubber props are introduced. `TimeScrubber()` style no-prop component remains; sync via shared cursor store (`wp · branch · snap · hlc · taint`; `pinned`; `follow`; `pin`; `advanceHead` no-op while pinned) is not silently changed.
- Scrubbing is view-only. It does not mutate history, mounts, workflow version, pinned test data, approvals, retries, cancellation, external side effects, or frozen docs. It reconstructs read-only view state.
- Live tail vs pinned past are visually distinct. Past mode disables editing/retry/cancel/insertion unless explicitly forking from here.
- One durable event stream across all three surfaces; event order uses durable `seq`/event id, not wall-clock `ts` alone; `runIndex`, `itemIndex`, `executionIndex`, `outputIndex`, `runId`, `executionId`, `nodeId`, `workflowVersionId`, `versionCursor`, `source`, `pairedItem` remain separate concepts.
- `history.query`/`history.diff`/`history.reconstruct`/`history.fork`/`history.rollback_to`/`history.replay` semantics are not invented here; no fake undo; `history.rollback_to` is forward-compensating; `history.replay` `state_scrub` + safe `reexec` rules are unchanged; no external effects on scrub/replay.

## 4. Inspiration, not pure-copy

### VSCode base

Borrow: workbench structure only where pinned shell allows; command registry; keybinding rules with `when`; `@`/command palette overlay; fuzzy quick open; diff editor; hunk/file/changeset review; SCM provider-style change groups separate from git; layered theming; accessibility; reduced motion; high contrast; settings scopes.

Do not copy: VSCode layout relocation, extra panels, extra surfaces, exact command ids, exact keybindings, exact colors/icons, Monaco, git staging semantics, or `workbench.*` names. Do not add a second diff, second agent pane, second scrubber, or second undo system. Pinned three surfaces remain fixed; transient UI is overlay, not surface.

### Cursor layer

Borrow: selection-scoped inline edit; `@` context; plan-then-build artifact; read-only Ask; scoped manual mode; one agent concept; todo; clarifying questions; queued vs steer; changeset; per-hunk/file accept-reject; pending review; checkpoint ideas only as scrubber marks; approvals separate from diff accept; sandbox + allowlist + deny-wins + protected paths; safe default; no silent auto-memory; rules distinct from scratch; memory distinct from rules; stable names.

Do not copy: Cursor churn; multiple modes sprawl; movable/dockable regions; extra surfaces; auto-apply as forced default; unbounded tool calls; run-everything default; hidden context; hidden side effects; separate checkpoint timeline + review undo + scrubber; n8n/Cursor scratch as fourth surface; silent rewinding of external effects; pure-copy styles.

### n8n graph / execution inspection

Borrow: serializable graph as source of truth; stable ids; node palette as overlay inside existing surface; node `Input | Parameters | Output` inner tabs; `schema`/`table`/`json`; `item` lineage; `pairedItem`; `source`; `executionIndex` vs per-node `runIndex` vs `itemIndex`; `runData`; `runId`; `executionId`; `queued`/`started`/`waiting`/`resumed`/`finished`/`cancel`; `retryOf`; original vs current version; `versionId`; read-only version preview; restore-as-new-version; explicit fork; partial execution as fork, not scrub; no side effects on scrub; append-only events; pinned test data separate from UI pinning.

Do not copy: n8n exact schema/expression language/credentials; extra panels; separate executions/version-history scrubbers; per-node run pickers competing with shared scrubber; `runIndex` as global time; `ts` as ordering; `pinData` as event history; `pinData` as UI pinning; `pinData` as workflow version; pinned test data as pinned surfaces; workflow version time as event time; `destinationNode` as `timeCursor`; retry/cancel as scrubbing; cancellation as rollback; restoring external world state; secrets in exports; unsafe retry; silently detached wiring.

## 5. Borrow / adapt / omit checklist

| Concern | Borrow | Adapt | Omit |
|---|---|---|---|
| layout | workbench grammar; concise surfaces | map into pinned `IDE/Read`, `Agent/Session`, `Workflow/Experiment` | extra panels; movable/dockable surfaces; 4th surface |
| commands | command registry; palette; keyboard | namespace; stable ids; `when`; pinned keybinding conflicts | verbatim keys; verbatim ids; no confirmation for destructive actions |
| context | `@` pills; selection; file/folder; git; terminal; chat; rules | snapshot vs current-scrub semantics; secrets/read-access; condensation | hidden auto-memory; secrets; maximal symbol sprawl |
| editing | inline edit; in-place diff; accept/reject; refine; question vs edit; scope honesty | no fence unless backend supports; one scrubber event stream | silent scope loss; verbatim Cursor modes; fake scoped-only editing |
| changeset | per-hunk/file/global; pending; invert logic; small scope; keyboard | `history.*` real forward ops; no fake undo | equating accept with correctness; review-undo + scrubber duplicate; rewriting history |
| approvals | separate axis; safe default; allowlist + deny-wins; protected paths; card shows exactly what/why; allow once/always/deny/edit-run; audit | `principal_token`; `turn_tokens`; `ErrUnauthorizedScope`; `ErrTaintedEgress`; no raw token | run-everything default; allowlist-as-security; hidden actions; scrubbing policy |
| graph | stable graph; minimal node chrome; groups; status; palette; Input/Parameters/Output; run inspection | pinned three surfaces; shared cursor; no external effects | 4th n8n panels; per-node competing scrubber; graph editing in past; layout as history |
| version | separate version time; preview; restore-as-new; named versions; diff | `history.fork`; append version event; no silent rewrite | version scrubber == event scrubber; restore external state; silent renames |
| execution | run lists; filters; saved progress; retry/cancel distinct; cancellation not rollback; partial execution explicit | `history.replay` safe; `crossed_irreversible[]`; typed confirmation; no external replay | queued cancel as rollback; retry non-idempotent; partial as scrub; hidden side effects |
| styling | token layer; focus; contrast; `Rounded corners.` if feasible | fresh styling; no pinned token silently changed | verbatim pixel copying; color-only status; motion that breaks pinned shell |

## 6. Verification

- `go run ./test/lint` -> `checked=9 mismatches=0`; `docs/FROZEN.lock` byte-unchanged.
- no repo CJK; no `README_zh.md`; no `docs/traceability.md` changes; `git diff --check` clean if applicable.
- app tests/typecheck/build if UI touched; `app` mock remains separate; real Ollama is backend only; no app-live claim.
- keyboard-only; screen reader; high contrast; reduced motion; no color-only state; no hidden actions; honest pending/irreversible status; no invented APIs/tools; `No games.`

## 7. Conflicts

On any conflict, preserve explicit versions; do not silently resolve. Frozen core wins; pinned contracts not silently changed; pinned IA not changed; pixel styling not copied; v1 pinned baseline and v2 current preserved; this `v3 draft` is additive. VSCode/Cursor/n8n are inspiration only; no pure-copy UI.

## 8. Concrete three-surface wireframes

This is a layout and interaction design, not copied pixels, DOM, CSS, icons, or strings. The shell is shared; only the three stage bodies change. `Rounded corners.` `No games.`

### 8.1 Shared shell

```text
┌────┬──────────────────────┬────────────────────────────────────────────┬──────────────────────────┐
│    │ LEFT NAV             │ CENTER STAGE                               │ RIGHT INSPECTOR          │
│ R  │ 220-260px            │ flexible                                   │ 300-360px, collapsible   │
│ A  │                      │                                            │                          │
│ I  │ surface-specific     │ surface-specific                           │ surface-specific         │
│ L  │ navigator            │ primary work                               │ action / evidence        │
│ 48 │                      │                                            │                          │
├────┴──────────────────────┴────────────────────────────────────────────┴──────────────────────────┤
│ SHARED BOTTOM TIME SCRUBBER:  ──●────●────●────■(irreversible)────●────◉ HEAD   [Fork] [Rewind]  │
├───────────────────────────────────────────────────────────────────────────────────────────────────┤
│ STATUS: wp · branch · snap · hlc · pinned/follow · tainted/private · mock/live mode               │
└───────────────────────────────────────────────────────────────────────────────────────────────────┘
```

Rules:

- One shared scrubber component and one shared cursor: `wp · branch · snap · hlc · taint`, `pinned`, `follow`.
- The rail has exactly the pinned three primary destinations plus secondary `/tree` and `/approvals`; no fourth primary surface.
- The right inspector is contextual, not a second primary surface. It can collapse.
- Pinning the scrubber is view-only. It disables mutating actions on all surfaces until the user forks or returns to head.
- Status is never color-only: text plus shape or icon.

### 8.2 Surface 1: `IDE/Read` (`/w/files`)

```text
┌────┬──────────────────────┬────────────────────────────────────────────┬──────────────────────────┐
│ R  │ MOUNTS / FILES       │ FILE: README.md                            │ DIFF / INSPECTOR         │
│ A  │                      │ [Source] [Rendered]   [Edit] [History]     │                          │
│ I  │ /workspace     live  │ 1  # ReAssay                               │ Changed at snap          │
│ L  │   README.md          │ 2  Time-aware workbench.                   │ + added line             │
│    │   src/               │ 3                                          │ - removed line           │
│    │     main.ts          │ 4  ...                                     │                          │
│    │ /scratch       copy  │                                            │ [Open hunk] [Fork here]  │
│    │                      │                                            │                          │
├────┴──────────────────────┴────────────────────────────────────────────┴──────────────────────────┤
│ SCRUBBER:  ──●────●────●────■────●────◉ HEAD   [Fork] [Rewind]                                   │
└───────────────────────────────────────────────────────────────────────────────────────────────────┘
```

- Left: mount tree and changed-files group; changed files are separate from the file tree, not a git staging clone.
- Center: source is primary; rendered markdown is a toggle; edit opens in place or squeezes the read pane, never a fourth surface.
- Right: diff for the selected path at the pinned snapshot, plus hunk/file/changeset review; "Fork here" is explicit.
- Past/pinned mode: `Edit` is disabled unless the user forks from the pinned point.

### 8.3 Surface 2: `Agent/Session` (`/s/:id`)

```text
┌────┬──────────────────────┬────────────────────────────────────────────┬──────────────────────────┐
│ R  │ SESSIONS             │ TRANSCRIPT                                 │ APPROVALS (default)     │
│ A  │                      │ turn: implement parser                     │                          │
│ I  │ s_01  Running        │ [Read] src/parser.ts       12ms            │ 1 pending write          │
│ L  │ s_02  WaitingHuman   │ [Edit] src/parser.ts       34ms            │ target: src/parser.ts    │
│    │ s_03  Stopped        │   + expected line                          │ [Allow] [Deny]           │
│    │                      │ [Command] fs_ls src        8ms             │ countdown 04:32          │
│    │                      │ assistant: ...                             │                          │
│    │                      │ [Trace] [Context] [Changeset]              │                          │
│    │                      │                                            │                          │
│    │                      │ COMPOSER: [@ context] [Ask] [Send]         │                          │
├────┴──────────────────────┴────────────────────────────────────────────┴──────────────────────────┤
│ SCRUBBER:  ──●────●────●────◉ HEAD   [Fork] [Rewind]                                             │
└───────────────────────────────────────────────────────────────────────────────────────────────────┘
```

- Left: sessions with wait-state pills; selecting a session changes the center and right, not the shell.
- Center: first-person transcript; each tool card shows the habit name (`Read`, `Edit`, `Write`, `Grep`, `Glob`, `Command`), duration, and a snapshot anchor.
- Right: approvals are the default when the session is `WaitingHuman`; otherwise trace/context/changeset.
- Composer: `@` context pills, Ask vs Edit intent, queued vs steer, and send. No hidden auto-memory.
- Approval tiers: read is silent; write is an inline blue card; destructive/tainted egress is a blocking typed-confirmation modal, never batchable.

### 8.4 Surface 3: `Workflow/Experiment` (`/workflow`, `/experiment`)

```text
┌────┬──────────────────────┬────────────────────────────────────────────┬──────────────────────────┐
│ R  │ RUNS / EXPERIMENTS   │ LANE / GRAPH                               │ RUN INSPECTOR            │
│ A  │                      │ workflow: release-check                    │ run: r_42                │
│ I  │ run r_42  finished   │  [build] → [test] → [review]               │ status: finished         │
│ L  │ run r_41  failed     │             ↘ [retry]                      │ node: [Input][Params][Out]│
│    │ exp e_07  k=3        │                                            │ item: 2/3                │
│    │                      │ experiment: A/B config compare             │ [Open snapshot] [Fork]   │
│    │                      │  A: ●●●  B: ●●○                            │                          │
│    │                      │                                            │                          │
├────┴──────────────────────┴────────────────────────────────────────────┴──────────────────────────┤
│ SCRUBBER:  ──●────●────●────◉ HEAD   [Fork] [Rewind]                                             │
└───────────────────────────────────────────────────────────────────────────────────────────────────┘
```

- Left: runs and experiments, including failed runs as first-class negative lanes.
- Center: serializable workflow graph or A/B experiment matrix; node palette is an overlay inside this surface, not a new surface.
- Right: run/node inspector with `Input | Parameters | Output`, item lineage, `pairedItem`, and version metadata; a per-node picker never replaces the shared scrubber.
- `/workflow` and `/experiment` are the same pinned surface family; switching between them does not add a fourth primary surface.
- Scrubbing never retries, cancels, promotes, or rewinds external effects. Promotion is an explicit, approval-gated action.

## 9. Component map

Target components are additive. Existing code is reused where named; missing files are not claimed to exist today.

| Area | Target component | Responsibility | Current anchor |
|---|---|---|---|
| shell | `AppShell` | rail + main + shared scrubber + status | `app/src/App.tsx` |
| shell | `ActivityRail` | three primary surfaces + secondary links | `app/src/shell/ActivityRail.tsx` |
| shell | `TimeScrubber` | one shared cursor; pin/follow/fork/rewind | `app/src/shell/TimeScrubber.tsx` |
| shell | `StatusBar` | wp/branch/snap/hlc/taint/mode | `app/src/shell/StatusBar.tsx` |
| shell | `InspectorPanel` | contextual right panel, collapsible | new, inside route |
| shell | `CommandPalette` | overlay only; no new surface | new, overlay |
| surface 1 | `MountFileTree` | mounts, files, changed-files group | `app/src/routes/FileTree.tsx` |
| surface 1 | `SourceView` | source/rendered, line anchors | `app/src/routes/SourceView.tsx` |
| surface 1 | `DiffInspector` | hunk/file/changeset diff | new, `app/src/routes/ide/` |
| surface 2 | `SessionList` | sessions, wait-state pills | `app/src/routes/SessionRoute.tsx` |
| surface 2 | `Transcript` | tool cards, durations, snapshot anchors | `app/src/routes/session/MentalFlowList.tsx` |
| surface 2 | `ToolCallCard` | habit name, status, output, anchor | `app/src/routes/session/ToolCallCard.tsx` |
| surface 2 | `ApprovalsPanel` | tier 0/1/2/3, typed confirmation | `app/src/routes/session/ApprovalCards.tsx` |
| surface 2 | `Composer` | `@` context, Ask/Edit, queued/steer, send | `app/src/routes/SessionRoute.tsx` |
| surface 3 | `RunList` | runs/experiments, negative lanes | `app/src/routes/WorkflowRoute.tsx`, `ExperimentRoute.tsx` |
| surface 3 | `GraphStage` | workflow graph or A/B matrix | new, `app/src/routes/workflow/` |
| surface 3 | `RunInspector` | Input/Params/Output, item lineage | new, `app/src/routes/workflow/` |
| secondary | `TimeTree` | global time tree | `app/src/routes/TreeRoute.tsx` |
| secondary | `ApprovalsInbox` | approvals list | `app/src/routes/ApprovalsRoute.tsx` |

Component rules:

- No component invents an API or tool; data comes from the pinned gateway client or the existing mock.
- Shared scrubber state is read from one store, not passed as three independent props.
- A transient overlay (palette, node palette, dialog) is not a route and not a fourth surface.
- No component silently changes a pinned token, route, or contract.

## 10. Visual system

Use the pinned v1 tokens; this draft adds no competing token set and does not silently replace v1 or v2.

- **Spacing:** 4/8/12/16/24 rhythm; 32px comfortable rows, 26px compact rows.
- **Radius:** chips 4px, cards 6px, dialogs 8px; no sharp-cornered new cards unless a pinned component requires it.
- **Type:** UI 13/14/16px; mono 14px for paths, commands, IDs; line height 1.3 tight / 1.5 body.
- **Color:** high-contrast light default; dark neutral asphalt; semantic colors only for status, tier, taint, diff, and lanes. Never use color alone to carry state.
- **Borders:** 1px structural hairlines; background tone steps for depth; no gradients, glassmorphism, decorative shadows, or card stacks inside lists.
- **Motion:** causal only; 120-250ms; no spring, bounce, shimmer, or motion that hides history. Existing v1 anti-flash invariants are preserved, not re-created.
- **Icons:** simple geometric glyphs; no copied brand icons; every icon has a text label or accessible name.

## 11. Interaction states and keyboard

Every clickable element implements `default`, `hover`, `active/selected`, `disabled`, and `focus-visible`.

| Action | Keyboard | Guard |
|---|---|---|
| command palette | `Ctrl/Cmd+K` | overlay; no surface change |
| quick open | `Ctrl/Cmd+P` | workspace paths only |
| send | `Ctrl/Cmd+Enter` | disabled when not `Ready` or when pinned |
| approve/deny | `Enter` / `Esc` | destructive requires typed token; `Enter` disabled until match |
| scrub | `Left` / `Right` | view-only; `Esc` returns to head |
| fork | `F` | explicit; never silent |
| rewind | `R` | typed confirmation when reversible boundary crossed |
| close overlay | `Esc` | returns focus to trigger |

- No destructive action is triggered by a bare `Enter` on a focused card.
- Focus order follows rail → left nav → center → right inspector → scrubber → status.
- The pinned past disables edit/send/retry/cancel; the disabled reason is visible text, not a tooltip-only secret.

## 12. Responsive behavior

- `>= 1280px`: full rail + left nav + center + right inspector + scrubber.
- `960-1279px`: right inspector collapses to a toggleable drawer; center keeps primary content.
- `< 960px`: left nav becomes a drawer; rail stays visible; scrubber stays pinned to the bottom; no horizontal page scroll for the shell.
- The shared scrubber is always reachable; it never moves into a route-specific panel.
- Tables and diffs scroll inside their panel, not the page.

## 13. Implementation order

1. **Shell pass:** `AppShell`, `ActivityRail`, `StatusBar`, shared `TimeScrubber`; confirm routes unchanged.
2. **Surface 1 pass:** mount/file tree, source/rendered, diff inspector, inline edit affordance.
3. **Surface 2 pass:** session list, transcript/tool cards, approvals tiers, composer.
4. **Surface 3 pass:** run list, graph/A-B stage, run inspector.
5. **Overlay pass:** command palette, quick open, dialogs; no new routes.
6. **Acceptance pass:** keyboard-only, reduced motion, high contrast, no color-only state, no hidden actions, no app-live claim.

## 14. Acceptance checklist

- [ ] Pinned three surfaces and six routes unchanged.
- [ ] One shared scrubber on every surface; one shared cursor; no second timeline.
- [ ] `Rounded corners.` where feasible; no pure-copy pixels, DOM, CSS, strings, icons, or branding.
- [ ] `No games.` No points, streaks, decorative avatars, or invented surfaces.
- [ ] Every mutating action has a visible guard; destructive actions require typed confirmation.
- [ ] Past/pinned mode clearly disables mutation and offers explicit fork.
- [ ] Keyboard-only and screen-reader labels present; state is never color-only.
- [ ] No `docs/traceability.md` changes; no frozen `6 + 3` edits; no repo CJK; no `README_zh.md`.
- [ ] App remains mock-only; no app-live Ollama claim; real Ollama stays backend-only.
