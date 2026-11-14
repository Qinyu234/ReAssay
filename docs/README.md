# 文档

更新 2026-11-14。活跃 Markdown ≤4096B。

**读工作只需要两份**：[`02-priority.md`](02-priority.md)（做什么、按什么顺序）与 [`00-goal.md`](00-goal.md)（为什么）。其余是判据与事后记录。

| 环节 | 文件 |
|---|---|
| 目标 | [`00-goal.md`](00-goal.md) |
| **优先级** | [`02-priority.md`](02-priority.md) · [`02b-t0b-external-tools.md`](02b-t0b-external-tools.md)（T0b） |
| 需求/术语 | [`01-prd.md`](01-prd.md) |
| FS 面 | [`03-fs-command-map.md`](03-fs-command-map.md)（哪些命令、为什么拒） |
| 工具与指令集 | [`06-tools.md`](06-tools.md)（三面、准入、影子、依赖树缓存） |
| 评价 | [`12-evaluation-criteria.md`](12-evaluation-criteria.md) |
| 实现 | [`04-implementation-notes.md`](04-implementation-notes.md) · [`04b-evidence-and-gates.md`](04b-evidence-and-gates.md)（读/plan/运行） |
| 实体 | [`05-entities.md`](05-entities.md) |
| 调研 | [`research/penguin-harness.md`](research/penguin-harness.md) · [`04c-memory-survey.md`](04c-memory-survey.md) |
| 决定（事后） | [`adr/README.md`](adr/README.md) |
| 进度 | [`../ROADMAP.md`](../ROADMAP.md) |
| 指令表（唯一数据源） | [`data/commands.json`](data/commands.json) |
| 质量 | [`../scripts/check.ps1`](../scripts/check.ps1) · [`../scripts/mutants.ps1`](../scripts/mutants.ps1) |

规则：**做什么只在 02**；目标只在 00；评价只在 12；决定只在 ADR；进度只在 ROADMAP；**指令的逐条清单只在 `data/commands.json`**（`tests/doc_code.rs` 保证它与 `FS_VERBS`/`SQL_VERBS`/`registry::TOOLS` 的并集、`parse` 三者一致）；删除优先。任何 ADR 不得越过 02 的功能排序。
