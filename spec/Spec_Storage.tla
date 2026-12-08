---- MODULE Spec_Storage ----
EXTENDS Naturals, Sequences, FiniteSets, TLC

CONSTANTS
    Paths,      \* Finite set of canonical POSIX paths, e.g. {"src/a.rs", "src/b.rs"}
    Contents,   \* Finite set of content digests, e.g. {"h1", "h2"}
    MaxSnaps    \* Bounded snapshot count for model checking, e.g. 3

None == "NONE"

VARIABLES
    blobs,          \* Write-once immutable CAS store: [c \in Contents |-> [present: BOOLEAN, payload: Contents \cup {None}]]
    snapTrees,      \* Function 0..(nextSnapId-1) -> [Paths -> Contents \cup {None}]
    oracleSnaps,    \* Ground-truth immutable snapshot oracle
    txLog,          \* Append-only inverse ledger
    hiddenTrash,    \* [0..MaxSnaps -> SUBSET (Paths \X Contents)] soft-deleted entries per snapshot
    nextSnapId      \* Next snapshot ID to allocate

vars == <<blobs, snapTrees, oracleSnaps, txLog, hiddenTrash, nextSnapId>>

EmptyTree == [p \in Paths |-> None]

Init ==
    /\ blobs = [c \in Contents |-> [present |-> FALSE, payload |-> None]]
    /\ snapTrees = (0 :> EmptyTree)
    /\ oracleSnaps = (0 :> EmptyTree)
    /\ txLog = <<>>
    /\ hiddenTrash = [s \in 0..MaxSnaps |-> {}]
    /\ nextSnapId = 1

\* checkout_copy(baseSnap): O(1) immutable branch copy
CheckoutCopy(baseSnap) ==
    /\ nextSnapId <= MaxSnaps
    /\ baseSnap \in DOMAIN snapTrees
    /\ LET child == nextSnapId
           tree  == snapTrees[baseSnap]
       IN /\ snapTrees' = snapTrees @@ (child :> tree)
          /\ oracleSnaps' = oracleSnaps @@ (child :> tree)
          /\ hiddenTrash' = [hiddenTrash EXCEPT ![child] = hiddenTrash[baseSnap]]
          /\ nextSnapId' = nextSnapId + 1
          /\ UNCHANGED <<blobs, txLog>>

\* [File + Workspace Filesystem] Pure file.splice produces write-once CAS blob newC; fs.bind rebinds path p -> newC
SpliceAndBind(baseSnap, p, newC) ==
    /\ nextSnapId <= MaxSnaps
    /\ baseSnap \in DOMAIN snapTrees
    /\ LET child == nextSnapId
           preC  == snapTrees[baseSnap][p]
           tree  == [snapTrees[baseSnap] EXCEPT ![p] = newC]
       IN /\ blobs' = IF blobs[newC].present
                      THEN blobs
                      ELSE [blobs EXCEPT ![newC] = [present |-> TRUE, payload |-> newC]]
          /\ snapTrees' = snapTrees @@ (child :> tree)
          /\ oracleSnaps' = oracleSnaps @@ (child :> tree)
          /\ txLog' = Append(txLog, [
                 parent |-> baseSnap, child |-> child, kind |-> "fs.bind",
                 path |-> p, dst |-> None, pre |-> preC, post |-> newC
             ])
          /\ hiddenTrash' = [hiddenTrash EXCEPT ![child] = hiddenTrash[baseSnap]]
          /\ nextSnapId' = nextSnapId + 1

\* rm(baseSnap, p): soft-removes path while preserving write-once blob in CAS
RmSoft(baseSnap, p) ==
    /\ nextSnapId <= MaxSnaps
    /\ baseSnap \in DOMAIN snapTrees
    /\ snapTrees[baseSnap][p] # None
    /\ LET child == nextSnapId
           preC  == snapTrees[baseSnap][p]
           tree  == [snapTrees[baseSnap] EXCEPT ![p] = None]
       IN /\ snapTrees' = snapTrees @@ (child :> tree)
          /\ oracleSnaps' = oracleSnaps @@ (child :> tree)
          /\ txLog' = Append(txLog, [
                 parent |-> baseSnap, child |-> child, kind |-> "rm",
                 path |-> p, dst |-> None, pre |-> preC, post |-> None
             ])
          /\ hiddenTrash' = [hiddenTrash EXCEPT ![child] = hiddenTrash[baseSnap] \cup {<<p, preC>>}]
          /\ nextSnapId' = nextSnapId + 1
          /\ UNCHANGED blobs

\* rm_restore(baseSnap, p, preC): restores soft-deleted file ONLY if path is currently absent
RmRestore(baseSnap, p, preC) ==
    /\ nextSnapId <= MaxSnaps
    /\ baseSnap \in DOMAIN snapTrees
    /\ <<p, preC>> \in hiddenTrash[baseSnap]
    /\ snapTrees[baseSnap][p] = None
    /\ LET child == nextSnapId
           tree  == [snapTrees[baseSnap] EXCEPT ![p] = preC]
       IN /\ snapTrees' = snapTrees @@ (child :> tree)
          /\ oracleSnaps' = oracleSnaps @@ (child :> tree)
          /\ txLog' = Append(txLog, [
                 parent |-> baseSnap, child |-> child, kind |-> "rm_restore",
                 path |-> p, dst |-> None, pre |-> None, post |-> preC
             ])
          /\ hiddenTrash' = [hiddenTrash EXCEPT ![child] = hiddenTrash[baseSnap] \ {<<p, preC>>}]
          /\ nextSnapId' = nextSnapId + 1
          /\ UNCHANGED blobs

\* mv(baseSnap, src, dst): non-overwriting rename (precondition: dst absent)
MvRename(baseSnap, src, dst) ==
    /\ nextSnapId <= MaxSnaps
    /\ baseSnap \in DOMAIN snapTrees
    /\ src # dst
    /\ snapTrees[baseSnap][src] # None
    /\ snapTrees[baseSnap][dst] = None
    /\ LET child == nextSnapId
           preC  == snapTrees[baseSnap][src]
           tree  == [snapTrees[baseSnap] EXCEPT ![src] = None, ![dst] = preC]
       IN /\ snapTrees' = snapTrees @@ (child :> tree)
          /\ oracleSnaps' = oracleSnaps @@ (child :> tree)
          /\ txLog' = Append(txLog, [
                 parent |-> baseSnap, child |-> child, kind |-> "mv",
                 path |-> src, dst |-> dst, pre |-> preC, post |-> preC
             ])
          /\ hiddenTrash' = [hiddenTrash EXCEPT ![child] = hiddenTrash[baseSnap]]
          /\ nextSnapId' = nextSnapId + 1
          /\ UNCHANGED blobs

Next ==
    \/ \E s \in 0..MaxSnaps : CheckoutCopy(s)
    \/ \E s \in 0..MaxSnaps, p \in Paths, c \in Contents : SpliceAndBind(s, p, c)
    \/ \E s \in 0..MaxSnaps, p \in Paths : RmSoft(s, p)
    \/ \E s \in 0..MaxSnaps, p \in Paths, c \in Contents : RmRestore(s, p, c)
    \/ \E s \in 0..MaxSnaps, src, dst \in Paths : MvRename(s, src, dst)

Spec == Init /\ [][Next]_vars

\* --- Safety Invariants ---

TypeOK ==
    /\ nextSnapId \in 1..(MaxSnaps + 1)
    /\ \A c \in Contents :
        /\ blobs[c].present \in BOOLEAN
        /\ blobs[c].payload \in Contents \cup {None}

\* 1. Write-once CAS blob content integrity (zero in-place mutation)
BlobImmutability ==
    \A c \in Contents :
        blobs[c].present => blobs[c].payload = c

\* 2. Snapshot tree matches ground-truth oracle and every referenced blob exists
RefinementMatchesOracle ==
    \A s \in DOMAIN snapTrees :
        /\ snapTrees[s] = oracleSnaps[s]
        /\ \A p \in Paths : snapTrees[s][p] # None => blobs[snapTrees[s][p]].present

\* 3. Every committed operation has an exact algebraic backward inverse restoring parent snapshot
BackwardInverseRestoresParent ==
    \A i \in 1..Len(txLog) :
        LET e == txLog[i]
        IN IF e.kind = "mv"
           THEN [snapTrees[e.child] EXCEPT ![e.path] = e.pre, ![e.dst] = None] = snapTrees[e.parent]
           ELSE [snapTrees[e.child] EXCEPT ![e.path] = e.pre] = snapTrees[e.parent]

\* 4. rm_restore never clobbers a path that already exists
RmRestoreNeverClobbersExisting ==
    \A i \in 1..Len(txLog) :
        txLog[i].kind = "rm_restore" => snapTrees[txLog[i].parent][txLog[i].path] = None

\* 5. Non-overwriting mv never clobbers an existing destination path
MvNeverClobbersExisting ==
    \A i \in 1..Len(txLog) :
        txLog[i].kind = "mv" => snapTrees[txLog[i].parent][txLog[i].dst] = None

====
