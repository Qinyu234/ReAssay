# concurrency — Working Draft

The API direction is multiagent + multiuser; current operation is singleplayer + multiagent. Parallel execution is expected. The model must distinguish actual execution order from dependency or ideal order.

## Shared rules

- One central HLC orders actual events and commits. It does not encode dependencies.
- SQL stores sequence relationships; it does not replace the HLC.
- Use classic reader/writer locks for shared state. Cancellation must release locks and leave either no committed effect or a recorded committed prefix.
- A compiled operation exposes its read/write scope before authorization and commit.

## Two user-selected modes

| Mode | Behavior | Limit |
|---|---|---|
| Reversible-first (default) | Record explicit `forward`/`backward` effects. Wait, with a timeout bound, before an irreversible operation. | Reconstructible does not guarantee a fresh read or semantic correctness. Timeout must stop or ask the user. |
| History-adjusting (manual opt-in) | May revise a derived history to address conflicts such as a stale-read write. | Actual HLC history is unchanged. User accepts unresolved cases and possible undefined behavior. |

Do not describe history adjustment as a correctness guarantee. It is a risk-bearing tradeoff. SQLite's single-writer behavior and the exact lock/commit protocol remain open design choices; see the SQL notes in [`refernece/instruction_catalog.md`](refernece/instruction_catalog.md).
