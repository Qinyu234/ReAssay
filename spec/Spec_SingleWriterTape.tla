---- MODULE Spec_SingleWriterTape ----
EXTENDS Naturals, Sequences, FiniteSets, TLC

CONSTANTS
    Principals, \* e.g. {"human", "enumerator", "tool"}
    MaxTapes,   \* e.g. 2
    MaxSeq      \* e.g. 3

None == "NONE"
GateStates == {"Ready", "YieldedTool", "BlockedHuman", "Halted"}

VARIABLES
    tapes,          \* [1..MaxTapes -> [created, archived, len, lease, writers, writeGate]]
    sessionGate     \* [1..MaxTapes -> GateStates]

vars == <<tapes, sessionGate>>

BlankTape == [
    created   |-> FALSE,
    archived  |-> FALSE,
    len       |-> 0,
    lease     |-> None,
    writers   |-> [s \in 1..MaxSeq |-> {}],
    writeGate |-> [s \in 1..MaxSeq |-> None]
]

Init ==
    /\ tapes = [t \in 1..MaxTapes |-> BlankTape]
    /\ sessionGate = [t \in 1..MaxTapes |-> "Ready"]

\* 1. create(preset_id) -> tape_id
TapeCreate(t, initialWriter) ==
    /\ ~tapes[t].created
    /\ tapes' = [tapes EXCEPT ![t].created = TRUE, ![t].lease = initialWriter]
    /\ sessionGate' = [sessionGate EXCEPT ![t] = "Ready"]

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
                        ![t].writers[newSeq] = @ \cup {writer},
                        ![t].writeGate[newSeq] = sessionGate[t]]
    /\ UNCHANGED sessionGate

\* 3. send(tape_id, expected_seq, writer_id) -> inline assistant response turn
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
                        ![t].writers[newSeq] = @ \cup {writer},
                        ![t].writeGate[newSeq] = sessionGate[t]]
    /\ UNCHANGED sessionGate

\* Local async Boxfile detach: parks Tape on YieldedTool and releases active turn lease
TapeYieldOnLocalTool(t, writer) ==
    /\ tapes[t].created
    /\ ~tapes[t].archived
    /\ sessionGate[t] = "Ready"
    /\ tapes[t].lease = writer
    /\ tapes' = [tapes EXCEPT ![t].lease = None]
    /\ sessionGate' = [sessionGate EXCEPT ![t] = "YieldedTool"]

\* Local tool completion: ONLY "tool" principal appends result and transitions YieldedTool -> Ready
ResolveLocalToolGate(t, nextWriter) ==
    /\ tapes[t].created
    /\ ~tapes[t].archived
    /\ sessionGate[t] = "YieldedTool"
    /\ tapes[t].len < MaxSeq
    /\ LET newSeq == tapes[t].len + 1
       IN /\ tapes' = [tapes EXCEPT
                           ![t].len = newSeq,
                           ![t].lease = nextWriter,
                           ![t].writers[newSeq] = @ \cup {"tool"},
                           ![t].writeGate[newSeq] = "YieldedTool"]
          /\ sessionGate' = [sessionGate EXCEPT ![t] = "Ready"]

\* Human Triage Gate (Ready -> BlockedHuman releases lease; ResolveHumanGate restores Ready)
ParkOnHumanGate(t) ==
    /\ tapes[t].created
    /\ ~tapes[t].archived
    /\ sessionGate[t] = "Ready"
    /\ tapes' = [tapes EXCEPT ![t].lease = None]
    /\ sessionGate' = [sessionGate EXCEPT ![t] = "BlockedHuman"]

ResolveHumanGate(t, humanPrincipal) ==
    /\ tapes[t].created
    /\ ~tapes[t].archived
    /\ sessionGate[t] = "BlockedHuman"
    /\ tapes' = [tapes EXCEPT ![t].lease = humanPrincipal]
    /\ sessionGate' = [sessionGate EXCEPT ![t] = "Ready"]

\* Scoped Branch Halt: parks tape in Halted and clears active write lease
HaltSession(t) ==
    /\ tapes[t].created
    /\ ~tapes[t].archived
    /\ sessionGate[t] \in {"Ready", "YieldedTool", "BlockedHuman"}
    /\ tapes' = [tapes EXCEPT ![t].lease = None]
    /\ sessionGate' = [sessionGate EXCEPT ![t] = "Halted"]

\* 4. archive(tape_id, writer_id): permanently seals Tape
TapeArchive(t, writer) ==
    /\ tapes[t].created
    /\ ~tapes[t].archived
    /\ tapes[t].lease = writer
    /\ tapes' = [tapes EXCEPT ![t].archived = TRUE, ![t].lease = None]
    /\ UNCHANGED sessionGate

\* 5 & 6. read / grep: pure non-mutating probes
TapeReadOrGrep(t) ==
    /\ tapes[t].created
    /\ UNCHANGED vars

Next ==
    \/ \E t \in 1..MaxTapes, p \in Principals :
        TapeCreate(t, p) \/ TapeYieldOnLocalTool(t, p) \/ TapeArchive(t, p) \/ ResolveHumanGate(t, p) \/ ResolveLocalToolGate(t, p)
    \/ \E t \in 1..MaxTapes, s \in 0..MaxSeq, p1, p2 \in Principals :
        TapeAppend(t, s, p1, p2) \/ TapeSendInline(t, s, p1, p2)
    \/ \E t \in 1..MaxTapes :
        ParkOnHumanGate(t) \/ HaltSession(t) \/ TapeReadOrGrep(t)

Spec == Init /\ [][Next]_vars

\* --- Safety Invariants ---

TypeOK ==
    /\ sessionGate \in [1..MaxTapes -> GateStates]
    /\ \A t \in 1..MaxTapes :
        /\ tapes[t].len \in 0..MaxSeq
        /\ tapes[t].lease \in Principals \cup {None}

\* 1. Every (tape_id, seq) is written by exactly one principal; unfilled tail remains empty
SingleWriterPerSeq ==
    \A t \in 1..MaxTapes :
        /\ \A s \in 1..tapes[t].len : Cardinality(tapes[t].writers[s]) = 1
        /\ \A s \in (tapes[t].len + 1)..MaxSeq : tapes[t].writers[s] = {}

\* 2. Archived tapes hold no active write lease
ArchiveImmutability ==
    \A t \in 1..MaxTapes : tapes[t].archived => tapes[t].lease = None

\* 3. Parked (BlockedHuman, YieldedTool) or Halted tapes never retain an active write lease
NoLeaseWhileParkedOrHalted ==
    \A t \in 1..MaxTapes :
        sessionGate[t] \in {"BlockedHuman", "YieldedTool", "Halted"} => tapes[t].lease = None

\* 4. Non-vacuous gate check: no sequence cell is ever written while BlockedHuman or Halted,
\*    and YieldedTool resolution is exclusively written by the "tool" principal
NoWriteWhileBlockedOrHalted ==
    \A t \in 1..MaxTapes :
        \A s \in 1..tapes[t].len :
            /\ tapes[t].writeGate[s] # "BlockedHuman"
            /\ tapes[t].writeGate[s] # "Halted"
            /\ (tapes[t].writeGate[s] = "YieldedTool" => tapes[t].writers[s] = {"tool"})

====
