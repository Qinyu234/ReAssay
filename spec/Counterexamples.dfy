





include "World.dfy"

module ReassayCounterexamples {

  import opened ReassayWorld

  
  
  ghost function mvOverwrite(s: S, src: Path, dst: Path): S
    requires src in s
  {
    (s - {src})[dst := s[src]]
  }

  
  
  
  
  
  
  lemma MvNeedsDstAbsent()
    ensures exists s: S, src: Path, dst: Path ::
              src in s && dst in s && src != dst &&
              mvOverwrite(mvOverwrite(s, src, dst), dst, src) != s
  {
    var a: Path := "a";
    var b: Path := "b";
    var s: S := map[a := [1 as bv8], b := [2 as bv8]];
    assert a in s && b in s && a != b;
    var mid := mvOverwrite(s, a, b);
    assert mid == map[b := [1 as bv8]];
    var back := mvOverwrite(mid, b, a);
    assert back == map[a := [1 as bv8]];
    assert b in s && b !in back;
    assert back != s;
  }

  
  ghost function wrongInverseCp(src: Path, dst: Path): Op
  {
    Rm(dst)
  }

  
  
  
  
  
  
  lemma CpNeedsPriorImage()
    ensures exists s: S, src: Path, dst: Path ::
              src in s && dst in s && src != dst &&
              apply(apply(s, Cp(src, dst)), wrongInverseCp(src, dst)) != s
  {
    var a: Path := "a";
    var b: Path := "b";
    var s: S := map[a := [1 as bv8], b := [2 as bv8]];
    assert a in s && b in s && a != b;
    var after := apply(s, Cp(a, b));
    assert after == map[a := [1 as bv8], b := [1 as bv8]];
    var back := apply(after, wrongInverseCp(a, b));
    assert b !in back && b in s;
    assert back != s;
  }

  
  ghost function wrongFootprintMv(src: Path, dst: Path): set<Path>
  {
    {src}
  }

  
  
  
  lemma FrameNeedsBothPaths()
    ensures exists s: S, src: Path, dst: Path, q: Path ::
              src in s && dst !in s && q !in wrongFootprintMv(src, dst) &&
              ((q in apply(s, Mv(src, dst))) != (q in s))
  {
    var a: Path := "a";
    var b: Path := "b";
    var s: S := map[a := [1 as bv8]];
    assert a in s && b !in s;
    var after := apply(s, Mv(a, b));
    assert b in after && b !in s;
    assert b !in wrongFootprintMv(a, b);
  }

}
