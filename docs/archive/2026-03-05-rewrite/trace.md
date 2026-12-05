# `trace`

- **Owns**: Strictly append-only local OpenTelemetry **`Events & Spans` (`ES`)** correlation (`trace_span_*`), the **Three-Surface Workbench** information architecture (`1. IDE/Read` · `2. Agent/Session` · `3. Workflow/Experiment` + shared bottom time scrubber + secondary `/tree` Global Time Tree), and the **UI design craft philosophy** (**Radical Minimalism**, **Wuselfaktor** + **Brilliant** loops, **Convenience > Usability > Inclusivity > Aesthetics + Habit Compatibility**, anti-Nord high-contrast light default).
- **Does Not Own**: Canonical replay storage—**`execution_history` and `context` remain the sole canonical stores**; `trace` correlates their IDs and projects them into human-facing views.

---

## 1. Vocabulary & Core Boundaries

| Term | Definition & Boundary |
|---|---|
| **Local OTel `ES`** | Append-only split span tables (`trace_span_starts`, `trace_span_ends`, `trace_span_events`) capturing lifecycle and duration without `UPDATE` statements or external observability server dependencies. |
| **Three Surfaces + Shared Time Scrubber** | Daily workbench consisting of **`1. IDE / Read`** (files & diffs), **`2. Agent / Session`** (first-person transcript & approvals), and **`3. Workflow / Experiment`** (runs & evaluation), all sharing a continuous **bottom time scrubber** (`wp · branch · snap · hlc · taint`). |
| **Global Time Tree (`/tree`)** | Secondary deep-link visualizing the **Workspace / Branch / `eh` DAG** (swimlanes per `branch_id`, X = HLC time, Y = branch lanes)—distinct from the `sessions.parent_session_id` agent process tree. |
| **Wuselfaktor + Brilliant Craft** | **Minimalism (radical)** borrowing **Wuselfaktor** (Mini Metro/Motorways legible moving network + narrow player control) and **Brilliant**-class interactive loops (hands dirty first + immediate micro-feedback `Toast > Tips > Modal/Overlay`). |

---

## 2. Core Primitives & View Semantics

- **Query & Notification Surface**:
  - `trace.query(session_id?, branch_id?, time_range?, cursor?, limit?) -> Page<SpanRow, SpanEventRow>`
  - **IDs + HLC Notification Rule**: Real-time SSE notifications carry **IDs + HLC only** (`stream.delta` is the sole payload-bearing exception); the client re-queries immutable snapshot-pinned views.
- **Priority Stack (Non-Negotiable)**:
  $$\text{Convenience} > \text{Usability / Recognizability} > \text{Inclusivity / Myopia-First} > \text{Aesthetics} + \text{Habit Compatibility}$$
  - **Anti-Nord Palette**: High-contrast light default ($\ge 7:1$ body contrast) and Motorways night-asphalt dark (`#121212`); low-contrast Nord themes are retired.
  - **Habit Compatibility**: Preserve familiar IDE shell, shortcuts (`⌘K`, `Esc`, `J/K`), and agent verbs (**`Read` / `Edit` / `StringReplace`**, never raw `sed`).

---

## 3. Hard Invariants

1. **Pure Read/Projection Client**: The UI holds no database handle and performs no local history math; every rendered fact is a projection keyed by `(snap_id, hlc)` or `(context_id, seq)`.
2. **Mandatory Tool Duration & Streaming `Hold / Compare / Flag`**: Every tool card displays live/final elapsed duration from `trace_span_*`. Streaming token buffers follow **Hold** (retain on `event_appended`) $\to$ **Compare** (reconcile by `(turn_id, block_index)`) $\to$ **Flag** (surface gaps explicitly)—never discarding unverified tokens (`eagerClear` forbidden).
3. **Three-Tier Approval Gate**: Tier 0 (Read: grey, silent) · Tier 1/2 (Write & `Boxfile`: blue inline card, full concrete command shown above buttons, 5-min countdown to deny; batching disabled whenever any destructive ticket is visible) · Tier 3 (Destructive / Irreversible / Tainted Egress: red Modal with distinct shape + **typed confirmation**, never batchable, no "always allow").
4. **Anti-Flash Boot & Transitions (anti-flash protection)**: First frame paints resolved theme background from pixel zero; route/file/theme transitions cross-fade smoothly with zero unstyled flashes.

---

## 4. Delegated Engineering Specifications

- Append-only `trace_span_*` DDL & correlation foreign keys: [`engineering/schema_and_contracts.md`](engineering/schema_and_contracts.md)
- `trace.query` RPC & SSE `/rpc/events` wire contract: [`engineering/api_contract.md`](engineering/api_contract.md)
- Component trees, client cache map, `Hold/Compare/Flag` state machine, and Time Tree node budget ($\le 2\text{--}3\text{k}$ nodes): [`engineering/frontend.md`](engineering/frontend.md)
- Visual design tokens (exact hex colors, font scale, motion ms, Wuselfaktor rail glyphs): [`engineering/ui_design.md`](engineering/ui_design.md)
