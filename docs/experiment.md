# experiment — Working Draft

`experiment` is the core evaluation goal: test agents in credible development work and learn which capabilities are useful. Model/provider invocation is part of a run; there is no separate `model_client` concept.

## Evaluation scope

Phase 1 already established agent-oriented project templates for TypeScript, Rust, Go, Python 3, and Java. They retain language-specific toolchains and upstream/downstream suites rather than forcing one uniform project. Cline remains under consideration.

Compare tasks and configurations using pinned project snapshots and context. Relevant dimensions include model/harness/tool definitions, instruction grammar/compiler, filesystem instructions, and concurrency mode. Measure task outcomes, tool failures, time/token cost, human intervention, and snapshot reconstruction. Include paired/A-B runs, graders, and repeated trials where useful.

`execution_history` reconstructs prior workspace state; `context` records model interaction; `trace` links events. A deterministic backtest of recorded instructions is different from calling the model again. Dataset, grader, and artifact details belong in the research inventory until their API is settled.

## Unresolved

Case schema, metrics, scoring, comparison method, artifact retention, and privacy. See [`refernece/capability_inventory.md`](refernece/capability_inventory.md) for the collected evaluation functions.
