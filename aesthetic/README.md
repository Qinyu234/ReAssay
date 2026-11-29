# Aesthetic · 审美

> UI 设计、交互设计、个人的审美偏好。

## 形态：判断执行图

最终产物是一张**判断执行图**（[graph](decisions/graph.md)）。文档形式尚不明确——它应是"语言描述决策、工具、案例"三者的不断结合，而非静态条目堆。

- **决策**（`decisions`）：判断如何做，语言描述的取舍规则。
- **工具**（`tools`）：执行判断的手段。
- **案例**（`cases`）：决策与工具落到实处的样本。

三者交织成图，节点是判断，边是执行。当前以 mermaid 承载（[graph](decisions/graph.md)）；mermaid 信息上限太低，最终产物转向 **n8n**，产物语言为**英文**。

## 范围

- 核心：**UI 设计**子类型（用户明确只在此有所谓）。
- 边缘：最多加上环太平洋的工业风元素结合。
- 素材：不只限于个人审美，现有审美 bench 也应吸收。

## 基础工作（进行中）

起点不是判断规则，而是对**完整网站**的定性判断，见 [审美基础工作](base-work.md)：拉取候选网站 → 逐站写"为什么好 / 为什么不好" → 与公开设计对齐 → 反刍得到偏好。

**评测单位已上移**：原"按组件目录横向对比"的方案（60 场景 + 工作台）已删除——色调、圆角、柔和、重点凸显是整站调性，拆成组件看不出来。最小判断单位是一个完整网站，判断形式是语言叙述，落在 [网站判断](cases/sites/README.md)。

<!-- AUTO:BEGIN -->
## 子目录

| 目录 | 索引 |
|---|---|
| Archive · 归档 · `archive` | [README](./archive/README.md) |
| Cases · 案例 · `cases` | [README](./cases/README.md) |
| Decisions · 决策 · `decisions` | [README](./decisions/README.md) |
| Tools · 工具 · `tools` | [README](./tools/README.md) |

## 条目

| 日期 | 标题 | 一句话 |
|---|---|---|
| 2026-11-20 | [审美基础工作](./base-work.md) | 审美基础工作四步：拉取候选网站 → 逐站写为什么好/为什么不好 → 对齐公开设计 → 反刍偏好 |
| 2026-11-20 | [判断执行图：审美的最终产物](./judgment-graph.md) | 审美最终产物是判断执行图；文档形式是语言描述决策、工具、案例的不断结合 |
| 2026-11-28 | [Destructive Update](./decisions/destructive-update.md) | Rewrite changed units wholesale instead of layering patches |
| — | [UI Design Principles](./UI.md) | Status: General design principles |
<!-- AUTO:END -->
