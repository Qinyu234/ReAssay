# Wire 规格 v1（与语言无关）

四种请求形状、十九家厂商、以及**所有已知交互差异**。这份文件是事实标准；
任何语言的实现都是它的实现，不是它的对手。

写这份规格的原因：早期草稿是一份 TS 实现，如果先有实现再有规格，
实现里顺手做的每个决定都会变成「事实标准」——而其中大部分是偶然的。

---

## 0. 术语

- **wire**：请求/响应的一种形状。只有四种，且都在这里。
- **厂商（vendor）**：用了某种 wire、有自己的 baseUrl 和 key 的端点。
- **shim**：厂商与 wire 之间的一层差异修正。不是「另一个客户端」。
- **quirk（差异）**：一种必须处理、否则出错或质量受损的交互差异。下文 Q1–Q16。
- **Canonical 请求/回答**：内核内部唯一的形状。wire 只负责 Canonical ⇄ vendor 的翻译。

**Canonical 只保留四种 wire 的交集**：role + 纯文本段落 + 思考段落（只读，不参与下轮拼接）+ token 用量 + 停止原因 + 安全拒绝信号。
凡是不在交集里的（工具调用暂不纳入、图像、引用、服务器工具），一律**不进 Canonical**，
由各 wire 在自己的边界上丢弃或拒绝，且必须**记进 degradation 记录**（见 §6）。

---

## 1. 四种 wire 的骨架

| | `openai-chat` | `openai-responses` | `anthropic-messages` | `gemini` |
|---|---|---|---|---|
| 路径 | `POST /chat/completions` | `POST /responses` | `POST /v1/messages` | `POST /models/{m}:generateContent` |
| 模型位置 | body | body | body | **URL 路径段** |
| 鉴权 | `Authorization: Bearer` | `Authorization: Bearer` | `x-api-key`（或 Bearer） | **`x-goog-api-key`**（不要 `?key=`） |
| 版本头 | 无 | 无 | `anthropic-version: 2023-06-01` 必填 | 无 |
| system | `messages[]` 里 role=system | 顶层 `instructions` | **顶层 `system`** | 顶层 `systemInstruction.parts[].text` |
| 用户输入 | `messages[]` role=user | `input[]` `{role, content:[{type:"input_text",text}]}` | `messages[]` `{role:"user",content}` | `contents[]` `{role:"user",parts:[{text}]}` |
| role 词表 | system/user/assistant/tool | developer/user/assistant | **只有 user/assistant** | **只有 user/model** |
| 输出上限字段 | `max_tokens` 或 `max_completion_tokens`（见 Q2） | `max_output_tokens` | `max_tokens`（**必填**，Q1） | `generationConfig.maxOutputTokens` |
| 回答文本位置 | `choices[0].message.content` | `output[].content[].output_text` | `content[].type=="text"` | `candidates[0].content.parts[].text` |
| 思考块 | `message.reasoning_content`（Q5） | `output[]` 里 type=`reasoning` | `content[].type=="thinking"` | `parts[]` 且 `thought:true`（Q6） |
| 停止原因字段 | `choices[0].finish_reason` | `status` + `incomplete_details.reason` | `stop_reason` | `candidates[0].finishReason`（**全大写**） |
| 用量字段 | `usage.prompt_tokens` / `completion_tokens` | `usage.input_tokens` / `output_tokens` | `usage.input_tokens` / `output_tokens` | `usageMetadata.promptTokenCount` / `candidatesTokenCount` |
| 缓存命中 | `usage.prompt_tokens_details.cached_tokens`（Q11） | `usage.input_tokens_details.cached_tokens` | `usage.cache_read_input_tokens` | `usageMetadata.cachedContentTokenCount` |
| 流式标记 | `stream:true`，`data: [DONE]` 结尾 | SSE，事件有 `type` | SSE，**无 `[DONE]`** | `:streamGenerateContent?alt=sse` |

**规范性**：
- 实现 MUST 按上表映射；字段名不是「大概」，是逐字。
- 实现 MUST NOT 对四种 wire 做统一抽象后再分派——那正是将死掉的抽象（Q15 说明原因）。

---

## 2. 已知交互差异 Q1–Q16

每条给出：**现象 → 不处理的后果 → 处理方式 → 出处**。
标 **[硬]** 的表示不处理会直接报错；标 **[质]** 表示不报错但结果不对。

### Q1 交互模型：无状态 vs response_id **[质]**
`openai-chat`/`anthropic-messages`/`gemini` 的每次请求都带完整历史；`openai-responses`
默认按服务端保存的 `previous_response_id` 续接（`store:false` 才是无状态）。
**不处理**：内核若假设「每次都是无状态」，在 Responses 上会丢上下文；若假设有状态，在其他三家上会话会被服务端悄悄保留。
**处理**：Canonical 永远无状态。所有 wire MUST 发 `store:false`（Responses）/ 不传会话 id。这条是硬规矩，不随厂商调整。

### Q2 OpenAI 弃用 `max_tokens`，兼容厂商只认它 **[硬]**
OpenAI 新模型要 `max_completion_tokens`；DeepSeek/Kimi/Qwen/xAI/Mistral 等只认 `max_tokens`，
传错的那个字段会被**静默忽略**——不是报错，是输出被截断或不受限。
**处理**：字段名是厂商级 quirk（`maxTokensField`），不是全局常量。缺省 `max_tokens`；
`openai` 用 `max_completion_tokens`。

### Q3 Anthropic `max_tokens` 必填 **[硬]**
省略 → 400。而且 Claude 的「思考预算」**计入** `max_tokens`（见 Q7），
所以 `max_tokens` 不是输出上限，是「思考+回答」的上限。
**处理**：wire 层必须有默认值（我们取 4096）并在缺失时补；厂商侧若声明了更小的实际上限，以厂商为准。

### Q4 思考开关和强度：三家三种写法 **[硬/质]**
- OpenAI：`reasoning.effort`（`none/low/medium/high/...`）。
- Anthropic：`thinking:{type:"enabled"|"disabled", budget_tokens}`。
- Gemini：`generationConfig.thinkingConfig.includeThoughts` + `thinkingBudget`。
- DeepSeek（OpenAI 形状）：`thinking:{type:"enabled"|"disabled"}` 要放进 `extra_body`（即请求体顶层），
  外加 `reasoning_effort`；Anthropic 形状用 `reasoning.effort`；Responses 形状用 `output_config.effort`。
- DeepSeek 的 effort 映射表：`minimal→low, low→low, medium→high, high→high, xhigh→high, max→max, ultra→max`。
**处理**：Canonical 只有 `thinking: off | low | high | max` 四级；
每个 wire 各自映射，映射表写进 shim 并**随记录落盘**——重放时必须知道当时真实发出去的是什么。

### Q5 DeepSeek 思考内容必须回传，否则 400 **[硬，有条件]**
带 `tools` 的请求，后续所有轮次 MUST 完整回传上一轮的 `reasoning_content`；
不带 `tools` 时传了也会被忽略。Anthropic 同理（建议回传完整 `content` 数组，含 `thinking` 块）。
**不处理**：第二轮起 400。
**处理**：Canonical 的思考段落**不是装饰**，是必须随记录持久化的一等字段。
只要该厂商声明 `requiresReasoningOnToolTurns`，wire 就在下一轮自动拼回。

**2026-11-21 实测（deepseek-flash，不带 tools）**：把上一轮的 `reasoning_content` 整个丢掉，
只回传 `content`，多轮请求**不会** 400，正常返回。所以这条是「思考 + 工具调用」时的约束，
不是所有多轮请求的约束。带 tools 的情况本次没验——未取证，别当成既成事实。

### Q6 Gemini 的思考是 `parts[].thought=true` **[质]**
思考内容的开关是 `includeThoughts`；**不给开关就不返回思考**。
且思考内容与回答在同一个 `parts` 数组里，只靠 `thought` 字段区分。
**不处理**：会把思考当回答混进正文。
**处理**：解析时先按 `thought` 分流；`thoughtsTokenCount` 计入输出 token（Gemini 报的 `candidatesTokenCount` 不含它）。
PI 的映射是 `output = candidatesTokenCount + thoughtsTokenCount`——思考按输出计费，漏掉就少算一大截。

### Q7 Anthropic 思考与 `max_tokens`、`temperature` 冲突 **[硬]**
开思考时 `temperature` 被固定，`budget_tokens` 必须小于 `max_tokens`；
DeepSeek 更狠：思考模式下 `temperature`/`presence_penalty`/`frequency_penalty`
**不报错也不生效**，`top_p` 也因模型而异（flash 思考模式下限 0.95；v4-pro 思考模式忽略）。
**处理**：这些参数在 Canonical 里**不放**。发热度是 wire 的内部映射，且必须在 shim 里写清
「该厂商在该模式下忽略哪些参数」——否则用户调了参数以为有用。

### Q8 停止原因词表不一致，且语义不同 **[硬]**
| Canonical | openai-chat | responses | anthropic | gemini |
|---|---|---|---|---|
| `stop` | stop | status=completed | end_turn / stop_sequence | STOP |
| `length` | length | incomplete_details.reason=max_output_tokens | max_tokens | MAX_TOKENS |
| `tool_use` | tool_calls / function_call | （output 含 function_call） | tool_use | （parts 含 functionCall） |
| `refusal` | content_filter | incomplete: content_filter | refusal | SAFETY / RECITATION / PROHIBITED_CONTENT / BLOCKLIST / SPII |
| `other` | — | failed | pause_turn | OTHER |

**处理**：映射表是 wire 的一部分，逐条写死（不是 `includes("stop")` 这种模糊匹配）。

### Q9 安全拒绝是「回答」还是「错误」 **[质]**
`gemini` 的拒绝走 `finishReason` 且可能**完全没有 `content`**；`anthropic` 走 `stop_reason:"refusal"`；
OpenAI 兼容厂商五花八门（有的 200 + 空 content，有的 400，有的 200 + 审核说明）。
**处理**：Canonical 的 `refusal` 是一等停止原因，**不带也可以**——空文本 + refusal 是合法回答。
绝不能把「空回答」当成「解析失败」而重试：那会重复计费。

### Q10 鉴权头不统一，且同一家可能两种都收 **[硬]**
`anthropic` 用 `x-api-key` + 必填 `anthropic-version`；`gemini` 用 `x-goog-api-key`；
OpenRouter 的 Anthropic 形状要 `Authorization: Bearer`；DeepSeek 的 Anthropic 形状两种都收、
但**忽略 `anthropic-version`**。
**处理**：鉴权是 wire 的属性和厂商 quirk 的组合，不是全局配置。

### Q11 缓存命中字段不同，且 `input_tokens` 的含义不同 **[质]**
Anthropic 的 `input_tokens` **不含**缓存命中部分，总量 = `input + cache_read + cache_creation`；
DeepSeek 的 `cache_creation` 恒为 0；OpenAI 的 `prompt_tokens` **含**缓存命中。
**不处理**：算钱会差一个数量级。
**处理**：Canonical 用 `{ input, cache_read, cache_write, output }` 四分量并明确
「input 只是新读的，不含 read 也不含 write」；各 wire 在边界上做加减法。

**命中数有三个落点，必须都认**（照 `@earendil-works/pi-ai` 的 `parseChunkUsage`）：
`prompt_tokens_details.cached_tokens`（OpenAI / OpenRouter）、
`prompt_cache_hit_tokens`（DeepSeek，在 usage 顶层）、
`cached_tokens`（Kimi，在 usage 顶层）。只认第一个，另外两家的命中永远是 0。
写法是 `input = max(0, prompt − read − write)`：厂商字段不自洽时不要算出负数。

**2026-11-21 实测（deepseek-flash）**：同一个 `usage` 里**两套字段同时存在**——
`prompt_tokens_details.cached_tokens` 和顶层 `prompt_cache_hit_tokens` / `prompt_cache_miss_tokens`。
只认前者的话，DeepSeek 的命中会一直显示 0（「看着没命中」和「真没命中」分不开）。
现在取两者较大值。

同一轮实测了前缀缓存：1242 token 的固定前缀，第一次 `hit=0`，第二次 `hit=1024`、`input=218`。
两个结论：`input = prompt_tokens - cached` 的减法是对的；命中数落在 **1024 的整数块**上，
按消息边界算出来的匹配长度确实只是上界。

### Q12 模型目录是硬校验还是通道 **[质]**
PI 硬校验（`找不到 deepseek/deepseek-chat，可用：deepseek-flash, deepseek-v4-pro`）；
OpenRouter 等聚合商目录天天变；自建 vLLM 的模型名只在本机有意义。
**处理**：**不硬校验**。目录只做「提示」和「默认值」。理由：硬校验的代价是
新模型上线那天你用不了，而拼错模型名厂商会自己报错（且报得比我们准）。

### Q13 Anthropic 形状的厂商会**改写**模型名 **[质]**
DeepSeek 的 Anthropic 端点：`claude-opus*` → `deepseek-v4-pro`，其他 `claude*` → `deepseek-flash`，
非 `claude` 开头的未知模型名返回 400。
**不处理**：用户以为在用 Claude，实际在按 V4 Pro 计费。
**处理**：响应里回报的 `model` MUST 记进记录。它和请求里的 model 不同时，**这就是事实**，
不要用请求值覆盖响应值。

### Q14 流式形状四种，且不完整性判定靠「没收到终止事件」 **[硬]**
openai-chat 以 `data: [DONE]` 结束；anthropic 以 `message_stop` 结束且**没有** `[DONE]`；
gemini 的 SSE 两者都没有，靠 `finishReason`；responses 靠 `response.completed`。
DeepSeek 的 Anthropic 形状还可能在超时时发一个**无名 `data` 帧**装着 `{"error":{...}}` 然后断流。
**不处理**：把截断的流当完整回答——这是「假装成功」，比报错更糟。
**处理**：没收到该 wire 的终止事件 = **响应不完整**，必须落一条失败记录，不得当成正常回答。

**流里的字段差异（照 `@earendil-works/pi-ai` 1.6.0 的实现核对）**：

| | 正文在哪 | 用量在哪 |
| - | - | - |
| openai-chat | `choices[].delta.content` | 最后一帧 `usage`（要 `stream_options.include_usage`） |
| anthropic | `content_block_delta` + `delta.type=text_delta` | **分两帧**：`message_start` 给输入、`message_delta` 给输出 |
| gemini | 每帧 `candidates[].content.parts[].text`，`thought=true` 要跳过 | 每帧 `usageMetadata`，最后一帧是全量 |
| responses | 事件 `response.output_text.delta` | `response.completed` 里 `response.usage` |

anthropic 的用量必须**合并**而不是覆盖：`message_delta` 常常只带 `output_tokens`，
直接赋值会把 `input_tokens` 清成 0；但有的代理反过来只带输入。
按字段逐个覆盖，缺的不动。

gemini 走流式是**换了个动作**：`/models/{m}:generateContent` → `:streamGenerateContent?alt=sse`，
不是加一个 body 字段。

（这条与承诺 G「提交即持久」同源：记录里不能有「不知道完不完整」的状态。）

### Q15 每种 wire 有 10–15 个可选参数，各家支持子集不同 **[硬]**
`anthropic-beta` 头、`stop_sequences`、`container`、`mcp_servers`、`service_tier`、
`metadata.user_id`、`top_k`、`safety_settings`… 忽略 vs 报错各不相同
（DeepSeek：`container`/`mcp_servers`/`top_k` **忽略**，客户端工具传 `type:"custom"` **返回 422**）。
**处理**：Canonical 不暴露任何可选参数。厂商特有参数只能通过「厂商自己的扩展点」用，
且必须在 shim 里标注「该厂商忽略什么」。**通用参数表层最后必然变成一堆 `if`**——这是抽象失败的证据。

### Q16 单轮对话也会踩到的差异 **[硬]**
只发一条 user 消息、不开思考、不要工具，仍然会踩：Q1（store）、Q2（max_tokens）、
Q3（max_tokens 必填）、Q8（停止原因）、Q9（拒绝）、Q10（鉴权头）、Q11（token 含义）。
**所以 shim 不是「以后做多轮再说」的部分——它从第一条消息起就在生效。**

### Q17 前缀缓存：匹配是厂商做的，命中是厂商不保证的 **[质]**

**匹配规则统一，粒度不统一。** 全部厂商都是「从 token 0 起的精确前缀」，
中间断一处，后面全废；没有一家支持任意位置相同块复用。
但计费粒度是 token 块，不是消息：

| | 最小/粒度 | 谁标边界 | 缓存写入费 | TTL |
| - | - | - | - | - |
| OpenAI | ≥1024，命中按 128 递增（1024,1152,1280…） | 不用标 | 无 | 5–10 分钟空闲；off-peak 可到 1h |
| Anthropic | 块 ≥1024（Opus 4.x / Haiku 4.5 为 4096） | **必须标**，≤4 个 breakpoint | 5m 1.25×，1h 2× | 5m / 1h |
| DeepSeek | 以「cache prefix unit」为单位 | 不用标 | 无 | 不公布，几小时到几天 |
| Kimi | 按块，不足一块按未命中 | 不用标（implicit） | 单独计费，5m / 1h | 首次写入锁死，命中免费续期 |
| Qwen | 显式块 ≥1024；隐式 ≥1024（GLM 512） | 隐式不用标，显式必须标 | 显式 125% | 显式 5 分钟，命中重置；隐式不定期 |
| Gemini | 显式 CachedContent / 隐式 | 显式必须建 | 按存储小时计 | — |

**DeepSeek 的单位不是「最长公共前缀」。** 它在**请求输入末端**和**模型输出末端**
固化 cache prefix unit，长内容再按固定间隔切；命中要求完整匹配某个 unit。
所以 `A+B` → `A+C` 不命中，第三次 `A+D` 才可能命中 `A`——系统是那时才把 `A` 固化成 unit。

**推论**：按消息边界算出来的 `MatchLen` 是**上界**，真实命中被向下取整到块边界。
拿它做决策可以，拿它算钱不行。

**「全部命中」的来源是路由亲和，不是缓存。** OpenAI 说得最直白：请求按前 ~256 token
的哈希路由到某台推理机，两台机器不共享 KV；每台机器每个「prefix + `prompt_cache_key`」
大约 **15 RPM**，超了就分散到别的机器，**每台一次冷启动**。他们把这个参数叫 shard key。
→ 「座位」在厂商那边的真身不是配额，是**路由亲和性**。抓不到它，命中率就是掷骰子。

**可观测性只有事后。** 事前无法查询「哪些前缀是热的」，也无法手动清除
（Kimi 明确不支持；OpenAI 只能等过期）。唯一例外：Anthropic 的 cache-diagnostics beta
会回报 `cache_miss_reason`（`system_changed` / `tools_changed` …），告诉你从哪一层断的。

**失效层级：tools → system → messages**，改上层则下游全废。
改 reasoning effort / thinking 参数会废掉 messages 层——所以 effort 属于 Identity，不是调优参数。

**注意**：这里的 batch 指**并发批次**，不是厂商的 Batch API。
厂商的 Batch API 明确**不享受**缓存折扣（OpenAI、Qwen 都写了）；OpenAI 建议用 Flex 代替。

**不处理**：调度缓存。
这里根本没有决策点——路由由服务端按前缀哈希决定，「哪些前缀是热的」事前查不到，
「保留哪个 / 淘汰哪个」也没有接口。座位表那套（`go/cache` 里曾经有过，已删）
不是错，是**没有因果作用**：同一批请求无论按什么顺序发，总冷启动次数一样；
所谓「淘汰」也删不掉服务端的任何东西，只是我们自己不再发那个前缀。
唯一能影响路由的把手是 OpenAI 的 `prompt_cache_key`（把相关的请求钉在同一台机器上），
其余厂商连这个都不给。

**处理**：只做记录与度量，不假装能优化。
1. 发出前一条、返回后一条，成对；**先落盘再发**；
2. 实际命中数照实记录，**只用于看，不回馈任何决策**——回馈就是拿一个观察不到的量去修正决策；
3. 「前缀被改写」不再需要度量，因为它已经**不可能悄悄发生**：链上只有 append 与 checkout
   （fork / 切除后缀是同一个动作），路径即历史，不靠比较相似度。见 `go/core/session.go`。

---

## 3. 厂商矩阵

`quirk` 列只列默认值之外的差异。空表示「按该 wire 的默认行为」。

| vendor | wire | baseUrl | max_tokens 字段 | 鉴权 | 其他 |
|---|---|---|---|---|---|
| deepseek | openai-chat | `https://api.deepseek.com` | `max_tokens` | Bearer | Q4 `thinking` 走 body 顶层；Q5 回传 `reasoning_content`；Q7 忽略 temperature 等 |
| deepseek-anthropic | anthropic-messages | `https://api.deepseek.com/anthropic` | 可省略 | 两种都收 | Q13 模型名映射；Q14 无 `[DONE]`、可能发无名错误帧 |
| moonshot | openai-chat | `https://api.moonshot.cn/v1` | `max_tokens` | Bearer | 老行为：usage 可能在 `choice.usage` |
| moonshot-global | openai-chat | `https://api.moonshot.ai/v1` | 同上 | Bearer | |
| kimi-coding | openai-chat | `https://api.kimi.com/coding/v1` | 同上 | Bearer | 订阅端点 |
| qwen | openai-chat | `https://dashscope.aliyuncs.com/compatible-mode/v1` | `max_tokens` | Bearer | |
| qwen-intl | openai-chat | `https://dashscope-intl.aliyuncs.com/compatible-mode/v1` | 同上 | Bearer | |
| zhipu | openai-chat | `https://open.bigmodel.cn/api/paas/v4` | `max_tokens` | Bearer | |
| volcengine | openai-chat | `https://ark.cn-beijing.volces.com/api/v3` | `max_tokens` | Bearer | 模型名常是推理接入点 id |
| openai | openai-responses | `https://api.openai.com/v1` | `max_output_tokens` | Bearer | Q1 必须 `store:false` |
| anthropic | anthropic-messages | `https://api.anthropic.com` | `max_tokens` 必填 | `x-api-key` | Q3 Q7 |
| google | gemini | `https://generativelanguage.googleapis.com/v1beta` | `maxOutputTokens` | `x-goog-api-key` | Q6 |
| xai | openai-chat | `https://api.x.ai/v1` | `max_tokens` | Bearer | |
| mistral | openai-chat | `https://api.mistral.ai/v1` | `max_tokens` | Bearer | |
| openrouter | openai-chat | `https://openrouter.ai/api/v1` | `max_tokens` | Bearer | 目录随 key 变化（Q12） |
| openrouter-anthropic | anthropic-messages | `https://openrouter.ai/api` | `max_tokens` | Bearer | |
| siliconflow | openai-chat | `https://api.siliconflow.cn/v1` | `max_tokens` | Bearer | |
| groq | openai-chat | `https://api.groq.com/openai/v1` | `max_tokens` | Bearer | |
| together | openai-chat | `https://api.together.xyz/v1` | `max_tokens` | Bearer | |
| cerebras | openai-chat | `https://api.cerebras.ai/v1` | `max_tokens` | Bearer | |

---

## 4. Canonical（内部形状）

```
Request  { prompt: 文本, system?: 文本, thinking?: off|low|high|max,
           maxOutputTokens?: 整数, timeoutMs? }
Reply    { text: 文本, thinking?: 文本,
           usage: { input, cacheRead, output },     // input 不含 cacheRead
           stopReason: stop|length|tool_use|refusal|other,
           model: 厂商回报的模型名,                 // 不是请求里那个
           wireBytes: 原始响应体 }
```

规则：
1. `model` 取**响应里的值**（Q13）。
2. `refusal` 可以带空文本（Q9）。
3. 缺终止事件 = 不完整 = 抛错，不产出 Reply（Q14）。
4. Canonical 里没有 temperature/top_p/工具/图像/引用。要它们就先改这份规格。

---

## 5. 违反规格即拒绝

每条 wire 的实现 MUST 在下列情况拒绝而不是猜测：
- 响应里既没有文本也没有明确的 `refusal`（Q9）→ 拒绝，不重试。
- 响应体不是该 wire 的 JSON 形状 → 拒绝。
- 流式未收到终止事件（Q14）→ 拒绝。
- 厂商 quirk 表里标了 `ignoredParams` 而调用方传了 → 拒绝（Q7/Q15），
  避免「我调了参数它却没用」这种沉默的谎。

---

## 6. 差异必须进记录

凡是**在翻译中丢失或改写**的东西，都要落 `degradation` 记录：
被丢掉的思考块、被改写的模型名、被忽略的参数、被截断的响应。
理由是承诺 D「无旁路」的推论：**没有无声的变形**。

---

## 7. 出处

- DeepSeek 思考模式（Q4/Q5/Q7）：https://api-docs.deepseek.com/zh-cn/guides/thinking_mode/
- DeepSeek Anthropic 兼容细节（Q10/Q13/Q14/Q15）：https://api-docs.deepseek.com/zh-cn/guides/anthropic_api/
- Kimi API 概览与 Messages API（三种形状并存）：https://platform.kimi.com/docs/api/overview
- Anthropic 提示缓存与 thinking（Q3/Q7/Q11）：https://platform.claude.com/docs/en/build-with-claude/prompt-caching
- Gemini thinking（Q6）：https://ai.google.dev/gemini-api/docs/thinking
- 前缀缓存（Q17）：OpenAI https://developers.openai.com/cookbook/examples/prompt_caching_201 ；
  Anthropic 同上；DeepSeek https://api-docs.deepseek.com/guides/kv_cache/ ；
  Kimi https://platform.kimi.com/docs/guide/context-caching ；Qwen https://www.alibabacloud.com/help/en/model-studio/context-cache

**未取证的部分明确标注**：Q2 的厂商清单、"Gemini 是否另有服务端会话通道"、
Q9 里各兼容厂商的拒绝形状，来自实现经验而非本次逐条取证。
Q17 里 Anthropic 的各模型最小缓存长度（4096 / 1024 / 2048）取自二手汇总，
官方页在本次抓取时跨域跳转失败，**下次验收要人工核对一遍**。
规格里凡是未取证的，都在实现里留一条「按实测修正」的开口，而不是写成既成事实。
