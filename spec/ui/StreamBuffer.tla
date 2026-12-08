-------------------------- MODULE StreamBuffer --------------------------
\* Exploratory TLA+ model of the frontend streaming swap.
\* Sources: docs/frontend.md §8.1 (delta buffer, atomic swap), §5.2 (deltas
\* merge into an ephemeral buffer, never the query cache), §2 (notifications
\* carry "ids + HLC only, never payloads").
\*
\* THE QUESTION THIS MODEL EXISTS TO ASK
\*   Three channels describe the same assistant block, and they are not atomic
\*   with respect to each other:
\*     (1) stream.delta            payload fragments; ephemeral; not replayed
\*     (2) context.event_appended  ids + HLC only -- NO payload (§2)
\*     (3) the query response      the authoritative committed block body
\*   Because (2) carries no payload, "the block committed" and "we hold the
\*   committed text" are separated by a round trip, and (1) keeps flowing
\*   across that gap. §8.1 says the buffer is "atomically swapped for the
\*   committed event". This model asks what "atomic" has to mean
\*   operationally, and what each cheaper reading costs.
\*
\* THE MODELLING MOVE
\*   The natural first attempt tracks one buffer and mutates it in three
\*   places. That conflates two different things and hides the bug:
\*       painted  -- tokens the user has SEEN (a fact about the DOM, history)
\*       retained -- tokens the client still HOLDS (a fact about memory, now)
\*   A swap can be honest only if the client can still compare what it painted
\*   against what the body contains. So the model keeps them apart:
\*       streamed[b]  the ordered record of painted tokens
\*       forgot[b]    TRUE once the implementation discards that record
\*   "Swap" then means one specific thing per policy, and the honesty
\*   properties read directly off the difference. This separation is the
\*   model's only real contribution; everything else is bookkeeping.
\*
\* SCALE NOTE (deliberate): blocks, not turns. A turn contains many events,
\*   and context.event_appended fires per event, so commit granularity is the
\*   block. A turn-granular model would hide the ordinary multi-block case.
\*
\* ASSUMPTIONS -- stated, NOT proved. Each is a claim about the backend; if it
\* is false the matching invariant is vacuous rather than checked:
\*   A1. Deltas do not reorder. They may be delayed past the commit.
\*   A2. Deltas are not replayed (the store is the only record of uncommitted
\*       text), so an SSE reconnect truncates it. Modelled as its own action,
\*       because it breaks honesty with no policy bug at all.
\*   A3. One tokenisation per block: streamed token indices and body token
\*       indices denote the same tokens. The interesting failure is therefore
\*       a LENGTH disagreement, which is modelled; a content disagreement is
\*       outside the model. This is the model's biggest simplification.
\*
\* KNOBS -- each a plausible implementation choice, not a strawman:
\*   SwapPolicy      "hold"      keep painting the live tokens until the body
\*                               arrives, then swap in one step. This is what
\*                               "atomically swapped" has to mean given that
\*                               the notification carries no payload.
\*                   "eager"     stop painting at notify time, await the body.
\*                               Natural if "swap" is read as "the buffer is
\*                               now obsolete". The record survives, so a gap
\*                               is still detectable.
\*                   "eagerClear"same, and discard the record too -- the
\*                               literal reading of "swapped for". Now nothing
\*                               remains to compare against, so a stream that
\*                               outran the commit becomes invisible.
\*   LateDeltaPolicy "flag"      text the body does not cover raises the gap
\*                               /refetch marker.
\*                   "drop"      discard it at the boundary.
\*   DupPolicy       "dedupe"    after the swap only the body is painted.
\*                   "concat"    the body is painted with the live record
\*                               still appended -- the swap forgot the clear.
\*   CommitPolicy    "idempotent"a re-delivered notification is a no-op.
\*                   "append"    unguarded append, so SSE replay duplicates.
\*   Reconnects      TRUE enables the SSE-reconnect truncation action.
\*
\* RUN: see run_tlc.ps1; the *_*.cfg files pin one knob set each.
\* ---------------------------------------------------------------------
EXTENDS Naturals, Integers, Sequences, FiniteSets, TLC
\* Integers is imported only for the -1 sentinel in `body` (-1 = body not yet
\* fetched). A separate boolean would avoid it; the sentinel is kept because
\* it makes "unknown" and "zero-length body" one variable instead of two.

CONSTANTS
    Blocks,          \* e.g. {b1, b2}
    MaxTokens,       \* per-block token budget, e.g. 3
    SwapPolicy,      \* "hold" | "eager" | "eagerClear"
    LateDeltaPolicy, \* "flag" | "drop"
    DupPolicy,       \* "dedupe" | "concat"
    CommitPolicy,    \* "idempotent" | "append"
    Reconnects       \* TRUE enables the SSE-reconnect truncation action

ASSUME Blocks # {}
ASSUME MaxTokens \in Nat
ASSUME SwapPolicy      \in {"hold", "eager", "eagerClear"}
ASSUME LateDeltaPolicy \in {"flag", "drop"}
ASSUME DupPolicy       \in {"dedupe", "concat"}
ASSUME CommitPolicy    \in {"idempotent", "append"}
ASSUME Reconnects      \in BOOLEAN

VARIABLES
    produced,   \* [b -> 0..MaxTokens]   tokens the producer emitted
    inflight,   \* [b -> Seq]            emitted, not yet delivered
    streamed,   \* [b -> Seq]            PAINTED tokens, in order
    forgot,     \* [b -> BOOLEAN]        the record above was discarded
    notified,   \* [b -> BOOLEAN]        context.event_appended received
    body,       \* [b -> -1..MaxTokens]  committed body length; -1 = unknown
    committed,  \* Seq(Blocks)           the flow's block list
    flagged,    \* [b -> BOOLEAN]        gap / refetch marker shown
    seen        \* ghost [b -> SUBSET]   tokens painted at some point

vars == <<produced, inflight, streamed, forgot, notified, body, committed,
          flagged, seen>>

\* ---------------------------------------------------------------------
\* Derived rendering -- the entire UI contract, in one function
\* ---------------------------------------------------------------------
InSeq(x, s) == \E i \in 1..Len(s) : s[i] = x

\* The first n token indices, as a sequence. Guarded because
\* [i \in 1..0 |-> i] is not a value TLC can build.
BodySeq(n) == IF n = 0 THEN <<>> ELSE [i \in 1..n |-> i]

\* §8.1: "AssistantTurnBlock renders [...committedBlocks, <LiveBlock/>]" and
\* "on context.event_appended the buffer is atomically swapped for the
\* committed event".
\* Kept as a SEQUENCE, not a set, because H1 is about painting a token twice
\* and sets cannot express multiplicity. (This is the second time the sequence
\* vs. set distinction bit; see README.)
RenderedSeq(b) ==
    IF body[b] >= 0
    THEN BodySeq(body[b]) \o (IF DupPolicy = "dedupe" THEN <<>> ELSE streamed[b])
    ELSE IF SwapPolicy = "hold" \/ ~notified[b] THEN streamed[b]
         ELSE <<>>

\* Tokens currently on screen, as a set. Coverage properties use this form
\* because TLC cannot enumerate a sequence as a set of pairs.
RenderedSet(b) == {RenderedSeq(b)[i] : i \in 1..Len(RenderedSeq(b))}

\* Tokens the committed body claims to contain.
BodySet(b) == IF body[b] <= 0 THEN {} ELSE 1..body[b]

\* Is there a painted token the body does not cover? This is the predicate the
\* implementation needs and must not lose.
PaintedBeyond(b, k) == \E i \in 1..Len(streamed[b]) : streamed[b][i] > k

Init ==
    /\ produced  = [b \in Blocks |-> 0]
    /\ inflight  = [b \in Blocks |-> <<>>]
    /\ streamed  = [b \in Blocks |-> <<>>]
    /\ forgot    = [b \in Blocks |-> FALSE]
    /\ notified  = [b \in Blocks |-> FALSE]
    /\ body      = [b \in Blocks |-> -1]
    /\ committed = <<>>
    /\ flagged   = [b \in Blocks |-> FALSE]
    /\ seen      = [b \in Blocks |-> {}]

\* ---------------------------------------------------------------------
\* Actions
\* ---------------------------------------------------------------------

\* Provider emits one token onto the SSE pipe.
Produce(b) ==
    /\ produced[b] < MaxTokens
    /\ produced' = [produced EXCEPT ![b] = produced[b] + 1]
    /\ inflight' = [inflight EXCEPT ![b] = Append(inflight[b], produced[b] + 1)]
    /\ UNCHANGED <<streamed, forgot, notified, body, committed, flagged>>

\* A delta arrives. It is painted unconditionally -- the handler cannot know
\* whether the block committed already, which is precisely the problem. If
\* the body is already known and does not cover this token, the honest answer
\* is the gap marker, not silence.
Deliver(b) ==
    /\ inflight[b] # <<>>
    /\ LET idx == Head(inflight[b])
       IN /\ streamed' = [streamed EXCEPT ![b] = Append(streamed[b], idx)]
          /\ inflight' = [inflight EXCEPT ![b] = Tail(inflight[b])]
          /\ flagged'  = [x \in Blocks |->
                 IF   x = b /\ body[b] >= 0 /\ idx > body[b]
                 THEN LateDeltaPolicy = "flag"
                 ELSE flagged[x]]
    /\ UNCHANGED <<produced, forgot, notified, body, committed>>

\* context.event_appended{b}. Ids only -- the body is still unknown.
\* "eagerClear" forgets the painted record here, which is the whole bug: the
\* swap is declared complete before the replacement text exists.
Notify(b) ==
    /\ ~notified[b]
    /\ ~InSeq(b, committed)
    /\ notified'  = [notified EXCEPT ![b] = TRUE]
    /\ committed' = Append(committed, b)
    /\ forgot'    = [forgot EXCEPT ![b] = (SwapPolicy = "eagerClear")]
    /\ streamed'  = IF SwapPolicy = "eagerClear"
                    THEN [streamed EXCEPT ![b] = <<>>]
                    ELSE streamed
    /\ UNCHANGED <<produced, inflight, body, flagged>>

\* The committed body resolves (the eh./context.* query returns). k is the
\* number of tokens the event contains.
\*
\* The swap is ONE transition: body length and marker update together. Under
\* "hold" this is what rules out a frame that paints neither the live tokens
\* nor the body. Under "eager"/"eagerClear" the retirement already happened at
\* Notify, which is exactly the behaviour being modelled.
BodyArrives(b, k) ==
    /\ body[b] = -1
    /\ notified[b]
    /\ k \in 0..MaxTokens
    /\ body'    = [body EXCEPT ![b] = k]
    /\ flagged' = [x \in Blocks |->
           IF   x = b /\ LateDeltaPolicy = "flag" /\ PaintedBeyond(x, k)
           THEN TRUE
           ELSE flagged[x]]
    /\ UNCHANGED <<produced, inflight, streamed, forgot, notified, committed>>

\* A re-delivered notification for an already-committed block (SSE replay
\* from maxKnownSeq after a reconnect).
ReNotify(b) ==
    /\ CommitPolicy = "append"
    /\ InSeq(b, committed)
    /\ committed' = Append(committed, b)
    /\ UNCHANGED <<produced, inflight, streamed, forgot, notified, body,
                  flagged>>

\* SSE reconnect mid-turn: deltas are not replayed (A2), so the ephemeral
\* record is truncated and whatever was painted from it is retracted.
Reconnect(b) ==
    /\ Reconnects
    /\ streamed' = [streamed EXCEPT ![b] = <<>>]
    /\ forgot'   = [forgot EXCEPT ![b] = TRUE]
    /\ UNCHANGED <<produced, inflight, notified, body, committed, flagged>>

Next0 ==
    \/ \E b \in Blocks : Produce(b)
    \/ \E b \in Blocks : Deliver(b)
    \/ \E b \in Blocks : Reconnect(b)
    \/ \E b \in Blocks : ReNotify(b)
    \/ \E b \in Blocks : Notify(b)
    \/ \E b \in Blocks, k \in 0..MaxTokens : BodyArrives(b, k)

\* `seen` is a ghost accumulating what the DOM showed.
Next ==
    /\ Next0
    /\ seen' = [b \in Blocks |-> seen[b] \union RenderedSet(b)]

Spec == Init /\ [][Next]_vars

\* ---------------------------------------------------------------------
\* Safety invariants
\* ---------------------------------------------------------------------
TypeOK ==
    /\ produced \in [Blocks -> 0..MaxTokens]
    /\ committed \in Seq(Blocks)
    /\ \A b \in Blocks : Len(streamed[b]) <= MaxTokens
    /\ \A b \in Blocks : body[b] <= MaxTokens

\* H1  No token is painted twice for the same block.
\*     Broken by DupPolicy = "concat" once the body arrives.
NoDuplicateToken ==
    \A b \in Blocks :
        LET r == RenderedSeq(b)
        IN \A i, j \in 1..Len(r) : i # j => r[i] # r[j]

\* H2  Everything the committed body contains is painted.
\*     Structural in this model (Rendered always emits Prefix(body)), kept
\*     because it pins what the swap is FOR, and would fire for any renderer
\*     that trusted the live stream over the committed body.
NoCommitLoss ==
    \A b \in Blocks : body[b] >= 0 => BodySet(b) \subseteq RenderedSet(b)

\* H3  No silent retraction: text the user has seen either stays on screen or
\*     is admitted by a gap marker. This is the no-layout-shift honesty
\*     property with teeth -- it cannot be satisfied by painting nothing,
\*     because painting nothing IS the retraction.
\*     Broken by eager swap (empty block across the body round trip), by
\*     eagerClear, by dropping late deltas, and by reconnect.
NoSilentLoss ==
    \A b \in Blocks : seen[b] \subseteq RenderedSet(b) \union
                      (IF flagged[b] THEN 1..MaxTokens ELSE {})

\* H4  If the client painted tokens the committed body does not contain, the
\*     gap marker is up. This is the property the whole exercise is about:
\*     a delta arriving after its turn's commit must never be silently
\*     dropped. eagerClear cannot satisfy it even in principle, because the
\*     evidence needed to notice the gap was deleted by the swap itself.
LateDeltaSurfaced ==
    \A b \in Blocks : body[b] >= 0 =>
        ((\E t \in seen[b] : t > body[b]) => flagged[b])

\* H5  The flow never shows the same block card twice.
BlockOnce ==
    \A i, j \in 1..Len(committed) : i # j => committed[i] # committed[j]

=============================================================================
