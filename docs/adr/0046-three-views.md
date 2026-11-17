# ADR-0046 三视图：Edit / Assay / Brief 与全部记录

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

状态：设计记录 → **交付中**（2026-11-16 用户 goal：桌面 GUI 按 [`../views.md`](../views.md)；[`0038`](0038-delete-render-layer.md) STOP 已对本目标解除）

**分化（2026-11-15）**：本文只保留决定摘要与边界；三视图的形状、契约、任务定义、形状冲突与现成零件全文见 [`../views.md`](../views.md)，未决见 [`../open-questions.md`](../detail/open-questions.md)。原节号保留为指针，历史引用仍然有效。

## 背景

用户 2026-11-15 提出模型协作的三个基础视图并给出 UI 参照，同时裁定「全部记录，以前的 UI 设计舍弃」。本 ADR 只记录形状与契约，不动代码、不排期。结构权威仍是 [`0045`](0045-projection-first.md)。

## 决定（摘要）

1. **旧 UI 设计不恢复**：不恢复 git `40ea10b`、不沿用 0035/0036/0037 视觉口径；三视图是全新设计，不是旧稿演化。舍弃根由是架构——旧层真相在 CSS 与设计稿里，新三视图真相只在链里。外部 UI 设计原则是**人拍板的一条 fact**，按版本注入，不得做成自动 scorer。
2. **三个视图＝三个 `fold_id`**：`V = fold(chain, fold_id)` 纯派生、可丢、可重算、不落自身状态；**UI 一律零本地真相**。差别是「消费的可复原信息子集＋允许的操作」，不是「谁在看」。
3. **「全部记录」是契约**：pipeline 域内一切可观察状态变换入链，不留 UI 本地状态；画布是 `fold(chain)` 的投影，图从不落盘；批注入链是 Edit→Assay 的数据契约；重试是新记录不是覆盖。
4. **Brief 的任务＝有 entry / end 条件的 pipeline**，n8n 节点画布表达；端口只是触发 / 结束条件，不拥有数据。

## 1–4. 形状与契约（已分化）

`../views.md` §1 旧 UI 舍弃 · §2 三视图表 · §3 全部记录契约 · §4 任务定义形状、端口含义、形状冲突与现成零件。全文见 [`../views.md`](../views.md)。

## 5. 边界不变

- [`0017`](0017-ab-target.md) 三禁仍守：不评分、不判胜负、不自动选优。Assay 的中置单列证据流（图标＋文本）自动满足；`incomparable` 是流中一等状态行，不是错误弹窗。
- [`0038`](0038-delete-render-layer.md) 第 2 条 STOP：**已对本目标解除**（2026-11-16 goal）。投影冷启动验收（F06）已过；仍不恢复旧 UI；0017 三禁仍守。
- [`0029`](0029-kernel-compilers-draft.md) 流水线三 compiler 仍在冻结组，本 ADR 不解冻。

## 未决（已分化）

四条未决（Brief 推进是否写世界、另一条臂的指令序列如何被引用为链上对象、行级 `Edit` 与视图 `Edit` 同名消歧、`Incomparable(Missing[])` 与四字段投影合并）全文见 [`../open-questions.md`](../detail/open-questions.md) §B、§D。

本 ADR 不改代码、不排期；[`../02-priority.md`](../02-priority.md) T3 冻结表仍有效。
