# 功能优先级

更新 2026-11-16。**本文是功能排序的唯一权威**。目标见 [`00-goal.md`](00-goal.md)，判据见 [`12-evaluation-criteria.md`](12-evaluation-criteria.md)，决定见 [`adr/`](adr/README.md)。进度（设计期冻结）见 [`../ROADMAP.md`](../ROADMAP.md)。

## 定位（口径，不排期）

| 层 | 定义 | 性质 |
|---|---|---|
| 记录 | append-only 链 | 唯一真相；不可变、不可丢 |
| 视图 | `V = fold(chain)` | 纯函数、可丢、可重算 |
| 操作 | 唯一能改世界的东西 | 权限＝`can(op, V)`，非组件静态属性；可重放 / diff / A/B / backtest |

三层即 **Event Sourcing + CQRS** 标准内核，不自造：借 `fold/apply`、projection 可丢、`tip`＝revision、expected-version 乐观并发、difference 形式事件，以及 CQRS 的读写职责分离（写侧 append、读侧纯派生投影、三视图＝多个 read model）；不借 CloudEvents / Aggregate / Saga / 读写库物理分离。唯一自造一格＝`denial` 入链 + `can(op,V)` 作一等投影；[`0044`](adr/0044-registration-is-a-role.md) 的 `Role`/`Rights` 退化为入口身份检查。分叉 / backtest 是 ES 原生能力（Fowler 2005 multiple time-lines、2017 hypothetical events），[`0014`](adr/0014-two-arm-trial-slice.md) 排除它＝放弃范式自带能力。原「不借 CQRS 双模型（单机不需要）」已撤回，依据见 [`reference-es.md`](reference-es.md) §0。

术语只借结构不借名词：仓内 `event`＝**有界观察**（记录「读到了什么」，只作重放输入替身、不构成世界真相；`EventKind` 四类混装待拆，见 [`0047`](adr/0047-equivalence-and-observation.md)），≠标准 ES Event＝已发生事实；`instruction` 与 `Command` 是同一物两面，≈标准 Event + 显式逆元；MCP（用户新义：从模型返回后处理出 session、指令等）＝仓内既有词 `CommandCompiler`；请求 / 工具面另称「MCP 请求面」。三段论＝model server / context worker / MCP（用户新义）＝ `CommandCompiler`，PI 可能参考。评分＝可适配层，预设只有账单与时间；三禁只在 [`0017`](adr/0017-ab-target.md) 的 A/B 靶心层，不是系统定位。

Warp：不拉代码、暂不接；方向只留「回 `(chain, first-difference, verify matched)`，不回分数」。仍有效：A1（拒绝在入口、面单调、构造性、从零性、试错前置、跃迁可判定）、Feature Restraint、删除优先、单机、无渲染层、不继承既有 Agent Framework。可逆性是约束不是目标。

## 唯一的尺子

> **可逆性优先；在这个前提下，bash 能力尽量还原；目前只做 FS 相关命令。**

三句有先后。任一操作若无法给出正逆配对，**拒在入口**，不得执行后再补记；可逆性不为“像 bash”让步。可逆性只来自 `events` 与 `commands` 上的 forward/backward 配对——FS 本身没有历史。

**限定**：这是 T0 的约束判据，不是系统目标；目标见 [`00-goal.md`](00-goal.md) 三层抽象。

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

## 当前第一顺位：投影先行（`reassay model`）

T0 / T0b 已达成。**先投影，再分叉**：它是 A/B / backtest / 分叉的共同前置，也是「无头苍蝇」的解法——需求信号来自投影里缺哪一格，而非想象。

只读、纯函数派生 `V = fold(chain)`，**不落新状态、不接 Engine**；权限本轮只输出「当前 `V` 下每个 op 可判 / 不可判」，不替换入口的 `emit_instruction` 门。人读文本树与 `--json` 同源。

| 字段 | 裁定 |
|---|---|
| `tip` | 保留；起点 seal 是 `tip`（seq + hash），不是 world 哈希（两条不同链可有同一 world） |
| `world` | 保留；须给 path + 内容可寻址，不能只给 sha 前 16 位，否则冷启动续跑挑不出那个文件 |
| `verbs` | 保留；`inverse` 依赖 `V.world` 求值 |
| `denials` | 保留；负空间是模型的一部分 |
| `plans` | **砍**：`decision` 已停写（[`04b`](04b-evidence-and-gates.md):11-16）、分解器未落地、τ/ordinal 无数据源 |
| `irreversible` | **降级**为「无逆元动词静态清单」，不宣称「已发生哪些不可撤销」 |

**验收（唯一，可证伪）＝冷启动续跑**：跑一段脚本 → 杀进程 → 只留链 → 新进程渲染 `model` → 只用投影信息继续下一步 → 最终世界与单进程跑到底逐字节相同。复用既有 `tests/replay_undo_equiv.rs` / `copy_workspace_at` / `verify`，不是从零造。

在此之前，[`warp-factories.md（v3 归档结论版）`](research/warp-factories.md) 的 B 与 A/B 解封一并冻结；三段论接缝形状表、多 model / 多人扩展排在投影之后。

## T1 两臂：策略性冻结

非能力缺口，是策略选择：架构动态性过强、厂商持续极端变更、比较对象不稳定。[`0014`](adr/0014-two-arm-trial-slice.md) 把 backtest 列为「不覆盖」是历史决定；分叉 / backtest 是 ES 原生能力，不是待补功能。单机无 model 只是简化条件，扩到多 model / 多人 / 多平台只需账号管理 + 并发。

**解封判据**：三段接缝形状（model server / context worker / `MCP（用户新义）＝CommandCompiler`）能被投影的 `emits/records` 完整覆盖且连续不破；且须在投影通过冷启动续跑验收之后。

能比：同一 seed 世界下两段脚本产生的世界差异 + 两侧 `verify`。不能比：prompt、工具集、模型、执行时机、成本。三禁只在 [`0017`](adr/0017-ab-target.md) 靶心层；评分＝可适配层，预设只有账单与时间，不是系统定位。

## T2 留痕 / 可逆的深化

`undo`、`records`/`verify`、篡改检测、`copy_workspace_at` 是 T0 的副产品，不单独投入；每个新动词必须自带逆元与 `undo` 测试。可逆性是约束不是目标，不作系统定位。

## T3 冻结：投影验收前不得推进

| 项 | 现况 | 理由 / 解封前置 |
|---|---|---|
| **分叉 / backtest · [`warp-factories.md（v3 归档结论版）`](research/warp-factories.md) 的 B**（改写 [`0014`](adr/0014-two-arm-trial-slice.md)/[`0015`](adr/0015-build-or-reuse.md)） | 冻结 | 投影落地前冻结；解封前置＝投影通过冷启动续跑验收 |
| **A/B 两臂**（T1） | 策略性冻结，非能力缺口 | 解封前置＝T1 判据 + 投影验收 |
| **渲染层**（UI/桌面壳/设计稿） | 旧层已按 [0038](adr/0038-delete-render-layer.md) 删除且舍弃；新三视图见 [0046](adr/0046-three-views.md)（设计记录，未排期） | 0038 的 STOP 条件（两臂举证）未解除；不排期 |
| **Warp 兼容接入** | 不拉代码、暂不接 | 投影验收后议；只留「回 `(chain, first-difference, verify matched)`，不回分数」 |
| **model 边车** | `client`/`pricing`/`greedy` 约 1,600 行 | 未接 A/B，不在 T0 路径 |
| **SQL 子集 + `reassay-sql`** | 约 1,400 行 | 与 T0 无关；解析部分是轮子 |
| **Euler6 / account / user_layout / session_ops** | — | 确定性负载与账户面，非 T0 |
| **多设备 / 携带云端开发**（第 4 类） | 不排期、**不预留接口** | 用户 2026-11-15「没有场景也没有设备」；见 [0049](adr/0049-grammar-and-proof.md) |

## 设计闭合（2026-11-16）

Goal 压力测试已确认（[`00-goal.md`](00-goal.md) §设计期确认）；业界借/不借已对位（[`research/goal-industry-alignment.md`](research/goal-industry-alignment.md)）。**本轮不改排序权威句**——闭合结论如下。

### 产品叙事（一句话）

轻量单机工作系统实验环境：append-only 链为唯一真相，视图 `V = fold(chain)` 纯派生，操作权限＝`can(op, V)`；用来自由构建与比较工作方式，而不是又一个 Agent Framework。

### 三层结构

记录 → 视图 → 操作仍成立（结构不是 Goal；机制在 [`contract.md`](contract.md)）。回测单位＝`Command`；唯一自造＝`denial` + `can(op,V)`。

### 下一刀（唯一）

| 项 | 闭合裁定 |
|---|---|
| **能力** | F06 只读投影（`reassay model`）；子任务 S5；承接 B4 |
| **验收** | **冷启动续跑**仍为唯一可证伪尺子（见上文「当前第一顺位」） |
| **字段** | `tip` / `world`（内容可寻址）/ `verbs` / `denials`；砍 `plans`；`irreversible` 降级为无逆元动词静态清单 |
| **边界** | 只读、不落新状态、本轮不接 Engine；人读与 `--json` 同源 |
| **闸门** | `S5 → S10` 不变；投影验收前不解封分叉 / A/B |

### STOP 面（设计期继续「不排期不预留」）

与上文 T3 表一致，再钉四条免回潮：

1. **渲染层 / 新三视图**——0038 STOP 未解除；[`views.md`](views.md) 仍是未排期设计稿，不登记为 feature。
2. **A/B · 分叉 / backtest · Warp 接入**——解封前置＝投影冷启动续跑验收（A/B 另需接缝形状）。
3. **CNL / 形式化证明 / task 检查点 wire**——留在 [`open-questions.md`](open-questions.md) A/G/I 组；不进机制、不偷建。
4. **多设备 / 携带云端**——不排期、不预留接口（Non-goal 11）。

### 面边界（本轮不扩不收）

FS 原语 + 外部工具重表达（T0/T0b）保持；语法 / 准入 / 事后三层口径见 [`contract.md`](contract.md) §7——设计闭合不改机制句。塌缩 fact、臂序列引用等未决仍只登记。

### 闭合判据自检

- [x] Goal / Non-goals 无悬空矛盾（已确认、无改写）
- [x] 下一顺位有唯一可证伪验收（冷启动续跑）
- [x] 参考借/不借表已写清
- [x] 触及的未决显式仍登记（不偷决）

**F06 已于 2026-11-16 解冻交付。** BUILD/REUSE 举证见 [`features.md`](features.md) §2.5；进度见 [`../ROADMAP.md`](../ROADMAP.md)。分叉 / A/B 仍冻结至投影验收（本刀冷启动续跑已过）。

## 文档

功能排序只在本文；ADR 是事后决定记录，读工作不需要它们。现行机制见 [`contract.md`](contract.md)，未决与缺口见 [`open-questions.md`](open-questions.md)，文档职责分工见 [`README.md`](README.md)。
