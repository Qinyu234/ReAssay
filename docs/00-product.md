# 产品定义（唯一权威）

更新 2026-11-05。与任何旧文档冲突时以本文件为准。

## 主干

**一句话**：做一个 event-sourced、支持 time travel 与反事实回测的 agent 运行时——让历史执行可以被 fork、换工具、重跑、归因，且数据完全可导出。

**定位**：不是 agent 框架，是给 agent 加「可回测性」的运行时层。诚实定位＝单机、文字优先、最小核心的开发者小工具；「数据主权」是能力的结果，不是产品名。

**用户**：需要验证「换工具 / 换策略会不会更好」的 agent 开发者。只想跑起来一个 agent 的人不是用户。

**价值排序**（是排序不是愿望）：① 反事实回测（差异化假设）② 可信度（不可复现显式报出，宁可说复现不了）③ 数据主权（append-only 开放格式、可导出）④ 安全边界。①②冲突时保 ① 的机制、保 ② 的诚实；③④ 任何时候不为 ① 让步。

**边界**：通用 agent 编排平台、多模态深度处理、全局虚拟时钟、大而全 tool 抽象、三套隔离视图、message 层自定义，都不做或晚做。

**MVP 唯一硬指标**：快照 → fork → 换工具 → 重跑 → diff → 归因 跑通一次。闭环不通，不加任何新功能。

**一句话风险**：滑成「日志 + 重放系统」；fork / override 一推迟就失去差异化。

**犹豫时问**：这一步是否让闭环更可信或覆盖更广？不是就停。

## 实现

| 路线 | 阶段 | 状态 |
|---|---|---|
| 1 | 只读工具替换 + replay/explore 双模式 | 已落地（`Backtest.mode` / `NotReproducible`） |
| 2 | 副作用工具 + paper world | 未做 |
| 3 | 多 seed 聚合 + 不可复现检测 + 批测量 | 未做 |
| 4 | composition 展开（`parent_call_id`） | 未做（注册面骨架已剪） |
| 5 | human call 三层优化 | 未做 |
| 6 | live shadow 校准 | 未做 |

闭环：`fork.py`（内容寻址 + manifest 引用，父线只读）、`emitter.py`（起点 0 + 相对增量）、`backtest.py`（换工具＝新版本 + 新授权 → 重跑 → diff → 归因）、`experiments.py`（配对统计）。HTTP：`POST /v1/backtests`、`/v1/experiments`。

两条不肯让步：配对必须真的成对（同 checkpoint、同任务）；`Conclusion.claim` 拒绝 `selection`——运行时只给证据，不给「该选哪个」。

## 分支细节

学术定位是 CIEL 的 checkpointed paired intervention（CHILL-Harness 附录 A.2/A.4）：checkpoint ↔ 快照 id，factual ↔ baseline 臂，paired intervention ↔ 变体臂，$w$ ↔ reliability。**是目标不是已完成**；缺口＝多 seed 聚合、$w$ 量化、配对记录导出格式。

两次裁决：归因 ≠ 选择；授权＝匹配版本 + 时间段 + 时间因果图（`no_grant` / `not_yet` / `expired` / `not_causal`）。replay（沿用父线输出、不许改）vs explore（重新取、可换工具）：replay 下任何差异即 `ReplayDivergence`，不许继续归因。原文见 git 历史。
