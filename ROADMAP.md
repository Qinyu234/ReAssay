# ROADMAP

更新 2026-11-11。权威索引 [`docs/README.md`](docs/README.md)。

## 目标

产品 agent＝compiler + model + 轻量 MCP（0022）；夹具跑 AB0（0017）。

## Gate

| gate | 状态 |
|---|---|
| 需求 | 00 / 01 / 12 |
| 设计 | 0015–0023、0025–0026 accepted；0024 rejected |
| 交付 | 夹具+AB0 / FS 上下文 / model 边车 / 拦截式 bash MCP / EPOV+七模块；sql/api Adapter 未接；无 git |

## 已交付

1–5：夹具·checkpoint·AB0 · 0020 complete · 0021 model · 0022 拦截 bash→FS · 0025/0026 EPOV+模块。

## 下一步

External Adapter：sql/api 自有方言（重放拒外发）。

## 质量

`powershell -File ./scripts/quality.ps1`：test+fuzz → llvm-cov（行≥85%）→ CRAP Risk=`C²(1-cov)³`<25 → mutate 击杀。CI：`.github/workflows/quality.yml`。

核心零依赖；删除优先。
