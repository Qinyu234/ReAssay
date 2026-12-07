# `authority`

Cross-cutting permission document. Not a tool schema.

**Owns:** host `root` sovereignty, read/write/exec permission, scope attenuation, ownership, grants, and irreversible authorization.
**Does not own:** concrete file atoms, concurrency ordering, trace storage, UI chrome, or workflow scheduling.

## Definition

`authority` is the **permission model**: which principal may read which scope, which writer owns which nodes, which execution runs under which grant, and which concrete operation needs human authorization. A model can propose actions; it cannot create or widen its own permission. Every principal derives from `root`, the host human, and only attenuates: `child = parent ∩ request`; parent revocation cascades; no grant exceeds what the grantor holds; no read, write, prose approval, plan, turn, workflow guard, model-emitted flag, classifier, instruction file, or ignore file implies permission.

**Root authority is forcible, not advisory.** `root` retains inspection, correction, revocation, pause, stop, denial, and restoration through recorded `history`; model proposals cannot override root, hide actions, weaken checks, or create hidden work. Ownership acquisition/release/transfer requires a recorded authority-valid transition; an unowned or idle node may be taken, an active-use node cannot, and no principal can take a node outside its scope. Temporary acquisition returns/releases to the prior recorded holder or idle/unowned state unless explicitly transferred; long-term holding requires an explicitly chosen recorded grant/transfer.

## Supported

| Family | Rule |
|---|---|
| **Read** | Default workspace scope is readable. Confidential scopes (secrets, private trees) are whitelist-only and deny-by-default. Scope is monotonic non-increasing across sessions, forks, compacts, and child spawns. Within readable scope, `workspace` / `context` shape attention by progressive disclosure, not extra ACLs. |
| **Write** | Ownership-based. An unowned or idle node may be taken; a node in active use cannot be taken. Ownership can be distributed, transferred, and destroyed; revocation applies before later commits. Exec is not implied by read or write. Human, IDE, tool, and external writes are observed, attributed, and never silently overwritten by model claims. |
| **Reversible exec** | Requires a grant. Default-granted under edit-like permission structure: scoped `allow`, `ask`, `deny`; matching how write/edit is authorized. `ask` requires the applicable concrete confirmation; `deny` refuses; scope still limits. |
| **Irreversible exec** | Requires a stricter explicit grant. Modes: `open`, `authorized`, `once`, `session`, `all`. They are **not synonyms**. Scope is still required and revocable; no mode widens scope, ownership, or future execution. Concrete operation, rewritten arguments, destination, effect class, reversibility, scope, and what cannot be undone are shown; typed confirmation is required where the selected mode requires it. |
| **Grant matching** | `open`: fully open inside scope; no per-operation restriction. `authorized`: concrete, per-operation authorization; rewritten args must match. `once`: exactly one concrete matching execution; consumed. `session`: matching permission in declared scope until session end or revocation. `all`: matching permission in declared scope until revocation. `session` / `all` do not mean outside scope; `open` does not mean outside scope; `authorized` does not mean prose approval. |
| **Concrete per-operation authorization** | Rewritten concrete argv / arguments plus any required typed confirmation, bound to that operation; concrete argv where applicable; invalid if rewritten arguments change. Per-operation `once` is consumed by exactly one execution; any per-operation authorization object is not reusable after mismatch, consumption, expiry, or revocation. Broader modes do not create per-operation checks not attached to them, but they never bypass checks their mode requires. |
| **Grant re-check** | Re-check `authority` on every workflow transition, session fork or rewind, child spawn, and effect commit. Old approvals do not travel. Approval of a plan, workflow `human` guard, or turn is not batch authorization for irreversible steps inside it; `all`, `session`, `open`, or `authorized` must be an explicit matching grant, not inferred. |
| **Exec envelope** | An exec grant covers the process tree it starts, including build, test, install, generator scripts, and network egress; a toolchain slot declares trust and egress class. Irreversible external push / purge / public egress from private data cannot be treated as reversible `history` rollback. |
| **History** | Authority changes never erase recorded events or rewrite snapshots. Failed or rejected calls remain auditable. No compensation is assumed for irreversible effects. |

### Contention + implementation boundary

A requested acquisition/takeover, revocation, transfer, or release checks current holder, active use, scope, and recorded state. Free/idle in-scope nodes can be taken. **Contended active use prompts; it is not silently preempted.** Same-level peers negotiate; conflicting requests are serialized and rechecked at commit. `wait`, `retry`, `negotiate`, `transfer`, `release`, `narrow`, `cancel`, `deny`, or explicitly recorded root-authorized action are possible outcomes only under recorded authority. No peer pressure, ordering by pushing hardest, silent override, or prose approval counts.

This document keeps principles + **compatibility/selection criteria**; concrete mechanics belong in lower-layer design. Prefer proven existing permission models, sandbox/grant vocabularies, conflict protocols, and reviewed shims; choose the smallest explicit extension only where no existing model can express the requirement. Selection preserves scope + matching + concrete args + confirmation + revocation + conflict + provenance + recheck + inspection, child attenuation, root control, active-use safety, reversibility honesty, and correlation. No parallel permission kernel. Survey-driven defaults + adoption choices are tracked in [`reference/capability_inventory.md`](reference/capability_inventory.md) until adopted; accepted modes are only those listed above.

## Basic / minimum units & syntax

**Units:** **principal** → **scope** → **capability** → **grant** → **authorization**.

| Unit | Role |
|---|---|
| **principal** | `root`, a session, or a child session making the request. |
| **scope** | Read roots, path predicates, mount bounds, secret references, destinations, operation matching. |
| **capability** | `read`, `write`, `exec`. |
| **grant** | Attenuated permission with matching, scope, lifetime/recurrence, conditions; revocable. Reversible modes are `allow` / `ask` / `deny`. Irreversible modes are `open` / `authorized` / `once` / `session` / `all`. |
| **authorization** | Concrete human decision bound to one concrete irreversible operation; per-operation authorization object, when used, is invalid on argument mismatch and consumed as its mode requires. `authorization` unit name does not rename an `authorized` grant. |

**Not compatible by design:** prose-only approval; `authorized` inferred from plan/prose; model-emitted approval flag; classifier as authorization; `once` / `session` / `all` / `open` treated as synonyms; `always` legacy name; `session` or `all` widening scope; child scope wider than parent; ownership inferred from read access; silent external overwrite; fake irreversible undo.

## Extension boundary

Future ACLs, remote or object roots, shared editing, taint and quarantine, endpoint grants, sandbox levels, secret references, expiring tickets, and human presence leases may extend authority. Survey-driven approval habits — which classes default to `open`, `authorized`, `once`, `session`, or `all`, and how the choice is presented — are tracked in [`reference/capability_inventory.md`](reference/capability_inventory.md) until adopted. Implementation mechanics such as HLC order, leases, resource tables, and OTel rows belong to `concurrency`, `trace`, or engineering specs, not this permission statement.

## Not owned

- Concrete filesystem and workspace atoms: [`filesystem.md`](filesystem.md), [`workspace.md`](workspace.md)
- Model call schemas and aliases: [`model_actuation.md`](model_actuation.md)
- Concurrency ordering and conflict resolution: [`concurrency.md`](concurrency.md)
- OTel-shaped projection: [`traceability.md`](traceability.md)
- UI places and approval chrome: [`human_interface.md`](human_interface.md)
- Workflow scheduling and recorded transitions: [`workflow.md`](workflow.md)
