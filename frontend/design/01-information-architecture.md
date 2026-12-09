# 01 · Information Architecture

Scope: the objects, relationships, actions, and states of each workspace, plus the five design questions answered per surface. Commands and page ownership come from [`../../docs/human_interface.md`](../../docs/human_interface.md); this file does not redefine them.

## Goal and anti-goal

**Goal:** one coherent desktop workbench in which a person reads and edits documents, conducts many concurrent agent sessions, and builds and inspects workflows and experiments, with a persistent temporal trace connecting all three — reusing proven interaction patterns from VS Code Workbench, Claude Code, n8n, and Temporal instead of inventing a visual language.

**Anti-goal:** not a generic AI dashboard; no oversized cards, gradients, or decorative headers; no invented product features (every action maps to an instruction already defined in [`../../docs/human_interface.md`](../../docs/human_interface.md)); no layout transition that destroys ongoing work; no interface that implies in-place mutation of a recorded run, spec, or session.

## Global objects

| Object | Meaning | Where it appears |
|---|---|---|
| Project | The working root identity shown in the Ceiling. | Ceiling, left. |
| Workspace (root set) | The active roots and mounts the current page operates on. | Ceiling selector, Edit navigation. |
| Trace event | One recorded effect with time, source track, status, and causal parent. | Bottom timeline, all workspaces. |
| Principal | Human or model actor that owns a claim, a session, or a permission. | Status readouts, permission cards. |

## Global actions

| Action | Placement | Note |
|---|---|---|
| Switch workspace (Edit / Brief / Assay) | Ceiling center | Preserves each workspace's independent state. |
| Select project / workspace root | Ceiling left | Changing the root is a recorded operation. |
| Command palette | Ceiling right | Keyboard-first entry to any instruction. |
| New session / new workflow / open document | Ceiling right, contextual | The action shown depends on the active workspace. |
| Trace search and range navigation | Bottom header | Global, not per workspace. |

## Global state vocabulary

| State | Meaning | Used by |
|---|---|---|
| running | Work in progress with recorded progress events. | Sessions, agents, workflows, tools. |
| blocked | Cannot proceed without an external decision. | Sessions, workflow nodes. |
| pending | Awaiting a human decision or an authorization. | Permission cards, experiment cells. |
| completed | Terminal success. | All sources. |
| failed | Terminal failure, with attempts preserved. | All sources. |
| authorized | A permission was granted for a named scope. | Permission cards, tool activity. |

## Edit — document workbench

| Question | Answer |
|---|---|
| **What** | A document inside a workspace root: path, logical lines, and its recorded revisions. |
| **Why** | Read and edit professional documents comfortably, and navigate to the exact location an event refers to. |
| **Where** | Document, its position in the tree, and the review material attached to specific locations. |
| **How** | Select a file, read or edit in the buffer, save once at file level; comments and trace references anchor to logical lines. |
| **Priority** | The document takes the largest area; tree, comments, and references stay narrow. |

| Object | Actions | States |
|---|---|---|
| File / directory | select, open, reveal in tree, open in new tab | clean, modified, missing |
| Document tab | activate, close, close others | clean, dirty |
| Document location | jump to line, select range, add comment | — |
| Comment / annotation | add, resolve, reopen, jump to anchor | open, resolved |
| Trace reference | jump from an event to the location | — |

## Brief — session workbench

| Question | Answer |
|---|---|
| **What** | A session: a continuous series of contexts with one pinned agent spec and a registered permission set. |
| **Why** | Communicate with and orchestrate multiple concurrent sessions without losing track of blocked or pending work. |
| **Where** | The active conversation, the session's status and relationships, and the cards that require a decision. |
| **How** | Send instructions, watch tool activity and status transitions, answer cards, and trace across sessions. |
| **Priority** | The conversation and instruction input stay primary; cards interrupt only when a decision is required. |

| Object | Actions | States |
|---|---|---|
| Session | select, create, archive, fork, grep, trace | running, blocked, pending, completed, failed |
| Message / turn | read, retry, cancel, steer, compact | streaming, settled, cancelled, failed |
| Tool activity | inspect, jump to its trace event | running, authorized, completed, failed |
| Permission card | allow once, allow for session, deny with reason | pending, authorized, denied |
| Input request card | provide the requested input | pending, answered |
| Question card | choose an option, confirm | pending, answered |
| Decision card | accept, reject | pending, accepted, rejected |
| Session relationship | inspect parent, child, and fork links | — |

## Assay — workflow and experiment workbench

| Question | Answer |
|---|---|
| **What** | A workflow definition, its executions, and the experiments that compare recorded runs. |
| **Why** | Build workflows, inspect executions, and analyze experiments without confusing definition, execution, and result. |
| **Where** | The graph or source of the workflow, the selected object's parameters, and the execution or experiment record. |
| **How** | Select a workflow, switch between visual and source representation, select a node or an execution, and read the adapted context. |
| **Priority** | The workflow representation is primary; the context surface adapts to whatever is selected. |

| Object | Actions | States |
|---|---|---|
| Workflow definition | select, view graph, view source, define a new version | draft, defined, archived |
| Workflow node | select, inspect parameters, inspect execution state | idle, running, blocked, pending, completed, failed |
| Agent spec | inspect preset, model spec, auth seed, instructions, interfaces | pinned, superseded |
| Workflow execution | select, inspect attempts, inspect artifacts, fork, cancel | running, blocked, completed, failed |
| Experiment study | select, inspect assignments, run cells, grade | defined, running, completed |
| Experiment result | compare cells, inspect metrics | pending, graded, failed |

## Distinctions the interface must keep visible

| Pair | Rule |
|---|---|
| Workflow definition vs workflow execution | A definition is immutable and versioned; an execution is a recorded run of one version. |
| Experiment configuration vs experiment result | Configuration is edited in the study and committed; results are projections of recorded cells. |
| Human decision vs model action | A card is a human decision point; tool activity is a model action. Never merge the two. |
| Authorization vs completion | Authorized means permission was granted; it does not mean the operation succeeded. |

## Object to surface mapping

The object set is fixed by [`../../docs/README.md`](../../docs/README.md); the interface adds no seventh object.

| Object | Interface representation | Owner workspace |
|---|---|---|
| `workspace` | Mount rows with snapshot time and an explicit refresh | Edit |
| `filesystem` | Document tabs, numbered logical lines, buffer state | Edit |
| `context` | Continuum strip, transcript rows, window meter | Brief |
| `session` | Session row, conversation, spec and permission inspectors | Brief |
| `agent_spec` | Spec chip, spec inspector, spec list | Brief, Assay |
| `workflow` | Workflow card, graph projection, source and configuration | Assay |
| workflow run | Run row, run header, attempts table, node states | Assay |
| `experiment` | Study configuration and results | Assay |
| `trace` | Global bottom timeline and event inspector | All |

## Relationships that must stay visible

- session to contexts, by pointer and never by copy, down to messages and tool calls
- session to its pinned `agent_spec` version, which is immutable; a change requires a fork or a new session
- session to permission seed to write claims, with holder, scope, and stale state
- workflow spec to runs to steps to attempts to artifacts
- study to cells, one run per cell, to oracle metrics, to comparison
- trace to snapshot; event to parent event; event to its workspace target

## Actions and their instructions

Every action in the interface lowers to an instruction already defined in [`../../docs/human_interface.md`](../../docs/human_interface.md). The interface adds no command surface of its own.

| Surface action | Instruction |
|---|---|
| Open or read a document | `cat` |
| Save a document | One file-level `tee` |
| Revert | Recorded compensation, an inverse batch |
| Send or queue steer | `session.send`, `session.steer` |
| Cancel, retry, compact, fork, set model, archive | `session.cancel`, `retry`, `compact`, `fork`, `set_model`, `archive` |
| Approve once, for the session, or all; deny | Approval mode of a registered script under `authority` |
| Take over a write claim | `authority.takeover_write` |
| Define a new workflow version | `workflow.define` |
| Start, cancel, signal, fork, or archive a run | `workflow.start`, `cancel`, `signal`, `fork`, `archive` |
| Run pending cells, grade, compare | `experiment.run`, `grade`, `compare` |
| Refresh a mount snapshot | `workspace.refresh` |

## Not designed and open questions

| Item | Status |
|---|---|
| Multi-device synchronization, replication, cross-device locking | Out of scope in `docs/`. |
| Multiplayer presence | The object model admits several principals; presence indicators are not specified. |
| Lock granularity and lease duration for write claims | Drafted in [`../../docs/concurrency.md`](../../docs/concurrency.md); the interface shows holder, scope, and staleness only. |
| Saved views for the timeline | A Temporal pattern; not justified by a ReAssay need yet. |
| Full JSON offline inspection of a run | A Temporal pattern; deferred until an audit need appears. |
| Auxiliary role docked beside rather than below the primary | Position is contextual; no fixed rule yet. |

## Related

[Reference analysis](00-reference-analysis.md) · [Wireframes](02-wireframes.md) · [Interaction specification](03-interaction-spec.md) · [Visual design](04-visual-design.md)
