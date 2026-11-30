---- MODULE Spec_Storage ----
EXTENDS Naturals, Sequences, FiniteSets, TLC

CONSTANTS
    Paths,      \* Finite set of canonical POSIX paths, e.g. {"src/a.rs", "src/b.rs"}
    Contents,   \* Finite set of content digests, e.g. {"h1", "h2"}
    MaxSnaps    \* Bounded snapshot count for model checking, e.g. 4

None == "NONE"
Tiers == {"hot", "warm", "cold"}

VARIABLES
    blobs,          \* [c \in Contents |-> [present: BOOLEAN, tier: Tiers, shareCount: Nat, compressLock: BOOLEAN]]
    snapTrees,      \* Function 0..(nextSnapId-1) -> [Paths -> Contents \cup {None}]
    oracleSnaps,    \* Immutable ground-truth snapshot dictionary recorded at snapshot creation
    txLog,          \* Sequence of [parent: Nat, child: Nat, kind: STRING, path: Paths, pre: Contents \cup {None}, post: Contents \cup {None}]
    hiddenTrash,    \* [0..MaxSnaps -> SUBSET (Paths \X Contents)] soft-deleted entries per snapshot
    nextSnapId      \* Next snapshot ID to allocate

vars == <<blobs, snapTrees, oracleSnaps, txLog, hiddenTrash, nextSnapId>>

EmptyTree == [p \in Paths |-> None]

Init ==
    /\ blobs = [c \in Contents |-> [present |-> FALSE, tier |-> "hot", shareCount |-> 0, compressLock |-> FALSE]]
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

\* sed(baseSnap, p, newC): universal byte/line splice (covers sed -i, echo >, cp, touch)
SedWrite(baseSnap, p, newC) ==
    /\ nextSnapId <= MaxSnaps
    /\ baseSnap \in DOMAIN snapTrees
    /\ ~blobs[newC].compressLock
    /\ LET child == nextSnapId
           preC  == snapTrees[baseSnap][p]
           tree  == [snapTrees[baseSnap] EXCEPT ![p] = newC]
       IN /\ blobs' = [blobs EXCEPT ![newC].present = TRUE, ![newC].tier = "hot"]
          /\ snapTrees' = snapTrees @@ (child :> tree)
          /\ oracleSnaps' = oracleSnaps @@ (child :> tree)
          /\ txLog' = Append(txLog, [parent |-> baseSnap, child |-> child, kind |-> "sed", path |-> p, pre |-> preC, post |-> newC])
          /\ hiddenTrash' = [hiddenTrash EXCEPT ![child] = hiddenTrash[baseSnap]]
          /\ nextSnapId' = nextSnapId + 1

\* rm(baseSnap, p): soft-removes file into CAS hidden trash without destroying blob
RmSoft(baseSnap, p) ==
    /\ nextSnapId <= MaxSnaps
    /\ baseSnap \in DOMAIN snapTrees
    /\ snapTrees[baseSnap][p] # None
    /\ LET child == nextSnapId
           preC  == snapTrees[baseSnap][p]
           tree  == [snapTrees[baseSnap] EXCEPT ![p] = None]
       IN /\ snapTrees' = snapTrees @@ (child :> tree)
          /\ oracleSnaps' = oracleSnaps @@ (child :> tree)
          /\ txLog' = Append(txLog, [parent |-> baseSnap, child |-> child, kind |-> "rm", path |-> p, pre |-> preC, post |-> None])
          /\ hiddenTrash' = [hiddenTrash EXCEPT ![child] = hiddenTrash[baseSnap] \cup {<<p, preC>>}]
          /\ nextSnapId' = nextSnapId + 1
          /\ UNCHANGED blobs

\* rm_restore(baseSnap, p, preC): restores soft-deleted file ONLY if path is currently absent
RmRestore(baseSnap, p, preC) ==
    /\ nextSnapId <= MaxSnaps
    /\ baseSnap \in DOMAIN snapTrees
    /\ <<p, preC>> \in hiddenTrash[baseSnap]
    /\ snapTrees[baseSnap][p] = None  \* Mandatory precondition preventing clobber of recreated path
    /\ LET child == nextSnapId
           tree  == [snapTrees[baseSnap] EXCEPT ![p] = preC]
       IN /\ snapTrees' = snapTrees @@ (child :> tree)
          /\ oracleSnaps' = oracleSnaps @@ (child :> tree)
          /\ txLog' = Append(txLog, [parent |-> baseSnap, child |-> child, kind |-> "rm_restore", path |-> p, pre |-> None, post |-> preC])
          /\ hiddenTrash' = [hiddenTrash EXCEPT ![child] = hiddenTrash[baseSnap] \ {<<p, preC>>}]
          /\ nextSnapId' = nextSnapId + 1
          /\ UNCHANGED blobs

\* Foreground cat reader: SELECT ... FOR SHARE + re-heat to hot tier
ReaderAcquireShare(c) ==
    /\ blobs[c].present
    /\ ~blobs[c].compressLock
    /\ blobs[c].shareCount < 2
    /\ blobs' = [blobs EXCEPT ![c].shareCount = @ + 1, ![c].tier = "hot"]
    /\ UNCHANGED <<snapTrees, oracleSnaps, txLog, hiddenTrash, nextSnapId>>

ReaderReleaseShare(c) ==
    /\ blobs[c].shareCount > 0
    /\ blobs' = [blobs EXCEPT ![c].shareCount = @ - 1]
    /\ UNCHANGED <<snapTrees, oracleSnaps, txLog, hiddenTrash, nextSnapId>>

\* Background zstd tier worker: SELECT ... FOR UPDATE SKIP LOCKED (skips any blob with shareCount > 0)
TierWorkerAcquireSkipLocked(c) ==
    /\ blobs[c].present
    /\ blobs[c].shareCount = 0
    /\ ~blobs[c].compressLock
    /\ blobs' = [blobs EXCEPT ![c].compressLock = TRUE]
    /\ UNCHANGED <<snapTrees, oracleSnaps, txLog, hiddenTrash, nextSnapId>>

TierWorkerFinishCompress(c, newTier) ==
    /\ blobs[c].compressLock
    /\ blobs' = [blobs EXCEPT ![c].compressLock = FALSE, ![c].tier = newTier]
    /\ UNCHANGED <<snapTrees, oracleSnaps, txLog, hiddenTrash, nextSnapId>>

Next ==
    \/ \E s \in 0..MaxSnaps : CheckoutCopy(s)
    \/ \E s \in 0..MaxSnaps, p \in Paths, c \in Contents : SedWrite(s, p, c)
    \/ \E s \in 0..MaxSnaps, p \in Paths : RmSoft(s, p)
    \/ \E s \in 0..MaxSnaps, p \in Paths, c \in Contents : RmRestore(s, p, c)
    \/ \E c \in Contents : ReaderAcquireShare(c) \/ ReaderReleaseShare(c) \/ TierWorkerAcquireSkipLocked(c)
    \/ \E c \in Contents, t \in Tiers : TierWorkerFinishCompress(c, t)

Spec == Init /\ [][Next]_vars

\* --- Invariants ---

TypeOK ==
    /\ nextSnapId \in 1..(MaxSnaps + 1)
    /\ \A c \in Contents :
        /\ blobs[c].present \in BOOLEAN
        /\ blobs[c].tier \in Tiers
        /\ blobs[c].shareCount \in 0..2
        /\ blobs[c].compressLock \in BOOLEAN

RefinementMatchesOracle ==
    \A s \in DOMAIN snapTrees :
        /\ snapTrees[s] = oracleSnaps[s]
        /\ \A p \in Paths : snapTrees[s][p] # None => blobs[snapTrees[s][p]].present

BackwardInverseRestoresParent ==
    \A i \in 1..Len(txLog) :
        LET e == txLog[i]
            reverted == [snapTrees[e.child] EXCEPT ![e.path] = e.pre]
        IN reverted = snapTrees[e.parent]

RmRestoreNeverClobbersExisting ==
    \A i \in 1..Len(txLog) :
        txLog[i].kind = "rm_restore" => snapTrees[txLog[i].parent][txLog[i].path] = None

LockExclusivityInvariant ==
    \A c \in Contents : ~(blobs[c].compressLock /\ blobs[c].shareCount > 0)

====
