# Authority permission mechanics (lower-layer design)

**Status:** concrete design requirements; no runtime or adapter implementation is implied. Upper invariants and selection criteria remain in [`../../authority.md`](../../authority.md); canonical grant vocabulary is not expanded here.

**Implementation form:** no OOP / FP / AOP or other paradigm restriction. Bind these mechanics to concrete modules, types, functions, state transitions, storage, adapters, tests, and rendered inspection. Construction, calls, state changes, errors, ownership, revocation, and recorded outputs must be explicit.

## Copy-first selection

1. Survey proven existing permission models, sandbox/grant vocabularies, conflict protocols, ownership systems, approval UIs, audit logs, and reviewed shims; reuse matching semantics and concrete implementations where compatible. Market popularity alone is insufficient.
2. Prefer thin adapters/shims around existing systems. Translate surface operations while preserving concrete scope, matching, lifetime, reversibility, authority checks, provenance, correlation, inspection, and honest unsupported cases. Underlying semantics need not match, but permission must not silently widen.
3. Add only a small explicit extension when no existing model can express the requirement. Do not invent a parallel permission kernel, prose-only policy, hidden grant, or vendor alias outside adapter mapping.
4. Reject candidates that cannot enforce scope attenuation, root/human control, active-use checks, concrete argument matching, required confirmation, revocation/recheck, recorded audit, no silent apply, no fake undo, and honest irreversible effects.

## Concrete grant record

Record, when applicable:

- `grant_id`, `source` / `provenance`, `principal`, `grantor`, `session`, `root`, `scope`, `mount` / destination, `matching`, `mode`, `capability`, `effect_class`, `reversibility`, `concrete_operation`, `original_args`, `rewritten_args`, `required_confirmation`, `conditions`, `lifetime`, `recurrence`, `expiry`, `holding`, `revocation`, `conflict`, `correlation`, `history_ref`, `adapter`.
- **Reversible exec:** scoped `allow` / `ask` / `deny`; `ask` uses the applicable concrete confirmation. **Irreversible exec:** `open` / `authorized` / `once` / `session` / `all`, only with explicit matching scope + concrete operation + required confirmation; rewritten args must match. No `always`, inferred `once`, inferred `session`, inferred `all`, plan approval, or turn approval substitutes.
- `scope`, `matching`, `lifetime`, `mode`, `holding`, `effect_class`, and `reversibility` are independent fields. Child scope/grant/authority = parent ∩ request; revocation cascades; no grant exceeds grantor's current authority.
- Temporary acquisition returns/releases to prior recorded holder or idle/unowned unless explicitly transferred. Long-term holding requires explicit recorded grant/transfer. Session vs persistent-until-revocation vs per-operation vs recurring vs reversible vs irreversible are not synonyms.

## Contention + conflict protocol

Atomically check + reserve + commit against current `owner`, `active_use`, `scope`, `version`, `revocation`, `conflict`, and `history` order. Concurrent requests are serialized; all conditions recheck at effect commit. Revocation, transfer, release, rewind/fork, child spawn, workflow transition, argument rewrite, and session changes invalidate stale approval when `authority` requires it.

1. **Free / idle:** acquire an unowned or idle in-scope node.
2. **Active use:** return/prompt `contended`, including `current_holder`, `reason`, `scope`, `active_since`, `requested_by`, `available_options`, and `recoverability`. Never silently preempt active use or take an out-of-scope node.
3. **Same-level peers:** require agreement / negotiation, not peer pressure or ordering by pushing hardest. Current holder or `root` can `release`, `transfer`, `narrow`, `wait`, `cancel`, or `deny`; another peer cannot force transfer. Root-authorized action requires explicit recorded authority, not inferred approval.
4. **Outcomes:** `wait`, `retry`, `negotiate`, `transfer`, `release`, `narrow`, `cancel`, `deny`, `root_authorized`, or `already_done` where valid. A retry after contended use rechecks current state; denial/cancel does not silently retry.
5. **Completion:** temporary use releases; explicit transfer/long-term grant retains or reassigns according to recorded terms; release returns to prior recorded holder or idle/unowned unless recorded otherwise. Failure, cancellation, expiry, revocation, or root pause/stop cannot leave hidden held permissions.

## Lifetime + revocation

Support explicitly chosen one-shot, per-operation, turn/session, scoped recurring, durable-until-revocation, explicit-open, explicit-authorized, expiry, and long-term holding **only if** those choices map to canonical `authority` modes; do not expose extra aliases in kernel state. `once` is consumed exactly once. `session` ends at session end or revocation. `all` is matching permission in declared scope until revocation. `open` is fully open inside scope. `authorized` is concrete per-operation. Scope never widens.

Revocation checks active children, pending effects, in-flight process trees, queued workflow steps, leases, and already-started irreversible effects. Prevent later commits; cannot erase recorded events or fake undo for already-happened irreversible effects. Compensation is separate, explicit, authorized, and honest.

## Inspection + audit

`human_interface` full visibility can expand the concrete operation, original + rewritten args, scope, matching, source/provenance, checks + denials, constraints, required confirmation, effect class + reversibility, correlation, errors, omissions/redactions, and result. Approval cards and audit views show explicit gaps rather than secret content; redactions state kind/reason/scope. Append acquisition, contention, prompt, decision, transfer, release, revocation, expiry, check, rejection, and commit events; corrections append, never rewrite `history`.

## Adapters + shims

ComputerUse, Blender, Unity, OS, app, MCP, workflow, sandbox, remote, and external-software adapters use the same principal/scope/grant/check/record path. Map native permission names only when semantics match; mark unsupported, uncertain, irreversible, externally enforced, or unrecorded operations honestly. Domain checks add restrictions; they cannot bypass `authority`, `concurrency`, `trace`, `history`, root control, or full inspection. External effects not restorable internally remain irreversible.

## Required checks

- Free acquisition; idle release; temporary return; explicit transfer; explicit long-term grant; expiry; cancellation; revocation; root pause/stop; same-level contention; active-use contention; peer negotiation; narrowed scope; retry recheck.
- Scope attenuation; child revocation; ownership + active-use + ordering checks; stale approval; argument rewrite mismatch; missing confirmation; irreversible recheck; process-tree enforcement; no silent preemption; no silent apply; no fake undo.
- Recorded audit + full-visibility expansion; rejected calls; provenance; errors; redactions/omissions; correlation. Concrete test targets and generated schemas are implementation-level follow-ups, not current runtime claims.
