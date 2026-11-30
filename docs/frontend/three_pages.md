# Frontend Module: Nord Visual Theme, Three Pages, and MIT Stack

> **Module Boundary**
> - **Owns**: Eye-friendly **Nord** visual system (**Nord Dark** primary default, **Nord Light** optional), Page 1 (`Workplace`), Page 2 (`Session` Tree & Triage), and Page 3 (`Workgraph` / Trace Preview) specifications, and locked MIT component bindings.
> - **Delegates To**: [`interaction_and_session.md`](interaction_and_session.md) (human cursor/edit lowering, chat switches, and vertical subagent tree), [`../systems/backtracking.md`](../systems/backtracking.md) (per-page Time-Travel semantics).

---

## 1. Eye-Friendly Nord Visual System (Dark Primary, Light Optional)

1. **Nord Dark as Default Primary Theme (`Polar Night` + `Snow Storm`)**:
   - Engineered for low-glare, long-session reading comfort using three calm luminance steps without harsh `1px` borders or `#000000` pure-black contrast spikes:
     - `--bg-canvas`: `#2E3440` (`nord0`)
     - `--bg-surface`: `#3B4252` (`nord1`)
     - `--bg-elevated`: `#434C5E` (`nord2`)
     - `--fg-muted-divider`: `#4C566A` (`nord3`)
     - `--fg-primary`: `#D8DEE9` / `#E5E9F0` (`nord4` / `nord5`)
2. **Nord Light as Optional Toggle (`Snow Storm` + `Polar Night`)**:
   - `--bg-canvas`: `#ECEFF4` (`nord6`), `--bg-surface`: `#E5E9F0` (`nord5`), `--bg-elevated`: `#D8DEE9` (`nord4`), `--fg-primary`: `#2E3440` (`nord0`).
3. **Two-Accent Semantic Cap Bound to Nord**:
   - Excluding coral/beige AI clichés, at most **2 semantic accent families** appear across the viewport:
     - `Active / Focus`: **Nord Frost** (`#81A1C1` / `#88C0D0`);
     - `Blocked / Conflict / Halt`: **Nord Aurora** (`#EBCB8B` amber for `BlockedHuman` / `YieldedTool`, `#BF616A` muted red for `Halted`).
4. **Typography & Chrome Discipline**:
   - All `seq` indices, HLC stamps, SHA-256 prefixes, logical line numbers, and durations use monospace `font-variant-numeric: tabular-nums`. Border radii never exceed `4px`. Terminal drawer stays collapsed by default.

---

## 2. The Three Pages

### 2.1 Page 1: `Workplace` — Reader-First Nord Workbench
- **Left Rail**: Canonical `/`-path file tree with instant filter and mediated create/rename/soft-remove (`rm`).
- **Center Canvas**: Generous reading measure; top-right **`Source <-> Rendered`** toggle anchored to the active logical line; supports human cursor, selection, delete, and copy-paste lowered to `sed`; optional virtual Bash drawer collapsed by default.
- **Right Inspector**: Logical-line-anchored **Comments** + **Incoming / Outgoing Symbol & File References** (`path:logical_line` jump targets).
- **Backtracking**: `Workplace` or per-file snapshot scrubber with split/stacked `diff` and 1-click `checkout_copy(snap_k)`.

### 2.2 Page 2: `Session` — Blocking Triage & Subagent Tree $\to$ Chat Stream
- **Outer Triage & Vertical Subagent Tree (Linear Reference)**: Keyboard-driven list and collapsible **parent-child vertical subagent tree** highlighting `BlockedHuman` $\to$ `Halted` $\to$ `YieldedTool` $\to$ `Running / Ready`.
- **Inner Chat Stream (Claude Code Skeleton in Nord Dark)**:
  - Single-stream transcript with collapsible Bash tool bars (`cat`, `grep`, `sed`), inline compact diffs, single-writer principal badges, and child-subagent summary cards.
  - **Session Control Strip**: Built-in **`/compact`** action, **`Preset` (`system + tool_defs`) switcher**, and **`(provider * model * thinking_effort)` selector**.
- **Backtracking**: Rewind from `@ seq_m` with explicit choice between *Rewind conversation flow only* vs. *Rewind conversation & branch Workplace to `@ snap_k`*.

### 2.3 Page 3: `Workgraph / Trace` — Execution Graph & Langfuse Bridge *(Open Evolution)*
- **Current Scope**: Read-only n8n-style node-edge projection of session/subagent execution traces (`nodesDraggable={false}`, displaying node status and input/output item counts) paired with 1-click deep links into **Langfuse** for raw OTLP span waterfalls.
- **Open Boundary**: Automated `Workflow` authoring semantics and `Experiment` statistical metric panels remain open design topics (see [`../open/workflow_and_experiment.md`](../open/workflow_and_experiment.md)).

---

## 3. Mandatory MIT Open-Source Component Stack

| UI Subsystem | Locked MIT Package | Scope & Prohibition |
|---|---|---|
| **Workbench Split & Drawer Shell** | [`dockview`](https://github.com/dockview/dockview) | Owns split panes, sizing, and optional Bash drawer. Custom CSS drag splitters forbidden. |
| **Page 1: Path-First File Tree** | [`@pierre/trees`](https://github.com/pierrecomputer/pierre/tree/main/packages/trees) | Keyed by canonical `/` paths; virtualized tree and context menus. |
| **Page 1: Reader, Diff & Line Portals** | [`@pierre/diffs`](https://github.com/pierrecomputer/pierre/tree/main/packages/diffs) | Nord-themed Shiki/WASM + CSS Grid reader, split/stacked diffs, logical-line comment portals, and cursor/paste editing. |
| **Page 3: Read-Only Graph Canvas** | [`@xyflow/react`](https://github.com/xyflow/xyflow) + [`d3-dag`](https://github.com/erikbrinkman/d3-dag) | Deterministic `d3-dag` (`sugiyama`) layout; `nodesDraggable={false}`; custom SVG edge math forbidden. |
| **Page 2: Triage, Tree & Stream Lists** | [`@tanstack/react-virtual`](https://github.com/TanStack/virtual) | Fixed-density triage/tree rows and collapsible chat turn rows. |
| **Page 3: Run Table & OTLP Trace Link** | [`@tanstack/react-table`](https://github.com/TanStack/table) + [`langfuse`](https://github.com/langfuse/langfuse) | Run summary table locally; deep trace waterfall in Langfuse. |
| **Command Palette, Selectors & Icons** | [`cmdk`](https://github.com/pacocoursey/cmdk) + [`@radix-ui/primitives`](https://github.com/radix-ui/primitives) + [`@vscode/codicons`](https://github.com/microsoft/vscode-codicons) | Powers `Preset` / `(provider * model * thinking_effort)` pickers; `@vscode/codicons` only; `border-radius <= 4px`. |
