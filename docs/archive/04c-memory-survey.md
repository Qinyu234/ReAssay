# 两家记忆架构：抓取结果（证据，不是决定）

只记录**指定来源**：Anthropic《The components of agent memory》与 OpenAI Codex 的 Memories 实现。
通用 memory 文档（Claude 的 memory tool、ChatGPT memory FAQ、DeepSeek 缓存）**不作为依据**——
它们讲的是消费端功能，不是 agent 的长期记忆机制。决定见 [`adr/0040`](../adr/0040-agent-memory.md)。

## Anthropic：components of agent memory

`https://www.anthropic.com/research/components-of-agent-memory`，页面打印 **Nov 6, 2026**
（JSON-LD `datePublished` 同日）。注意：这是 8 天前的文章，**不在「近五天」以内**；
近五天没有记忆主题的新文（sitemap 里 11-09..11-13 的条目都不是记忆）。

- 形态：memory notes（文件）＋ memory representations（wiki 形态）＋ transcript 作为
  **searchable event log**（原文图注）。
- 位置：Managed Agents 挂载一个 memory 目录；Claude Code 是 `MEMORY.md` ＋ memory 文件夹。
- 写入：由模型判断哪些值得记（"we leave that judgment up to Claude"）；另有一个离线的
  **dreaming** 回合，翻 transcript 后重写笔记。
- 读取：harness 在**每次会话开始时**把顶层记忆**主动注入**；下层按需搜索。
- 上限（原文）："It loads only the first 200 lines or 25 KB of `MEMORY.md`."
  并且"longer instruction files reduce adherence" → 注入层必须保持小。
- 版本/撤销：dreaming 重写前会以 transcript 为准核对（"The transcript gave Claude a ground truth"），
  但**没有文档化的回滚**（未验证）。
- 明确把 compaction 排除在「记忆」之外（那是替换旧轮次的摘要）。

## OpenAI Codex：Memories

`https://developers.openai.com/codex/memories`（HTML 403，取同页 `.md` 镜像＋仓库源码）。
页面本身无发布/更新日期（未验证）；仓库当前 tag `rust-v0.169.0`（2026-11-13）。

- 形态：本地记忆文件——`memory_summary.md`、`MEMORY.md`（原文称 **searchable registry**）、
  `rollout_summaries/*.md`、`skills/`、`extensions/`；底层另有 SQLite 的 `stage1_outputs`。
- 位置：Codex home，默认 `~/.codex`；v1 `memories/` 与 v2 `memories_v2/` 并存。
- 写入：**不是模型工具调用**，而是后台整理——会话 idle（默认 6h）之后、只看 10 天内的，
  每次启动最多 2 个，限速下限 25%，密钥先脱敏。唯一的直接写入口是**用户明确要求**的
  `extensions/ad_hoc/notes/`（"only when explicitly asked by the user"）。
- 读取：只把摘要**自动注入**（`MEMORY_TOOL_DEVELOPER_INSTRUCTIONS_SUMMARY_TOKEN_LIMIT = 2_500`），
  其余靠 agent 自己检索，提示词给的预算是"≤ 4–6 次搜索"。
- 上限（常量）：搜索 200 条、列举 2 000 条、单次读 20 000 tokens、合并候选 256、未使用 30 天。
- 版本/撤销：`memories.version` ＋ `dual_write` 做 v1/v2 迁移；「Delete memories」是整体重置。
  **没有逐条历史**——整理会把「一次提交的 git baseline」重置（读源码所得，未验证 vs 官方文档）。
- 另有一条 `AGENTS.md` 通道：启动前从全局 `~/.codex/AGENTS.md` 沿 root→cwd 读取并拼接，
  上限 `project_doc_max_bytes`＝32 KiB。

## 对 ADR-0040 的影响（三条）

1. **上限落在「注入」而不是「单条」。** 两家都只给小摘要自动注入（25 KB / 2 500 tokens），
   其余靠检索。我原来把 4KB 说成「单条上限」是对的但不够：真正承重的是注入预算。
   结论：两个上限都要，且注入那一层必须小到能量出「遵守度」。
2. **写入不是模型随手调用。** Anthropic 让模型判断、但另设 dreaming 离线回合；Codex 干脆把它
   挪到后台 idle 之后，且唯一实时入口要用户明说。这支持「压缩边界写、落地前给用户过一遍」。
3. **没有一家提供逐条历史。** Anthropic 靠 transcript 当 ground truth；Codex 整理时**重置**历史。
   我们那条「记忆写入＝可逆指令、旧版本留在链里」在这一点上确实不同，不是照抄能得到的。


