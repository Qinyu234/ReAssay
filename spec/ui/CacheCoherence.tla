-------------------------- MODULE CacheCoherence -------------------------
\* Exploratory TLA+ model of the snapId-keyed cache and the pinned view.
\* Sources: docs/frontend.md §5.1 ("snapId is the default pin... snapshots are
\* immutable, so queryKey = ['eh', op, snapId, args] is permanently cacheable
\* -- never invalidated, only LRU'd"), §5.2 (the invalidation table, whose
\* snapId row says "never"), §5.3 (live sync without flicker).
\*
\* THE QUESTION THIS MODEL EXISTS TO ASK
\*   "Never invalidated" is a claim about the BACKEND (snapshots really are
\*   immutable) deployed as a claim about the CACHE. A cache keyed by snapId
\*   is sound only if snapId never denotes two different trees, and only if
\*   every stored body was fetched under the key it is stored under. The
\*   model separates those two obligations because they fail differently:
\*     (i)  backend rebase  -- an id re-bound to a different tree. The cache
\*          is not wrong when it is written; it becomes wrong in place. No
\*          amount of client care detects this without re-fetching, which is
\*          exactly what "never invalidated" forbids.
\*     (ii) client mis-keying -- a body stored under a key read at STORE time
\*          rather than captured at FETCH time. This is the ordinary React
\*          bug, and unlike (i) it is detectable in the model immediately.
\*
\*   Property (ii) is where the doc's "atomic swap"-adjacent confidence in
\*   §5 is thinnest, so it gets the most attention.
\*
\* THE PINNED-VIEW HALF
\*   §4.1 says FileViewPanel is "stateless: props {path, snapId}", and §5.1
\*   says a pinned view is pinned. But a real view composes several queries
\*   (listing + file body + gutter). "No torn reads across snapshot.committed"
\*   is the claim that those slots never disagree about which snapshot they
\*   came from. Modelled with two slots, because with one slot the property
\*   is true by construction and the model would be theatre.
\*
\* WHAT IS DELIBERATELY NOT MODELLED
\*   - LRU eviction. It only removes entries; it can never make an entry
\*     disagree with truth, so it cannot affect any invariant here. Omitted
\*     rather than modelled and proved irrelevant.
\*   - Coalescing / 16 ms batching (§5.3). It reorders and merges
\*     notifications but preserves "the head is the latest committed id", so
\*     it changes which intermediate heads a view renders, not whether it can
\*     render a head that never existed. Omitted on purpose, see README.
\*
\* KNOBS:
\*   CommitPolicy "honest" a new snapshot takes a FRESH id; a bound id keeps
\*                        its tree forever (the append-only `snapshots`
\*                        contract). Under this policy the cache is sound.
\*                "rebase" an existing id is re-bound to a new tree. This is
\*                        what the schema forbids; included so the cache's
\*                        dependence on it is demonstrated, not assumed.
\*   KeyPolicy    "fetch"  a response is stored under the key it was fetched
\*                        with. Correct.
\*                "store"  a response is stored under the CURRENT head. The
\*                        bug: `cache.get(head)` instead of the captured key.
\*   PinPolicy    "pin"    both view slots read the pinned id.
\*                "latest" the body slot silently re-binds to the head, so a
\*                        "pinned" view shows current content under an old
\*                        URL. The torn-read bug.
\*
\* RUN: see run_tlc.ps1.
\* ---------------------------------------------------------------------
EXTENDS Naturals, Sequences, FiniteSets, TLC

CONSTANTS
    SnapIds,      \* e.g. {s0, s1, s2}
    Trees,        \* e.g. {"T0","T1","T2"} -- root_tree_sha256 stand-ins
    RootSnap,     \* the initially bound snapshot id, an element of SnapIds
    MaxCommits,   \* commits to explore
    CommitPolicy, \* "honest" | "rebase"
    KeyPolicy,    \* "fetch" | "store"
    PinPolicy,    \* "pin" | "latest"
    RefetchPolicy \* "never" | "allowed"

ASSUME SnapIds # {}
ASSUME Trees # {}
ASSUME RootSnap \in SnapIds
ASSUME MaxCommits \in Nat
ASSUME CommitPolicy  \in {"honest", "rebase"}
ASSUME KeyPolicy     \in {"fetch", "store"}
ASSUME PinPolicy     \in {"pin", "latest"}
ASSUME RefetchPolicy \in {"never", "allowed"}

VARIABLES
    truth,      \* [SnapIds -> Trees]   authoritative tree per bound id
    bound,      \* SUBSET SnapIds       ids that have been published
    head,       \* SnapIds              the branch head pointer
    cache,      \* [SnapIds -> Trees \cup {"absent"}]
    resp,       \* [SnapIds -> Trees \cup {"none"}] a fetched body awaiting
                \*   a store; "none" = nothing in flight for that key
    pinned,     \* SnapIds              the id the URL/status bar pins
    srcBody,    \* SnapIds \cup {"none"} which key the body slot is showing
    commits,    \* Nat
    stored      \* ghost [SnapIds -> SUBSET Trees] every body ever stored
                \*   under each key; the direct measure of cache immutability

vars == <<truth, bound, head, cache, resp, pinned, srcBody, commits, stored>>

\* ---------------------------------------------------------------------
\* The pinned view, as a function of state
\* ---------------------------------------------------------------------
\* The listing slot always reads the pinned id (it is the part that is easy to
\* get right, and modelling it as fallible would just duplicate the body slot).
SrcList == pinned

\* The body slot reads whatever the implementation bound it to.
SrcBodyEffective == IF PinPolicy = "pin" THEN pinned ELSE
                    (IF srcBody = "none" THEN "none" ELSE head)

\* What each slot actually paints.
PaintList == IF cache[SrcList] = "absent" THEN "none" ELSE cache[SrcList]
PaintBody == IF SrcBodyEffective = "none" \/ cache[SrcBodyEffective] = "absent"
             THEN "none" ELSE cache[SrcBodyEffective]

Init ==
    /\ truth   = [s \in SnapIds |->
                     IF s = RootSnap THEN CHOOSE t \in Trees : TRUE
                     ELSE CHOOSE t \in Trees : TRUE]
    /\ bound   = {RootSnap}
    /\ head    = RootSnap
    /\ cache   = [s \in SnapIds |-> "absent"]
    /\ resp    = [s \in SnapIds |-> "none"]
    /\ pinned  = RootSnap
    /\ srcBody = "none"
    /\ commits = 0
    /\ stored  = [s \in SnapIds |-> {}]

\* ---------------------------------------------------------------------
\* Actions
\* ---------------------------------------------------------------------

\* Commit: publish a snapshot and move the head (§5.2 snapshot.committed).
\* "honest" requires a fresh id -- the append-only contract. "rebase" lets a
\* bound id take a new tree, which is the contract violation the whole
\* no-invalidation scheme depends on not happening.
Commit(s, t) ==
    /\ commits < MaxCommits
    /\ s \in SnapIds
    /\ t \in Trees
    /\ (CommitPolicy = "honest" => s \notin bound)
    /\ commits' = commits + 1
    /\ bound'   = bound \union {s}
    /\ truth'   = [truth EXCEPT ![s] = t]
    /\ head'    = s
    /\ UNCHANGED <<cache, resp, pinned, srcBody, stored>>

\* Fetch: the client asks for id s. The response body is truth[s]. The
\* captured key is implicit: `resp` is indexed by the id that was requested,
\* which is exactly the guarantee KeyPolicy = "fetch" needs and
\* KeyPolicy = "store" throws away.
\*
\* RefetchPolicy = "never" models the doc literally: a snapId-keyed entry is
\* "never invalidated", so the client will not ask again for a key it already
\* holds. It CAN still ask for a key it does not hold, and after a reconnect
\* an in-flight request is lost, so `resp` can be empty for a cached key
\* without implying a refetch. What "never" forbids is re-requesting a body
\* for an id already in `cache` -- the action that would paper over a rebase.
Fetch(s) ==
    /\ s \in bound
    /\ resp[s] = "none"
    /\ (RefetchPolicy = "allowed" \/ cache[s] = "absent")
    /\ resp' = [resp EXCEPT ![s] = truth[s]]
    /\ UNCHANGED <<truth, bound, head, cache, pinned, srcBody, commits,
                   stored>>

\* Store: the response becomes a cache entry.
\* "fetch" keys it by the id it was requested with -- the captured key.
\* "store" keys it by the head pointer as it stands NOW, which is a different
\* id whenever the head moved between fetch and store. That is the classic
\* late-response bug, and it is what makes a snapId-keyed entry hold another
\* snapshot's content.
Store(s) ==
    /\ resp[s] # "none"
    /\ LET key  == IF KeyPolicy = "fetch" THEN s ELSE head
           body == resp[s]
       IN /\ cache'  = [cache EXCEPT ![key] = body]
          /\ stored' = [x \in SnapIds |->
                 IF x = key THEN stored[x] \union {body} ELSE stored[x]]
    /\ resp' = [resp EXCEPT ![s] = "none"]
    /\ UNCHANGED <<truth, bound, head, pinned, srcBody, commits>>

\* The body slot attaches to a cache-grounded key.
AttachBody(s) ==
    /\ cache[s] # "absent"
    /\ srcBody' = s
    /\ UNCHANGED <<truth, bound, head, cache, resp, pinned, commits, stored>>

\* Navigate to a pinned view (?at=<snap>), clearing the body slot as a real
\* router remount would.
Navigate(s) ==
    /\ s \in bound
    /\ pinned'  = s
    /\ srcBody' = "none"
    /\ UNCHANGED <<truth, bound, head, cache, resp, commits, stored>>

Next ==
    \/ \E s \in SnapIds, t \in Trees : Commit(s, t)
    \/ \E s \in SnapIds : Fetch(s)
    \/ \E s \in SnapIds : Store(s)
    \/ \E s \in SnapIds : AttachBody(s)
    \/ \E s \in SnapIds : Navigate(s)

Spec == Init /\ [][Next]_vars

\* ---------------------------------------------------------------------
\* Safety invariants
\* ---------------------------------------------------------------------

TypeOK ==
    /\ head   \in SnapIds
    /\ pinned \in SnapIds
    /\ commits \in 0..MaxCommits
    /\ \A s \in SnapIds : cache[s] \in Trees \union {"absent"}

\* (C1) A snapId-keyed entry is never replaced by different content.
\*      Stated over the ghost that records every body ever stored per key,
\*      because a state predicate cannot see history.
\*      Broken by KeyPolicy = "store" (two bodies under one key) -- and by
\*      CommitPolicy = "rebase" only once something is fetched again, which
\*      is exactly why the rebase config needs C2 as well.
OneBodyPerKey ==
    \A s \in SnapIds : \A a, b \in stored[s] : a = b

\* (C2) A cached entry agrees with the backend tree for its key.
\*      This is the property "never invalidated" silently assumes. Under
\*      CommitPolicy = "rebase" it fails: the entry was right when written and
\*      is wrong now, and no client action is required to make it so.
\*      This is the single most important result in this spec.
CacheAgreesWithTruth ==
    \A s \in SnapIds : cache[s] # "absent" => cache[s] = truth[s]

\* (C3) A pinned view renders the projection at its snapId, never another
\*      snapshot's content under that address. The body slot is the one that
\*      can drift; the listing slot reads `pinned` by construction.
\*      Broken by PinPolicy = "latest" (the body slot follows head).
PinnedStaysPinned ==
    SrcBodyEffective = "none" \/ SrcBodyEffective = pinned

\* (C4) No torn read: when both slots are populated they describe the same
\*      snapshot. Trivially implied by (C3) here, but stated separately
\*      because it is the property a reviewer actually cares about and it is
\*      the one that generalises to N slots.
NoTornRead ==
    PaintList = "none" \/ PaintBody = "none" \/ SrcList = SrcBodyEffective

\* ---------------------------------------------------------------------
\* Diagnostic probe (a NEGATED reachability claim, so a violation is the
\* interesting outcome).
\*
\* The hypothesis I expected this to confirm: a stale cache entry arising from
\* a backend rebase is invisible to client-side bookkeeping, whereas one
\* arising from a client mis-keying bug leaves two bodies under one key and is
\* therefore detectable. If that were true, this predicate would fail under
\* "rebase" and hold under "store".
\*
\* IT FAILS UNDER BOTH. The hypothesis is FALSE, which is the most useful
\* result in this spec:
\*   - under "rebase", the entry is stale and was written once (silent);
\*   - under "store", the entry ALSO holds one body, written under a key it
\*     was never fetched for -- `stored` cannot tell the difference, because
\*     from the cache's point of view both are "one write, wrong content".
\*
\* So C1 (OneBodyPerKey) does not detect staleness; it only detects
\* DOUBLE-WRITING, which is a strictly narrower bug. The real conclusion is
\* that no cache-local invariant can separate these two causes, and the only
\* defence against the rebase case is a backend one. Kept in the spec rather
\* than deleted because a failed prediction is evidence.
\* ---------------------------------------------------------------------
StaleEntryIsAlwaysDoubleWritten ==
    \A s \in SnapIds :
        cache[s] # "absent" =>
            (cache[s] = truth[s] \/ Cardinality(stored[s]) > 1)

=============================================================================
