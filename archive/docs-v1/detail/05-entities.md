# Entities and interaction

Updated 2026-11-16. **This document is the sole authority for entity meaning and interaction**; banned terminology in [`reference-es.md`](reference-es.md) §0, disambiguation in [`01-prd.md`](01-prd.md), ordering in [`02-priority.md`](../02-priority.md), mechanism in [`contract.md`](../contract.md).

## Three layers and the underlying facts (already differentiated)

Entities are placed by **Event store / Projection / Command path**. The three underlying facts are in [`contract.md`](../contract.md) §2: **do not coin the name `world`**—protected content = the FS+SQL hybrid structure under a gitignore-shaped surface.

In one sentence: **protected content is only `(path, bytes)` (and SQL); truth is only the event store; everything else is projection.** Snapshots are disposable; reads enter the chain as observations; stored events persist `(forward, inverse)`; `undo` = append compensation.

## Entities (no additions, no removals; surfaces monotone)

| Entity | What it is | What it is not | Writes it | Reads it |
|---|---|---|---|---|
| **FS+SQL protected content** `FsWorkspace` | the full set of `(path, bytes)`; the hidden markers live under the state root, outside the subtree | the **`world` abstraction**; a disk-image brand | `apply` of stored events | read paths, `verify`, shadow merge |
| **Event store** `Monitor` | append-only stream | a database; a rewritable file | `Engine` | `verify`, `timetravel`, `records` |
| **stored event** `StoredEvent` (record kind `instruction`) | 12 variants, paired forward/inverse | standard Command; observation | `Engine::execute` | replay, `undo` |
| **observation** | bounded observation; does not constitute FS+SQL truth ([`0047`](../adr/0047-equivalence-and-observation.md)) | standard Event | `Engine::event`, `log_read` | forensics / replay input |
| **refusal** `denial` | entry-point refusals enter the chain | silent discard | `deny()` | `verify` counts |
| **plan** | syntax matching table | execution result | `plan::compile` | forensics |
| **PlanMap** | `plan_id → call id` | seq interval | `run_planned` | join |
| **atom call** `AtomCall` | one stored event + `τ` + inverse | a script line | decomposer | scheduler |
| **τ** | declared instant | execution instant | decomposer | `order()` |
| **scheduling** `order()` | layered by τ and commutativity | executor | — | future concurrency |
| **Kernel** | service table / gates / HLC / dangerous authorization | protected content; another chain | `Engine` | — |
| **shadow** (T0b) | a copy of protected content where external commands run | truth itself | temporary before merge | during merge |
| **VCS state** (T0b) | `<state>/vcs/` | protected content | git | git |
| **pre-substitution** | replace with registered atoms | interactive approval | `kernel::compilers` | execution |
| **dangerous authorization** | irreversible five steps | T0b admission | `kernel::danger` | — |

## Entry identity check (no longer a permission source)

The four roles / `Rights` of [`0044`](../adr/0044-registration-is-a-role.md) degrade to an **entry identity check** (to prevent forged sources): it only answers "can this operation be decided from the current `V`", no longer "what does the component belong to, what are the registration conditions". Permission is defined by `can(op,V)`, not by role.

| Role | Can write protected content | Can produce stored events | Can emit observations | Who |
|---|---|---|---|---|
| **Kernel** | no | no | yes | the kernel itself, unique |
| **Primitive** | **yes** | yes | yes | `fs`, `sql` |
| **Adapter** | no | yes | yes | `compiler.{rust,go,py,ts}`; later git/cargo |
| **Endpoint** | no | no | yes | `emitter`, `listener` |

**Adapters never get write permission**: they replace external actions with `fs.*` instructions; what really writes protected content is the primitive. The table above is an entry identity check, not a permission table.

## Term disambiguation

Borrow only the structure, not the nouns.

| Word | In-repo meaning | Standard / old meaning |
|---|---|---|
| `event` | bounded observation ([`0047`](../adr/0047-equivalence-and-observation.md)); four kinds mixed, not "irreversible external effect" | standard ES Event = a fact that a state change has occurred |
| `instruction` | two faces of the same thing as `StoredEvent` (record kind / type name), with forward/inverse, ≈ standard Event + explicit inverse | standard ES Event |
| `MCP request surface (old sense)` | converged into **request / tool surface** ([`0022`](../adr/0022-light-mcp.md)) | five senses void; no longer means "post-model-return processing" |
| `MCP (user's new sense) = CommandCompiler` | the existing word for post-model-return processing | supersedes the old sense above |

**Three-part split** (user framing): `model server` / `context worker` / MCP (user's new sense) = `CommandCompiler`; the request/tool surface is separately called the MCP request surface; PI may reference it. The three parts are `Endpoint` labels of [`Bus`](../adr/0030-kernel-meta-registry.md) (`ModelServer` / `ContextCompiler` / `CommandCompiler`, not occupying the service table), **not registration entries**. Seam `emits/records` shape table: [`seam-three-blocks.md`](seam-three-blocks.md).

## Comparison and rollback

| Thing | Positioning |
|---|---|
| `trial::snapshot` / `checkpoint` | **pivot** for comparison and rollback, not a data source; snapshots are disposable, truth remains the append-only log ([`12`](12-evaluation-criteria.md), [`0032`](../adr/0032-reuse-boundaries-yolofs-wal-snapshot-sandbox.md)) |
| `trial::first_difference` | compares `Option<&Vec<u8>>` of `BTreeMap<String, Vec<u8>>`, takes the lexicographically first difference; outputs "path + existence on both sides", no score field |
| `verify` | rebuilt protected content == on-disk snapshot, strict equality not containment |

**The projection is an observed object, not a comparator**: `V` / `reassay model` serve observation only and do not participate in `first_difference` / `verify` decisions. Warp direction: no code pull, not connected for now; keeps only "return `(chain, first-difference, verify matched)`, not a score" ([`adr/0045`](../adr/0045-projection-first.md) §7).

## Lifecycle of a script

```
script
  → machine::parse        line by line → Step (bash-shaped surface; bad lines degrade to Unsupported)
  → plan::compile         pure syntax matching, touches no protected content, writes no chain
  → run_planned           execute line by line; each step first allocates a call_id to PlanMap
  → [T0b] pre-substitute  external commands → controlled form; refuse if invalid
  → Engine::execute       registry.admit → inverse(pre-image) → apply → enter chain
  → chain                 instruction / event / denial
  → undo / verify / timetravel
```

`cd` is settled at **parse time** into a path prefix; it produces no chain record and has no inverse. The direction of `if` is **not recorded**: the condition is a pure function of protected content, and the content at stored event k can be rebuilt from the chain.

## Where T0b plugs in

```
intercept → pre-substitute → shadow → merge → the same chain
```

Writes of external commands **do not go directly into protected content**: the command runs in a copy of protected content first, then the differences between the copy and the real protected tree are persisted as `fs.*` instructions, with the inverse taken from the real protected tree pre-image. So "external tools" are no different from ordinary write commands as far as the chain is concerned—this is the only reason it is worth the detour.

The `git`↔`fs` mapping table does **attribution and explanation** only, not execution mechanism (`<state>/maps/tool_fs.tsv` + schema `tool_fs_map`).

## Invariants

1. Protected content contains no directories, metadata, links, or dot paths.
2. Every instruction that writes protected content must have an inverse; if it cannot be computed, refuse at the entry point.
3. The chain only appends; `verify` is strict equality, not containment.
4. Reads also enter the chain, but only the digest is recorded.
5. plan carries neither execution results nor decisions.
6. Operations without an inverse must pass the five-step authorization; unrepresentable ones are refused directly at the entry point.
7. External processes must not write protected content directly.
8. Any new verb must first ask whether bash has a same-name same-meaning verb; if not, do not invent one.
9. **Reversibility is a constraint, not a goal** ("reversibility was never the problem"; [`00-goal.md`](../00-goal.md) G2 "good enough, not aiming at extreme reversibility"): reversibility holds only inside the model—file writes inside the subtree are reversible; writes outside the subtree, clock, environment variables are only recorded as events, not guaranteed; processes and network are closed where they can be closed, and what cannot be closed goes through five-step authorization ([`0043`](../adr/0043-reversibility-model-boundary.md)).

## No longer written / deleted

- **`decision` events**: no longer written. `verify` still prints `decisions=`, a leftover counter from decoding old chains; new chains always show 0.
- **plan's decision points**: withdrawn ([`0039`](../adr/0039-decision-points-in-chain.md) correction).
- **Render layer**: the whole layer deleted ([`0038`](../adr/0038-delete-render-layer.md)).
- **Old instruction names and old kind values**: `fs.write`/`fs.edit`/… have all been replaced, with no aliases left; old chains no longer decode.
