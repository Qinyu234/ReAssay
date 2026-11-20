# `checkpoint.reuse` — alongside `checkpoint.rs`

**REUSE**: the whole-tree snapshot/restore interface shape (the WorldBackend narrative).  
**NOT REUSE**: the git Tier-0 backend, the other party's engine package.

| File | Source | Our landing point |
|---|---|---|
| `agent-rewind-core-README.md` | `@agent-rewind/core` | `checkpoint::{save,restore}`; restore enters the chain via `Engine::execute` (0016) |

Snapshots may be lost; truth remains the append-only log (0025 / 0026).
