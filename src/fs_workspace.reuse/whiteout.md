# AgentFS `fs_whiteout` contract summary (one-way)

Source: AgentFS content-addressed object layer terminology `fs_whiteout` (the same family as the zcode-rewind deduplication narrative; for details see the history `docs/11-build-or-reuse` / `09-prior-art` at git `270c9df`).

**Borrowed semantics:**

- Deletion is not "erasing the object bytes" alone, but leaving an identifiable **whiteout** marker, so that layering/replay can distinguish "never existed" from "existed and was then deleted".  
- Objects can be deduplicated by content addressing; the whiteout participates in visibility and does not start a second source-of-truth store.

**Our landing point:** `FsWorkspace` + the `Command::delete` inverse; trial/checkpoint compare worlds using a path→bytes mapping. No separate CAS service is introduced (STOP: second object store).
