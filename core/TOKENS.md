# Token、TPS 与价格

> 本文定义一次模型调用的用量分类、聚合规则、吞吐计算与本地价格表。
> Provider 适配见 [`MODELSERVER.md`](MODELSERVER.md) §6；会话事件见
> [`MCP.md`](MCP.md)；界面显示见 [`UI.md`](UI.md)。

## 0 原则

1. **用量是厂商回执的规范化结果，不是估算。** 厂商没给的字段记 0，并保留原始回执摘要；
   不按字符数猜 token。
2. **缓存读、缓存写、输入、输出分开记。** 把缓存读塞进 input 会让成本与上下文长度都
   算错。
3. **`Output` 包含推理 token，`Reasoning` 是其中的信息子集。** 计费按 `Output` 一次，
   不把 `Reasoning` 再加一遍。
4. **价格是本地版本化数据，不是厂商实时报价。** 显示价格必须带表版本；表里没有的
   模型明确标「未计价」，不按 0 美元处理。
5. **重放不重复记账。** 同一次真实厂商调用只产生一条用量；回放或幂等命中不新增 token。

## 1 五个字段

```json
{
  "input": 1200,
  "cache_read": 8000,
  "cache_write": 0,
  "output": 350,
  "reasoning": 120
}
```

| 字段 | 含义 | 计费 | 备注 |
|---|---|---|---|
| `input` | 未命中缓存的输入 token | 是 | 不含 `cache_read` 与 `cache_write` |
| `cache_read` | 从厂商提示缓存读取的输入 token | 是，按缓存读单价 | 通常远低于输入单价 |
| `cache_write` | 写入厂商提示缓存的 token | 是，按缓存写单价 | 没有缓存写的厂商记 0 |
| `output` | 生成的可见输出 + 推理 token | 是，按输出单价 | 包含 `reasoning` |
| `reasoning` | 推理 token，信息字段 | 不单独计费 | 必须 `0 <= reasoning <= output` |

Provider 归一化：

| Provider / wire | 输入 | 缓存读 | 缓存写 | 输出 | 推理 |
|---|---|---|---|---|---|
| OpenAI Chat Completions | `prompt_tokens - cached_tokens` | `cached_tokens` | 0 | `completion_tokens` | `reasoning_tokens`（若有） |
| OpenAI Responses | `input_tokens - cached_tokens` | `cached_tokens` | 0 | `output_tokens` | `reasoning_tokens`（若有） |
| Anthropic Messages | `input_tokens` | `cache_read_input_tokens` | `cache_creation_input_tokens` | `output_tokens` | 0（没有独立字段） |
| Gemini generateContent | `promptTokenCount - cachedContentTokenCount` | `cachedContentTokenCount` | 0 | `candidatesTokenCount + thoughtsTokenCount` | `thoughtsTokenCount` |

**边界**：如果厂商回执里 `cached_tokens > prompt_tokens` 或出现负数，按 0 处理并带
`warning`，不把负 token 写进账本。`reasoning > output` 同样夹到 `output` 并告警。

## 2 成本

价格表按 **USD / 1M token** 存储，版本号当前为 `2025-11`：

```json
{
  "input_per_million": 2.50,
  "cache_read_per_million": 1.25,
  "cache_write_per_million": 2.50,
  "output_per_million": 10.00,
  "table_version": "2025-11"
}
```

成本：

```
input_cost       = input       / 1e6 * input_per_million
cache_read_cost  = cache_read  / 1e6 * cache_read_per_million
cache_write_cost = cache_write / 1e6 * cache_write_per_million
output_cost      = output      / 1e6 * output_per_million
total_usd        = 四项之和
```

- `reasoning` 不再乘输出单价；它已经包含在 `output` 里。
- 表里没有该 `(provider, model)`：`priced=false`，`total_usd=0`，界面显示「未计价」，
  不显示 `$0.0000`，也不猜一个相近模型的价格。
- 价格表是本地代码数据；换表要升 `table_version`，旧会话保留当时版本的字符串，不
  用新表回算旧账。
- 同一次 send 的多次模型调用（工具循环、子代理、compact 摘要）分别计价后求和。

## 3 会话聚合

一次 `send` 可能包含多轮模型调用和多个子代理。聚合规则：

1. 只累加 **assistant 事件**与 **compact 事件**上的用量；`tool` 结果事件不重复携带
   用量。
2. 最终 assistant 事件携带这次 send 的汇总用量、成本与价格表版本；中间只调用工具的
   assistant 事件记 0，避免同一 token 被加两次。
3. 子代理的用量记在子会话事件上；父 `send` 的响应与父最终 assistant 事件按
   `child`/`depth` 汇总一份，但父日志里的 `result` 事件只保存子会话 id 与结果摘要，
   不再复制子用量明细。
4. compact 的摘要调用单独记一条 compact 事件的用量与成本；它不从属于某个 assistant
   事件。
5. `cached`、`cache_write` 在事件 JSON 里分别对应 `cached`、`cache_write`；没有就是 0。

会话视图的 token 卡片显示：

```
输入 12,400 · 缓存读 80,000 · 缓存写 2,000 · 输出 3,450 · 推理 620
总计 $0.1842 · 表 2025-11
```

未计价时：

```
输入 … · 输出 …
未计价 · 模型不在 2025-11 价格表
```

## 4 TPS

时间来自模型回执：

- `ttft_ms`：首 token 延迟；
- `ms`：这次模型调用的总耗时（含出网、排队、流式接收）；
- 对话总耗时另由 send 的墙钟时间给出。

定义：

```
generation_tps = output / ((ms - ttft_ms) / 1000)
total_tps      = output / (ms / 1000)
```

约束：

- 仅当 `output > 0`、`ms > ttft_ms`、`ms > 0` 时计算；否则显示 `—`，不显示 `0.0`。
- 聚合多个模型调用时，先分别求和 `output`、`ms`、`ttft_ms`，再用同一公式：
  `generation = Σoutput / ((Σms - Σttft)/1000)`，`total = Σoutput / (Σms/1000)`。
- TPS 是吞吐指标，不是质量指标；不要跨模型、跨上下文长度直接比较。
- 子代理的 TPS 单独显示在子会话；父会话的总 TPS 包含子代理的 token 与时间，并在
  明细里标出「含子代理」。

## 5 记录位置

| 位置 | 记什么 |
|---|---|
| `modelserver` 的 `usage.jsonl` | 每次真实厂商调用的用量、模型、耗时、成本、价格版本、错误 |
| Session assistant 事件 | 这一轮汇总的 `input/cached/cache_write/output/reasoning`、`cost_usd`、`price_version`、`priced`、`ms`、`ttft_ms` |
| Session compact 事件 | 摘要调用的用量、成本、价格版本、`priced`、`ms`、`ttft_ms` |
| `send` 响应 | `usage`、`tps`、`total_tps`、`price`（含 `priced` 与 `table_version`） |
| 界面 | token 分类、成本与表版本、TPS；未计价显式标出 |

`modelserver` 的账本与 Session 事件是两本账：前者按真实厂商调用，后者按会话轮次。
两者通过 `call_id`/`trace_id` 关联，不要求行数一一对应。

## 6 不变量

| # | 不变量 |
|---|---|
| T1 | `input` 不含缓存读与缓存写，四项不重叠 |
| T2 | `0 <= reasoning <= output`；`output` 已含推理，不重复计费 |
| T3 | 未知模型 `priced=false`，绝不静默按 0 计价 |
| T4 | 回放/幂等命中不新增 token 或成本 |
| T5 | 聚合只加 assistant 与 compact 事件，tool/result 不重复加 |
| T6 | TPS 在时间窗口无效时显示 `—`，不伪造数字 |
| T7 | 价格与价格表版本一起记录；旧账不用新表回算 |
