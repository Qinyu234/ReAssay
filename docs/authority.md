# `authority`

Cross-cutting permission document. Not a tool schema.

**Owns:** host `root` sovereignty, read/write/exec permission, scope attenuation, ownership, standing grants, and irreversible authorization.  
**Does not own:** concrete file atoms, concurrency ordering, trace storage, or UI chrome.

## Definition

`authority` is the **permission model**: which principal may read which scope, which writer owns which nodes, which execution may run without prompting, and which operation needs a concrete human authorization.

## Necessity

A model can propose actions, but it must not own the right to perform them. Without one explicit authority model, read scopes leak through child sessions, write ownership becomes last-writer-wins, and irreversible execution is approved by prose instead of concrete arguments.

## Supported

| Family | Current rule |
|---|---|
| Root | The host human is `root`: the sovereign principal and the only source of authority. |
| Read | A hard scope (secrets, private trees); monotonic non-increasing down sessions, forks, compacts, and child spawns. |
| Write | Ownership-based; ownership can be distributed, transferred, and destroyed; a grant never exceeds what the grantor holds. |
| Exec | Separate from read and write. Reversible execution may run inside current scopes under a grant; irreversible execution needs concrete authorization. |
| Grant lifetime | Reversible grants may be `once`, `session`, or `always` (a scoped standing rule); all are revocable. |
| Child scope | Child = parent ∩ request. Never widens; parent revocation cascades. |
| Irreversible authorization | Rewritten concrete argv plus typed confirmation, bound to that argv; single-use, never a standing grant, never batchable. |
| External edits | Human, IDE, and tool writes are observed, attributed, and never silently overwritten by a model claim. |
| History | Authority changes never erase recorded events or rewrite snapshots. |

**Not compatible by design:** prose-only approval; an `always` rule that covers irreversible effects; a model-emitted approval flag or classifier acting as the authorization signal; ignore or instruction files as ACLs; child scopes wider than parent; ownership inferred from read access.

## Basic / minimum units & syntax

**Units:** **principal** → **scope** → **capability** → **grant** → **authorization**.

| Unit | Role |
|---|---|
| **principal** | `root`, a session, or a child session making the request. |
| **scope** | Read roots, path predicates, mount bounds, or secret references. |
| **capability** | `read`, `write`, or `exec`. |
| **grant** | Attenuated permission with a lifetime; may be standing and revocable. |
| **authorization** | Single-use human decision bound to one concrete irreversible operation. |

### Current rules

1. `root` is the source. Every other principal derives from it and may only attenuate.
2. Read scope is explicit and default-deny, and it is a hard boundary for secrets and private trees. Inside an authorized scope, attention is shaped by progressive disclosure in [`workspace.md`](workspace.md) and [`context.md`](context.md), not by extra ACLs.
3. Write defaults to no ownership. Ownership can be distributed, transferred, and destroyed; revocation applies before later commits.
4. Exec is not implied by read or write. Reversible execution may run under a `once`, `session`, or `always` grant; irreversible execution fails closed until authorized. An exec grant covers the process tree it starts, including build, test, install, and generator scripts and their network egress; a toolchain slot declares its trust and egress class.
5. An irreversible authorization is invalid if the rewritten arguments change, and it is consumed by exactly one execution.
6. A grant is scoped and revocable. It never widens scope, ownership, or future execution, and an `always` rule never covers an irreversible class.
7. Approval of a plan, workflow gate, or turn is not a batch authorization for the irreversible steps inside it.
8. Authority is re-checked on workflow resume, step, session fork or rewind, and effect commit; old approvals do not travel.
9. Authority decisions never erase recorded history.

## Extension boundary

Future ACLs, remote or object roots, shared editing, taint and quarantine, endpoint grants, sandbox levels, secret references, expiring tickets, and human presence leases may extend authority. Survey-driven approval habits — which classes default to `session` or `always`, and how the choice is presented — are tracked in [`engineering/proposals/data_pipeline.md`](engineering/proposals/data_pipeline.md) until adopted.

Implementation mechanics such as HLC order, leases, resource tables, and OTel rows belong to [`concurrency.md`](concurrency.md), [`trace.md`](trace.md), or engineering specs. Keeping the permission statement here prevents an implementation detail from becoming a second constitution.

## Not owned

- Concrete filesystem and workspace atoms: [`filesystem.md`](filesystem.md), [`workspace.md`](workspace.md)
- Model call schemas and aliases: [`model_actuation.md`](model_actuation.md)
- Concurrency ordering and conflict resolution: [`concurrency.md`](concurrency.md)
- OTel-shaped projection: [`trace.md`](trace.md)
- UI places and approval chrome: [`human_interface.md`](human_interface.md)
