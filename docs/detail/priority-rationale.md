# 优先级：详细论证（下沉）

从 [`../02-priority.md`](../02-priority.md) 拆出的 T0/T0b 达成记录、已完成顺位与设计闭合。**排序权威句仍在 02-priority 主文档**；本文只展开论证。

## T0 体感对齐（已达成）

**判据**：一段真实 FS 工作脚本（含重定向、管道、`cd`、`sed -i`、引号、`ls dir`）不改一个字符跑通，且每一步都有 `undo`。

两个测试各自守一半：`green_t0_script_runs_unchanged` 跑整段脚本并要求 `verify` 严格成立；`green_t0_every_step_can_be_undone` 把每条逆元执行一遍，受保护内容回到起点。

**已知偏差**：`rmdir` 要求目录为空，而「删除＝不可见」把字节留在盘上，所以含 `mkdir` 的脚本无法整链撤销到底（撤销 `mkdir` 会因目录非空失败）。脚本级撤销因此只在无目录的脚本上验证。

管道 `|` 的做法：**不落临时文件、不起第二个进程**——首段产文本，中间段逐级过滤。只认 `cat/grep/sort/uniq/cut/head/tail/wc`，末级可 `tee [-a] PATH...`；其余段一律拒。

下一步是 T0b（[`02b-t0b-external-tools.md`](02b-t0b-external-tools.md)）。

## T0b 外部工具

见 [`02b-t0b-external-tools.md`](02b-t0b-external-tools.md)：过审核、影子子树、差异合并成 `fs.*`。未实现前不得让外部进程直接写受保护内容。

**现状**：八门已接（`git`/`cargo`/`go`/`node`/`python`/`java`/`curl`/`start`），全部走「准入表 → 影子 → 差异合并」，往返有测试。网络出站一次授予 + 每次一条事件；界面按目标分：回环地址只要 `Exec`，外部主机要 `Exec` + `Net`。仍缺：`vacuum`（**搁置**：2026-11-14 明确不需要现在做，要对象库引用计数）、docker 承载影子（只是设计，[`06`](06-tools.md)）。

## 已完成顺位：投影先行（`reassay model` / F06）

T0 / T0b 已达成。F06 于 2026-11-16 **交付并验收**（冷启动续跑）：只读 `V = fold(store)`，字段 revision / FS+SQL 内容快照 / verbs / denials（wire 过渡字段名见代码）；砍 `plans`；不接 Engine。进度见 [`../ROADMAP.md`](../../ROADMAP.md)。

## 已完成顺位：可复原 / 不可比（F07）

F07 于 2026-11-16 **交付**：`projection::compare` / `reassay compare`；缺字段 → `Incomparable(Missing[])`；完整投影 → Restorable（不论内容快照是否相等）。字节首差仍走 F13。

## 已完成顺位：三段论接缝形状表（设计）

[`seam-three-blocks.md`](seam-three-blocks.md)：model server / context worker / CommandCompiler + MCP 请求面的 `emits/records` 主表与「连续不破」可证伪判据。**设计闭合 ≠ A/B 解封**——实现级接缝验收另开刀。进度见 [`../ROADMAP.md`](../../ROADMAP.md)。分叉 / backtest 投影前置已满足，**本轮仍不排期**。

## 当前第一顺位

ROADMAP「排期中」原三项已交付。拍板见 [`decision-plan-build-reuse.md`](decision-plan-build-reuse.md)：F08／F09 已对齐代码；磁盘信任 OS；F15 **组装松**；F16–F18；plan＝端口图。F15 wire／A/B 仍冻结。排序权威句与 A/B 策略冻结不变。

---

## 设计闭合（2026-11-16）

Goal 压力测试已确认（[`00-goal.md`](../00-goal.md) §设计期确认）；业界借/不借已对位（[`research/goal-industry-alignment.md`](../research/goal-industry-alignment.md)）。**本轮不改排序权威句**——闭合结论如下。

### 产品叙事（一句话）

轻量单机工作系统实验环境：append-only 链为唯一真相，视图 `V = fold(chain)` 纯派生，操作权限＝`can(op, V)`；用来自由构建与比较工作方式，而不是又一个 Agent Framework。

### 三层结构

Event store → Projection → Command path 仍成立（机制在 [`contract.md`](../contract.md)）。回测单位＝stored event；唯一自造＝`denial` + `can(op,V)`；**不起 `world` 名**。

### 下一刀（演进）

| 时点 | 能力 | 状态 |
|---|---|---|
| 设计闭合时 | F06 只读投影；冷启动续跑 | **已交付** 2026-11-16 |
| 随后 | F07 可复原 / 不可比 | **已交付** 2026-11-16 |
| 接缝形状表（设计） | [`seam-three-blocks.md`](seam-three-blocks.md) | **已交付** 2026-11-16 |
| CAS / objects-grep / tool_map / 影子增量 | ROADMAP 原「排期中」 | **已交付** 2026-11-16 |
| **现在** | F09 写路径挂载已交付；完整 `can(op,V)`／plan 端口图／D1 仍见决策计划 | — |

闸门：`S5 → S10` 不变——投影验收已过，分叉**可**排期但本轮不做；A/B 另需接缝 **实现级**「连续不破」（设计稿已给判据，未跑验收）。

### STOP 面（继续「不排期不预留」）

与上文 T3 表一致：渲染 / A/B（接缝实现验收未过）/ CNL·形式化·task wire / 多设备。

### 面边界（本轮不扩不收）

FS 原语 + 外部工具重表达（T0/T0b）保持；语法 / 准入 / 事后三层口径见 [`contract.md`](../contract.md) §7。塌缩 fact、臂序列引用等未决仍只登记。

### 闭合判据自检

- [x] Goal / Non-goals 无悬空矛盾（已确认、无改写）
- [x] 下一顺位有唯一可证伪验收（现为 F07 缺失清单）
- [x] 参考借/不借表已写清
- [x] 触及的未决显式仍登记（不偷决）

进度见 [`../ROADMAP.md`](../../ROADMAP.md)；BUILD/REUSE 见 [`features.md`](features.md) §2.5。
