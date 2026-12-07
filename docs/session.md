# `session`

Standard shape: **Definition → Necessity → Supported → Basic / minimum units & syntax**.

Reference: [`reference/README.md`](reference/README.md). Upstream captures: [`reference/upstream/`](reference/upstream/).

## Definition

**Analogy, not merger.** `session` is to `workspace` what `context` is to `filesystem`, without strict identity:

- `session` ~ `workspace`: human-facing working scope + recorded connections/references + session-level state; `workspace` still owns roots, mounts, discovery, app/toolchain arrangement.
- `context` ~ `filesystem`: `context` carries model-facing recorded events + instantaneous exact window; `filesystem` carries real bytes + recorded path mutations.
- Neither `session` nor `context` grants read/write/exec permission, hidden side channels, or external reversibility.

The **document rename** `docs/session.md` does not rename object `context`, merge `session` + `context`, rename `workspace`, or alter `filesystem`. `session` remains a separate object, not a seventh kernel object.

`context` is the **model context**, with three related but distinct parts: the **instantaneous model-facing context window** (exact token payload for the next model call), an **append-only context stream** (turns, tool calls/results, compaction, forks, and session transitions), and a **session pointer list** (context connections + active stream + optional references; session streaming + authority state; wait + turn; preset + correlation + permission references). Only part of the stream fits in the window. If `context` is used narrowly, it means model-visible messages; in this kernel messages/tool events are part of `context`, while instructions, tool definitions, attachments/references, injected material, model/preset selection, and exact supplied payload complete the model input. `context` is not file/effect rollback and not long-term memory; durable reversible effects and snapshots live in [`history.md`](history.md), while facts that must outlive compaction are explicitly retained or referenced rather than assumed remembered.

**What `context` holds:** it is the shared object/material addressed by all six atomic capabilities, but only `context` itself owns the model-facing stream + window. It is not an extra execution primitive. Facts, references, events, and results recorded here do not create permission or external reversibility.

**`session`, human-facing stream + references + session-level control.** `session` is human-visible streaming + readable + searchable context **for human eyes**, not model-facing `context`. It includes model / human / tool / status / error / inspection output not currently sent to model; human session length limits are separate from stricter model context limits. In its index role, `session` is a recorded **folder/directory-style pointer list** over `context`; it can list/point to context streams + epochs + event ranges + active leaves + snapshots + compact parents + memory + session-state references + other recorded references. Only the document filename changed; `session` + `context` concepts are not renames or merges; `session` is not a seventh object. No session rewind; context restoration, if separately invoked, belongs to [`history.md`](history.md).

**Session checklist:** `create`, `append`, `read`, `grep`, `glob`, `archive`. Session `append` adds session event + reference/pointer entries, not `context.append`; session `grep` searches session output; session `glob` matches session/reference + event names + pointers; session `read` + streaming read output; **`session.archive`** prunes display + tears down session + reclaims session permissions; it does not mean `context.archive`. `session.compact`, optional `session.fork` / `session.resume` / `session.close`, session-state transitions, and session-level configuration changes are separate. **Context checklist:** `create`, `append`, `read`, `grep`, `archive`. Context versions target short-lived event stream; context `append` adds events; **`context.archive`** seals stream; context `grep` searches event content. `glob` belongs to session; `archive` exists on both but session archive + context archive are orthogonal. `send`, currently repo-listed for compatibility, is considered removal + probably workflow; `send` is not silently claimed removed. `compact` is session-level.

**`session.archive`.** Use for display pruning, killing session work + reclaiming permissions. Display pruning removes session from active view / session index only; canonical `history`, recorded session + context events, source refs, outputs + errors + provenance + correlation remain inspectable; no deletion of recorded events, no fake undo. Kill/stop cancellation targets session-owned processes, tools, timers, streams + child sessions + session-owned agents; shared processes + resources not owned by session are not killed; cancellation + parent-stop cascades apply; in-flight work reaches recorded cancelled/terminal status; uncertain irreversible outcomes are not retried silently. Release/reclaim applies only session-held ownership + leases + reservations + temporary acquisitions + session-scoped grants + capabilities + active turns + secrets/references scoped to session; **`session.archive` revokes session grants + revocation cascades to children**; it does not revoke permissions held by others; cannot reclaim root permission + cannot revoke permission already used for irreversible effects + cannot fabricate external undo; `session.archive` does not widen permission; restoration/resume, if permitted + explicitly recorded + reauthorized, cannot assume prior grants remain. Record actor + authority + scope + cancellation + effects + conflicts + correlation + timestamps. Follow [`authority.md`](authority.md), [`concurrency.md`](concurrency.md), [`history.md`](history.md).

**Session-level configuration changes.** `provider`, `model`, `thinking_effort`, `mode`, `preset`, permission/authority scope + grants + attenuation + revocation + confirmation + matching + provenance + budgets + cancellation + valid provider/model/effort combinations, when exposed, are session-level + orthogonal to context event instructions. Placement of configuration-change operations with `workflow`, vs session, is undecided; no `session.set_*`. Only session-level state can change permission/authority; permission changes require authority-valid recorded transitions + recheck; provider/model/thinking changes cannot widen permission. Provider/model/thinking + other session-level changes are **new-session changes**, not in-place rewrites: read old session + context; `session.create` new session with changed validated params + permitted preset + injected + safe authority/execution + context/memory references + provenance + correlation + permission checks; read + append original content up to modification point; append modified content; append remaining original content; preserve old session + source order; no session rewind or permission widening. **Retry is not session-level**; multi-session retry spans source + attempt + alternate session(s), params, failures, outputs, authority + correlation + cancel/join + recovery; it is a multi-session composite / workflow question, not `session.retry`. Higher-order instructions can explicitly compose session + context + `session.compact` + multi-session retry + configuration changes; no hidden pipeline. Session auto-passes safe ids/references + preset + authority + correlation + execution + provider/model/thinking + permission references; runtime secrets are not model-visible; no permission widening. `session.create` applies permitted preset + injected + authority + execution + context/memory references + previous round compact result.

**Why native in-session model-parameter switching is unsupported.** Native in-place runtime switching of `provider`, `model`, `thinking_effort`, `think_effort`, or analogous model knobs is intentionally unsupported. The design deliberately creates explicit friction / penalizes casual parameter changes instead of silently changing behavior inside an already-running session. Required **model-parameter** changes use the recorded **new session + read + preserved-order append + replacement + append + suffix** recipe above, with validation + permission recheck; no hidden in-place rewriting. This restriction concerns mid-session mutation, not session-level choices made for a new session. Future `thinking_effort` / `think_effort`, `max_iterations`, recursion/loop, or similar recurrent/loop parameters should be reconsidered only when their underlying behavior logic changes; renaming, displaying, or adding a convenience toggle is insufficient.

**Streaming + authority.** Session-level streaming carries model, human, tool, status, error, and inspection output; what reaches canonical `context` must be recorded + inspected, and no stream side channel or silent effect is implied. `authority` evaluates **session as principal + permission object**: session identity, scope, grants + inheritance + attenuation, operation matching, required confirmation, provenance + correlation, active-use + conflict, revocation, effect-commit recheck. Context pointers/event ids + list membership do not themselves grant permission; child sessions derive `child = parent ∩ request`.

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
| Compact | `session.compact [instructions]`, Pi `/compact`, auto-compaction; summary + provenance retained; originals retained in `history`; memory handoff + new-session append |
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

**Context operations.** Context checklist: `create`, `append`, `read`, `grep`, `archive`. `grep` = content search; `read` = paging; `append` adds events; `archive` seals stream; short context lifetime does not erase canonical `history`. `glob` belongs to session. **Repo-current compatibility:** `origin/main` + `docs-6-3-2` currently list `send`; `send`, model egress + reservation, is **considered for removal**, probably pending `workflow`. Whether `send` should remain in a revised context checklist remains open; `glob` is not added to context. `compact` is session-level + requires memory; it is not silently added to context. `send`, if retained, is not required session `compact`. Context + session + configuration instructions are orthogonal; composites need no hidden pipeline.

| Usage | Meaning |
|---|---|
| `context.create <preset_id> [--parent <ctx> --prefix-seq N]` | New stream; optional compacted or forked lineage |
| `context.append <ctx> <expected_seq> <role> <blocks...> [--ref path#range...] [--snap-ref id...]` | Append events; fail closed on sequence |
| `context.read <ctx> [--from N] [--to N] [--cursor c] [--limit N]` | Page events |
| `context.grep <ctx> <pattern>` | Safe RE2 content search over events |
| `context.archive <ctx>` | Seal the stream |
| `context.send <ctx> <expected_seq> <model_spec> <idempotency_key>` | Currently listed compatibility; reserve + egress; **considered removal**; probably workflow; not required `session.compact` |

**Session checklist mapping.** `session.create`, `session.append`, `session.read`, `session.grep`, `session.glob`, `session.archive`, when exposed, are session-stream/index + reference + state operations, not duplicates of context-event payloads; no `session.rewind`. Add `session.compact`; retry is multi-session + session-level configuration changes are separate.

### `session.compact` + memory + session handoff

`session.compact [instructions...]` is a **session-level instruction**, not a pipeline or context instruction. It runs only at clean `Ready`, no open tool span/send. Optional instructions say what to retain, omit, emphasize, or restructure. Because session can contain material model cannot receive at once, compact + retry + provider/model/thinking + permission adjustments recover from length pressure without discarding originals. **Compact requires memory-system introduction**; name `memory` is compatibility, not hidden chain-of-thought. No silent memory write, absolute retention, canonical-history rewrite, or perfect recall.

1. Record `session.compact`, instructions, source refs, result, omissions + provenance; append result + retained facts + source/provenance refs to old context + canonical `history`; old + new context remain recorded.
2. Write previous round's compact result + retained facts + references to **memory system**; attributed + recorded; no secret content is exposed just to make memory work.
3. `session.create` / `session create` with **preset**: apply preset preamble + injected + current safe authority/execution/provenance + auto-passed ids/references + validated provider/model/thinking + permission state; **append previous round's compact result from memory automatically**; session pointer list can retain/link old + new context + memory refs. No permission widening.
4. Compose session-level config + context ops + `session.compact` + multi-session retry, if exposed; no hidden pipeline. `context.archive` may seal old context; `session.archive` may tear down + reclaim session permission if explicitly requested; neither is required merely to compact. Originals remain append-only.

**Session state (recorded, not context instructions):** session records active context id, wait state, preset id, session/context + authority correlation ids, current provider/model/thinking selection when exposed, and permission references. `session.bind_preset`, `session.wait`, `session.create`, and `runtime.spawn_child`, when exposed, are recorded state transitions/operations, not context instructions; `runtime.spawn_child` scope follows [`authority.md`](authority.md).

| Usage | Meaning |
|---|---|
| `session.create <preset_id>` | Human-facing session with preset; auto-append previous round's compact result from memory + inject current safe state; no permission widening |
| `session.bind_preset <session_id> <preset_id>` | Point the session at a permitted preset; recorded, revalidated switch |
| `session.wait <session_id> <Ready\|WaitingTool\|WaitingHuman\|Stopped>` | Record a wait-state transition |
| `runtime.spawn_child <parent_session_id> <preset_id> [--attenuate permission]` | Vertical tree; `child = parent ∩ request` |

**Syntax:** sequencing is `(context_id, expected_seq)` — fail closed on conflict. Opaque provider blocks replay only when the origin tag matches. A stopped parent cascades to children; resume needs an explicit human action. Memory is explicit, attributed, and recoverable where recorded; it is not hidden chain-of-thought, silent authority retention, or assumed external retention. No inter-agent IPC mesh; discovery + handoff candidates are in [`reference/capability_inventory.md`](reference/capability_inventory.md).
