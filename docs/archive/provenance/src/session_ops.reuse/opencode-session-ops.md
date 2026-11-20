# OpenCode session operation envelope (copy the protocol, not the TUI)

Source: OpenCode TUI docs (`/compact` `/new` `/sessions`; branch = the community/doc narrative of opening a new session with compressed context).

| OpenCode | Semantics | This repo |
|---|---|---|
| `/new` (alias `/clear`) | new session / clear the current one | `session_ops::reset` → clears conversation blocks + system meta |
| `/compact` (alias `/summarize`) | compress the current session | `session_ops::compact(keep_recent)` |
| open a branch session from the current context | new id with a summary prefix | `session_ops::branch(from, to, keep)` |
| `/sessions` | list/switch sessions | minimal UI: single-id query `/api/session?id=` |

HTTP JSON envelope (already used in this repo, near-verbatim copy, 0018):

```json
{ "id": "main" }
{ "id": "main", "keep": 2 }
{ "id": "main", "to": "main_bxxxx" }
{ "id": "main", "role": "user", "body": "..." }
```

Not copied: OpenCode uses Git for `/undo` file rollback; this repo rolls back via the `Engine` instruction chain.
