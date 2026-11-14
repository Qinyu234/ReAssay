# 功能优先级

更新 2026-11-14。**本文是功能排序的唯一权威**。目标见 [`00-goal.md`](00-goal.md)，判据见 [`12-evaluation-criteria.md`](12-evaluation-criteria.md)，决定见 [`adr/`](adr/README.md)。

## 唯一的尺子

> **可逆性优先；在这个前提下，bash 能力尽量还原；目前只做 FS 相关命令。**

三句有先后。任一操作若无法给出正逆配对，**拒在入口**，不得执行后再补记；可逆性不为“像 bash”让步。可逆性只来自 `events` 与 `commands` 上的 forward/backward 配对——FS 本身没有历史。

`cargo`/`git`/`rustfmt` 这类外部工具不是 bash 内建，也不是 FS 命令；它们走 **T0b**（[`02b-t0b-external-tools.md`](02b-t0b-external-tools.md)），默认过审核，不按 FS 命令进 T0。`python`/`node` 是受控脚本例外（先静态扫描逃逸 API，见 [`04b-evidence-and-gates.md`](04b-evidence-and-gates.md)），不算 FS 命令。

## T0 体感对齐（已达成）

**判据**：一段真实 FS 工作脚本（含重定向、管道、`cd`、`sed -i`、引号、`ls dir`）不改一个字符跑通，且每一步都有 `undo`。

两个测试各自守一半：`green_t0_script_runs_unchanged` 跑整段脚本并要求 `verify` 严格成立；`green_t0_every_step_can_be_undone` 把每条指令的逆元都执行一遍，世界回到起点。

**已知偏差**：`rmdir` 要求目录为空，而「删除＝不可见」把字节留在盘上，所以含 `mkdir` 的脚本无法整链撤销到底（撤销 `mkdir` 会因目录非空失败）。脚本级撤销因此只在无目录的脚本上验证。

管道 `|` 的做法：**不落临时文件、不起第二个进程**——首段产文本，中间段逐级过滤。只认 `cat/grep/sort/uniq/cut/head/tail/wc`，末级可 `tee [-a] PATH...`；其余段一律拒。

下一步是 T0b（[`02b-t0b-external-tools.md`](02b-t0b-external-tools.md)）。

## T0b 外部工具

见 [`02b-t0b-external-tools.md`](02b-t0b-external-tools.md)：过审核、影子子树、差异合并成 `fs.*` 指令。未实现前不得让外部进程直接写世界。

**现状**：八门已接（`git`/`cargo`/`go`/`node`/`python`/`java`/`curl`/`start`），全部走「准入表 → 影子 → 差异合并」，往返有测试。网络出站一次授予 + 每次一条事件；界面按目标分：回环地址只要 `Exec`，外部主机要 `Exec` + `Net`。仍缺：`vacuum`（**搁置**：2026-11-14 明确不需要现在做，要对象库引用计数）、docker 承载影子（只是设计，[`06`](06-tools.md)）。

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
