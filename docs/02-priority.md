# 功能优先级

2026-11-16。**功能排序的唯一权威。** 目标 [`00-goal`](00-goal.md) · 判据 [`12-evaluation`](detail/12-evaluation-criteria.md) · 决定 [`adr`](adr/README.md) · 进度 [`ROADMAP`](../ROADMAP.md)。T0/T0b/设计闭合的详细论证见 [`detail/priority-rationale.md`](detail/priority-rationale.md)。

## 定位

| 层 | 定义 | 性质 |
|---|---|---|
| Event store | append-only 链 | 唯一真相；不可变不可丢 |
| Projection | `V = fold(store)` | 纯函数、可丢、可重算 |
| Command path | 写入受保护 FS+SQL 的意图路径 | 权限判定见 [`can-op-v`](detail/can-op-v.md)；可重放/diff/A/B |

即 **Event Sourcing + CQRS**：借 `fold/apply`、projection、revision、expected-version、difference 事件、读写分离；不借 CloudEvents/Aggregate/Saga/读写库分离。唯一自造＝`denial` + 权限判定。用词见 `reference-es` §0（不起 `world` 名）；observation ≠ 标准 Event，stored event ≠ 标准 Command；MCP（用户新义）＝ `CommandCompiler`；三禁只在 ADR-0017 靶心层。

Warp 不接，只留「回 `(chain, first-difference, verify matched)`，不回分数」。仍有效：A1、Feature Restraint、删除优先、单机、无渲染层、不继承 Agent Framework。可逆性是约束非目标。

## 唯一的尺子

> **可逆性优先；在此前提下 bash 能力尽量还原；目前只做 FS 相关命令。**

任一操作答不出正逆配对就**拒在入口**，不得执行后补记。可逆性只来自 `events`/`commands` 的 forward/backward 配对——FS 本身没有历史。这是 T0 的约束判据，不是系统目标。

外部工具走 **T0b**（[`02b-t0b`](detail/02b-t0b-external-tools.md)），默认过审核；`python`/`node` 受控脚本例外（先扫逃逸 API）。

## T0 / T0b（已达成）

FS 面体感对齐：真实工作脚本不改一字跑通、每步可 undo。T0b 八门工具（git/cargo/go/node/python/java/curl/start）全走准入表→影子→差异合并。F08 `admit_compiled`（不可表达＝编译失败、不写 denial）、F09 `acl` 写路径挂载已交付。详见 `detail/priority-rationale.md`。

## 当前第一顺位

排序权威句不变：**先投影，再分叉**。F06（只读投影 `reassay model`）/ F07（可复原不可比 `reassay compare`）/ 三段论接缝形状表（设计）均已交付。ROADMAP「排期中」为空——未跳过且已裁定的实现缺口清零。**完整 `can(op,V)` 接入口、plan 端口图执行层、D1 仍见决策计划**，均未开工。

## T1 两臂：策略性冻结

非能力缺口，是策略选择（架构动态、厂商变更、比较对象不稳）。分叉/backtest 是 ES 原生能力，不是待补功能。**解封判据**：三段接缝（model server / context worker / CommandCompiler）能被投影 `emits/records` 完整覆盖且连续不破，且在投影冷启动验收之后。

能比：同 seed 下两段脚本 `(path,bytes)` 差异 + 两侧 verify。不能比：prompt、工具集、模型、执行时机、成本。三禁只在 ADR-0017 靶心层。

## T2 留痕 / 可逆深化

`undo`、`records/verify`、篡改检测、`copy_workspace_at` 是 T0 副产品，不单独投入；每个新动词必须自带逆元与 undo 测试。

## T3 冻结 / 未排期

| 项 | 现况 | 解封前置 |
|---|---|---|
| 分叉/backtest（S10/F12） | 投影验收已过；本轮不排期 | 等 F07 与接缝节奏 |
| A/B 两臂（T1） | 策略性冻结 | T1 判据 + 投影验收（已过其一） |
| 渲染层 | 旧层删；2026-11-16 goal 解封交付三视图桌面 | 0038 STOP 已对本目标解除 |
| Warp 兼容 | 不拉不接 | 投影验收后议 |
| model 边车 / SQL 子集 / Euler6/account/session_ops | 冻结 | 不在本刀路径 |
| 多设备/携带云端（第 4 类） | 不排期、不预留接口 | 无场景无设备（ADR-0049） |

## 文档

功能排序只在本文；ADR 是事后决定；机制真相 `contract.md`；实现基线 `features.md`。
