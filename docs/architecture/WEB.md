# Web Client Contract

Status: module 6 implementation contract. The browser client is deliberately
small and dependency-free. It is a view over server-authoritative records, not a
second source of truth. Open implementation gaps are tracked in
`WEB_OPEN_ISSUES.md`.

The active visual direction is **User-First Calm** in Nord Night: Polar Night
surfaces, Frost accent, rounded containers, concise task-led copy, and
progressive disclosure. Light and System remain selectable with the same
roles and structure. Quiet Precision remains Version A as a dense dark alternate. Review
happens on complete real-data desktop and phone pages before interaction polish.
Official captures in `aesthetic/cases/references/` are comparison inputs, not
runtime assets or branding to copy.

The three page names are **Edit**, **Brief**, and **Assay**. Internal data-page
identifiers remain `workspace`, `brief`, and `config` for transport stability;
only the user-visible names change.

## 2. Information architecture: Three Full-Screen Switchable Pages

To prevent excessive information density, the web client is organized around **three dedicated full-screen pages** switched from a slim desktop navigation rail, phone bottom navigation, or keyboard shortcuts (`Ctrl/Cmd+1..3`, `Ctrl/Cmd+K`). Each page claims the entire viewport for its primary workflow:

1. **Page 1: Edit (Workspace & File(system), Full-Screen IDE + Per-File Traceback)**
   - Retains a classic **IDE + restricted Terminal** layout occupying the full screen (file tree, code viewer/editor, and bottom command terminal) while preserving the workbench region hierarchy (VS Code), navigation-to-content separation (Finder), incoming/outgoing file references (Obsidian), and file/line change navigation (GitHub).
   - **Per-File Traceback Timeline**: Every file header includes an interactive timeline scrubber (`[Init] ──● Op#03 ──● Op#07 ──○ Op#09`) across all Workspace atomic operations that touched that path. Scrubbing a file's timeline inspects its historical `Before / After` content states (`PathState.SHA256`) and cross-links to the exact Session turn that triggered the mutation.
   - **Code Mode Script Registration**: Shows registered Workspace scripts (restricted to the 5-language cap) alongside their verification status (Stage 1 static pre-scan interception of shell/process APIs; Stage 2 function replacement substituting standard calls with ReAssay primitives).

2. **Page 2: Brief (Project & Session, Full-Screen Dialogue $\leftrightarrow$ Tape/Lineage View)**
   - Serves as the primary everyday workspace for **Project and Session operations** (the daily "Brief" hub), preserving Linear-inspired information density and keyboard interaction, Temporal-style expandable event history, and n8n-style execution graph clarity.
   - **In-Place View Switcher (not a separate domain operation)**: The Session graph/lineage visualization is purely a view toggle within the Session page, reconstructed at parse/read time rather than stored as heavy kernel operations:
     - **Modern Dialogue Mode**: clean conversational turn cards for daily prompting and reading.
     - **Instrument Tape & First-Person Model POV Mode**: ordered append-only event tape where moving the time cursor (`@ seq K`) reconstructs the exact effective context from the model's first-person perspective at that boundary and lets the operator step forward in time.
     - **Lineage Graph View Toggle**: visualizes how Sessions grow by stitching read-time references: `create` (new root), `inherit` (direct content continuation into a new `session_id` with a potentially different provider or model; `compact` is rendered as a specialized subagent pattern under `inherit`), `fork` (branching inheritance from `@ seq K`), `sub` (partial-order subagent fan-out/join), and `archive` (terminal seal).
   - An on-demand contextual drawer displays Turn boundary metadata, Configuration revision details, and delivery/failure evidence without permanently crowding the viewport.

3. **Page 3: Assay (Configuration & Experiment, Full-Screen Langfuse-Style Context Engineering View)**
   - Modeled directly on **Langfuse / LangSmith's Configuration + Experiment** and trace-inspection information architecture.
   - Since recursive self-improvement (RSI) and agentic engineering reduce to **context engineering**—specifically how RPC services assemble and transmit context to the model (unifying persona, skills, system prompts, and tool schemas) and how model text output is translated back into mediated operations—this page manages immutable `Configuration` revisions, customizable context traits, trace correlation, and experiment evaluation comparisons.

Only desktop and phone are design targets. Below 900px, the phone layout uses
bottom page navigation and a single task column without page-level horizontal
overflow. Dense evidence may scroll only inside bounded regions. Never
mode-flip to correlate a label with its value.

### 2.0 Eight-line design brief and hard UI quality guardrails (`reassay-frontend`)

Every UI pass must satisfy the `reassay-frontend` skill contract (adapted from Vercel Web Interface Guidelines and Anthropic frontend-design guidance):

1. **Audience & primary job**: Engineers and researchers operating an authoritative local kernel for agent sessions, reversible filesystem workspaces, and context-engineering experiments.
2. **Dominant aesthetic direction**: **User-First Calm** in Nord Night, with Polar Night surfaces, rounded containers, concise task-led copy, one Frost accent, progressive disclosure, and real state as the primary visual content.
3. **The one memorable quality**: Synchronized space-time causal inspection—scrubbing a file's atomic traceback or a Session's `@ seq K` tape cursor to see the exact first-person model context and verified `Before / After` file state.
4. **Typeface roles & scale**: Utilitarian offline system UI stack for prose and controls; strict monospace with `font-variant-numeric: tabular-nums` for sequences, HLC timestamps, SHA-256 digests, byte counts, and line numbers.
5. **Color roles & contrast**: Warm-neutral light canvas (`color-scheme: light`, matching `theme-color`), white surfaces, one blue accent, and semantic state colors; WCAG AA / APCA checked contrast where hover/active/focus states always increase contrast.
6. **Layout & density**: Three full-screen switchable pages (`Ctrl/Cmd+1..3`) on a 4px grid with concentric border radii (`child <= parent`), CSS grid/flex intrinsic sizing, desktop multi-pane workbenches, phone bottom navigation, and zero page-level horizontal overflow on both screen classes. Desktop 200% zoom remains an accessibility check.
7. **Motion strategy**: Purposeful 120–180ms transitions that explain state changes. Prefer compositor-friendly `transform`/`opacity`; short color/border feedback is allowed. Never animate layout properties or use `transition: all`; honor `prefers-reduced-motion`.
8. **Accessibility & resilience constraints**: Native semantics (`<button>`, `<dialog>`, `<select>` with explicit Windows light-mode colors), visible unobscured `:focus-visible` rings, `>=24px` desktop / `>=44px` phone targets, `>=16px` phone inputs, `aria-live="polite"` status region, DOM/`textContent`-only rendering (never `innerHTML`), and explicit non-color status glyphs.

### 2.1 Tape row and views

- Compact row (~26px; ~38px two-line; ≥44px coarse pointer):
  `seq | provenance | kind | excerpt | HLC | turn | caret`.
- Default view is Dialogue. First-Person Tape is the ordered append-only list;
  Lineage remains a one-click view. Tape may group by turn/tool causal ID and
  shows bounded raw JSON. No Gantt or default time compression: HLC is
  correlation, not duration.
- Turn headers show the fixed send boundary. In-flight state appears only in
  the composer/status strip, never as a mutable tape row.
- Expand one level only; no nested disclosure chains.
- Provenance chips (`user / tool / retrieved / derived`), effect chips
  (`reversible / compensable / irreversible / unknown`), and delivery chips
  (`not_sent / sent_unknown / received / responded / failed`) use text + glyph,
  with color only as reinforcement.

### 2.2 Visual tokens and budgets

- Warm-neutral light canvas, white surfaces, one restrained blue accent, and
  semantic state colors. `color-scheme: light` and aligned `theme-color`.
- 4px spacing grid; concentric radii with child ≤ parent; tabular numerals and
  monospace for sequences, HLC, IDs, counts, and byte sizes.
- `Ctrl/Cmd+K` command palette and `Ctrl/Cmd+P` session quick-switch remain
  available without a permanent visible cheatsheet.
- Only visible tape rows are mounted; event-ID lookup is O(1); no per-row
  observers writing layout; layout math is memoized. Polling pauses when hidden.
- Deep-link filters, tabs, expanded rows, selection, and scroll position through
  history/URL state where possible.

This structure is adapted, not copied; no product names, logos, colors, or
proprietary assets are reused. See `docs/research/INDUSTRY_SYNTHESIS_2026.md`.

## 1. Structure

Files:

- `web/index.html`: semantic app shell and token placeholder.
- `web/styles.css` and split CSS files: tokens, layout, components, and desktop/phone behavior.
- `web/src/*.ts`: the only hand-written frontend logic source, organized as ES modules with explicit imports and exports.
- `web/*.js`: flat generated browser output embedded by the server and loaded through one module entry; never edited as source.
- `web/styles.css` and split CSS files: tokens, layout, components, and desktop/phone behavior.
- `web/embed.go`: `//go:embed` generated assets for the Go server.

No bundler, framework, CDN, web font, icon font, or runtime npm dependency is
used.

## 3. State and rendering

```js
const state = {
  token, section, selectedId, sessions, workspaces, projects,
  configurations, events, operation, busy, error
};
```

- Server responses replace the corresponding server-owned collection.
- UI-only state contains selection, expansion, and in-flight request markers.
- Render with DOM APIs and `textContent`. Never inject API content with
  `innerHTML`.
- IDs are stored in `dataset`, never interpolated into executable code.
- Navigation uses history `pushState`; back/forward restores the route.
- Poll active Session events and Workspace operation history every 2.5 seconds.
  Pause polling when the document is hidden.
- A failed poll leaves the last server data visible and shows a non-blocking
  reconnect notice.

## 4. Screens

### Project & Session Brief (Page 2: Dialogue $\leftrightarrow$ Tape & Parse-Time Lineage View)

- **Project & Session hub**: organizes active work around Projects (including ordered Workspace membership and unavailable-Workspace markers) and Sessions.
- **View switcher (Dialogue / First-Person Tape / Lineage Graph)**:
  - **Modern Dialogue view**: presents user messages, tool calls/results, and assistant responses in a clean conversational layout while preserving immutable turn boundaries.
  - **Instrument Tape & First-Person Model POV view**: renders the ordered append-only event tape (`seq`, HLC time, provenance, turn grouping, and expandable JSON payload) paired with a time cursor (`@ seq K`). Scrubbing along the tape reconstructs the model's first-person effective context at `@ seq K` and lets the user operate forward in time from that cursor.
  - **Lineage Graph view (parse-time stitched visualization)**: switches the Session canvas to a full-screen growth graph assembled at read/parse time without adding bespoke kernel operations. It renders `create` (root), `inherit` (direct content continuation into a new `session_id` with a potentially new provider or model; `compact` is displayed as a specialized subagent pattern producing an `inherit` transition), `fork` (branching inheritance from `@ seq K`), `sub` (partial-order subagent fan-out and join), and `archive` (terminal seal).
- **CreateSession dialog**: internal creation stays minimal (`title`, optional `project_id`, `workspace_id`, and optional parent/context seed events when inheriting or forking).
- Composer has message textarea, Configuration revision selector, idempotency
  key (generated once per send attempt), expected sequence, and Send button.
- Append note/context controls are secondary and require current expected
  sequence.
- **Archive** (`POST /api/sessions/{id}/archive`) requires confirmation and is disabled while a send is busy.
- Grep field filters matching event references and excerpts.
- Fork/Inherit creates a new Session seeded with the selected prefix or summary brief; the
  original tape is never truncated. Rewind controls separately target Session
  history and Workspace operation state.
- In-flight work is labelled "pending / not appended"; committed tape rows are
  immutable. A stale append is rejected and shown as such.
- Inspector drawer/section shows Session references, stitched lineage origin, state, fixed boundary of the selected Turn, Configuration revision, and delivery/failure evidence.

### Workspaces (Page 1: Full-Screen IDE + Per-File Traceback)

- Register dialog: display name and absolute root path.
- Full-screen IDE layout: file tree and read-only/controlled code viewer using `ls --long`, `cat`, and `stat` through the API, with byte-size limits and binary rejection.
- **Per-File Traceback timeline**: selecting any file displays a horizontal causal timeline of every recorded atomic operation (`write`, `append`, `rm`, `mv`, `cp`) that affected that file path, allowing the user to scrub through historical file states and jump to the originating Session turn.
- Docked restricted Terminal panel: shows supported commands, registered Code Mode scripts (within the 5-language cap, showing Stage 1 static pre-scan interception and Stage 2 function substitution with ReAssay primitives), and never invokes an unmediated general shell.
- Operation history shows stage/atom status, affected paths, start/finish, and
  failure evidence without backup paths.
- Undo is offered only for the latest finished operation that the server says is
  reversible and not already undone; the server remains authoritative.

### Configurations & Experiments (Page 3: Full-Screen Langfuse-Style Context Engineering)

- Reuses a **Langfuse-style** layout for managing immutable Configuration revisions, context-engineering traits, and experiment evaluations.
- Treats persona, skills, system prompts, tool policies, and extension traits as unified outbound context-engineering parameters (controlling what RPC services send to the model and how model text output translates into operations).
- Lists Configurations, creates initial revisions, and appends new immutable revisions (provider, model, safe base URL, API key environment variable name, system prompt/persona/skills traits, tool policy, and bounded extension key/value settings).
- Correlates Configuration revisions with recorded Session turns, local telemetry spans, and OTLP/Langfuse experiment runs.
- The UI never asks for or displays a provider key value.

## 5. API helper

```js
async function api(path, options = {}) { /* JSON, token, errors */ }
```

- Set `Authorization: Bearer` and `Content-Type: application/json`.
- On 401 show a reload/authentication message; do not clear server data.
- On 409 surface the server code (`stale`, `conflict`, `send_active`, `archived`) and
  refresh authoritative state.
- On network failure show retry affordance.
- No automatic retry for POST. In particular, send retries reuse the same
  idempotency key only when the user explicitly retries the same request.

## 6. Accessibility and resilience

- Skip link, landmarks, labelled controls, and one visible `h1` per view.
- Focus moves to dialogs and returns to the invoking control on close.
- Native `<dialog>` provides modal behavior and Escape handling.
- Status updates use an `aria-live="polite"` region.
- Focus indicators are always visible; color is never the only status signal.
- Phone layout uses bottom page navigation and one primary task column. The
  inspector moves below the Session tape, controls reach 44px, inputs reach
  16px, and dense tables scroll only inside bounded regions.
- Long text wraps; JSON payloads scroll within bounded regions.
- No external network requests are made by the client.

## 7. Verification

- Go API tests prove asset embedding and security headers.
- The static visual pass and the real-data visual pass must each be reviewed by
  three independent agents using HungerG, Hy4 flash, and DeepSeek V4.1 Flash,
  each from a distinct initial prompt. Each scores 1-10 with a rationale, and
  every score must be 9 or higher. A lower score requires revision and a full
  re-review by all three. Averaging or majority voting is not permitted.
- Real-data evidence covers complete Edit, Brief, and Assay pages on desktop and
  phone, including all Brief views, long content, populated records, and an
  archived Session. `SAMPLE` markup alone cannot pass the gate.
- Manual browser checks cover keyboard navigation, dialogs, stale-send recovery,
  post-archive read-only behavior, desktop 200% zoom, reduced motion, and phone
  layout without page-level horizontal overflow.
- If browser automation is available, test no console errors and no failed
  same-origin requests through create/append/send/read flows using a mock
  Configuration.
