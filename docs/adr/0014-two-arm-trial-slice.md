# ADR-0014 两臂比较切片（可撤实验）

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

> **被 [0045](0045-projection-first.md) 修正（2026-11-15）**：本文「代价：不覆盖…A/B backtest」一句把分叉/backtest 排除在外 → 分叉/backtest 是 ES 原生能力，该排除是历史决定；现以 0045 为准：先投影（`reassay model`）再分叉，A/B 属策略性冻结。
> ADR 是事后决定记录，正文保持原样。

状态：accepted

## 背景

依据的需求决策：G1、G2、Non-goal 1 / 5 / 6。判定见 [`../12-evaluation-criteria.md`](../detail/12-evaluation-criteria.md)，取舍见 [`0015-build-or-reuse.md`](0015-build-or-reuse.md)，靶心见 [`0017-ab-target.md`](0017-ab-target.md)。

按 12 的默认动作「不建」，BUILD 须举证：不做两臂比较，G1 没有可比结果；不指认首个差异，比较会退化成选优，而 G1 明确拒绝选优。这两条限制在无运行物时无法被判定。

## 决定

1. 新增 `src/trial.rs` 与 CLI 子命令 `trial <left> <right>`：只读取两棵子树的世界，按路径序指认首个差异，只报告路径与两侧是否存在，不产生优劣、评分或推荐。
2. 只读、零副作用、零新依赖；世界读取复用 `FsWorkspace::snapshot()`，不写第二套遍历。
3. 本切片只读比较，不接模型、不做 UI、不建抽象层；不改指令语义与记录链（历史曾写「12 指令 / ADR-0010–0013」，那些过程 ADR 已删，以现行 `instruction`/`Engine` 为准）。
4. 本切片是 Trial and Error 的一次实验，用来检验 12 的「拒绝在入口」「构造性」是否可判定，**不构成对 `src/` 处置或执行层归属的裁定**。删除 `trial.rs` 与 CLI 对应分支即可回退。

## 后果

- 好处：G1 第一次有可运行物；实验可撤；不增加依赖面与抽象层；为后续「面单调」「跃迁可判定」提供可复用的比较原语。
- 代价：只覆盖比较，不覆盖实验过程留痕、可控条件、A/B backtest 与契约钉住；12 的六条标准中仅两条被间接检验。
- 已落地；后续 A/B 战役按 ADR-0017 执行。
