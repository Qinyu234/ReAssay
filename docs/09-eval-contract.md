# 评估与统计契约（抄谁的、抄什么）

更新 2026-11-05。**「评估口径」唯一权威**，与 00 的 CIEL 定位配套。自造统计口径禁止。

## 主干

CIEL 的核心量是配对效应 $\widetilde\Gamma^{pair}$ 与可靠性权重 $w$。四条纪律，任何一条不满足不许报 PASS：

1. 配对真的成对（同 checkpoint、同任务）；
2. 世界逐字节冻结才能声称因果读数，否则只是描述性对比；
3. 功效不足就说功效不足；
4. 不显著不许当结论。

代码里的形状：配对键 `(checkpoint, task_id, seed)`；一条配对 = factual + intervention + $w$；重采样 `paired(cluster=True)` 且声明 `scheme`；多重比较 BH-FDR；可复跑判定 `scenario_completeness = full/desc`；抖动 → flake quarantine；门控 `PASS / UNDERPOWERED / ERROR`。

## 实现（真值）

| 纪律 | 状态 | 落点 |
|---|---|---|
| 三态门控 | 已落地 | `experiments.Gate` / `_gate_of` / `gate()` |
| BH-FDR 校正 | 已落地 | `experiments._benjamini_hochberg` |
| 双侧 p（配对 t） | 已落地 | `_two_sided_p` |
| 配对真的成对 | 已落地 | `Pair.checkpoint`；`k` 不等直接报错 |
| 抖动 → $w$ 掉下去 | 已落地 | `_reliability` |
| 只换一个变量 | 已落地 | `variants`：当前实现叠一处改动 |
| replay 与 `do(·)` 分离 | 已落地 | `backtest.Mode.REPLAY/EXPLORE` |
| **seed-blocked 配对键** | **未落地** | 现在按 `index` 配对，`seed` 未进模型 |
| **cluster bootstrap + scheme 降级** | **未落地** | 现在用解析式 t 区间 `_mean_interval` |
| **`scenario_completeness` 声明** | **未落地** | 无「world 是否逐字节冻结」字段 |
| flake quarantine | 部分 | 判同异，但无「隔离、不许进结论」独立状态 |
| **backfill 清单锁定** | **未落地** | — |

出处：`abproof`（三态门控、seed-blocked、executor 即臂）、`agentic-trader`（`paired()` / `paired_table` / `TRIALS` 注册表 + BH）、`calor m5-analyze`（task 是簇、run 嵌套在 pair 内）、`vincio SwapGate`（只换一个变量、最差退化 slice、flake 隔离）、`flux D-176`（world byte-frozen ⇒ pure causal readout）、CIEL A.2（预先固定纳入标准）。

## 分支细节

Backfill 没有现成框架，自己实现但借两个想法：补齐清单先生成先锁定；补齐后仍样本不足报 `UNDERPOWERED` 不给 PASS。逐条引用原文与 API 签名见历史版本（git）。**把「目标」写成「已落地」是本文件最该避免的错误**——上表每个「未落地」都是真的没写。
