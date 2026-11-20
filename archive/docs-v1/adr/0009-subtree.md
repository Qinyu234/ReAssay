# ADR-0009 The workspace is a designated subtree

> **Terminology note (2026-11-16)**: historical terms in the body (e.g. world / 「世界」 / 「指令」 / 「记录→视图→操作」) are preserved as-is. Current narration follows the §0 banned-term list and canonical-term column of [../reference-es.md](../detail/reference-es.md); for the actual mechanism see [../contract.md](../contract.md).

Status: accepted

## Context

The user clarified: the FS workspace is not the whole Windows file tree, but a subtree. The old `00-goal.md` / root `README.md` said "wire the real directory in", which is easily read as proxying the entire host filesystem; although `FsWorkspace` already rejected absolute paths and `..`, it did not write "subtree = world" as an explicit contract, nor did it block hard links, Windows reserved names, and alternate data streams.

MCP Roots is the counterexample: the spec text says it is "informational guidance rather than an access-control mechanism", the protocol does not enforce it, and it was deprecated on `2026-07-28` (audit details in git history).

## Decision

1. World = the ordered set of `(relative path, bytes)` of ordinary files visible within the subtree root; nothing exists outside the subtree, and the system offers no drive letters, absolute paths, or names outside the subtree.
2. Name validation and link rejection are an enforcing part of the boundary, live on the single read/write path, and are fail-closed — not a front-end add-on.
3. The state root must live outside the subtree; the record chain does not enter world snapshots.
4. The inverse is computed from the real subtree before execution; replay only consumes the record chain, with zero outbound.
5. Do not aim for isomorphism with the Windows file tree: symlinks, hard links, junctions, reserved names, alternate data streams, and case collisions are all treated as "not part of the subtree"; reject what can be rejected, and put what cannot be rejected on the risk list.

## Consequences

- Benefit: the world boundary is verifiable in types and on a single path; replay comparison has a definite object; the informational boundary of Roots is not repeated.
- Cost: links, mount points, and cross-directory aliases cannot be expressed inside the subtree; extending to multiple directories requires explicitly adding subtrees and separate design.
- Constraint: any change that "makes a path point outside the subtree" or "puts the state root inside the subtree" counts as bypassing this decision. Case collisions, crash-atomic writes, record write failures, and concurrent writes remain known gaps. Implementation see `src/fs_workspace.rs`.
