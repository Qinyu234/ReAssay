# 文档 index

2026-11-16。**一事一处。** **读工作只需三份**：[`00-goal`](00-goal.md)（为什么）· [`02-priority`](02-priority.md) + [`ROADMAP`](../ROADMAP.md)（做什么/进度）· [`contract`](contract.md)（机制）。开发测试另需 [`features`](detail/features.md)；桌面见 [`views`](views.md)。

## 职责分化（写之前先定位落点）

| 内容类型 | 唯一落点 | 不许写进 |
|---|---|---|
| 目标/约束/Non-goals | [`00-goal`](00-goal.md) | 其它文档 |
| 功能排序 | [`02-priority`](02-priority.md) · [`02b-t0b`](detail/02b-t0b-external-tools.md) | ADR/contract/features |
| 进度/gate | [`ROADMAP`](../ROADMAP.md) | 其它文档 |
| 机制与契约 | [`contract`](contract.md) | ADR 只留决定+指针 |
| 实现基线：feature / BUILD·REUSE·STOP / 模块 / 已建对照 | [`features.md`](detail/features.md) | 排序、ADR、进度 |
| ES+CQRS 对照 / 禁词表 / 借·不借 | [`reference-es.md`](detail/reference-es.md) | `contract.md`、ADR |
| 词消歧速查 | [`01-prd.md`](detail/01-prd.md) §术语 | 上者权威 |
| 未决/缺口 | [`open-questions`](detail/open-questions.md) | ADR/contract/02 |
| BUILD/REUSE 决策计划 | [`decision-plan-build-reuse`](detail/decision-plan-build-reuse.md) | 偷决/抢排期 |
| 分语验证工具箱 | [`lang-verify-toolkit.md`](detail/lang-verify-toolkit.md) · [`min-work-scenario.md`](detail/min-work-scenario.md) | 偷实现 F15／执行器 |
| 密文/机密（NT 启发） | [`secrets-kernel.md`](detail/secrets-kernel.md) | 偷编 wire |
| 5×2 语言夹具 | [`fixtures/lang-tasks/`](../fixtures/lang-tasks/) | 混合 C ABI |
| 三段论接缝 emits/records | [`seam-three-blocks.md`](detail/seam-three-blocks.md) | 偷解冻 A/B |
| 三视图 + 桌面依据 | [`views.md`](views.md) · [`desktop`](../desktop/README.md) | UI 非链真相 |
| UI 参照 feature / 逐条核对 | [`ui-reference-features`](research/ui-reference-features.md) · [`ui-feature-audit`](research/ui-feature-audit.md) | 排期、偷决冲突项 |
| Desktop 差距盘点 | [`desktop-gap.md`](archive/desktop-gap.md) | 只盘点 |
| UI 用户偏好 | [`ui-user-preferences.md`](detail/ui-user-preferences.md) | views 只留机制 |
| 现代前端（MWG） | [`ui-modern-web.md`](detail/ui-modern-web.md) · [`skill`](../.agents/skills/modern-web-guidance/) | 用户偏好（气质）、`contract.md` |
| 决定（事后） | [`adr/README.md`](adr/README.md) | 排期、机制 |
| 评价判据 | [`12-evaluation-criteria.md`](detail/12-evaluation-criteria.md) | — |
| 实体与交互 | [`05-entities.md`](detail/05-entities.md) | — |
| 工具面/指令集 | [`06-tools.md`](detail/06-tools.md) · [`03-fs-command-map.md`](detail/03-fs-command-map.md) | — |
| 逐条指令清单（唯一数据源） | [`data/commands.json`](data/commands.json) | 任何 Markdown |
| 实现与门禁 | [`04-implementation-notes`](archive/04-implementation-notes.md) · [`04b-evidence-and-gates`](detail/04b-evidence-and-gates.md) | — |
| 调研归档（外部核实，非决定） | [`research/`](research/) · [`04c-memory-survey.md`](archive/04c-memory-survey.md)；CNL 见 [`cnl-and-formal-methods`](research/cnl-and-formal-methods.md) + [`cnl-aerospace-tradeoffs`](research/cnl-aerospace-tradeoffs.md) | `contract.md`（外部事实不写成机制）、排期 |

**规则**：① 删除优先，一事一处、其余留指针；② ADR 一篇一事，长度按「机制/对照/未决/设计稿不进 ADR」而非字节数，正文保留节号作指针；③ 历史 ADR 不重写、只加顶部标注，不越 `02` 排序；④ 分化文档不排期、不新增决定，`contract` 是机制真相、`features` 是实现基线；⑤ `tests/doc_code.rs` 保证 `data/commands.json` 与三套动词并集一致。

质量门：[`check.ps1`](../scripts/check.ps1) · [`mutants.ps1`](../scripts/mutants.ps1)。

## 权威链

决定顺序见 [`adr/README.md`](adr/README.md)；**机制唯一真相是 [`contract.md`](contract.md)**，ADR 链只表示先后与修正。
