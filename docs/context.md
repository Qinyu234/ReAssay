# `context`

Standard shape: **Definition → Necessity → Supported → Basic / minimum units & syntax**.

Reference: [`reference/README.md`](reference/README.md). Upstream captures: [`reference/upstream/`](reference/upstream/).

## Definition

`context` is the **model context**, with three related but distinct parts: the **instantaneous model-facing context window** (exact token payload for the next model call), an **append-only context stream** (turns, tool calls/results, compaction, forks, and session transitions), and a **session pointer** (active stream, wait state, preset, authority-relevant state references). Only part of the stream fits in the window. If `context` is used narrowly, it means model-visible messages; in this kernel messages/tool events are part of `context`, while instructions, tool definitions, attachments/references, injected material, model/preset selection, and exact supplied payload complete the model input. `context` is not file/effect rollback and not long-term memory; durable reversible effects and snapshots live in [`history.md`](history.md), while facts that must outlive compaction are explicitly retained or referenced rather than assumed remembered.

## Necessity

Autoregressive models only see the token window they are given. The runtime therefore needs one explicit place to assemble that window, append turns and tool results, and compact or branch it without pretending the model remembers anything outside it.

**Full inspection:** `human_interface` can expand what was supplied, injected, accepted, rewritten, returned, rejected, omitted, compacted, summarized, truncated, unavailable, or redacted. Context + preset + canonical effect records preserve recorded references needed for inspection; display-only abbreviation must not claim completeness, alter model-visible content, or invent hidden reasoning. Gaps state what is hidden + why + source + recoverability, and redactions reveal kind/reason/scope, not secret content.

## Supported

| Family | Supported examples (upstream) |
|---|---|
| Turn / transcript | Pi `AgentMessage` roles (user/assistant/toolResult); session JSONL entries |
| Tool call events | Pi `toolCall` / tool results; OpenAI function-calling shapes (stored here, accepted via `model_actuation`) |
| Process output | Long stdout/stderr spilled to a CAS blob and referenced; live streaming stays a client concern, and the window keeps a summary and a pointer (candidate) |
| Send / stream | Pi `prompt` / stream deltas; provider completion APIs |
| Compact | Pi `/compact` and auto-compaction (summary entry, keep recent); composed from the six instructions |
| Session pointer | Pi SessionManager active leaf; resume/continue/fork/clone UX |
| Preset / model | System prompt, tool definitions, thinking level; edit lowering adapters |
| Steer | Pi `steer` / `followUp` while a run is live |
| Observability grouping | Langfuse "session" — reference only; not our durable write pointer |
| Delegate | Child session / subagent (vertical tree) |

**Not compatible by design:** context as a rollback or diff store; a hidden long-term memory inside `context`; an inter-agent chat mesh or hidden IPC; silent auto-retry of interrupted sends; treating ignore or instruction files as this object (discovery belongs to `workspace`).

## Basic / minimum units & syntax

**Units:** **context** → **session** → **preset** → **reservation**.

| Unit | Role |
|---|---|
| **context** | Append-only event sequence (`context_id`, `seq`) |
| **session** | Durable pointer: active context, wait state, turn; chains epochs across compacts |
| **preset** | Immutable system prompt, tool definitions, and edit lowering |
| **reservation** | Claim on `(context_id, seq)` before a network `send` |

**Instructions (the complete set): `create`, `append`, `read`, `grep`, `send`, `archive`.** There is no seventh instruction. Session state changes (active context pointer, wait state, preset id) are recorded state transitions, not context instructions.

| Usage | Meaning |
|---|---|
| `context.create <preset_id> [--parent <ctx> --prefix-seq N]` | New stream; optional compact or fork lineage |
| `context.append <ctx> <expected_seq> <role> <blocks...> [--ref path#range...] [--snap-ref id...]` | Append events; fail closed on sequence |
| `context.read <ctx> [--from N] [--to N] [--cursor c] [--limit N]` | Page events |
| `context.grep <ctx> <pattern>` | RE2 search over events |
| `context.send <ctx> <expected_seq> <model_spec> <idempotency_key>` | Reserve, then egress |
| `context.archive <ctx>` | Seal the stream |

### Composed processes

`compact` is a process, not an instruction. The standard recipe:

1. `append` a compact request, with any human instructions, on the old context;
2. `send`, then wait for the reply;
3. `append` the reply on the old context;
4. `archive` the old context;
5. `create` the new context (`--parent`, `--prefix-seq`, preset);
6. `append` the preset preamble and the current authority and execution state;
7. `append` the compacted summary;
8. continue `append` on the new context.

Preset switches, forks, and session resume follow the same pattern: compose `create`, `append`, and `archive`. Do not add a dedicated instruction when a composition is enough.

**Session state (recorded, not context instructions):** the session records the active context id, the wait state, and the preset id. These are state transitions of the session, not a seventh instruction:

| Usage | Meaning |
|---|---|
| `session.bind_preset <session_id> <preset_id>` | Point the session at an immutable preset |
| `session.wait <session_id> <Ready\|WaitingTool\|WaitingHuman\|Stopped>` | Record a wait-state transition |
| `runtime.spawn_child <parent_session_id> <preset_id> [--attenuate permission]` | Vertical tree; scope follows [`authority.md`](authority.md) |

**Syntax:** sequencing is `(context_id, expected_seq)` — fail closed on conflict. `compact` runs only at a clean `Ready` boundary, with no open tool span or send. Opaque provider blocks replay only when the origin tag matches. A stopped parent cascades to children; resume needs an explicit human action. No inter-agent IPC mesh and no hidden memory store; discovery and handoff are candidates in [`reference/capability_inventory.md`](reference/capability_inventory.md).
