# Experiment — Working Draft

> Status: core objective. Exact run, dataset, and scoring contracts remain open.

## Purpose

Evaluate agents in credible development work and determine which minimal capabilities are useful. Model/provider invocation is part of an experiment run, not a separate top-level concept. Experiment owns the evaluation objective, cases, variants, graders, comparisons, and results; Context, Execution History, Trace, and the other concepts own their respective source records.

## Evaluation environment

Use the existing standard projects for TypeScript, Rust, Go, Python 3, and Java. They have business complexity and real implementation need. Toolchains and upstream/downstream suites are specially handled per language so agents enter credible daily workflows without forcing an artificial uniform project. Cline is under consideration, not committed.

## Questions to measure

- Can the agent complete tasks through the proposed instruction syntax and small filesystem ISA?
- Which operations cause repeated tool errors or excessive tool calls?
- Does a dedicated edit atom outperform restricted `sed`, literal replacement, or patch tools?
- How much time/token/history overhead comes from context setup, shell, search, and verification?
- Can an arbitrary earlier workspace snapshot be reconstructed correctly after edits, moves, recursive removal, and interruption?
- What changes when two agents or human+agent work concurrently?
- How do reversible-first and history-adjusting modes differ in timeout waits, stale-read conflicts, reconstruction, and undefined behavior?
- Does compact retain enough task state to continue?
- Can runs be repeated or compared on the same dataset and pre-operation workspace snapshot?
- How do model, harness, tool definitions, grammar/compiler, ISA, and concurrency mode change outcomes?
- Can a recorded execution be replayed/backtested without confusing state reconstruction with another stochastic model invocation?

## Method sketch

Treat Bash syntax, builtins, external utilities, and model-initialized tool schemas as separate experimental variables. Pin grammar/options and tool descriptions; compare task-relevant candidates (for example literal edit vs restricted `sed`, or `find` vs `rg`) rather than treating full GNU manuals as a compatibility promise. Concurrency comparisons should record wait duration/timeouts, cancellations, stale observations, history revisions, reconstructed snapshots, and any undefined outcomes. Keep current singleplayer + multiagent runs distinct from future multiplayer cases.

Pin the dataset/case version, base project and pre-operation snapshot, task instructions, and relevant model/provider/harness/tool/context/compiler/ISA/concurrency versions. Record run and attempt identity, tool calls/results, source-to-ISA mapping, central HLC boundary, elapsed time, token use, acceptance and grader results, and human intervention. Compare variants on the same inputs; retain enough artifacts to inspect failures. Keep deterministic reconstruction of a prior state distinct from rerunning a model, which may produce a different result.

## Open decisions

Task set and size; metric and grader schemas; sample counts; paired/A-B comparison protocol; how to score unsafe or unnecessary tool actions; whether pass@k/pass^k are useful; artifact retention/privacy. The broad feature catalog and capability-to-API fit are in [`refernece/capability_inventory.md`](refernece/capability_inventory.md).
