# Documentation drafts

The nine concept drafts live directly in this directory so they can be edited together:

1. [Filesystem](filesystem.md) — Bash file/directory surface and minimal reversible instruction set.
2. [Workspace](workspace.md) — Git-aware scope, ignore rules, native project instructions, and existing project-tree integration.
3. [Context](context.md) — Model-visible context, messages, and six constrained operations.
4. [Execution History](execution_history.md) — Actual instruction history, forward/backward compensation, and snapshot reconstruction.
5. [Workflow](workflow.md) — Open execution-control and permission questions.
6. [Experiment](experiment.md) — Agent evaluation.
7. [Concurrency](concurrency.md) — Singleplayer + multiagent execution, ordering, reader/writer locking, and two tradeoff modes.
8. [Trace](trace.md) — Append-only event and sequence links.
9. [Authority](authority.md) — Permission boundaries.

Vendor tool references, the deduplicated capability inventory, and investigation notes are together under [refernece/](refernece/). The inventory records model-facing and human-facing features, preserves product-specific conflicts, and maps them to the nine concepts. The nine documents are drafts for manual revision, not active specifications.

Earlier design proposals are retained under [history/](history/README.md) for provenance; they are superseded by the current concept documents.
