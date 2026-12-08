# `session`

Standard shape: **Definition → Necessity → Supported → Basic / minimum units & syntax**.

## Definition

`session` is **virtual**: an append-only list of pointers. Each pointer addresses a `context` (id + optional range + kind + label + provenance). A session holds no model-facing event payload of its own.

`context` is **real**: the append-only event stream (`context_id`, `seq`) and the exact token window supplied to the model. It owns the actual messages, tool calls/results, compact records, and injected material.

| | `session` | `context` |
|---|---|---|
| Nature | Virtual | Real |
| Shape | Append-only list of pointers | Append-only event stream + exact window |
| Audience | Human | Model |
| Content | Pointers, labels, kinds, session state | Events and model-visible material |
| Read | Read the pointer list | Read events |
| Grep | Search pointer metadata | Search event content |
| Glob | Match pointer labels/names | Not supported |
| Archive | Append an archive marker; prune display | Append a seal marker |

Rules:

- The pointer list is **append-only**. Append new pointers or state markers; never reorder, rewrite, or delete existing entries.
- Pointers are references, not copies. Changing the list never rewrites context events.
- The document rename `docs/context.md` → `docs/session.md` did not rename the `context` object.
- `session` is **not** a seventh kernel object.
- Neither `session` nor `context` grants read/write/exec permission, creates a hidden side channel, or makes an external effect reversible.

## Session → context design

```text
context.create
  -> real append-only event stream

session.create [--context <ctx>]
  -> virtual append-only pointer list
  -> optional initial pointer to <ctx>

context.append(ctx, expected_seq, event)
  -> append one real event

session.append(session, pointer)
  -> append one pointer/state entry

session.read / grep / glob
  -> operate on the pointer list

context.read / grep
  -> operate on real events

session.archive
  -> append archive marker + prune human display

context.archive
  -> append seal marker; events remain inspectable
```

**Pointer entry shape:**

```text
{session_id, session_seq, context_id?, from_seq?, to_seq?, kind, label?, created_at_ms, provenance_json}
```

`session_seq` starts at 1 per session and never repeats. `context_id` is required for `kind != archived`; an archived marker may omit it. `from_seq` and `to_seq` are optional inclusive bounds inside `context_id`, and `from_seq <= to_seq`. `kind` distinguishes `active`, `compacted`, `forked`, `referenced`, and `archived`. The last `active` pointer determines the current context; older pointers remain as lineage. `sessions.active_context_id` is only a current-value cache updated by an `active` entry; it is not a second history.

**Boundaries:**

- A session may point to multiple contexts over time (compacts, forks, retained epochs). Exactly one pointer is active at a time.
- `session.append` never writes context events; `context.append` never invents session pointers.
- No session rewind. Context restore/reconstruction, if separately invoked, belongs to [`history.md`](history.md).
- `session.archive` and `context.archive` are orthogonal.
- Appending after `kind=archived` is rejected. Archive never deletes canonical events.
- Canonical history and provenance remain in [`history.md`](history.md); session is only the human-facing index.

## Necessity

Autoregressive models see only the token window they are supplied. `context` is where that real window and its append-only event stream live. Humans need a separate virtual index that can point at current and past contexts without copying or rewriting them.

**Full inspection:** `human_interface` can expand what was supplied, injected, accepted, rewritten, returned, rejected, omitted, compacted, summarized, truncated, unavailable, or redacted. Display abbreviation must not claim completeness, alter model-visible content, or invent hidden reasoning. Gaps state what is hidden, why, the source, and recoverability; redactions reveal kind/reason/scope, not secret content.

## Supported

- Human-facing stream + readable/searchable transcript.
- Append-only pointer lineage across contexts, compacts, forks, and retained epochs.
- Model-facing event stream: messages, tool calls/results, compact records, injected material.
- Long process output spilled to a CAS blob and referenced; the window keeps a summary and pointer.
- Preset/model/thinking selection as session-level state.
- Child session / subagent as a vertical tree.
- Optional display pruning without deleting canonical events.

## Basic / minimum units & syntax

**Units:** **context** (real) → **session** (virtual). Preset/model/thinking are session-level state, not a separate kernel object.

### Context operations

`create`, `append`, `read`, `grep`, `archive`.

| Usage | Meaning |
|---|---|
| `context.create --preset <preset_id>` | New real stream from a pinned preset; no session pointer is invented |
| `context.create [--parent <ctx> --prefix-seq N]` | Reserved lineage form; compacted/forked parent linkage is not part of the C1 slice |
| `context.append <ctx> <expected_seq> <event>` | Append one event; fail closed on sequence, archived stream, or blocking reservation |
| `context.read <ctx> [--from N] [--to N] [--cursor c] [--limit N]` | Page real events; archived streams remain readable |
| `context.grep <ctx> <pattern>` | Safe RE2 search over canonical text blocks; non-text blocks are outside the contracted surface |
| `context.archive <ctx>` | Atomically append one seal marker and set `archived`; events remain inspectable |

### Session operations

`create`, `append`, `read`, `grep`, `glob`, `archive`.

| Usage | Meaning |
|---|---|
| `session.create [--context <ctx>] [--preset <preset_id>]` | New virtual pointer list; optional initial `active` pointer; creates a fresh context when none is supplied |
| `session.append <session_id> <pointer>` | Append one pointer/state entry; `kind=active` also updates the current-context cache |
| `session.read <session_id> [--from N] [--cursor c] [--limit N]` | Read the pointer list in `session_seq` order |
| `session.grep <session_id> <pattern>` | Safe RE2 search over pointer metadata and labels |
| `session.glob <session_id> <pattern>` | Match pointer labels/names |
| `session.archive <session_id>` | Append an `archived` marker; display pruning and teardown are separate concerns |

**Sequence syntax:** `(context_id, expected_seq)`, fail closed on conflict. Session order is `session_seq`. Context order is `seq`. Opaque provider blocks replay only when the origin tag matches. Both lists are append-only; no update, delete, or rewind.

## Session state and higher-order composites

Session-level state includes preset, provider, model, thinking effort, mode, wait state, authority references, and correlation ids. Provider/model/thinking changes cannot widen permission.

- **No in-place mid-session model switching.** A required change is recorded as a new session: read the old session/context; create a new session with validated parameters; append the original prefix; append the replacement; append the suffix. The old session is preserved.
- **`session.compact` is a composite**, not a core primitive: read the active context, append a compact record, append a pointer/state entry to the session, and write the memory handoff.
- **Retry is multi-session/workflow**, not a session-level primitive.
- **`session.wait`, `session.bind_preset`, and child spawn** are recorded transitions, not core read/write operations. Child scheduling and joins belong to [`workflow.md`](workflow.md).

## Authority

`authority` evaluates **session as principal + permission object**: identity, scope, grants/inheritance/attenuation, operation matching, required confirmation, provenance/correlation, active-use/conflict, revocation, and effect-commit recheck. Context pointers and event ids do not themselves grant permission. Child sessions derive `child = parent ∩ request`.

## Archive

- **`session.archive`**: append an `archived` pointer/state entry and prune the human display. Cancelling session-owned work and reclaiming session-held grants, leases, and tokens are C3 semantics; a C1 marker-only implementation must not be described as complete teardown.
- **`context.archive`**: atomically append one seal marker at `current_seq + 1`, set `archived = 1`, and keep every event inspectable. The pinned seal shape is `role = "system_summary"` with `blocks = [{kind: "text", text: "archive_marker"}]`; there is no canonical `archive_marker` block kind.
- Neither archive deletes canonical events, rewrites history, or performs fake undo.

**Current C1 slice:** append-only `session_entries`; session create/append/read/grep/glob/archive; context create/read/grep/archive; context reads and grep on archived streams; keyset pagination; safe RE2. Out of scope: authenticated `writer_principal`, permission enforcement, leases, revocation/teardown/reclaim, `session.compact`, `session.resume`, retry, child spawn, and non-text context grep.

## Not compatible by design

- Session or context as a rollback/diff store; rollback belongs to `history`.
- A hidden long-term memory inside `context`; memory is explicit and attributed.
- An inter-agent chat mesh or hidden IPC.
- Session rewind.
- In-place mid-session model/provider switching.
- Treating ignore/instruction files as this object; discovery belongs to `workspace`.

## Confirmed decisions

- `session.glob` is core.
- `session.compact` stays a composite, not a core primitive.
- `session.archive` and `context.archive` are orthogonal; neither deletes canonical events.
