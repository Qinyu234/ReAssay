# 03 · Interaction Specification

Scope: layout transitions, contextual behavior, state preservation, interaction flows, and the acceptance procedure. Business state is owned by the Rust core; every rule below is about presentation and must never change recorded state.

## 1. Panel roles and spatial behaviors

Four roles exist in every workspace: **Primary**, **Navigation**, **Context**, **Auxiliary**. Roles are not bound to positions; each panel carries one of four modes.

| Mode | Space | Neighbor effect | Exit |
|---|---|---|---|
| Dock | Occupies workspace area | Reduces neighbor space | Resize, collapse, overlay, promote |
| Overlay | Covers a neighbor surface | No resize of the underlying surface | Dismiss, dock |
| Promote | Takes the primary slot as a tab | Primary becomes a sibling tab, not destroyed | Close tab, demote |
| Collapse | 36px rail entry with icon and badge | Frees space | Restore last mode |

Rules:

- The primary surface receives the largest practical area in every default layout.
- An auxiliary surface may become the primary surface temporarily; the original primary stays reachable as a tab and keeps its state.
- Overlay never resizes the underlying workspace and never unmounts it.
- A panel that changes mode keeps its selection, scroll position, and drafts.

## 2. State preservation matrix

| State | Survives workspace switch | Survives panel mode change | Survives bottom expand |
|---|---|---|---|
| Current object selection | yes | yes | yes |
| Scroll position | yes | yes | yes |
| Input drafts (instruction, comment, search, line edit) | yes | yes | yes |
| Open documents and tabs | yes | yes | yes |
| Open sessions and active session | yes | yes | yes |
| Graph viewport (pan, zoom) | yes | yes | yes |
| Graph and node selection | yes | yes | yes |
| Panel mode and width | per workspace | yes | yes |
| Timeline range and selected event | yes | yes | yes |
| Dirty buffers | yes | yes | yes |

Changing spatial presentation must not change underlying business state. Any operation that changes recorded state is an explicit instruction with a trace event.

## 3. Layout transitions

| From | To | Effect | Preserved |
|---|---|---|---|
| Dock | Overlay | The surface floats above the primary region; the primary keeps its width | Everything |
| Overlay | Dock | The surface reclaims workspace area; the primary narrows | Everything |
| Dock or overlay | Promote | The surface content moves into the primary region as a tab | Selection, scroll, and drafts of both surfaces |
| Promote | Dock | The content returns to its docked position | Everything |
| Any | Collapse | The surface shrinks to a 36px rail entry with its label | Everything |
| Collapse | Dock | The surface returns at its previous width | Everything |
| Hidden | Dock | The auxiliary surface appears with its own resizer | Everything |

Layout presets apply to the active workspace only: Default, Focus (both side surfaces collapsed), Review (context as overlay), Auxiliary docked, Auxiliary promoted.

## 4. Global trace timeline

| Element | Behavior |
|---|---|
| Tracks | Session, Agent, Workflow, Tool. Concurrent sources occupy parallel tracks; the timeline is never collapsed into one sequential stream. |
| Event span | Start time plus duration; attempts remain visible after a later success. |
| Selection | Selecting an event opens its detail: identity, source, status, parent, children, and the jump action. |
| Causal links | The selected event highlights its parent and children; a link line connects them when both are in range. |
| Range navigation | Zoom in, zoom out, pan, and fit-to-range. Range and selection persist across workspace switches. |
| History controls | Step to previous event, step to next event, and replay from the selected event at a readable rate. |
| Resize | Drag handle changes height; expand sets 60%; collapse sets 28px and keeps range and selection. |

### Encoding

| Element | Encoding |
|---|---|
| Lane | Session, Agent, Workflow, Tool; each lane is toggleable |
| Row | One actor inside a lane: a session, an agent spec, a run, a tool family |
| Span | Duration event; width equals duration; fill tint equals state |
| Point | Instant event; a dot colored by state with the label to its right |
| Concurrency | Parallel rows, never one merged stream |
| Causality | Connectors for the selected event's parent and children; lineage focus dims unrelated events |
| Playhead | Replay position; step and play controls move it through events |
| A/B | Two markers plus a band; the inspector summarizes events, file effects, and approvals between them |
| Overview | Full-range brush; click or drag moves the window |

### Inspector

The inspector shows label, kind, state, lane and actor, principal, time and duration, trace id with HLC, sequence, snapshot, causal parent and children, cross-workspace targets, replay actions (set A, set B, fork from a recorded boundary), and the A to B summary.

### Timeline rules

- The timeline is never reduced to a log list; lanes and spans are the primary representation.
- Reads use the projected snapshot, never live state; a correction appends a new trace.
- The region keeps its global bottom position in every mode: resize, collapse to 28px, or expand to the workspace height.

### Cross-workspace navigation

| Target workspace | Navigation result |
|---|---|
| Edit | Opens the document tab, switches to source, scrolls to the line, and selects the range. |
| Brief | Selects the session, scrolls to the message or tool block, and highlights it; an approval event opens its card. |
| Assay | Selects the workflow, then the run and node, and centers the viewport if needed. |

Entry points: double-click an event, the inspector's open action, or a reference row in Edit. The timeline keeps its range and selection; the jump never resets the timeline.

## 5. Workspace-specific interactions

### Edit

| Interaction | Result |
|---|---|
| Select a file in the tree | Opens or activates its tab; tree selection follows the active tab. |
| Click a line | Selects the logical line; comment and reference anchors for that line highlight in Context. |
| Double-click a line | The line becomes an inline input; Enter commits to the local buffer, Esc cancels. |
| Commit a line edit | The buffer changes, the tab shows a dirty dot, and Save becomes available. |
| Save | Issues exactly one file-level `tee`; no per-character or per-line command is sent. One new trace appears in the timeline. |
| Add a comment | Anchors to the selected line range; appears in Context and as a gutter marker. |
| Resolve a comment | Marks it resolved; the anchor stays visible in a muted state. |
| Jump from a trace event | Opens the document and scrolls to the recorded location. |
| Toggle traces off | Gutter trace dots hide; comments are unaffected. |

Editing is buffer-local. A dirty marker is passive and never blocks reading.

### Brief

| Interaction | Result |
|---|---|
| Send an instruction | Appends a turn; the input draft clears only after the send is recorded. |
| Steer while a turn is active | The primary action becomes Queue steer; the active turn is not interrupted. |
| Cancel a turn | Appends a cancellation event; partial work stays visible. |
| Select a session | Conversation, cards, and relationship entry switch to that session; previous session state is retained. |
| Tool rows | Collapsed by default, always show a duration, and merge identical consecutive calls with a repeat count. |
| Continuum strip | Shows ordered context pointers with compaction boundaries and model changes; selecting one enters a read-only historical view with a banner and a return to live action. |
| Permission card: allow once | Records the authorization for the named scope; the card moves to the resolved list. |
| Permission card: allow for session | Records a session-scoped authorization; the card shows the scope it covers. |
| Permission card: deny with reason | Records the denial and the reason; the turn continues as blocked. |
| Input request card | Submits the requested value; the card resolves and the turn resumes. |
| Question card | Requires an explicit option and a confirm action; no implicit default. |
| Decision card | Accept or reject; both are recorded and visible in history. |
| Expand a blocked item | The blocking card promotes into the primary slot; the conversation stays a tab. |
| Fork | A new session appears with its parent; the source session is unchanged. |
| Compact | A new context pointer is appended to the continuum; a system row marks the boundary. |

### Assay

The primary header always states the lens, so definition and execution are never confused.

| Lens | Meaning |
|---|---|
| Workflow definition | The immutable spec and its graph |
| Workflow execution | One run projected onto that graph |
| Experiment configuration | The study protocol |
| Experiment results | Graded cells and comparison |
| Agent spec definition | A versioned spec value |

| Interaction | Result |
|---|---|
| Select a workflow | Primary shows its graph or source; the inspector shows agent spec and definition parameters. |
| Switch visual workflow and source | Preserves node selection, source line, run selection, and viewport; the same node is highlighted in both representations. |
| Select a node | The inspector shows node id, kind, source range, and step policy; its source lines highlight. |
| Click a source line | Selects the node that owns that line. |
| Select a run | The lens becomes workflow execution; node states come from that run; run control replaces spec editing. |
| Select an experiment | The inspector shows study configuration; selecting a result shows metrics and cell comparisons. |
| Pan and zoom the graph | Updates the viewport only; no recorded state changes. |
| Define a new version | A new immutable version appears in the list; existing runs are unaffected. |

In definition-only mode the graph shows no execution state.

## 6. Interactive cards

| Card kind | Content | Interaction |
|---|---|---|
| Authorization | Registered script, reversibility, approval mode, scope | Approve once, approve for the session, approve all, deny; a typed token is required for an irreversible script; an optional note is read by the agent next |
| Question | The decision the agent needs | Radio choices, submit, optional note |
| Input required | Expected snapshot mismatch | Retry, fork, or stop |
| Decision | Stale write claim takeover | Takeover with a typed token; holder and scope are shown |

Rules:

- Affirm and deny carry equal visual weight.
- An irreversible action requires a typed token.
- A resolved card collapses to a permanent one-line audit entry, never a disappearing toast, and appends one trace.
- A card is mirrored in the Context surface so a decision is reachable without leaving the conversation.

## 7. Representative flows

**F1 — Read, comment, save.** Open a file from the tree, read in source, click a line, add a comment in Context anchored to that line range, double-click a line, edit, press Enter, the dirty dot appears, Save issues one `tee`, one new trace appears in the timeline, and delta paths are recomputed against the previous snapshot.

**F2 — Unblock a session.** The ceiling Blocked chip opens Brief on the blocked session, the authorization card shows script, reversibility, approval mode, and scope, the user types the required token, chooses Approve once, the card collapses to an audit line, the session returns to running, and one trace is appended. Deny is equally weighted and needs no token.

**F3 — Inspect a running workflow.** The Runs tab selects a run, the lens becomes workflow execution, the graph shows node states, a step is clicked, the inspector shows that node's source range and policy, the attempts table keeps every attempt, switching to source highlights the same node's lines, and switching back leaves selection and viewport unchanged.

**F4 — Cross-workspace trace navigation.** A tool event is double-clicked in the timeline, Edit opens the file at the committed line, the timeline selection stays on that trace, then a workflow step event is double-clicked and Assay opens the run with that node selected.

**F5 — Layout transition without losing work.** A draft is typed in the composer, the Context surface is promoted so pending cards become the primary surface, the user returns it to dock, sets it to overlay, presses Esc, collapses it, and restores it from the rail; the draft, transcript scroll position, and selected session are unchanged, and the state bar prints the preserved values throughout.

**F6 — Two-point historical comparison.** A is set on an early event and B on a later one, the band and markers appear, the inspector summarizes events per lane, file effects, and approvals between the points, and the window can be zoomed and panned without losing the markers.

**F7 — Experiment judgement.** A study is selected, Configuration shows baseline, candidate, declared axis, repetitions, and environment, Results shows the comparison table and the cell table, and enabling a second axis makes both views warn that the comparison is descriptive only.

## 8. Interaction rules

| Rule | Statement |
|---|---|
| No silent state change | Every consequential operation is explicit and recorded. |
| No invented state | Where the contract exposes no field, the surface shows a gap note. |
| No implicit approval | Authorization requires a deliberate choice; no default option is preselected. |
| No destructive layout change | Mode changes never unmount a surface that holds work. |
| No in-place mutation of a record | A recorded run, spec, or session is never edited; an edit produces a new version. |
| No hover-only state | Status and failures open on explicit click; a tooltip is never the only carrier. |
| Cooperative before forceful | Cancel is offered before terminate; terminate exists only for stuck runs. |
| Honest gaps | Unimplemented capability is labeled, not simulated. |

## 9. Keyboard map

| Key | Action |
|---|---|
| `Ctrl+1` / `Ctrl+2` / `Ctrl+3` | Edit / Brief / Assay |
| `Ctrl+K` | Command palette |
| `Ctrl+B` | Toggle the navigation surface |
| `Ctrl+Alt+C` | Toggle the context surface |
| `Ctrl+J` | Toggle the bottom timeline |
| `Esc` | Close palette or menu; cancel an inline edit; return overlays to their dock |
| Double-click a line | Edit that line in the local buffer |
| Double-click an event | Open its workspace target |

A shortcut never changes state that the pointer cannot also change; every entry above is reachable through a visible control. A double click is detected by two clicks on the same target within 400ms, because a single click re-renders the surface and a native double-click event can be lost.

## 10. Prototype acceptance

Acceptance runs in a real browser against [`../prototype/index.html`](../prototype/index.html), using the rubric in [`.cursor/skills/ui-acceptance/SKILL.md`](../../.cursor/skills/ui-acceptance/SKILL.md). The checks below are the minimum; a failure blocks the change.

| Check | Pass criterion |
|---|---|
| Boot | Ceiling, workspace, and bottom render with no console error |
| Workspace switch | Each workspace keeps its own panel modes, selection, and drafts |
| Spatial modes | Dock, overlay, promote, and collapse behave as specified and preserve state |
| Cards | Every card kind resolves only through an explicit choice; a deny without a reason is refused |
| Timeline | Lanes stay parallel; zoom and pan stay ordered and bounded; selection survives a jump |
| Editing | A committed line edit marks the tab dirty; Save clears it and keeps the text |
| Keyboard | Every entry in the keyboard map produces its stated effect |
| Honesty | Unimplemented capability is labeled, not simulated |

## Related

[Reference analysis](00-reference-analysis.md) · [Information architecture](01-information-architecture.md) · [Wireframes](02-wireframes.md) · [Visual design](04-visual-design.md)
