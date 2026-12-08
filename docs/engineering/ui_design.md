# ReAssay UI Design Language & Persona-Driven Workbench Specification (Pinned)

> **Status**: **The visual and interaction craft port.** Functional RPC contracts live in [`api_contract.md`](api_contract.md); component state machines live in [`frontend.md`](frontend.md); **persona modeling, spatial layout, visual tokens, and feedback loops live here**.
> **Core Craft Thesis**:
> - **Minimalism is absolutely correct (Radical Minimalism)**: Every pixel of chrome that does not clarify **Where am I in time? What is the agent touching? Is this reversible?** is deleted.
> - **Wuselfaktor (Mini Metro / Mini Motorways)** + **Brilliant.org Lesson Loops**: Watching agents work on a growing network of snapshots must be effortlessly legible (**Wuselfaktor**), and every user intervention must provide immediate, concrete causal feedback (**Brilliant**)—never gamification (zero points, streaks, or clutter).
> - **Priority Stack (Non-Negotiable)**:
>   $$\text{Convenience (Convenience)} > \text{Usability (Usability / Recognizability)} > \text{Inclusivity (Inclusivity / Myopia-First)} > \text{Aesthetics (Aesthetics)} + \text{Compatibility (Habit Compatibility)}$$

---

## 1. User Persona Modeling (Why the UI Is Shaped This Way)

Instead of designing a generic "AI chat sidebar glued to an editor," ReAssay models **three distinct cognitive states** (personas) that the operator shifts through during real work:

### Persona P1 — "The Lead Surgeon / Commander" (High-Leverage Vibe-Working / boss and lead-surgeon architect)
- **Cognitive State**: Directing 1–4 vertical agent tasks across a codebase; wants **zero cognitive friction** while things are going right, and **100% surgical precision** the instant an agent hits an approval gate or edits a critical file.
- **Pain Points in Existing Tools**: Chat walls where 40 tool calls scroll past unreadable; low-contrast dark themes (Nord mud) that blur text at arm's length; approval popups that hide the real command behind "show details" or train habitual `Enter`-smashing until a destructive command wipes a branch.
- **Design Response**:
  - **Narrow Player Control (Wuselfaktor)**: The human only touches **Mission (`Send`), Loadout (`Grants`), Interrupts (`Approvals`), and Time (`Scrubber / Rollback / Fork`)**.
  - **Default Right Stage on Surface 2 is `Approvals`**, not raw telemetry logs—when the agent stops (`WaitingHuman`), the exact fix is already in view (convenience).

### Persona P2 — "The Forensic Time-Traveler" (Root-Cause Debugger & Auditor)
- **Cognitive State**: "Tests passed 15 minutes ago at `snap_04`, now the build is broken after `/compact` and two subagent runs. Where did reality diverge?"
- **Pain Points in Existing Tools**: Chat history and Git working tree are uncoupled—scrolling up in chat does not show what the file looked like at that turn; synthetic sandbox paths flicker; rewinding conversation leaves dirty files on disk (or vice versa).
- **Design Response**:
  - **Continuous Bottom Time Scrubber (The Shared 4th Dimension)**: Present at the bottom of **every** surface (`IDE/Read`, `Agent/Session`, `Workflow/Experiment`). Scrubbing backward in time pins the entire workbench cursor (`wp · branch · snap · hlc · taint`)—the file tree, diff pane, and transcript highlight the exact state at that HLC instant without mutating history.
  - **Explicit Rewind Scope**: One-click choice between `Workspace + Conversation (Both)`, `Workspace Only`, or `Conversation Only` (which automatically injects an `history.diff` summary so the model isn't hallucinating stale disk state).

### Persona P3 — "The Assay Scientist" (Model / Prompt / Workflow Evaluator)
- **Cognitive State**: Comparing whether `DeepSeek-R1` vs. `Claude` or a new `AGENTS.md` instruction actually improves pass rates across $k=3$ runs without breaking golden sentinels.
- **Pain Points in Existing Tools**: Vibe-based prompt tweaking ("one green run = ship it"); external SaaS observability bloat (Langfuse dashboards disconnected from local code snapshots).
- **Design Response**:
  - **Lanes as First-Class Branches**: Every experiment cell or fork is just a swimlane on the same `execution_history` substrate—failed runs stay visible as first-class negative lanes, and promoting a winner (`Promote`) is an audited, approval-gated transaction.

---

## 2. Spatial Architecture: Three Surfaces + The Continuous Bottom Scrubber

Daily work never leaves **three primary surfaces**, all sharing the exact same 4-zone spatial grammar (**Left Navigator · Center Stage · Right Action/Inspector · Bottom Time Scrubber & HUD**):

```text
┌───┬──────────────────┬────────────────────────────────────────┬──────────────────────────┐
│ R │ LEFT NAVIGATOR   │ CENTER STAGE                           │ RIGHT ACTION / INSPECTOR │
│ A │ (220–260px)      │ (Flexible Primary Canvas)              │ (320–400px, Collapsible) │
│ I │                  │                                        │                          │
│ L │ • Surface 1:     │ • Surface 1 (IDE / Read):              │ • Surface 1:             │
│   │   Mount Tree &   │   Source (CM6 LogicalLineSpan 1..N)    │   Unified/Split Diff &   │
│ 48│   Changed Files  │   ⇄ Rendered (VisualDOMBlock)          │   Line Analysis          │
│ px│                  │   (Edit dock may squeeze read pane)    │                          │
│   │ • Surface 2:     │ • Surface 2 (Agent / Session):         │ • Surface 2:             │
│ ◉ │   Session Tree   │   MentalFlow Transcript (Read / Edit / │   [Approvals] (Default)  │
│ ◇ │   (Wait Pills)   │   StringReplace cards with Duration)   │   [Trace] [Context]      │
│   │                  │   +Docked Approval + Tall Composer     │                          │
│   │ • Surface 3:     │ • Surface 3 (Workflow / Experiment):   │ • Surface 3:             │
│ ⌁ │   WF / Exp List  │   Series/Loop/A-B Lane Matrix          │   Step/Oracle Knobs      │
├───┴──────────────────┴────────────────────────────────────────┴──────────────────────────┤
│ BOTTOM TIME SCRUBBER (36px): ──●────●────●────■(irrev)────●────◉ [HEAD]  [Fork] [Rewind] │
├──────────────────────────────────────────────────────────────────────────────────────────┤
│ HUD STATUS BAR (26px): wp:reassay · br:main · snap:7f3a · hlc:1733120.0 · [PRIVATE/TAINT]│
└──────────────────────────────────────────────────────────────────────────────────────────┘
```

### Key Spatial Rules
1. **The Bottom Time Scrubber Is the Daily Time Habit**: Users do not switch to a separate "History Page" to check what changed 3 turns ago. Dragging the bottom scrubber immediately previews `history.diff` and pins the cursor (`?at=<snap_id>`). The full 2D **Global Time Tree (`/tree`)** is a secondary deep-link opened only when inspecting multi-branch fork topologies.
2. **Edit May Squeeze Read (Situational Flexibility)**: Surface 1 is reader-first, but when the human opens an inline edit or side-by-side comparison, it may squeeze the read pane—always re-anchoring by **`LogicalLineSpan` (`1..N`)**, never raw scroll pixels.
3. **Habit-Compatible Verbs Only**: Every tool card, breadcrumb, and approval line uses **`Read` / `Edit` / `StringReplace` / `Write` / `Grep` / `Command`**. Internal lowering names (`fs_sed_r`, `fs_sed`, `fs_tee`) appear only in raw debug tooltips (`Tips`), never in primary chrome.
4. **Activity Rail (48px)**: Uses custom **Wuselfaktor abstract map glyphs (`RailIcons`)**—thick clean strokes (`2px`), station nodes, diamond stops—monochrome via `currentColor` with a `3px` accent active edge. Sun/Moon (`sun and moon`) theme toggle sits at the bottom of the rail above Settings (`⚙`) and Command Palette (`⌘K`).

---

## 3. Visual Craft Models: Wuselfaktor & Brilliant Loops

### 3.1 Wuselfaktor Grammar (Mini Metro / Mini Motorways)
| Principle | Concrete UI Manifestation in ReAssay |
|---|---|
| **Legible Network Traffic** | The bottom scrubber and `/tree` lanes use flat, high-contrast line weights (`2.5px` branch lanes), distinct geometric station nodes (`●` circle = reversible snapshot, `■` hard-filled square = irreversible boundary `is_reversible = 0`, `◆` diamond = `WaitingHuman` gate). |
| **Calm $\to$ Frantic Scaling** | A 3-turn session looks calm and spacious; a 200-turn multi-subagent run automatically collapses consecutive identical `(name, args_sha256)` tool calls into `×N` badges and groups dense scrubber ticks into minute-bucket density ribbons without dropping below 60 fps. |
| **Zero Decorative Noise** | No gradients, no glassmorphism blur, no drop-shadow cards inside lists, no decorative avatars. Separation is achieved by background tone steps (`bg.base` vs `bg.raised` vs `bg.inset`) and `1px` structural hairlines. |

### 3.2 Brilliant-Class Micro-Feedback Loops
| Loop Stage | Concrete UI Manifestation in ReAssay |
|---|---|
| **1. Hands Dirty / Concrete First** | Show the actual diff hunk or the exact rewritten command (`$ git push origin main`) upfront—never hide the concrete payload behind an abstract prose summary. |
| **2. Immediate Causal Feedback** | Clicking a tool card's `@output_snap_id` badge highlights the exact tick on the bottom scrubber and previews the file diff in the right inspector within `< 50ms` (cached by immutable `snap_id`). |
| **3. Point-of-Need Guidance (`Toast > Tips > Modal`)** | Empty states and halted banners (`Stopped: OCC Write Skew on src/main.go`) put the recovery button (`Resume` / `Fork from base_snap`) directly inside the banner—never sending the user to an external documentation archive ("archive"). |

---

## 4. Visual Tokens (Anti-Nord; Myopia-First High-Contrast Light Default)

Nord (`#2E3440` blue-grey mud) is **permanently banned and fails automated acceptance**. Light theme is the product default (optimized for astigmatism/myopia readability at arm's length on 1080p/1440p displays); Dark theme uses Mini Motorways night-asphalt neutral greys with vivid semantic lane colors.

```ts
export const tokens = {
  light: {
    // Primary default — body text contrast >= 11:1, muted >= 5.5:1
    bg:     { base: '#F5F6F8', raised: '#FFFFFF', overlay: '#FFFFFF', inset: '#EBEEF2', hover: '#E4E8EE' },
    border: { subtle: '#DCE1E8', strong: '#B8C2CC', focus: '#0B6BCB' },
    fg:     { primary: '#0F1419', secondary: '#1A2330', muted: '#3A4658', faint: '#5C6B7E' },
    accent: '#0B6BCB',
    tier:   { read: '#546E7A', write: '#1565C0', destructive: '#C62828' },
    taint:  { fg: '#6A1B9A', bg: '#F3E5F5', border: '#BA68C8' },
    lanes:  ['#0B6BCB', '#2E7D32', '#B28900', '#7B1FA2', '#00695C', '#D84315'],
    status: { ok: '#2E7D32', warn: '#B28900', err: '#C62828', running: '#0B6BCB' },
    diff:   { addBg: '#E6F4EA', addFg: '#137333', delBg: '#FCE8E6', delFg: '#C5221F' },
  },
  dark: {
    // Mini Motorways night asphalt — pure neutral dark canvas, vivid network lines
    bg:     { base: '#121212', raised: '#1C1C1C', overlay: '#262626', inset: '#0A0A0A', hover: '#242424' },
    border: { subtle: '#2C2C2C', strong: '#484848', focus: '#4DA3FF' },
    fg:     { primary: '#FAFAFA', secondary: '#E6E6E6', muted: '#B3B3B3', faint: '#8A8A8A' },
    accent: '#4DA3FF',
    tier:   { read: '#B3B3B3', write: '#64B5F6', destructive: '#FF5252' },
    taint:  { fg: '#E1BEE7', bg: '#2A1233', border: '#AB47BC' },
    lanes:  ['#4DA3FF', '#66BB6A', '#FFD54F', '#CE93D8', '#4DB6AC', '#FF8A65'],
    status: { ok: '#66BB6A', warn: '#FFD54F', err: '#FF5252', running: '#4DA3FF' },
    diff:   { addBg: '#0F2E1A', addFg: '#81C995', delBg: '#361314', delFg: '#F28B82' },
  },
  font: {
    ui:   '"Source Han Sans SC", "Noto Sans SC", "Segoe UI", -apple-system, system-ui, sans-serif',
    mono: '"JetBrains Mono", Consolas, "SF Mono", monospace',
    scale: [13, 14, 16, 20, 24], // small(13) / mono-code(14) / body-base(16) / h2(20) / h1(24)
    lineHeight: { tight: 1.3, body: 1.5 },
  },
  space:  [2, 4, 6, 8, 12, 16, 24],
  radius: { chip: 4, card: 6, modal: 8 },
  rowHeight: { comfortable: 32, compact: 26 },
} as const;
```

### Interactive State Discipline (Vampire Survivors / Game-HUD Rule)
- **Every clickable element** implements all 4 states: `default`, `hover` (`80ms` bg/border shift), `active/selected` (`accent` indicator + bold weight), and `disabled` (`40%` opacity, `cursor: not-allowed`).
- **Non-clickable containers** never change background on hover (zero false affordances).

---

## 5. High-Stakes Interaction Specifications

### 5.1 Three-Tier Approval Gate (Breaking Muscle Memory on Destructive Ops)
| Tier | Op Class | Visual Form & Keyboard Contract |
|---|---|---|
| **Tier 0 — Read** | Class 0 (`Read`, `Grep`, `Glob`) | **Silent**. Grey metadata pill in transcript (`12ms`). Zero interruption. |
| **Tier 1/2 — Write & `Boxfile`** | Class 1 (`Edit`, `Write`, `mv`, `rm`) & Class 2 (`boxfile.run_probe`) | **Blue Inline Card** docked above composer & mirrored in Right Approvals panel. Shows **full rewritten concrete command** (`args_human`) above buttons, target `wp_scopes`, and live 5-min countdown hairline expiring to **Deny**. `Allow` (`Enter`) and `Deny` (`X`) have equal button weight. `Allow for turn` (`Shift+Enter`) available for Class 1 writes only (never Class 2 `Boxfile`). Batch checklist enabled only when zero Tier-3 tickets exist. |
| **Tier 3 — Destructive / Tainted Egress** | Class 3 (`git push`, purge, mutating apps, `crossed_irreversible` rollback, tainted Windows `Boxfile`, `public_only` egress) | **Red Blocking Modal** (different geometry, centered overlay). Displays verbatim security invariant header (e.g., `TAINTED SESSION MAY NOT EGRESS TO PUBLIC_ONLY ENDPOINT`). **`Enter` key is disabled until the user types the exact confirmation token** (`required_confirm_token`: endpoint name or short `snap_id`). Never batchable; never offers "always allow". Collapses into a permanent 1-line audit row in the transcript after decision. |

### 5.2 `/compact` Session Epoch Rotation Divider (`CompactionDivider`)
When `/compact` runs (`session.compact`), it renders inline in the transcript as a clean structural epoch boundary—never a blocking modal:
- **Live Progression Pill**: `Compacting epoch ctx_01 → ctx_02: [1. Summarize] → [2. Substrate Diff Header] → [3. Atomic Rollover]`
- **Expandable Handoff Card**: Displays the **Kernel-Asserted Substrate Header** (pinned `head_snap_id`, changed file count from `history.diff`, `tainted_private` badge) visually separated from the **Fenced Model Summary** (`<prior_context_summary>`). Clicking `View Prior Epoch (ctx_01)` pins the view above the divider without losing live follow below.

### 5.3 Motion & Anti-Flash Invariants (anti-flash protection — P1 Gate)
1. **Zero-Frame Boot Paint**: `app/index.html` contains synchronous `<head>` inline script + CSS setting `data-theme`, `color-scheme`, and `background: #F5F6F8` (or `#121212` in dark mode) before any bundle loads.
2. **Causal Motion Only**: Panel toggle (`120ms ease-out`), approval dock slide (`150ms ease-out`), new fork lane (`200ms ease-out`), scrubber head advance (`250ms ease-in-out`), theme cross-fade (`200ms`). **Spring/bounce, shimmer skeletons, and >300ms animations are forbidden.**
3. **Sandboxed Iframes & Editors**: `<iframe>` and CodeMirror containers declare static theme background CSS before mount so toggling `Source <-> Rendered` never flashes a white frame in dark mode.

---

## 6. Human-Driven Acceptance & Verification Workflow (`ui-acceptance`)

ReAssay does **NOT** use autonomous Computer Use or AI macro replay as a UI acceptance mechanism.

- **Human Operator is the Sole Acceptance Judge**: The human operator manually interacts with the real running application in the system browser (or lightweight shell) and visually inspects every state transition, animation, and pixel.
- **`ui-acceptance` Skill Contract (`.cursor/skills/ui-acceptance`)**: Automated tooling produces objective evidence **for the human reviewer**, not an autonomous verdict:
  - Runs **unit, component, and contract tests first** (code answers what code can answer).
  - Captures objective **60fps screenshots & 4-stage interaction snapshots** (`default`, `hover`, `active`, `disabled`) for human visual comparison.
  - Verifies **zero-frame boot flashes** and unstyled transitions via frame inspection.
  - Outputs an evidence checklist for the human owner, who explicitly clicks through and accepts or rejects.
