







include "World.dfy"

module ReassayInverse {

  import opened ReassayWorld

  
  
  
  
  
  
  
  
  
  
  
  
  
  lemma T1_InverseIgnoresOutsideFootprint(s: S, p: Path, v: Bytes, op: Op)
    requires p !in footprint(op)
    ensures inverse(s, op) == inverse(s[p := v], op)
  {
  }

  
  
  
  
  lemma T2_InversePre(s: S, op: Op)
    requires pre(s, op)
    ensures pre(apply(s, op), inverse(s, op))
  {
  }

  
  
  

  
  
  
  
  lemma T2_Redirect(s: S, p: Path, c: Bytes)
    ensures apply(apply(s, Redirect(p, c)), inverse(s, Redirect(p, c))) == s
  {
  }

  
  
  lemma T2_RedirectAppend(s: S, p: Path, c: Bytes)
    requires p in s
    ensures apply(apply(s, RedirectAppend(p, c)), inverse(s, RedirectAppend(p, c))) == s
  {
  }

  
  lemma T2_Cp(s: S, src: Path, dst: Path)
    requires src in s
    ensures apply(apply(s, Cp(src, dst)), inverse(s, Cp(src, dst))) == s
  {
  }

  
  
  
  
  lemma T2_Mv(s: S, src: Path, dst: Path)
    requires src in s && dst !in s
    ensures apply(apply(s, Mv(src, dst)), inverse(s, Mv(src, dst))) == s
  {
  }

  
  
  
  
  
  
  lemma T2_Rm(s: S, p: Path)
    requires p in s
    ensures apply(apply(s, Rm(p)), inverse(s, Rm(p))) == s
  {
  }

  
  
  lemma T2_Unlink(s: S, p: Path)
    requires p in s
    ensures apply(apply(s, Unlink(p)), inverse(s, Unlink(p))) == s
  {
  }

  
  
  
  
  
  
  
  lemma T2_Splice(s: S, p: Path, off: nat, drop: nat, ins: Bytes)
    requires p in s && off + drop <= |s[p]| && |ins| > 0
    ensures apply(apply(s, Splice(p, off, drop, ins)), inverse(s, Splice(p, off, drop, ins))) == s
  {
    SpliceRoundTrip(s[p], off, drop, ins);
    assert s[p := s[p]] == s;
  }

  
  lemma T2_SpliceRestore(s: S, p: Path, pre: Bytes, post: Bytes, off: nat)
    requires p in s && |post| > 0 && off + |post| <= |s[p]| && s[p][off..off + |post|] == post
    ensures apply(apply(s, SpliceRestore(p, pre, post, off)), inverse(s, SpliceRestore(p, pre, post, off))) == s
  {
    RestoreThenSplice(s[p], pre, post, off);
    assert s[p := s[p]] == s;
  }

  
  
  
  lemma T2_Mkdir(s: S, p: Path)
    requires p !in s
    ensures apply(apply(s, Mkdir(p)), inverse(s, Mkdir(p))) == s
  {
  }

  
  
  lemma T2_Rmdir(s: S, p: Path)
    requires p !in s
    ensures apply(apply(s, Rmdir(p)), inverse(s, Rmdir(p))) == s
  {
  }

  
  
  
  lemma T2_AllOps(s: S, op: Op)
    requires pre(s, op)
    ensures apply(apply(s, op), inverse(s, op)) == s
  {
    match op {
      case Redirect(p, c)       => T2_Redirect(s, p, c);
      case RedirectAppend(p, c) => T2_RedirectAppend(s, p, c);
      case Cp(src, dst)         => T2_Cp(s, src, dst);
      case Mv(src, dst)         => T2_Mv(s, src, dst);
      case Mkdir(p)             => T2_Mkdir(s, p);
      case Rmdir(p)             => T2_Rmdir(s, p);
      case Rm(p)                => T2_Rm(s, p);
      case Unlink(p)            => T2_Unlink(s, p);
      case Splice(p, off, drop, ins) => T2_Splice(s, p, off, drop, ins);
      case SpliceRestore(p, pre, post, off) => T2_SpliceRestore(s, p, pre, post, off);
    }
  }

}
