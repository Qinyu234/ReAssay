// 反例：证明「为什么前置条件 / 分支 / 足迹非这么写不可」。
//
// 这批 lemma 的作用不是给主定理加分，而是把规格里那些看起来像洁癖的
// 条件变成**可检验的必然性**：删掉它们，对偶的定理立刻变假。
// 这是与 core/FILESYSTEM.md 4.2 的 ①② 两段对照着写的。

include "World.dfy"

module ReassayCounterexamples {

  import opened ReassayWorld

  // 松开前置条件的 mv：允许覆盖已存在的 dst。
  // 这不是「另一种实现」，而是「如果把 d 必须不存在的检查删掉，语义会变成什么」。
  ghost function mvOverwrite(s: S, src: Path, dst: Path): S
    requires src in s
  {
    (s - {src})[dst := s[src]]
  }

  // FILESYSTEM.md 4.2 ①：`mv` 的「d 必须不存在」是语义的一部分，不是优化。
  //
  // 说人话：如果 mv 允许覆盖，先 mv a b 再 mv b a，b 原来的内容就永久丢了，
  // 逆元再也没有地方能把它拿回来。要让 mv 覆盖也可逆，只能先把 b 的旧字节
  // 存进 Op（S 型）或存进 H（H 型）—— 前者就是另一条指令，后者就是 T5 的
  // H 型分类。现在的拒绝是对的。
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

  // 写错一位的 cp 逆元：永远删 dst，不检查 dst 原来在不在。
  ghost function wrongInverseCp(src: Path, dst: Path): Op
  {
    Rm(dst)
  }

  // 为什么 `priorOrDelete` 必须分支：目标已存在时，逆元必须写回旧内容，
  // 只删掉 dst 是不够的 —— dst 原来那份字节就没了。
  //
  // 说人话：`cp a b` 之前 b 里有什么，只有执行前的 s 知道；「删除 b」不是
  // 逆元，「把 b 写回原样」才是。这一条也是 T2 里 Cp 必须做 dst ∈ s 分支
  // 的唯一理由。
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

  // 少写一个足迹的 mv：把 δ 写成只有 {s}，忘了 mv 会在 d 处**创建**一条路径。
  ghost function wrongFootprintMv(src: Path, dst: Path): set<Path>
  {
    {src}
  }

  // 为什么 δ(mv) 必须是 {s, d}：只要 T3 里带「存在性」这一半，漏掉 d 就假。
  // 这条反例正是「T3 不能只写内容相等」的证明 —— 只写内容的话，凭空多出
  // 一条路径也能通过，而那条路径会让撤销在错误的地方落地。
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
