# archive/ — 只读历史区

**更新：** 2026-11-08

> **这一层只用于追溯决策来由，不作为当前依据。** 其中的观点可能已被推翻。

---

## 内容

### 2026-11-08：v0.6 路线图 + 过程产物

原在 `docs/` 根下与 `docs/testing/` 下。归档理由分两类：**已被取代**（v0.6 路线图描述的是 v2 存储、138 个 Python 契约测试、`web/` `desktop/` 在库），或**不属于判据层**（外部报告、mock、变异报告——按 `docs/README.md` 的约定，根级只留 00–09 + 索引）。

| 文件 | 是什么 | 状态 |
|---|---|---|
| [2026-11-08-roadmap-v0.6.md](2026-11-08-roadmap-v0.6.md) | 旧 `ROADMAP.md`：三个阶段、diff-first v2、单写者 actor 的引入过程 | **已被取代**，现行路线图见 [`../../ROADMAP.md`](../../ROADMAP.md) |
| [external-agent-architecture-report.md](external-agent-architecture-report.md) | 外部 Agent 架构技术报告（原 `docs/REFERENCE.md`，无日期无署名） | 参考读物，不是判据 |
| [2026-10-28-dandelion-report.md](2026-10-28-dandelion-report.md) | dandelion 框架技术报告（原 `docs/A.md`，外部产品） | 参考读物，不是判据 |
| [executor-workbench.html](executor-workbench.html) | 执行器工作台的静态 mock | 未落地，仅存档 |
| [design-space.html](design-space.html) | 早期设计空间文档页（深色、中文） | 已被 `docs/design/` 取代 |
| [2026-11-05-mutation-survivors.md](2026-11-05-mutation-survivors.md) | Python 时代的变异测试存活报告（原 `docs/testing/mutation-survivors.md`） | 随 `src/` 归档，Go 侧未重跑 |

### 2026-10-26：需求重写前的整套文档

原在 `docs/` 根下，整套移入 [2026-10-26-requirements-reset/](2026-10-26-requirements-reset/)。

**被谁取代**：新的 `docs/01-requirements.md`（撰写中）。设计与计划暂无活文件，等需求写清楚后再写。

| 文件 | 是什么 | 状态 |
|---|---|---|
| [01-requirements.md](2026-10-26-requirements-reset/01-requirements.md) | 需求（771 行，24 条判据 `H1–H4` / `R-*` / `X-*`） | 不可单独读通：用了只在设计里有定义的词 |
| [02-design.md](2026-10-26-requirements-reset/02-design.md) | 设计（1140 行）。**仍是当前代码最完整的说明** | 不再维护，但查代码行为时可参考 |
| [03-plan.md](2026-10-26-requirements-reset/03-plan.md) | 计划（407 行）。含 mutation 129 个 survivor 的分组处理计划 | 里程碑作废；mutation 数字仍有效 |
| [dsf_design.md](2026-10-26-requirements-reset/dsf_design.md) | 产品形态提案（"dsf" 视角） | 未获批准 |
| [gpt6_design.md](2026-10-26-requirements-reset/gpt6_design.md) | 产品形态提案（"gpt6" 视角，Eval 优先级更高） | 未获批准 |
| [discussion.md](2026-10-26-requirements-reset/discussion.md) | 上一轮讨论记录：已确认立场、六条修正、Q1 | 立场仍有效，形式已弃用 |

**为什么归档**：四份文档互为依赖，需求的每条实质都要跨文件才能读懂；需求里用的是设计词汇，作者也无法单独维护。详见 [`../README.md`](../README.md)。

**归档时只做了链接修复**：把六个文件的相对链接改到新位置（`../../research/` 等），内容一个字没改。

### 更早

| 文件 | 是什么 | 被谁取代 |
|---|---|---|
| [A-v0.3.md](A-v0.3.md) | 前序主文档 v0.3（原 `docs/A.md`） | [2026-10-26-requirements-reset/02-design.md](2026-10-26-requirements-reset/02-design.md)（v0.4+，现已归档） |
| [Seed.md](Seed.md) | 设计共识 v0.1 | 同上（已并入 v0.4） |
| [merged/MyAgi-design-consolidated.md](merged/MyAgi-design-consolidated.md) | 上一轮合并稿（基于 v0.1） | 同上 |
| [merge-notes.md](merge-notes.md) | **版本迁移说明**：v0.3 → v0.4 的合并范围、7 项冲突处理、字段改名记录 | — |
| [open-source-agent-research.md](open-source-agent-research.md) | 开源 Harness 对照研究（含 Big Five 推导） | v0.4 **已剔除该理论依据** |
| [constraint-first-agent-requirements.md](constraint-first-agent-requirements.md) | 运行时需求原文（v0.1 阶段） | [`../specs/constraint-first-agent.md`](../specs/constraint-first-agent.md) |
| [constraint-first-agent-design.md](constraint-first-agent-design.md) | 运行时设计原文（v0.1 阶段） | 同上 |

---

## 规则

1. **只读**，不再修改。
2. 要改观点，改活文件，不改归档。
3. 引用归档内容时，**必须说明它已被取代**。

---

## 常用追溯路径

| 想知道 | 读 |
|---|---|
| 某个决定是怎么演变来的 | [merge-notes.md](merge-notes.md) |
| 最初的设计共识 | [Seed.md](Seed.md) |
| 为什么会考虑 Big Five | [open-source-agent-research.md](open-source-agent-research.md)（**已剔除**） |
