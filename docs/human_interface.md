# `human_interface`

One of the `6+3+2` interaction surfaces: the human workbench, distinct from model actuation ([`model_actuation.md`](model_actuation.md)). Human intent, inspection, approval, steering, recovery, app/root lifecycle, and review are separate from accepted model calls; both lower to the same six objects.

## Definition

The human workbench: the places, operations, and interaction rules through which a person reads, edits, steers, approves, recovers, and runs flows. The host human is the `root` principal ([`authority.md`](authority.md)).

## Necessity

Models actuate; humans inspect, judge, and authorize. Without an explicit human surface, chrome invents silent behavior such as fake undo, hidden commands, or batchable destruction.

## Posture

**Read-first:** inspection is the default, not a restriction on writing. The workbench is a clean, traditional IDE — character-, line-, and file-grain edit and save — without a plugin ecosystem. Edit and save are frontend interactions; the backend computes the resulting filesystem state, history snapshots, diffs, and HLC in real time. The frontend never keeps its own history and never merges on its own.

## Full visibility and expandable inspection

**Full visibility is a core requirement.** What the model is doing, and the decision-relevant information it receives or produces, needs clearly expandable inspection, not an opaque spinner or prose-only summary. Collapsed views may compress; expanded views show full recorded content or explicit gaps. Full visibility does not mean hidden chain-of-thought: expose recorded or supplied reasoning when available and never invent or claim access to private model reasoning.

Expandable inspection covers, when recorded and applicable:

- **Activity and correlation:** phase/status, current model/tool/step, attempts, timing, errors, source/provenance/actor, `trace_id`, `span_id`, `parent_span_id`, `context_id`, `seq`, `snap_id`, `hlc`, session/run/step ids, retry/cancellation state.
- **Model and context:** provider/model or `preset`; system/developer/user/injected instructions; messages, tool definitions, attachments, and references; exact model-facing context; project/session instructions; omitted, compacted, summarized, or truncated material and why; constraints, budgets, cancellation, stop conditions.
- **Authority and effects:** accepted and rejected calls; call names; original and rewritten args; cwd/destination; effect class and reversibility; required grants; grant matching, authorization, confirmation; checks and denials; ownership, scope, sandbox, and root/mount boundaries; irreversible markers; external changes; stale-anchor failures.
- **Calls and outputs:** tool calls, results, errors, and truncation; artifacts, diffs, and references; output mapping; model outputs; human-gate inputs and outputs; compensation/rollback; result references; terminal status.
- **Gaps:** unrecorded, unavailable, omitted, truncated, redacted, or blocked facts. State what is hidden, why, the source, and recoverability; redactions reveal kind/reason/scope, not secret content. Never present summaries or placeholders as complete source, and never silently fill gaps.

## Gravity overview

The model's gravity is `filesystem`, `history`, and `workflow` — it acts, explores, retries, and orchestrates; the human's is `workspace`, `context`, and `experiment` — setting the ground, directing attention, and judging. This is current gravity, not a wall: under `taste + model + scaffold`, a stronger model can actuate all six objects and progressively erode human taste. What the human `root` keeps is cross-cutting: `authority`, `concurrency`, and rollback through `history` plus `trace`.

## Surfaces (UI design)

The current three-surface workbench is the baseline. Keep its information architecture; do not redesign it for a rewrite. The session transcript is one streaming flow with three row alignments — model left, tool center, human right — appending vertically at natural height, with no truncation, fixed height, or hidden overflow.

| Surface | Route (pinned) | Job |
|---|---|---|
| **1. Read / IDE** | `/`, `/w/files` | Files, tree, source/rendered, edit and save, diffs, scrub on file or workspace |
| **2. Agent / Session** | `/s/:id` | Transcript, steer, tool cards, approvals dock, compact honesty |
| **3. Flow** | `/workflow`, `/experiment` | Multi-step runs, compare lanes, optional gated promotion |
| **Secondary** | `/tree`, `/approvals` | Global time tree; approval queue |
| **Shell chrome** | all | Activity rail, command palette (`Cmd/Ctrl+K`), status, bottom time scrubber, theme |

## Executable operations (by surface)

| Surface | Human can |
|---|---|
| Read / IDE | Open app; join app; open roots/files; leave or switch app/root; toggle source/rendered; edit and save at character, line, or file grain; inspect diff; set scrub scope global/file; close tabs |
| Agent / Session | Send; steer; queue and take back; cancel in-flight; open fork, rewind, approvals, and compact; select provider/model/`thinking_effort` when exposed |
| Flow | Start and inspect workflow runs; open experiment compare; request promotion (never a silent apply) |
| Approvals | Approve or deny concrete operations; choose only grants offered by [`authority.md`](authority.md); reversible exec uses scoped `allow` / `ask` / `deny`, irreversible exec uses `open` / `authorized` / `once` / `session` / `all`; concrete arguments and any required confirmation must match |
| Shared | Palette commands; follow head or scrub HLC; switch theme |

## Interaction logic

1. **Projection only** — the UI shows server facts keyed by `(snap_id, hlc)` or `(context_id, seq)`. No private history math in the browser; an edit is sent to the backend, which computes state and snapshots immediately. Collapsed rendering may abbreviate only with expandable access.
2. **Concrete over prose** — approval cards show the rewritten argv, cwd, destination, effect class, reversibility, and what cannot be undone, and expand into the same recorded inputs, checks, constraints, provenance, outputs/errors, correlation, and authorization facts.
3. **Permission boundaries** — read/write/exec rules, grant matching, and irreversible authorization follow [`authority.md`](authority.md); ordering follows [`concurrency.md`](concurrency.md); displayed facts follow [`traceability.md`](traceability.md). A plan or turn approval is not blanket irreversible authorization; broader recurrence exists only in an explicitly chosen authority grant.
4. **External edits are facts** — a human save or external tool change on a live mount is observed as drift and attributed. The runtime never overwrites it silently, and the model's stale claim fails closed.
5. **Review is acceptance, not authorization** — keep/undo reviews recorded reversible effects after the fact; undo appends a restore. Irreversible effects are shown as already happened and are excluded from any accept-all set.
6. **Streaming** — tool cards keep duration; token buffers Hold → Compare → Flag (no eager discard of unverified tokens); streamed and buffered output stays expandable, not an opaque spinner.
7. **Recovery honesty** — rewind and fork call `history`; crossing an irreversible marker asks; no fake undo or fake `reexec` in chrome.
8. **Compact** — offer it only at a clean boundary and only when the product can do it honestly; otherwise show it as unavailable, not as a decorative control.

## Allocation (support split)

`human_interface` owns layout, routes, labels, habit chrome, and what may be clicked or approved. It owns permission UX — read/write/exec boundary, grant tiers, and irreversible confirmation — but defers call enforcement to [`authority.md`](authority.md) and [`model_actuation.md`](model_actuation.md). It never owns object internals (call schema, host-tree atoms, mounts, toolchains), only navigating and arranging mounts, deferring to [`model_actuation.md`](model_actuation.md), [`filesystem.md`](filesystem.md), and [`workspace.md`](workspace.md). Transcript durability is displayed and steered but owned by [`session.md`](session.md); snap, rewind, and fork truth are controls over [`history.md`](history.md); multi-step and evaluation semantics are flow views over [`workflow.md`](workflow.md) and [`experiment.md`](experiment.md); event projection is the scrubber and cards over [`traceability.md`](traceability.md).

## Optional design inspiration (not a requirement)

External component references are optional inspiration, not a fourth workbench or kernel object. Any generated component tree is untrusted merely because it rendered; actions still route through `human_interface` or [`model_actuation.md`](model_actuation.md), content comes from recorded state, and effects keep [`authority.md`](authority.md), [`concurrency.md`](concurrency.md), and [`traceability.md`](traceability.md). See [`reference/capability_inventory.md`](reference/capability_inventory.md); adoption is not implied.

## Basic units & syntax

**Units:** **place** → **view** → **action** → **confirmation**.

**Syntax (interaction):** habit-compatible verbs and shortcuts; concrete command text in approvals; irreversible confirmation matches the concrete operation text and rejects shortcut tokens.
