# `human_interface`

One of the `6+3+2` interaction surfaces. Human workbench — not model actuation ([`model_actuation.md`](model_actuation.md)). Human intent, inspection, approval, steering, recovery, app/root lifecycle, and review are separate from accepted model calls; both lower to the same six objects.

## Definition

The human workbench: the places, operations, and interaction rules through which a person reads, edits, steers, approves, recovers, and runs flows. The host human is the `root` principal ([`authority.md`](authority.md)).

## Necessity

Models actuate; humans inspect, judge, and authorize. Without an explicit human surface, chrome invents silent behavior such as fake undo, hidden commands, or batchable destruction.

## Posture

**Read-first**: inspection is the default, not a restriction on writing. The workbench keeps a clean, traditional IDE — character-, line-, and file-grain edit and save — without a plugin ecosystem. Edit and save are frontend interactions; the backend computes the resulting filesystem state, history snapshots, diffs, and HLC in real time. The frontend never keeps its own history and never merges on its own.

## Full visibility and expandable inspection

**Full visibility is a core requirement.** What the model is doing, and the decision-relevant information it receives or produces, needs clearly expandable inspection, not an opaque spinner or prose-only summary. Collapsed views may compress; expanded views show full recorded content or explicit gaps. Full visibility does not mean hidden chain-of-thought: expose recorded/exposed reasoning or rationale when supplied, and never invent or claim access to private model reasoning.

Expandable inspection covers, when recorded and applicable:

- **Activity + correlation:** phase/status, current model/tool/step, attempts, timing, errors, source/provenance/actor, `trace_id`, `span_id`, `parent_span_id`, `context_id`, `seq`, `snap_id`, `hlc`, session/run/step ids, retry/cancellation state.
- **Model + context:** provider/model or `preset`; system/developer/user/injected instructions; messages + tool definitions + attachments/references; exact model-facing context; project/session instructions; omitted, compacted, summarized, or truncated material and why; constraints, budgets, cancellation, stop conditions.
- **Authority + effects:** accepted and rejected calls; call names; original + rewritten args; cwd/destination; effect class + reversibility; required grants; grant matching, authorization, confirmation; checks + denials; ownership + scope + sandbox + root/mount boundaries; irreversible markers; external changes; stale-anchor failures.
- **Calls + outputs:** tool calls + results + errors + truncation; artifacts/diffs/references; output mapping; model outputs; human-gate inputs/outputs; compensation/rollback; result references; terminal status.
- **Gaps:** unrecorded, unavailable, omitted, truncated, redacted, or blocked facts. State what is hidden + why + source + recoverability; redactions reveal kind/reason/scope, not secret content. Never present summaries or placeholders as complete source, and never silently fill gaps.

## Gravity overview

| Side | Primary objects | Role |
|---|---|---|
| Model | `filesystem`, `history`, `workflow` | acts, explores, retries, orchestrates |
| Human | `workspace`, `context`, `experiment` | sets the ground, directs attention, judges |

This is an overview of current gravity, not a wall. Under `taste + model + scaffold`, a stronger model can actuate all six objects and progressively erode human taste. What the human `root` keeps is cross-cutting: `authority`, `concurrency`, and rollback through `history` plus `trace`.

## Surfaces (UI design)

The current three-surface workbench is the baseline. Keep its information architecture; do not redesign it for a rewrite.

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
| Approvals | Approve or deny concrete operations; choose only grants offered by [`authority.md`](authority.md); reversible exec uses scoped `allow` / `ask` / `deny`; irreversible exec uses `open` / `authorized` / `once` / `session` / `all`; concrete arguments and any required confirmation must match |
| Shared | Palette commands; follow head or scrub HLC; switch theme |

## Interaction logic

1. **Projection only** — the UI shows server facts keyed by `(snap_id, hlc)` or `(context_id, seq)`. No private history math in the browser; an edit is sent to the backend, which computes state and snapshots immediately. Collapsed rendering may abbreviate only with expandable access; omissions/redactions are shown honestly.
2. **Concrete over prose** — approval cards show the rewritten argv, cwd, destination, effect class, reversibility, and what cannot be undone. They remain expandable into the same recorded inputs, checks, constraints, provenance, outputs/errors, correlation, and authorization facts.
3. **Permission boundaries** — read/write/exec rules, grant matching, and irreversible authorization follow [`authority.md`](authority.md); ordering follows [`concurrency.md`](concurrency.md); displayed facts follow [`traceability.md`](traceability.md). A plan or turn approval is not blanket irreversible authorization; broader recurrence exists only in an explicitly chosen authority grant.
4. **External edits are facts** — a human save or an external tool change on a live mount is observed as drift and attributed. The runtime never overwrites it silently, and the model's stale claim fails closed.
5. **Review is acceptance, not authorization** — keep/undo reviews recorded reversible effects after the fact. Undo appends a restore. Irreversible effects are shown as already happened and are excluded from any accept-all set.
6. **Streaming** — tool cards keep duration; token buffers Hold → Compare → Flag (no eager discard of unverified tokens); streamed and buffered output remains expandable, not an opaque spinner.
7. **Recovery honesty** — rewind and fork call `history`; crossing an irreversible marker asks; no fake undo or fake `reexec` in chrome.
8. **Compact** — offer it only at a clean boundary and only when the product can do it honestly; otherwise show it as unavailable, not as a decorative control.

## Allocation (support split)

| Concern | Human interface owns | Defers to |
|---|---|---|
| Layout, routes, labels, habit chrome | Yes | — |
| What may be clicked or approved | Surfaces and ops above | — |
| Permission UX | Read/write/exec boundary, grant tiers, and irreversible confirmation | [`authority.md`](authority.md); [`model_actuation.md`](model_actuation.md) for call enforcement |
| Model call schema | No | [`model_actuation.md`](model_actuation.md) |
| Host-tree atoms | No | [`filesystem.md`](filesystem.md) |
| Mounts and toolchains | Navigate and arrange only | [`workspace.md`](workspace.md) |
| Transcript durability | Display and steer | [`session.md`](session.md) |
| Snap, rewind, fork truth | Controls that call it | [`history.md`](history.md) |
| Multi-step and evaluation semantics | Flow views | [`workflow.md`](workflow.md), [`experiment.md`](experiment.md) |
| Event projection | Scrubber and cards | [`traceability.md`](traceability.md) |

## Optional design inspiration (not a requirement)

**OpenUI** is an optional external reference for constrained generated UI inside an existing surface, not a fourth workbench or a new kernel object. A generated component tree may choose from registered components; it is not trusted merely because it rendered. User actions still route through `human_interface` or [`model_actuation.md`](model_actuation.md), concrete content comes from recorded state, and effects retain [`authority.md`](authority.md), [`concurrency.md`](concurrency.md), and [`traceability.md`](traceability.md). Frontend/component-library inspiration never creates hidden side effects, silent apply, or a separate source of truth. See [`reference/capability_inventory.md`](reference/capability_inventory.md) for source-checked inspiration; adoption is not implied.

## Basic units & syntax

**Units:** **place** → **view** → **action** → **confirmation**.

**Syntax (interaction):** habit-compatible verbs and shortcuts; concrete command text in approvals; irreversible confirmation matches the concrete operation text and rejects shortcut tokens.
