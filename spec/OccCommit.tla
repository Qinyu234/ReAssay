---- MODULE OccCommit ----
\* ---------------------------------------------------------------------------
\* Two-phase optimistic-concurrency commit (the "Reversible-first" default mode)
\*   docs/concurrency.md          §2 (two-phase short SQLite protocol), §3 (contention)
\*   docs/execution_history.md    §1 (CAS/SQLite-first post-execution batching)
\*   docs/engineering/schema_and_contracts.md §1.2 (`tx_log`, `branches`)
\*
\* MODEL
\*   - Three abstract canonical OS paths; three transactions, each pinned at
\*     start to one branch.  Branch "b1" carries t1 and t2 (the conflicting
\*     pair); branch "b2" carries t3 alone (the scoped-halt witness: it must be
\*     able to commit while b1 sits halted).
\*   - Phase 1 (`Stage`): a short read-only SQLite txn pins baseVer[t] (the
\*     branch head version = the `base_snap_id` analog) and records the typed
\*     ReadSet / WriteSet predicates.  No lock survives the step -- the model
\*     has no "held lock" state at all, which is precisely the point of the
\*     design (docs/concurrency.md §1 "In-Process Thread Locks").
\*   - Compute window: unmodelled; arbitrarily much time may pass.
\*   - Phase 2 (`Phase2`): ONE atomic step equivalent to BEGIN IMMEDIATE -- it
\*     re-validates the typed predicate against commits since baseVer and then
\*     either appends exactly one `tx_log` row or scoped-halts the branch.
\*
\* MODELLING NOTES / AMBIGUITIES RESOLVED (mirrored in spec/README.md)
\*   O1. `WritesSince(b, v)` = union of WriteSets of txs committed on b at a
\*       per-branch version above v, i.e. everything committed on b after the
\*       staging snapshot.  docs/concurrency.md §3 scopes validation to
\*       "branch_id / overlapping OS root"; the model uses branch scope only,
\*       since all three abstract paths live under one root.
\*   O2. The validation predicate is `(ReadSet ∪ WriteSet) ∩ WritesSince = ∅`,
\*       verbatim from docs/concurrency.md §3 step 3.  Paths are opaque atoms,
\*       so "conflict" is plain set intersection.  Directory-move ancestor
\*       containment (docs §3 "Typed ReadSet Predicates") is NOT modelled: with
\*       opaque atoms there is no ancestor relation.  Deliberate abstraction --
\*       lost update / write skew live entirely in the intersection test.
\*   O3. The `DirListing` conflict asymmetry (a root `ls` must not conflict with
\*       a content-only edit of a descendant, else sibling livelock) is likewise
\*       an ancestor-relation property and is out of scope here.
\*   O4. A "Scoped Branch Halt" halts the whole branch, not just the losing tx:
\*       every transaction of that branch still sitting in `Staged` moves to
\*       `Halted` in the same step, matching docs/execution_history.md §3
\*       ("halts only the conflicting branch ... revokes principal_token").
\*       Otherwise an in-flight sibling would wedge forever with no enabled
\*       action able to move it -- an artifact of the model, not the design.
\*   O5. `haltedAtVer[b]` records headVer[b] at the instant b was halted.  "A
\*       halted branch accepts no new commits until resumed" is then a real
\*       state invariant (HaltedBranchNoCommit).  The naive reading "no tx state
\*       is Committed on a halted branch" would be wrong: transactions that
\*       committed *before* the halt stay committed forever, which is correct.
\*   O6. `txlog` is append-only BY CONSTRUCTION: `Phase2` is the only action
\*       that touches it and it only ever appends, so there is no rewrite/delete
\*       action to forbid.  What is actually checkable is therefore the pair
\*       `VerUnique` (no per-branch version is minted twice -- what a rewrite
\*       would look like) and `LogVersIncreasing`.
\*   O7. "Scoped halt does not block other branches" is a REACHABILITY property
\*       (`Prop_ScopedHaltIsScoped`, checked under FairSpec), not an invariant:
\*       it asserts the interleaving "b1 halted while t3 commits on b2" is
\*       reachable at all.
\*   O8. `SkipValidation` exists only to demonstrate that the serializability
\*       invariants are NOT vacuous: with it TRUE the model commits without the
\*       Phase-2 check and TLC must find a conflicting pair.  It is an
\*       experimental knob, never a proposed configuration.
\*   O9. `Stutter` exists because every constant is bounded; it is the
\*       stuttering step [][Next]_vars already allows and adds no behaviour.
\* ---------------------------------------------------------------------------

EXTENDS Naturals, Sequences, FiniteSets, TLC

CONSTANTS
    Paths,          \* {"p1","p2","p3"} -- abstract canonical OS paths
    SkipValidation  \* TRUE only for the non-vacuity experiment (note O8)

PathSet == SUBSET Paths

\* The candidate work-item vocabulary.  Kept as a module-level definition rather
\* than a config constant because TLC's .cfg parser cannot express a set of
\* records.  It deliberately contains, for branch b1:
\*   o1 = read p1, write p2   -- baseline
\*   o2 = read p1, write p3
\*   o3 = write p2            -- LOST UPDATE vs o1 (p2 in both WriteSets)
\*   o4 = read p2, write p1   -- WRITE SKEW vs o3 (o3 writes what o4 read)
\*   o5 = read p3, write p3
\*   o6 = write p1            -- write-skew partner for o4
\* so both conflict shapes are reachable, alongside disjoint pairs that let real
\* commits through.
OpRec == [ rs : PathSet, ws : PathSet ]

Ops == { [rs |-> {"p1"}, ws |-> {"p2"}],
         [rs |-> {"p1"}, ws |-> {"p3"}],
         [rs |-> {},     ws |-> {"p2"}],
         [rs |-> {"p2"}, ws |-> {"p1"}],
         [rs |-> {"p3"}, ws |-> {"p3"}],
         [rs |-> {},     ws |-> {"p1"}] }

\* --- Fixed small model parameters (state space kept deliberately tiny) -----
Branches == {"b1", "b2"}
Txs      == {"t1", "t2", "t3"}

\* t1 and t2 share b1 (the conflicting pair); t3 sits alone on b2.
BranchOf == [t1 |-> "b1", t2 |-> "b1", t3 |-> "b2"]

MaxTx  == 3     \* tx_log length bound
MaxVer == 2     \* per-branch version bound (b1 gets 2 commits, b2 gets 1)

TxStates == {"Idle", "Staged", "Committed", "Halted"}

LogRec == [ tx     : Txs,
            branch : Branches,
            rs     : PathSet,
            ws     : PathSet,
            base   : 0..MaxVer,   \* branch head version when staged
            ver    : 1..MaxVer ]  \* per-branch commit version

VARIABLES
    txlog,          \* tx_log: a sequence of LogRec; only ever appended to
    headVer,        \* [Branches -> 0..MaxVer] branches.version_seq / head_snap_id
    halted,         \* SUBSET Branches
    haltedAtVer,    \* [Branches -> 0..MaxVer] head version observed when halted
    conflictHalted, \* SUBSET Branches -- halted by a FAILED validation (not a timeout)
    txState,        \* [Txs -> TxStates]
    baseVer,        \* [Txs -> 0..MaxVer]  pinned read snapshot
    readSet,        \* [Txs -> PathSet]
    writeSet        \* [Txs -> PathSet]

vars == <<txlog, headVer, halted, haltedAtVer, conflictHalted,
          txState, baseVer, readSet, writeSet>>

---------------------------------------------------------------------------
\* Derived predicates
---------------------------------------------------------------------------

\* Committed writes on branch b at a per-branch version above v.
WritesSince(b, v) ==
    { p \in Paths :
        \E i \in 1..Len(txlog) :
            txlog[i].branch = b /\ txlog[i].ver > v /\ p \in txlog[i].ws }

\* The typed Phase-2 validation of docs/concurrency.md §3 step 3.
Validates(t) ==
    (readSet[t] \cup writeSet[t]) \cap WritesSince(BranchOf[t], baseVer[t]) = {}

Phase2Passes(t) == SkipValidation \/ Validates(t)

CommittedOn(b) == {txlog[i].ver : i \in {j \in 1..Len(txlog) : txlog[j].branch = b}}

\* Every transaction of branch b still waiting in Phase 2.
StagedOn(b) == {t \in Txs : BranchOf[t] = b /\ txState[t] = "Staged"}

---------------------------------------------------------------------------
\* Scoped Branch Halt (defined before use)
---------------------------------------------------------------------------

\* docs/execution_history.md §3: the whole branch stops, every sibling still in
\* Phase 2 halts with it, and the live OS tree is untouched (txlog and headVer
\* do not move).  `byConflict` records WHY, so the validation-triggered scoped
\* halt can be distinguished from a Watchdog timeout.
HaltBranch(b, byConflict) ==
    /\ halted'      = halted \cup {b}
    /\ \/ byConflict /\ conflictHalted' = conflictHalted \cup {b}
       \/ ~byConflict /\ conflictHalted' = conflictHalted
    /\ haltedAtVer' = [haltedAtVer EXCEPT ![b] = headVer[b]]
    /\ txState'     = [u \in Txs |->
                          IF u \in StagedOn(b) THEN "Halted" ELSE txState[u]]
    /\ txlog'       = txlog
    /\ headVer'     = headVer

---------------------------------------------------------------------------
\* Initial state
---------------------------------------------------------------------------

Init ==
    /\ txlog = <<>>
    /\ headVer = [b \in Branches |-> 0]
    /\ halted = {}
    /\ haltedAtVer = [b \in Branches |-> 0]
    /\ conflictHalted = {}
    /\ txState = [t \in Txs |-> "Idle"]
    /\ baseVer = [t \in Txs |-> 0]
    /\ readSet = [t \in Txs |-> {}]
    /\ writeSet = [t \in Txs |-> {}]

---------------------------------------------------------------------------
\* Phase 1: short read probe -- pin the snapshot, record typed predicates
---------------------------------------------------------------------------

Stage(t, op) ==
    /\ txState[t] = "Idle"
    /\ op \in Ops
    /\ txState' = [txState EXCEPT ![t] = "Staged"]
    /\ baseVer' = [baseVer EXCEPT ![t] = headVer[BranchOf[t]]]
    /\ readSet' = [readSet EXCEPT ![t] = op.rs]
    /\ writeSet' = [writeSet EXCEPT ![t] = op.ws]
    /\ UNCHANGED <<txlog, headVer, halted, haltedAtVer, conflictHalted>>

---------------------------------------------------------------------------
\* Phase 2: BEGIN IMMEDIATE -- validate-and-commit, or scoped branch halt
---------------------------------------------------------------------------

\* Both outcomes are ONE indivisible step; validation decides which.  Modelling
\* them as a single action is exactly what BEGIN IMMEDIATE buys: no interleaving
\* can slip between the check and the append.
Phase2(t) ==
    /\ txState[t] = "Staged"
    /\ BranchOf[t] \notin halted
    /\ headVer[BranchOf[t]] < MaxVer
    /\ Len(txlog) < MaxTx
    /\ IF Phase2Passes(t)
       THEN /\ txlog' = Append(txlog,
                        [ tx     |-> t,
                          branch |-> BranchOf[t],
                          rs     |-> readSet[t],
                          ws     |-> writeSet[t],
                          base   |-> baseVer[t],
                          ver    |-> headVer[BranchOf[t]] + 1 ])
            /\ headVer' = [headVer EXCEPT
                             ![BranchOf[t]] = headVer[BranchOf[t]] + 1]
            /\ txState' = [txState EXCEPT ![t] = "Committed"]
            /\ UNCHANGED <<halted, haltedAtVer, conflictHalted>>
       ELSE HaltBranch(BranchOf[t], TRUE)
    /\ UNCHANGED <<baseVer, readSet, writeSet>>

\* Watchdog timeout during the compute window: same scoped halt, different cause.
WatchdogHalt(t) ==
    /\ txState[t] = "Staged"
    /\ BranchOf[t] \notin halted
    /\ HaltBranch(BranchOf[t], FALSE)
    /\ UNCHANGED <<baseVer, readSet, writeSet>>

\* Human resume (WaitingHuman -> Ready).  Clears the halt watermark.
Resume(b) ==
    /\ b \in halted
    /\ halted' = halted \ {b}
    /\ conflictHalted' = conflictHalted \ {b}
    /\ haltedAtVer' = [haltedAtVer EXCEPT ![b] = 0]
    /\ UNCHANGED <<txlog, headVer, txState, baseVer, readSet, writeSet>>

Stutter == UNCHANGED vars    \* modelling note O9

Next ==
    \/ \E t \in Txs, op \in Ops : Stage(t, op)
    \/ \E t \in Txs : Phase2(t) \/ WatchdogHalt(t)
    \/ \E b \in Branches : Resume(b)
    \/ Stutter

Spec == Init /\ [][Next]_vars

\* Fairness chosen so the two temporal claims are properties of the PROTOCOL, not
\* of a lucky schedule: staging and Phase 2 are taken whenever they stay enabled,
\* and a halt is eventually lifted.
FairSpec ==
    Spec
    /\ SF_vars(\E t \in Txs, op \in Ops : Stage(t, op))
    /\ SF_vars(\E t \in Txs : Phase2(t))
    /\ SF_vars(\E b \in Branches : Resume(b))

---------------------------------------------------------------------------
\* (a) Serializability w.r.t. path conflicts
---------------------------------------------------------------------------
\* For any two commits on the same branch, if the later one staged before the
\* earlier one committed (so it could not have observed it), the earlier
\* WriteSet must be disjoint from the later ReadSet ∪ WriteSet.  This is
\* first-committer-wins, and it rules out BOTH lost updates
\* (WriteSet ∩ WriteSet) and write skew (WriteSet ∩ ReadSet).
SerializableWrtPathConflicts ==
    \A i, j \in 1..Len(txlog) :
        (i < j
         /\ txlog[i].branch = txlog[j].branch
         /\ txlog[j].base < txlog[i].ver)
        => (txlog[i].ws \cap (txlog[j].rs \cup txlog[j].ws) = {})

\* Corollary, stated separately because it is what people usually mean.
NoWriteWriteConflict ==
    \A i, j \in 1..Len(txlog) :
        (i < j
         /\ txlog[i].branch = txlog[j].branch
         /\ txlog[j].base < txlog[i].ver)
        => (txlog[i].ws \cap txlog[j].ws = {})

\* And the write-skew half on its own: a commit never overwrites a path another
\* concurrent commit read.
NoWriteSkew ==
    \A i, j \in 1..Len(txlog) :
        (i < j
         /\ txlog[i].branch = txlog[j].branch
         /\ txlog[j].base < txlog[i].ver)
        => (txlog[i].ws \cap txlog[j].rs = {})

---------------------------------------------------------------------------
\* (b) tx_log append-only / monotone version assignment
---------------------------------------------------------------------------

TypeOK ==
    \* NB: `txlog \in Seq(LogRec)` would force TLC to enumerate an infinite
    \* set, so the sequence is type-checked elementwise instead.
    /\ Len(txlog) =< MaxTx
    /\ \A i \in 1..Len(txlog) : txlog[i] \in LogRec
    /\ headVer \in [Branches -> 0..MaxVer]
    /\ halted \in SUBSET Branches
    /\ haltedAtVer \in [Branches -> 0..MaxVer]
    /\ conflictHalted \in SUBSET Branches
    /\ txState \in [Txs -> TxStates]
    /\ baseVer \in [Txs -> 0..MaxVer]
    /\ readSet \in [Txs -> PathSet]
    /\ writeSet \in [Txs -> PathSet]

\* Every per-branch version is minted exactly once and headVer covers exactly
\* 1..headVer[b].  A rewritten or re-numbered log entry breaks this.
VerUnique ==
    \A b \in Branches :
        /\ \A v \in 1..headVer[b] :
             Cardinality({i \in 1..Len(txlog) :
                            txlog[i].branch = b /\ txlog[i].ver = v}) = 1
        /\ \A v \in (headVer[b] + 1)..MaxVer : v \notin CommittedOn(b)

\* Commits appear in strictly increasing per-branch version order.
LogVersIncreasing ==
    \A i, j \in 1..Len(txlog) :
        (i < j /\ txlog[i].branch = txlog[j].branch)
        => txlog[i].ver < txlog[j].ver

\* A transaction is committed at most once.
CommittedAtMostOnce ==
    \A t \in Txs :
        Cardinality({i \in 1..Len(txlog) : txlog[i].tx = t}) =< 1

\* Each entry records the snapshot it was validated against, and that snapshot
\* always precedes the version the entry is assigned.
BaseVerSane ==
    \A i \in 1..Len(txlog) : txlog[i].base < txlog[i].ver

---------------------------------------------------------------------------
\* (c) A halted branch accepts no new commits until resumed
---------------------------------------------------------------------------

HaltedBranchNoCommit ==
    \A b \in Branches :
        b \in halted =>
            \A i \in 1..Len(txlog) :
                txlog[i].branch = b => txlog[i].ver =< haltedAtVer[b]

\* The halt is scoped: a branch is only ever in `halted` because some
\* transaction of that very branch actually halted.
HaltIsScoped ==
    \A b \in halted : \E t \in Txs : txState[t] = "Halted" /\ BranchOf[t] = b

---------------------------------------------------------------------------
\* Reachability / progress witnesses (checked under FairSpec)
---------------------------------------------------------------------------

\* Scoped Halt does not block other branches.  This is a REACHABILITY claim, not
\* a liveness one: nothing in the protocol *forces* two transactions to conflict,
\* so `<> (b1 halted /\ t3 committed)` is not a theorem (TLC correctly rejected
\* that formulation).  The standard TLC idiom is to assert the NEGATION as an
\* invariant, so a violation of `ScopedHaltWitness` IS the witness trace.
\* Requiring `conflictHalted` forces the witness to come from an actual Phase-2
\* validation failure rather than an uninteresting Watchdog timeout.
ScopedHaltWitness ==
    ~(("b1" \in conflictHalted) /\ (txState["t3"] = "Committed"))

\* Every staged transaction eventually reaches a decision, i.e. the commit gate
\* never wedges permanently.
Prop_NoPermanentWedge ==
    \A t \in Txs :
        (txState[t] = "Staged") ~> (txState[t] \in {"Committed", "Halted"})

===========================================================================
