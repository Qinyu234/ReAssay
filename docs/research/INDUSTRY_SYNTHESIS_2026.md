# Industry Synthesis — Daily Workflows, Frontend, Stack, AI OS

Status: design input. Nothing here changes an active architecture contract until
the relevant `docs/architecture/*.md` file is updated first.

Date: 2026-11-26. Related evidence: `AI_OS_SURVEY_2026.md`.

## 0. Interpretation of the goal

The product idea is to **reuse the observable daily working habits of frontier
labs** — session rituals, rewind/fork, approval scoping, subagent isolation,
tool-output discipline, evidence-driven evaluation — and express them through
ReAssay's own abstractions. We borrow interaction structure and mechanisms, not
logos, brand colors, proprietary layouts, or vendor-specific implementations.

Four research passes were combined:

1. AI OS / agent runtime architecture (`AI_OS_SURVEY_2026.md`);
2. day-to-day workflows of frontier labs and leading agent products;
3. mature frontend design and information architecture;
4. local-first technical stack choices.

## 1. What the field agrees on

| Consensus | Strong sources | ReAssay position |
|---|---|---|
| Control plane and compute plane must be separate | [OpenAI harness/sandbox](https://developers.openai.com/api/docs/guides/agents/sandboxes), [OpenHands runtime](https://docs.openhands.dev/usage/architecture/runtime), [E2B architecture](https://github.com/e2b-dev/infra/blob/main/docs/ARCHITECTURE.md), [AgentCore sessions](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/runtime-sessions.html) | Already aligned: kernel-side Workspace/Session services; no agent inside the journal service. |
| Small always-invoked mediator beats model judgement | [AIOS](https://arxiv.org/abs/2403.16971), [Codex sandbox](https://openai.com/index/inside-the-codex-sandbox), [Claude Code permissions](https://docs.claude.com/en/docs/claude-code/permission-modes) | Already aligned: closed parser, explicit grants, service boundary. |
| Classifier approval is UX, not isolation | [Claude Code sandbox docs](https://code.claude.com/docs/en/sandbox-environments), OpenHands confirmation mode, Cursor run modes | Keep host-enforced roots/ACLs; never present approval as a security boundary. |
| Checkpoint is not undo | [Claude Code checkpointing](https://code.claude.com/docs/en/checkpointing), [LangGraph time travel](https://docs.langchain.com/oss/python/langgraph/use-time-travel), E2B snapshots | ReAssay is stronger: inverse prepared before mutation, declared scope, unresolved honesty. |
| Context is not durable history | [Letta memory](https://docs.letta.com/concepts/memgpt), [ClawVM](https://binds.ch/blog/two-papers-bcca-2026), [Anthropic context guidance](https://claude.com/blog/using-claude-code-session-management-and-1m-context) | Keep append-only tape; context selection is derived and labelled. |
| Tool outputs must be bounded and tools deferred | [Anthropic tool-writing](https://www.anthropic.com/engineering/writing-tools-for-agents), Cursor MCP warnings | Promote limits and lazy tool descriptions into Configuration traits later. |
| Observability baseline is OTel + pinned eval | [W3C Trace Context](https://www.w3.org/TR/trace-context/), [Langfuse OTLP](https://langfuse.com/docs/opentelemetry/introduction), [OSWorld](https://os-world.github.io/) | Adopt OTel/local JSONL/OTLP HTTP; evaluation derived from real failures. |
| Memory/deployment shape matters | Firecracker spec, WebView memory measurements, Go runtime docs | No microVM or WebView wrapper in foundation; measure before changing. |

## 2. Frontier-lab daily workflows worth copying as UX

| Daily habit | Source pattern | ReAssay expression (client-level first) |
|---|---|---|
| One task → one session; carry a distilled brief forward | Anthropic: new task, new session; five options per turn | `Session.create` per task; first events are a brief; no reuse of a bloated tape. |
| Rewind by branching, not rewriting | Claude `fork --fork-session`, Gemini tagged save/resume | Add UI action "Fork from event": new `session_id`, copied prefix as initial events, old tape untouched. Archive old session only explicitly. |
| Three-way rewind: conversation / code / both | Gemini CLI `/rewind` | Separate Session history and Workspace operation undo; expose two independent controls. This directly validates ReAssay's separation. |
| Steerable compaction with explicit retained references | Claude `/compact <hint>`, Agent SDK summary instructions | New Session seeded with summary + paths + acceptance criteria + decisions; original tape immutable. Never rewrite history. |
| Context-layer ordering | Claude prompt cache: stable instructions → project context → conversation | Build effective context as Configuration revision → authorized project/workspace context → Session events ≤ boundary. |
| Progress file / feature list / `init.sh` ritual | Anthropic long-running harness blogs | Store progress and feature state as restricted Workspace files referenced by Session events; `read`/`grep` re-orient a fresh session. |
| Subagent = clean context + narrow tools + conclusion-only return | Anthropic, Cursor, Devin | Child Session with its own tape and narrow Configuration; one bounded result event back to parent. |
| Subagents need separate workspaces, not just sessions | Devin 16-agent overwrite failure; Codex worktrees; OpenHands per-conversation containers | Project references to non-overlapping Workspaces; resource-level conflict detection; explicit dependency order. |
| Bound depth and fan-out | Copilot defaults 32 concurrent / depth 4 | Add explicit low-default Configuration traits, not hidden global constants. |
| Sandbox and approval are separate controls | Codex, Cursor, Copilot | Workspace service owns authority; approval UI records one-shot, session-scoped, and rule-amendment decisions separately. |
| Restore should re-propose, not silently execute | Gemini shadow-Git checkpoint re-proposes the pending tool call | Undo restores Workspace state and records a reviewable operation; no automatic re-execution. |
| Stop/pause before human takeover | Devin takeover docs | `archive` (or pause) Session before manual edits; prevent conflicting writes. |
| Session is the observability unit | GitHub session logs, OpenHands trajectories, Gemini token stats | Attach telemetry to `session_id` + `turn_id` + `configuration_revision`. |
| Evals from real failures | Anthropic evals, OpenHands Index | Experiments = pinned tasks generated from actual ReAssay failures; outcome graders, not path graders. |
| History-derived maintenance reports | Copilot `/chronicle`, Devin session analysis | Derive reports from `grep` + telemetry; no tape mutation. |
| One session, many clients | GitHub CLI→mobile→web→CLI; Codex server as source of truth | Session service is authoritative; clients reconnect by `session_id`. |

Explicitly **not** copied: product names, logos, color palettes, exact screen
chrome, vendor prompt text, or proprietary model internals.

## 3. Frontend synthesis: Three Full-Screen Switchable Pages ("Instrument Tape")

To avoid overwhelming information density, the web client is organized as **three switchable full-screen pages** rather than squeezing every concern into a single crowded screen. Every primary workflow occupies the full viewport (`Ctrl/Cmd+1..3` and `Ctrl/Cmd+K`):

1. **Page 1: Workspace IDE + Per-File Traceback Page (Full-Screen Spatial View)**
   - **Layout**: Classic IDE file tree, central code editor, and a docked restricted Terminal panel at the bottom.
   - **Per-File Traceback Scrubber**: Every opened file features a dedicated causal timeline bar (`[Init] ──● Op#03 ──● Op#07 ──○ Op#09 (undone)`). Dragging or clicking along a file's timeline displays its exact `Before / After` state (backed by `PathState.SHA256` and prepared inverse evidence) and links directly to the Session turn and tool call that caused the change.
   - **Code Mode Script Evolution (Stopgap Interception $\rightarrow$ Function Substitution)**: Displays registered Workspace scripts (capped at 5 languages). Stage 1 acts as a static pre-scan stopgap intercepting shell/process APIs; Stage 2 performs **function substitution**, replacing standard library calls with ReAssay's own Workspace implementations.

2. **Page 2: Project & Session Brief Page (Full-Screen Daily Hub with In-Place View Switches)**
   - **Layout**: The primary operational screen for **Projects and Sessions** (the daily Brief).
   - **View Switcher (Dialogue $\leftrightarrow$ First-Person Tape $\leftrightarrow$ Lineage Graph)**: Graphical Session topology is a **view switch** assembled at parse/read time, not a heavy internal kernel operation. The kernel stays simple.
     - **Modern Dialogue View**: clean turn cards for everyday prompting.
     - **First-Person Model POV Tape View**: selecting a Session and scrubbing to `@ seq K` reconstructs the exact effective context the model observed at that fixed send boundary, letting the user inspect or operate from the model's first-person perspective along time.
     - **Parse-Time Lineage Graph View**: stitches Session relationships on the fly:
       - `create`: root origin starting a fresh tape;
       - `inherit`: direct content inheritance into a new `session_id` with a potentially different provider or model (`compact` is treated as a specialized subagent pattern rendered as an `inherit` transition in the UI, keeping internal mechanics simple);
       - `fork`: branching inheritance from `@ seq K`;
       - `sub`: partial-order subagent fan-out and conclusion join edges;
       - `archive`: terminal seal marker indicating a read-only tape.

3. **Page 3: Configuration & Experiment Page (Full-Screen Langfuse-Style Context Engineering View)**
   - **Layout**: Reuses **Langfuse's Configuration + Experiment** design language.
   - **Core Insight (RSI = Context Engineering)**: Model recursive self-improvement (RSI) and agentic engineering boil down to context engineering across RPC servers—how context is assembled and sent to the model (where persona, skills, system prompts, and tools are unified, freely customizable facets of the same payload) and how the model's emitted text is translated back into mediated operations. This page manages immutable `Configuration` revisions and evaluates them across Experiment runs.

### 3.2 Tape row and views (within the full-screen Tape mode)

- Fixed-row default (~26px compact, ~38px two-line, ≥44px coarse pointer):
  `seq | provenance glyph+label | kind | excerpt | HLC | turn | caret`.
- Default view is the ordered append-only list. Second view groups by
  turn/tool causal ID. Third view shows the First-Person Model POV and bounded raw JSON.
- No Gantt or time-compression default: ReAssay has HLC, not meaningful event
  duration.
- Turn headers show the fixed send boundary; in-flight state lives in the
  composer/status strip, never as a mutable tape row.
- Expand one level only; avoid nested disclosure chains and mode flips.

### 3.3 Labels, color, type

- Provenance chips: `user / tool / retrieved / derived`.
- Effect chips: `reversible / compensable / irreversible / unknown`.
- Delivery chips: `not_sent / sent_unknown / received / responded / failed`.
- Every chip = text + glyph + optional color; color is tertiary.
- Near-neutral dark canvas, one restrained accent for primary action/active
  selection. Theme generated from ~3 inputs (base, accent, contrast) → semantic
  aliases. `color-scheme: dark`, aligned `theme-color`, APCA-checked contrast.
- System UI stack; monospace/tabular numerals for seq, HLC, IDs, counts, bytes.
- No all-caps eyebrows, arrow-suffixed links, glowing gradient cards, or
  identical rounded-card kits.

### 3.4 Interaction and state

- `Ctrl/Cmd+K` command palette; `Ctrl/P` session quick-switch; shortcuts shown
  inline as keycaps, with a visible cheatsheet.
- Native dialogs with focus trap/return; `aria-live="polite"` status region.
- Empty/sparse/dense/loading/error states all designed. Skeletons mirror final
  geometry; spinner shows after 150–300ms and stays visible 300–500ms.
- 409 `stale`/`conflict`/`send_active`/`archived` surfaces code and refreshes
  server state; never silently overwrite.
- Failed poll preserves last server data and shows non-blocking reconnect.

### 3.5 Performance and accessibility budgets

- Only visible tape rows mounted; O(1) event-ID lookup; no per-row observers
  writing layout; memoized layout math.
- Polling pauses when hidden; no `:has()`/broad selectors; measure the actual
  scrolling element.
- Landmarks, skip link, one `h1`, labelled controls, keyboard listbox pattern
  for tape rows, visible `:focus-visible` ring never covered by sticky chrome.
- Hit targets ≥24px desktop / ≥44px touch; reduced-motion variant.

Primary sources: [Vercel Web Interface Guidelines](https://vercel.com/design/guidelines),
[Linear redesign](https://linear.app/now/how-we-redesigned-the-linear-ui),
[VS Code modern UI](https://code.visualstudio.com/blogs/2026/10/15/modern-ui),
[Temporal Web UI](https://docs.temporal.io/web-ui),
[Langfuse timeline spike](https://github.com/langfuse/langfuse/blob/9138b5f8609a0cbf0ff21cd4a046033812e1f731/web/src/features/traces/components/TraceTimelineV2/TimelineV2.mdx),
[GitHub diff rendering](https://github.blog/engineering/architecture-optimization/the-uphill-climb-of-making-diff-lines-performant),
[WAI-ARIA APG](https://www.w3.org/WAI/ARIA/apg/patterns/).

## 4. Technical stack synthesis

| Area | Decision | Trigger to revisit |
|---|---|---|
| Go 1.25 stdlib service | **Adopt now** | Measured memory failure or unavoidable cgo dependency |
| Append-only JSONL journal | **Adopt now** | Replay/grep latency fails gates → snapshot, or SQLite with `FULL` durability |
| SQLite | **Defer** | Proven indexed-query need |
| DuckDB as authority | **Reject**; read-only eval sidecar possible | Ad-hoc analytics over exported traces becomes a requirement |
| Loopback HTTP + strict JSON | **Adopt now** | Streaming requirement polling cannot meet |
| gRPC/local RPC | **Reject** | A real second-process boundary appears |
| WebSocket | **Defer** | Real-time push; then Origin check + per-message auth |
| MCP as adapter | **Defer**; Streamable HTTP only, no stdio launch command | External agent interoperability |
| Dependency-free HTML/CSS/JS + `go:embed` | **Adopt now** | UI complexity exceeds DOM APIs |
| React/Vite | **Reject for foundation** (CSP/build friction) | Explicit contract amendment |
| Tauri/Wails | **Reject for foundation** | Mandatory native OS integration; Wails first |
| OTel + W3C TC + local JSONL + opt-in OTLP/HTTP | **Adopt now** | Allowlist insufficient → extend code-owned keys deliberately |
| In-house HLC | **Adopt now** | Multi-node skew bounds require a maintained library |
| Env-var-name credentials + owner-only token | **Adopt now** | Multi-user deployment or rotation/audit |
| OS process sandbox adapter | **Defer** | Arbitrary model/user code execution |
| Containers / Firecracker / WASM | **Reject for foundation** | Hostile multi-tenant code or third-party plugin ABI; Linux/KVM only for microVMs |

Primary sources: [Go 1.25](https://go.dev/doc/go1.25), [os.Root](https://go.dev/blog/16years),
[SQLite WAL](https://www.sqlite.org/wal.html), [modernc sqlite benchmark](https://pkg.go.dev/modernc.org/sqlite/benchmark),
[DuckDB Go](https://duckdb.org/docs/2.0/clients/go/connecting),
[MCP transports](https://modelcontextprotocol.io/specification/2025-11-25/basic/transports),
[W3C Trace Context](https://www.w3.org/TR/trace-context/),
[OTel Go SDK](https://pkg.go.dev/go.opentelemetry.io/otel/sdk/trace),
[Langfuse OTLP](https://langfuse.com/docs/opentelemetry/introduction),
[Codex sandbox](https://openai.com/index/inside-the-codex-sandbox),
[Firecracker spec](https://github.com/firecracker-microvm/firecracker/blob/main/SPECIFICATION.md).

No WSL workaround is part of this decision set.

## 5. Architecture additions from AI OS research

### Accept into future contracts

- Complete mediation rule and explicit trusted computing base.
- **Constructive reversibility rule**: an operation is `reversible` only when it produces a verified pre-mutation `InverseWitness` inside a kernel-controlled horizon; any operation without a witness or crossing an external egress boundary collapses to `irreversible` and triggers `irreversible_wait_limit`.
- **Code Mode script evolution (stopgap interception $\rightarrow$ function substitution)**: registered Workspace scripts are restricted to at most 5 approved languages. Stage 1 uses a whole-script static pre-scan for shell/process/exec APIs as a pragmatic stopgap; Stage 2 replaces those calls via function substitution with ReAssay's existing Workspace primitives.
- **Parse-time Session lineage and `archive` naming**: use `archive` as the terminal operation name, keep internal Session creation minimal, and stitch lineage relationships at parse/read time as a view toggle (`create`, `inherit` where `compact` is a specialized subagent pattern for UI display, `fork`, `sub`, and `archive`).
- **Langfuse-style Configuration + Experiment page (RSI as Context Engineering)**: treat persona, skills, system prompts, and tools as unified context-engineering traits governing how RPC servers transmit context to models and how emitted text translates into operations; manage and evaluate them in a dedicated Langfuse-inspired Configuration + Experiment page.
- Event provenance labels; derived context artifacts with their own evidence.
- Deny-wins, versioned permission profiles with narrower grants overriding
  ancestors and host enforcement where escape is possible.
- Typed effects: reversible / compensable / irreversible / unknown with
  declared residual risk.
- Effect reserve → confirm → cancel accounting as a future complement to
  `irreversible_wait_limit`.
- Bounded loops, reaping of abandoned turns, tool-output caps, lazy tool
  descriptions, and explicit retention policies.
- Telemetry evidence fields: grant decision, config revision, provenance, send
  boundary, effect lifecycle, correlation IDs.
- Acceptance cases for injection via tool results, path/symlink escape, stale
  send, duplicate provider delivery, rollback conflict, visible sandbox denial.

### Reject

- Model-as-kernel or model-as-authority.
- Self-editing or lossy compaction of the authoritative tape.
- Unqualified checkpoint, "restore = undo", and snapshot-only reversibility.
- MicroVM-per-session as the default runtime.
- Classifier approval, natural-language rules, or manifests as isolation.
- Token passthrough, ambient authority, credentials in prompts/tapes.
- On-chain anchoring of local evidence.

### Defer

- Capability microkernels and formal-methods workshop proposals.
- Semantic filesystem resolution beyond advisory search.
- Cumulative irreversibility budgets: pricing and dependency modelling unsolved.
- WASM/V8 isolate adapters until memory, trust, and host-function boundaries
  are measured.

See `AI_OS_SURVEY_2026.md` for the full source register and rationale.

## 6. Stitched delivery plan

These are design inputs, not committed modules. Each still requires a contract
update and the normal implementation/test/audit loop.

1. **Frontend package** (after backend/API): static visual pass using the
   User-First Calm direction, with Quiet Precision retained as Version A; confirm with user before interaction polish.
   Update `WEB.md` with accepted tokens/views/state rules.
2. **Session UX wrappers**: fork-from-event, three-way rewind view,
   steerable compaction as new Session, session browser/search, and
   history-derived reports. All client-level or new services; append-only tape
   unchanged.
3. **Configuration traits**: tool-output caps, lazy tool descriptions, subagent
   depth/fan-out defaults, retention limits.
4. **Permission profiles**: named, versioned, deny-wins grants with explicit
   escalation and host enforcement.
5. **Typed effects and risk ledger**: extend `irreversible_wait_limit` with
   aggregate exposure accounting after pricing is defined.
6. **Telemetry evidence fields** and evaluation suite derived from real
   failures.
7. **Measure before changing stack**: run the `ACCEPTANCE.md` workload; record
   idle/peak memory, startup, journal size, replay/grep latency.

Current implementation remains at Workspace 2b2b acceptance. This synthesis
does not authorize new dependencies or a new runtime.
