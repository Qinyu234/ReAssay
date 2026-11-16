# 功能优先级

更新 2026-11-16。**本文是功能排序的唯一权威**。目标见 [`00-goal.md`](00-goal.md)，判据见 [`12-evaluation-criteria.md`](12-evaluation-criteria.md)，决定见 [`adr/`](adr/README.md)。进度（设计期冻结）见 [`../ROADMAP.md`](../ROADMAP.md)。

## 定位（口径，不排期）

| 层（标准名） | 定义 | 性质 |
|---|---|---|
| Event store | append-only 链 | 唯一真相；不可变、不可丢 |
| Projection | `V = fold(store)` | 纯函数、可丢、可重算 |
| Command path | 写入受保护 FS+SQL 内容的意图路径 | 权限＝`can(op, V)`；可重放 / diff / A/B / backtest |

即 **Event Sourcing + CQRS**：借 `fold/apply`、projection、revision、expected-version、difference 事件、CQRS 读写分离；不借 CloudEvents / Aggregate / Saga / 读写库分离。唯一自造＝`denial` + `can(op,V)`。用词与禁词（**不起 `world` 名**）见 [`reference-es.md`](reference-es.md) §0。

observation ≠ 标准 Event；stored event ≠ 标准 Command（同名冲突见 `reference-es` §3）。MCP（用户新义）＝ `CommandCompiler`。三禁只在 [`0017`](adr/0017-ab-target.md) 靶心层。

Warp：不拉代码、暂不接；方向只留「回 `(chain, first-difference, verify matched)`，不回分数」。仍有效：A1（拒绝在入口、面单调、构造性、从零性、试错前置、跃迁可判定）、Feature Restraint、删除优先、单机、无渲染层、不继承既有 Agent Framework。可逆性是约束不是目标。

## 唯一的尺子

> **可逆性优先；在这个前提下，bash 能力尽量还原；目前只做 FS 相关命令。**

三句有先后。任一操作若无法给出正逆配对，**拒在入口**，不得执行后再补记；可逆性不为“像 bash”让步。可逆性只来自 `events` 与 `commands` 上的 forward/backward 配对——FS 本身没有历史。

**限定**：这是 T0 的约束判据，不是系统目标；目标见 [`00-goal.md`](00-goal.md) 三层抽象。

`cargo`/`git`/`rustfmt` 这类外部工具不是 bash 内建，也不是 FS 命令；它们走 **T0b**（[`02b-t0b-external-tools.md`](02b-t0b-external-tools.md)），默认过审核，不按 FS 命令进 T0。`python`/`node` 是受控脚本例外（先静态扫描逃逸 API，见 [`04b-evidence-and-gates.md`](04b-evidence-and-gates.md)），不算 FS 命令。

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

T0 / T0b 已达成。F06 于 2026-11-16 **交付并验收**（冷启动续跑）：只读 `V = fold(store)`，字段 revision / FS+SQL 内容快照 / verbs / denials（wire 过渡字段名见代码）；砍 `plans`；不接 Engine。进度见 [`../ROADMAP.md`](../ROADMAP.md)。

## 已完成顺位：可复原 / 不可比（F07）

F07 于 2026-11-16 **交付**：`projection::compare` / `reassay compare`；缺字段 → `Incomparable(Missing[])`；完整投影 → Restorable（不论内容快照是否相等）。字节首差仍走 F13。

## 已完成顺位：三段论接缝形状表（设计）

[`seam-three-blocks.md`](seam-three-blocks.md)：model server / context worker / CommandCompiler + MCP 请求面的 `emits/records` 主表与「连续不破」可证伪判据。**设计闭合 ≠ A/B 解封**——实现级接缝验收另开刀。进度见 [`../ROADMAP.md`](../ROADMAP.md)。分叉 / backtest 投影前置已满足，**本轮仍不排期**。

## 当前第一顺位

ROADMAP「排期中」原三项已交付。拍板见 [`decision-plan-build-reuse.md`](decision-plan-build-reuse.md)：F08／F09 已对齐代码；磁盘信任 OS；F15 **组装松**；F16–F18；plan＝端口图。F15 wire／A/B 仍冻结。排序权威句与 A/B 策略冻结不变。

## T1 两臂：策略性冻结

非能力缺口，是策略选择：架构动态性过强、厂商持续极端变更、比较对象不稳定。[`0014`](adr/0014-two-arm-trial-slice.md) 把 backtest 列为「不覆盖」是历史决定；分叉 / backtest 是 ES 原生能力，不是待补功能。单机无 model 只是简化条件，扩到多 model / 多人 / 多平台只需账号管理 + 并发。

**解封判据**：三段接缝形状（model server / context worker / `MCP（用户新义）＝CommandCompiler`）能被投影的 `emits/records` 完整覆盖且连续不破；且须在投影通过冷启动续跑验收之后。

能比：同一 seed 受保护内容下两段脚本的 `(path, bytes)` 差异 + 两侧 `verify`。不能比：prompt、工具集、模型、执行时机、成本。三禁只在 [`0017`](adr/0017-ab-target.md) 靶心层。

## T2 留痕 / 可逆的深化

`undo`、`records`/`verify`、篡改检测、`copy_workspace_at` 是 T0 的副产品，不单独投入；每个新动词必须自带逆元与 `undo` 测试。可逆性是约束不是目标，不作系统定位。

## T3 冻结 / 未排期

| 项 | 现况 | 理由 / 解封前置 |
|---|---|---|
| **分叉 / backtest · [`warp-factories.md（v3 归档结论版）`](research/warp-factories.md) 的 B** | 投影验收**已过**；**本轮不排期不做** | 投影前置满足；等 F07 与接缝节奏（见 ROADMAP） |
| **A/B 两臂**（T1） | 策略性冻结，非能力缺口 | 解封前置＝T1 判据（接缝 `emits/records`）+ 投影验收（已过其一） |
| **渲染层**（UI/桌面壳/设计稿） | 旧层已删不恢复；**2026-11-16 goal 解封**按 [views.md](views.md) 交付 `desktop/` | 0038 STOP 已对本目标解除；A/B 仍冻结 |
| **Warp 兼容接入** | 不拉代码、暂不接 | 投影验收后议；只留「回 `(chain, first-difference, verify matched)`，不回分数」 |
| **model 边车** | `client`/`pricing`/`greedy` 约 1,600 行 | 未接 A/B，不在本刀路径 |
| **SQL 子集 + `reassay-sql`** | 约 1,400 行 | 与 T0 无关；解析部分是轮子 |
| **Euler6 / account / user_layout / session_ops** | — | 确定性负载与账户面，非 T0 |
| **多设备 / 携带云端开发**（第 4 类） | 不排期、**不预留接口** | 用户 2026-11-15「没有场景也没有设备」；见 [0049](adr/0049-grammar-and-proof.md) |

## 设计闭合（2026-11-16）

Goal 压力测试已确认（[`00-goal.md`](00-goal.md) §设计期确认）；业界借/不借已对位（[`research/goal-industry-alignment.md`](research/goal-industry-alignment.md)）。**本轮不改排序权威句**——闭合结论如下。

### 产品叙事（一句话）

轻量单机工作系统实验环境：append-only 链为唯一真相，视图 `V = fold(chain)` 纯派生，操作权限＝`can(op, V)`；用来自由构建与比较工作方式，而不是又一个 Agent Framework。

### 三层结构

Event store → Projection → Command path 仍成立（机制在 [`contract.md`](contract.md)）。回测单位＝stored event；唯一自造＝`denial` + `can(op,V)`；**不起 `world` 名**。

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

FS 原语 + 外部工具重表达（T0/T0b）保持；语法 / 准入 / 事后三层口径见 [`contract.md`](contract.md) §7。塌缩 fact、臂序列引用等未决仍只登记。

### 闭合判据自检

- [x] Goal / Non-goals 无悬空矛盾（已确认、无改写）
- [x] 下一顺位有唯一可证伪验收（现为 F07 缺失清单）
- [x] 参考借/不借表已写清
- [x] 触及的未决显式仍登记（不偷决）

进度见 [`../ROADMAP.md`](../ROADMAP.md)；BUILD/REUSE 见 [`features.md`](features.md) §2.5。

## 文档

功能排序只在本文；ADR 是事后决定记录，读工作不需要它们。现行机制见 [`contract.md`](contract.md)，未决与缺口见 [`open-questions.md`](open-questions.md)，文档职责分工见 [`README.md`](README.md)。
