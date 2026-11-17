# ADR-0048 指令级回测的记录形状与塌缩原子化

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

状态：接受（设计约束；未排期实现，不改代码）

**分化（2026-11-15）**：本文只保留决定、六步验收所属关系与边界；现行机制全文见 [`../contract.md`](../contract.md) §3–§6，候选需求与验收六步见 [`../open-questions.md`](../detail/open-questions.md) §F。原节号保留为指针，历史引用仍然有效。

## 背景

2026-11-15 用户连续澄清：本仓回测单位是 `Command`，forward/backward 是指令级；本质存的是 snapshots；端口只是触发/结束条件；非确定性塌缩看成一步完成、之后当成确定性事件。本文正面陈述本仓当前口径；[`0047`](0047-equivalence-and-observation.md) 的程序级回测分析由该文顶部口径限定为「本仓不取的路径」，不重复。结构权威仍是 [`0045`](0045-projection-first.md)。

## 1. 回测单位 = Command

**决定**：`apply(c, W)` / `apply(inverse(c), W)` 在链前缀上 backward 到分叉点、forward 走另一条臂；**不重新执行程序**。backtest 与 A/B 是同一台指令级重放机，差别只在分叉点前后缀；比较域仍是 `trial::first_difference` 的 world 字节首差（`ADR-0017`），三禁不变。换配置＝换指令序列本身，故另一条臂的序列必须可引用为链上对象。全文见 [`../contract.md`](../contract.md) §3。

## 2–4. 记录形状、塌缩原子化、端口（已分化）

- §2 每步 before/after 片段快照、字节自足的价款；前像现从盘读——tip／盘一致断言已 **STOP**（信任 OS）：[`../contract.md`](../contract.md) §4、[`../open-questions.md`](../detail/open-questions.md) B2。
- §3 塌缩 fact 原子化、表面层事件、并发只保留 `seq` 全序、**分叉点必须在塌缩 fact 之后**：[`../contract.md`](../contract.md) §5。
- §4 端口＝触发 / 结束条件、连线＝控制流条件边、不拥有数据：[`../contract.md`](../contract.md) §6。

## 5. 候选真实需求：真删一条 message（已分化）

未排期、未确认。痛点、仓内 80% 已有零件、两处硬约束、「真删」的准确含义、**六步可证伪验收**、四条边界与「流程可优化」的精确含义全文见 [`../open-questions.md`](../detail/open-questions.md) §F。

## 6. 边界

不排期、不改代码。A/B 策略性冻结、[`0017`](0017-ab-target.md) 三禁、[`0038`](0038-delete-render-layer.md) STOP 均未解除；[`0045`](0045-projection-first.md) 投影冷启动续跑验收仍是解封前置。语法层 / 形式化验证 / 组件边界见 [`../contract.md`](../contract.md) §7–§8 与 [`0049`](0049-grammar-and-proof.md)。
