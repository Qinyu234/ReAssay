-------------------------- MODULE ApprovalGate --------------------------
\* Exploratory TLA+ model of the WaitingHuman approval gate.
\* Sources: docs/frontend.md §7.1 (card anatomy, countdown to deny,
\* Approving…/Rejecting… blocking re-entry), §7.2 (three-tier gate, batch
\* review, keyboard), §7.3 (typed egress prompts).
\*
\* THE QUESTION THIS MODEL EXISTS TO ASK
\*   §7 asks for a gate that is "livable without being bypassable". Those pull
\*   in opposite directions, and the doc's own defences are structural rather
\*   than logical: a red colour, a different dialog shape, a typed token.
\*   Colour and shape are not invariants -- they are suggestions to the user.
\*   So the question is: which of §7's claims survive when you write them as
\*   predicates over an explicit state machine, and which turn out to be
\*   stylistic?
\*
\* WHAT IS MODELLED
\*   A finite set of tickets, each with a tier and a deadline. Each ticket
\*   walks pending -> {approving | rejecting} -> {approved | denied}, or is
\*   expired by the clock. Four user paths exist: typed confirm, bare Enter,
\*   explicit deny, and batch. `how` is a ghost recording which path actually
\*   resolved each ticket, so the safety claims are about provenance and not
\*   about final state -- a ticket can be `approved` by four different routes
\*   and only some of them are acceptable.
\*
\* WHAT IS *NOT* MODELLED, AND WHY (this is a finding, not an omission)
\*   - Colour, dialog shape, "different layout", muscle memory. Not state.
\*   - `data_tier`, `wp_scopes`, taint propagation. Those are Authorizer /
\*     backend properties (spec/Spec_Authority.tla), already modelled there.
\*     Re-modelling them here would duplicate the owner's work and blur which
\*     layer is responsible for what.
\*   - "The card cannot be double-submitted" IS modelled, because it is the
\*     only one of §7.1's UI claims with a real state-machine failure mode
\*     (a second submit landing while the first RPC is in flight).
\*
\* KNOBS -- each a plausible implementation choice, not a strawman:
\*   EnterPolicy      "tiered"  bare Enter refuses destructive tickets; the
\*                             keyboard contract in §7.2 ("a destructive card
\*                             ignores Enter").
\*                    "flat"    Enter allows anything. The regression you get
\*                             if the tier check lives in CSS/classnames
\*                             instead of in the reducer.
\*   BatchPolicy      "exclude" destructive tickets are never in a batch (§7.2
\*                             "always listed alone").
\*                    "typed"   a batch MAY include destructive provided the
\*                             whole batch is confirmed by typing (§7.2
\*                             "Approve all visible requires typed confirmation
\*                             if the selection contains any is_reversible=0").
\*                             Note the doc supports both readings; the model
\*                             checks each so the tension is visible instead
\*                             of being resolved by assertion.
\*                    "flat"    unguarded batch. The bug.
\*   ExpiryPolicy     "deny"    countdown expiry resolves to denied (§7.1).
\*                    "allow"   expiry resolves to approved. Included because
\*                             "never to allow" is a claim worth falsifying.
\*   ReentryGuard     "lock"    a ticket in approving/rejecting ignores further
\*                             user input (§7.1 "cannot be double-submitted").
\*                    "open"    input is accepted during the in-flight window.
\*
\* RUN: see run_tlc.ps1.
\* ---------------------------------------------------------------------
EXTENDS Naturals, Sequences, FiniteSets, TLC

CONSTANTS
    Tickets,      \* e.g. {t1, t2, t3}
    Destructive,  \* SUBSET Tickets: the is_reversible = 0 tier (§7.2)
    ExpiresAt1,   \* SUBSET Tickets: deadline 1 -- the ones that time out first
    ExpiresAt2,   \* SUBSET Tickets: deadline 2
    MaxClock,     \* last modelled tick; every other ticket expires at it
    EnterPolicy,  \* "tiered" | "flat"
    BatchPolicy,  \* "exclude" | "typed" | "flat"
    ExpiryPolicy, \* "deny" | "allow"
    ReentryGuard  \* "lock" | "open"

ASSUME Tickets # {}
ASSUME Destructive \subseteq Tickets
ASSUME ExpiresAt1 \subseteq Tickets
ASSUME ExpiresAt2 \subseteq Tickets
ASSUME ExpiresAt1 \cap ExpiresAt2 = {}
\* TLC's .cfg language cannot express functions or tuples, so the tier map and
\* the deadline map are given as set partitions and rebuilt here. This is the
\* idiomatic TLA+ shape anyway (model values + symmetry), but it is worth
\* recording that the config format forced it -- see README.
TicketTier == [t \in Tickets |-> IF t \in Destructive THEN "destructive"
                                 ELSE "write"]
Deadline == [t \in Tickets |->
    IF   t \in ExpiresAt1 THEN 1
    ELSE IF t \in ExpiresAt2 THEN 2
    ELSE MaxClock]

ASSUME MaxClock \in Nat \ {0}
ASSUME EnterPolicy  \in {"tiered", "flat"}
ASSUME BatchPolicy  \in {"exclude", "typed", "flat"}
ASSUME ExpiryPolicy \in {"deny", "allow"}
ASSUME ReentryGuard \in {"lock", "open"}

VARIABLES
    phase,       \* [t -> {"pending","approving","rejecting","approved","denied"}]
    how,         \* ghost [t -> {"none","typed","enter","deny","batch",
                 \*                 "batch-typed","expiry"}]
    clock,       \* Nat, the ticking countdown
    submits,     \* ghost [t -> Nat] user actions accepted for t
    resolutions, \* ghost [t -> Nat] terminal transitions taken for t
    expired      \* ghost SUBSET Tickets

vars == <<phase, how, clock, submits, resolutions, expired>>

\* ---------------------------------------------------------------------
\* Helpers
\* ---------------------------------------------------------------------
IsDestructive(t) == TicketTier[t] = "destructive"

\* A ticket is live while its countdown has not run out and it is not terminal.
\* Note this deliberately does NOT require 'pending': the whole question of (c)
\* is whether input is accepted while a decision is in flight.
Live(t) == clock < Deadline[t] /\ phase[t] \notin {"approved", "denied"}

\* A tier is homogeneous across a selection iff every member agrees.
SameTier(S) == \A a, b \in S : TicketTier[a] = TicketTier[b]

\* Can the user still press things on t? "lock" refuses input during the
\* in-flight window (§7.1 "the card cannot be double-submitted and does not
\* vanish until the RPC returns"); "open" is the bug.
Accepts(t) ==
    IF ReentryGuard = "lock"
    THEN phase[t] = "pending"
    ELSE phase[t] \in {"pending", "approving", "rejecting"}

Init ==
    /\ phase       = [t \in Tickets |-> "pending"]
    /\ how         = [t \in Tickets |-> "none"]
    /\ clock       = 0
    /\ submits     = [t \in Tickets |-> 0]
    /\ resolutions = [t \in Tickets |-> 0]
    /\ expired     = {}

\* ---------------------------------------------------------------------
\* The clock: expiry resolves the ticket, it never leaves it pending
\* ---------------------------------------------------------------------
Tick ==
    /\ clock < MaxClock
    /\ LET now   == clock + 1
           ripe  == {t \in Tickets : phase[t] = "pending" /\ Deadline[t] <= now}
       IN /\ clock'   = now
          /\ expired' = expired \union ripe
          /\ phase'   = [t \in Tickets |->
                 IF   t \in ripe /\ ExpiryPolicy = "deny"  THEN "denied"
                 ELSE IF t \in ripe /\ ExpiryPolicy = "allow" THEN "approved"
                 ELSE phase[t]]
          /\ how'      = [t \in Tickets |->
                 IF t \in ripe /\ how[t] = "none" THEN "expiry" ELSE how[t]]
          /\ resolutions' = [t \in Tickets |->
                 IF t \in ripe THEN resolutions[t] + 1 ELSE resolutions[t]]
    /\ UNCHANGED <<submits>>

\* ---------------------------------------------------------------------
\* User paths
\* ---------------------------------------------------------------------

\* Typed confirmation. Legal on any tier; this is the path §7.3 requires for
\* destructive and tainted-egress tickets.
SubmitTyped(t) ==
    /\ Accepts(t)
    /\ Live(t)
    /\ phase'   = [phase EXCEPT ![t] = "approving"]
    /\ how'     = [how EXCEPT ![t] = "typed"]
    /\ submits' = [submits EXCEPT ![t] = submits[t] + 1]
    /\ UNCHANGED <<clock, resolutions, expired>>

\* Bare Enter. §7.2: "a destructive card ignores Enter and requires the typed
\* token, by design". That sentence is the entire defence against muscle
\* memory, so the model makes it a guard, not a comment.
SubmitEnter(t) ==
    /\ Accepts(t)
    /\ Live(t)
    /\ EnterPolicy = "flat" \/ ~IsDestructive(t)
    /\ phase'   = [phase EXCEPT ![t] = "approving"]
    /\ how'     = [how EXCEPT ![t] = "enter"]
    /\ submits' = [submits EXCEPT ![t] = submits[t] + 1]
    /\ UNCHANGED <<clock, resolutions, expired>>

\* Explicit deny. Always available, on every tier, including after expiry is
\* imminent -- denying must never be harder than allowing.
SubmitDeny(t) ==
    /\ Accepts(t)
    /\ Live(t)
    /\ phase'   = [phase EXCEPT ![t] = "rejecting"]
    /\ how'     = [how EXCEPT ![t] = "typed"]   \* deny is never the hazard
    /\ submits' = [submits EXCEPT ![t] = submits[t] + 1]
    /\ UNCHANGED <<clock, resolutions, expired>>

\* Batch checklist. S is the ticked subset; it must be non-empty, all
\* pending, and homogeneous in tier (a mixed selection is two cards in the
\* UI, not one checklist).
SubmitBatch(S) ==
    /\ S # {}
    /\ S \subseteq Tickets
    /\ SameTier(S)
    /\ \A t \in S : Accepts(t) /\ Live(t)
    /\ LET hasDestructive == \E t \in S : IsDestructive(t)
           allowed        == CASE BatchPolicy = "exclude" -> ~hasDestructive
                                  [] BatchPolicy = "typed"   -> TRUE
                                  [] OTHER                  -> TRUE
           recorded       == IF hasDestructive /\ BatchPolicy = "typed"
                             THEN "batch-typed" ELSE "batch"
       IN /\ allowed
          /\ phase'   = [t \in Tickets |->
                 IF t \in S THEN "approving" ELSE phase[t]]
          /\ how'     = [t \in Tickets |->
                 IF t \in S THEN recorded ELSE how[t]]
          /\ submits' = [t \in Tickets |->
                 IF t \in S THEN submits[t] + 1 ELSE submits[t]]
    /\ UNCHANGED <<clock, resolutions, expired>>

\* ---------------------------------------------------------------------
\* The RPC returns. This is the only transition into a terminal approved /
\* denied state from an in-flight one.
\* ---------------------------------------------------------------------
Complete(t, ok) ==
    /\ phase[t] \in {"approving", "rejecting"}
    /\ ok \in BOOLEAN
    \* A rejecting ticket can only resolve to denied; an approving ticket may
    \* resolve either way (the operation itself can fail after approval).
    /\ (phase[t] = "rejecting" => ~ok)
    /\ phase' = [phase EXCEPT ![t] =
           IF ok THEN "approved" ELSE "denied"]
    /\ resolutions' = [resolutions EXCEPT ![t] = resolutions[t] + 1]
    /\ UNCHANGED <<how, clock, submits, expired>>

Next ==
    \/ Tick
    \/ \E t \in Tickets : SubmitTyped(t)
    \/ \E t \in Tickets : SubmitEnter(t)
    \/ \E t \in Tickets : SubmitDeny(t)
    \/ \E S \in SUBSET Tickets : SubmitBatch(S)
    \/ \E t \in Tickets, ok \in BOOLEAN : Complete(t, ok)

Spec == Init /\ [][Next]_vars

\* ---------------------------------------------------------------------
\* Safety invariants (§7's claims, written as predicates)
\* ---------------------------------------------------------------------
TypeOK ==
    /\ clock \in 0..MaxClock
    /\ \A t \in Tickets :
        phase[t] \in {"pending","approving","rejecting","approved","denied"}

\* (a) A destructive ticket reaches 'approved' ONLY through a typed path --
\* never by bare Enter, never unguarded by batch.
DestructiveOnlyViaTyped ==
    \A t \in Tickets :
        IsDestructive(t) /\ phase[t] = "approved"
            => how[t] \in {"typed", "batch-typed"}

\* (a') The narrower reading: destructive tickets are never batched at all.
\* Stated separately because §7.2 supports it and (a) does not imply it.
DestructiveNeverBatched ==
    \A t \in Tickets :
        IsDestructive(t) => how[t] \notin {"batch", "batch-typed"}

\* (b) Expiry always resolves to denied.
ExpiryDenies ==
    \A t \in expired : phase[t] = "denied"

\* (b') Weaker and more useful than (b): a ticket that has expired is never
\* pending and never approving. Catches "expiry silently did nothing".
ExpiryResolves ==
    \A t \in expired : phase[t] \in {"denied"}

\* (c) No ticket is double-decided: at most one terminal transition.
\*     Broken by ReentryGuard = "open", where a second submit can land while
\*     the first RPC is in flight.
NoDoubleDecision ==
    \A t \in Tickets : resolutions[t] <= 1

\* (c') The in-flight window really does block re-entry: at most one accepted
\* user action per ticket. This is the invariant the "Approving…" state is
\* FOR, and it is the one a component-library button does not give you.
NoDoubleSubmit ==
    \A t \in Tickets : submits[t] <= 1

\* (d) A same-tier batch decision never includes a destructive ticket.
BatchNeverDestructive ==
    \A t \in Tickets : how[t] = "batch" => ~IsDestructive(t)

\* Every ticket that ever left 'pending' has a recorded provenance. Cheap
\* sanity check that the ghost cannot drift from the real state.
ProvenanceRecorded ==
    \A t \in Tickets :
        phase[t] # "pending" => how[t] # "none"

\* ---------------------------------------------------------------------
\* Non-vacuity probes. These are NOT properties anyone wants to hold -- they
\* are the negations of reachability claims, used to prove that a passing
\* safety invariant is not passing by accident. Each must FAIL for the
\* corresponding pass to mean anything.
\* ---------------------------------------------------------------------

\* "No write-tier ticket was ever approved via a batch."
NoWriteBatchEver ==
    \A t \in Tickets : how[t] = "batch" => FALSE

\* "No destructive ticket was ever approved via a typed batch."
NoDestructiveBatchEver ==
    \A t \in Tickets : how[t] = "batch-typed" => FALSE

\* "Bare Enter never approved anything." Used to confirm that the tiered
\* config still reaches SubmitEnter at all (i.e. it is tier-scoped, not
\* globally disabled).
NoEnterEver ==
    \A t \in Tickets : how[t] = "enter" => FALSE

=============================================================================
