# `context`

Standard shape: **Definition → Necessity → Supported → Basic / minimum units & syntax**.

Reference: [`reference/README.md`](reference/README.md). Upstream captures: [`reference/upstream/`](reference/upstream/).

## Definition

`context` is the **model context**, with three related but distinct parts: the **instantaneous model-facing context window** (exact token payload for the next model call), an **append-only context stream** (turns, tool calls/results, compaction, forks, and session transitions), and a **session pointer list** (context connections + active stream + optional references; session streaming + authority state; wait + turn; preset + correlation + permission references). Only part of the stream fits in the window. If `context` is used narrowly, it means model-visible messages; in this kernel messages/tool events are part of `context`, while instructions, tool definitions, attachments/references, injected material, model/preset selection, and exact supplied payload complete the model input. `context` is not file/effect rollback and not long-term memory; durable reversible effects and snapshots live in [`history.md`](history.md), while facts that must outlive compaction are explicitly retained or referenced rather than assumed remembered.

**What `context` holds:** it is the shared object/material addressed by all six atomic capabilities, but only `context` itself owns the model-facing stream + window. It is not an extra execution primitive. Facts, references, events, and results recorded here do not create permission or external reversibility.

**`session`, human-facing `context`.** A `session` is a human-facing connection + recorded **pointer list** over `context`. Its pointers address context streams + epochs, event ranges + active leaves, snapshots, fork + compact parents, memory + session-state references, or other recorded references; pointers point to context, not replace it. A session can list/point to multiple contexts, with one active context pointer per send plus additional read/injected references; it chains epochs across compacts, while one context can be referenced by many sessions. As `file` relates to `filesystem`, `session` relates to `context`; `session` is not a seventh kernel object and `session` is not a safe rename for `context`. `session` normally auto-passes recorded session/context ids, preset id, scoped authority references, active turn/correlation ids, and current authority/execution-state references; runtime secrets are not model-visible. It does not widen permission. `provider`, `mode`, and `thinking_effort`, when exposed, are per-call/send choices that can change; changes are recorded + validated + inspected and do not change context identity or permission. If `context` renaming is considered, prefer `model_context`, `context_stream`, or `session_context` with alias migration; `session` already names the outer human-facing connection + pointer list.

**Streaming + authority.** Session-level streaming carries model, human, tool, status, error, and inspection output; what reaches canonical `context` must be recorded + inspected, and no stream side channel or silent effect is implied. `authority` evaluates **session as principal + permission object**: session identity, scope, grants + inheritance + attenuation, operation matching, required confirmation, provenance + correlation, active-use + conflict, revocation, and effect-commit recheck. Context pointers/event ids + list membership do not themselves grant read/write/exec/irreversible permission; child sessions derive `child = parent ∩ request`.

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
| Compact | `context.compact [instructions]`, Pi `/compact`, auto-compaction; summary + provenance retained; originals retained in `history`; memory handoff + new-session append |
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
| **session** | Human-facing list of connections + pointers to contexts; session-level streaming; authority object; active context + additional references; wait + turn; preset + correlation + permission state; chains epochs across compacts |
| **preset** | Immutable system prompt, tool definitions, and edit lowering |
| **reservation** | Claim on `(context_id, seq)` before a network `send` |

**Instructions (the complete set): `create`, `append`, `read`, `grep`, `send`, `archive`, `compact`.** There is no additional instruction. Session state changes (active context pointer, wait state, preset id, provider/mode/thinking selection, session + correlation ids, authority references) are recorded state transitions, not separate context instructions.

| Usage | Meaning |
|---|---|
| `context.create <preset_id> [--parent <ctx> --prefix-seq N]` | New stream; optional compacted or forked lineage |
| `context.append <ctx> <expected_seq> <role> <blocks...> [--ref path#range...] [--snap-ref id...]` | Append events; fail closed on sequence |
| `context.read <ctx> [--from N] [--to N] [--cursor c] [--limit N]` | Page events |
| `context.grep <ctx> <pattern>` | RE2 search over events |
| `context.send <ctx> <expected_seq> <model_spec> <idempotency_key>` | Reserve, then egress |
| `context.archive <ctx>` | Seal the stream |
| `context.compact [instructions...]` | Compact at a clean `Ready` boundary; append + retain source + result; memory handoff for next session |

### `context.compact` + session handoff

`context.compact [instructions...]` **is an instruction**, not a pipeline. It runs only at a clean `Ready` boundary, with no open tool span or send. `instructions` are optional human guidance for what to retain, omit, emphasize, or restructure. The instruction, source references, result, omissions, and provenance are recorded; originals remain append-only in `history` + canonical context records. A compacted summary changes what can fit in the next model-facing window; it does not rewrite past events or claim perfect recall.

**Concrete `context.compact`.** On compact, old + new context remain recorded; source + compact result are appended; previous result + retained facts + references are written to memory; session's pointer list can retain/link old context + add/select new context + memory refs; preset + injected + current safe state are added; streaming + permission object remain session-level. This concrete case works without renaming `context`, but does not by itself settle whether `session` would be a better name for `context`.

1. Record + send the `context.compact` instruction on the old context.
2. Wait for the compact result, append it on the old context, and write the previous round's compacted result + explicitly retained facts + source/provenance references to the **memory system**; no hidden memory write or absolute retention is implied.
3. `session.create` / `session create` with a **preset** starts a new session: session setup applies preset preamble + injected instructions + current authority + execution-state references + auto-passed ids/references, then **appends the previous round's compact result from memory automatically**. It preserves consistent behavior without a separate `compact` pipeline.
4. Continue appending on the new session. `archive` may seal an old context when no further events are wanted; it is not required merely to compact. Preset switches, forks, and resume use recorded `create` / `append` / `archive` + session transitions; no extra pipeline syntax.

**Session state (recorded, not context instructions):** session records active context id, wait state, preset id, session/context + authority correlation ids, current provider/mode/thinking selection when exposed, and permission references. `session.bind_preset`, `session.wait`, `session.create`, and `runtime.spawn_child`, when exposed, are recorded state transitions/operations, not context instructions; `runtime.spawn_child` scope follows [`authority.md`](authority.md).

| Usage | Meaning |
|---|---|
| `session.create <preset_id>` | Human-facing session with preset; auto-append previous round's compact result from memory + inject current safe state; no permission widening |
| `session.bind_preset <session_id> <preset_id>` | Point the session at a permitted preset; recorded, revalidated switch |
| `session.wait <session_id> <Ready\|WaitingTool\|WaitingHuman\|Stopped>` | Record a wait-state transition |
| `runtime.spawn_child <parent_session_id> <preset_id> [--attenuate permission]` | Vertical tree; `child = parent ∩ request` |

**Syntax:** sequencing is `(context_id, expected_seq)` — fail closed on conflict. Opaque provider blocks replay only when the origin tag matches. A stopped parent cascades to children; resume needs an explicit human action. Memory is explicit, attributed, and recoverable where recorded; it is not hidden chain-of-thought, silent authority retention, or assumed external retention. No inter-agent IPC mesh; discovery + handoff candidates are in [`reference/capability_inventory.md`](reference/capability_inventory.md).
