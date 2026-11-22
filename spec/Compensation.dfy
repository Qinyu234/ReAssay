// 补偿定律：逆元不必与正向同构。
//
//   pre(s, op)  ⟹  apply(apply(s, op), comp)  ≈_g  s
//
// ≈_g 是「在声明粒度 g 上可观察的相等」。本文件声明的粒度是**行序列**
// （seq<string>）：一行就是一行，行内字节与行尾换行都算在这一行里，不再细分。
// 粒度之外的东西（文件 mode、mtime、空目录）是**声明残留**（declared
// residual），由 go/cases/ops.go 的 Residual 逐条写出；它们不进定律，也
// 不允许被悄悄当成已恢复。
//
// 所以「补偿」不是「近似正确」：在 g 上它是等式，在 g 之外它明说没管。
// sed -i 真正承诺的就是行粒度，本文件只证到它承诺的那一层。
//
// sed 四类在实现里是「记录前像 + 按内容锚定」，本模型把锚简化成「行号 +
// 该行内容」：行号负责定位，内容相等是接受这次补偿的前提（实现里对不上
// 就拒绝，拒绝也是定律的一部分——它不假装恢复）。块级 sed 的多行语义与
// 这里的单行模型之间的差距记在 spec/README.md 的「没证什么」。

module ReassayCompensation {

  type Line = string
  type Lines = seq<Line>
  type Path = string

  // ------------------------------------------------------------------
  // sed 的行级原语
  // ------------------------------------------------------------------

  // 替换：第 i 行换成 next。
  function SedSubst(ls: Lines, i: nat, next: Line): Lines
    requires i < |ls|
  {
    ls[i := next]
  }

  // 补偿：第 i 行写回 prior。正向/补偿形状相同，但这只是替换的特例；
  // 定律要求的只有「写回的是记录下来的那一行」。
  function SedUndo(ls: Lines, i: nat, prior: Line): Lines
    requires i < |ls|
  {
    ls[i := prior]
  }

  // 替换的 T2：撤销把原行写回同一下标。ls[i] == prior 是「记录确实来自
  // 前像」的约束；没有它，补偿写进去的是另一行，等式不成立。
  lemma T2_SedSubst(ls: Lines, i: nat, prior: Line, next: Line)
    requires i < |ls| && ls[i] == prior
    ensures SedUndo(SedSubst(ls, i, next), i, prior) == ls
  {
    assert SedSubst(ls, i, next) == ls[i := next];
    assert SedUndo(ls[i := next], i, prior) == ls[i := prior];
    // 同一位置写回原值不改变序列。
    assert ls[i := prior] == ls;
  }

  // 在下标 i 处插入一行；i == |ls| 表示插到末尾。
  function SedInsert(ls: Lines, i: nat, line: Line): Lines
    requires i <= |ls|
  {
    ls[0..i] + [line] + ls[i..]
  }

  // 插入的补偿：删掉**恰好**下标 i。它不按内容找，因为插入的行可能本来就
  // 在文件里出现过；行号在这里是可靠的，因为正向插入时它已经确定。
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

  // 删除第 i 行。
  function SedDelete(ls: Lines, i: nat): Lines
    requires i < |ls|
  {
    ls[0..i] + ls[i + 1..]
  }

  // 删除的补偿：把记录下来的 prior 插回下标 i。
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

  // sed_restore 作为**正向**操作：把记录过的 post 行换成 pre 行。
  // 它是「补偿」本身，因此也要有自己的逆元：再换回来。
  function SedRestore(ls: Lines, i: nat, pre: Line): Lines
    requires i < |ls|
  {
    ls[i := pre]
  }

  // 前置 ls[i] == post 正是实现里「锚点行必须还等于记录的后像」那条检查。
  // 复核失败时 Go 返回 error、不写世界；这里不建模失败分支，只声明：定律
  // 覆盖的是检查通过的那一支，拒绝本身不算恢复。
  lemma T2_SedRestore(ls: Lines, i: nat, pre: Line, post: Line)
    requires i < |ls| && ls[i] == post
    ensures SedSubst(SedRestore(ls, i, pre), i, post) == ls
  {
    assert SedRestore(ls, i, pre) == ls[i := pre];
    assert SedSubst(ls[i := pre], i, post) == ls[i := post];
    assert ls[i := post] == ls;
  }

  // ------------------------------------------------------------------
  // 批次：一批 sed 编辑按行号递增从左往右做，补偿按行号递减从右往左做。
  //
  // 每条 Edit 自带它执行时的 prior 与 next；这里要求 prior 就是**初始**
  // 行 i 的内容，且各编辑的下标严格递增。于是「先撤后面的、再撤前面的」
  // 就是逐条把 next 换回 prior。
  // ------------------------------------------------------------------

  datatype Edit = Edit(at: nat, prior: Line, next: Line)

  // 下标越界时退化成恒等（模型全函数化；Go 侧越界是拒绝，由前置条件排除）。
  function SedEdit(ls: Lines, e: Edit): Lines
  {
    if e.at < |ls| then ls[e.at := e.next] else ls
  }

  function SedCompensate(ls: Lines, e: Edit): Lines
  {
    if e.at < |ls| then ls[e.at := e.prior] else ls
  }

  // 从左往右。
  function SedBatch(ls: Lines, es: seq<Edit>): Lines
    decreases |es|
  {
    if |es| == 0 then ls else SedBatch(SedEdit(ls, es[0]), es[1..])
  }

  // 从右往左：先补偿最后一条，再补偿更早的。
  function SedUnbatch(ls: Lines, es: seq<Edit>): Lines
    decreases |es|
  {
    if |es| == 0 then ls else SedCompensate(SedUnbatch(ls, es[1..]), es[0])
  }

  // 单条编辑的补偿在原位成立。
  lemma SedEditInverse(ls: Lines, e: Edit)
    requires e.at < |ls| && ls[e.at] == e.prior
    ensures SedCompensate(SedEdit(ls, e), e) == ls
  {
    assert SedEdit(ls, e) == ls[e.at := e.next];
    assert SedCompensate(ls[e.at := e.next], e) == ls[e.at := e.prior];
    assert ls[e.at := e.prior] == ls;
  }

  // 编辑不改变行数：批次里的行号在整批做完之后仍然指同一行。
  lemma SedEditLength(ls: Lines, e: Edit)
    ensures |SedEdit(ls, e)| == |ls|
  {
  }

  // 编辑只碰它自己的下标；别的下标上的行原样不动。批次递减补偿靠这条：
  // 撤后面的编辑不会破坏前面编辑记下的 prior。
  lemma SedEditUntouched(ls: Lines, i: nat, v: Line, j: nat)
    requires i < |ls| && j < |ls| && i != j
    ensures ls[i := v][j] == ls[j]
  {
  }

  // 批次 T2：对任意长度成立，归纳在 es 上，不是只证了两三条。
  //
  // 关键一步：撤销 rest 时，状态是「已经做过 e」的 SedEdit(ls, e)；归纳
  // 假设把它整段送回 SedEdit(ls, e)，再补偿 e 就回到 ls。严格递增保证
  // rest 的下标都不是 e.at，所以 rest 的 prior 在 SedEdit(ls, e) 里仍然
  // 等于原行内容。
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

  // ------------------------------------------------------------------
  // rm / rm_undo：行粒度上的删除与恢复。
  //
  // 模型里 prior 直接当参数传进来，等价于假设隐藏集完整。Go 侧的前提是
  // 「hidden/<p> 还在或对象库里有摘要匹配的字节」，否则 ErrNoHidden /
  // ErrHiddenDigestMismatch；那两条拒绝不在本定律里。
  // ------------------------------------------------------------------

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
