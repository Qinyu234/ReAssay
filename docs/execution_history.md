# Execution History — Working Draft

> Status: draft. Execution History replaces the old `Tape` shorthand for instruction-level workspace backtracking. It records actual committed operations and supports reading a reconstructed Workspace snapshot at a selected point.

## Purpose

Store compiled instruction effects so a workspace state can be reconstructed at a chosen sequence. The current canonical history is the actual execution/commit history ordered through the central HLC. A future logical or reconciled history is a separate, opt-in view; it must not rewrite the actual execution record.

## Paired forward and backward records

Each reversible committed instruction has an explicit forward effect and an explicitly constructed backward compensation/delta. Do not infer an inverse from the final workspace state. The backward record must retain or reference the prior file bytes, directory binding, metadata, or subtree state needed to reconstruct the preceding state.

Forward/backward materialization changes the selected view or reconstructed snapshot, not the append-only history itself. A compensation is recorded as a new fact; it does not erase the original instruction. Irreversible instructions have no fabricated backward effect and are governed by the default wait/authorization policy in [Authority](authority.md) and [Concurrency](concurrency.md).

## Snapshots and reconstruction

A snapshot is a readable state at a committed instruction sequence. Checkpoints provide fast starting states; forward deltas advance from an earlier checkpoint, while reverse deltas reconstruct an earlier point from a later checkpoint. This is a space/read-time tradeoff: snapshots and the opposite-direction deltas are redundant for information completeness, but can reduce reconstruction work.

Every snapshot reference must identify its Workspace/root scope and exact instruction sequence. HLC records actual cross-stream event/commit ordering; the per-history instruction sequence identifies the reconstruction boundary. They are related but are not interchangeable. A read at a selected point must either return the exact reconstructed state or report that required history/payload has expired or is unavailable.

## Compilation and links

Filesystem owns command syntax and lowering. Execution History owns committed forward/backward instruction records and snapshot reconstruction. SQL stores sequence relationships from source spans and compiled effects to HLC-stamped commits; Trace links execution evidence without duplicating file payloads. Context owns model messages and tool-call/result records.

Do not treat original shell text as a replay program. Replay operates on compiled, versioned instruction records with explicit preconditions, payload references, and commit outcomes.

## Open decisions

Checkpoint trigger/interval; snapshot payload layout; whether reverse deltas are stored for every instruction or at chosen intervals; retention/garbage-collection horizon; behavior after external host-file edits; stream partitioning for multiple Workspace roots; exact SQL mapping and commit boundary; future history-adjusting revision format.
