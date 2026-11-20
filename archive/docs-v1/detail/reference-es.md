# Standard ES + CQRS comparison and terminology mapping

Updated 2026-11-16. **Reference material, not a decision, and not scheduled.** Current mechanism see [`contract.md`](../contract.md), in-repo disambiguation see [`01-prd.md`](01-prd.md) §Terminology, decisions see [`adr/README.md`](../README.md).

Framing: naming follows mature Event Sourcing / CQRS implementations (Fowler 2005 / [Microsoft Learn, CQRS](https://learn.microsoft.com/en-us/azure/architecture/patterns/cqrs) / [Event Sourcing](https://learn.microsoft.com/en-us/azure/architecture/patterns/event-sourcing)). **The narrative borrows industry terms first**; a qualifier is added only where names collide. Old in-repo words are demoted to **deprecated aliases** (for migration); authoritative narrative does not use them as first-class names.

## 0. Banned words and non-naming (2026-11-16)

| Banned as a first-class name | Use instead | Note |
|---|---|---|
| **`world` / `World` / "世界" (world) branding** | **not named**. Say "FS+SQL protected contents", "`(path, bytes)` snapshots under the gitignore-shaped protection surface", "protected tree" as needed | plainly = a gitignore-shaped protection surface + an FS+SQL mixed structure that grows with A/B-able registration scripts; **not** a domain abstraction layer |
| in-repo type name `Command` (historical; now `StoredEvent`) used to mean "command" | **stored event** (difference-form Event + explicit inverse) | **same name, opposite meaning** to the standard Command (intent, never stored) |
| in-repo `event` used to mean "event" | **observation** (bounded observation) | misaligned with the standard Event (a state change that has happened) |
| `instruction` as a third vocabulary | merge into the **stored event** narrative | the code module name may stay during the transition |
| "changing the world" | the **projection state change** caused by a write-side append / writing FS+SQL protected contents | — |
| "record → view → operation" as branded three-layer names | **Event store → Projection (read model) → Command path (`can`)** | structure unchanged, words swapped for standard ones |

**The only self-invented construct still allowed**: `denial` entering the chain + `can(op, V)` as a first-class projection.

**Discipline**: stop writing "borrow only the structure, not the terms". The comparison table keeps old word → standard word for migration; new documents use the standard words.

## 1. Event Sourcing + CQRS (this repo's kernel)

Write side: append-only **event store** = write model + the only truth. Read side: `V = fold(store)` = **projection / read model**, disposable and rebuildable. Responsibility separation inside a single data store = CQRS *foundational level* (Microsoft Learn). No physical read/write store separation / message middleware / outbox.

Only self-made: `denial` + `can(op,V)`. Not borrowed: CloudEvents, Aggregate, Saga, Process Manager.

## 2. Standard-term main column (authoritative narrative uses this column)

| Standard term | In-repo landing (narrative) | Deprecated alias (do not newly write) | Primary source |
|---|---|---|---|
| **Event store / Event log** | append-only chain (`seq` / `prev_hash` / `hash`) | separately branding "记录层" (record layer) | Fowler 2005; MS Learn CQRS+ES |
| **Event** (has happened, difference reversible) | the forward/inverse paired facts written to the chain | `instruction`; former type name `Command` | Fowler: only differences can be reversed |
| **Observation** | bounded observation (what was read); does not enter the comparison-domain truth | in-repo `event` / `EventKind` mixed together | see [`0047`](../adr/0047-equivalence-and-observation.md) |
| **Command** (intent, rejectable, **not stored**) | write-side intent + the `can(op,V)` decision path | do not equate with the in-repo `StoredEvent` type | MS Learn / Greg Young |
| **Projection / Read model** | `V = fold(store)`; `reassay model` four fields | — | MS Learn; Fowler derivable state |
| **Revision / consistency token** | last `seq`+`hash` (the code field may still be called `tip`) | calling revision a "world hash" | SpiceDB ZedToken structure |
| **expected-version** | optimistic concurrency (parts in place, entrance not fully wired) | — | Event store convention |
| **FS+SQL protected contents** | `(path, bytes)` plus the SQL subset under the gitignore-shaped protection surface; grows with registration scripts | **`world`** | user 2026-11-16: not named |
| **denial** + **can(op,V)** | rejections enter the chain; the decision is a projection | — | **the only self-made pieces** |

**Borrowed**: `fold/apply`, disposable projection, revision, expected-version, difference events, CQRS read/write responsibility separation, multiple time-lines (fork / backtest are native to ES).

**Not borrowed**: CloudEvents, Aggregate / Saga / Process Manager, read/write store separation + message middleware.

## 3. Name collisions (a qualifier is mandatory)

1. **Standard Command** ≠ the in-repo `StoredEvent` (formerly `Command`): the latter ≈ **stored event**. In new documents, "command" = the intent path; when speaking of on-disk primitives = stored event.
2. **Standard Event** ≠ the old in-repo word `event`: the latter = **observation**.
3. **The projection field** has been renamed `contents` (same JSON key); the narrative calls it "FS+SQL contents snapshot". The in-repo type `StoredEvent` = an on-disk difference fact; **do not** confuse it with `std::process::Command` (starting a process) or the standard CQRS Command (intent).

## 4. Component wiring (industrial naming)

| Standard component | In-repo implementation clue | Status |
|---|---|---|
| Event (stored) | `Record.kind=instruction` + forward/inverse | on the chain |
| Observation | `Record.kind=event`; should converge to observation | on the chain; four kinds mixed, to be split |
| Rejection → denial | `Record.kind=denial` | self-made; on the chain |
| Command path | `Engine` / `KindSet` / the designed `can(op,V)` | `can` not wired to Engine |
| Event store | `events.jsonl` + `verify_chain` | expected-version not wired to the entrance |
| Projection | `reconstruct_*` / `reassay model` | F06 delivered |
| Snapshot cache | `checkpoint` / `trial::snapshot` | disposable |

## 5. Correction notes

- **2026-11-16 semantic alignment**: the first-class name `world` is abolished; the narrative switches to industry terms; the old "borrow only the structure, not the terms" is withdrawn. Historical ADR bodies are not rewritten; conflicts see the banner at the top or this document.
- 2026-11-15: ES → ES+CQRS; withdrew "do not borrow CQRS".
- `0047` / `0048` / `0049`: mechanism details see [`contract.md`](../contract.md); open items see [`open-questions.md`](open-questions.md).
