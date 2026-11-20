# 0042 Reuse verdict for the concurrency ordering module

> **Terminology note (2026-11-16)**: historical wording in the body (e.g. world / 「世界」/「指令」/「记录→视图→操作」) is kept unchanged. Current narration follows the banned-word list and standard-word main column in [../reference-es.md](../detail/reference-es.md) §0; for mechanism truth see [../contract.md](../contract.md).

[`0041`](0041-atomic-call-time-and-commutativity.md)/[`0041a`](0041a-grammar-vs-atoms.md) fixed τ, commutativity and irreversibility. Per [`0015`](0015-build-or-reuse.md), first judge REUSE/BUILD/STOP; the verdict follows.

## Conclusion

**BUILD**: runtime dependencies remain 0; tests use an in-repo LCG fuzz and **introduce no** dev-dependency (originally planned `proptest`, judged unnecessary at implementation — the existing `fuzz_*` approach suffices).

## By component

| Component | Verdict | Basis |
|---|---|---|
| inverse rollback | **REUSE** | this repo's `Command::inverse`, `encode_pair`, and the re-verification in `kernel/reverse.rs` suffice; `inverse=None` means `Unverifiable`, and authorization stays inside the five-step gate of [`0034`](0034-dangerous-operation-auth.md) |
| commutativity table | **BUILD** | no published artifact or dataset of a "filesystem operation commutativity matrix" can be found; CRDT/OT literature gives only proof conditions, not the table |
| swap test | **BUILD** | run one order in each of two worlds and compare final states, then undo each in reverse back to the preimage; any apply error means "non-commuting" |
| test-time verification | **REUSE in-repo LCG fuzz** | `proptest` is not introduced; see the rejection list below |
| ordering | **BUILD** (~40 lines, Kahn + heap) | `petgraph`/`daggy` would pull a runtime dependency just for toposort, conflicting with an empty `[dependencies]` |

## Hard constraints

- The static table **may only be** a memo of swap-test results; it **must not be hand-written**.
- Row-level inverses (the `Nd`/`Nc` classes of `sed -i`) on the same path make the swap test **falsely fail**: always judge "non-commuting"; conservative is correct (same as [`0041a`](0041a-grammar-vs-atoms.md)).
- `AtomCall.inverse` must be materialized at plan time against the **same preimage** the swap test uses — `inverse` depends on the preimage and cannot be deferred to execution.
- `order()` falls back to serial when it cannot prove: serial execution by τ is always correct; the module is an optimization, and its only failure mode is silent reordering.

## Post-implementation amendment: "undo back to the preimage" alone is not enough

The naive check recorded in [`0041a`](0041a-grammar-vs-atoms.md) is "run the order back and verify". Measured, this **alone is insufficient**: when the preimage is an empty file, writing the same path twice and then deleting both also leaves the world "back at the preimage", and the lost update is missed as commuting.

The current swap test therefore has two conditions:

1. the final state of `a;b` must equal the final state of `b;a`;
2. undoing each order in reverse must return to the preimage (reversibility must not be lost to concurrency).

Only when both pass do they commute. The first is exactly the definition of commutativity; the second is 0041a's original formula.

## Rejection reasons for test-time candidates

`loom`/`shuttle` schedule real atomics and threads while `order()` is a pure function; `stateright` needs a hand-written world state machine (circular argument); `kani` needs bounded harnesses while the world is an unbounded byte map; `porcupine`/`knossos`/`elle`/`jepsen` consume invoke/response histories and are Go/Clojure, violating the no-second-runtime rule of [`0015`](0015-build-or-reuse.md); `porcupine-rs` has no repository field and is unverified. `quickcheck` duplicates proptest.

## Borrow names, not code

OCC validation at commit (10.1145/319566.319567); ARIES inverse-chain undo (10.1145/128765.128770); Herlihy–Wing linearization point, here τ (10.1145/78969.78972); Lipton reduction scheduling (10.1145/361227.361234); CRDT commutativity conditions (inria.hal.science/inria-00555588v1); OT (10.1145/66926.66963).
