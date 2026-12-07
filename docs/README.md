# Docs index

## Read order

1. **Observed habits:** [`engineering/research/`](engineering/research/) and [`reference/upstream/`](reference/upstream/)
2. **Human and model surfaces:** [`human_interface.md`](human_interface.md), [`model_actuation.md`](model_actuation.md)
3. **Six kernel objects:** below
4. **Three cross-cutting documents:** [`authority.md`](authority.md), [`concurrency.md`](concurrency.md), [`traceability.md`](traceability.md)
5. **Implementation plans:** [`engineering/proposals/`](engineering/proposals/) — deferred, not a second constitution

The compatibility pipeline is: survey → candidate capability → `human_interface` / `model_actuation` route → six-object lowering. The plan and current candidate inventory live in [`engineering/proposals/data_pipeline.md`](engineering/proposals/data_pipeline.md). This is a plan only; no pipeline implementation is implied.

## Live entry

- [`../README.md`](../README.md) — task face and rewrite constraints
- [`human_interface.md`](human_interface.md) — human workbench; surfaces, operations, interaction, allocation; full visibility + expandable inspection of model activity and decision-relevant inputs/outputs, with honest omissions/redactions
- [`model_actuation.md`](model_actuation.md) — accepted model utterances → runtime actuation

## Six objects

**Format:** Definition → Necessity → Supported → Basic / minimum units & syntax.
**Instructions:** use the smallest **usage** form (`cmd <arg> [-flag]`). Exact adapter schemas and tool-local failure mapping live with each tool. Host-tree operations are **read / write**; execution is a separate class governed by [`authority.md`](authority.md).

| Object | Owns | Does not own |
|---|---|---|
| [`filesystem.md`](filesystem.md) | Real host-tree bytes, paths, metadata, recorded reversible mutations | Virtual mounts, discovery, app launch, execution permission |
| [`workspace.md`](workspace.md) | OS-level virtual mounts/root sets, app-provided documents + software/application domains, discovery scopes, toolchain slots, adapter/shim arrangement | Real bytes, app/session lifecycle unless it changes roots/mounts/domains, permission |
| [`session.md`](session.md) | Backend append-only context + instantaneous exact model-facing window; separate human-facing `session` streaming + read/search + pointer list + session-level changes + permission object; `session.compact` memory handoff; `session.archive` teardown + permission reclaim; shared object for six atomic capabilities | Separate memory kernel, session rewind, permission widening, workflow state |
| [`history.md`](history.md) | Append-only events, snapshots, forward/backward ops, reconstruct/diff/fork/rewind | Telemetry-only trace, hidden side effects, external restoration |
| [`workflow.md`](workflow.md) | Durable recorded control + dataflow over steps; agent kicks are one step kind | Hidden supervisor, subagent-only orchestration, silent irreversible retry |
| [`experiment.md`](experiment.md) | Reproducible evaluation: pinned specs, cells, read-only oracles, accumulated comparison | Ordinary workflow execution, silent promotion, fake replay proof |

## Three cross-cutting documents

These are deliberately separate because each has independent room to grow:

1. [`authority.md`](authority.md) — host `root` sovereignty, read/write/exec permission, ownership, scope, grants, and irreversible authorization.
2. [`concurrency.md`](concurrency.md) — history-order commits, expiring TTL claims, idempotency + `max_wait` before irreversible execution, fail-closed conflicts, and no compensation by default.
3. [`traceability`](traceability.md) (`trace` short name) — OTel-shaped correlation, full inspection, read-only projections shared across `history` + `experiment`, selective curation without erasing canonical records; never canonical storage.

Snapshot rollback and `read_time` stay owned by [`history.md`](history.md). HLC, leases, OCC read/write sets, external OTel export, sampling, and retention remain implementation candidates, not core law.

## Evidence

- [`reference/upstream/`](reference/upstream/) — raw captures + `INDEX.json` / `verify.ps1`
- [`engineering/research/filesystem_product_survey.md`](engineering/research/filesystem_product_survey.md)
- [`engineering/research/workspace_product_survey.md`](engineering/research/workspace_product_survey.md)
- [`engineering/research/context_product_survey.md`](engineering/research/context_product_survey.md)
- [`engineering/research/execution_history_product_survey.md`](engineering/research/execution_history_product_survey.md)
- [`engineering/research/workflow_product_survey.md`](engineering/research/workflow_product_survey.md)
- [`engineering/research/experiment_product_survey.md`](engineering/research/experiment_product_survey.md)
- [`engineering/research/microsoft_agent_survey.md`](engineering/research/microsoft_agent_survey.md)
- [`engineering/research/harness_research_inventory.md`](engineering/research/harness_research_inventory.md) — further harness/SDK research queue

## Engineering

- [`engineering/`](engineering/) — implementation specs and research
- [`engineering/proposals/data_pipeline.md`](engineering/proposals/data_pipeline.md) — pipeline plan + candidate inventory
