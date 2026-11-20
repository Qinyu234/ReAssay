# `engine.reuse` — alongside `engine.rs`

**REUSE**: the reversible-engine shape + the external-effect barrier (admit-once / refuse-and-record).  
**NOT REUSE**: the Node runtime of `@agent-rewind/core`, the git WorldBackend implementation, the product as a whole repository.

| File | Source | Our landing point |
|---|---|---|
| `effect-ledger.ts` | DarkStar616/rewind `@agent-rewind/core` `9adad7b` · FSL-1.1-ALv2 | `Engine` refuses replay after an outbound event; `Monitor::denial` records the refusal |
| `agent-rewind-core-README.md` | same as above | shape reference only; the implementation stays this repo's `Engine`+`Monitor`+`Registry` |

Borrowed fields/semantics: `EFFECT_EMITTED` / `EFFECT_REPLAY_REFUSED`, `(scope, effectKey)`, `REPLAY_REFUSED_REASON`.  
One-way: read the contract from this directory → write it into Rust; never depend back on the other package.
