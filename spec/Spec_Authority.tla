---- MODULE Spec_Authority ----
EXTENDS Naturals, Sequences, FiniteSets, TLC

CONSTANTS
    Ops,        \* e.g. {"cat", "splice", "curl"}
    Domains,    \* e.g. {"docs"}
    MaxDepth,   \* e.g. 2
    MaxGrants,  \* e.g. 4
    MaxTapes,   \* e.g. 2
    MaxTokens,  \* e.g. 3
    MaxCalls    \* e.g. 4

VARIABLES
    grants,         \* Sequence of [parentIdx: Nat, ops: SUBSET Ops, wpMode: 0..2, netDomains: SUBSET Domains, depth: 0..MaxDepth]
    tapes,          \* [1..MaxTapes -> [created: BOOLEAN, grantIdx: 0..MaxGrants, taintedPrivate: BOOLEAN]]
    tokens,         \* Sequence of [tapeId: 1..MaxTapes, grantIdx: 1..MaxGrants, revoked: BOOLEAN]
    executedCalls   \* Audit log of accepted calls at execution instant

vars == <<grants, tapes, tokens, executedCalls>>

Min(a, b) == IF a <= b THEN a ELSE b

\* Two legal root grants:
\* 1) Offline private-workspace coding grant (wpMode = 2 (RW), netDomains = {})
\* 2) Room-1 quarantined web fetcher grant (wpMode = 0 (NONE), netDomains = Domains)
RootOfflineGrant == [
    parentIdx  |-> 0,
    ops        |-> {"cat", "splice"},
    wpMode     |-> 2,
    netDomains |-> {},
    depth      |-> MaxDepth
]

RootQuarantineGrant == [
    parentIdx  |-> 0,
    ops        |-> {"curl"},
    wpMode     |-> 0,
    netDomains |-> Domains,
    depth      |-> MaxDepth
]

BlankTape == [
    created        |-> FALSE,
    grantIdx       |-> 0,
    taintedPrivate |-> FALSE
]

Init ==
    /\ grants = <<RootOfflineGrant, RootQuarantineGrant>>
    /\ tapes = [t \in 1..MaxTapes |-> BlankTape]
    /\ tokens = <<>>
    /\ executedCalls = <<>>

\* PostgreSQL BEFORE INSERT trigger: monotonic grant lattice meet + static Two-Room rule
DeriveChildGrant(pIdx, reqOps, reqMode, reqDomains, reqDepth) ==
    /\ Len(grants) < MaxGrants
    /\ pIdx \in 1..Len(grants)
    /\ grants[pIdx].depth > 0
    /\ reqDepth < grants[pIdx].depth
    /\ LET parent       == grants[pIdx]
           childOps     == parent.ops \cap reqOps
           childMode    == Min(parent.wpMode, reqMode)
           childDomains == parent.netDomains \cap reqDomains
           child        == [
               parentIdx  |-> pIdx,
               ops        |-> childOps,
               wpMode     |-> childMode,
               netDomains |-> childDomains,
               depth      |-> reqDepth
           ]
       IN /\ (childDomains # {} => childMode = 0)  \* Static Two-Room trigger guard
          /\ grants' = Append(grants, child)
    /\ UNCHANGED <<tapes, tokens, executedCalls>>

\* Create a brand-new untainted tape bound to an existing grant
CreateTape(t, gIdx) ==
    /\ ~tapes[t].created
    /\ gIdx \in 1..Len(grants)
    /\ tapes' = [tapes EXCEPT ![t] = [created |-> TRUE, grantIdx |-> gIdx, taintedPrivate |-> FALSE]]
    /\ UNCHANGED <<grants, tokens, executedCalls>>

\* Issue a turn-scoped principal token bound to (t, tapes[t].grantIdx)
IssueTurnToken(t) ==
    /\ Len(tokens) < MaxTokens
    /\ tapes[t].created
    /\ tokens' = Append(tokens, [tapeId |-> t, grantIdx |-> tapes[t].grantIdx, revoked |-> FALSE])
    /\ UNCHANGED <<grants, tapes, executedCalls>>

\* Revoke token on turn end, YieldedTool, BlockedHuman, or Halt
RevokeToken(tokIdx) ==
    /\ tokIdx \in 1..Len(tokens)
    /\ ~tokens[tokIdx].revoked
    /\ tokens' = [tokens EXCEPT ![tokIdx].revoked = TRUE]
    /\ UNCHANGED <<grants, tapes, executedCalls>>

\* Read private workspace under an active unrevoked token -> permanently flips taintedPrivate = TRUE
ReadPrivateWorkspace(tokIdx) ==
    /\ Len(executedCalls) < MaxCalls
    /\ tokIdx \in 1..Len(tokens)
    /\ LET tok == tokens[tokIdx]
           t   == tok.tapeId
           g   == tok.grantIdx
       IN /\ ~tok.revoked
          /\ tapes[t].created
          /\ tapes[t].grantIdx = g
          /\ "cat" \in grants[g].ops
          /\ grants[g].wpMode >= 1
          /\ tapes' = [tapes EXCEPT ![t].taintedPrivate = TRUE]
          /\ executedCalls' = Append(executedCalls, [
                 tokIdx     |-> tokIdx,
                 tapeId     |-> t,
                 op         |-> "cat",
                 wasRevoked |-> tok.revoked,
                 wasTainted |-> TRUE,
                 grantNet   |-> grants[g].netDomains,
                 grantWp    |-> grants[g].wpMode
             ])
    /\ UNCHANGED <<grants, tokens>>

\* Mid-session Preset switch (srcT = dstT) OR branch/child spawn carrying context (srcT # dstT)
\* Enforces Two-Room Taint Monotonicity: taintedPrivate => target grant MUST have netDomains = {}
SwitchPresetOrCarryContext(srcT, dstT, newGIdx) ==
    /\ tapes[srcT].created
    /\ newGIdx \in 1..Len(grants)
    /\ LET inheritedTaint == tapes[srcT].taintedPrivate
       IN /\ (inheritedTaint => grants[newGIdx].netDomains = {})
          /\ IF srcT = dstT
             THEN /\ tapes' = [tapes EXCEPT ![srcT].grantIdx = newGIdx]
                  \* Switching Preset revokes all tokens bound to the previous grant on srcT
                  /\ tokens' = [i \in 1..Len(tokens) |->
                                   IF tokens[i].tapeId = srcT
                                   THEN [tokens[i] EXCEPT !.revoked = TRUE]
                                   ELSE tokens[i]]
             ELSE /\ ~tapes[dstT].created
                  /\ tapes' = [tapes EXCEPT ![dstT] = [
                         created        |-> TRUE,
                         grantIdx       |-> newGIdx,
                         taintedPrivate |-> inheritedTaint
                     ]]
                  /\ UNCHANGED tokens
    /\ UNCHANGED <<grants, executedCalls>>

\* Networked curl call via PEP/PDP ticket check
InvokeNetworkCurl(tokIdx) ==
    /\ Len(executedCalls) < MaxCalls
    /\ tokIdx \in 1..Len(tokens)
    /\ LET tok == tokens[tokIdx]
           t   == tok.tapeId
           g   == tok.grantIdx
       IN /\ ~tok.revoked
          /\ tapes[t].created
          /\ tapes[t].grantIdx = g
          /\ "curl" \in grants[g].ops
          /\ grants[g].netDomains # {}
          /\ grants[g].wpMode = 0
          /\ ~tapes[t].taintedPrivate
          /\ executedCalls' = Append(executedCalls, [
                 tokIdx     |-> tokIdx,
                 tapeId     |-> t,
                 op         |-> "curl",
                 wasRevoked |-> tok.revoked,
                 wasTainted |-> tapes[t].taintedPrivate,
                 grantNet   |-> grants[g].netDomains,
                 grantWp    |-> grants[g].wpMode
             ])
    /\ UNCHANGED <<grants, tapes, tokens>>

Next ==
    \/ \E pIdx \in 1..MaxGrants, ro \in SUBSET Ops, rm \in 0..2, rd \in SUBSET Domains, rdep \in 0..MaxDepth :
        DeriveChildGrant(pIdx, ro, rm, rd, rdep)
    \/ \E t \in 1..MaxTapes, g \in 1..MaxGrants : CreateTape(t, g)
    \/ \E t \in 1..MaxTapes : IssueTurnToken(t)
    \/ \E tok \in 1..MaxTokens : RevokeToken(tok) \/ ReadPrivateWorkspace(tok) \/ InvokeNetworkCurl(tok)
    \/ \E s, d \in 1..MaxTapes, g \in 1..MaxGrants : SwitchPresetOrCarryContext(s, d, g)

Spec == Init /\ [][Next]_vars

\* --- Safety Invariants ---

TypeOK ==
    /\ Len(grants) \in 2..MaxGrants
    /\ Len(tokens) \in 0..MaxTokens
    /\ Len(executedCalls) \in 0..MaxCalls

\* 1. Child grants never escalate permissions or depth beyond parent
MonotonicGrantLattice ==
    \A i \in 1..Len(grants) :
        grants[i].parentIdx > 0 =>
            LET p == grants[grants[i].parentIdx]
            IN /\ grants[i].ops \subseteq p.ops
               /\ grants[i].wpMode <= p.wpMode
               /\ grants[i].netDomains \subseteq p.netDomains
               /\ grants[i].depth < p.depth

\* 2. Static Two-Room rule: no grant combines network access with private workspace access
TwoRoomStaticInvariant ==
    \A i \in 1..Len(grants) :
        grants[i].netDomains # {} => grants[i].wpMode = 0

\* 3. Dynamic Two-Room Taint Monotonicity: no tainted tape can ever hold a networked grant
NoTaintedNetworkGrantBinding ==
    \A t \in 1..MaxTapes :
        (tapes[t].created /\ tapes[t].taintedPrivate) => grants[tapes[t].grantIdx].netDomains = {}

\* 4. No curl execution ever occurs from a tainted lineage or private-workspace grant
NoTaintedNetworkExfiltration ==
    \A i \in 1..Len(executedCalls) :
        executedCalls[i].op = "curl" => (~executedCalls[i].wasTainted /\ executedCalls[i].grantWp = 0)

\* 5. No revoked turn token can ever execute an instruction
NoRevokedTokenExecution ==
    \A i \in 1..Len(executedCalls) : ~executedCalls[i].wasRevoked

====
