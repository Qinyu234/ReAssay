

















module ReassayCompensation {

  type Line = string
  type Lines = seq<Line>
  type Path = string

  
  
  

  
  function SedSubst(ls: Lines, i: nat, next: Line): Lines
    requires i < |ls|
  {
    ls[i := next]
  }

  
  
  function SedUndo(ls: Lines, i: nat, prior: Line): Lines
    requires i < |ls|
  {
    ls[i := prior]
  }

  
  
  lemma T2_SedSubst(ls: Lines, i: nat, prior: Line, next: Line)
    requires i < |ls| && ls[i] == prior
    ensures SedUndo(SedSubst(ls, i, next), i, prior) == ls
  {
    assert SedSubst(ls, i, next) == ls[i := next];
    assert SedUndo(ls[i := next], i, prior) == ls[i := prior];
    
    assert ls[i := prior] == ls;
  }

  
  function SedInsert(ls: Lines, i: nat, line: Line): Lines
    requires i <= |ls|
  {
    ls[0..i] + [line] + ls[i..]
  }

  
  
  function SedInsertUndo(ls: Lines, i: nat): Lines
    requires i < |ls|
  {
    ls[0..i] + ls[i + 1..]
  }

  lemma T2_SedInsert(ls: Lines, i: nat, line: Line)
    requires i <= |ls|
    ensures SedInsertUndo(SedInsert(ls, i, line), i) == ls
  {
  }

  
  function SedDelete(ls: Lines, i: nat): Lines
    requires i < |ls|
  {
    ls[0..i] + ls[i + 1..]
  }

  
  function SedDeleteUndo(ls: Lines, i: nat, prior: Line): Lines
    requires i <= |ls|
  {
    ls[0..i] + [prior] + ls[i..]
  }

  lemma T2_SedDelete(ls: Lines, i: nat, prior: Line)
    requires i < |ls| && ls[i] == prior
    ensures SedDeleteUndo(SedDelete(ls, i), i, prior) == ls
  {
  }

  
  
  function SedRestore(ls: Lines, i: nat, pre: Line): Lines
    requires i < |ls|
  {
    ls[i := pre]
  }

  
  
  
  lemma T2_SedRestore(ls: Lines, i: nat, pre: Line, post: Line)
    requires i < |ls| && ls[i] == post
    ensures SedSubst(SedRestore(ls, i, pre), i, post) == ls
  {
    assert SedRestore(ls, i, pre) == ls[i := pre];
    assert SedSubst(ls[i := pre], i, post) == ls[i := post];
    assert ls[i := post] == ls;
  }

  
  
  
  
  
  
  

  datatype Edit = Edit(at: nat, prior: Line, next: Line)

  
  function SedEdit(ls: Lines, e: Edit): Lines
  {
    if e.at < |ls| then ls[e.at := e.next] else ls
  }

  function SedCompensate(ls: Lines, e: Edit): Lines
  {
    if e.at < |ls| then ls[e.at := e.prior] else ls
  }

  
  function SedBatch(ls: Lines, es: seq<Edit>): Lines
    decreases |es|
  {
    if |es| == 0 then ls else SedBatch(SedEdit(ls, es[0]), es[1..])
  }

  
  function SedUnbatch(ls: Lines, es: seq<Edit>): Lines
    decreases |es|
  {
    if |es| == 0 then ls else SedCompensate(SedUnbatch(ls, es[1..]), es[0])
  }

  
  lemma SedEditInverse(ls: Lines, e: Edit)
    requires e.at < |ls| && ls[e.at] == e.prior
    ensures SedCompensate(SedEdit(ls, e), e) == ls
  {
    assert SedEdit(ls, e) == ls[e.at := e.next];
    assert SedCompensate(ls[e.at := e.next], e) == ls[e.at := e.prior];
    assert ls[e.at := e.prior] == ls;
  }

  
  lemma SedEditLength(ls: Lines, e: Edit)
    ensures |SedEdit(ls, e)| == |ls|
  {
  }

  
  
  lemma SedEditUntouched(ls: Lines, i: nat, v: Line, j: nat)
    requires i < |ls| && j < |ls| && i != j
    ensures ls[i := v][j] == ls[j]
  {
  }

  
  
  
  
  
  
  lemma T2_SedBatch(ls: Lines, es: seq<Edit>)
    requires forall j :: 0 <= j < |es| ==> es[j].at < |ls|
    requires forall j :: 0 <= j < |es| ==> ls[es[j].at] == es[j].prior
    requires forall j, k :: 0 <= j < k < |es| ==> es[j].at < es[k].at
    ensures SedUnbatch(SedBatch(ls, es), es) == ls
    decreases |es|
  {
    if |es| != 0 {
      var e := es[0];
      var rest := es[1..];
      assert SedBatch(ls, es) == SedBatch(SedEdit(ls, e), rest);
      assert SedUnbatch(SedBatch(ls, es), es) ==
             SedCompensate(SedUnbatch(SedBatch(ls, es), rest), e);
      SedEditLength(ls, e);
      assert forall j :: 0 <= j < |rest| ==> rest[j].at < |SedEdit(ls, e)|;
      forall j | 0 <= j < |rest|
        ensures SedEdit(ls, e)[rest[j].at] == rest[j].prior
      {
        SedEditUntouched(ls, e.at, e.next, rest[j].at);
      }
      assert forall j, k :: 0 <= j < k < |rest| ==> rest[j].at < rest[k].at;
      T2_SedBatch(SedEdit(ls, e), rest);
      SedEditInverse(ls, e);
    }
  }

  
  
  
  
  
  
  

  type Doc = map<Path, Lines>

  function Rm(s: Doc, p: Path): Doc
  {
    s - {p}
  }

  function RmUndo(s: Doc, p: Path, prior: Lines): Doc
  {
    s[p := prior]
  }

  lemma T2_RmUndo(s: Doc, p: Path)
    requires p in s
    ensures RmUndo(Rm(s, p), p, s[p]) == s
  {
    assert Rm(s, p) == s - {p};
    assert RmUndo(s - {p}, p, s[p]) == (s - {p})[p := s[p]];
    assert (s - {p})[p := s[p]] == s;
  }

}
