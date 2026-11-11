# ADR-0021 Model：实验室官方 + API 平台计价与 greedy

状态：accepted

## 背景

依据：G1 / G4、ADR-0018–0020。Model server 须覆盖两类入口：① **中美主要模型实验室官方接口**；② **主要 API 平台接口**。并按 provider×API×计价做 greedy 匹配。

## 决定

1. 边车 `crates/reassay-model`；核心零依赖。
2. **目录两轴**（`pricing.rs`）  
   - `source=lab`：美（OpenAI / Anthropic / Google / xAI）+ 中（DeepSeek / DashScope·百炼·Qwen / Moonshot·Kimi / Zhipu·GLM / Volcengine·Doubao / Baidu·ERNIE / Tencent·混元 / MiniMax）。  
   - `source=platform`：OpenRouter / Azure OpenAI / SiliconFlow / Together / Fireworks。  
   - `api`：`chat.completions`（多数 OpenAI 兼容基址）/ Anthropic `messages` / Gemini `generateContent`。  
   - 计价：USD/MTok 快照→整数 centi-dollar/MTok；约 **2026-11**；漂移改表。  
   - DeepSeek：`deepseek-flash` / `deepseek-v4-pro`（endpoint 别名 `dsf`）；peak 档 + cache。  
   - 百炼：`bailian/qwen*` → DashScope compatible-mode；key=`DASHSCOPE_API_KEY` 或 `BAILIAN_API_KEY`；endpoint 别名 `bailian`。
3. **选模 greedy**：context+budget 内最低估计轮次价；`REASSAY_SOURCE` / `REGION` / `ENDPOINT` 可收窄。  
   **选 session / batch**：见 [`0023-greedy-session-batch.md`](0023-greedy-session-batch.md)（废止 2×fresh）。
4. HTTP 走表内 `base_url`+env key；Azure 仅入表。`REASSAY_REPLAY=1` 拒外发。
5. 不做质量选优。  
6. **工具面**：模型对世界的调用＝**与 MCP 同一套拦截 bash**（`echo >`/`rm`/… → 同一指令门）。不是 DSH/`dsf` 的 `tools` JSON，也不是另一套 `/reassay` 方言。形如何调 bash，指令就如何进 Engine。

## 后果

- 好处：中美官方与平台可并列比较；过滤轴清晰。
- 代价：平台价与实验室价可能双行并存；API id 以表为准。
