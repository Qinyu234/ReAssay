# Roadmap — Working Notes

This file records direction, not implementation promises or phase gates. The current design is documented in [`docs/`](docs/README.md).

## Established context

- Phase 1 agent project templates exist for TypeScript, Rust, Go, Python 3, and Java; each keeps its own toolchain and related suites.
- The present execution model is singleplayer + multiagent. API boundaries should allow a future multiagent + multiuser model.
- ReAssay investigates a small context-to-execution scaffold, with compiled instructions, reconstructible workspace snapshots, and observable permission/concurrency costs.

## Open design work

- Settle the nine concept boundaries and their vocabulary.
- Choose the finite instruction grammar and smallest useful filesystem instruction set.
- Define SQL sequence links and central HLC integration; assess SQLite against expected concurrent writes.
- Design `workflow` only where existing composition and APIs leave a demonstrated gap.
- Evaluate replay/backtest, A/B comparisons, graders, and retained evidence in real agent tasks.

TLA+ and TLC are exploratory references. They do not substitute for empirical evaluation or establish correctness by their presence. Cline is under consideration, not a commitment. See [`docs/refernece/`](docs/refernece/README.md) for source material.
