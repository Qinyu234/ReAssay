# `Workspace` (Page 1): Nord Theme, Reader-First Interaction, and Human Edit Lowering

> **Module Boundary**
> - **Owns**: Global eye-friendly **Nord** visual system (**Nord Dark** primary, **Nord Light** optional), Page 1 (`Workspace`) layout, Reader-First Logical vs. Visual line bridge, human edit gestures lowered to `Filesystem` kernel `splice`/`rm`, Comments & Symbol References, and Workspace-level snapshot time-travel.
> - **Delegates To**: [`filesystem.md`](filesystem.md) (kernel `splice`, `rm`, `mv`, snapshot storage), [`authority.md`](authority.md) (`Human` `principal_token` mediation), [`concurrency.md`](concurrency.md) (`ReadSet`/`WriteSet` validation on human saves), [`backtracking.md`](backtracking.md) (snapshot scrubber & `checkout_copy`), [`session.md`](session.md) (Page 2) and [`workflow.md`](workflow.md) (Page 3).

---

## 1. Global Visual System: Eye-Friendly Nord (Dark Primary, Light Optional)

All three screens (`Workspace`, `Session`, `Workgraph`) share a strict **Nord** design system delivered as a pure Web SPA (decoupled from desktop runtime wrappers like Tauri or immature custom-canvas toolkits like GPUI):

1. **Nord Dark (Primary Default — `Polar Night` + `Snow Storm`)**:
   - Calm, low-glare reading ergonomics built on three luminance surfaces without harsh `1px` borders or `#000000` contrast spikes:
     - `--bg-canvas`: `#2E3440` (`nord0`)
     - `--bg-surface`: `#3B4252` (`nord1`)
     - `--bg-elevated`: `#434C5E` (`nord2`)
     - `--fg-muted-divider`: `#4C566A` (`nord3`)
     - `--fg-primary`: `#D8DEE9` / `#E5E9F0` (`nord4` / `nord5`)
2. **Nord Light (Optional Toggle — `Snow Storm` + `Polar Night`)**:
   - `--bg-canvas`: `#ECEFF4` (`nord6`), `--bg-surface`: `#E5E9F0` (`nord5`), `--bg-elevated`: `#D8DEE9` (`nord4`), `--fg-primary`: `#2E3440` (`nord0`).
3. **Two-Accent Semantic Cap**:
   - `Active / Focus`: **Nord Frost** (`#81A1C1` / `#88C0D0`);
   - `Attention / Gate / Halt`: **Nord Aurora** (`#EBCB8B` amber for `BlockedHuman` / `YieldedTool`, `#BF616A` muted red for `Halted`).
4. **Typography & Chrome Discipline**:
   - All `seq` indices, HLC stamps, SHA-256 prefixes, logical line numbers, and durations use monospace `font-variant-numeric: tabular-nums`. Border radii stay `<= 4px`. Terminal drawer stays collapsed by default.

---

## 2. Reader-First Coordinate Bridge (Logical vs. Visual Lines)

Models edit via Bash instructions; **humans primarily read, inspect diffs, place cursors, delete, and copy-paste**. Page 1 therefore prioritizes smooth reading ergonomics while preserving exact backend coordinates:

- **Logical Line (`1..N` split on `\n` + UTF-8 byte offset, bound to `blob_sha256`)**: The sole coordinate system exchanged over Gateway contracts (`cat`, `splice`, diagnostics, comments, symbol references).
- **Visual Line (soft-wrapped rows & rendered Markdown/HTML block heights)**: Computed purely inside the browser layout engine via a `LogicalLineSpan <-> VisualDOMBlock` map. Clicking **`Source <-> Rendered`** switches smoothly in place anchored to the active logical line.

---

## 3. Human Edit Primitives Lowered to Kernel `splice` / `rm`

Human actions pass through the exact same Universal Authority Gate (`Human` `principal_token`) and reversible `Filesystem` primitives as model actions—zero privileged bypasses:

| Human Gesture | Frontend Editor Event (CodeMirror 6) | Mediated Backend Lowering | Concurrency & Backtracking Behavior |
|---|---|---|---|
| **Open / Select / Copy** | Buffer load on `blob_sha256` | `cat` | Records `(path, blob_sha256)` in buffer `ReadSet`. |
| **Type / Paste / Replace** | Coalesced CodeMirror `ChangeSet` (`fromB, toB, inserted`) | Direct kernel `splice(path, byte_off, drop_len, ins_bytes, base_snap_id)` | Checked via `(ReadSet ∪ WriteSet) ∩ WritesSince = ∅`; generates exact reverse `splice`. |
| **Delete / Backspace** | CodeMirror `ChangeSet` (`inserted = ""`) | `splice(path, byte_off, drop_len, "", base_snap_id)` | 100% reversible via snapshot scrubber or backward `splice`. |
| **Tree Delete / Rename / New** | Path context action (`@pierre/trees`) | `rm(path)` / `mv(src, dst)` / `splice` (new file) | Soft-delete keeps CAS blob (`rm_restore`); non-overwriting `mv`. |

*Note why CodeMirror 6 is critical here*: CodeMirror 6 natively emits exact UTF-8/character offset `ChangeSet`s, handles CJK IME composition cleanly, supports default read-only Reader mode toggled seamlessly to lightweight edit mode, and maps 1:1 to kernel `splice` without fragile line-number recomputation.

---

## 4. Page 1 Screen Layout & Locked MIT Component Stack

### Layout
- **Left Rail**: Canonical `/`-path file tree with instant filter and mediated create/rename/soft-delete (`rm`).
- **Center Canvas**: Generous reading measure (`Reader-First`); top-right **`Source <-> Rendered`** toggle anchored to the active logical line; CodeMirror 6 for reading & lightweight human editing; dedicated snapshot diff mode rendered by `@pierre/diffs`; optional virtual Bash drawer collapsed by default.
- **Right Inspector**: Logical-line-anchored **Comments** + **Incoming / Outgoing Symbol & File References** (`path:logical_line` jump targets).
- **Workspace Time-Travel**: Branch/file snapshot scrubber showing split/stacked `diff(snap_a, snap_b)` and 1-click `checkout_copy(snap_k)` (pure spatial state; never rewrites `Session` transcripts).

### Locked MIT Component Stack (Shared Across Pages 1–3)
| UI Subsystem | Locked MIT Package | Scope & Prohibition |
|---|---|---|
| **Workbench Split & Drawer Shell** | [`dockview`](https://github.com/dockview/dockview) | Owns split panes, tabs, and collapsible Bash drawer. Custom CSS drag splitters forbidden. |
| **Page 1: Path-First File Tree** | [`@pierre/trees`](https://github.com/pierrecomputer/pierre/tree/main/packages/trees) | Keyed by canonical `/` paths; virtualized tree and context menus. |
| **Page 1: Reader & Human Editing** | [`codemirror`](https://github.com/codemirror/dev) (CodeMirror 6) | Nord-themed smooth Reader + CJK-safe cursor/selection/delete/paste emitting exact `ChangeSet -> splice`. |
| **Page 1: Snapshot Diff Viewer** | [`@pierre/diffs`](https://github.com/pierrecomputer/pierre/tree/main/packages/diffs) | Dedicated split/stacked snapshot diff comparison and logical-line review portals. |
| **Page 2: Triage, Tree & Stream Lists** | [`@tanstack/react-virtual`](https://github.com/TanStack/virtual) | Fixed-density triage/subagent tree rows and collapsible chat turn rows. |
| **Page 3: Read-Only Graph & Run Table** | [`@xyflow/react`](https://github.com/xyflow/xyflow) + [`d3-dag`](https://github.com/erikbrinkman/d3-dag) + [`@tanstack/react-table`](https://github.com/TanStack/table) | Deterministic `sugiyama` layout (`nodesDraggable={false}`), run table, and Langfuse OTLP deep links. |
| **Command Palette, Selectors & Icons** | [`cmdk`](https://github.com/pacocoursey/cmdk) + [`@radix-ui/primitives`](https://github.com/radix-ui/primitives) + [`@vscode/codicons`](https://github.com/microsoft/vscode-codicons) | Powers `/compact`, `Preset`, and `(provider * model * thinking_effort)` pickers; `@vscode/codicons` only. |
