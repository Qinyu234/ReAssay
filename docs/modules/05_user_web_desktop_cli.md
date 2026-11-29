# Module 05 (User Space UI, Transport & Desktop): `web`, `api`, `telemetry`, & `cmd/reassay`

> **Status: FROZEN BASELINE (`docs/FROZEN.lock`)** — Centerpieces of the Three Dual Axes. Global invariants in [`docs/README.md`](../README.md) apply.

Code packages: `web/`, `internal/user/api`, `internal/user/telemetry`, `cmd/reassay`.

---

## 1. Three Full-Screen Pages (`web/` — `Ctrl/Cmd+1..3`, `Ctrl/Cmd+K`)

### 1.1 Page 1: `Edit` (`File(system)` $\leftrightarrow$ `Workspace` — Three-Column HTML-Rendered Reader)
Files exist to be *rendered and read*, with HTML as the classic rendering medium:
1. **Left Column (Folders + Hard-Linked Files)**:
   - Top: Workspace folder tree (Finder/VS Code separation).
   - Bottom: **Hard-Linked Files** from `ReaderDocument.Analysis.HardLinks` (direct imports/dependents, paired unit test, paired contract, co-mutated files).
2. **Center Column (HTML-Rendered Reader Canvas + Traceback Scrubber)**:
   - Safe DOM-constructed **HTML Reader** for rich documents, annotated code tokens, and GitHub-style `Before / After` line diffs.
   - Header **Per-File Traceback Scrubber** (`[Init] ──● Op#03 ──● Op#07`); collapsible bottom restricted terminal.
3. **Right Column (Comments + Traditional Compiler Static Analysis & References)**:
   - Line-anchored review **Comments** (`ReaderDocument.Comments`).
   - **Compiler Analysis** (`ReaderDocument.Analysis.Symbols`): AST symbol outline, function signature/parameter/complexity summary, `Callers` / `Callees`, and incoming/outgoing symbol cross-references (`Defs` / `Refs`).

### 1.2 Page 2: `Brief` (`Tape` $\leftrightarrow$ `Project` — `Session` Centered, Copied from Claude Code Agent Dialog)
Models the user-space **`Session`** primarily after the **Claude Code agent dialog** so users stay in a single continuous chat stream without frequent page or mode switching:
1. **Single-Stream Claude Code Transcript**:
   - Interleaves user prompts, streaming assistant reasoning/responses, **compact inline collapsible tool-call pills** (`Read(...)`, `Edit(..., +N -M)`, `Bash(...)` with expandable inline diff/output), and inline permission/pledge notices.
2. **Slash Commands & Inline Rewind Rituals (No Mode Thrashing)**:
   - `/compact` (or inline Compact action): summarizes and continues into a fresh kernel `Tape` (`inherit`/`compact`).
   - `/rewind` (or turn-card Fork/Undo): exposes Claude/Gemini's explicit three-way choice—**Rewind Conversation** (forks a new kernel `Tape` at `@ seq K`), **Undo Code** (`Workspace.Undo`), or **Both**—never conflating tape history with file state.
   - `@file` mentions and inline header pills to attach or migrate Workspaces (`ws_local -> ws_remote`) on the active `Project` (`0..N` Workspaces).
3. **Compact Status Footer & On-Demand Overlay**:
   - Bottom strip shows active `Project`, `Workspace` (or `No Workspace`), active `Workflow` revision, context `@ seq K`, and archive seal control.
   - Temporal-style raw `@ seq K` First-Person Tape table and n8n-style `Session` Lineage DAG open as instant overlays only when toggled; **100% of `Session` lineage is owned and persisted by the frontend**.

### 1.3 Page 3: `Assay` (`Configuration` $\leftrightarrow$ `Experiment` — Copied Classic `Workflow` Workbench)
Copies classic workflow interfaces around the four core lifecycle operations on a **`Workflow`**:
1. **Observe**: **n8n / GitHub Actions** left-to-right stage-step pipeline DAG (`WorkflowSpec.Nodes`: sequential `await` steps, `Promise.all` fan-out/join, kernel primitive badges) paired with a **Temporal / LangSmith** execution waterfall and trace tree below.
2. **Operate**: Right-hand node/revision inspector editing 0th-order knobs (`Model`, `SecretRef`), 1st-order projections (`Persona`, `Skills`, `SystemPrompt`, registered atoms/grammars), and higher-order `async/await` workflow scripts to mint revision `rev N+1` or test-run.
3. **Evaluate**: **Langfuse** side-by-side multi-arm comparison matrix across `Experiment` tasks (pass/fail verdicts, diffs, latency/token deltas).
4. **Replace**: Primary **`Replace Active Workflow`** button on every evaluated Arm, calling `Experiment.PromoteArm` / `Project.ReplaceWorkflow` to immediately upgrade `Brief`.

---

## 2. Transport (`internal/user/api`), Telemetry (`internal/user/telemetry`), & Desktop (`cmd/reassay`)

- **HTTP & Telemetry**: Loopback `127.0.0.1:8787`, `Host` check, `.reassay/token` Bearer auth, `1 MiB` body cap, `http_server_write_timeout = 150s` (`>= turn_run_deadline (120s) + 30s`), W3C Trace Context, allowlisted `.reassay/traces.jsonl` (`0600`), opt-in OTLP/HTTP export to Langfuse (`3s` shutdown flush).
- **Desktop Shell (`< 1 GB` cap, `< 400 MiB` typical)**: **Tier 1 (Default)** `reassay desktop` single Go binary launching OS Browser in `--app` mode (`0 MB` extra, zero CGO); **Tier 2 (Optional Native)** Wails v3 / Tauri v2 OS WebView wrapper.
- Behavioral tests: **`[B-18]`..`[B-21]`** in [`ROADMAP.md`](../../ROADMAP.md).
