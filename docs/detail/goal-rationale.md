# 目标：设计期压力测试记录（下沉）

从 [`../00-goal.md`](../00-goal.md)「设计期确认」拆出。本轮无改写 Goal/约束/Non-goals 正文，下列只确认仍成立；机制与排序不在本文改。

## 设计期确认（2026-11-16）

设计期从本文压力测试起步；**本轮无改写 Goal / 约束 / Non-goals 正文**——下列裁定只确认仍成立。机制与排序不在本文改。

| 条目 | 压力问题 | 裁定 |
|---|---|---|
| **唯一目标** | 是否仍是要卖/要做的那句话？ | **成立**。产品＝轻量单机实验环境；真相＝append-only；视图纯派生；权限＝`can(op,V)`；不被既有 Agent Framework 生态绑死。 |
| **G1 ↔ G3 ↔ G4** | 张力下「投影先行」是否仍是正确顺序？ | **成立**。G1 要可比对象，须先有可丢可重建的 `V`；G3 要求需求信号来自投影缺格而非想象；G4 要求扩展边界可控——三者合取 ⇒ 先投影、再分叉/A/B（排序见 [`02-priority.md`](../02-priority.md)）。G1 策略性冻结不是能力缺口。 |
| **可逆性＝约束** | 是否仍「够用即可」、不作定位？ | **成立**。不以极致可逆为目标；够用＝检查 / 回退 / 重放 / 在历史上开新实验。 |
| **Non-goals 1–6** | Framework / 插件 / 企业 / 全自主 / 抽象先行 / 功能完备 | **全部保留**。与 Feature Restraint、删除优先同向。 |
| **Non-goal 5 ↔ F15** | 「不抽象先行」与 task 注册是否冲突？ | **不改 Non-goal、不升格 F15 为 Goal**。F15 是比较单元形状（见 [`features.md`](features.md)），不解封 A/B；无消费者时不造基础设施——检查点 wire 仍在 [`open-questions.md`](open-questions.md) G 组，未决不偷建。 |
| **Non-goals 7–8** | ES+CQRS 借核 / 不借信封与 Saga 等 | **成立**。唯一自造＝`denial` + `can(op,V)`；CQRS 读写职责分离已借入（见 [`reference-es.md`](reference-es.md) §0）。 |
| **Non-goals 9–11** | 评分非定位；单机是简化条件；多设备不预留 | **成立**。三禁只在 A/B 靶心层；扩展维度不因单机写死；多设备不排期且不预留接口。 |

**本轮不新增 Goal。** 业界参考对位见 [`goal-industry-alignment.md`](../research/goal-industry-alignment.md)；设计闭合见 [`02-priority.md`](../02-priority.md)。
