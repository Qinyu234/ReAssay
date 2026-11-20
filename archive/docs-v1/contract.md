# Current kernel contract

Updated 2026-11-19. **Sole entry for the mechanism.** ADRs hold decisions ([`adr`](adr/README.md)); mechanism here + `detail/`. No decision, unscheduled. Open items [`open-questions`](detail/open-questions.md), design [`views.md`](views.md), terms [`reference-es.md`](detail/reference-es.md) §0.

**Volumes** (mechanism by duty, ≤4KB):

| Volume | Covers |
|---|---|
| [`contract-replay.md`](detail/contract-replay.md) | §3–§5: backtest unit, record shape, collapse |
| [`contract-grammar.md`](detail/contract-grammar.md) | §6–§8: ports, grammar/admission/post-hoc, boundaries |
| [`contract-protection.md`](detail/contract-protection.md) | §9: FS/SQL protection, git coupling, C/C++ exclusion |

## 1. Three layers (Event store → Projection → Command path)

Source: [`0045 §1`](adr/0045-projection-first.md) (structural authority); wording per `reference-es`.

| Layer (standard name) | Definition | Nature |
|---|---|---|
| **Event store** | append-only chain (stored event / observation / `denial`) | sole truth; immutable, never lost ([R01]) |
| **Projection** | `V = fold(store)`, rebuilt from the chain | pure function, disposable, recomputable ([R05]) |
| **Command path** | the sole intent path writing protected FS+SQL | **permission is no static component property** (target `can(op,V)`, [`can-op-v.md`](detail/can-op-v.md)) |

Inference: `V` pure ⇒ `can(op,V)` pure ⇒ **permissions replay/diff/A/B** ([R09]). ADR-0044's `Role/Rights` become an **entry identity check**, not permission source. Three bans only at [`0017`](adr/0017-ab-target.md) bullseye layer. **Event Sourcing + CQRS**: write side event store = write model + truth, read side projection, sole invention `denial`+`can(op,V)`.

**Revision** (code still `tip`) = last `seq`+`hash` (≈ ZedToken). The start seal is a revision, **not** a content-snapshot hash—two chains can derive one `(path,bytes)` snapshot.

**Permissions follow the user, not the view**: the subject is only `user_id`, passed per command by the interface; missing ⇒ the kernel refuses, reads no env vars. Views carry no judgment; **currently pass-through**. See [`can-op-v`](detail/can-op-v.md) §4.

## 2. Three underlying facts

1. **Protected content is only `(relative path, bytes)` (plus a SQL subset).** A gitignore-shaped surface + FS+SQL hybrid grown by A/B-registerable scripts; **no first-class `world` name**. No mode/owner/link semantics, cwd, dot-paths.
2. **Truth is only the event store.** One append-only stream: stored event / observation / `denial` (`read` is an observation, [`0047`](adr/0047-equivalence-and-observation.md)).
3. **The rest is projection.** Time travel = rebuild the protected snapshot from the chain; verify = rebuilt snapshot == protected tree on disk ([R16]).

**Snapshots disposable; truth stays the append-only log.** Reads enter the chain (observation): digest and length only, no bytes, content unchanged.

## 10. Boundary

A/B frozen by strategy; `0017`'s three bans (scoring/winner/auto-selection) only at the A/B bullseye layer; `0038` STOP and `0029`'s three pipeline compilers stay frozen; `0045` projection cold-start continuation acceptance remains the unfreeze precondition. Feature ordering in [`02-priority`](02-priority.md); this doc schedules and changes nothing.

**Business language / specs / strategy artifacts stay out of the mechanism layer**: any CNL declaration, formal spec or strategy set is no second truth outside the chain—derived / projection / compile intermediate; judgment returns to `can(op,V)` and the chain, versions bound to compile results. CNL-ization, CNL feature criteria, "CNL rate" review, spec chain / SBVR-type CNL: **directions, unscheduled**, no gate, no continuity score; features are the **shared index for development / verification / tests, not a progress table**; ADRs remain **after-the-fact decision records**: see [`cnl-and-formal-methods`](research/cnl-and-formal-methods.md) and `open-questions.md` group I; this round adds no decisions/features/deps, [`features/`](features/README.md) unchanged.
