# Feature framework (entry)

2026-11-18. **Features have been split from a single file into a wiki**: one feature per page, and the index page is also the dependency graph.

| Content | Location |
|---|---|
| Usage rules, index and dependency graph of 31 features | [`features/README.md`](../features/README.md) |
| A single feature: capability, falsifiable acceptance (positive／negative cases), dependencies, open items | [`features/F01`](../features/F01-event-store.md) … [`F31`](../features/F31-edit-revert-anchored.md) |
| BUILD / REUSE / STOP, B1–B11, next-cut decisions | [`features-build-reuse.md`](features-build-reuse.md) |
| Modules M1–M7, subtasks S1–S13, built comparison snapshot | [`features-modules.md`](features-modules.md) |

**Boundaries unchanged**:

- **Ordering is not here**—only in [`02-priority.md`](../02-priority.md); this document does not schedule or unfreeze.
- **Mechanism truth is not here**—only in [`contract.md`](../contract.md); features describe observable behavior in **capability language**, without referencing code symbols or file paths.
- **Decisions are not here**—only in [`adr/`](../README.md); features do not add technical decisions.
- **Progress is not here**—only in [`ROADMAP.md`](../../ROADMAP.md).

**Why split**: the original feature set was squeezed into one table, and the criteria were compressed into one cell; adding one meant touching a large file, and the impact surface was invisible. The wiki now holds 29 pages. Now "add a feature" = add a page + one index row, and dependency edges are checked by `tests/doc_code.rs` (unique IDs, dependencies resolvable, no cycles, layer count consistent with the index).
