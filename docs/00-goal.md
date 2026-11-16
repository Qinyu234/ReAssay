# 目标

更新 2026-11-16。本文是当前执行目标的唯一权威；**只写目标、约束与 Non-goals**。机制真相见 [`contract.md`](contract.md)，术语消歧见 [`01-prd.md`](01-prd.md)，功能排序见 [`02-priority.md`](02-priority.md)，决定见 [`adr/README.md`](adr/README.md)。进度（含代码冻结）见 [`../ROADMAP.md`](../ROADMAP.md)。

## 唯一目标

构建以 append-only 记录为唯一真相、视图纯派生、权限由 `can(op, V)` 判定的轻量单机工作系统实验环境；使用者能自由构建、组合、比较不同工作方式，不被既有 Agent Framework 的架构与扩展生态所限制。

## Goals

**G1 A/B Testing First**：把不同工作策略、工具组合、执行方式当作可比较的实验对象，在相同或可控条件下运行、保留过程与结果。**当前策略性冻结**：架构动态性过强、厂商持续极端变更，比较对象不稳定；冻结不是能力缺口。解封前置＝投影（`reassay model` 落地并通过冷启动续跑验收，见 [`0045`](adr/0045-projection-first.md)）。

**G3 Minimal Core, Maximum Construction Freedom**：核心保持最小，非必要的业务策略与功能交给外部注册与组合；尝试不同架构、执行策略、交互方式时无需不断修改核心。

**G4 Compatibility and Controlled Extension**：优先复用成熟外部能力，同时控制系统自身的接口、依赖与扩展边界；避免扩展能力依赖不可控的上下游变化，不承担无法承担的长期兼容性维护责任。

G2 已按裁定降级为约束（见下）；不新增 Goal，面单调。

## 结构（不是 Goal）

三层抽象（记录 → 视图 → 操作）是**结构，不是目标**：定义、推论、回测单位、记录形状、语法层与组件边界的唯一真相在 [`contract.md`](contract.md)；标准 ES + CQRS 对照与术语映射在 [`reference-es.md`](reference-es.md)；决定记录在 [`0045`](adr/0045-projection-first.md) / [`0048`](adr/0048-command-level-replay.md) / [`0049`](adr/0049-grammar-and-proof.md)。

一句话口径：**回测单位＝`Command`，不重新执行程序**；三层借 **Event Sourcing + CQRS** 标准内核（写侧 append 到链、读侧 `fold` 纯派生投影，见 [`reference-es.md`](reference-es.md) §0），唯一自造一格＝`denial` 入链 + `can(op,V)` 作一等投影。

## 约束（不是目标）

**可逆性（原 G2）**：提供满足实际使用需求的历史记录、回退与重放；能检查过去的变化、恢复到适当的历史状态、在历史基础上开展新实验。够用即可，不以极致可逆为目标。**「可逆性从来不是问题」——它是约束条件，不是目标。**

其余仍有效的约束：单机；无渲染层（[`0038`](adr/0038-delete-render-layer.md)）；不继承既有 Agent Framework；不引第二运行时；[`12-evaluation-criteria.md`](12-evaluation-criteria.md) 的 A1、Feature Restraint、删除优先。均不增列为 Goal。

## Non-goals

1. 不是通用 Agent Framework：不覆盖所有 Agent 场景，不以功能数量为竞争优势。
2. 不是插件生态：不以庞大的第三方插件生态为目标，不承担无法控制的上下游依赖与兼容性维护责任。
3. 初期不是企业协作平台：不以多租户、组织管理、企业级部署为首要交付目标。
4. 不是全自主 agent 平台：不以最大化自主性为目标；人的判断、控制与实验能力仍然重要。
5. 不是抽象先行：不为了概念统一提前建立 View、Workflow、Task 或其他抽象层；没有实际消费者与需求时不增加基础设施。
6. 不是功能完备：不重复实现已能可靠复用的成熟能力，除非它们无法满足系统的关键约束。
7. 不自造 ES / CQRS 内核：唯一自造一格是 `denial` 入链 + `can(op,V)` 作一等投影。
8. 不引入 CloudEvents / Aggregate / Saga / Process Manager、读写库物理分离及消息中间件。**CQRS 读写职责分离是本仓标准内核的一部分**（2026-11-15 修正，原「不引入 CQRS 双模型」已撤回；依据见 [`reference-es.md`](reference-es.md) §0）。
9. 不把评分当定位：评分是可适配层，预设只有账单与时间；三禁（禁评分 / 胜负 / 自动选优）只在 [`0017`](adr/0017-ab-target.md) 的 A/B 靶心层。
10. 不因单机简化条件而把多 model / 多人 / 多平台当范围外：单机无 model 只是当前简化条件，扩展只需账号管理 + 并发。
11. 不做多设备 / 携带云端开发：用户 2026-11-15 明确「没有场景也没有设备」；不排期，且**不预留接口**（预留即造一份静态稿式真相，正是 `0038` 删掉的东西）。三类工作流的划分见 [`contract.md`](contract.md) §8。

除此之外没有目标。Feature Restraint 是类似反目标的抑制规则，不增列为 Goal；其口径见 [`12-evaluation-criteria.md`](12-evaluation-criteria.md)。未决与缺口见 [`open-questions.md`](open-questions.md)，进度见 [`../ROADMAP.md`](../ROADMAP.md)。

## 设计期确认（2026-11-16）

设计期从本文压力测试起步；**本轮无改写 Goal / 约束 / Non-goals 正文**——下列裁定只确认仍成立。机制与排序不在本文改。

| 条目 | 压力问题 | 裁定 |
|---|---|---|
| **唯一目标** | 是否仍是要卖/要做的那句话？ | **成立**。产品＝轻量单机实验环境；真相＝append-only；视图纯派生；权限＝`can(op,V)`；不被既有 Agent Framework 生态绑死。 |
| **G1 ↔ G3 ↔ G4** | 张力下「投影先行」是否仍是正确顺序？ | **成立**。G1 要可比对象，须先有可丢可重建的 `V`；G3 要求需求信号来自投影缺格而非想象；G4 要求扩展边界可控——三者合取 ⇒ 先投影、再分叉/A/B（排序见 [`02-priority.md`](02-priority.md)）。G1 策略性冻结不是能力缺口。 |
| **可逆性＝约束** | 是否仍「够用即可」、不作定位？ | **成立**。不以极致可逆为目标；够用＝检查 / 回退 / 重放 / 在历史上开新实验。 |
| **Non-goals 1–6** | Framework / 插件 / 企业 / 全自主 / 抽象先行 / 功能完备 | **全部保留**。与 Feature Restraint、删除优先同向。 |
| **Non-goal 5 ↔ F15** | 「不抽象先行」与 task 注册是否冲突？ | **不改 Non-goal、不升格 F15 为 Goal**。F15 是比较单元形状（见 [`features.md`](features.md)），不解封 A/B；无消费者时不造基础设施——检查点 wire 仍在 [`open-questions.md`](open-questions.md) G 组，未决不偷建。 |
| **Non-goals 7–8** | ES+CQRS 借核 / 不借信封与 Saga 等 | **成立**。唯一自造＝`denial` + `can(op,V)`；CQRS 读写职责分离已借入（见 [`reference-es.md`](reference-es.md) §0）。 |
| **Non-goals 9–11** | 评分非定位；单机是简化条件；多设备不预留 | **成立**。三禁只在 A/B 靶心层；扩展维度不因单机写死；多设备不排期且不预留接口。 |

**本轮不新增 Goal。** 业界参考对位见 [`research/goal-industry-alignment.md`](research/goal-industry-alignment.md)；设计闭合见 [`02-priority.md`](02-priority.md)。
