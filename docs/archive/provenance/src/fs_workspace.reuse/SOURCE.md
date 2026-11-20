# `fs_workspace.reuse` — alongside `fs_workspace.rs`

**REUSE**: the content-addressed deletion / whiteout contract summary.  
**NOT REUSE**: the AgentFS runtime, its kernel/FUSE, a second object store (0015 STOP).

See `whiteout.md`. The implementation stays this repo's path world + the `write`/`delete` instruction pair.
