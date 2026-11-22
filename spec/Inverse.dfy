// T2（逆元精确性）与 T1（定义性）。
//
// T2：pre(s, op) ==> apply(apply(s, op), inverse(s, op)) == s
// 直译：一条指令先正着做、再把它自己算出来的逆元做一遍，世界回到原样。
// 因为 ≈ 就是 S 相等，所以这里不需要任何 mtime/权限的附带条件。
//
// 每条 lemma 前面的中文注释是给不读 Dafny 的人看的。

include "World.dfy"

module ReassayInverse {

  import opened ReassayWorld

  // ------------------------------------------------------------------
  // T1：逆元只依赖 (s, op)，而且只依赖 s 在 δ(op) 上的那一小块。
  //
  // 说人话：逆元是「应用之前」算的，且算它只需要看这条指令自己要碰的那
  // 几个路径；世界其他部分怎么变，逆元都一样。这条比「它是一个函数」强：
  // 它说明逆元公式里**没有藏**别处的信息，也就是 T5 里 S 型标签的意思。
  // ------------------------------------------------------------------
  // 形式化：把 δ(op) 之外的任意一条路径改成任意内容，inverse 的结果不变。
  // 反复套用这条，就是「逆元只依赖 δ 内的那一小块状态」。
  //
  // T1 的「有定义」这一半在模型里是构造性的：inverse 是一个全函数，任何
  // (s, op) 都有值。代价是 Go 里 invert 失败会返回 error，模型里不会 ——
  // 这个差别记在 README 的「没证的」一节。
  lemma T1_InverseIgnoresOutsideFootprint(s: S, p: Path, v: Bytes, op: Op)
    requires p !in footprint(op)
    ensures inverse(s, op) == inverse(s[p := v], op)
  {
  }

  // 逆元自己的前置条件由正向执行**自动**满足 —— 这是 FILESYSTEM.md 4.2 ①
  // 对 mv 的那句话的一般形式：「因为 d 必须不存在，逆元 mv d s 的前置也自然
  // 成立」。没有这一条，链就没法逐条倒回去：撤销到第 k 条时未必能应用第
  // k-1 条的逆元。
  lemma T2_InversePre(s: S, op: Op)
    requires pre(s, op)
    ensures pre(apply(s, op), inverse(s, op))
  {
  }

  // ------------------------------------------------------------------
  // T2 逐条
  // ------------------------------------------------------------------

  // echo X > p 的 T2：覆盖写之后用逆元写回旧内容，S 回到原样。
  //
  // 注意这里**没有前置条件**：p 原先不存在时，逆元是一条删除（priorOrDelete
  // 的 else 分支），删除之后 p 不在 S 里，正好等于原样。
  lemma T2_Redirect(s: S, p: Path, c: Bytes)
    ensures apply(apply(s, Redirect(p, c)), inverse(s, Redirect(p, c))) == s
  {
  }

  // echo X >> p 的 T2：追加是「旧内容 ++ 新内容」，逆元把旧内容整段写回。
  // 语义没有为了好证而简化：apply 里确实是 s[p] + c。
  lemma T2_RedirectAppend(s: S, p: Path, c: Bytes)
    requires p in s
    ensures apply(apply(s, RedirectAppend(p, c)), inverse(s, RedirectAppend(p, c))) == s
  {
  }

  // cp s d 的 T2：复制只写 d，逆元把 d 的旧内容写回（d 原不存在则删除 d）。
  lemma T2_Cp(s: S, src: Path, dst: Path)
    requires src in s
    ensures apply(apply(s, Cp(src, dst)), inverse(s, Cp(src, dst))) == s
  {
  }

  // mv s d 的 T2：改名之后再把 d 改回 s，世界回到原样。
  //
  // 「d 必须不存在」是这条定理的**前提**，不是优化：见 Counterexamples.dfy
  // 里的 MvNeedsDstAbsent —— 放开它，d 的旧字节就被 s 覆盖，逆元永远拿不回来。
  lemma T2_Mv(s: S, src: Path, dst: Path)
    requires src in s && dst !in s
    ensures apply(apply(s, Mv(src, dst)), inverse(s, Mv(src, dst))) == s
  {
  }

  // rm p 的 T2（H 型，见 README）。
  //
  // 模型里 Rm 的逆元把前像写进 Op 自己，等价于假设「H 完整」。这条 lemma
  // 因此是**有条件**的：它证的是「若那份字节还在，rm 可逆」，不是「rm 一定
  // 可逆」。go/world/instruction.go 的 ErrNoHidden 就是这个前提被打破时的
  // 拒绝；而世界之外的 .reassay/hidden/ 被清掉时没有任何东西能发现。
  lemma T2_Rm(s: S, p: Path)
    requires p in s
    ensures apply(apply(s, Rm(p)), inverse(s, Rm(p))) == s
  {
  }

  // unlink p 的 T2：真删除（不搬进 H），逆元把前像写回。
  // 和 Rm 在 S 上长得一样，区别在 H：unlink 不占隐藏集，所以不会踩到旧前像。
  lemma T2_Unlink(s: S, p: Path)
    requires p in s
    ensures apply(apply(s, Unlink(p)), inverse(s, Unlink(p))) == s
  {
  }

  // splice 的 T2：这是一条**内容锚定**的逆元。
  //
  // 正着走：在 off 处删 drop 个字节、插入 ins；逆元记下「被删掉的那段字节」
  // 和「插进去的那段字节」，撤销时靠后者在 off 处定位、换成前者。
  //
  // |ins| > 0 是前提：空插入没有可定位的锚，逆元就退化成「随便找一处」。
  // 实现不是放宽这条，而是在生成 splice 时借一个邻居字节（minimalSplice）。
  lemma T2_Splice(s: S, p: Path, off: nat, drop: nat, ins: Bytes)
    requires p in s && off + drop <= |s[p]| && |ins| > 0
    ensures apply(apply(s, Splice(p, off, drop, ins)), inverse(s, Splice(p, off, drop, ins))) == s
  {
    SpliceRoundTrip(s[p], off, drop, ins);
    assert s[p := s[p]] == s;
  }

  // splice_restore 自己作为正向指令时的 T2：撤销之后再撤销，等于重做。
  lemma T2_SpliceRestore(s: S, p: Path, pre: Bytes, post: Bytes, off: nat)
    requires p in s && |post| > 0 && off + |post| <= |s[p]| && s[p][off..off + |post|] == post
    ensures apply(apply(s, SpliceRestore(p, pre, post, off)), inverse(s, SpliceRestore(p, pre, post, off))) == s
  {
    RestoreThenSplice(s[p], pre, post, off);
    assert s[p := s[p]] == s;
  }

  // mkdir p 的 T2。目录不进 S，所以正逆两步在 S 上都是恒等 —— 这条定理成立，
  // 但它对「目录到底建出来没有」一个字都没说。如实记录：这是模型缺口，不是
  // 证明的胜利。
  lemma T2_Mkdir(s: S, p: Path)
    requires p !in s
    ensures apply(apply(s, Mkdir(p)), inverse(s, Mkdir(p))) == s
  {
  }

  // rmdir p 的 T2，同上：S 上恒等。「p 是空目录」这个真正的前提在本模型里
  // 不可表达（目录不在 S 里），所以这条也证明不了 rmdir 是对的。
  lemma T2_Rmdir(s: S, p: Path)
    requires p !in s
    ensures apply(apply(s, Rmdir(p)), inverse(s, Rmdir(p))) == s
  {
  }

  // ------------------------------------------------------------------
  // 合并版：一条 lemma 覆盖所有 op。逐条版本是给人读的，这条是给机器用的。
  // ------------------------------------------------------------------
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
