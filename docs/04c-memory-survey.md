# 三家记忆架构：抓取结果（证据，不是决定）

2026-11 实际抓取。决定见 [`adr/0040`](adr/0040-agent-memory.md)；本文只存证据，供以后重查。

| | 存储在哪 | 写入粒度 | 读路径 | 满了怎么办 | 能撤销吗 |
|---|---|---|---|---|---|
| Anthropic | **客户端目录**（memory tool，模型自己增删改文件） | 按路径/整文件 | 工具调用；不自动注入 | API 侧 context editing 清旧 tool result（触发 100k input tokens，保留最近 3 个 tool 使用）；Code 侧摘要后重启＋保留最近 5 个文件 | 无版本；底物是调用方的文件，可自己版本化 |
| OpenAI | 服务端「保存的记忆」，与聊天历史分开 | 旧版离散条目；新版持续重写的摘要 | 急切注入 | 读时截断（Agents SDK `SessionSettings(limit=N)`） | 消费端有 version history（套餐门控）；API 无 |
| DeepSeek | **没有记忆产品**；KV 前缀缓存只是推理优化 | — | 客户端每次重发 transcript | 不截断：超长直接 400 | 不适用 |

来源：Anthropic 的 context-management 公告与 context-engineering 文章、Support 的 Claude memory 条目、
AWS Bedrock 的 Anthropic tool-use 页（唯一给出 context-editing 参数默认值的一手页）；
OpenAI 的 Agents SDK 会话文档与 memory FAQ；DeepSeek 的上下文缓存文档。

**抓不到的两处**（别把下文当已验证）：Claude 平台 API 文档（重定向环）、OpenAI API 参考（403）。
因此 `store`/向量存储/`truncation` 的具体行为标为未验证。

## 由此改掉的三个判断

1. **压缩只有两种形态**：边界摘要（Anthropic）与读时截断（OpenAI）；DeepSeek 不压缩、直接报错。
   「三家都在边界压缩」是错的——读时截断不产生新可检索物，也不破坏历史。
2. **没有一家在 API 层做事务性 undo**。唯一沾边的是 ChatGPT 消费端的 version history。
   所以「指令成对、可反演」不是复刻任何人，是差异点。
3. **只有 Anthropic 把记忆放在调用方可控的底物上**（客户端文件）。这支持「记忆住在世界」这个决定：
   可逆性由我们自己兑现，而不是向厂商讨。
