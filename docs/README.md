# Docs

2026-11-20。**这里是 v1 的证据库，不是现行规范。** 现行规范只有一份：[`00-intent.md`](00-intent.md)。冲突以它为准。

## 为什么还留着这些

2026-11-20 擦除了实现，只留文档。这些文档记录了 23 天里的决定、推翻、失败与口味——它们是重写时的证据，不是要维护的产品。**引用 `src/`、`desktop/`、`tests/` 的链接全部是死链，这是有意的**：代码在 git tag `pre-erase`。

## 从哪读

| 想知道 | 去哪 |
|---|---|
| 要什么、守什么承诺 | [`00-intent.md`](00-intent.md) |
| 规则明细（31 R + 17 P） | [`requirements/`](requirements/README.md) |
| 机制真相 | [`contract.md`](contract.md) |
| 决定与推翻 | [`adr/`](adr/README.md) |
| 未定的事 | [`detail/open-questions.md`](detail/open-questions.md) |
| 三视图设计 | [`views.md`](views.md) |
| 反馈 spec 表单 | [`detail/feedback-form.md`](detail/feedback-form.md) |
| 被擦除前的实现说明 | [`archive/provenance/`](archive/provenance/) |

## 四份索引（2026-11-20 生成）

对 78 篇文档做的只读提取，作为快速进入 v1 的入口：

- [`archive/extract/01-normative.md`](archive/extract/01-normative.md) —— 31 R + 17 P 逐条压缩，含重复与冲突清单
- [`archive/extract/02-adr.md`](archive/extract/02-adr.md) —— 37 个 ADR 的决定、状态、推翻链
- [`archive/extract/03-mechanism-ui.md`](archive/extract/03-mechanism-ui.md) —— 机制与界面承诺，标注「已实现 / 仅设计 / 冻结 / 含糊」
- [`archive/extract/04-positioning.md`](archive/extract/04-positioning.md) —— 定位、拒绝的路线、品味、特色候选

## 已过时的部分（明确标出）

- [`00-goal.md`](00-goal.md)：G1「A/B 优先」不再是目标。
- `views.md` 的 "Allowed ops" 列：与后来的「视图不锁功能」相冲突。
- 所有 `features/`、`detail/*` 里引用具体实现符号的地方：符号已不存在。

其余照旧，包括写错的部分——**错误也是证据**。
