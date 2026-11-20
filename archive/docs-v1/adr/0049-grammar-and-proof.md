# ADR-0049 Grammar-layer limits, formal verification, and component boundaries

> **Terminology note (2026-11-16)**: historical wording in the body (e.g. world / 「世界」/「指令」/「记录→视图→操作」) is kept unchanged. Current narration follows the banned-word list and standard-word main column in [../reference-es.md](../detail/reference-es.md) §0; for mechanism truth see [../contract.md](../contract.md).

Status: accepted (design constraint); **the "grammar × formal proof" complementary mechanism is open** (the user stated explicitly on 2026-11-15 21:11 that "the concrete mechanism is not written yet"; this document does not invent one)

**Split (2026-11-15)**: this document keeps only decisions and boundaries; the current mechanism is in [`../contract.md`](../contract.md) §7–§8, open items and the gap registry in [`../open-questions.md`](../detail/open-questions.md) §A, §E. The original section numbers are kept as pointers; historical references remain valid.

## Context

The user ruled "after-the-fact checking is the worst; grammar-level restriction is the sensible one; limits on expressive power can now be well borrowed by the agent", then added "grammar restriction, in my mind, works together with formal proof as complementary operations, but the concrete mechanism is not written yet". This document gathers the conclusions scattered through the work log in the second half of 2026-11-15 into the current basis; record shape and backtest basis see [`../contract.md`](../contract.md) §3–§5.

## 1. This principle is already in the authoritative docs; it is not a new decision

`docs/02b-t0b-external-tools.md:13` "admission = compile-time pre-substitution, not interactive approval… reject that one if the substitution is illegal", `:16` "review is folded into pre-substitution; there is only one legality criterion — whether the entire world impact of this command can be written as registered `Command`s; if it cannot be written, it is illegal"; `02-priority.md` A1 first item "reject at the entry"; `03-fs-command-map.md:24` the reason for rejecting `chmod`/`chown`/`ln`/`stat` is word for word `not representable: the world is (path, bytes)`; `02b:44` "the criterion uses structure, not content scanning", naming the denylist equivalent `langrun` that can be bypassed with `getattr`.

## 2–3. Three-layer reordering and "the agent can borrow past" (split out)

The grammar layer seals expressibility, the admission layer narrows, the after-the-fact layer is the worst (including "worst" being provable, the position of `can(op,V)`), "grammar defines the state space, composition defines reachable paths", the one cell the after-the-fact layer cannot fully delete: full text in [`../contract.md`](../contract.md) §7.

**Direct consequence (decision)**: the hard-coded system message in `crates/reassay-model/src/client.rs:93-96` ("No pipes, no &&/||, no cargo/curl/python") is a natural-language prohibition that relies on model obedience and is re-injected on every request — the worst form of the after-the-fact layer (not checking late, but not checking at all, only asking the other side not to do it). Per this principle it should be **truly deleted** rather than reworded or strengthened; intercepting the grammar itself is already the only expressible shape. Not scheduled; registered in [`../open-questions.md`](../detail/open-questions.md) §E.

## 4. Grammar × formal proof: the complementary boundary (split out)

**Decision**: grammar seals **expressibility** (correct by construction), formal verification seals **reachability** (state-dependent properties, algebraic laws, protocols); the object is limited to this repo's core `schema + append + fold`, not the replayed program; both must happen at compile time / before admission and **must not be made an after-the-fact gate**. The table, "proof → tighten grammar → shrink the proof space", the objects that cannot be verified and the counterexamples in both directions see [`../contract.md`](../contract.md) §7.

**Five open items** (how the grammar layer produces provable propositions, in-chain versus out-of-chain ownership of proof artifacts, old proofs invalidated after a grammar change, reject the append versus fail at compile time, order of introducing TLA+ / Lean): see [`../open-questions.md`](../detail/open-questions.md) §A. Not scheduled; no `specs/` is built.

## 5. Component / workflow boundary (split out)

Static registration, binding definition version, `mcp_tools.rs` must not count as kernel registration, driver contract versus `can(op,V)` division, the three workflow classes by collapsing source location, class 4 not scheduled and no interfaces reserved, external UI principles must not be made an automatic scorer: full text in [`../contract.md`](../contract.md) §8.

## 6. Known gap registry (split out)

"Grammar seals only verbs, not parameters", "context is not absolute control", "local inference can only disguise", "the direction of loosening" and the candidate actions: full text in [`../open-questions.md`](../detail/open-questions.md) §E. Registry only; not scheduled.

## 7. The one cell the after-the-fact layer cannot fully delete (split out)

See [`../contract.md`](../contract.md) §7: after-the-fact checks on internal products = the worst; integrity checks on external input = necessary.

## 8. Boundary

Not scheduled, no code change. The A/B strategic freeze, [`0017`](0017-ab-target.md)'s three prohibitions, the [`0038`](0038-delete-render-layer.md) STOP and the [`0029`](0029-kernel-compilers-draft.md) freeze of the three pipeline compilers are all not lifted; the [`0045`](0045-projection-first.md) projection acceptance is still the precondition for unsealing. This document only gathers established basis and known gaps; the concrete mechanism of "grammar × formal proof" stays open, with no presumed solution.
