# Feature priority

2026-11-16. **Sole authority for ordering.** Goal [`00-goal`](00-goal.md) · criteria [`12-evaluation`](detail/12-evaluation-criteria.md) · decisions [`adr`](adr/README.md) · progress [`ROADMAP`](../ROADMAP.md). Arguments for T0/T0b/design closure: [`priority-rationale`](detail/priority-rationale.md).

Rules in [`requirements/`](requirements/README.md) ([R02] [R08] [R10]).

## Positioning

| Layer | Definition | Nature |
|---|---|---|
| Event store | append-only chain | sole truth; immutable, never lost |
| Projection | `V = fold(store)` | pure, disposable, recomputable |
| Command path | intent path writing protected FS+SQL | permission via [`can-op-v`](detail/can-op-v.md); replay/diff/A/B |

**Event Sourcing + CQRS**: borrow `fold/apply`, projection, revision, expected-version, difference events, read/write separation; no CloudEvents/Aggregate/Saga/read-write DB split. Sole invention: `denial` + permission judgment. Wording `reference-es` §0 (no `world` name); observation ≠ Event, stored event ≠ Command; MCP (new sense) = `CommandCompiler`; three bans only at ADR-0017 bullseye.

Warp: not connected; only "return `(chain, first-difference, verify matched)`, never a score". Still valid: A1, Feature Restraint, deletion first, single machine, no render layer, no inherited framework. Reversibility: constraint, not goal.

## The sole ruler

> **Reversibility first; then bash capability as far as possible; now FS commands only.**

No forward/inverse pairing ⇒ **refused at the entry** ([R08]); after-the-fact recording is not designed. Reversibility lives only in forward/backward pairs in `events`/`commands`—FS has no history. T0's constraint criterion, not a system goal.

External tools via **T0b** ([`02b-t0b`](detail/02b-t0b-external-tools.md)), screened by default; `python`/`node` scripts excepted (escape APIs scanned first).

## T0 / T0b (reached)

FS surface: real scripts run unchanged, every step undoable. T0b's eight-gate tools (git/cargo/go/node/python/java/curl/start): admission table → shadow → diff merge. F08 `admit_compiled` (inexpressible = compile fail, no denial), F09 `acl` write-path mount delivered. See `detail/priority-rationale.md`.

## Current first place

Ordering: **projection first, then fork**. F06 (read-only projection `reassay model`), F07 (recoverable, incomparable `reassay compare`), three-block seam shape table (design) done. ROADMAP "scheduled" empty—skipped/ruled gaps zero. **Full `can(op,V)` entry, plan port-graph execution, D1 still in the decision plan**, none started.

## T1 two arms: strategically frozen

A strategy choice, not a capability gap. Fork/backtest is native ES, not a feature to fill. **Unfreeze criterion**: the three seams (model server / context worker / CommandCompiler) fully covered by projection `emits/records`, no continuity break, after projection cold-start acceptance.

Comparable: one seed, two segments' `(path,bytes)` diff + verify on both sides. Not comparable: prompt, toolset, model, timing, cost. Three bans only at ADR-0017 bullseye layer.

## T2 trace / reversibility deepening

`undo`, `records/verify`, tamper detection, `copy_workspace_at` are T0 by-products, not separately funded; every new verb carries its inverse and undo test ([R02]).

## T3 frozen / unscheduled

| Item | Status | Unfreeze precondition |
|---|---|---|
| Fork/backtest (S10/F12) | projection acceptance passed; unscheduled | wait on F07 and seam rhythm |
| Two arms A/B (T1) | strategically frozen | T1 criterion + projection acceptance (one passed) |
| Render layer | old layer deleted; 2026-11-16 goal unfreeze delivered three-view desktop | 0038 STOP lifted for this goal |
| Warp compatibility | not pulled, not connected | discuss after projection acceptance |
| model sidecar / SQL subset / Euler6/account/session_ops | frozen | not on this cut's path |
| Multi-device/carried cloud (class 4) | unscheduled, no reserved interface | no scenario, no device (ADR-0049) |

## Docs

Ordering here only; ADR after-the-fact; mechanism `contract.md`; baseline `features.md`.
