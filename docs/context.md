# context

`context` is the model context: the exact append-only event stream supplied to one model. It carries one `model_spec` and owns messages, tool calls and results, compact records, injected material, and the exact token window.

## Model spec

Initial `model_spec = provider × model × think_effort`.

The spec may later add explicit fields such as `temperature` and `loop`. A context keeps one spec for its lifetime. Changing the spec requires a new context that `session` appends to the continuum.

## Basic instructions

| Instruction | Contract |
|---|---|
| `context.create <model_spec:file>` | Create an empty context bound to one model spec. Returns `context_id`. |
| `context.append <context_id:char+> <expected_seq:line> <event:file>` | Append one event; fail closed on sequence mismatch or archived context. |
| `context.archive <context_id:char+>` | Seal the context. Existing events remain readable. |
| `context.read <context_id:char+> [--from <seq:line>] [--to <seq:line>] [--limit <count:line>]` | Read events in sequence order. |
| `context.grep <context_id:char+> <pattern:char+>` | Search canonical text blocks. |

These five are the base instructions. Higher-order operations are compositions:

- `send` = read context, project model window, call the model, append the reply.
- `compact` = read context, append a compact event, update the session pointer.
- `retry` = append a new attempt or create a new context; it never rewrites an event.

`context` belongs to the `brief` page. It does not grant permission, own session identity, store filesystem snapshots, or perform restore.