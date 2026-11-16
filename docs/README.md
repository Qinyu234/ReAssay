# 文档

更新 2026-11-16。**按职责分化，一件事只写一处。** 设计期 / 代码冻结进度见 [`../ROADMAP.md`](../ROADMAP.md)。

## 读工作只需三份

| 想知道 | 文件 |
|---|---|
| 为什么 | [`00-goal.md`](00-goal.md) |
| 做什么、按什么顺序 | [`02-priority.md`](02-priority.md) · [`../ROADMAP.md`](../ROADMAP.md)（进度） |
| 当前机制是什么 | [`contract.md`](contract.md) |

其余是判据、参考、设计稿与事后决定，读工作不需要它们。**开发与测试另需 [`features.md`](features.md)**：feature ID 是开发任务与测试用例的共同索引。**桌面 GUI**见 [`../desktop/README.md`](../desktop/README.md)（按 [`views.md`](views.md)）。

## 职责分化（写之前先定位落点）

| 内容类型 | 唯一落点 | 不许写进 |
|---|---|---|
| 目标 / 约束 / Non-goals | [`00-goal.md`](00-goal.md) | 其它任何文档 |
| 功能排序 | [`02-priority.md`](02-priority.md) · [`02b-t0b-external-tools.md`](02b-t0b-external-tools.md)（T0b） | ADR、`contract.md`、`features.md` |
| 进度 / gate | [`../ROADMAP.md`](../ROADMAP.md) | 其它任何文档 |
| **现行机制与契约** | [`contract.md`](contract.md) | ADR（只留决定＋指针） |
| **实现基线**：feature 框架 / BUILD·REUSE·STOP / 模块与子任务 / 已建对照 | [`features.md`](features.md) | `02-priority.md`（排序）、ADR（决定）、`../ROADMAP.md`（进度） |
| 标准 ES + CQRS 对照 / **禁词表** / 标准词主栏 / 借·不借清单 | [`reference-es.md`](reference-es.md) | `contract.md`、ADR |
| 仓内词消歧（速查） | [`01-prd.md`](01-prd.md) §术语 | `reference-es.md`（权威） |
| **未决 / 缺口 / 候选需求** | [`open-questions.md`](open-questions.md) | ADR、`contract.md`、`02` |
| BUILD/REUSE 冲突与跳过（决策计划） | [`decision-plan-build-reuse.md`](decision-plan-build-reuse.md) | 偷决机制、排期抢刀 |
| **分语验证工具箱**（mut／fuzz／CRAP、lint、预编译、检查点≈性能） | [`lang-verify-toolkit.md`](lang-verify-toolkit.md) · [`min-work-scenario.md`](min-work-scenario.md) | 偷实现 F15／分语执行器 |
| **密文／机密（kernel 管理，NT 启发）** | [`secrets-kernel.md`](secrets-kernel.md) | 偷编替换物 wire；搬 Win32 SD |
| **5×2 语言夹具** | [`../fixtures/lang-tasks/`](../fixtures/lang-tasks/) | 混合 C ABI |
| 三段论接缝 `emits/records`（设计） | [`seam-three-blocks.md`](seam-three-blocks.md) | ADR、偷解冻 A/B |
| 三视图设计 + 桌面交付依据 | [`views.md`](views.md) · [`../desktop/README.md`](../desktop/README.md) | `contract.md`（UI 非链真相） |
| **Desktop 使用差距盘点** | [`desktop-gap.md`](desktop-gap.md) | 排期（只盘点） |
| **UI 用户偏好**（全仓通用：布局／色／焦点／动效） | [`ui-user-preferences.md`](ui-user-preferences.md) | `views.md`（只留视图机制）、MWG |
| **现代前端**（全仓；Modern Web Guidance） | [`ui-modern-web.md`](ui-modern-web.md) · [`.agents/skills/modern-web-guidance/`](../.agents/skills/modern-web-guidance/) | 用户偏好文档（气质）、`contract.md` |
| 决定（事后） | [`adr/README.md`](adr/README.md) | 排期、机制细节 |
| 评价判据 | [`12-evaluation-criteria.md`](12-evaluation-criteria.md) | — |
| 实体与交互 | [`05-entities.md`](05-entities.md) | — |
| 工具面 / 指令集 | [`06-tools.md`](06-tools.md) · [`03-fs-command-map.md`](03-fs-command-map.md) | — |
| 逐条指令清单（唯一数据源） | [`data/commands.json`](data/commands.json) | 任何 Markdown |
| 实现与门禁 | [`04-implementation-notes.md`](04-implementation-notes.md) · [`04b-evidence-and-gates.md`](04b-evidence-and-gates.md) | — |
| 调研归档（外部核实，非决定） | [`research/penguin-harness.md`](research/penguin-harness.md) · [`research/warp-factories.md`](research/warp-factories.md) · [`research/cnl-and-formal-methods.md`](research/cnl-and-formal-methods.md) · [`research/goal-industry-alignment.md`](research/goal-industry-alignment.md)（Goal↔参考对位，设计期） · [`04c-memory-survey.md`](04c-memory-survey.md) · [`../research/README.md`](../research/README.md) | `contract.md`（外部事实不写成机制）、`02-priority.md`（不排期） |

**规则**：

1. 删除优先；同一段事实只在唯一落点写一遍，其余位置一律改为相对路径指针。
2. ADR **一篇一事**；长度不再以字节数为规则，而以「机制 / 对照 / 未决 / 设计稿不进 ADR」为规则（原 ≤4096B 的结构权威例外条款已随分化取消）。ADR 正文保留原有节号作指针，历史引用不失效。
3. 历史 ADR 正文不重写，被修正处只加顶部标注。任何 ADR 不得越过 `02` 的功能排序。
4. 分化文档不排期、不新增决定；`contract.md` 是机制真相，`features.md` 是实现基线，二者都不是决定。
5. `tests/doc_code.rs` 保证 `data/commands.json` 与 `FS_VERBS`/`SQL_VERBS`/`registry::TOOLS` 的并集、`parse` 三者一致。

质量门禁：[`../scripts/check.ps1`](../scripts/check.ps1) · [`../scripts/mutants.ps1`](../scripts/mutants.ps1) · [`../scripts/strip_comments.py`](../scripts/strip_comments.py)。

## 权威链

决定顺序见 [`adr/README.md`](adr/README.md) §当前权威链；其中**机制细节的唯一真相是 [`contract.md`](contract.md)**，ADR 链只表示决定的先后与修正关系。
