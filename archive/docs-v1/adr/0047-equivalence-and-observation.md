# ADR-0047 Equivalent information, observation, and internal instruction streams (the ES boundary after the counterexample attack)

> **Terminology note (2026-11-16)**: historical wording in the body (e.g. world / 「世界」/「指令」/「记录→视图→操作」) is kept unchanged. Current narration follows the banned-word list and standard-word main column in [../reference-es.md](../detail/reference-es.md) §0; for mechanism truth see [../contract.md](../contract.md).

Status: accepted (design constraint; not scheduled for implementation, no code change)

> **Scope limitation (2026-11-15 follow-up, the user's clarification "to be precise")**: the **backtest unit in this repo is `Command`** — `forward`/`backward` are instruction-level `apply(c,W)` / `apply(inverse(c),W)`, walking backward on a chain prefix to the fork point and forward along the other arm, **without re-executing the program**; the comparison domain is still the world first difference (`ADR-0017`), so backtest and A/B are the same instruction-level replay machine. Therefore the definition of equivalent information in §2, "backtest = re-execute the program with another configuration ⇒ program equivalence undecidable" in §3, the re-run counterexample in §4, and the observation↔instruction binding in §6 all describe **the other program-level backtest path (which this repo does not take)**: the analysis still holds, but **it does not constitute a constraint or precondition for this repo's backtest**. Events and concurrency are, per the user's basis, the **surface layer**: still appended (`ADR-0046` "all records" unchanged), but they do not enter `fold`, do not enter the comparison domain, do not enter the judgment domain, and carry no reproducibility contract; concurrency keeps only the surface fact of the `seq` total order (append order = execution order). This limitation does not withdraw §5 "observation is not truth"; it narrows its responsibility. Nor is it debt "to be filled later"; it is explicitly out of scope. The positive statement of this repo's basis is in [`0048`](0048-command-level-replay.md); the division between the grammar layer and formal verification is in [`0049`](0049-grammar-and-proof.md).

## Context

On 2026-11-15 the user asked to attack the "ES essence = schema + appendonly" framework with counterexamples, asking four things: what equivalent information is; how the timing of events in the architecture is handled; whether an event is an observation of the existing world or a description of the internal instruction stream; and if it is a stream, whether program equivalence information is needed. This ADR records the attack conclusions, the withdrawals, and the corrected boundary.

## 1. Withdraw three sentences from the previous round

| Claim | Verdict |
|---|---|
| "external call return values are written as in-chain facts, and at replay the recorded value is used as a stand-in" | withdrawn: insufficient, and no temporal binding |
| "there is no replay-specific code path" | withdrawn, **program-level backtest only**: that kind of backtest is **fold + one new execution**; this repo's `Command`-level backtest does not re-execute the program, see the scope limitation at the top |
| "`event` = irreversible external effect" | withdrawn as an architectural definition: four classes are mixed in the repo |

## 2. Definition of equivalent information

**Equivalent information = the minimal set of inputs that must be added to the chain so that `fold` produces the same world on replay**, i.e. "the observable result of all downstream reads", not "what the call returned".

| What downstream reads | Covered by the return value |
|---|---|
| the return value itself | yes |
| return timing, failure/timeout/partial return | no |
| files the call also writes | no |
| the world preimage at call time, cwd / env / randomness source | no |

In-repo evidence: the products of `src/external/{cargo,git,go}.rs` go through `engine.execute(Command::redirect(...))`, while `net/get` at `src/machine.rs:2523` only emits `EventKind::External`, with no instruction. Same `EventKind::External`: one path is accompanied by a world write and one is not ⇒ **event semantics depend on the call site and cannot serve as a contract for input stand-ins**.

## 3. The fold / backtest divide (the most important)

| | Object | Needs a program equivalence proof? |
|---|---|---|
| `fold` / replay | only `apply(instruction)`, fixed pure functions | **no**, the chain suffices |
| backtest | change configuration, **re-execute the program** | **yes, and undecidable** |

The "append again" in "same schema, start from the same tip, change configuration and append again" conceals the earlier execution. The solution is not to do an equivalence proof but to **cancel the object that needs proof**: narrow the program's reads outside the chain to an enumerable, recordable interface, dropping equivalence from "the whole program" to "this interface".

## 4. Counterexample: internal-stream-type events are undecidable

`if grep -q X f; then A; else B; fi`, with `Decision: hit X → A` recorded in the chain. After a configuration change `f` differs ⇒ the program would take B: following the chain turns the backtest into reciting history; re-running requires proving "all observable behavior of program P under input I = record R", which is program equivalence (undecidable at the Rice-theorem level), and feeding the historical decision to replay = look-ahead bias. **Internal-stream-type events are useless for backtest and harmful for A/B.**

In-repo evidence: `EventKind = External/Outbound/Decision/Read` at `src/monitor.rs:13-19`, and `src/monitor.rs:158-162` makes all four **only count** in fold; but `src/plan.rs:286` uses `EventKind::Read && READ_CONTRACT` to rebuild the plan/call relation, and `ExternalRunIntent` at `src/kernel/compilers.rs:62` is "do not exec the host, only produce an external run intent". The same kind doubles as "unreconstructible observation" and "internal stream data source" — the equivalent-information boundary breaks there.

## 5. Ruling: event = bounded observation, and not truth

| | Observation | Internal instruction stream |
|---|---|---|
| Semantics | what was read (**input side**) | why it went this way (program internal state) |
| Consequence of entering the chain | as truth ⇒ dual truth, violating P0; can only be an **input stand-in / assertion** | needs an equivalence proof ⇒ undecidable + look-ahead |
| For backtest | useful | useless or even harmful |

Converges to three classes:

```
instruction : fact of writing the world (the only input to fold)
observation : what was read (a field of a record, not a stream of its own)
denial      : refused operation (negative space, first-class kind)
```

`ExternalRunIntent` / `Decision` are demoted to observation or deleted; `Read` being used by plan as relational data shows that what it wants is a new kind of schema or the payload of an instruction, not an event. "Because X, go A" need not be recorded: a deterministic program computes it itself, and model output is an external observation.

## 6. Timing and binding

An observation that forms its own stream has no idea whom to feed on replay; other records can be concurrently inserted between it and the instruction that consumes it.

The repo already has the right answer: `execute` does `inverse` first, then `apply`; `inverse(&self, workspace)` reads the preimage and **encodes the preimage into the instruction's inverse value** (`src/instruction.rs:719` test) — observation and write naturally sit in the same append frame. If an observation does form its own stream, `expected_tip` must pin "observation → instruction" as an adjacent, non-insertable pair. **This is not infinite regress; it replaces the undecidable program equivalence problem with a decidable binding-correctness problem** (provable with hash + expected_tip); it is also the second use of `expected_tip`.

## 7. What to hold after the amendment

| | Hold | Versus the previous round |
|---|---|---|
| P0 | no third mechanism: views / permissions / scheduling / pipeline / UI are all callers of fold or append | kept |
| P1 | correctness moved forward to the append entry, `expected_tip` (simple admission) | **downgraded**: admission itself is kept; "pinning observation↔instruction binding" is an argument of program-level backtest and is not needed by this repo's surface layer |
| P2 | the only truth of fold = instruction; observation is not truth | **new**, replaces "event is an external effect" |
| P3 | **this repo's backtest = `Command`-level forward/backward replay** (no program re-execution); the comparison domain is still the world first difference (`ADR-0017`) | **rewritten**; "reads outside the chain must go through a recordable interface" holds only for program-level backtest and **exits this repo's scope** |
| P4 | judgment (approve / reject / incomparable) is a pure function on the chain | kept, **scope narrowed to judgment, not extended to execution** |
| P5 | denials are replayable (`denial` first-class kind) | kept |
| P6 | all records ≠ every record carries all fields | kept |

## 8. Boundary

Not scheduled, no code change. A/B stays strategically frozen; `ADR-0017`'s three prohibitions unchanged; `ADR-0038`'s STOP not lifted. The old statements "`event` = irreversible external effect" in `ADR-0045` §9, `docs/01-prd.md` and `docs/05-entities.md` are corrected in place by this ADR. The two-valued `trial::first_difference` and the `incomparable` gap remain open (`ADR-0046` open item ②).

## Open

① whether observation is a payload field or a separate kind; ② how the four `EventKind` classes split / deprecate; ③ tip / disk consistency assertion: **STOPPED** — the user ruled that disk modification trusts OS kernel interception, this repo makes no tip assertion (see [`../open-questions.md`](../detail/open-questions.md) B2, [`../decision-plan-build-reuse.md`](../detail/decision-plan-build-reuse.md)); the live path still reads the preimage from disk; ④ how the other arm's instruction sequence is referenced as an object on the chain (the fork point must be reproducible). "The shape of the recordable read interface" and "the granularity of external return value binding" have exited this repo's scope along with program-level backtest.
