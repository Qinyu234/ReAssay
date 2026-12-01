# context — Working Draft

`context` is the ordered model input and response history: instructions, user and model messages, selected project context, tool definitions, calls, and results. It is distinct from `execution_history`, which records compiled workspace effects.

## Candidate operations

`create`, `send`, `append`, `archive`, `read`, `grep`.

- `create` starts a context, optionally from a prior prefix.
- `send` submits a selected prefix to the model.
- `append` adds a user message, result, or explicit summary.
- `archive` closes a context to further writes.
- `read` and `grep` inspect retained records.

Store enough identity to establish what was sent, including selected tool definitions and project instructions. `workspace` owns file discovery; `authority` owns grants. Provider-specific continuation data is an adapter detail, not a new concept.

Compaction adds a visible context boundary and summary; it does not rewrite earlier messages. Full retention, fork, retry, and unknown provider outcomes remain open.

The model interaction API is not a separate `model_client` concept. Pi's API is a reference for selected interaction semantics; see [`refernece/README.md`](refernece/README.md).
