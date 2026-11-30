---- MODULE Spec_Concurrency ----
EXTENDS Naturals, Sequences, FiniteSets, TLC

CONSTANTS
    Branches,   \* e.g. {"b1", "b2"}
    Workers,    \* e.g. {"w1", "w2", "w3"}
    Keys        \* e.g. {"k1", "k2"}

None == "NONE"
States == {"Idle", "Staged", "Committed", "ProbeDone", "Halted"}
Modes == {"None", "Write", "Probe"}

VARIABLES
    hlc,                \* Monotonic Hybrid Logical Clock counter
    headVer,            \* [Branches -> Nat] current committed snapshot version per branch
    commitWriteHistory, \* [Branches -> Seq(SUBSET Keys)] committed WriteSets per branch
    workerState,        \* [Workers -> States]
    workerMode,         \* [Workers -> Modes]
    workerBranch,       \* [Workers -> Branches \cup {None}]
    baseVer,            \* [Workers -> Nat] version pinned during Phase-1 short read tx
    commitVer,          \* [Workers -> Nat] version assigned upon Phase-2 commit
    commitHlc,          \* [Workers -> Nat] HLC stamped upon Phase-2 commit
    readSet,            \* [Workers -> SUBSET Keys]
    writeSet,           \* [Workers -> SUBSET Keys]
    egressDispatched,   \* [Workers -> BOOLEAN] TRUE iff committed external write/egress released
    probeStale          \* [Workers -> BOOLEAN] TRUE iff branch moved while read-only probe ran

vars == <<
    hlc, headVer, commitWriteHistory,
    workerState, workerMode, workerBranch,
    baseVer, commitVer, commitHlc,
    readSet, writeSet, egressDispatched, probeStale
>>

Init ==
    /\ hlc = 0
    /\ headVer = [b \in Branches |-> 0]
    /\ commitWriteHistory = [b \in Branches |-> <<>>]
    /\ workerState = [w \in Workers |-> "Idle"]
    /\ workerMode = [w \in Workers |-> "None"]
    /\ workerBranch = [w \in Workers |-> None]
    /\ baseVer = [w \in Workers |-> 0]
    /\ commitVer = [w \in Workers |-> 0]
    /\ commitHlc = [w \in Workers |-> 0]
    /\ readSet = [w \in Workers |-> {}]
    /\ writeSet = [w \in Workers |-> {}]
    /\ egressDispatched = [w \in Workers |-> FALSE]
    /\ probeStale = [w \in Workers |-> FALSE]

\* Union of all WriteSets committed on branch b strictly after bVer
WritesSince(b, bVer) ==
    UNION {
        commitWriteHistory[b][i] :
            i \in {j \in 1..Len(commitWriteHistory[b]) : j > bVer}
    }

\* Phase 1 Short SQL Read Transaction for a Writer (pins baseVer and ReadSet, releases DB lock)
Phase1StageWrite(w, b, rs, ws) ==
    /\ workerState[w] = "Idle"
    /\ rs # {} /\ ws # {}
    /\ workerState' = [workerState EXCEPT ![w] = "Staged"]
    /\ workerMode' = [workerMode EXCEPT ![w] = "Write"]
    /\ workerBranch' = [workerBranch EXCEPT ![w] = b]
    /\ baseVer' = [baseVer EXCEPT ![w] = headVer[b]]
    /\ readSet' = [readSet EXCEPT ![w] = rs]
    /\ writeSet' = [writeSet EXCEPT ![w] = ws]
    /\ UNCHANGED <<hlc, headVer, commitWriteHistory, commitVer, commitHlc, egressDispatched, probeStale>>

\* Phase 1 for a Read-Only Boxfile Probe (e.g. cargo test / pytest): non-blocking, zero WriteSet
Phase1StageProbe(w, b) ==
    /\ workerState[w] = "Idle"
    /\ workerState' = [workerState EXCEPT ![w] = "Staged"]
    /\ workerMode' = [workerMode EXCEPT ![w] = "Probe"]
    /\ workerBranch' = [workerBranch EXCEPT ![w] = b]
    /\ baseVer' = [baseVer EXCEPT ![w] = headVer[b]]
    /\ readSet' = [readSet EXCEPT ![w] = Keys]
    /\ writeSet' = [writeSet EXCEPT ![w] = {}]
    /\ UNCHANGED <<hlc, headVer, commitWriteHistory, commitVer, commitHlc, egressDispatched, probeStale>>

\* Phase 2 SERIALIZABLE Commit: checks (ReadSet \cup WriteSet) \cap WritesSince(b, baseVer) = {}
\* Prevents BOTH Write Skew AND Lost Update; conflicts trigger SCOPED halt on worker w only
Phase2CommitOrScopedHalt(w) ==
    /\ workerState[w] = "Staged"
    /\ workerMode[w] = "Write"
    /\ LET b == workerBranch[w]
           nextVer == headVer[b] + 1
           nextHlc == hlc + 1
       IN IF ((readSet[w] \cup writeSet[w]) \cap WritesSince(b, baseVer[w])) = {}
          THEN /\ hlc' = nextHlc
               /\ headVer' = [headVer EXCEPT ![b] = nextVer]
               /\ commitWriteHistory' = [commitWriteHistory EXCEPT ![b] = Append(@, writeSet[w])]
               /\ workerState' = [workerState EXCEPT ![w] = "Committed"]
               /\ commitVer' = [commitVer EXCEPT ![w] = nextVer]
               /\ commitHlc' = [commitHlc EXCEPT ![w] = nextHlc]
               /\ egressDispatched' = [egressDispatched EXCEPT ![w] = TRUE]
               /\ UNCHANGED <<workerMode, workerBranch, baseVer, readSet, writeSet, probeStale>>
          ELSE /\ workerState' = [workerState EXCEPT ![w] = "Halted"]
               /\ UNCHANGED <<hlc, headVer, commitWriteHistory, workerMode, workerBranch, baseVer, commitVer, commitHlc, readSet, writeSet, egressDispatched, probeStale>>

\* Read-only probe finishes without blocking or halting writers; flags stale_verification if branch moved
CompleteProbe(w) ==
    /\ workerState[w] = "Staged"
    /\ workerMode[w] = "Probe"
    /\ LET b == workerBranch[w]
       IN /\ workerState' = [workerState EXCEPT ![w] = "ProbeDone"]
          /\ probeStale' = [probeStale EXCEPT ![w] = (headVer[b] # baseVer[w])]
    /\ UNCHANGED <<hlc, headVer, commitWriteHistory, workerMode, workerBranch, baseVer, commitVer, commitHlc, readSet, writeSet, egressDispatched>>

\* Simple per-step Watchdog timeout: halts ONLY the wedged worker cleanly
WatchdogHalt(w) ==
    /\ workerState[w] = "Staged"
    /\ workerState' = [workerState EXCEPT ![w] = "Halted"]
    /\ UNCHANGED <<hlc, headVer, commitWriteHistory, workerMode, workerBranch, baseVer, commitVer, commitHlc, readSet, writeSet, egressDispatched, probeStale>>

Next ==
    \/ \E w \in Workers, b \in Branches, rs \in SUBSET Keys, ws \in SUBSET Keys :
        Phase1StageWrite(w, b, rs, ws)
    \/ \E w \in Workers, b \in Branches : Phase1StageProbe(w, b)
    \/ \E w \in Workers : Phase2CommitOrScopedHalt(w) \/ CompleteProbe(w) \/ WatchdogHalt(w)

Spec == Init /\ [][Next]_vars

\* --- Safety Invariants ---

TypeOK ==
    /\ hlc \in 0..Cardinality(Workers)
    /\ workerState \in [Workers -> States]
    /\ workerMode \in [Workers -> Modes]
    /\ egressDispatched \in [Workers -> BOOLEAN]
    /\ probeStale \in [Workers -> BOOLEAN]

\* 1. No Lost Update: concurrent writers from the same baseVer on the same branch never commit overlapping WriteSets
NoLostUpdate ==
    \A w1, w2 \in Workers :
        (w1 # w2
         /\ workerBranch[w1] = workerBranch[w2]
         /\ baseVer[w1] = baseVer[w2]
         /\ workerState[w1] = "Committed"
         /\ workerState[w2] = "Committed")
            => (writeSet[w1] \cap writeSet[w2] = {})

\* 2. Serializability (No Write Skew): if w1 committed before w2 on the same branch while w2 read an older snapshot,
\*    w1's writes are disjoint from w2's ReadSet U WriteSet
SerializabilityNoWriteSkew ==
    \A w1, w2 \in Workers :
        (w1 # w2
         /\ workerBranch[w1] = workerBranch[w2]
         /\ workerState[w1] = "Committed"
         /\ workerState[w2] = "Committed"
         /\ commitVer[w1] < commitVer[w2]
         /\ baseVer[w2] < commitVer[w1])
            => (writeSet[w1] \cap (readSet[w2] \cup writeSet[w2]) = {})

\* 3. HLC strictly increases along commit order on every branch
HlcMonotonicity ==
    \A w1, w2 \in Workers :
        (workerBranch[w1] = workerBranch[w2]
         /\ workerState[w1] = "Committed"
         /\ workerState[w2] = "Committed"
         /\ commitVer[w1] < commitVer[w2])
            => (commitHlc[w1] < commitHlc[w2])

\* 4. No halted worker ever dispatches irreversible egress
NoLeakedEgressOnHalt ==
    \A w \in Workers :
        workerState[w] = "Halted" => ~egressDispatched[w]

\* 5. Read-only probes never mutate branch head or dispatch write egress
ProbesNeverMutateHead ==
    \A w \in Workers :
        workerMode[w] = "Probe" => (~egressDispatched[w] /\ commitVer[w] = 0)

====
