// T3（帧）。
//
// T3：forall p :: p !in footprint(op) ==> apply(s, op)[p] == s[p]
// 直译：不在足迹里的路径，内容一个字都不许动（存在性也不许变）。
//
// 这条看起来最无聊，但 FILESYSTEM.md 3. 说得对：T3 是 T4 的全部关键。
// 撤销后缀时如果动了前缀的地方，链就没法按逆序倒回去。所以这里把它写成
// 「存在性 + 内容」两半，比只写内容强：只写内容的话，多创建一个文件也能过。

include "World.dfy"

module ReassayFrame {

  import opened ReassayWorld

  // echo X > p 的帧：只动 p。
  lemma T3_Redirect(s: S, p: Path, c: Bytes, q: Path)
    requires q != p
    ensures q in apply(s, Redirect(p, c)) <==> q in s
    ensures q in s ==> apply(s, Redirect(p, c))[q] == s[q]
  {
  }

  // echo X >> p 的帧：只动 p。（前置 p 存在，否则这条指令本来就该拒绝。）
  lemma T3_RedirectAppend(s: S, p: Path, c: Bytes, q: Path)
    requires p in s
    requires q != p
    ensures q in apply(s, RedirectAppend(p, c)) <==> q in s
    ensures q in s ==> apply(s, RedirectAppend(p, c))[q] == s[q]
  {
  }

  // cp s d 的帧：δ = {d}。源文件是读，不算足迹 —— 这一条如果写成 {s,d}，
  // T3 会变弱（少一条不变量），但不会更假；写成 {d} 更强，也才对得上
  // FILESYSTEM.md 4.2 的表。
  lemma T3_Cp(s: S, src: Path, dst: Path, q: Path)
    requires src in s
    requires q != dst
    ensures q in apply(s, Cp(src, dst)) <==> q in s
    ensures q in s ==> apply(s, Cp(src, dst))[q] == s[q]
  {
  }

  // mv s d 的帧：δ = {s,d}。少写一个都不行：mv 同时删掉 s、创建 d，
  // 两个路径的存在性都变了。这也是为什么 T3 必须写「存在性」。
  lemma T3_Mv(s: S, src: Path, dst: Path, q: Path)
    requires src in s && dst !in s
    requires q != src && q != dst
    ensures q in apply(s, Mv(src, dst)) <==> q in s
    ensures q in s ==> apply(s, Mv(src, dst))[q] == s[q]
  {
  }

  // mkdir 的帧：S 上一个字都不动，δ = {p} 只是记账（目录不在 S 里）。
  lemma T3_Mkdir(s: S, p: Path, q: Path)
    requires p !in s
    requires q != p
    ensures q in apply(s, Mkdir(p)) <==> q in s
    ensures q in s ==> apply(s, Mkdir(p))[q] == s[q]
  {
  }

  // rmdir 的帧：同上。
  lemma T3_Rmdir(s: S, p: Path, q: Path)
    requires p !in s
    requires q != p
    ensures q in apply(s, Rmdir(p)) <==> q in s
    ensures q in s ==> apply(s, Rmdir(p))[q] == s[q]
  {
  }

  // rm 的帧：只动 p。
  lemma T3_Rm(s: S, p: Path, q: Path)
    requires p in s
    requires q != p
    ensures q in apply(s, Rm(p)) <==> q in s
    ensures q in s ==> apply(s, Rm(p))[q] == s[q]
  {
  }

  // unlink 的帧：只动 p（和 rm 在 S 上一样，区别在 H）。
  lemma T3_Unlink(s: S, p: Path, q: Path)
    requires p in s
    requires q != p
    ensures q in apply(s, Unlink(p)) <==> q in s
    ensures q in s ==> apply(s, Unlink(p))[q] == s[q]
  {
  }

  // splice 的帧：只动 p。off/drop/ins 再大，也只换 p 的内容。
  lemma T3_Splice(s: S, p: Path, off: nat, drop: nat, ins: Bytes, q: Path)
    requires p in s && off + drop <= |s[p]| && |ins| > 0
    requires q != p
    ensures q in apply(s, Splice(p, off, drop, ins)) <==> q in s
    ensures q in s ==> apply(s, Splice(p, off, drop, ins))[q] == s[q]
  {
  }

  // splice_restore 的帧：同上。内容锚定只影响「能不能定位」，不影响足迹大小。
  lemma T3_SpliceRestore(s: S, p: Path, pre: Bytes, post: Bytes, off: nat, q: Path)
    requires p in s && |post| > 0 && off + |post| <= |s[p]| && s[p][off..off + |post|] == post
    requires q != p
    ensures q in apply(s, SpliceRestore(p, pre, post, off)) <==> q in s
    ensures q in s ==> apply(s, SpliceRestore(p, pre, post, off))[q] == s[q]
  {
  }

  // 合并版：一条 lemma 覆盖所有 op（T3 的 forall 形式）。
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

  // T3 直接推出「应用不会在足迹之外创建或删除任何路径」：
  // 也就是 undo 时不会踩到还没撤的地方。留给 T4 用的形状。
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
