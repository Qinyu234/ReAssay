# PRD

Updated 2026-11-16. This document covers background / scope / terms / gate only; goals live only in [`00-goal.md`](../00-goal.md), feature ordering only in [`02-priority.md`](../02-priority.md), and the structural decision is in [`adr/0045-projection-first.md`](../adr/0045-projection-first.md).

## Background

**Fast · Trial and Error · From Zero** is unchanged; evaluation is in [`12-evaluation-criteria.md`](12-evaluation-criteria.md), tradeoffs in [`adr/0015-build-or-reuse.md`](../adr/0015-build-or-reuse.md).

Structure = **Event store → Projection → Command path** ([`reference-es.md`](reference-es.md)):

| Layer | Definition | Nature |
|---|---|---|
| Event store | append-only chain (stored event / observation / `denial`) | sole truth |
| Projection | `V = fold(store)` | pure function, disposable, recomputable, stores no state of its own |
| Command path | intent path that writes protected FS+SQL content | permission = `can(op, V)` |

Three-part split: **model server / context worker / MCP (user's new sense) = `CommandCompiler`**; PI may reference the format/contract. Kernel = ES + CQRS; **narrative uses industry terms**, see [`reference-es.md`](reference-es.md) §0.

## Scope

1. **Projection first**: first `reassay model` (read-only; revision / FS+SQL content snapshot / verbs / denials; drops `plans`) → then fork. Acceptance = cold-start continuation (continue from the projection alone; final state `(path, bytes)` identical byte for byte). See [`adr/0045-projection-first.md`](../adr/0045-projection-first.md).
2. **Strategic A/B freeze**: not a capability gap; unfreezing additionally requires the seam shape. One of these is already covered by projection cold start.
3. **Single machine as a simplifying condition**: scaling to multiple models / people / platforms needs only account management + concurrency.
4. **Order**: projection → fork; seam shape and multi-model expansion come later.
5. **Instruction surface**: bash-shaped script surface; reversibility first → restore bash → currently FS commands; no forward/inverse pair means refusal at the entry point ([`02-priority.md`](../02-priority.md) T0). Reversibility is a constraint, not a goal.
6. **Warp**: no code pull; direction keeps only "return `(chain, first-difference, verify matched)`, not a score". The projection is not a comparator.
7. **Output**: command line and log; `records` / `verify` / `trial`.
8. **Excluded**: CloudEvents / Aggregate / Saga / Process Manager, physical read/write store separation, render layer, a second runtime, scoring-based selection loop. CQRS read/write responsibility separation is **not** excluded.

## Terms

Entity meaning and interaction live only in [`05-entities.md`](05-entities.md). **Standard terms main column + banned words** only in [`reference-es.md`](reference-es.md). The table below is a quick reference; where it conflicts with the standard, `reference-es` wins.

| Word | Meaning | Not / banned |
|---|---|---|
| **Event store** | append-only chain; sole truth | rewritable snapshot; second truth |
| **stored event** | already-persisted difference fact with forward/inverse | standard Command (intent) |
| **observation** | bounded observation; stand-in for replay input, does not constitute FS+SQL truth | standard Event; the old in-repo word `event` |
| **Command path** | intent + `can(op,V)`; intent is **not** stored as truth | the in-repo type name `Command` taken as equivalent |
| **`denial`** | refusals also enter the stream (one of the only self-made cells) | silent discard |
| **Projection `V`** | `V = fold(store)` | persisted state |
| **`can(op, V)`** | permission = pure-function decision over the projection (one of the only self-made cells) | static `Rights` |
| **revision** (field may still be named `tip`) | last `seq`+`hash`; origin seal | treating the seal as a content-snapshot hash |
| **FS+SQL protected content** | hybrid structure under a gitignore-shaped protection surface; expands with registrable A/B scripts | **the first-class name `world`** (banned) |
| **collapse fact** | a nondeterministic step persisted as deterministic `(path, bytes)` content | resamplable |
| **grammar layer / admission layer / after-the-fact layer** | inexpressible / `can` before append / check after write | see [`contract-grammar.md`](contract-grammar.md) §2 |

**Banned words (new documents must not use as first-class names)**: `world` / `World` / "世界" brandization; calling the in-repo `Command` a "command" without the "stored event" qualifier; calling an observation a standard Event. Full text in [`reference-es.md`](reference-es.md) §0.

**MCP five senses converged**: MCP (user's new sense) = CommandCompiler; the request/tool surface is separately called the MCP request surface.

## Gate

Requirement → design (ADR) → delivery ([`0001`](../adr/0001-three-gates.md)). Scheduling in [`../ROADMAP.md`](../../ROADMAP.md). ADRs are after-the-fact decision records; historical ADR bodies are not rewritten, another agent adds annotations.
