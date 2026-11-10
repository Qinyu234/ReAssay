# ADR-0014 两臂比较切片（可撤实验）

状态：proposed

## 背景

依据的需求决策：G1（A/B Testing First）、G2（Sufficient Reversibility）、Non-goal 1（不做通用 Agent Framework）、Non-goal 5（不建 View / Workflow / Task 抽象层）、Non-goal 6（不重复实现成熟能力）。判定规则见 [`../12-evaluation-criteria.md`](../12-evaluation-criteria.md)，取舍见 [`../11-build-or-reuse.md`](../11-build-or-reuse.md)。

按 12 的默认动作「不建」，BUILD 须举证：不做两臂比较，G1 没有可比结果；不指认首个差异，比较会退化成选优，而 G1 明确拒绝选优。这两条限制在无运行物时无法被判定。

## 决定

1. 新增 `src/trial.rs` 与 CLI 子命令 `trial <left> <right>`：只读取两棵子树的世界，按路径序指认首个差异，只报告路径与两侧是否存在，不产生优劣、评分或推荐。
2. 只读、零副作用、零新依赖；世界读取复用 `FsWorkspace::snapshot()`，不写第二套遍历。
3. 不触碰现有 12 指令引擎、记录链与 `feature` 提取，不改 ADR-0010/0011/0012/0013 的任何实现；不接模型、不做 UI、不建抽象层。
4. 本切片是 Trial and Error 的一次实验，用来检验 12 的「拒绝在入口」「构造性」是否可判定，**不构成对 `src/` 处置（保留 / 降级 / 删除）或执行层归属的裁定**。删除 `trial.rs` 与 `main.rs` 的对应分支即可完全回退。

## 后果

- 好处：G1 第一次有可运行物；实验可撤；不增加依赖面与抽象层；为后续「面单调」「跃迁可判定」提供可复用的比较原语。
- 代价：只覆盖比较，不覆盖实验过程留痕、可控条件、A/B backtest 与契约钉住；12 的六条标准中仅两条被间接检验。
- 状态 `proposed`：设计评审通过前不视为正式实现；通过后改 `accepted`。
