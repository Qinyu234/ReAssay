# ADR-0041a Separating grammar from atoms, the swap check, bouncing the irreversible

> **Terminology note (2026-11-16)**: historical wording in the body (e.g. world / 「世界」/「指令」/「记录→视图→操作」) is kept unchanged. Current narration follows the banned-word list and standard-word main column in [../reference-es.md](../detail/reference-es.md) §0; for mechanism truth see [../contract.md](../contract.md).

- Status: accepted
- Date: 2026-11-14
- Related: ADR-0041 (instants and commutativity), ADR-0034 (dangerous five steps), ADR-0033 (zones)

## Addendum: separating the grammar layer from the atom layer

The pending table holds only **atomic calls**. `if`, `for`, `|`, redirection are **grammar**, logically a different layer:

| Layer | Content | Example |
|---|---|---|
| grammar (compile time) | control flow, pipes, redirection; does not touch the world | `if [ -e p ]; then … fi`, `a \| b`, `> f` |
| decomposition | grammar node → set of registered atomic calls and dependency edges | `if` = predicate call + branch edges; `\|` = producer→consumer edge |
| execution (pending table) | atomic calls, each with `call_id`, `τ`, forward/inverse | `redirect`, `sed_subst`, `rm` |

So `if` is **not** an atomic call; its τ comes from the predicate call; a pipe is not a call, it is a constraint between two edges.
Stuffing control flow into the atom table would make the "commutes" judgment meaningless — `if` does not commute with anything, but it should not enter that matrix.

## Addendum: the most naive swap check

Since all instructions are reversible, no extra tool is needed: on the same preimage, execute in order

```
forward(a), forward(b), inverse(a), inverse(b)
```

**If the world returns to the preimage, a and b commute** (because `inverse(a)` is still valid after `b`, which is precisely the definition of commuting).
Not returning to the preimage = non-commuting, and they must be ordered by τ. Every step along the way can be `verify`ed, so the check itself is falsifiable.

**But under speculative execution you cannot compare this way**: execution order ≠ send order; checking against the observed order checks "a result that is already scrambled".
The check must be performed on the **send order** (τ order), and the execution results then compared against it.

## Addendum: irreversible instructions are all bounced

Operations without an inverse such as `vacuum`, `history truncate` cannot use the check above:

- they do not enter the pending table, do not take part in scheduling, do not take part in speculation;
- they can only execute at a serial point, and go through five-step dangerous authorization;
- the criterion in one sentence: **an instruction whose correctness cannot be logically verified is bounced outright**, with no chance to "give it a try".

This is also the boundary of speculative execution: only calls that are "reversible and declared in the commutativity table" can be speculated.

## Amendment: irreversible is not "nonexistent", it is "unverifiable"

The previous section's "all bounced" is wrong. The system **must have** irreversible instructions (`vacuum` is one), and the correct rule has two steps:

1. Irreversible instructions exist normally and register normally (`inverse = None`). **Existence is not an error.**
2. Only when **scheduling needs verification** (concurrency/speculative ordering) and the fast check is unavailable is such an instruction bounced, and the error must state the reason: `unverifiable: irreversible` (e.g. `vacuum`).

So the criterion is not "irreversible ⇒ bounce" but: **reversible ⇒ use the swap check; irreversible ⇒ the check has no basis ⇒ that scheduling fails, and it says explicitly that this is because the operation is irreversible**. A serial point + five-step authorization can still execute it; it just does not take this concurrency path.

This decision procedure must be written as a **reusable module** (not scattered through machine): the input is a set of atomic calls (with `τ`, path, forward, `Option<inverse>`), the output is a "feasible execution order" or an `unverifiable`/`conflict` error.
