# Kernel contract · Ports, grammar, and components

Updated 2026-11-16. Split out of [`../contract.md`](../contract.md) §6–§8; the entry remains the contract index. Not a decision, not scheduled. Open items in `open-questions.md`.

## 1. Ports

Source: ADR-0048 §4, ADR-0046 §4.

A port = a **trigger/end condition**; it owns no data. A connection = a control-flow condition edge (upstream ends ⇒ triggers downstream); it carries no data. A submodule = conditional nesting, not an inverse scope (the latter is defined by the instruction's `path`). The graph is the control-flow surface; truth is in (path, bytes). A model issuing an instruction = trigger; acceptance complete = end.

Withdraw "port ownership" and "dependency edges given by port binding"; "record everything" records conditions and condition edges. Multiple inputs/outputs ⇒ directed graph; nodes are black boxes.

## 2. Grammar layer / admission layer / after-the-fact layer

Source: ADR-0049 §2, §7.

| Layer | Test | In-repo | Conclusion |
|---|---|---|---|
| **Grammar layer** | shape/state dimensions | `StoredEvent` 12 variants, `KindSet::admits`, `FS_VERBS` 21 words, compile-time pre-substitution | **the only one that should carry constraints** |
| **Admission layer** | state/history-dependent | `can(op,V)`, `registry`'s three checks, `expected_tip` (not connected), `0034` five steps | cannot be eliminated but **shrinks**; `V` is a pure function and replayable |
| **After-the-fact layer** | can only error/compensate/retry | `verify_chain`, `04b:22` static scan, `crates/reassay-model/src/client.rs` natural-language system prompt, `scripts/strip_comments.py --check` | **worst** |

**"Worst" is provable**: append-only ⇒ a mistake that lands on the chain cannot be deleted, only compensated by appending ⇒ the chain grows and the fork point is polluted. The grammar layer makes illegal operations produce not even a `denial` ⇒ ADR-0019's scope shrinks.

`can(op,V)` = "the decision for the remainder of the grammar layer"—the correct reading of the structure section of `00-goal.md`, not raising ADR-0044 `Role/Rights` back to a permission source. **Permissions follow the user and are decided by `can(op,V)`, not statically bound to a view** (see [`ui-feature-audit.md`](../research/ui-feature-audit.md) §0).

**"An agent can borrow its way through"** (ADR-0049 §3): the grammar restricts **single-step semantics/state dimensions**, not the set of terminal states—`chmod` ten thousand steps cannot create a mode bit, and arbitrary bytes are reachable via `echo/redirect/sed`. What is borrowed through is **path length**, not a new state dimension.

> **Grammar defines the state space; composition defines reachable paths.**

**The after-the-fact layer is not fully deleted**: `verify_chain` detects external tampering with the chain file, not operation legality; `strip_comments --check` also faces external input. **After-the-fact checks on internal products = worst; integrity checks on external input = necessary**.

**Grammar × formalization** (ADR-0049 §4): grammar seals **expressibility**, formalization seals **reachability**; both happen at compile time/before admission, and **no after-the-fact gate is done**. The object is limited to the core `schema+append+fold`; the replay program is not verified (ADR-0047 judges equivalence undecidable). A counterexample is pushed back into a new grammar restriction ⇒ **proof → tighten grammar → smaller space**. ① Proof does not replace grammar: free `argv` injects unmodeled behavior; ② grammar does not replace proof: `expected_tip` conflicts/concurrent interleavings are state functions. Open.

## 3. Components / workflow boundaries



- Component registration = **compile-time/startup-time static admission**, not a runtime one-click; changing a definition must go through instructions with inverses and **bind versions**, otherwise the two arms are not comparable.
- `mcp_tools.rs` loads from JSON and overwrites same-name entries; dropping a JSON adds a tool ⇒ **does not count as kernel registration** (the opposite of `registry.rs`'s allowlist).
- Strict registration ≠ raising ADR-0044's `Role/Rights` back to a permission source. `driver contract` = who can load / which kinds are produced / allowlist / where the pre-image comes from; `can(op,V)` = whether this operation can be done.
- Workflows are divided by **where the collapse source is**: pure backend loop, with frontend, agent graph (hot-swap adds no new collapse; RAG/Searching **collapses anew on every call** ⇒ the two arms' retrieval is judged `incomparable`, unless the result lands as a fact and the fork point is after it). The criterion is "whether a new collapse source is introduced".
- **Browser observation** (user 2026-11-15): computer use or HTTP are **equivalent**—both are external **bounded observations** (record only digest and length, do not enter truth, do not rerun on replay), producing no new abstraction or kind.
- **The 4th class (multi-device/cloud) is not scheduled and reserves no interfaces**: no scenario, no device.
- UI principles/platform guidelines land in their own documents; they are swappable and can serve as A/B arms, **no automatic scorer** (breaks 0017). Do not restore `40ea10b`.
