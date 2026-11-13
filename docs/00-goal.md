# 目标

更新 2026-11-13。**目标重定向**：从「实现 agent 能力」改为「工作系统实验环境」。本文是当前执行目标的唯一权威；**功能排序见 [`02-priority.md`](02-priority.md)**；取舍见 [`adr/0015-build-or-reuse.md`](adr/0015-build-or-reuse.md)，A/B 靶心见 [`adr/0017-ab-target.md`](adr/0017-ab-target.md)；术语消歧 [`01-prd.md`](01-prd.md)。

## 唯一目标

构建轻量、可控、可回溯的工作系统实验环境：使用者能自由构建、组合和比较不同的工作方式，不被既有 Agent Framework 的架构与扩展生态所限制。

## Goals

**G1 A/B Testing First**：把不同工作策略、工具组合、执行方式当作可比较的实验对象；在相同或可控条件下运行不同方案，保留实验过程与结果。

**G2 Sufficient Reversibility**：提供满足实际使用需求的历史记录、回退与重放；能检查过去的变化、恢复到适当的历史状态、在历史基础上开展新实验。够用即可，不以极致可逆为目标。

**G3 Minimal Core, Maximum Construction Freedom**：核心保持最小，非必要的业务策略与功能交给外部注册与组合；尝试不同架构、执行策略、交互方式时无需不断修改核心。

**G4 Compatibility and Controlled Extension**：优先复用成熟外部能力，同时控制系统自身的接口、依赖与扩展边界；避免扩展能力依赖不可控的上下游变化，不承担无法承担的长期兼容性维护责任。

## Non-goals

1. 不是通用 Agent Framework：不覆盖所有 Agent 场景，不以功能数量为竞争优势。
2. 不是插件生态：不以庞大的第三方插件生态为目标，不承担无法控制的上下游依赖与兼容性维护责任。
3. 初期不是企业协作平台：不以多租户、组织管理、企业级部署为首要交付目标。
4. 不是全自主 agent 平台：不以最大化自主性为目标；人的判断、控制与实验能力仍然重要。
5. 不是抽象先行：不为了概念统一提前建立 View、Workflow、Task 或其他抽象层；没有实际消费者与需求时不增加基础设施。
6. 不是功能完备：不重复实现已能可靠复用的成熟能力，除非它们无法满足系统的关键约束。

除此之外没有目标。Feature Restraint 是类似反目标的抑制规则，不增列为 Goal；其口径见 [`12-evaluation-criteria.md`](12-evaluation-criteria.md)。术语与三个 gate 见 [`01-prd.md`](01-prd.md)，功能排序见 [`02-priority.md`](02-priority.md)，执行顺序见 [`../ROADMAP.md`](../ROADMAP.md)。
