// ReAssay / 指令逆元：S 型指令的最小代数模型。
//
// 对应 core/FILESYSTEM.md 第 1 节的状态投影：这里只建模 S : Path ⇀ Bytes，
// H（被搬走的旧字节）、C（链）、E（视角）全部抽象掉。所有定理都是关于
// 可观察等价 ≈ 的，而 Σ ≈ Σ' iff S = S'，所以只留 S 是**精确**而不是简化。
//
// 文件路径一律是根相对路径（FILESYSTEM.md 4.3：链里的路径在解析期已加前缀），
// 因此模型里不需要 cwd。
//
// 与 Go 实现的对应（行号会漂，以符号为准）：
//   go/world/instruction.go  Op.Apply       <-> apply
//   go/world/instruction.go  Op.Inverse     <-> inverse
//   go/world/instruction.go  priorOrDelete  <-> inverse 的 Redirect/Cp 分支
//   go/world/instruction.go  spliceBytes    <-> Splice 的语义
//   go/world/instruction.go  restoreSplice  <-> SpliceRestore 的语义
//   go/world/snapshot.go     minimalSplice  <-> 「空插入要借邻居字节」那条规则
//   go/world/world.go        WriteBytes     <-> Redirect 的语义
//   go/world/world.go        Hide           <-> Rm 的语义（H 被抽象掉）
//   go/world/world.go        Remove         <-> Unlink 的语义
//
// 关于“部分函数”的建模选择：Go 的 Apply 会返回 error，失败的指令不产生状态
// 改动。这里把 apply 写成**全函数**，失败分支退化成恒等（no-op），再用 pre
// 排除失败分支。这样 T2/T3 的条件里可以只留 pre，且“放开前置条件会坏掉什么”
// 可以直接写成反例（见 Counterexamples.dfy）。

module ReassayWorld {

  type Bytes = seq<bv8>
  type Path = string

  // S : Path ⇀ Bytes
  type S = map<Path, Bytes>

  // 只覆盖 S 型指令（逆元自足、不碰 H）。
  //   Rm/Unlink —— 两条删除：前者把前像搬进 H（模型里记进 Op 自己），后者是真删。
  //   Mkdir/Rmdir —— 目录不进 S，所以它们在 S 上恒等（README 记了这个缺口）。
  //   Splice/SpliceRestore —— 字节级窗口替换。逆元是**内容锚定**的：
  //     逆元要在 off 处找到当初插入的那段字节才算定位成功，找不到就拒绝，
  //     不猜。这就是 post 必须非空的原因（见 Counterexamples.dfy）。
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

  // 前置条件 pre(s, op)。
  //
  // 目录不进 S（FILESYSTEM.md 2.），所以“父目录存在”“p 是空目录”这类前提
  // 在本模型里**无法表达**，只能留空 —— 这是模型已知的缺口，见 README。
  //
  //   Mv: d 必须不存在。这条不是礼貌性检查，而是逆元的语义前提：
  //       放开它，逆元就得先保存 d 的旧字节，S 型立刻变 H 型。
  //   Splice: |ins| > 0。空插入没有可定位的逆元 —— 逆元要在 off 处找回
  //       「当时插进去的那段字节」，插进去的是空串就无锚可找。实现的对策
  //       不是放宽这条，而是在生成 splice 时借一个邻居字节（minimalSplice）。
  //   SpliceRestore: post 非空且确实落在 off 处。这是唯一允许失败的地方。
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

  // 应用。失败分支 = 恒等，由 pre 排除。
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

  // spliceBytes：在 off 处删掉 drop 个字节、换成 ins。
  ghost function spliceBytes(b: Bytes, off: nat, drop: nat, ins: Bytes): Bytes
    requires off + drop <= |b|
  {
    b[0..off] + ins + b[off + drop..]
  }

  // restoreBytes：内容锚定的反向切片。post 必须真的在 off 处，否则原样返回
  // （实现里是拒绝 + error，模型里退化成 no-op，由 pre 排除）。
  ghost function restoreBytes(b: Bytes, pre: Bytes, post: Bytes, off: nat): Bytes
  {
    if |post| > 0 && off + |post| <= |b| && b[off..off + |post|] == post then
      b[0..off] + pre + b[off + |post|..]
    else b
  }

  // inverse。只依赖 s 和 op —— 这就是 T1 的全部内容，而它在模型里是构造性的：
  // 一个全函数，自由变量只有 s 和 op，没有别的状态、没有将来的信息。
  //
  // 注意 Redirect/Cp 的 priorOrDelete 分支：原路径不存在 → 逆元是一条 Rm。
  // 注意 Rm 的逆元：它把前像写进 Op 自己（Redirect p s[p]）。在 Go 里这份
  // 字节其实进了 H（world.go 的 Hide），所以这条分支的 T2 隐含了“H 完整”
  // 这个 T5 前提 —— 模型替实现把前提补上了，实现本身并不检查（见 README）。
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

  // δ(a)：足迹。FILESYSTEM.md 4.2 的表格逐行对应。
  // 注意 Cp 的 δ 只有 {dst}：cp 只写 d，src 是读。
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

  // L2 的“δ 有限”在模型里是构造性的（set 恒有限），但大小上界是真的：
  // 每条指令最多碰 2 条路径。留个引理让这一点可检验。
  lemma FootprintBounded(op: Op)
    ensures |footprint(op)| <= 2
  {
  }

  // ------------------------------------------------------------------
  // 字节窗口的几条基本恒等式。Splice 的往返靠它们。
  // ------------------------------------------------------------------

  // b[0..i] + b[i..] == b
  lemma SplitAt(b: Bytes, i: nat)
    requires i <= |b|
    ensures b[0..i] + b[i..] == b
  {
  }

  // (a + b + c) 在 |a| 处的窗口正好是 b。这是「逆元能在 off 处找回 post」的依据。
  lemma WindowOfConcat(a: Bytes, b: Bytes, c: Bytes)
    ensures (a + b + c)[|a|..|a| + |b|] == b
  {
  }

  // 正着做再倒着做，回到原样。这是 T2_Splice 的内核。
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

  // 前缀与后缀在拼接后保持。
  lemma PrefixOfConcat(a: Bytes, b: Bytes, c: Bytes)
    ensures (a + b + c)[0..|a|] == a
  {
  }

  lemma SuffixOfConcat(a: Bytes, b: Bytes, c: Bytes)
    ensures (a + b + c)[|a| + |b|..] == c
  {
  }

  // 倒着做再正着做，也回到原样。这是 T2_SpliceRestore 的内核，
  // 也是「撤销一条 splice 之后再重做它」成立的原因。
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
