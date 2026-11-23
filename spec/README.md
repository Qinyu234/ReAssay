# spec/ —— 指令逆元的第一组 Dafny 证明

这一轮只做 **S 型指令**（逆元自足、不碰 `H`）的代数层：状态只建模
`S : Path ⇀ Bytes`，因为 `Σ ≈ Σ' iff S = S'`（`core/FILESYSTEM.md` 2.）。
`Compensation.dfy` 另开一层：在**行序列**粒度上说明 sed 四类与 `rm_undo` 的
补偿定律；粒度外的 mode/mtime 是注册表里显式声明的残留，不算已恢复。
`Session.dfy` 再另开一层：只建模 append-only 日志的终止语义，不碰世界字节。

## 这一轮证了什么

| 义务 | lemma | 文件 | 状态 |
|---|---|---|---|
| T1 逆元只读 δ(op) | `T1_InverseIgnoresOutsideFootprint` | `Inverse.dfy` | proved |
| T2 `echo X > p` | `T2_Redirect` | `Inverse.dfy` | proved（无前置） |
| T2 `echo X >> p` | `T2_RedirectAppend` | `Inverse.dfy` | proved |
| T2 `cp s d` | `T2_Cp` | `Inverse.dfy` | proved |
| T2 `mv s d` | `T2_Mv` | `Inverse.dfy` | proved（前提 `d ∉ S`） |
| T2 `mkdir` / `rmdir` | `T2_Mkdir` / `T2_Rmdir` | `Inverse.dfy` | proved，但在 S 上恒等（见下） |
| T2 `rm` | `T2_Rm` | `Inverse.dfy` | proved，**条件是 H 完整** |
| T2 `unlink` | `T2_Unlink` | `Inverse.dfy` | proved（真删除，不占隐藏集） |
| T2 `splice` | `T2_Splice` | `Inverse.dfy` | proved（前提 `\|ins\| > 0`） |
| T2 `splice_restore` | `T2_SpliceRestore` | `Inverse.dfy` | proved |
| T2 sed 替换/插入/删除/还原（行粒度补偿） | `T2_SedSubst` / `T2_SedInsert` / `T2_SedDelete` / `T2_SedRestore` | `Compensation.dfy` | proved（`≈_lines`，mode/mtime 是显式残留） |
| T2 sed 批次（左到右做、右到左补偿） | `T2_SedBatch` | `Compensation.dfy` | proved，对任意长度归纳 |
| T2 `rm_undo`（行粒度） | `T2_RmUndo` | `Compensation.dfy` | proved，**条件是 H 完整** |
| 字节窗口的三条恒等式 | `SplitAt` / `WindowOfConcat` / `SpliceRoundTrip` / `RestoreThenSplice` | `World.dfy` | proved |
| 逆元自身的前置自动成立 | `T2_InversePre` | `Inverse.dfy` | proved（4.2 ① 的一般形式） |
| T3 帧（含存在性） | `T3_*` + `T3_AllOps` | `Frame.dfy` | proved，10 种指令全覆盖 |
| L2 δ 有限 | `FootprintBounded` | `World.dfy` | proved（`\|δ\| ≤ 2`） |
| T4 的两条指令情形 | `T4_UndoTwo` | `Composition.dfy` | proved |
| T4 任意有限序列 | `T4_UndoSeq` | `Composition.dfy` | proved，对序列长度归纳（前提：每步在当时的世界上都成功） |
| T4 序列版落到两条 | `T4_UndoSeqTwo` | `Composition.dfy` | proved（与 `T4_UndoTwo` 的嵌套表达式重合） |
| 序列辅助：拼接 / 单条展开 / 逆元计划 | `ApplySeq_Append` / `ApplySeq_Singleton` / `InversePlan_Singleton` | `Composition.dfy` | proved（引理，不引入新语义） |
| S1 已终止后 append 是 no-op | `AppendAfterKillIsNoop` | `Session.dfy` | proved |
| S2 append 与 kill 都保前缀 | `AppendPreservesPrefix` / `KillPreservesPrefix` | `Session.dfy` | proved |
| S3 kill 终止且幂等 | `KillIsTerminal` / `KillIsIdempotent` | `Session.dfy` | proved |
| S4 kill 只在末尾留痕、append 不改写 kill | `KillMarksOnlyAtEnd` / `KillLengthWhenLive` / `AppendDoesNotRewriteKill` | `Session.dfy` | proved |
| 会话辅助：前缀自反 / 活日志无 kill | `PrefixReflexive` / `LiveHasNoKill` | `Session.dfy` | proved（引理，不引入新语义） |
| 为什么 `d ∉ S` 是语义前提 | `MvNeedsDstAbsent` | `Counterexamples.dfy` | refuted 反例（形式化） |
| 为什么 cp 逆元要分支 | `CpNeedsPriorImage` | `Counterexamples.dfy` | refuted 反例 |
| 为什么 δ(mv) 是两条路径 | `FrameNeedsBothPaths` | `Counterexamples.dfy` | refuted 反例 |

总计 114 个验证单元，0 errors，0 warnings，无 `assume`、无 `{:axiom}`。这个数把
`include` 的重复计算在内，是"工作量"不是"不重复的定理数"。

## 没证什么

- **sed 的块级/字节级细节**：`Compensation.dfy` 只在**行粒度**上建模单行的替换、
  插入、删除与还原；实现里的多行块、UTF-8 解码与完整的内容锚规则没有逐条建模。
  mode/mtime 不在 `≈_lines` 里，是 `ops.go` 的 `Residual`，不是已恢复。
- **`rm_undo` 与 `H` 完整**：模型里 `Rm` 的逆元把前像放进 `Op` 自己，等价于假设 H 完整。
  所以 `T2_Rm` / `T2_RmUndo` 证的是“H 还在时 rm 可逆”，不是“rm 一定可逆”。
- **T4 的序列版覆盖到哪**：`T4_UndoSeq` 对任意有限序列成立，但前提 `preSeq`
  是「每一步在当时的世界上都成功」，它本身是**假设**而不是定理。逆元在模型里
  是沿正向轨迹逐条算好并记下的（`inversePlan`），这正是链 C 的角色；没有证明
  「只凭最终状态就能重算出逆元」——对内容锚定的逆元（如 append/splice）那是
  假的。失败、拒绝与重试不在覆盖范围内（见下一条）。
- **失败路径**：模型把失败实现成 no-op（全函数），Go 的 `Apply` 返回 error 且不入链。
  模型证不了“失败时世界不变”，只证了“成功时逆元成立”。`T4_UndoSeq` 继承同一
  边界：它不覆盖链中途失败后继续撤销的情形，也不覆盖并发（外部改动不在 S 里）。
- **目录**：`mkdir`/`rmdir` 在 S 上恒等，所以它们的 T2/T3 成立但**什么也没说**；
  “父目录存在”“p 是空目录”在 S 模型里不可表达。`probe/` ④ 是这一点的实证。
- **T5 的标签机制**、**L1**、**L5**、**L6**：未做；**L4 的整句**也仍未证。
  序列部分由 `T4_UndoSeq` 覆盖，但 `preSeq`（每步成功）是**假设**：失败、崩溃、
  并发这些 L4 要管的路径不在模型里（见上两条）。`T4_UndoSeqTwo` 只是序列版与
  两条版的一致性，不是 T5。
- **摘要校验**（`rm_undo` 的 `Pre` 摘要、链的 `Hash`）：实现里新加，属于运行时检查，
  不在这一轮的代数模型里。
- **世界之外的效果（`ext.effect`）**：模型的状态 `S` 是世界的字节，而 `git` 的 `.git/`、
  docker daemon、集群与远端都不在 `S` 里。为它们写任何字节级定理都会是假话——门外面
  发生了什么，`S` 一无所知。所以这一对 op 不进 Dafny：正元 `Apply` 是空操作，逆元
  `Apply` 只返回拒绝（`ErrIrreversible`），能核对的只有注册表里的补偿定律与单测。
  想让它们可证，先得把 daemon / 远端也建模成状态，那是另一个模型。
- **会话生命周期（`Session.dfy`）**：只覆盖抽象的 append-only 日志与 kill 终止性
  （no-op、前缀保持、幂等、末尾唯一 kill）。不覆盖 SQL 事务隔离、跨进程的
  kill-vs-exec 竞争，也不覆盖实际 Go 代码；模型假设日志是唯一写入路径。
  数据库层面的并发**没有**被证明。

## 模型与 Go 实现的对应

| 模型 | Go | 位置（以符号为准；行号会漂，故不写） |
|---|---|---|
| `S`、`Op` | `Op` 结构体 | `go/world/instruction.go` 的 `type Op` |
| `apply` | `Op.Apply` | `go/world/instruction.go` 的 `func (o Op) Apply` |
| `inverse` | `Op.Inverse` | `go/world/instruction.go` 的 `func (o Op) Inverse` |
| `inverse` 的 Redirect/Cp 分支 | `priorOrDelete` | `go/world/instruction.go` 的 `func priorOrDelete` |
| `Redirect` 的字节语义 | `World.WriteBytes` | `go/world/world.go` 的 `func (w *World) WriteBytes` |
| `Rm`（S 投影） | `World.Hide` / `Unhide` | `go/world/world.go` 的 `func (w *World) Hide` / `Unhide` |
| `Mv` 的 `d ∉ S` 检查 | `World.Rename` 的 `Lstat(to)` | `go/world/world.go` 的 `func (w *World) Rename` |
| `Mkdir` / `Rmdir` | `World.CreateDir` / `RemoveDir` | `go/world/world.go` 的 `func (w *World) CreateDir` / `RemoveDir` |
| `Log` / `Append` / `Kill` | `store.Event`、`Session.Append`、`Session.Kill`、`Session.Killed` | `go/store/store.go` |

## 怎么跑

```powershell
pwsh -File spec/verify.ps1        # 全部 .dfy，退出码 0 = 全绿
```

装 Dafny（本机已装好，重装用）：

```powershell
dotnet tool install --global dafny                # 4.11.0
# dotnet tool 不带 z3，从 release zip 里取：
#   https://github.com/dafny-lang/dafny/releases/download/v4.11.0/dafny-4.11.0-x64-windows-2022.zip
#   解压到 %LOCALAPPDATA%\ReAssay\dafny-4.11.0\ ，verify.ps1 会自动找 z3/bin/z3-4.12.1.exe
#   也可以用环境变量 DAFNY_Z3 指路。
```

## 规格缺口（实证在 `spec/probe/`）

`cd spec/probe && go run .` 会打印五组「期望 / 实际」。它不改 `go/`，只用 `world`
包做合法操作。要点：

1. **创建型写的逆元用了带 H 的 `fs.rm`。** `echo > p` 在 p 原不存在时，逆元是一条
   `fs.rm`（= `Hide`），会把 p 搬进隐藏集，而 `Hide` 不检查标记是否已存在，直接覆盖。
   于是 `rm p; echo NEW > p; undo` 要么静默还原成 NEW，要么（加了摘要校验后）报
   digest mismatch —— 两条都不满足 L4。逆元这里应该是**真 unlink**（`World.Remove`），
   不是 `Hide`。
2. **`mv` 会清掉目标路径的隐藏标记**（`clearHiddenMarker`），`rm d; mv s d; undo` 因此
   报 `ErrNoHidden`。`T2_Mv` 只在 S 上成立，对 H 不成立。
3. **`echo > p` 的“父目录存在”前提与实现相反**：`WriteBytes` 会自动建父目录
   （`path.go` 的 `resolve(..., true)`），且不入链 —— 撤销后这些目录永久留下。
   因为目录不进 S，`≈` 看不见，但世界确实漂了。
4. **`mkdir` 的逆元依赖“空目录”。** 链外有文件落进那个目录时，`rmdir` 失败；
   S 模型对此一无所知（所以 `T2_Mkdir` 是真空的）。
