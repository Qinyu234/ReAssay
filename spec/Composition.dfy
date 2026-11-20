// T4 的最小非平凡实例：两条指令的链能倒回去。
//
// SEMANTICS.md 3. 说 T4 是主定理，靠对序列归纳，用 T2 + T3。这里把归纳的
// **一步** 写出来并证掉：undo(a;b) = inverse(b) ; inverse(a)。归纳本身没写
// （见 README「没证的」），但这一步是 T2 + T2_InversePre 的全部内容，剩下
// 的只是序列上的归纳法，不涉及语义。

include "World.dfy"
include "Inverse.dfy"

module ReassayComposition {

  import opened ReassayWorld
  import opened ReassayInverse

  // 说人话：先做 a 再做 b，然后先撤 b 再撤 a，世界回到 a 刚做完的样子；
  // 再撤 a，回到最初。
  //
  // 第二条 ensures 才是完整的 undo(a;b)≈Σ₀。第一条是它要用的中间态。
  // 两条都需要 a、b 各自的前置 —— 注意第二个 requires 里的状态是 apply(s,a)，
  // 不是 s：链上的前置条件永远是在「前一条已经做完」的世界里检查的。
  lemma T4_UndoTwo(s: S, a: Op, b: Op)
    requires pre(s, a)
    requires pre(apply(s, a), b)
    ensures apply(apply(apply(s, a), b), inverse(apply(s, a), b)) == apply(s, a)
    ensures apply(apply(apply(apply(s, a), b), inverse(apply(s, a), b)), inverse(s, a)) == s
  {
    T2_AllOps(apply(s, a), b);
    T2_AllOps(s, a);
  }

}
