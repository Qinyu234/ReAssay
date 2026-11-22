// T4：链的撤销 —— 从两条指令的一步，到任意有限序列的归纳。
//
// FILESYSTEM.md 3. 的 T4：undo(a₁;…;aₙ) = inverse(aₙ);…;inverse(a₁)。
//
// 模型里的难点是 inverse 是**带状态**的：inverse(s, op) 必须用 op 执行**前**
// 的状态算，不能用链尾的状态重算 —— T1 只保证它不依赖 δ(op) 之外的路径，
// 不保证它不依赖 δ 内的内容。所以「撤销计划」不能只由最终状态和 ops 决定，
// 必须沿着正向执行的轨迹逐条记录。这正好就是实现里链 C 的角色：链里存的是
// 每条指令执行时算出的逆元，而不是事后重算的。
//
// 于是模型写成：
//   applySeq(s, ops)      —— 从左到右依次执行；
//   preSeq(s, ops)        —— 每一步的前置在**当时**的状态里都成立（假设全成功）；
//   inversePlan(s, ops)   —— 沿轨迹逐条算出的逆元，已按**逆序**排好（可直接执行）；
//   undoSeq(s, ops)       —— 先执行 ops，再执行 inversePlan。
// T4_UndoSeq：preSeq(s, ops) ==> undoSeq(s, ops) == s。
//
// 边界（README 同步）：preSeq 是**假设**，不是定理。失败路径不在覆盖范围内：
// 模型里 apply 失败 = 恒等（见 World.dfy），所以「失败时世界不变」既不能由
// 这个定理推出，也没有被证。preSeq 只检查每一步的 pre，不检查「整条链会不会
// 在中途被外部并发改动」——并发不在模型里。

include "World.dfy"
include "Inverse.dfy"

module ReassayComposition {

  import opened ReassayWorld
  import opened ReassayInverse

  // ------------------------------------------------------------------
  // 序列层的定义
  // ------------------------------------------------------------------

  // 从左到右执行一个序列。全函数：某一步不满足 pre 时，那一步退化成
  // apply 的 no-op 分支（这和单条 op 的建模选择一致）。正确性靠 preSeq。
  ghost function applySeq(s: S, ops: seq<Op>): S
    decreases |ops|
  {
    if |ops| == 0 then s else applySeq(apply(s, ops[0]), ops[1..])
  }

  // 「每一步都成功」的序列版前置：每个 pre 都在**前一条已经做完**的世界里
  // 检查。注意这是 T4 的**假设**，不是被证的东西。
  ghost predicate preSeq(s: S, ops: seq<Op>)
    decreases |ops|
  {
    if |ops| == 0 then true
    else pre(s, ops[0]) && preSeq(apply(s, ops[0]), ops[1..])
  }

  // 沿正向轨迹逐条算逆元，并按执行顺序排成**逆序**：
  //   inversePlan(s, [a, b]) = [inverse(apply(s,a), b), inverse(s, a)]
  // 后一条指令的逆元排在最前面，因为撤销必须从尾巴开始。这个序列就是链 C
  // 的抽象：逆元在正向执行时就已经算好并记下。
  ghost function inversePlan(s: S, ops: seq<Op>): seq<Op>
    decreases |ops|
  {
    if |ops| == 0 then []
    else inversePlan(apply(s, ops[0]), ops[1..]) + [inverse(s, ops[0])]
  }

  // 先正着做完，再按逆序把逆元全部执行一遍，回到出发状态。
  ghost function undoSeq(s: S, ops: seq<Op>): S
  {
    applySeq(applySeq(s, ops), inversePlan(s, ops))
  }

  // ------------------------------------------------------------------
  // 辅助引理：单条与拼接
  // ------------------------------------------------------------------

  // 单元素序列就是一次 apply。拆出来是为了让「两条 = 两步」的展开
  // 不必在一条断言里连拆多层递归定义（Dafny 的展开燃料有限）。
  lemma ApplySeq_Singleton(s: S, op: Op)
    ensures applySeq(s, [op]) == apply(s, op)
  {
  }

  lemma InversePlan_Singleton(s: S, op: Op)
    ensures inversePlan(s, [op]) == [inverse(s, op)]
  {
  }

  // 先做 a 再做 b，等价于直接做 a + b。归纳在 a 上。
  lemma ApplySeq_Append(s: S, a: seq<Op>, b: seq<Op>)
    ensures applySeq(s, a + b) == applySeq(applySeq(s, a), b)
    decreases |a|
  {
    if |a| == 0 {
      assert a + b == b;
    } else {
      assert (a + b)[0] == a[0];
      assert (a + b)[1..] == a[1..] + b;
      ApplySeq_Append(apply(s, a[0]), a[1..], b);
    }
  }

  // ------------------------------------------------------------------
  // T4：任意有限序列
  // ------------------------------------------------------------------

  // 对 ops 的长度归纳。归纳步：把 [a] + rest 的撤销拆成
  //   1) 用归纳假设撤销 rest（此时世界是 apply(s, a)）；
  //   2) 再用 T2 撤销 a。
  // 「每一步的 pre 在当时的世界上成立」这个条件在归纳步里正好由 preSeq 的
  // 定义拆出 pre(s, a) 与 preSeq(apply(s, a), rest) 两半，后者喂给归纳假设。
  // 注意归纳假设的状态是 apply(s, a)，不是 s —— 链上的前置永远在「前一条
  // 已经做完」的世界里检查，这也是 T4_UndoTwo 已经在用的形状。
  lemma T4_UndoSeq(s: S, ops: seq<Op>)
    requires preSeq(s, ops)
    ensures undoSeq(s, ops) == s
    decreases |ops|
  {
    if |ops| == 0 {
      assert applySeq(s, ops) == s;
      assert inversePlan(s, ops) == [];
      assert applySeq(s, []) == s;
      assert undoSeq(s, ops) == s;
    } else {
      var a := ops[0];
      var rest := ops[1..];
      assert ops == [a] + rest;

      // preSeq 拆成两半：a 的前置，以及 rest 在中间态上的前置。
      assert pre(s, a);
      assert preSeq(apply(s, a), rest);

      // 正向执行与逆元计划在 [a] + rest 上的展开。
      assert applySeq(s, ops) == applySeq(apply(s, a), rest);
      assert inversePlan(s, ops) ==
             inversePlan(apply(s, a), rest) + [inverse(s, a)];

      var mid := applySeq(apply(s, a), rest);
      var planRest := inversePlan(apply(s, a), rest);
      var invA := inverse(s, a);
      assert applySeq(s, ops) == mid;

      // 归纳假设：rest 能从 mid 整段撤回 apply(s, a)。
      T4_UndoSeq(apply(s, a), rest);
      assert applySeq(mid, planRest) == apply(s, a);

      // 把「撤 rest，再撤 a」拼成一次序列执行。
      ApplySeq_Append(mid, planRest, [invA]);
      assert applySeq(mid, planRest + [invA]) ==
             applySeq(applySeq(mid, planRest), [invA]);

      assert undoSeq(s, ops) == applySeq(mid, planRest + [invA]);
      assert applySeq(mid, planRest + [invA]) == applySeq(apply(s, a), [invA]);
      assert applySeq(apply(s, a), [invA]) == apply(apply(s, a), invA);

      // T2 收回最后一步。
      T2_AllOps(s, a);
      assert apply(apply(s, a), invA) == s;
    }
  }

  // 序列版落到两条指令，正好是 T4_UndoTwo 里的那个嵌套表达式。
  // 这条只做定义展开，不引入新语义；它说明归纳不是另一套东西，
  // 在 |ops| = 2 时与原来的一步证明重合。
  lemma T4_UndoSeqTwo(s: S, a: Op, b: Op)
    requires pre(s, a)
    requires pre(apply(s, a), b)
    ensures undoSeq(s, [a, b]) ==
            apply(apply(apply(apply(s, a), b), inverse(apply(s, a), b)), inverse(s, a))
  {
    assert preSeq(s, [a, b]);
    T4_UndoSeq(s, [a, b]);
    assert undoSeq(s, [a, b]) == s;

    // 正向两步。
    assert [a] + [b] == [a, b];
    ApplySeq_Append(s, [a], [b]);
    ApplySeq_Singleton(s, a);
    ApplySeq_Singleton(apply(s, a), b);
    assert applySeq(s, [a, b]) == apply(apply(s, a), b);

    // 逆元计划按逆序：b 的逆元排在前，a 的逆元排在后。
    assert inversePlan(s, [a, b]) ==
           inversePlan(apply(s, a), [b]) + [inverse(s, a)];
    InversePlan_Singleton(apply(s, a), b);
    assert inversePlan(s, [a, b]) ==
           [inverse(apply(s, a), b), inverse(s, a)];

    // 执行计划 = 先撤 b 再撤 a。
    assert [inverse(apply(s, a), b)] + [inverse(s, a)] ==
           [inverse(apply(s, a), b), inverse(s, a)];
    ApplySeq_Append(apply(apply(s, a), b),
                    [inverse(apply(s, a), b)],
                    [inverse(s, a)]);
    ApplySeq_Singleton(apply(apply(s, a), b), inverse(apply(s, a), b));
    ApplySeq_Singleton(apply(apply(apply(s, a), b), inverse(apply(s, a), b)),
                       inverse(s, a));
    assert applySeq(apply(apply(s, a), b),
                    [inverse(apply(s, a), b), inverse(s, a)]) ==
           apply(apply(apply(apply(s, a), b), inverse(apply(s, a), b)), inverse(s, a));
  }

  // ------------------------------------------------------------------
  // 原来的两条指令一步版（保留，给「两条 → 任意长度」做对照）
  // ------------------------------------------------------------------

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
