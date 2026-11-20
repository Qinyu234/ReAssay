# Priority: Detailed Rationale (split out)

Split out from [`../02-priority.md`](../02-priority.md): the T0/T0b achievement record, the completed sequence, and design closure. **The authoritative ordering sentence is still in the 02-priority main document**; this document only expands the rationale.

## T0 felt-level alignment (achieved)

**Criterion**: a realistic FS work script (with redirection, pipes, `cd`, `sed -i`, quoting, `ls dir`) runs through without changing a single character, and every step has `undo`.

Two tests each guard half: `green_t0_script_runs_unchanged` runs the whole script and requires `verify` to hold strictly; `green_t0_every_step_can_be_undone` executes every inverse once, and the protected contents return to the starting point.

**Known deviation**: `rmdir` requires an empty directory, while "delete = invisible" leaves the bytes on disk, so a script containing `mkdir` cannot be undone all the way down the chain (undoing `mkdir` fails because the directory is not empty). Script-level undo is therefore verified only on scripts without directories.

How pipes `|` are done: **no temporary files, no second process** — the first segment produces text, and middle segments filter stage by stage. Only `cat/grep/sort/uniq/cut/head/tail/wc` are recognised, and the last stage may be `tee [-a] PATH...`; all other segments are rejected.

The next step is T0b ([`02b-t0b-external-tools.md`](02b-t0b-external-tools.md)).

## T0b external tools

See [`02b-t0b-external-tools.md`](02b-t0b-external-tools.md): pass review, shadow subtree, diff merged into `fs.*`. Until it is implemented, external processes must not write protected contents directly.

**Current state**: eight gates are wired (`git`/`cargo`/`go`/`node`/`python`/`java`/`curl`/`start`), all going through "admission table → shadow → diff merge", with round-trip tests. Network egress is granted once per run + one event per call; the UI splits by target: loopback addresses need only `Exec`, external hosts need `Exec` + `Net`. Still missing: `vacuum` (**shelved**: on 2026-11-14 it was made clear this is not needed now; it would need object-store reference counting), docker hosting the shadow (design only, [`06`](06-tools.md)).

## Completed in sequence: projection first (`reassay model` / F06)

T0 / T0b achieved. F06 was **delivered and accepted** on 2026-11-16 (cold-start continuation): read-only `V = fold(store)`, fields revision / FS+SQL contents snapshot / verbs / denials (transitional wire field names see the code); `plans` cut; no Engine wiring. Progress see [`../ROADMAP.md`](../../ROADMAP.md).

## Completed in sequence: restorable / incomparable (F07)

F07 **delivered** on 2026-11-16: `projection::compare` / `reassay compare`; missing fields → `Incomparable(Missing[])`; a complete projection → Restorable (regardless of whether the contents snapshots are equal). First byte difference still goes through F13.

## Completed in sequence: the three-block seam shape table (design)

[`seam-three-blocks.md`](seam-three-blocks.md): the `emits/records` main table for model server / context worker / CommandCompiler + MCP request surface, and the falsifiable "continuous and unbroken" criterion. **Design closure ≠ A/B unfreeze** — implementation-level seam acceptance opens a separate cut. Progress see [`../ROADMAP.md`](../../ROADMAP.md). Fork / backtest projection prerequisites are satisfied, and it is **still not scheduled this round**.

## Current first priority

The three original "scheduled" items in ROADMAP are delivered. Rulings see [`decision-plan-build-reuse.md`](decision-plan-build-reuse.md): F08 / F09 are aligned with the code; disk trust goes to the OS; F15 **loose assembly**; F16–F18; plan = port graph. The F15 wire / A/B are still frozen. The authoritative ordering sentence and the A/B strategy freeze are unchanged.

---

## Design closure (2026-11-16)

The Goal stress test is confirmed ([`00-goal.md`](../00-goal.md) §Design-phase confirmation); industry borrow / not-borrow is aligned ([`research/goal-industry-alignment.md`](../research/goal-industry-alignment.md)). **This round changes no authoritative ordering sentence** — the closure conclusions follow.

### Product narrative (one sentence)

A lightweight single-machine work-system experiment environment: the append-only chain is the only truth, the view `V = fold(chain)` is purely derived, operation permission = `can(op, V)`; it exists to freely build and compare ways of working, not to be yet another Agent Framework.

### Three-layer structure

Event store → Projection → Command path still holds (mechanism in [`contract.md`](../contract.md)). The unit of backtesting = stored event; the only self-made pieces = `denial` + `can(op,V)`; **no `world` name is introduced**.

### Next cut (evolution)

| Time point | Capability | Status |
|---|---|---|
| At design closure | F06 read-only projection; cold-start continuation | **delivered** 2026-11-16 |
| Then | F07 restorable / incomparable | **delivered** 2026-11-16 |
| Seam shape table (design) | [`seam-three-blocks.md`](seam-three-blocks.md) | **delivered** 2026-11-16 |
| CAS / objects-grep / tool_map / shadow incremental | ROADMAP's original "scheduled" | **delivered** 2026-11-16 |
| **Now** | F09 write-path mounting delivered; the complete `can(op,V)` / plan port graph / D1 still see the decision plan | — |

Gates: `S5 → S10` unchanged — projection acceptance has passed, forking **may** be scheduled but is not done this round; A/B additionally needs implementation-level seam "continuous and unbroken" (the design draft gives the criterion, acceptance not yet run).

### STOP surface (continue "no scheduling, no reservation")

Consistent with the T3 table above: rendering / A/B (seam implementation acceptance not passed) / CNL·formalisation·task wire / multi-device.

### Surface boundary (not expanded, not shrunk this round)

FS primitives + external-tool re-expression (T0/T0b) stay; the three-layer grammar / admission / after-the-fact framing see [`contract-grammar.md`](contract-grammar.md) §2. Collapsed facts, arm-sequence references and other open items remain registered only.

### Closure criterion self-check

- [x] Goal / Non-goals have no dangling contradictions (confirmed, no rewrite)
- [x] The next in sequence has a single falsifiable acceptance (now the F07 missing list)
- [x] The reference borrow / not-borrow table is clearly written
- [x] Open items touched are explicitly still registered (no secret decisions)

Progress see [`../ROADMAP.md`](../../ROADMAP.md); BUILD/REUSE see [`features-build-reuse.md`](features-build-reuse.md) §2.5.
