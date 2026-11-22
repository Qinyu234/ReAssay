








include "World.dfy"

module ReassayFrame {

  import opened ReassayWorld

  
  lemma T3_Redirect(s: S, p: Path, c: Bytes, q: Path)
    requires q != p
    ensures q in apply(s, Redirect(p, c)) <==> q in s
    ensures q in s ==> apply(s, Redirect(p, c))[q] == s[q]
  {
  }

  
  lemma T3_RedirectAppend(s: S, p: Path, c: Bytes, q: Path)
    requires p in s
    requires q != p
    ensures q in apply(s, RedirectAppend(p, c)) <==> q in s
    ensures q in s ==> apply(s, RedirectAppend(p, c))[q] == s[q]
  {
  }

  
  
  
  lemma T3_Cp(s: S, src: Path, dst: Path, q: Path)
    requires src in s
    requires q != dst
    ensures q in apply(s, Cp(src, dst)) <==> q in s
    ensures q in s ==> apply(s, Cp(src, dst))[q] == s[q]
  {
  }

  
  
  lemma T3_Mv(s: S, src: Path, dst: Path, q: Path)
    requires src in s && dst !in s
    requires q != src && q != dst
    ensures q in apply(s, Mv(src, dst)) <==> q in s
    ensures q in s ==> apply(s, Mv(src, dst))[q] == s[q]
  {
  }

  
  lemma T3_Mkdir(s: S, p: Path, q: Path)
    requires p !in s
    requires q != p
    ensures q in apply(s, Mkdir(p)) <==> q in s
    ensures q in s ==> apply(s, Mkdir(p))[q] == s[q]
  {
  }

  
  lemma T3_Rmdir(s: S, p: Path, q: Path)
    requires p !in s
    requires q != p
    ensures q in apply(s, Rmdir(p)) <==> q in s
    ensures q in s ==> apply(s, Rmdir(p))[q] == s[q]
  {
  }

  
  lemma T3_Rm(s: S, p: Path, q: Path)
    requires p in s
    requires q != p
    ensures q in apply(s, Rm(p)) <==> q in s
    ensures q in s ==> apply(s, Rm(p))[q] == s[q]
  {
  }

  
  lemma T3_Unlink(s: S, p: Path, q: Path)
    requires p in s
    requires q != p
    ensures q in apply(s, Unlink(p)) <==> q in s
    ensures q in s ==> apply(s, Unlink(p))[q] == s[q]
  {
  }

  
  lemma T3_Splice(s: S, p: Path, off: nat, drop: nat, ins: Bytes, q: Path)
    requires p in s && off + drop <= |s[p]| && |ins| > 0
    requires q != p
    ensures q in apply(s, Splice(p, off, drop, ins)) <==> q in s
    ensures q in s ==> apply(s, Splice(p, off, drop, ins))[q] == s[q]
  {
  }

  
  lemma T3_SpliceRestore(s: S, p: Path, pre: Bytes, post: Bytes, off: nat, q: Path)
    requires p in s && |post| > 0 && off + |post| <= |s[p]| && s[p][off..off + |post|] == post
    requires q != p
    ensures q in apply(s, SpliceRestore(p, pre, post, off)) <==> q in s
    ensures q in s ==> apply(s, SpliceRestore(p, pre, post, off))[q] == s[q]
  {
  }

  
  lemma T3_AllOps(s: S, op: Op, q: Path)
    requires pre(s, op)
    requires q !in footprint(op)
    ensures q in apply(s, op) <==> q in s
    ensures q in s ==> apply(s, op)[q] == s[q]
  {
    match op {
      case Redirect(p, c)       => T3_Redirect(s, p, c, q);
      case RedirectAppend(p, c) => T3_RedirectAppend(s, p, c, q);
      case Cp(src, dst)         => T3_Cp(s, src, dst, q);
      case Mv(src, dst)         => T3_Mv(s, src, dst, q);
      case Mkdir(p)             => T3_Mkdir(s, p, q);
      case Rmdir(p)             => T3_Rmdir(s, p, q);
      case Rm(p)                => T3_Rm(s, p, q);
      case Unlink(p)            => T3_Unlink(s, p, q);
      case Splice(p, off, drop, ins) => T3_Splice(s, p, off, drop, ins, q);
      case SpliceRestore(p, pre, post, off) => T3_SpliceRestore(s, p, pre, post, off, q);
    }
  }

  
  
  lemma T3_AllOps_Forall(s: S, op: Op)
    requires pre(s, op)
    ensures forall q {:trigger q in footprint(op)} ::
              q !in footprint(op) ==>
              ((q in apply(s, op)) == (q in s)) &&
              (q in s ==> apply(s, op)[q] == s[q])
  {
    forall q | q !in footprint(op)
      ensures (q in apply(s, op)) == (q in s)
      ensures q in s ==> apply(s, op)[q] == s[q]
    {
      T3_AllOps(s, op, q);
    }
  }

}
