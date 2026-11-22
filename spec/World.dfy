
























module ReassayWorld {

  type Bytes = seq<bv8>
  type Path = string

  
  type S = map<Path, Bytes>

  
  
  
  
  
  
  datatype Op =
    | Redirect(path: Path, content: Bytes)
    | RedirectAppend(path: Path, content: Bytes)
    | Cp(src: Path, dst: Path)
    | Mv(src: Path, dst: Path)
    | Mkdir(path: Path)
    | Rmdir(path: Path)
    | Rm(path: Path)
    | Unlink(path: Path)
    | Splice(path: Path, off: nat, drop: nat, ins: Bytes)
    | SpliceRestore(path: Path, pre: Bytes, post: Bytes, off: nat)

  
  
  
  
  
  
  
  
  
  
  
  ghost predicate pre(s: S, op: Op)
  {
    match op
    case Redirect(_, _)       => true
    case RedirectAppend(p, _) => p in s
    case Cp(src, _)           => src in s
    case Mv(src, dst)         => src in s && dst !in s
    case Mkdir(p)             => p !in s
    case Rmdir(p)             => p !in s
    case Rm(p)                => p in s
    case Unlink(p)            => p in s
    case Splice(p, off, drop, ins) =>
      p in s && off + drop <= |s[p]| && |ins| > 0
    case SpliceRestore(p, pre, post, off) =>
      p in s && |post| > 0 && off + |post| <= |s[p]| && s[p][off..off + |post|] == post
  }

  
  ghost function apply(s: S, op: Op): S
  {
    match op
    case Redirect(p, c)       => s[p := c]
    case RedirectAppend(p, c) => if p in s then s[p := s[p] + c] else s
    case Cp(src, dst)         => if src in s then s[dst := s[src]] else s
    case Mv(src, dst)         => if src in s && dst !in s then (s - {src})[dst := s[src]] else s
    case Mkdir(_)             => s
    case Rmdir(_)             => s
    case Rm(p)                => s - {p}
    case Unlink(p)            => s - {p}
    case Splice(p, off, drop, ins) =>
      if p in s && off + drop <= |s[p]| then
        s[p := spliceBytes(s[p], off, drop, ins)]
      else s
    case SpliceRestore(p, pre, post, off) =>
      if p in s then
        s[p := restoreBytes(s[p], pre, post, off)]
      else s
  }

  
  ghost function spliceBytes(b: Bytes, off: nat, drop: nat, ins: Bytes): Bytes
    requires off + drop <= |b|
  {
    b[0..off] + ins + b[off + drop..]
  }

  
  
  ghost function restoreBytes(b: Bytes, pre: Bytes, post: Bytes, off: nat): Bytes
  {
    if |post| > 0 && off + |post| <= |b| && b[off..off + |post|] == post then
      b[0..off] + pre + b[off + |post|..]
    else b
  }

  
  
  
  
  
  
  
  ghost function inverse(s: S, op: Op): Op
  {
    match op
    case Redirect(p, _)       => if p in s then Redirect(p, s[p]) else Rm(p)
    case RedirectAppend(p, c) => Redirect(p, if p in s then s[p] else [])
    case Cp(_, dst)           => if dst in s then Redirect(dst, s[dst]) else Rm(dst)
    case Mv(src, dst)         => Mv(dst, src)
    case Mkdir(p)             => Rmdir(p)
    case Rmdir(p)             => Mkdir(p)
    case Rm(p)                => Redirect(p, if p in s then s[p] else [])
    case Unlink(p)            => Redirect(p, if p in s then s[p] else [])
    case Splice(p, off, drop, ins) =>
      if p in s && off + drop <= |s[p]| then
        SpliceRestore(p, s[p][off..off + drop], ins, off)
      else Unlink(p)
    case SpliceRestore(p, pre, post, off) =>
      Splice(p, off, |pre|, post)
  }

  
  
  ghost function footprint(op: Op): set<Path>
  {
    match op
    case Redirect(p, _)          => {p}
    case RedirectAppend(p, _)    => {p}
    case Cp(_, dst)              => {dst}
    case Mv(src, dst)            => {src, dst}
    case Mkdir(p)                => {p}
    case Rmdir(p)                => {p}
    case Rm(p)                   => {p}
    case Unlink(p)               => {p}
    case Splice(p, _, _, _)      => {p}
    case SpliceRestore(p, _, _, _) => {p}
  }

  
  
  lemma FootprintBounded(op: Op)
    ensures |footprint(op)| <= 2
  {
  }

  
  
  

  
  lemma SplitAt(b: Bytes, i: nat)
    requires i <= |b|
    ensures b[0..i] + b[i..] == b
  {
  }

  
  lemma WindowOfConcat(a: Bytes, b: Bytes, c: Bytes)
    ensures (a + b + c)[|a|..|a| + |b|] == b
  {
  }

  
  lemma SpliceRoundTrip(b: Bytes, off: nat, drop: nat, ins: Bytes)
    requires off + drop <= |b| && |ins| > 0
    ensures
      var x := spliceBytes(b, off, drop, ins);
      restoreBytes(x, b[off..off + drop], ins, off) == b
  {
    WindowOfConcat(b[0..off], ins, b[off + drop..]);
    SplitAt(b, off);
    SplitAt(b, off + drop);
  }

  
  lemma PrefixOfConcat(a: Bytes, b: Bytes, c: Bytes)
    ensures (a + b + c)[0..|a|] == a
  {
  }

  lemma SuffixOfConcat(a: Bytes, b: Bytes, c: Bytes)
    ensures (a + b + c)[|a| + |b|..] == c
  {
  }

  
  
  lemma RestoreThenSplice(b: Bytes, pre: Bytes, post: Bytes, off: nat)
    requires |post| > 0 && off + |post| <= |b| && b[off..off + |post|] == post
    ensures spliceBytes(restoreBytes(b, pre, post, off), off, |pre|, post) == b
  {
    var x := restoreBytes(b, pre, post, off);
    assert x == b[0..off] + pre + b[off + |post|..];
    PrefixOfConcat(b[0..off], pre, b[off + |post|..]);
    SuffixOfConcat(b[0..off], pre, b[off + |post|..]);
    SplitAt(b, off);
    SplitAt(b[off..], |post|);
    assert (b[off..])[0..|post|] == b[off..off + |post|];
    calc == {
      spliceBytes(x, off, |pre|, post);
      x[0..off] + post + x[off + |pre|..];
      b[0..off] + post + b[off + |post|..];
      b[0..off] + (b[off..off + |post|] + b[off + |post|..]);
      b[0..off] + b[off..];
      b;
    }
  }

}
