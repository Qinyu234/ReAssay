---- MODULE SendReservations ----
\* ---------------------------------------------------------------------------
\* Anti-double-billing protocol for `context_send_reservations`
\*   docs/engineering/schema_and_contracts.md §1.3  (DDL + "Retry semantics" comment)
\*   docs/concurrency.md §3, "`context` Cells & LLM Egress" row
\*
\* WHY THIS SPEC EXISTS
\*   The DDL comment on `uq_ctx_send_active` says UNKNOWN_INTERRUPTED must stay
\*   INSIDE the partial-unique-index predicate:
\*
\*     CREATE UNIQUE INDEX uq_ctx_send_active
\*       ON context_send_reservations(context_id, expected_seq)
\*       WHERE status IN ('IN_FLIGHT','COMMITTED','UNKNOWN_INTERRUPTED');
\*
\*   "...letting it escape the predicate would permit a duplicate in-flight send
\*    (double-bill)."
\*
\*   This module models BOTH the pre-fix DDL (WHERE status IN
\*   ('IN_FLIGHT','COMMITTED')) and the post-fix DDL, selects between them with
\*   the constant IncludeUnknownInActivePredicate, and lets TLC exhibit the
\*   pre-fix double-bill counterexample and confirm the fix removes it.
\*
\* MODELLING NOTES / AMBIGUITIES RESOLVED (mirrored in spec/README.md)
\*   N1. The partial unique index is modelled as an ATOMIC admission gate
\*       (`Insert`): the "does an active row already exist for this seq?" test
\*       and the row creation happen in ONE TLA+ action -- exactly a single
\*       SQLite INSERT that either succeeds or raises SQLITE_CONSTRAINT.
\*   N2. "Permits provider egress" is read as status \in {IN_FLIGHT,
\*       UNKNOWN_INTERRUPTED}: IN_FLIGHT is an outbound request still awaiting
\*       its response; UNKNOWN_INTERRUPTED is that same request after we lost
\*       track of it (crash or lease expiry) and the provider may still be
\*       executing -- and billing -- it.  That is exactly why the docs keep it
\*       inside the index predicate.  Because a row can leave IN_FLIGHT for
\*       FAILED and the money may already be gone, each row carries the history
\*       bit everCM ("was ever billed"), which is what AtMostOneCommitted reads.
\*   N3. COMMITTED means "the provider billed this call and the send is recorded
\*       as the winner for this seq".  Rows are never deleted; FAILED and
\*       COMMITTED rows persist as audit records and are simply outside the
\*       index predicate.  FAILED is terminal, which is what makes excluding it
\*       from the predicate safe.
\*   N4. expires_at_ms is abstracted to a logical clock `now`; the sweeper and
\*       the startup crash-recovery path both perform IN_FLIGHT ->
\*       UNKNOWN_INTERRUPTED, so they are modelled as two distinct actions with
\*       the same effect (the docs state this identity explicitly).
\*   N5. context_streams.current_seq is `streamSeq` = the highest seq carrying a
\*       COMMITTED reservation.  A reservation for seq s can only be admitted
\*       when s = streamSeq+1, and only that seq advances the stream, so the
\*       stream grows contiguously.  A *late* COMMITTED for an already-advanced
\*       seq (the pre-fix double-send case) is still recorded on the row but no
\*       longer advances the stream: the context append is a duplicate, yet the
\*       money is already gone -- which is the whole point.
\*   N6. Retry-with-the-same-idempotency-key is NOT modelled as an insert: the
\*       table-level UNIQUE(context_id, idempotency_key) turns it into a replay,
\*       so only senders holding *distinct* idempotency keys appear here -- the
\*       adversarial case for the (context_id, expected_seq) index.
\*   N7. The human resolver is modelled as an unconstrained `Resolve`
\*       (COMMITTED | FAILED).  The docs only promise resolution is human-gated,
\*       never that the human is correct, prompt, or unique.
\*   N8. `Stutter` exists because every model constant is bounded: without it
\*       each maximal finite behaviour would end in a state TLC reports as a
\*       deadlock.  It is exactly the stuttering step [][Next]_vars already
\*       permits and adds no protocol behaviour.
\*   N9. The table is a total function over the rid slots plus an `allocated`
\*       set, rather than partial with an "empty" sentinel: TLC cannot compare a
\*       record against a string sentinel when fingerprinting.
\* ---------------------------------------------------------------------------

EXTENDS Naturals, FiniteSets, TLC

CONSTANTS
    Senders,        \* competing sender processes,   e.g. {"s1","s2"}
    Seqs,           \* expected_seq values in scope, e.g. {1,2}
    Rids,           \* reservation-id slots (PK),    e.g. {1,2}
    MaxTime,        \* logical-clock bound for expires_at_ms
    TTL,            \* lease length used by sender renewal
    IncludeUnknownInActivePredicate
                    \* TRUE  = post-fix DDL
                    \* FALSE = pre-fix DDL (UNKNOWN_INTERRUPTED outside predicate)

Statuses == {"IN_FLIGHT", "COMMITTED", "FAILED", "UNKNOWN_INTERRUPTED"}

\* The WHERE clause of uq_ctx_send_active.
ActiveStatuses ==
    IF IncludeUnknownInActivePredicate
    THEN {"IN_FLIGHT", "COMMITTED", "UNKNOWN_INTERRUPTED"}
    ELSE {"IN_FLIGHT", "COMMITTED"}

\* Statuses that still represent (or may still represent) an outstanding,
\* billable provider call.  See modelling note N2.
MayEgressStatuses == {"IN_FLIGHT", "UNKNOWN_INTERRUPTED"}

Times == 0..MaxTime

\* One physical row of context_send_reservations (the rid slot is the PK).
\* everCM is a per-row history bit, not a column.
RowContent == [ sender : Senders,
                seq    : Seqs,
                status : Statuses,
                expiry : Times,
                everCM : BOOLEAN ]  \* was ever billed / committed

VARIABLES
    now,            \* logical clock standing in for expires_at_ms comparisons
    rows,           \* [Rids -> RowContent] (meaningful only on `allocated`)
    allocated,      \* SUBSET Rids -- slots holding a live row
    streamSeq,      \* context_streams.current_seq
    crashed         \* senders known dead (drives startup orphan recovery)

vars == <<now, rows, allocated, streamSeq, crashed>>

---------------------------------------------------------------------------
\* Derived predicates
---------------------------------------------------------------------------

RowsCommitted(s) == {i \in allocated : rows[i].seq = s /\ rows[i].everCM}
RowsLive(s)      == {i \in allocated : rows[i].seq = s
                                       /\ rows[i].status \in MayEgressStatuses}
RowsInFlight(s)  == {i \in allocated : rows[i].seq = s
                                       /\ rows[i].status = "IN_FLIGHT"}
RowsUnknown(s)   == {i \in allocated : rows[i].seq = s
                                       /\ rows[i].status = "UNKNOWN_INTERRUPTED"}

\* "some live row for s sits inside the partial-index predicate"
ActiveFor(s) ==
    \E i \in allocated : rows[i].seq = s /\ rows[i].status \in ActiveStatuses

\* The gate an INSERT must pass.  This IS the partial unique index.
GateOpen(s) == ~ActiveFor(s)

HasStatusFor(s, st) ==
    \E i \in allocated : rows[i].seq = s /\ rows[i].status = st

InFlightFor(s)  == HasStatusFor(s, "IN_FLIGHT")
FailedFor(s)    == HasStatusFor(s, "FAILED")
UnknownFor(s)   == HasStatusFor(s, "UNKNOWN_INTERRUPTED")
CommittedFor(s) == HasStatusFor(s, "COMMITTED")

\* every live row for s is FAILED, and at least one such row exists
OnlyFailedFor(s) ==
    /\ \E i \in allocated : rows[i].seq = s
    /\ \A i \in allocated : rows[i].seq = s => rows[i].status = "FAILED"

FreeSlot == \E i \in Rids : i \notin allocated

Expired(r) == r.expiry <= now

CapExpiry(t) == IF t + TTL > MaxTime THEN MaxTime ELSE t + TTL

NextSeq == streamSeq + 1

\* max of a finite non-empty set of naturals (the stdlib has no set-Max)
MaxSeq == CHOOSE m \in Seqs : \A s \in Seqs : s =< m

PutRow(i, r) == [rows EXCEPT ![i] = r]

---------------------------------------------------------------------------
\* Initial state
---------------------------------------------------------------------------

Init ==
    /\ now = 0
    /\ allocated = {}
    /\ rows = [i \in Rids |->
                  [ sender |-> CHOOSE s \in Senders : TRUE,
                    seq    |-> CHOOSE q \in Seqs : TRUE,
                    status |-> "FAILED",
                    expiry |-> 0,
                    everCM |-> FALSE ]]
    /\ streamSeq = 0
    /\ crashed = {}

---------------------------------------------------------------------------
\* Sender: atomic reserve-then-egress admission gate  (modelling note N1)
---------------------------------------------------------------------------

\* The INSERT.  GateOpen(seq), the free-slot test and the row creation are one
\* indivisible step: SQLite either performs the INSERT or raises a constraint.
Insert(sender, seq) ==
    /\ seq \in Seqs
    /\ seq = NextSeq
    /\ sender \notin crashed
    /\ GateOpen(seq)
    /\ \E i \in Rids \ allocated :
         /\ allocated' = allocated \cup {i}
         /\ rows' = PutRow(i, [ sender |-> sender,
                                seq    |-> seq,
                                status |-> "IN_FLIGHT",
                                expiry |-> CapExpiry(now),
                                everCM |-> FALSE ])
    /\ UNCHANGED <<now, streamSeq, crashed>>

\* Lease renewal while the response streams.
Renew(i) ==
    /\ i \in allocated
    /\ rows[i].status = "IN_FLIGHT"
    /\ rows[i].sender \notin crashed
    /\ rows' = PutRow(i, [rows[i] EXCEPT !.expiry = CapExpiry(now)])
    /\ UNCHANGED <<now, allocated, streamSeq, crashed>>

\* Provider answered: billed, and this send becomes the recorded winner.
ProviderCommit(i) ==
    /\ i \in allocated
    /\ rows[i].status = "IN_FLIGHT"
    /\ rows[i].sender \notin crashed
    /\ rows' = PutRow(i, [rows[i] EXCEPT !.status = "COMMITTED",
                                         !.everCM = TRUE])
    /\ streamSeq' = (IF rows[i].seq = NextSeq THEN rows[i].seq ELSE streamSeq)
    /\ UNCHANGED <<now, allocated, crashed>>

\* Provider rejected definitively: nothing billed, the seq is free again.
ProviderFail(i) ==
    /\ i \in allocated
    /\ rows[i].status = "IN_FLIGHT"
    /\ rows[i].sender \notin crashed
    /\ rows' = PutRow(i, [rows[i] EXCEPT !.status = "FAILED"])
    /\ UNCHANGED <<now, allocated, streamSeq, crashed>>

\* Sweeper: expired lease -> in-doubt.  (docs §1.3 "Retry semantics")
Sweep(i) ==
    /\ i \in allocated
    /\ rows[i].status = "IN_FLIGHT"
    /\ Expired(rows[i])
    /\ rows' = PutRow(i, [rows[i] EXCEPT !.status = "UNKNOWN_INTERRUPTED"])
    /\ UNCHANGED <<now, allocated, streamSeq, crashed>>

\* Startup crash recovery: orphaned IN_FLIGHT of a dead sender -> in-doubt.
\* Same transition as Sweep, different trigger (docs state the identity).
RecoverOrphan(i) ==
    /\ i \in allocated
    /\ rows[i].status = "IN_FLIGHT"
    /\ rows[i].sender \in crashed
    /\ rows' = PutRow(i, [rows[i] EXCEPT !.status = "UNKNOWN_INTERRUPTED"])
    /\ UNCHANGED <<now, allocated, streamSeq, crashed>>

\* Human-gated reconciliation (WaitingHuman).  Never automatic (note N7).
Resolve(i, outcome) ==
    /\ i \in allocated
    /\ rows[i].status = "UNKNOWN_INTERRUPTED"
    /\ outcome \in {"COMMITTED", "FAILED"}
    /\ rows' = PutRow(i, [rows[i] EXCEPT !.status = outcome,
                                         !.everCM = (outcome = "COMMITTED")])
    /\ streamSeq' = (IF outcome = "COMMITTED" /\ rows[i].seq = NextSeq
                     THEN rows[i].seq ELSE streamSeq)
    /\ UNCHANGED <<now, allocated, crashed>>

Crash(s) ==
    /\ s \notin crashed
    /\ crashed' = crashed \cup {s}
    /\ UNCHANGED <<now, rows, allocated, streamSeq>>

Restart(s) ==
    /\ s \in crashed
    /\ crashed' = crashed \ {s}
    /\ UNCHANGED <<now, rows, allocated, streamSeq>>

Tick ==
    /\ now < MaxTime
    /\ now' = now + 1
    /\ UNCHANGED <<rows, allocated, streamSeq, crashed>>

Stutter == UNCHANGED vars   \* modelling note N8

Next ==
    \/ \E s \in Senders, q \in Seqs : Insert(s, q)
    \/ \E i \in Rids :
         \/ Renew(i) \/ Sweep(i) \/ RecoverOrphan(i)
         \/ ProviderCommit(i) \/ ProviderFail(i)
    \/ \E i \in Rids, o \in {"COMMITTED", "FAILED"} : Resolve(i, o)
    \/ \E s \in Senders : Crash(s) \/ Restart(s)
    \/ Tick
    \/ Stutter

Spec == Init /\ [][Next]_vars

\* Fairness chosen so liveness never depends on the provider answering, on the
\* lease clock advancing forever, or on a human resolving in-doubt rows:
\*   (1) any enabled INSERT eventually happens   -> retries get admitted;
\*   (2) the clock keeps ticking                 -> expired leases get swept;
\*   (3) a crashed sender is eventually restarted-> a live sender always comes
\*                                                   back, so "all senders dead"
\*                                                   is not an absorbing state.
\* (3) is a REAL assumption and is necessary: without it TLC finds a legitimate
\* counterexample in which both senders have crashed and the stream can never
\* make progress again (see spec/README.md).  It is not fair on the provider, so
\* progress never depends on a call succeeding.
FairSpec ==
    Spec
    /\ SF_vars(\E s \in Senders, q \in Seqs : Insert(s, q))
    /\ SF_vars(Tick)
    /\ SF_vars(\E s \in Senders : Restart(s))

---------------------------------------------------------------------------
\* Safety invariants
---------------------------------------------------------------------------

TypeOK ==
    /\ now \in Times
    /\ rows \in [Rids -> RowContent]
    /\ allocated \in SUBSET Rids
    /\ streamSeq \in 0..MaxSeq
    /\ crashed \in SUBSET Senders

\* (a) THE NO-DOUBLE-BILL PROPERTY: across the whole behaviour at most one
\*     reservation per seq is ever COMMITTED -- at most one billed provider call
\*     per context event.  Stated over the everCM history bit so it does not
\*     lean on COMMITTED being sticky.
AtMostOneCommitted ==
    \A s \in Seqs : Cardinality(RowsCommitted(s)) =< 1

\* (b) No two reservations for the same seq may hold a provider claim at the same
\*     time.  (The literal reading "no two rows for a seq ever BOTH reach an
\*     egress-permitting state" is NOT a theorem of the design and must not be
\*     asserted: IN_FLIGHT -> FAILED legitimately frees the seq, so a retry row
\*     also reaches IN_FLIGHT.  This invariant is the correct, temporal form of
\*     the requirement: two claims are never simultaneously live, hence never
\*     simultaneously billed.)
NonDoubleEgress ==
    \A s \in Seqs : Cardinality(RowsLive(s)) =< 1

\* (b') At most one *actually open* outbound request per seq.
AtMostOneInFlight ==
    \A s \in Seqs : Cardinality(RowsInFlight(s)) =< 1

\* (b'') Never a live claim for a seq that already has a bill recorded.
NoEgressAfterCommit ==
    \A i \in allocated :
        (rows[i].status \in MayEgressStatuses /\ rows[i].everCM = FALSE)
        => RowsCommitted(rows[i].seq) = {}

\* (c) A FAILED reservation never blocks a subsequent retry.  As a safety
\*     property this is exactly "FAILED sits outside the index predicate" --
\*     the reason FAILED was left out of uq_ctx_send_active.  The eventual
\*     reading is Prop_RetryProgress below.
FailedDoesNotBlock ==
    \A s \in Seqs : OnlyFailedFor(s) => GateOpen(s)

\* The stream never regresses and grows contiguously: everything at or below
\* streamSeq is COMMITTED, everything above it is not.
CommittedIsContiguous ==
    /\ \A s \in Seqs : s =< streamSeq => CommittedFor(s)
    /\ \A s \in Seqs : s >  streamSeq => ~CommittedFor(s)

\* An in-doubt row is never turned back into an open request: the protocol has
\* no UNKNOWN_INTERRUPTED -> IN_FLIGHT action at all.  Stated structurally so a
\* future edit cannot silently reintroduce an auto-retry.
NoAutoRetryOfInDoubt ==
    \A i \in allocated :
        rows[i].status = "UNKNOWN_INTERRUPTED"
        => ~HasStatusFor(rows[i].seq, "IN_FLIGHT")

---------------------------------------------------------------------------
\* Liveness (checked only under FairSpec; see spec/README.md)
---------------------------------------------------------------------------

\* Once every row for the next seq is FAILED, a fresh IN_FLIGHT row is
\* eventually admitted -- a FAILED send cannot brick the stream.
Prop_RetryProgress ==
    \A s \in Seqs :
        (OnlyFailedFor(s) /\ s = NextSeq /\ FreeSlot) ~> InFlightFor(s)

====
