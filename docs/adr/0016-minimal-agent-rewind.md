# ADR-0016 Minimal agent and sufficient rewind

> **Terminology note (2026-11-16)**: historical terms in the body (e.g. world / 「世界」 / 「指令」 / 「记录→视图→操作」) are preserved as-is. Current narration follows the §0 banned-term list and canonical-term column of [../reference-es.md](../detail/reference-es.md); for the actual mechanism see [../contract.md](../contract.md).
>
> **Amended by F08 (2026-11-16)**: decision item 1's "illegal lines fail-closed and stop at that step, already-successful steps stay in the monitor" **no longer covers syntax / unrepresentable shapes**. Syntax layer = compile failure, the whole segment does not run, no denial is written ([`../features.md`](../detail/features.md) F08; [`../decision-plan-build-reuse.md`](../detail/decision-plan-build-reuse.md)). Runtime failures (missing file, etc.) can still stop at that step and keep the prefix.

Status: accepted

## Context

Basis: G1 (A/B First), G2 (Sufficient Reversibility), G3, Non-goal 1 / 4 / 5 / 6; [`../12-evaluation-criteria.md`](../detail/12-evaluation-criteria.md); [`0015-build-or-reuse.md`](0015-build-or-reuse.md). The user requires landing "minimal agent + rewind". This slice **adds no new instruction kinds**; it only hangs a thin loop on the existing instruction surface. This document's scope does no model loop and introduces no second runtime; **no GUI** (the render layer has been deleted wholesale, see [`0038`](0038-delete-render-layer.md)).

Burden of proof: without a scripted execution loop there is no trial and error on the subtree; without checkpoint/restore, G2's "restore to an appropriate history and start the experiment again" is not judgeable; both are limiting entrances, not feature accumulation.

## Decision

1. **Scripted surface = the existing instruction surface itself**: `machine::parse` parses bash-shaped scripts (`cat`/`ls`/`rm`/`cp`/`mv`/`touch`/`echo >`/`echo >>`/`grep`/`glob`/`logq`/`edit`/`insert`/`restore`/`if [ -e p ]…fi`) into `Step`, and `machine::run` executes them with `Caps`; illegal lines and execution failures **fail-closed and stop at that step**; successful steps stay in the monitor; no model is called. **Both arms use this one surface; no separate fixture DSL** (the original three-verb interpreter in `src/agent.rs` has been deleted). For the product agent's three blocks see [`0018-agent-three-blocks.md`](0018-agent-three-blocks.md); this document is not the product definition.
2. **Sufficient rewind** = `src/checkpoint.rs`: `save` writes a snapshot of the current world into `{root}.reassay/checkpoints/<name>/`; `restore` goes through `Engine::execute` using `write`/`delete` to align the world to the snapshot (differences enter the chain); after alignment, `trial::first_difference` can verify. It does not truncate jsonl and does not build a second object store.
3. CLI: `agent <root> <script>`, `checkpoint <root> <name>`, `restore <root> <name>`. Combined with `trial`: each arm runs an agent → `trial` compares the worlds.
4. The frozen engine (instruction/monitor/record semantics) is unchanged; only the read-only accessors necessary for the call surface may be added.

## Consequences

- Benefit: G1/G2 have a runnable closed loop; the agent is retractable (delete the module and the CLI branch); the dependency surface is still zero.
- Cost: no automatic planning; restore compensates with new instructions rather than time-travelling to delete history; large-world snapshots take disk.
- Coverage: extends 0015's execution line to "fixture trial and error + rewind + trial"; does not revive the STOP items (diff dashboard / Wails / Electron / multilingual ports).
