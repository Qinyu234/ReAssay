# 00 · Reference Analysis

Scope: interaction patterns and layout composition of four professional products, inspected as direct references for the three ReAssay workspaces. This file records what is reused, what is adapted, and what is rejected. It is a design input, not an adopted contract for the Rust core.

## Method

Each reference was inspected for layout regions, object model, action placement, and state expression. A pattern is reused only when it answers a concrete ReAssay need; visual novelty is not a goal. Where a reference pattern conflicts with a ReAssay constraint (append-only history, replay, authority), the ReAssay constraint wins and the pattern is adapted.

## Edit — Visual Studio Code Workbench

| Observed pattern | Reuse in ReAssay | Adaptation |
|---|---|---|
| Explorer tree with collapsible directory hierarchy and file selection | Yes — the Edit navigation surface | Tree rows carry trace markers for files that have recorded events; no drag-and-drop file management in the first cut. |
| Editor area dominates the window; side regions are narrow | Yes — document is the primary surface | Context surface never exceeds the document width unless promoted. |
| Tab strip for multiple open documents, with dirty markers | Yes | Tabs carry the document path, not only the file name, because sessions reference paths. |
| Bottom panel region (terminal, problems, output) as a resizable dock | Adapted | The bottom region is global and dedicated to the trace timeline, shared by all three workspaces. |
| Status bar as a persistent single-line application state readout | Yes — part of the Ceiling | Status items are read-only except explicit controls; no hidden state. |
| Activity bar icon rail switching side views | Rejected | ReAssay switches workspaces from the Ceiling; the rail is used only for collapsed panels. |

## Brief — Claude Code

| Observed pattern | Reuse in ReAssay | Adaptation |
|---|---|---|
| Conversation stream with instruction input pinned at the bottom | Yes — the Brief primary surface | Input drafts survive workspace switches and layout changes. |
| Tool activity rendered inline as compact blocks with status and duration | Yes | Blocks are addressable: a block can be selected from the trace timeline and scrolled into view. |
| Permission prompt showing the exact operation, a diff where applicable, and explicit choices | Yes — the interactive card model | Choices are explicit and recorded: allow once, allow for the session, deny with a reason. No implicit approval. |
| Dense monospaced transcript with minimal chrome | Yes — density target | ReAssay adds session-level status and blocking indicators that a single-session terminal does not need. |
| Single session per terminal window | Rejected | ReAssay manages multiple concurrent sessions; the navigation surface carries status, blocking, and relationships. |

## Assay — n8n Workflow Editor

| Observed pattern | Reuse in ReAssay | Adaptation |
|---|---|---|
| Canvas with nodes and edges, pan and zoom controls in a corner | Yes — visual workflow mode | Viewport and selection persist across mode switches and workspace switches. |
| Node configuration opens in a side panel bound to the selected node | Yes — context surface adapts to selection | The context surface adapts by object type: workflow definition, execution, experiment configuration, experiment results. |
| Execution state visible on nodes after a run | Yes | States are explicit: idle, running, blocked, pending, completed, failed, authorized. |
| Primary run action in the top bar next to the workflow name | Yes — global actions in the Ceiling | A run is a recorded, inspectable operation, not an immediate side effect. |
| Node palette as a permanent left column | Rejected for the first cut | Node composition enters through the workflow spec; the first cut does not add a palette. |

## Assay — Temporal Web UI

| Observed pattern | Reuse in ReAssay | Adaptation |
|---|---|---|
| Execution header: status pill, identity, and a compact metadata table | Yes | Metadata is read-only in the context surface; changes go through recorded instructions. |
| Tabbed detail region (history, relationships, workers, pending activities, call stack, queries, metadata) | Adapted | ReAssay keeps the tab set small and role-based: definition, execution, experiment. |
| Input and result panes side by side | Yes | Pane content is a projection of recorded events, never a recomputation. |
| Event history as a timeline with per-event rows, status colors, and repeated attempts | Yes — the global Bottom timeline | ReAssay uses multiple parallel tracks for concurrent sources instead of one sequential stream. |
| Retry attempts rendered as repeated blocks on the same row | Yes | Attempts stay visible; a later success does not erase an earlier failure. |

## Cross-cutting decisions

| Decision | Reason |
|---|---|
| Multi-track timeline instead of a log list | Concurrent sessions, agents, workflows, and tools overlap in time; a single stream misrepresents causality. |
| Global bottom region, resizable and collapsible | Temporal navigation is shared by all three workspaces and must keep its position. |
| Roles, not columns | Navigation, Context, Primary, and Auxiliary are conceptual roles; spatial behavior responds to the task. |
| Compact professional density | The three workspaces are tools, not dashboards; oversized cards and decorative headers are rejected. |
| Explicit state vocabulary | Running, blocked, pending, completed, failed, and authorized must be distinguishable everywhere they appear. |

## Reference detail an implementer needs

The tables above record the adopted decision per pattern. The lists below keep the reference detail behind those decisions, including patterns that were inspected and deliberately not adopted.

### Visual Studio Code Workbench

| Reuse verbatim | Why it survives in ReAssay |
|---|---|
| Collapsible rail reduced to an icon strip | Secondary views stay reachable without taking reading width. |
| One quick-input box with prefix routing | Files, lines, symbols, and commands share a single entry point. |
| Breadcrumb trail with sibling dropdowns | A reader keeps location and can move across siblings. |
| Preview tabs reusing one slot until committed | Browsing many items does not flood the tab bar. |
| Dirty dot on the tab, count badge on the rail | Unsaved state is passive, never a blocking prompt. |
| Inline peek for references and definitions | Inspection avoids leaving the current document. |
| Maximize and restore chevron | Temporary full focus on a secondary pane, one gesture back. |
| Layout and open state persisted across restarts | The user recovers the exact arrangement. |
| Notification center with rail badges | Alerts queue quietly; counts surface without interruption. |

| Avoid | Reason |
|---|---|
| Default multi-column editor grid | Reading is linear; side-by-side groups waste prose width. |
| Code-shaped minimap and overview ruler by default | Tuned for source structure, not for prose. |
| Preview-tab churn across document types | Easy to lose one's place; ReAssay keeps persistent named tabs. |
| Encoding, EOL, and coordinate status chrome | Irrelevant metadata; the status bar carries layout and state. |
| Command-palette-first navigation | Browse-first users do not type commands; visible navigation stays primary. |
| Inline reference-count annotations | Marginalia clutters the reading column. |
| A zen mode that strips breadcrumbs | A reader still needs to know where they are. |

### Claude Code

| Reuse verbatim | Why it survives in ReAssay |
|---|---|
| Append-only transcript with collapsible tool rows | Auditable history without flooding the conversation. |
| Queued steering instead of a forced interrupt | The user steers without losing the active turn. |
| Interrupt preserves partial work | Stopping the call keeps the partial state visible. |
| Prompt equals action plus scoped grant options | Grant scopes stay distinct and reviewable. |
| Comment on approve or deny | The rationale is something the agent reads next. |
| Plan mode as a separate gate | Explore read-only, approve before any edit. |
| Todo checklist persisted across compaction | Multi-step state survives compression. |
| Compaction marker on resume | The user sees where history was cut. |
| Branch and fork keep the original intact | Alternatives stay reversible. |
| Delegation row plus completion notification | Who ran what, and what came back. |

| Avoid or adapt | Reason |
|---|---|
| Single centered composer | One active terminal is assumed; a workbench needs a per-session composer and a global queue. |
| Transient thirty-second hints | A vanishing hint cannot carry a result; use a persistent entry with unread state. |
| Foreground-owned prompts | A multi-session prompt must carry session id, agent spec, and tool context. |
| Grants invisible after close | A cross-session permission ledger keeps per-session grants from vanishing. |
| One global rewind view | Each parallel session needs its own compaction marker and history slice. |
| One global status line | Mode, context, and health are per session. |
| Rows that disappear on completion | Concurrent work needs durable result records linked to parent turns. |

### n8n and Temporal

| Reuse verbatim | Why it survives in ReAssay |
|---|---|
| Event-grouped timeline | Scheduled, started, and completed steps become one duration span, so causality survives without raw rows. |
| Outcome-colored spans | Triage is immediate: completed, failed, and pending read at a glance. |
| Attempt visibility | Every attempt stays on one row with a counter; a later success never erases an earlier failure. |
| Four-level depth | Timeline, compact rows, full list, then raw record; descend from glance to audit. |
| Saved views | Named filter conditions for recurring triage. |
| Read-only detail header | Identity, times, duration, parent and child, and version in one compact block above the tabs. |
| Input and result panes | Arguments and returns side by side, always projections of recorded data. |
| Pending panel | In-flight items summarized with click-through to cause. |
| Cooperative versus forceful stop | Cancel and terminate are separate, clearly described actions. |
| Offline record inspection | A run can be exported and reopened read-only. |

| Avoid | Reason |
|---|---|
| Mutating a recorded run | A UI never edits a recorded execution; an edit produces a new version. |
| Silent retry on a saved definition | A retry binds to the exact version that ran; a spec change starts a new versioned run. |
| Drag as edit | The graph is a read-only projection of immutable IR; dragging pans and never writes back. |
| Hover-only state | Status and failures open on explicit click; a tooltip is never the only carrier. |
| Undocumented layout claims | A pattern is reused only when the reference actually documents it. |
| Terminate by default | A forceful close skips cleanup; cooperative cancel comes first, terminate is for stuck runs. |

## Constraints inherited from the references

These follow from the avoid lists above and bind the implementation.

| Constraint | Consequence for the UI |
|---|---|
| A recorded run, spec, or session is never edited in place | Every edit produces a new version and a new trace. |
| Retries bind to the version that ran | A changed spec yields a new versioned run, never a silent retry. |
| Dragging never writes back | Pan and zoom change the viewport only. |
| State is never hover-only | Every state has a visible dot plus a word. |
| Cooperative cancel before terminate | Forceful stop is a second, explicitly described action. |
| Undocumented reference behavior is not cited | A pattern enters the spec only with a source. |

## Sources

- VS Code layout regions (explorer, editor, panel, status bar): [Developing Multi-Platform Apps with Visual Studio Code](https://subscription.packtpub.com/book/programming/9781838822934/2/ch02lvl1sec06/launching-vs-code); [VS Code interface overview](https://frontend-note.benbinbin.com/article/environment/editor)
- Claude Code permission prompt and transcript shape: [Claude AI coding assistant overview](https://www.eesel.ai/blog/claude-code-overview)
- n8n canvas, node configuration panel, execution state: [n8n editor interface](https://betazeta.dev/blog/automatization-introduction/); [n8n canvas with executed nodes](https://lexogrine.com/blog/how-to-build-ai-agent-2026)
- Temporal execution detail and event history timeline: [Temporal Web UI detail and timeline](https://temporal.io/blog/how-to-protect-sensitive-data-in-a-temporal-application); [Temporal timeline view](https://learn.temporal.io/getting_started/ruby/first_program_in_ruby/)

Upstream pages can change; re-check a reference before relying on a specific behavior.
