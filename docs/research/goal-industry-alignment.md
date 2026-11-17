# Goal ↔ 业界参考对位（设计期）

更新 2026-11-16。**参考材料，不是决定，不排期，不是我们的模块树。**  
从 [`00-goal.md`](../00-goal.md) 压力测试出发，把已有调研归档压成「守住哪条 Goal / 可借结构 / 明确不借」。现行机制见 [`../contract.md`](../contract.md)；借/不借词表见 [`../reference-es.md`](../detail/reference-es.md)；排序见 [`../02-priority.md`](../02-priority.md)。

纪律（[`../../research/README.md`](../../research/README.md)）：参考只出现在「我们从中参照了什么」，**不**出现在「我们的结构是什么」。

## 1. 对位总表

| 参考 | 证据等级 | 守住哪条 Goal / 约束 | 可借结构（只借到哪） | 明确不借 / 会破坏哪条 Non-goal |
|---|---|---|---|---|
| **Event Sourcing + CQRS**（Fowler 2005；[Microsoft Learn CQRS](https://learn.microsoft.com/en-us/azure/architecture/patterns/cqrs) / [ES](https://learn.microsoft.com/en-us/azure/architecture/patterns/event-sourcing)） | A | 唯一目标的三层结构；Non-goal 7（不自造核） | `fold/apply`、投影可丢、write model＝链、read model＝`V`、difference 事件可反转、multiple time-lines | CloudEvents / Aggregate / Saga / Process Manager / 读写库物理分离 / 消息中间件（Non-goal 8） |
| **SpiceDB ZedToken / Zanzibar Zookie** | A | 约束「可逆够用」下的起点 seal；G1 可比前提 | revision / `at_least_as_fresh` → 仓内 `tip` | 不把权限服务整仓搬进核（G3 / Non-goal 2） |
| **Warp Factories**（[`warp-factories.md`](warp-factories.md)） | A | G1 路径同构（历史 → 固定起点 → 换配置 → 比较）；精确空白合取 | 路径比较方法论；结果不可变；不回分数的方向句 | 打分 / pareto / router / self-improvement PR（Non-goal 9）；整仓代码（AGPLv3 + 专有 control plane，G4 / Non-goal 2）；投影当前**不能**当比较器 |
| **Kitaru / Shadow / Burr Rewind / Temporal**（同上归档） | A/B | G1 对照：谁占了首差、A/A、中间分叉单点 | A/A fidelity 表述；「first divergence」字面；中间点分叉存在性 | 评估层打分、从顶重跑、DAG/Activity 绑定、个人项目当依赖（Non-goal 6） |
| **主流九家 trace→dataset→scorer** | A/B | 反例：说明「不是路径比较」 | — | 整条 scorer 闭环（Non-goal 9 / Feature Restraint） |
| **PenguinHarness**（[`penguin-harness.md`](penguin-harness.md)） | A | G3 最小核；约束「拒入也入流」形状；G4 不搬第二运行时 | Trace JSONL 形状；面纯渲染契约；错误/拒绝入流；进化不动核 | Electron / TS / 整仓 SDK / 多用户 Server 当核心交付（Non-goal 1–3；第二运行时） |
| **TigerBeetle 状态哈希链**（warp 归档方法论） | A | F01 篡改检出；约束可逆下的完整性 | 逐步状态哈希、校验与评分分离 | 不把专用 DB 当真相层 |
| **0032 边界**（WAL / 快照 / sandbox / YoloFS） | A（仓内决定） | G4 可控扩展；可逆约束 | 各局部用途（运维备份、围栏） | **不可**当指令级真相（Non-goal 6 的反面举证） |
| **Pi / Cordis / mini-swe-agent**（[`../../research/README.md`](../../research/README.md)） | A（源码/文档在仓旁） | G3 构造自由；「最小形态下限」 | 接缝/契约形状；可逆副作用实例观；少到还能工作的下限 | **禁止**把其包层次拼成我们的结构（已作废先例） |
| **CNL / 形式化**（[`cnl-and-formal-methods.md`](cnl-and-formal-methods.md)） | A/B | 方向对齐 G3「可审计声明」；**未排期** | 无——只登记未决（[`../open-questions.md`](../detail/open-questions.md) I 组） | 不进机制层、不作第二真相、不算连续「CNL 率」（Non-goal 5；0038 精神） |

## 2. 对「投影先行」的参考结论

| 问题 | 参考给出的答案 | 对本仓 |
|---|---|---|
| 缺的是功能还是视图？ | Warp/Kitaru 已工程化整段重放，但仍绑 schema/评估层；无人交付「只用派生投影续跑」 | **B4 / F06 必须 BUILD**（见 [`../features.md`](../detail/features.md) §2.3） |
| 分叉是否要现在做？ | Fowler 已写 multiple time-lines；属 ES 原生 | **能力不是缺口**；顺序上仍冻结到投影验收（G1 策略 + [`0045`](../adr/0045-projection-first.md)） |
| 投影能否当比较器？ | 观察物 ≠ 判定器；比较域仍是 (path, bytes) 首差 | 借 read model 形态；**不借**「用投影代替 `first_difference`」 |

## 3. 本轮不新增的参考切口

下列在设计期**故意不扩调研面**（避免抽象先行，Non-goal 5）：

- 本地推理后端选型、CloudEvents 适配层、K8s control plane 兼容矩阵
- CNL 文法选型、TLA+/Lean 工具链落地（I/A 组未决保留）
- 多设备同步协议（Non-goal 11）

发现新一手证据且与上表冲突时：先改本文与 [`../reference-es.md`](../detail/reference-es.md)，不迁就参考库；若冲击 Goal，只允许改 [`../00-goal.md`](../00-goal.md)。

## 4. 与 BUILD/REUSE 的衔接

本文只回答「业界够不够、借到哪」。**是否自建、仓内哪几格可复用**不在本文——见 [`../features.md`](../detail/features.md) §2.5（设计闭合后的下一刀举证）。
