# 文档

更新 2026-11-11。

## 硬限制

**每篇活跃文档 ≤ 4096 字节。** 范围是根 `README.md`、`ROADMAP.md` 与 `docs/**/*.md`；以 `wc -c` 为准。超限即不合格：压缩、拆分或删除，不设例外。

检查命令：

```bash
find README.md ROADMAP.md docs -type f -name '*.md' -size +4096c -print
```

无输出即通过。

## 决策链与权威

采用成熟文档管理方式，但**只保留必要环节**：需求决策 → 技术决策（ADR）→ 实现。ADR 是决策记录的唯一载体；不为需求决策另建索引，不引入多层文档体系。上层是下层的权威：冲突时改下游，不改上游。

| 环节 | 载体 | 记什么 |
|---|---|---|
| 需求决策 | [`00-goal.md`](00-goal.md) 目标与 Non-goals、[`01-prd.md`](01-prd.md) 背景 / 范围 / 术语 / gate | 要什么、不要什么、为什么；供 ADR 背景段引用 |
| 技术决策 | [`adr/`](adr/README.md) | 怎么做、代价、状态；须写明所依据的需求决策 |
| 实现 | `src/` | 落地 |

旁路，不占层级：[`12`](12-evaluation-criteria.md) 是判定规则；[`../ROADMAP.md`](../ROADMAP.md) 是执行顺序与 gate 状态（非决策）；02–11 是决策的输入证据与修正记录；根 [`../README.md`](../README.md) 与本文是导航。证据被后续修正时以修正方为准（06→09、08→09、10/11→12），历史结论保留即可。

## 当前文档

| 文件 | 内容 |
|---|---|
| [`00-goal.md`](00-goal.md) | 唯一目标：工作系统实验环境（G1–G4 + 6 条 Non-goals） |
| [`01-prd.md`](01-prd.md) | 背景与 First Principles、范围、术语、三个 gate |
| [`02-stack-audit.md`](02-stack-audit.md) | 上一代 Go + htmx 审计 |
| [`03-mcp-audit.md`](03-mcp-audit.md) | MCP 实现对照，原语优先 |
| [`04-subtree.md`](04-subtree.md) | 子树方案、风险与 P0 验收 |
| [`05-feature-extraction.md`](05-feature-extraction.md) | 功能提取方案与 S0 验收 |
| [`06-overlap-audit.md`](06-overlap-audit.md) | 源码级重叠审计与三分类 |
| [`07-overlap-evidence.md`](07-overlap-evidence.md) | 上篇的一手证据与出处 |
| [`08-workplan-revision.md`](08-workplan-revision.md) | 工作计划：迁移 / 重写 / 停止 |
| [`09-prior-art.md`](09-prior-art.md) | 既有实现谱系；修正 06 / 08 |
| [`10-goal-audit.md`](10-goal-audit.md) | 目标重定向审计与张力记录 |
| [`11-build-or-reuse.md`](11-build-or-reuse.md) | build / reuse 证据索引；决定见 ADR-0015 |
| [`12-evaluation-criteria.md`](12-evaluation-criteria.md) | 评价标准：限制思考、A1 |
| [`adr/README.md`](adr/README.md) | ADR 索引与规则 |

## 当前骨架

`src/` 仍是零依赖 Rust CLI（12 指令、tombstone、`verify`），模块导航见根 [`../README.md`](../README.md)。**目标与评价标准已重定向；现有引擎停止演进，新工作只在两臂比较线上继续**，见 [`adr/0015`](adr/0015-build-or-reuse.md)。

## 规则

- 00 只写唯一目标；PRD 写背景与范围，不另立目标；评价标准只在 12。
- 决策记录只有 ADR 一种载体；新 ADR 背景段须写依据，引用口径见 [`adr/README.md`](adr/README.md)；不另建需求决策索引、不引入多层文档体系。
- PRD 与 ADR 均允许多文件；每篇仍 ≤ 4096 字节，不因分文件放宽。
- 验证纪律：每条性质都要绿测、红测、fuzz、穷举小世界与变异扫描；Kami/Coq 等形式化工具只在验证侧考虑，不进生产依赖。
- 一篇 ADR 只写一个决定，固定四段：背景、决定、后果、状态。
- 三个评审 gate 是硬门槛；设计评审必须输出 ADR；顺序与当前状态只写在 ROADMAP。
- 不写状态台账、估时、覆盖率清单和多层判据编号；排期只写顺序与依赖，不写时间。
- 没实现的东西不写成已完成。
- 新增内容先看能否放进现有文档且仍小于 4096 字节；不能才新增，并同步更新本表。
- 旧实现与旧文档只从 git 历史查；不新建归档，不把历史材料重新变回主干。
