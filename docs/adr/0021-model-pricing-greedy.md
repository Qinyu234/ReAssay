# ADR-0021 Model：实验室官方 + API 平台计价与 greedy

状态：accepted

## 背景

G1 / G4、ADR-0018–0020。Model server 须覆盖中美实验室官方与主要 API 平台，并按 provider×API×计价 greedy 匹配。

## 决定

1. 边车 `crates/reassay-model`；核心零依赖。
2. **计价真相在 SQL**（`data/model/pricing/`），**禁止**在边车源码手写价表（实现目录：`crates/reassay-model/src/pricing/`，无单文件价表）。  
   - Schema：`provider` / `model`（含 `model_family`、`underlying_revision`、身份 `effective_from/to`）/ `price_rate`（input·output·cached·cache_write·**batch_in/out**、`processing_mode`、`period_id`、价窗 `effective_from/to`）。  
   - **只收 inference（文本 token）**；不做 OCR/TTS/embedding/生图。  
   - **公开统合数据优先**：默认同步 [AICostBudget ai-api-pricing-data](https://github.com/aicostbudget/ai-api-pricing-data)（CC BY 4.0）→ `pricing.sqlite`（`pricing-sync`）。  
   - 实质性换芯须落库：如 `deepseek-flash` 背后 `DeepSeek-V4.1-Flash-1017`，不可只留别名。  
   - 百炼等 MaaS：按 feed 导入即可；**按 key 的可见性/配额暂不考虑**。  
   - Token 估价仅作 greedy 规划用字节启发式；**不做 tokenizer 实测子系统**（账单以 provider usage 为准）。
3. **选模 greedy**：context+budget 内最低估计轮次价（含 **output**；batch 模式用 batch 列）；`REASSAY_SOURCE` / `REGION` / `ENDPOINT` 可收窄。Session/batch 会话策略见 [`0023`](0023-greedy-session-batch.md)。
4. HTTP 走 endpoint 元数据 + env key；`REASSAY_REPLAY=1` 拒外发。
5. 不做质量选优。工具面＝MCP 拦截 bash（0022）。

## 后果

- 价随 feed 漂移；本地 sqlite 可复现。手写表作废。
