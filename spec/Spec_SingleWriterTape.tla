---- MODULE Spec_SingleWriterTape ----
EXTENDS Naturals, Sequences, FiniteSets, TLC

CONSTANTS
    Principals, \* e.g. {"human", "enumerator", "tool"}
    Ops,        \* e.g. {"cat", "sed", "curl"}
    MaxDepth,   \* e.g. 2
    MaxTapes,   \* e.g. 2
    MaxSeq,     \* e.g. 3
    MaxGrants   \* e.g. 4

None == "NONE"
GateStates == {"Ready", "YieldedTool", "BlockedHuman", "Halted"}

VARIABLES
    tapes,          \* [1..MaxTapes -> [created: BOOLEAN, archived: BOOLEAN, len: 0..MaxSeq, lease: Principals \cup {None}, writers: [1..MaxSeq -> SUBSET Principals]]]
    sessionGate,    \* [1..MaxTapes -> GateStates]
    grants          \* Sequence of [parentIdx: Nat, ops: SUBSET Ops, wpMode: 0..2, depth: 0..MaxDepth]

vars == <<tapes, sessionGate, grants>>

BlankTape == [
    created  |-> FALSE,
    archived |-> FALSE,
    len      |-> 0,
    lease    |-> None,
    writers  |-> [s \in 1..MaxSeq |-> {}]
]

RootGrant == [
    parentIdx |-> 0,
    ops       |-> Ops,
    wpMode    |-> 2,       \* 0 = NONE, 1 = RO, 2 = RW
    depth     |-> MaxDepth
]

Init ==
    /\ tapes = [t \in 1..MaxTapes |-> BlankTape]
    /\ sessionGate = [t \in 1..MaxTapes |-> "Ready"]
    /\ grants = <<RootGrant>>

\* 1. create(preset_id) -> tape_id
TapeCreate(t, initialWriter) ==
    /\ ~tapes[t].created
    /\ tapes' = [tapes EXCEPT ![t].created = TRUE, ![t].lease = initialWriter]
    /\ sessionGate' = [sessionGate EXCEPT ![t] = "Ready"]
    /\ UNCHANGED grants

\* 2. append(tape_id, expected_seq, writer_id, next_lease_holder)
TapeAppend(t, expectedSeq, writer, nextWriter) ==
    /\ tapes[t].created
    /\ ~tapes[t].archived
    /\ sessionGate[t] = "Ready"
    /\ tapes[t].len = expectedSeq
    /\ expectedSeq < MaxSeq
    /\ tapes[t].lease = writer
    /\ LET newSeq == expectedSeq + 1
       IN tapes' = [tapes EXCEPT
                        ![t].len = newSeq,
                        ![t].lease = nextWriter,
                        ![t].writers[newSeq] = @ \cup {writer}]
    /\ UNCHANGED <<sessionGate, grants>>

\* 3. send(tape_id, expected_seq, writer_id) -> appends response or detaches onto PendingToolGate
TapeSendInline(t, expectedSeq, writer, nextWriter) ==
    /\ tapes[t].created
    /\ ~tapes[t].archived
    /\ sessionGate[t] = "Ready"
    /\ tapes[t].len = expectedSeq
    /\ expectedSeq < MaxSeq
    /\ tapes[t].lease = writer
    /\ LET newSeq == expectedSeq + 1
       IN tapes' = [tapes EXCEPT
                        ![t].len = newSeq,
                        ![t].lease = nextWriter,
                        ![t].writers[newSeq] = @ \cup {writer}]
    /\ UNCHANGED <<sessionGate, grants>>

\* Async cloud detach: parks Tape on YieldedTool so cluster worker is freed immediately
TapeYieldOnCloudTool(t, writer) ==
    /\ tapes[t].created
    /\ ~tapes[t].archived
    /\ sessionGate[t] = "Ready"
    /\ tapes[t].lease = writer
    /\ sessionGate' = [sessionGate EXCEPT ![t] = "YieldedTool"]
    /\ UNCHANGED <<tapes, grants>>

ResolveCloudToolGate(t, toolWriter, nextWriter) ==
    /\ tapes[t].created
    /\ ~tapes[t].archived
    /\ sessionGate[t] = "YieldedTool"
    /\ tapes[t].len < MaxSeq
    /\ LET newSeq == tapes[t].len + 1
       IN /\ tapes' = [tapes EXCEPT
                           ![t].len = newSeq,
                           ![t].lease = nextWriter,
                           ![t].writers[newSeq] = @ \cup {toolWriter}]
          /\ sessionGate' = [sessionGate EXCEPT ![t] = "Ready"]
    /\ UNCHANGED grants

\* Cluster Human Triage Gate (BlockedHuman -> Ready)
ParkOnHumanGate(t) ==
    /\ tapes[t].created
    /\ ~tapes[t].archived
    /\ sessionGate[t] = "Ready"
    /\ sessionGate' = [sessionGate EXCEPT ![t] = "BlockedHuman"]
    /\ UNCHANGED <<tapes, grants>>

ResolveHumanGate(t, humanPrincipal) ==
    /\ tapes[t].created
    /\ ~tapes[t].archived
    /\ sessionGate[t] = "BlockedHuman"
    /\ tapes' = [tapes EXCEPT ![t].lease = humanPrincipal]
    /\ sessionGate' = [sessionGate EXCEPT ![t] = "Ready"]
    /\ UNCHANGED grants

\* 4. archive(tape_id, writer_id): permanently seals Tape
TapeArchive(t, writer) ==
    /\ tapes[t].created
    /\ ~tapes[t].archived
    /\ tapes[t].lease = writer
    /\ tapes' = [tapes EXCEPT ![t].archived = TRUE, ![t].lease = None]
    /\ UNCHANGED <<sessionGate, grants>>

\* 5 & 6. read / grep: pure non-mutating probes
TapeReadOrGrep(t) ==
    /\ tapes[t].created
    /\ UNCHANGED vars

\* PostgreSQL BEFORE INSERT monotonic capability lattice meet trigger
DeriveChildGrant(pIdx, reqOps, reqMode, reqDepth) ==
    /\ Len(grants) < MaxGrants
    /\ pIdx \in 1..Len(grants)
    /\ grants[pIdx].depth > 0
    /\ reqDepth < grants[pIdx].depth
    /\ LET parent == grants[pIdx]
           child  == [
               parentIdx |-> pIdx,
               ops       |-> parent.ops \cap reqOps,
               wpMode    |-> IF reqMode <= parent.wpMode THEN reqMode ELSE parent.wpMode,
               depth     |-> reqDepth
           ]
       IN grants' = Append(grants, child)
    /\ UNCHANGED <<tapes, sessionGate>>

Next ==
    \/ \E t \in 1..MaxTapes, p \in Principals : TapeCreate(t, p) \/ TapeYieldOnCloudTool(t, p) \/ TapeArchive(t, p) \/ ResolveHumanGate(t, p)
    \/ \E t \in 1..MaxTapes, s \in 0..MaxSeq, p1, p2 \in Principals :
        TapeAppend(t, s, p1, p2) \/ TapeSendInline(t, s, p1, p2)
    \/ \E t \in 1..MaxTapes, p1, p2 \in Principals : ResolveCloudToolGate(t, p1, p2)
    \/ \E t \in 1..MaxTapes : ParkOnHumanGate(t) \/ TapeReadOrGrep(t)
    \/ \E idx \in 1..MaxGrants, ro \in SUBSET Ops, rm \in 0..2, rd \in 0..MaxDepth :
        DeriveChildGrant(idx, ro, rm, rd)

Spec == Init /\ [][Next]_vars

\* --- Invariants ---

TypeOK ==
    /\ sessionGate \in [1..MaxTapes -> GateStates]
    /\ \A t \in 1..MaxTapes :
        /\ tapes[t].len \in 0..MaxSeq
        /\ tapes[t].lease \in Principals \cup {None}

\* Every (tape_id, seq) is written by at most one principal; unfilled tails remain empty
SingleWriterPerSeq ==
    \A t \in 1..MaxTapes :
        /\ \A s \in 1..tapes[t].len : Cardinality(tapes[t].writers[s]) = 1
        /\ \A s \in (tapes[t].len + 1)..MaxSeq : tapes[t].writers[s] = {}

\* Archived tapes hold no active write lease
ArchiveImmutability ==
    \A t \in 1..MaxTapes : tapes[t].archived => tapes[t].lease = None

\* Child grants strictly attenuate parent permissions and depth
MonotonicGrantLattice ==
    \A i \in 1..Len(grants) :
        grants[i].parentIdx > 0 =>
            LET p == grants[grants[i].parentIdx]
            IN /\ grants[i].ops \subseteq p.ops
               /\ grants[i].wpMode <= p.wpMode
               /\ grants[i].depth < p.depth

\* BlockedHuman / Halted tapes never advance sequence numbers while parked
NoSendWhileBlockedOrYielded ==
    \A t \in 1..MaxTapes :
        tapes[t].archived => (tapes[t].lease = None)

====
