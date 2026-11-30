---- MODULE Spec_TimeGate ----
EXTENDS Naturals, Sequences, FiniteSets, TLC

CONSTANTS
    Workers,        \* e.g. {"w1", "w2"}
    Keys,           \* e.g. {"k1", "k2"}
    DeliveryExp,    \* Expected upstream delivery bound, e.g. 1
    CommitWait,     \* Irreversible commit-wait barrier, e.g. 2 (strictly > DeliveryExp)
    WatchdogMax     \* Hard system watchdog ceiling, e.g. 3 (strictly > CommitWait)

ASSUME
    /\ DeliveryExp \in Nat /\ CommitWait \in Nat /\ WatchdogMax \in Nat
    /\ 0 < DeliveryExp
    /\ DeliveryExp < CommitWait
    /\ CommitWait < WatchdogMax

States == {"Idle", "StagedRead", "BufferingEgress", "Committed", "Halted"}

VARIABLES
    headVer,            \* Current committed workplace snapshot version
    commitWriteHistory, \* Sequence of committed WriteSets (1-indexed by version)
    workerState,        \* [Workers -> States]
    baseVer,            \* [Workers -> Nat] version pinned during short Read Transaction
    readSet,            \* [Workers -> SUBSET Keys]
    writeSet,           \* [Workers -> SUBSET Keys]
    msgArrived,         \* [Workers -> BOOLEAN]
    omissionFault,      \* [Workers -> BOOLEAN]
    egressDispatched,   \* [Workers -> BOOLEAN] TRUE iff irreversible external bytes left the host
    timer,              \* [Workers -> 0..WatchdogMax] bounded countdown/phase clock (zero unbounded Nat growth)
    hiccupStall         \* BOOLEAN: in-process Hiccup Meter detects host OS/GC global stall

vars == <<headVer, commitWriteHistory, workerState, baseVer, readSet, writeSet, msgArrived, omissionFault, egressDispatched, timer, hiccupStall>>

Init ==
    /\ headVer = 0
    /\ commitWriteHistory = <<>>
    /\ workerState = [w \in Workers |-> "Idle"]
    /\ baseVer = [w \in Workers |-> 0]
    /\ readSet = [w \in Workers |-> {}]
    /\ writeSet = [w \in Workers |-> {}]
    /\ msgArrived = [w \in Workers |-> FALSE]
    /\ omissionFault = [w \in Workers |-> FALSE]
    /\ egressDispatched = [w \in Workers |-> FALSE]
    /\ timer = [w \in Workers |-> 0]
    /\ hiccupStall = FALSE

\* Helper: union of all WriteSets committed strictly after bVer
WritesSince(bVer) ==
    UNION {commitWriteHistory[i] : i \in {j \in 1..Len(commitWriteHistory) : j > bVer}}

\* Full-Line Halt: cancels all un-committed in-flight workers without dispatching buffered egress
FullLineHalt(triggerWorker, isOmission) ==
    /\ workerState' = [w \in Workers |-> IF workerState[w] = "Committed" THEN "Committed" ELSE "Halted"]
    /\ omissionFault' = [omissionFault EXCEPT ![triggerWorker] = @ \/ isOmission]
    /\ UNCHANGED <<headVer, commitWriteHistory, baseVer, readSet, writeSet, msgArrived, egressDispatched, timer, hiccupStall>>

\* Phase 1 Short SQL Read Transaction: pins baseVer and ReadSet, releases DB lock immediately
Phase1StageRead(w, rs, ws) ==
    /\ workerState[w] = "Idle"
    /\ rs # {} /\ ws # {}
    /\ workerState' = [workerState EXCEPT ![w] = "StagedRead"]
    /\ baseVer' = [baseVer EXCEPT ![w] = headVer]
    /\ readSet' = [readSet EXCEPT ![w] = rs]
    /\ writeSet' = [writeSet EXCEPT ![w] = ws]
    /\ timer' = [timer EXCEPT ![w] = 0]
    /\ UNCHANGED <<headVer, commitWriteHistory, msgArrived, omissionFault, egressDispatched, hiccupStall>>

\* Upstream causal message arrives within [0, DeliveryExp]
UpstreamArriveInWindow(w) ==
    /\ workerState[w] = "StagedRead"
    /\ timer[w] <= DeliveryExp
    /\ msgArrived' = [msgArrived EXCEPT ![w] = TRUE]
    /\ workerState' = [workerState EXCEPT ![w] = "BufferingEgress"]
    /\ UNCHANGED <<headVer, commitWriteHistory, baseVer, readSet, writeSet, omissionFault, egressDispatched, timer, hiccupStall>>

\* Tardy omission past DeliveryExp while Hiccup Meter is nominal -> Full-Line Halt before CommitWait
DetectTardyOmission(w) ==
    /\ workerState[w] = "StagedRead"
    /\ timer[w] > DeliveryExp
    /\ ~msgArrived[w]
    /\ ~hiccupStall
    /\ FullLineHalt(w, TRUE)

\* Host OS/GC global stall observed by Hiccup Meter
SetHiccup(flag) ==
    /\ hiccupStall # flag
    /\ hiccupStall' = flag
    /\ UNCHANGED <<headVer, commitWriteHistory, workerState, baseVer, readSet, writeSet, msgArrived, omissionFault, egressDispatched, timer>>

\* Phase 2 SERIALIZABLE Commit + Irreversible Egress Release (gated by timer >= CommitWait)
Phase2CommitOrHalt(w) ==
    /\ workerState[w] = "BufferingEgress"
    /\ msgArrived[w]
    /\ ~omissionFault[w]
    /\ timer[w] >= CommitWait
    /\ timer[w] < WatchdogMax
    /\ IF readSet[w] \cap WritesSince(baseVer[w]) = {}
       THEN /\ headVer' = headVer + 1
            /\ commitWriteHistory' = Append(commitWriteHistory, writeSet[w])
            /\ workerState' = [workerState EXCEPT ![w] = "Committed"]
            /\ egressDispatched' = [egressDispatched EXCEPT ![w] = TRUE]
            /\ UNCHANGED <<baseVer, readSet, writeSet, msgArrived, omissionFault, timer, hiccupStall>>
       ELSE FullLineHalt(w, FALSE)

\* Hard WatchdogMax breach halts any remaining active step cleanly
WatchdogBreach(w) ==
    /\ workerState[w] \in {"StagedRead", "BufferingEgress"}
    /\ timer[w] = WatchdogMax
    /\ FullLineHalt(w, FALSE)

\* Bounded discrete tick (never exceeds WatchdogMax)
Tick ==
    /\ \E w \in Workers : workerState[w] \in {"StagedRead", "BufferingEgress"} /\ timer[w] < WatchdogMax
    \* Any overdue nominal omission must be handled rather than silently crossing CommitWait
    /\ \A w \in Workers :
        (workerState[w] = "StagedRead" /\ timer[w] = DeliveryExp /\ ~msgArrived[w] /\ ~hiccupStall)
            => timer[w] + 1 < CommitWait \/ DeliveryExp + 1 <= CommitWait
    /\ timer' = [w \in Workers |->
                    IF workerState[w] \in {"StagedRead", "BufferingEgress"} /\ timer[w] < WatchdogMax
                    THEN timer[w] + 1
                    ELSE timer[w]]
    /\ UNCHANGED <<headVer, commitWriteHistory, workerState, baseVer, readSet, writeSet, msgArrived, omissionFault, egressDispatched, hiccupStall>>

Next ==
    \/ \E w \in Workers, rs \in SUBSET Keys, ws \in SUBSET Keys : Phase1StageRead(w, rs, ws)
    \/ \E w \in Workers : UpstreamArriveInWindow(w) \/ DetectTardyOmission(w) \/ Phase2CommitOrHalt(w) \/ WatchdogBreach(w)
    \/ \E b \in BOOLEAN : SetHiccup(b)
    \/ Tick

Spec == Init /\ [][Next]_vars

\* --- Invariants ---

TypeOK ==
    /\ headVer \in 0..Cardinality(Workers)
    /\ workerState \in [Workers -> States]
    /\ timer \in [Workers -> 0..WatchdogMax]
    /\ egressDispatched \in [Workers -> BOOLEAN]

BarrierInequalityHolds ==
    DeliveryExp < CommitWait /\ CommitWait < WatchdogMax

\* Safety 1: No aborted/halted or omission-faulted step ever leaks irreversible external egress
NoLeakedIrreversibleOnRollback ==
    \A w \in Workers :
        (workerState[w] = "Halted" \/ omissionFault[w] \/ ~msgArrived[w]) => ~egressDispatched[w]

\* Safety 2: Classic Write Skew (concurrent workers on identical baseVer where w1 writes into w2's ReadSet) cannot both commit
WriteSkewPrevented ==
    \A w1, w2 \in Workers :
        (w1 # w2 /\ baseVer[w1] = baseVer[w2] /\ (writeSet[w1] \cap readSet[w2] # {}))
            => ~(workerState[w1] = "Committed" /\ workerState[w2] = "Committed")

====
