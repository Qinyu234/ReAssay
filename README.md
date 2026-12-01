# ReAssay

ReAssay is an experiment in finding the smallest useful scaffold for daily agent development and evaluation: how does an autoregressive model move from context to execution one step at a time, and what must the surrounding system provide?

The motivation is practical. Agent applications on the market can exceed 1 GB on disk and use 600+ MB of memory from computer startup. Running several at once is costly on my machine. Codex's file-path interactions also make the frontend flash between views, and DSH's plugin-centered approach makes instruction-level backtracking awkward to add. PI is a useful source for selected API ideas, not a framework to copy wholesale.

## Design direction

- The API direction is **multiagent + multiuser**; current operation is **singleplayer + multiagent**.
- Inventory common human- and model-used functions to identify stable microservice API boundaries. Compile a finite instruction language into those APIs so useful operations compose and their permission, concurrency, history, and failure costs remain visible.
- Keep Linux Bash file and directory syntax deliberately small. Compile it to a minimal filesystem instruction set with explicit `forward` and `backward` records for reconstructing workspace snapshots.
- Use SQL for sequence relationships and one central HLC for actual event order. Keep dependency/ideal order distinct from actual order.
- By default, wait with a bound before irreversible operations. History-adjusting compensation is manual opt-in and may have undefined behavior.

## Evaluation context

Phase 1 already established agent-oriented project templates for TypeScript, Rust, Go, Python 3, and Java. They retain language-specific toolchains and related suites rather than forcing a uniform project. Cline remains under consideration.

## Nine concept documents

| Document | Concern |
|---|---|
| [`docs/filesystem.md`](docs/filesystem.md) | Bash-like file/directory language and compiled instructions |
| [`docs/workspace.md`](docs/workspace.md) | Multi-folder, reader-first working surface and project scope |
| [`docs/context.md`](docs/context.md) | Model input, messages, tools, and results |
| [`docs/execution_history.md`](docs/execution_history.md) | Instruction history and snapshot reconstruction |
| [`docs/workflow.md`](docs/workflow.md) | Resumable multi-step control; design remains open |
| [`docs/experiment.md`](docs/experiment.md) | Agent evaluation |
| [`docs/concurrency.md`](docs/concurrency.md) | Ordering, locks, cancellation, and concurrency tradeoffs |
| [`docs/trace.md`](docs/trace.md) | Append-only links between events and records |
| [`docs/authority.md`](docs/authority.md) | Actor permissions and operation scope |

See [`docs/README.md`](docs/README.md) for the index. The concept documents are working drafts, not implementation or verification claims.
