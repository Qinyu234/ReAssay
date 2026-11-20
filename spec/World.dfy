// ReAssay / 指令逆元：S 型指令的最小代数模型。
//
// 对应 core/SEMANTICS.md 第 1 节的状态投影：这里只建模 S : Path ⇀ Bytes，
// H（被搬走的旧字节）、C（链）、E（视角）全部抽象掉。所有定理都是关于
// 可观察等价 ≈ 的，而 Σ ≈ Σ' iff S = S'，所以只留 S 是**精确**而不是简化。
//
// 文件路径一律是根相对路径（SEMANTICS.md 4.3：链里的路径在解析期已加前缀），
// 因此模型里不需要 cwd。
//
// 与 Go 实现的对应：
//   go/world/instruction.go:61  Op.Apply       <-> apply
//   go/world/instruction.go:140 Op.Inverse     <-> inverse
//   go/world/instruction.go:181 priorOrDelete  <-> inverse 的 Redirect/Cp 分支
//   go/world/instruction.go:169 KindMv 的逆元  <-> inverse 的 Mv 分支
//   go/world/world.go:154       WriteBytes     <-> Redirect 的语义
//   go/world/world.go:71        Hide           <-> Rm 的语义（H 被抽象掉）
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

  // 只覆盖这一轮要证的 S 型指令，外加两条辅助构造子：
  //   Rm   —— 写之前路径不存在时，priorOrDelete 给出的逆元就是一条删除；
  //   Rmdir/Mkdir —— mkdir/rmdir 的逆元互相指认。
  // sed_* / rm_undo 不在本文件里（sed 依赖行块结构，rm_undo 依赖 H）。
  datatype Op =
    | Redirect(path: Path, content: Bytes)
    | RedirectAppend(path: Path, content: Bytes)
    | Cp(src: Path, dst: Path)
    | Mv(src: Path, dst: Path)
    | Mkdir(path: Path)
    | Rmdir(path: Path)
    | Rm(path: Path)

  // 前置条件 pre(s, op)。
  //
  // 目录不进 S（SEMANTICS.md 2.），所以“父目录存在”“p 是空目录”这类前提
  // 在本模型里**无法表达**，只能留空 —— 这是模型已知的缺口，见 README。
  //
  //   Mv: d 必须不存在。这条不是礼貌性检查，而是逆元的语义前提：
  //       放开它，逆元就得先保存 d 的旧字节，S 型立刻变 H 型。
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
  }

  // 逆元。只依赖 s 和 op —— 这就是 T1 的全部内容，而它在模型里是构造性的：
  // 一个全函数，自由变量只有 s 和 op，没有别的状态、没有将来的信息。
  //
  // 注意 Redirect/Cp 的 priorOrDelete 分支：原路径不存在 → 逆元是一条 Rm。
  // 注意 Rm 的逆元：它把前像写进 Op 自己（Redirect p s[p]）。在 Go 里这份
  // 字节其实进了 H（world.go:71 Hide），所以这条分支的 T2 隐含了“H 完整”这个
  // T5 前提 —— 模型替实现把前提补上了，实现本身并不检查（见 README）。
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
  }

  // δ(a)：足迹。SEMANTICS.md 4.2 的表格逐行对应。
  // 注意 Cp 的 δ 只有 {dst}：cp 只写 d，src 是读。
  ghost function footprint(op: Op): set<Path>
  {
    match op
    case Redirect(p, _)       => {p}
    case RedirectAppend(p, _) => {p}
    case Cp(_, dst)           => {dst}
    case Mv(src, dst)         => {src, dst}
    case Mkdir(p)             => {p}
    case Rmdir(p)             => {p}
    case Rm(p)                => {p}
  }

  // L2 的“δ 有限”在模型里是构造性的（set 恒有限），但大小上界是真的：
  // 每条指令最多碰 2 条路径。留个引理让这一点可检验。
  lemma FootprintBounded(op: Op)
    ensures |footprint(op)| <= 2
  {
  }

}
