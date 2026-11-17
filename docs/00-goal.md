# 目标

2026-11-16。**执行目标的唯一权威；只写目标/约束/Non-goals。** 机制 [`contract`](contract.md) · 排序 [`02-priority`](02-priority.md) · 决定 [`adr`](adr/README.md) · 进度 [`ROADMAP`](../ROADMAP.md)。

## 唯一目标

构建以 append-only 记录为唯一真相、视图纯派生、权限判定见 [`can(op,V)`](detail/can-op-v.md) 的轻量单机工作系统实验环境；使用者自由构建、组合、比较工作方式，不被既有 Agent Framework 生态限制。

## Goals

**G1 A/B Testing First**：策略/工具/执行方式当可比较实验对象，可控条件下运行并留过程结果。**当前策略性冻结**（架构动态、厂商变更、比较对象不稳；非能力缺口）。解封前置＝投影验收（[`0045`](adr/0045-projection-first.md)）。

**G3 Minimal Core, Maximum Construction Freedom**：核心最小，业务策略/功能交给外部注册组合；换架构/执行/交互无需改核心。

**G4 Compatibility and Controlled Extension**：优先复用成熟外部能力，控制自身接口/依赖/扩展边界；不依赖不可控上下游，不承担长期兼容维护。

G2 已按裁定降级为约束（见下）；不新增 Goal，面单调。

## 结构（不是 Goal）

三层抽象（Event store → Projection → Command path）是**结构非目标**：机制见 [`contract`](contract.md)，用词见 `reference-es`，决定见 ADR-0045/0048/0049。

口径：回测单位＝stored event（≠标准 Command），不重跑程序；内核借 ES+CQRS（写 append / 读 fold）；唯一自造＝`denial` + 权限判定（见 `can-op-v`）；受保护内容不起 `world` 名＝gitignore 形 FS+SQL。

## 约束（不是目标）

**可逆性（原 G2）**：历史/回退/重放够用即可，不追求极致。**它是约束，不是目标。**

其余约束：单机；无渲染层（0038）；不继承 Agent Framework；不引第二运行时；A1 / Feature Restraint / 删除优先（详见 `12-evaluation-criteria`）。均不增列为 Goal。

## Non-goals

1. 不是通用 Agent Framework：不覆盖所有场景，不以功能数量竞争。
2. 不是插件生态：不追求第三方生态，不承担不可控依赖维护。
3. 初期不是企业协作平台：不以多租户/组织管理/企业部署为首要目标。
4. 不是全自主 agent 平台：人的判断、控制与实验能力仍重要。
5. 不是抽象先行：不为概念统一提前建 View/Workflow/Task；无消费者不加基础设施。
6. 不是功能完备：不重复实现可复用的成熟能力。
7. 不自造 ES/CQRS 内核：唯一自造＝`denial` 入链 + 权限判定投影（`can-op-v`）。
8. 不引入 CloudEvents/Aggregate/Saga/Process Manager、读写库物理分离、消息中间件。**CQRS 读写职责分离是本仓标准内核**（原「不借 CQRS 双模型」已撤回，见 `reference-es` §0）。
9. 评分非定位：只是可适配层（预设账单与时间）；三禁只在 ADR-0017 的 A/B 靶心层。
10. 单机无 model 只是当前简化条件，多 model/多人/多平台不在范围外；扩展只需账号管理+并发。
11. 不做多设备/携带云端（无场景无设备）：不排期、**不预留接口**（预留即静态稿式真相）。工作流划分见 `contract` §8。

除此之外没有目标。Feature Restraint 是抑制规则非 Goal（详见 `12-evaluation-criteria`）；未决见 `open-questions`，进度见 `ROADMAP`。

## 设计期确认

压力测试记录下沉至 [`detail/goal-rationale.md`](detail/goal-rationale.md)：唯一目标 / G1-G3-G4 张力 / 可逆性约束 / Non-goals 全部确认仍成立，本轮不新增 Goal。业界对位 [`research/goal-industry-alignment.md`](research/goal-industry-alignment.md)。
