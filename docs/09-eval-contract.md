# 评估与统计契约（已剪除）

更新 2026-11-05。本文曾是「评估口径唯一权威」，与 00 的 CIEL 定位配套。

## 主干

2026-11-05 晚按「强硬剪枝」移除整条统计/实验链：`experiments.py`、`experiment.py`、`variants.py`、`modelwire.py`，以及 `/v1/experiments` 两条路由与前端实验面板的请求。

**产品当前只提供闭环的机制证据，不做统计选优、不给 PASS/UNDERPOWERED 结论。** 理由：00 的 MVP 唯一硬指标是闭环；统计口径 6 项未落地，把半成品层留在主干里比没有更坏。

## 实现

`/v1/experiments` 与 `/v1/experiments/variants` 已移除；`web/src/api.ts` 的两个同名函数显式 reject——不发请求、不造假空数据。闭环仍走 `POST /v1/backtests`，`Conclusion.claim` 依旧拒绝 `selection`。

## 分支细节

若恢复：四条纪律（配对成对 / world 逐字节冻结才可称因果 / 功效不足说不足 / 不显著不当结论）、三态门控、BH-FDR、seed-blocked 配对键、cluster bootstrap + scheme 声明、`scenario_completeness`、flake quarantine、backfill 清单锁定。出处：`abproof` / `agentic-trader` / `calor m5-analyze` / `vincio SwapGate` / `flux D-176` / CIEL A.2。原文见 git 历史（`d374d7b` 之前）。
