# 功能优先级

更新 2026-11-14。**本文是功能排序的唯一权威**。目标见 [`00-goal.md`](00-goal.md)，判据见 [`12-evaluation-criteria.md`](12-evaluation-criteria.md)，决定见 [`adr/`](adr/README.md)。

## 唯一的尺子

> **可逆性优先；在这个前提下，bash 能力尽量还原；目前只做 FS 相关命令。**

三句有先后。任一操作若无法给出正逆配对，**拒在入口**，不得执行后再补记；可逆性不为“像 bash”让步。可逆性只来自 `events` 与 `commands` 上的 forward/backward 配对——FS 本身没有历史。

`cargo`/`git`/`rustfmt` 这类外部工具不是 bash 内建，也不是 FS 命令；它们走 **T0b**（[`02b-t0b-external-tools.md`](02b-t0b-external-tools.md)），默认过审核，不按 FS 命令进 T0。`python`/`node` 是受控脚本例外（先静态扫描逃逸 API，见 [`04b-evidence-and-gates.md`](04b-evidence-and-gates.md)），不算 FS 命令。

## T0 体感对齐（唯一在做的事）

T0 只剩一项：

1. **管道 `|`**：仍被硬拒。中间结果走临时对象，目标逆元＝该对象的前像。

**已完成**：非 `echo` 重定向（[`Step::Redirect`](../src/machine.rs) 包住所有 stdout 型动词，改世界动词拒绝）；全动词统一引号（[`src/shellwords.rs`](../src/shellwords.rs) 是唯一分词器）。

**T0 完成判据**：一段真实 FS 工作脚本（含重定向、管道、`cd`、`sed -i`、引号、`ls dir`）不改一个字符跑通，且每一步都有 `undo`。

## T0b 外部工具

见 [`02b-t0b-external-tools.md`](02b-t0b-external-tools.md)：过审核、影子子树、差异合并成 `fs.*` 指令。未实现前不得让外部进程直接写世界。

## T1 两臂

能比：同一 seed 世界下两段脚本产生的世界差异 + 两侧 `verify`，即脚本级操作顺序。不能比：prompt、工具集、模型、执行时机、成本。T1 只保持可用，不投入新开发，直到 T0 完成。

## T2 留痕 / 可逆的深化

`undo`、`records`/`verify`、篡改检测、`copy_workspace_at` 是 T0 的副产品，不单独投入；每个新动词必须自带逆元与 `undo` 测试。

## T3 冻结：没有两臂举证不得推进

| 项 | 现况 | 理由 |
|---|---|---|
| **渲染层**（UI/桌面壳/设计稿） | 已按 [0038](adr/0038-delete-render-layer.md) 删除，**out of scope**，不再排期 | 无可比实验结果之前不构成主干能力 |
| **model 边车** | `client`/`pricing`/`greedy` 约 1,600 行 | 未接 A/B，不在 T0 路径 |
| **SQL 子集 + `reassay-sql`** | 约 1,400 行 | 与 T0 无关；解析部分是轮子 |
| **Euler6 / account / user_layout / session_ops** | — | 确定性负载与账户面，非 T0 |

## 文档

功能排序只在本文；ADR 是事后决定记录，读工作不需要它们。
