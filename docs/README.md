# 文档

更新 2026-11-12。活跃 Markdown ≤4096B。

## 现行方案

需求→ADR→实现。过程稿已删（git 历史）。

| 环节 | 文件 |
|---|---|
| 目标 | [`00-goal.md`](00-goal.md) |
| 需求 | [`01-prd.md`](01-prd.md) |
| 评价 | [`12-evaluation-criteria.md`](12-evaluation-criteria.md) |
| 决定 | [`adr/README.md`](adr/README.md) |
| 执行 | [`../ROADMAP.md`](../ROADMAP.md) |
| 实现 | `src/`（0022 拦截 bash MCP）；`crates/reassay-model`（0021） |
| 质量 | `scripts/quality.ps1`（cov / CRAP / fuzz / 变异） |

规则：目标只在 00；评价只在 12；决定只在 ADR；排期只在 ROADMAP；删除优先。
