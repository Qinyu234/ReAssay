# Goal

> **已被 [`00-intent.md`](00-intent.md) 取代（2026-11-20）**，保留作为证据。本文的 G1（A/B 优先）不再是目标；A/B 降为"承诺 1–3 站住之后再谈"。

2026-11-19. **Sole authority for the execution goal; goals/constraints/non-goals only.** Rules in [`requirements/`](requirements/README.md): this page owns [P14] [P15], rest [R01] [R05] [R16]. Mechanism [`contract`](contract.md) · order [`02-priority`](02-priority.md) · decisions [`adr`](adr/README.md) · progress [`ROADMAP`](../ROADMAP.md).

## Sole goal

Build a lightweight single-machine work-system experiment: append-only record as sole truth, views purely derived, permission judgment [`can(op,V)`](detail/can-op-v.md); users freely build, combine, compare ways of working, not bound by the Agent Framework ecosystem.

## Goals

**G1 A/B Testing First**: strategy/tools/execution style as comparable objects, run under control, process and results kept. **Strategically frozen**; unfreeze precondition = projection acceptance ([`0045`](adr/0045-projection-first.md)).

**G3 Minimal Core, Maximum Construction Freedom**: minimal core, business strategy/features externally registered; swapping architecture/execution/interaction needs no core change.

**G4 Compatibility and Controlled Extension**: reuse mature external capabilities first, bound own interface/deps/extension; no uncontrolled upstream/downstream, no long-term compatibility upkeep.

G2 is a constraint; no new Goals, the surface stays monotone.

## Structure (not a Goal)

Three-layer abstraction (Event store → Projection → Command path) is **structure, not a goal**: mechanism [`contract`](contract.md), wording `reference-es`, decisions ADR-0045/0048/0049.

Terms: backtest unit = stored event (≠ standard Command), no re-run; kernel borrows ES+CQRS (write append / read fold); sole invention = `denial` + permission judgment (`can-op-v`); protected content takes no `world` name, gitignore-shaped FS+SQL.

## Constraints (not goals)

**Reversibility (ex-G2)**: history/rollback/replay good enough, no extremism ([R02]). **A constraint, not a goal.**

**Single machine**: kernel pulls no external crate/network service ([P14]). **No C/C++ translation units**: no `.c`/`.cpp`/`.h` in `fixtures/`, `tests/`, `examples/` ([P15]).

Other constraints: no render layer (0038); no inherited Agent Framework; no second runtime; A1 / Feature Restraint / deletion first (`12-evaluation-criteria`). None is a Goal.

## Non-goals

1. Not a general Agent Framework: no all-scenario coverage or feature race.
2. Not a plugin ecosystem: no third-party ecosystem or uncontrolled-dep upkeep.
3. Not first an enterprise collaboration platform: multi-tenancy/org/deployment not primary.
4. Not a fully autonomous platform: human judgment, control and experimentation still matter.
5. Not abstraction-first: no View/Workflow/Task ahead of need; no infrastructure without a consumer.
6. Not feature-complete: no re-implementing reusable mature capabilities.
7. No home-grown ES/CQRS kernel: sole invention = `denial` on chain + permission judgment projection (`can-op-v`).
8. No CloudEvents/Aggregate/Saga/Process Manager, no physical read/write DB split, no message middleware. **CQRS read/write separation is the standard kernel** (old "no CQRS dual model" retracted, `reference-es` §0).
9. Scoring is not positioning: only an adaptable layer (preset billing, time); three bans only at ADR-0017's A/B bullseye layer.
10. One machine without a model is only today's simplification; multi-model/multi-user/multi-platform stay in scope; extension needs only accounts + concurrency.
11. No multi-device/carried cloud (no scenario, no device): unscheduled, **no reserved interface** (reserving one = static-draft truth). Workflow split in [`views`](views.md).

No goals beyond this. Feature Restraint is a rule, not a Goal (`12-evaluation-criteria`); open items `open-questions`, progress `ROADMAP`.

## Design-time confirmation

The stress test confirms the sole goal, G1–G3–G4 tension, reversibility and non-goals; argument [`goal-rationale`](detail/goal-rationale.md). Industry alignment [`goal-industry-alignment`](research/goal-industry-alignment.md).
