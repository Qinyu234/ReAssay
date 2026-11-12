# 文档

更新 2026-11-12。活跃 Markdown ≤4096B。

## 现行方案

需求→ADR→实现。过程稿已删（git 历史）。术语消歧以 [`01-prd.md`](01-prd.md) 为准。

| 环节 | 文件 |
|---|---|
| 目标 | [`00-goal.md`](00-goal.md) |
| 需求 | [`01-prd.md`](01-prd.md) |
| 评价 | [`12-evaluation-criteria.md`](12-evaluation-criteria.md) |
| 决定 | [`adr/README.md`](adr/README.md) |
| 调研 | [`research/penguin-harness.md`](research/penguin-harness.md) |
| 执行 | [`../ROADMAP.md`](../ROADMAP.md)（**更新提案 · 排期重审**） |
| 实现 | `src/`；`crates/reassay-model` ui；`web/` Assay/Edit/Brief/Session；REUSE [`../src/REUSE.md`](../src/REUSE.md) |
| 桌面 | 0035＝Tauri **选型**；脚手架未建 |
| 质量 | `scripts/quality.ps1` |

规则：目标只在 00；评价只在 12；决定只在 ADR；排期只在 ROADMAP；删除优先。七模块（0026）≠ 运行时分区（0030–0033）。
