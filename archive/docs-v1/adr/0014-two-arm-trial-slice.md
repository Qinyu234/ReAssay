# ADR-0014 Two-arm comparison slice (a retractable experiment)

> **Terminology note (2026-11-16)**: historical terms in the body (e.g. world / 「世界」 / 「指令」 / 「记录→视图→操作」) are preserved as-is. Current narration follows the §0 banned-term list and canonical-term column of [../reference-es.md](../detail/reference-es.md); for the actual mechanism see [../contract.md](../contract.md).

> **Amended by [0045](0045-projection-first.md) (2026-11-15)**: the "Cost: does not cover … A/B backtest" sentence in this document excludes fork/backtest → fork/backtest are native ES capabilities; that exclusion was a historical decision; 0045 now governs: project first (`reassay model`), then fork; A/B is a strategic freeze.
> ADRs are after-the-fact decision records; the body remains as written.

Status: accepted

## Context

Requirement decisions this rests on: G1, G2, Non-goal 1 / 5 / 6. The judgement is in [`../12-evaluation-criteria.md`](../detail/12-evaluation-criteria.md), the trade-off in [`0015-build-or-reuse.md`](0015-build-or-reuse.md), and the target in [`0017-ab-target.md`](0017-ab-target.md).

Per 12's default action "don't build", BUILD must discharge: without a two-arm comparison, G1 has no comparable result; without designating the first difference, the comparison degrades into ranking, which G1 explicitly rejects. These two constraints cannot be judged without a running artifact.

## Decision

1. Add `src/trial.rs` and a CLI subcommand `trial <left> <right>`: read only the worlds of the two subtrees, designate the first difference in path order, report only the path and whether it exists on either side, and produce no better/worse, score, or recommendation.
2. Read-only, zero side effects, zero new dependencies; world reading reuses `FsWorkspace::snapshot()`, with no second traversal.
3. This slice compares read-only: it connects no model, does no UI, and builds no abstraction layer; it changes neither instruction semantics nor the record chain (history once said "12 instructions / ADR-0010–0013"; those process ADRs have been deleted, so the current `instruction`/`Engine` governs).
4. This slice is one Trial and Error experiment to test whether 12's "reject at the entrance" and "constructive" are judgeable, and it **does not constitute a ruling on the disposal of `src/` or on where the execution layer belongs**. Deleting `trial.rs` and the corresponding CLI branch reverts it.

## Consequences

- Benefit: G1 has a runnable artifact for the first time; the experiment is retractable; no added dependency surface or abstraction layer; provides a reusable comparison primitive for later "surface monotonicity" and "transition judgeability".
- Cost: covers comparison only, not experiment-process traces, controlled conditions, A/B backtest, or contract pinning; of 12's six criteria, only two are indirectly tested.
- Landed; subsequent A/B campaigns follow ADR-0017.
