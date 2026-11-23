# 模型服务

> 本文是模型网关的规范：密钥、位置、用量、幂等、Provider 差异、Configuration
> 绑定。Session 事件模型见本文 §3；对外 MCP 四操作以 [`MCP.md`](MCP.md) 为准。
>
> 文件与世界在 [`FILESYSTEM.md`](FILESYSTEM.md)；HTTP 外观与 BYOK 端点在
> [`API.md`](API.md)。逐字段的厂商差异是历史研究，已归档；本文只保留当前
> 实现必须遵守的差异表。

## 0 职责

`modelserver` 是唯一出网、唯一持模型密钥的地方，但它**不是 API 转发器**。
它承担四件事：

| 职责 | 内容 | 不做什么 |
|---|---|---|
| Provider 适配 | 统一消息形状翻译成厂商 wire；流式、重试、限流、用量、错误 | 不把厂商差异泄漏给上层 |
| 能力目录过滤 | 把上层给的工具集按 Configuration 的 `components` 过滤，并报告不可用项 | 不凭空发明工具，不暴露全量工具表 |
| 输出规范化 | 把模型输出分成文本、工具调用、停止原因 | 不把自然语言直接当命令执行 |
| 绑定与记账 | 解析 Configuration id/revision/digest，记录请求回执、用量、Context 摘要 | 不编译 Context，不碰 Session 事件 |

它拥有：

| 状态 | 存在哪 | 作用域 |
|---|---|---|
| 厂商密钥 | 内存 + 本机凭据文件 | 一台机器一份 |
| 位置（seat） | 进程内信号量/分配器 | 每厂商一份 |
| 用量账本 | `<root>/usage.jsonl` | 一台机器一份 |
| 请求回执 | `<root>/requests/<sha256(id)>.json` | 一台机器一份 |
| 会话日志 | 由 `mcpserver` 编排；当前实际在 `store`（SQLite/PG） | 每个工程一份 |

它**绝不**：碰世界文件、执行命令、解析 bash、认识链。模型要改文件，只能产出
结构化 `tool_calls`；`mcpserver` 把它转给 `executor` 解析、鉴权、过可逆性门，
再由门执行。模型服务只负责「把话发出去、把回答收回来、把输出规范化、把账记上」。

### 0.1 模型输出到执行的边界

```
Session 事件 / File 读凭据 / todo / 链头
        │
        ▼
   mcpserver：Context 编译 ──▶ modelserver ──▶ 模型输出
                                                  │
                                      文本 / 工具调用 / 停止原因
                                                  │
                                                  ▼
                                  mcpserver：转发 tool_calls
                                                  │
                                                  ▼
                                  executor：解析 + 鉴权 + 可逆性分析
                                                  │
                                                  ▼
                                  统一 Operation → 门 → 事件
                                                  │
                                                  ▼
                                  mcpserver：结果 append 回 Session
```

- Model Server 不编译 Context、不写世界；它只出网并规范化输出。
- MCP Server 不执行操作、不做权限判断；它只编排与记录。
- Executor 不写 Session；它只解析、鉴权、过门、执行。
- 门不信任模型，只认权限与操作语义。
- Context 编译结果必须可指认（Configuration 版本 + 编译产物哈希）。
- 模型声称做了什么，与链上实际发生了什么，必须分源记录。

「会话日志归它服侍」与「当前在 `store`」不矛盾：设计上会话是内核对象，
`modelserver` 是它的服务面；当前实现把存储拆成独立库，由mcpserver和
`cmd/msg` 直接打开。这是实现分层，不是产品分层；迁移目标见 §7。

## 1 端点和形状

```
modelserver -addr 127.0.0.1:8790 -seats 4 [-root ~/.reassay/modelserver]
            [-setup ~/.reassay] [-configurations ~/.reassay/configurations.json]
```

| 端点 | 鉴权 | 说明 |
|---|---|---|
| `GET /v1/health` | 无 | `{ok, seats, in_use, running, requests, root}` |
| `POST /v1/chat` | Bearer | 一次调用；`stream:true` 时回 SSE |
| `POST /v1/catalog` | Bearer | 按 Configuration 过滤能力目录 |
| `GET /v1/usage` | Bearer | `{requests, recent[]}` |

除 `/v1/health` 外都要求 `Authorization: Bearer <token>`。令牌在
`<root>/token`，0600，没有就生成；只监听回环。它防的是同机其它进程顺手调它，
不是远端攻击。

### 1.1 请求

```json
{
  "id": "call-01",
  "provider": "openai",
  "model": "gpt-x",
  "system": "……",
  "messages": [
    {"role": "user", "text": "把 a.txt 改对"},
    {"role": "assistant", "text": "", "tool_calls": [
      {"id": "t1", "name": "bash", "arguments": "{\"script\":\"cat a.txt\"}"}
    ]},
    {"role": "tool", "tool_call_id": "t1", "text": "…"}
  ],
  "tools": [
    {"name": "bash", "description": "…", "parameters": {"type": "object"}}
  ],
  "max_tokens": 4096,
  "temperature": 0.2,
  "stream": true,
  "timeout_ms": 120000,
  "configuration": {"id": "configuration_…", "revision": 3, "digest": "…"},
  "context_digest": "…"
}
```

- `id` **必填**；没有就 400。
- `configuration` 可选。给了就锁定到该 revision（`revision:0` 表示最新），并校验
  可选 `digest`；不一致 409。`provider` / `model` 空时由 revision 填充，冲突时 409。
  revision 的 `params.maxOutput` / `params.temperature`（只取 >0）可补请求缺省值。
- `context_digest` 可选，必须是 64 位小写十六进制；它只被校验、回显、记入账本与
  回执，不在 modelserver 内重新编译 Context。
- `provider` 可以是 `Vendors` 里的名字，也可以是 `http(s)://` 网关地址；后者按
  `openai-chat` + Bearer 发。
- `system` 是 Canonical 的独立字段；编码时按 wire 放：`openai-chat` 放
  `messages[0]`（role=system），Responses 放 `instructions`，Anthropic / Gemini
  放顶层 `system`。
- `temperature` 是指针：`null`/缺省表示不发送，0 是有效值。
- `max_tokens` 的字段名由 wire 决定；当前不做兼容厂商的字段重写。Anthropic 缺省
  补 1024，因为它的 `max_tokens` 必填。
- 绑定 `configuration` 时，`tools` 的过滤分两种：
  - 旧式绑定（没有 Persona/Skill，只有 `kind:"tool"` 组件）：只保留组件里列出的
    工具，这是能力目录的第二道过滤；
  - Persona/Skill 绑定：mcpserver 已经解析出 Skill 工具并集，modelserver 不再
    二次裁剪，原样转发请求里的工具；它不读 Persona 目录，不能假装能重新解析。
  无论哪种，modelserver 都不会凭空增加工具。

### 1.2 响应

```json
{
  "id": "call-01",
  "text": "改好了。",
  "tool_calls": [{"id": "t2", "name": "bash", "arguments": "…"}],
  "usage": {"input": 20, "cache_read": 0, "cache_write": 0, "output": 10, "reasoning": 0},
  "model": "gpt-x",
  "ttft_ms": 320,
  "ms": 1234,
  "replayed": false,
  "warning": "",
  "configuration": {"id": "configuration_…", "revision": 3, "digest": "…"},
  "context_digest": "…"
}
```

`replayed:true` 表示回执命中，没有再次调厂商。`warning` 用于「账本写失败」这类
不能阻断回答、但必须被看见的问题。`configuration` 是解析后的绑定（含实际摘要），
回执重放时原样带回。

### 1.3 流式

```
data: {"delta":"…"}
data: {"done":true,"response":{…}}
data: {"error":"…"}
```

回放时，回执里存了片段就原样重放；没存就整段当一片。**回放保证内容，不保证
当时的分片节奏。**

### 1.4 能力目录

`POST /v1/catalog`：

```json
{"configuration":{"id":"configuration_…","revision":3,"digest":"…"},
 "tools":[{"name":"bash","description":"…","parameters":{}}]}
```

返回：

```json
{"configuration":{"id":"configuration_…","revision":3,"digest":"…"},
 "tools":[…过滤后的工具…],
 "unavailable":["配置里有、请求里没给的工具组件"]}
```

只保留 revision 中 `kind:"tool"` 且 id 等于工具名的项，保持请求顺序；没有工具
组件就返回空数组。`unavailable` 按字母序。目录只做 Configuration 过滤，权限
交集在执行侧完成。

## 2 幂等

请求必须带 `id`。同一个 `id` 再发一次：

| 情况 | 行为 |
|---|---|
| 内容相同 | 回放上次回执，`replayed:true`，不再调厂商、不再计费 |
| 内容不同 | `409`，说明该 id 已用于另一份内容 |
| 上次失败 | 不缓存；重试会真的重试 |

回执落 `<root>/requests/<sha256(id)>.json`，重启后仍可回放。摘要不包含
`stream` 与 `timeout_ms`：换传输方式不是换一次调用。

**失败不缓存的代价**：厂商已经收到、但中途断开的失败，重试会重复计费。这是
选「重试要能成功」而不是「绝不重复」的结果，必须写在文档里，不能假装幂等
覆盖所有失败。

## 3 会话

### 3.1 append-only

Session 是只追加的事件日志。基础操作只有四个：

| 操作 | 语义 | 当前实现 |
|---|---|---|
| `new` | 创建 Session | `store.Create`；mcpserver 的 `POST /v1/sessions` |
| `send` | 把当前 Context 发给 Provider/Model | `mcpserver` 的 `/v1/sessions/{id}/send`；`cmd/msg` 仍自己发 |
| `append` | 追加内容 | `store.Session.Append`，唯一写入口；mcpserver 的 append 端点 |
| `kill` | 终止 Session | `store.Session.Kill`；mcpserver 的 kill 端点；kill 后 append 返回 409 |

模型响应通过 `receive` 自动追加，不是第五个操作。工具、MCP 和其他执行结果也
通过 `append` 写入。

推论：

1. `events` 表只增；`sessions` 的 `updated_at` 等元数据可以更新，但事件本身
   没有 update / rewrite / delete。
2. 「被击杀」是一条事件，杀的是执行，不是历史。
3. 「运行中」从事件推（最后一个工具调用没有结果），不写死 `Running:false`。
4. fork 只能是新 id，老会话一个字节不动。

### 3.2 事件

| 类型 | 记什么 |
|---|---|
| `session` | 会话元数据（标题、创建） |
| `message` | user / assistant 文本、usage、tool_calls；工具结果也是 `message`，`role=tool` |
| `todo` | 计划项 |
| `notice` | 系统提示（中断记号、预算裁剪等） |
| `read` | 读凭据 `{path, digest, via, call, lines, bytes}` |
| `context` | 本轮生效的 Configuration id/revision/digest、Persona id/revision/digest、工具与 Context/Artifact 哈希 |
| `compact` | 压缩边界 `{from_seq,to_seq,keep_last,summary}` 与摘要调用的用量 |
| `spawn` | 子代理派生：子会话 id、深度、Persona、能力摘要 |
| `result` | 子代理结果摘要；不复制子用量明细 |
| `kill` | 终止事件；kill 之后事件只读 |

事件按 `seq` 稠密追加；没有 update / rewrite / delete。

### 3.3 Session 与 Trace 的关系

Session 记「模型看见了什么、说了什么、要求做什么」；链记「世界实际变成了什么」。
两者主要靠 `call_id` 连接；会话事件还带 `fs_seq` / `fs_group`，可直接指到链记录。
不要拿会话去推断世界，也不要拿链去重建 prompt。

## 4 位置（seat）

位置是模型服务内部的并发位置，用来表达厂商并发与上下文上限。分配策略不对接
公开；`/v1/health` 只暴露 `seats` / `in_use` 计数，不暴露哪个会话占哪个位置。
它不是 Session 的身份，也不出现在链或会话事件里。

### 4.1 设计策略

1. 位置数有上限，可配。
2. 空位优先。
3. 位置不足时，优先复用**已终止的空闲位置**（历史都在库里，不会丢）。
4. 需要回收仍在用的位置时，优先回收**上次启用时间最早**的。
5. 换出是无损的：不涉及上下文重建；位置的意义只是「此刻允许几个在跑」。

### 4.2 当前实现

每个厂商一个信号量，默认 4（`-seats`）。等不到位置就等 context，不静默排队，
也不直接 429 让调用方自己退避。按厂商分的原因：限流本来就是按厂商的。

**尚未实现**按会话的「已终止优先 / 最早启用优先」复用；当前只有并发上限。
这是设计已定、实现未完成，不是设计变更。

## 5 用量与密钥

### 5.1 用量账本

`<root>/usage.jsonl`，一行一次**真实**调用（回放不记）。失败调用也记，带
`error` 字段：超时和半截流也可能已经产生费用。账本写失败不阻断回答，但会在
响应里带 `warning`——钱花了没记上，必须被看见。

没有 qps 限速、没有总预算上限、没有跨进程账本锁；单进程 append 是原子的。

账本与 Session 事件是两本账：账本按真实厂商调用，Session 按轮次；字段归一化
（`input` 不含缓存读、`output` 含推理）与价格见 [`TOKENS.md`](TOKENS.md)。
`usage` 是厂商回执的规范化结果，不按字符估算。

### 5.2 密钥

- 密钥从配置面进来，存在内核侧；没有「读回密钥」的接口，只有「是否已配置」。
- 模型看不到密钥，视图也看不到；响应只给后四位提示。
- `modelserver -setup <目录>` 打开本地注册/BYOK 库，按请求的 provider 取密钥；
  取不到时回退到 `Vendors[].Env` 指定的环境变量。`-setup` 为空表示关闭 BYOK。
- 环境变量是兜底：`Vendors[].Env` 指定变量名，显式配置优先。
- 明文落盘（0600）不是保险箱；真正的保护是 OS 账户与磁盘加密。代码不假装
  自己能把明文密钥变成密文。

BYOK 的端点、存储文件与安全边界见 [`API.md`](API.md) §4。

## 6 Provider 与 wire

四种 wire；当前 `Vendors` 只映射其中三种：

| wire | 厂商 | 鉴权 | 工具 |
|---|---|---|---|
| `openai-chat` | openai、openrouter、deepseek、moonshot、kimi、qwen、自建网关 | `Authorization: Bearer` | 已实现：`tools[].function` / `tool_calls` |
| `anthropic` | anthropic | `x-api-key` + `anthropic-version` | **未实现**：带 tools 会直接拒绝 |
| `gemini` | gemini | `x-goog-api-key` | **未实现**：带 tools 会直接拒绝 |
| `openai-responses` | 无厂商映射（代码支持编解码） | Bearer | **未实现**：带 tools 会直接拒绝 |

已落地的差异处理：

| 差异 | 当前处理 |
|---|---|
| system 的位置 | `openai-chat` 放 `messages[0]`；Responses 放 `instructions`；Anthropic / Gemini 放顶层 |
| 输出上限字段 | `openai-chat` 用 `max_tokens`；Responses 用 `max_output_tokens`；Anthropic `max_tokens` 必填（缺省 1024）；Gemini 用 `generationConfig.maxOutputTokens` |
| 鉴权头 | 三种：Bearer、`x-api-key` + 版本头、`x-goog-api-key` |
| 用量字段 | 换算成 `input`（不含缓存）/ `cache_read` / `cache_write` / `output` |
| 流式形状 | 统一成 `delta` / `done` / `error` 三型；不完整流靠「没收到终止事件」判定 |
| 模型名被改写 | 响应里的 `model` 原样返回，不拿请求值覆盖 |

**尚未实现**（不要照文档假设已有）：思考内容/强度的统一、停止原因归一、安全拒绝
分类、`max_tokens` 的兼容厂商重写、非 OpenAI 形状的工具调用。这些差异仍留在
`../archive/core-2026-11-22/WIRE-SPEC.md` 的研究里，实现前只能当待办。

**违反规格即拒绝**：不认识的 wire、带 tools 的非 OpenAI wire、缺必填字段，在
编码层报错，不降级成「大概能发」。

## 7 边界与未完成

| 项 | 现状 |
|---|---|
| Model Server 职责 | 已支持 Configuration 绑定、能力目录过滤、BYOK 与 Context 摘要记账；Context 文本仍由 `mcpserver` 推导，未迁进 modelserver |
| 模型输出到执行 | 工具调用由 `mcpserver` 转给 `executor` 解析，统一过 `Operation` 信封、鉴权与可逆性分析，再由门执行；外部 bash 只放行白名单：工具链按快照 diff 记 `fs.*`，效果程序记 `ext.effect`，其余默认拒绝 |
| 权限 | Executor 执行路径已接 `perm`；默认能力是每会话本地全量，可在 Executor 启动时注入受限能力 |
| 可逆性 | `reversible` 直接放行；`conditional` 标 `needs_checkpoint`，执行时逆元对在链锁内过 `world.Checkpoint`（结构校验），不生成快照；`irreversible` 默认拒绝，需 `-allow-irreversible` |
| 配置版本 | 模型调用记录 Configuration id/revision/digest 与 Context 摘要；绑定在请求、回执、用量与 `context` 事件里 |
| 会话四操作 | `new` / `append` / `send` / `kill` 在 mcpserver；`compact` / `clear` 也在 mcpserver；`cmd/msg` 仍自己发 |
| 会话归 modelserver 服侍 | 仍由 `store` 独立持有，mcpserver / `cmd/msg` 直接打开 |
| 位置复用策略 | 只有每厂商信号量，未实现按会话的终止/最早启用复用 |
| host 接线 | `hostserver` 不 import modelserver/mcpserver；它用 HTTP 代理 `POST /api/sessions`、`/send`、`/compact`、`/clear`，界面有对应入口 |
| `cmd/msg` | 仍自己 `new llm.Client`，不走 modelserver |
| 跨进程账本 | 无锁；单进程 append 原子 |
| Trace | `model.chat` span、`modelserver` 的 HTTP 中间件与出站注入已接；`modelserver` 自己的 `usage.jsonl`/回执不带 `trace_id` |
| 预算/限速 | 无 qps、无总预算；Configuration 的 maxSteps/maxOutput 已生效 |
| 真实连通性 | setup 的检查只做格式，不出网；BYOK 在真实调用时才会验证密钥 |

这些是「设计 vs 实现」的差距，不是本文的规范。修的时候按
[`FILESYSTEM.md`](FILESYSTEM.md) 的门的顺序来：先让写路径唯一，再拆进程。

