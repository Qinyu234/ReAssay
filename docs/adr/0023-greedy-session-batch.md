# ADR-0023 Greedy：多 session 比价 + batch/speed

状态：accepted

## 背景

依据：ADR-0020 / 0021。用户纠正：greedy **不是** `reuse ≤ 2×fresh`。正确形态是对候选 **session（含从零新开）** 各算可确定代价（含 **prefix 命中** 后的有效价），取最低；例如 session1≈1、session2≈2、新开≈1.1 → 选 session1。另：若有 **batch 优惠**，可 **batch 优先**（UI 倒计时如 5s，窗口内未凑成 batch 则降级实时发送），或 **速度优先** 立即发。

## 决定

1. **废止** 任何 `2×fresh` / 固定倍数启发式。
2. **候选集**：既有 session₁…ₙ + 「fresh」。每条含 `prefix_hit_tokens`、块集，以及 fresh 的 `baseline_tokens`（从零仍要重建的上下文，按 input 全价）。  
   有效价＝`cached×hit + input×(baseline+history+user−hit)`。例：s1 命中高≈1、s2 未命中≈2、fresh 重建≈1.1 → 选 s1。取最低且 ≤ budget；**禁止 2×fresh**。
3. **发送偏好**（model 边车）：`Speed`＝立即 realtime；`Batch`＝等待 `wait_ms`（默认 5000）争取 batch 价，超时仍按 realtime 发。偏好可配置，不做质量选优。
4. 实现落点：`crates/reassay-model` 的 `pick_session` / `plan_dispatch`；核心 `context` 单对话编译不再冒充多 session greedy。
5. 覆盖 0020§3、0021§3 中与「2×fresh / 仅 reuse-vs-fresh」冲突的句子；以本文为准。

## 后果

- 好处：与真实 cache/batch 计价同构；可测。
- 代价：需为各 session 提供/估计 prefix 命中；UI 倒计时属壳层，核心只返回 `wait_ms` 与 mode。
