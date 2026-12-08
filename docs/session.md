# session

`session` is a continuous series of contexts. It is instantiated from one immutable `agent_spec` and carries that spec version and the initial permission seed across the continuum.

## Agent spec

`agent_spec = preset × model_spec × auth_seed`.

- `preset` is initialization only: defaults for instructions and memory injection.
- `model_spec` determines the model context.
- `auth_seed` is the initial read/write and exec scope; `authority` enforces it.

An `agent_spec` is immutable and versioned. A session pins one version at creation. Changing `preset` or `auth_seed` requires a new session or an explicit fork; it never mutates an existing session. `session.set_model` changes only the active model context and records that change.

`agent_spec` is a versioned value owned by `session`, not a seventh kernel object.

Anyone may define an `agent_spec`. Defining one only creates a versioned value; it does not create a session, grant authority, or select a model by itself. A fork inherits the source session's pinned `agent_spec` by default. Selecting a different `agent_spec` creates a different session; it never converts an existing session.

| Instruction | Contract |
|---|---|
| `agent_spec.define <spec:file>` | Register one immutable agent spec. Returns `agent_spec_id` and version. |
| `agent_spec.read <agent_spec_id:char+>` | Read the pinned `preset`, `model_spec`, and `auth_seed`. |

## Continuum

A session is an ordered list of context references. The active context is the one the model currently sees. A new context is appended when the model spec changes or a composite such as `compact` starts a new window.

The session does not copy context events. It points at contexts.

## Initial permissions

A session carries the initial permissions of its agent:

- **Read/write scope:** gitignore-style patterns over virtual workspace paths. Use include, exclude, and `!` re-include forms; the last matching rule wins. A child can narrow the parent seed but never widen it.
- **Exec:** explicit allow-list and deny-list registration. Exec is not expressed as gitignore globs. Only registered commands run; deny wins; unknown commands are denied.

The seed is fixed at `session.create`. Later grants must stay within it. A session cannot grant a permission the parent does not hold.

## Basic instructions

| Instruction | Contract |
|---|---|
| `session.create <agent_spec:file>` | Create an empty session from one immutable agent spec. Returns `session_id`. |
| `session.append <session_id:char+> <context_id:char+> <kind:char+>` | Append one context pointer or session state entry. |
| `session.archive <session_id:char+>` | Seal the session; existing entries remain readable. |
| `session.read <session_id:char+> [--from <seq:line>] [--to <seq:line>] [--limit <count:line>]` | Read the pointer/state list in order. |
| `session.grep <session_id:char+> <pattern:char+>` | Search pointer metadata and labels. |

These five are the base instructions.

## Composite instructions

| Instruction | Contract |
|---|---|
| `session.send <session_id:char+> <message:file>` | Append a user/dialog message, send the active context, and append the model reply. |
| `session.steer <session_id:char+> <message:file>` | Inject a steering message into the active turn without starting a new session. |
| `session.cancel <session_id:char+> [--turn <turn_id:char+>]` | Request cancellation of the active or named turn. |
| `session.compact <session_id:char+> [--instructions <file>]` | Summarize the active context, append a compact record, and append a new context pointer. |
| `session.fork <session_id:char+> [--at <context_id:char+>]` | Create a new session pointing at a prefix of the source session's contexts. |
| `session.retry <session_id:char+> [--turn <turn_id:char+>]` | Append a new attempt without rewriting the failed attempt. |
| `session.set_model <session_id:char+> <model_spec:file>` | Create a new context with the new spec and append it to the session. |

Composite instructions append context references or state entries; they never rewrite the session list.

`session` belongs to the `brief` page. It does not own model-visible event payloads, file bytes, snapshots, or execution.



