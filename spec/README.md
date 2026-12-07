# ReAssay Protocol Specs — Exploratory TLA+ / TLC Models

> ## ⚠️ This is exploratory verification, NOT a required gate
>
> TLA+ / TLC is **not** a required verification or exit gate for ReAssay. Per
> [`../docs/engineering/verification.md`](../docs/engineering/verification.md) §1, it was retired because
> maintaining specs synchronized with an evolving architecture costs real effort,
> while complex agent execution involves external processes, remote APIs and host
> filesystems whose undefined behaviour a closed-world formal model cannot
> eliminate. The gating strategy is executable negative security tests,
> deterministic `execution_history` round-trips, runtime auditing and empirical
> benchmarks.
>
> The models below are an **optional exploratory revival** by the project owner.
> They are bounded models of specific protocol skeletons, not proofs about the
> implementation. A green TLC run here says "this abstract protocol admits no
> counterexample within these bounds" — nothing more. Nothing in this directory
> should be cited as evidence that ReAssay is correct, and no CI pipeline depends
> on it.
>
> The four `Spec_*.tla` files in this directory are the older historical sketches
> described in [`../docs/engineering/verification.md`](../docs/engineering/verification.md) §1 and in
> §9 below. They are untouched and were never TLC-checked.

---

## 1. What is modelled

| Spec | Models | Doc anchor |
|---|---|---|
| [`SendReservations.tla`](SendReservations.tla) | The anti-double-billing gate: `context_send_reservations`, its partial unique index `uq_ctx_send_active`, the lease/expiry sweeper, startup crash recovery, and the human-gated `UNKNOWN_INTERRUPTED` resolver. | [`schema_and_contracts.md`](../docs/engineering/schema_and_contracts.md) §1.3, [`concurrency.md`](../docs/concurrency.md) §3 |
| [`OccCommit.tla`](OccCommit.tla) | The two-phase optimistic-concurrency commit: typed `ReadSet`/`WriteSet` staging, atomic `BEGIN IMMEDIATE` validation against `tx_log` since `base_snap_id`, append-only `tx_log`, and Scoped Branch Halt. | [`concurrency.md`](../docs/concurrency.md) §2–§3, [`execution_history.md`](../docs/execution_history.md) §1, §3 |

---

## 2. How to run

Requires a JDK 17+ and `tla2tools.jar`. The runner finds them on `PATH` or in
`tools/`, or bootstraps both into unprivileged locations:

```powershell
cd spec

# One-time: download a portable Temurin JDK 21 + tla2tools.jar (no admin needed)
./run_tlc.ps1 -Bootstrap

# Run every config and diff each outcome against its expected verdict
./run_tlc.ps1

# Or a single config
./run_tlc.ps1 -Spec SendReservationsPrefixDoubleBill
```

Manual invocation, if you prefer:

```powershell
java -XX:+UseParallelGC -cp tools/tla2tools.jar tlc2.TLC `
     -config SendReservations.cfg SendReservations.tla
```

`-Bootstrap` puts the JDK in `%LOCALAPPDATA%\ReAssayTools\jdk21` and the jar in
`spec/tools/`; neither is added to `PATH`. Both are gitignored — see
[`.gitignore`](.gitignore). Configs write logs to `spec/out/*.log`, which the
runner keeps as the record of each run.

### Verified toolchain

Run on Windows 11 (10.0.26300), Temurin OpenJDK 21.0.13.1+2, TLC 2026.12.01 (rev
`faafd17`), `tla2tools.jar` v1.8.0 (4,512,282 bytes), 1 worker, `-maxSetSize
2000000`.

---

## 3. Results

Every row below was produced by an actual TLC run; the full logs are in
`spec/out/`. Two configs are **expected to fail** — they are counterexample
exhibits, not regressions, and `run_tlc.ps1` asserts exactly which invariant each
one breaks.

### 3.1 `SendReservations.tla`

| Config | Parameters | Expectation | Result | States gen / distinct | Depth |
|---|---|---|---|---|---|
| [`SendReservations.cfg`](SendReservations.cfg) | post-fix DDL, `IncludeUnknownInActivePredicate = TRUE` | no violation | ✅ **PASS** — 8 invariants hold | 30,789 / 6,228 | 11 |
| [`SendReservationsPrefix.cfg`](SendReservationsPrefix.cfg) | pre-fix DDL, `= FALSE` | violate `NonDoubleEgress` | ✅ **VIOLATED as expected** | 294 / 157 | 5 |
| [`SendReservationsPrefixDoubleBill.cfg`](SendReservationsPrefixDoubleBill.cfg) | pre-fix DDL, checked for the pure billing collision | violate `AtMostOneCommitted` | ✅ **VIOLATED as expected** | 2,637 / 1,096 | 7 |
| [`SendReservationsLiveness.cfg`](SendReservationsLiveness.cfg) | post-fix DDL under `FairSpec` | no violation | ✅ **PASS** — `Prop_RetryProgress` holds | 30,789 / 6,228 | 11 |

Parameters for all four: `Senders = {"s1","s2"}`, `Seqs = {1,2}`, `Rids = {1,2}`,
`MaxTime = 4`, `TTL = 2`.

Invariants checked in the passing config: `TypeOK`, `AtMostOneCommitted`,
`NonDoubleEgress`, `AtMostOneInFlight`, `NoEgressAfterCommit`,
`FailedDoesNotBlock`, `CommittedIsContiguous`, `NoAutoRetryOfInDoubt`.

### 3.2 `OccCommit.tla`

| Config | Parameters | Expectation | Result | States gen / distinct | Depth |
|---|---|---|---|---|---|
| [`OccCommit.cfg`](OccCommit.cfg) | 3 paths, 3 txs, 2 branches, validation ON | no violation | ✅ **PASS** — 10 invariants hold | 80,390 / 26,101 | 9 |
| [`OccCommitNoValidation.cfg`](OccCommitNoValidation.cfg) | same, `SkipValidation = TRUE` | violate `SerializableWrtPathConflicts` | ✅ **VIOLATED as expected** (non-vacuity proof) | 2,013 / 968 | 5 |
| [`OccCommitLiveness.cfg`](OccCommitLiveness.cfg) | reachability witness for Scoped Halt | violate `ScopedHaltWitness` | ✅ **VIOLATED as expected** (the trace *is* the witness) | 25,095 / 10,694 | 7 |
| [`OccCommitProgress.cfg`](OccCommitProgress.cfg) | under `FairSpec` | no violation | ✅ **PASS** — `Prop_NoPermanentWedge` holds | 80,390 / 26,101 | 9 |

Paths are `{"p1","p2","p3"}`; branches are `b1` (carrying `t1`, `t2`) and `b2`
(carrying `t3`).

Invariants checked in the passing config: `TypeOK`, `SerializableWrtPathConflicts`,
`NoWriteWriteConflict`, `NoWriteSkew`, `VerUnique`, `LogVersIncreasing`,
`CommittedAtMostOnce`, `BaseVerSane`, `HaltedBranchNoCommit`, `HaltIsScoped`.

### 3.3 Why the two "failing" configs are the point

`run_tlc.ps1` treats a red run as a pass only when the violation is the one the
config names. That matters because a spec that never fails proves nothing.

---

## 4. The main exhibit: the pre-fix double-bill

`docs/engineering/schema_and_contracts.md` §1.3 states the requirement plainly:

```sql
CREATE UNIQUE INDEX uq_ctx_send_active
  ON context_send_reservations(context_id, expected_seq)
  WHERE status IN ('IN_FLIGHT', 'COMMITTED', 'UNKNOWN_INTERRUPTED');
```

> `UNKNOWN_INTERRUPTED` stays INSIDE the partial index: an in-doubt send must
> block `(context_id, expected_seq)` until a human resolves it — **letting it
> escape the predicate would permit a duplicate in-flight send (double-bill)**.

`IncludeUnknownInActivePredicate` toggles the predicate. With it `FALSE` (the
pre-fix DDL, `WHERE status IN ('IN_FLIGHT','COMMITTED')`) TLC finds this
**7-state trace** (from `out/SendReservationsPrefixDoubleBill.log`):

| # | Action | What it shows |
|---|---|---|
| 1 | `Init` | empty table, `streamSeq = 0` |
| 2 | `Insert("s1", 1)` | `rid 1` = `IN_FLIGHT` for seq 1 — sender 1 dispatches to the provider |
| 3 | `Crash("s1")` | sender 1 dies mid-flight; the request is still out there |
| 4 | `RecoverOrphan(1)` | `rid 1` → `UNKNOWN_INTERRUPTED` — the in-doubt state |
| 5 | `Insert("s2", 1)` | **the bug**: the gate opened, so `rid 2` = `IN_FLIGHT` for the *same* seq 1 |
| 6 | `ProviderCommit(2)` | sender 2's call is billed and recorded as the winner |
| 7 | `Resolve(1, "COMMITTED")` | the human reconciles with the provider and confirms sender 1's call **was also billed** |

Now two reservations for seq 1 are `COMMITTED` — the operator pays twice for one
context event. TLC reports `Invariant AtMostOneCommitted is violated` at state 7.

With the predicate restored (`IncludeUnknownInActivePredicate = TRUE`) state 5 is
**unreachable**: `GateOpen(1)` is false while `rid 1` is `UNKNOWN_INTERRUPTED`, so
the `Insert` action's guard fails and the whole behaviour space collapses to
"blocked until `Resolve` runs". The full 30,789-state space contains no
counterexample.

### 4.1 The spec also discriminates the *other* two DDL mistakes

To check the model is not merely tuned to one flag, the post-fix predicate was
temporarily edited and re-run (the variants are not kept; findings recorded here):

| Variant predicate | TLC result |
|---|---|
| `IN ('IN_FLIGHT','COMMITTED','UNKNOWN_INTERRUPTED','FAILED')` | ✗ violates `FailedDoesNotBlock` — a `FAILED` row bricks the seq, which is exactly why the docs keep `FAILED` out |
| `IN ('IN_FLIGHT')` | ✗ violates `NonDoubleEgress` — a `COMMITTED` row no longer blocks a second send |
| `IN ('IN_FLIGHT','COMMITTED')` | ✗ violates `NonDoubleEgress` **and** `AtMostOneCommitted` — the documented double-bill |

### 4.2 Mutation check: are the invariants load-bearing?

An invariant that can never fail proves nothing. Each of the following deliberate
breaks was applied to a scratch copy and re-run; every one was caught:

| Mutation | Caught by |
|---|---|
| Add `'FAILED'` to the active predicate | `FailedDoesNotBlock` |
| Drop `BranchOf[t] \notin halted` from `Phase2` (a halted branch may commit) | `HaltedBranchNoCommit` |
| Mint the same per-branch `ver` twice, as a rewritten log entry would | `VerUnique` |
| Set `SkipValidation = TRUE` (drop the Phase-2 check) | `SerializableWrtPathConflicts` |

The one mutation that does *not* fail is removing `Resolve`'s "only the next seq
advances the stream" guard, and that is correct: under the post-fix predicate two
`COMMITTED` rows for one seq are structurally unreachable, so `AtMostOneCommitted`
is guarded one layer earlier. Its non-vacuity is established by the pre-fix config
instead.

---

## 5. Scoped Branch Halt is genuinely scoped

`OccCommitLiveness.cfg` asserts the negation of the property (`ScopedHaltWitness`)
so that a violation yields the witness trace. It does — a 7-state trace
(`out/OccCommitLiveness.log`):

| # | Action | |
|---|---|---|
| 1 | `Init` | everything idle |
| 2–4 | `Stage("t1", ws={p1})`, `Stage("t2", ws={p1})`, `Stage("t3", ws={p1})` | both `b1` writers and the lone `b2` writer pin `baseVer = 0` — a genuine lost-update race |
| 5 | `Phase2("t1")` | `b1` head → v1 |
| 6 | `Phase2("t2")` | validation fails (`p1` ∈ `WritesSince(b1, 0)`), so `conflictHalted = {"b1"}`, `t2` → `Halted`, **`tx_log` unchanged** |
| 7 | `Phase2("t3")` | `b2` is untouched by `b1`'s halt — `t3` commits at `b2` v1 |

That is the property: a conflict on `b1` halts only `b1` and leaves the OS tree
clean (`tx_log` and `headVer` never moved on the failing branch), while `b2` makes
progress.

Note the halt must propagate to siblings: `HaltBranch` also moves every other
`Staged` transaction on that branch to `Halted`. Halting only the losing
transaction would leave its sibling wedged with no enabled action — a modelling
artifact, not a design property.

---

## 6. Model parameters and bounds

Both specs are bounded, deliberately. A green result means "no counterexample
within these bounds".

| Constant | `SendReservations` | `OccCommit` | Why this bound |
|---|---|---|---|
| Senders / Txs | `{"s1","s2"}` | `{"t1","t2","t3"}` | Two senders is the minimum for a race; two `b1` transactions plus one on `b2` is the minimum to show *scoped* halt. |
| Seqs / Paths | `{1,2}` | `{"p1","p2","p3"}` | Three paths are enough for both a lost update (`p2` in two WriteSets) and a write skew (one tx writes what another read). |
| Rids | `{1,2}` | — | **Critical**: two slots so two rows *can* coexist for one seq. With one slot the pre-fix bug would be excluded by the table bound rather than by the protocol. |
| MaxTime / TTL | `4` / `2` | — | Long enough for `Insert` → expire → sweep, short enough to stay exhaustive. |
| Branch versions | — | `MaxVer = 2`, `MaxTx = 3` | `b1` can take two commits, `b2` one. |

`FairSpec` (used by the two liveness configs) assumes:
- any enabled `Insert` / `Stage` / `Phase2` eventually happens;
- the lease clock keeps ticking;
- a crashed sender is eventually restarted.

The third is a **real assumption**, not boilerplate: without it TLC produces a
legitimate counterexample in which both senders are dead and the stream can never
progress again. `FairSpec` is deliberately *not* fair on `ProviderCommit`,
`ProviderFail` or `Resolve`, so progress never depends on the provider answering
or on a human acting.

---

## 7. Ambiguities in the docs resolved while modelling

These are places where the prose left a choice open. Each is flagged in a
modelling note at the top of the relevant `.tla` file (`N1`–`N9`, `O1`–`O9`).

### `SendReservations`

1. **Does `UNKNOWN_INTERRUPTED` "permit provider egress"?** (§1.3) The docs call
   it an in-doubt send and keep it in the index, but never define "egress". Modelled
   as `{IN_FLIGHT, UNKNOWN_INTERRUPTED}`: `IN_FLIGHT` is a request still awaiting
   a response, `UNKNOWN_INTERRUPTED` is that same request after we lost track of
   it. The provider may still be executing — and billing — it. This reading is
   what makes the pre-fix bug a *double bill* rather than a mere table anomaly.
2. **"no two reservations ... both reach a state that permits provider egress"
   cannot be asserted literally.** As a *historical* property it is false for the
   intended design: `IN_FLIGHT → FAILED` legitimately frees the seq, so the retry
   row also reaches `IN_FLIGHT`. The spec asserts the sound version,
   `NonDoubleEgress` (two claims never live *simultaneously*). This was found by
   TLC, not by inspection — the literal formulation was tried first and
   counterexampled.
3. **Is `COMMITTED` sticky?** The DDL permits an update, but nothing in the docs
   says `COMMITTED` may be revised. Modelled as terminal, with an `everCM` history
   bit so `AtMostOneCommitted` does not silently depend on terminality.
4. **`FAILED` and retries.** §1.3 says a `FAILED` send must not brick
   `(context_id, expected_seq)`. Modelled both ways: as safety
   (`FailedDoesNotBlock` — the predicate-level statement) and as progress
   (`Prop_RetryProgress` under fairness). The safety form is the one that
   corresponds to the DDL; the progress form additionally needs a free table slot
   and a live sender.
5. **Sweeper vs. startup recovery.** §1.3 says they "share the same rule". Modelled
   as two distinct actions (`Sweep` triggered by expiry, `RecoverOrphan` triggered
   by a crashed owner) with the identical transition, so the identity is explicit
   rather than coincidental.
6. **Human resolution is unconstrained.** `Resolve` may pick `COMMITTED` or
   `FAILED` freely, including "wrongly". The docs promise only that resolution is
   human-gated (`WaitingHuman`), never that the human is correct or prompt — so
   the model does not assume either.
7. **Idempotency-key retries are out of scope.** `UNIQUE(context_id,
   idempotency_key)` turns a same-key retry into a *replay*, not an insert, so it
   cannot race the seq index. Only distinct-key senders are modelled, which is the
   adversarial case.
8. **`current_seq` semantics.** Modelled as "highest seq with a `COMMITTED` row".
   Admission requires `seq = current_seq + 1`; a *late* `COMMITTED` for an
   already-advanced seq is recorded but does not advance the stream — the append
   is a duplicate, but the money is already spent.

### `OccCommit`

9. **Validation scope.** §3 says `(ReadSet ∪ WriteSet) ∩ WritesSince` scoped to
   "`branch_id` / overlapping OS root". The model uses branch scope only, since all
   paths sit under one root.
10. **Ancestor containment is not modelled.** §3's `DirListing` rule (a root `ls`
    must not conflict with a content-only edit of a descendant) needs an ancestor
    relation. Paths are opaque atoms here, so only exact-path intersection is
    modelled. This is a deliberate abstraction: the concurrency bugs of interest
    (lost update, write skew) live entirely in the intersection test, and the
    `DirListing` asymmetry is a *liveness* refinement (`O3`).
11. **What "a halted branch accepts no commits" means.** The naive reading — "no
    transaction is `Committed` on a halted branch" — is wrong: commits made *before*
    the halt stay committed forever. Modelled with a `haltedAtVer` watermark and the
    invariant `HaltedBranchNoCommit` (no commit for `b` above the watermark).
12. **Does a Scoped Halt stop only the losing transaction, or the branch?** §3 and
    `execution_history.md` §3 say "halts only the *conflicting branch*", so the
    model halts every sibling still in Phase 2 on that branch (`O4`). This is also
    necessary for `Prop_NoPermanentWedge` to be provable — but note that
    `propagation to siblings` is an assumption the docs imply rather than state.
13. **`tx_log` append-only is not directly checkable.** `Phase2` is the only action
    that touches the log and it only appends, so there is no rewrite action to
    exclude. What *is* checked is the pair that a rewrite would break: `VerUnique`
    (each per-branch version minted exactly once) and `LogVersIncreasing`.
14. **"Scoped halt doesn't block others" is reachability, not liveness.** Nothing
    forces two transactions to conflict, so `<> (b1 halted ∧ t3 committed)` is not
    a theorem; TLC correctly rejected that formulation. It is checked via the
    negated-invariant idiom instead.

---

## 8. Files

| File | Purpose |
|---|---|
| `SendReservations.tla` | The reservation-gate model (post- and pre-fix via one constant). |
| `SendReservations.cfg` | Post-fix DDL, safety invariants. **Passes.** |
| `SendReservationsPrefix.cfg` | Pre-fix DDL, safety. **Fails** on `NonDoubleEgress` by design. |
| `SendReservationsPrefixDoubleBill.cfg` | Pre-fix DDL, pure billing collision. **Fails** on `AtMostOneCommitted` by design. |
| `SendReservationsLiveness.cfg` | Post-fix DDL under fairness. **Passes.** |
| `OccCommit.tla` | The two-phase OCC commit model. |
| `OccCommit.cfg` | Safety invariants, validation ON. **Passes.** |
| `OccCommitNoValidation.cfg` | Validation OFF. **Fails** — proves the invariants are not vacuous. |
| `OccCommitLiveness.cfg` | Negated invariant; violation is the scoped-halt witness. |
| `OccCommitProgress.cfg` | Progress under fairness. **Passes.** |
| `run_tlc.ps1` | Runner: bootstraps the toolchain, runs every config, asserts expected verdicts. |
| `out/*.log` | Recorded TLC output for every config above. |
| `tools/` | `tla2tools.jar` (gitignored; restored by `-Bootstrap`). |

---

## 9. Historical sketches

Untouched, not TLC-checked, retained only as early exploratory references. They use
the older `Tape` / `Session` / `fs.rm_restore` vocabulary; the naming map to the
current nine-concept architecture is in
[`../docs/engineering/verification.md`](../docs/engineering/verification.md) §1.

- [`Spec_Authority.tla`](Spec_Authority.tla) — monotonic vertical grant lattice, static Two-Room isolation, `tainted_private` monotonicity.
- [`Spec_Storage.tla`](Spec_Storage.tla) — write-once CAS blob immutability, earlier 1-to-1 inverse sketches.
- [`Spec_Concurrency.tla`](Spec_Concurrency.tla) — HLC monotonicity, early two-phase conflict validation, non-blocking probes. (`OccCommit.tla` supersedes its conflict story.)
- [`Spec_SingleWriterTape.tla`](Spec_SingleWriterTape.tla) — single-writer per-sequence lease exclusivity, session wait-state exclusion.
