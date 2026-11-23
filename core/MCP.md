# MCP Server（模型接口）

> 这一层不是单纯把会话拼成提示词的推导服务，而是模型与 ReAssay 之间的接口。名字取
> Model Context Protocol 的 **MCP Server** 语义：它只暴露 Session，让模型或
> 调用方围绕一个 Session 做事。当前实现是本地 HTTP/JSON，不是 Anthropic 的
> MCP wire；不要把它说成已经支持那套协议。
>
> 模型服务自己的 `/v1/*` 在 [`MODELSERVER.md`](MODELSERVER.md)；HTTP 外观在
> [`API.md`](API.md)；文件操作由 `executor`、`kernel` + `filesystem` 承担，不是这个
> 进程；Persona/Skill 的语义在 [`PERSONA.md`](PERSONA.md)；用量与计费在
> [`TOKENS.md`](TOKENS.md)。

## 0 职责

MCP Server 只做五件事：

| 职责 | 做什么 | 不做什么 |
|---|---|---|
| Session 面 | 暴露 session id，提供 `new` / `append` / `send` / `kill` | 不提供 update / delete / rewrite |
| Context 组织 | 从 Session 事件、读凭据、todo、链头、Persona/Skill 编译这一轮 Context | 不把没读过的文件正文塞进去 |
| 模型调用 | 把 Context 发给 Model Server，接收文本与工具调用 | 不直接碰世界文件、不执行命令 |
| 转发执行 | 把模型给出的 `tool_calls` 交给 Executor，拿回结果后 append | 不解析文件参数、不鉴权、不执行 |
| 派生与压缩 | 处理 `subagent` 工具、`compact` 摘要；它们仍写回同一个 append-only 日志 | 不另开一条旁路历史 |

Session 是唯一的状态入口。没有“全局 prompt 接口”，也没有绕过 session 的
`/exec`；调用方必须先有 session id。

## 1 四个操作与两个维护操作

| 操作 | 语义 | 结果 |
|---|---|---|
| `new` | 创建 Session；id 由服务端给；必须能确定 provider/model | 201 完整 session 头；不 resume 旧会话 |
| `append` | 追加一条事件；`seq` 由服务端分配，请求里的 `seq` 必须是 0 | 200 追加后的事件 |
| `send` | 围绕这个 session 跑一轮：追加用户输入、编译 Context、问模型、交执行、把结果 append 回来 | 200 `{text,steps,stopped,records,reads,executions,usage,tps,total_tps,price,…}` |
| `kill` | 终止 Session；kill 本身也是一条事件 | 200 `{killed:true}`；已终止再 kill 是 409 |
| `compact` | 把早期历史压成一条 `compact` 事件，保留尾部 | 200 摘要与边界；不改写旧事件 |
| `clear` | 语义等价于 kill：清空上下文并终止会话 | 200 `{cleared:true,killed:true}`；已终止是幂等 200 `already:true` |

`receive` 不是第五个操作：模型回答由 `send` 自动 append。工具结果、读凭据、
todo、子代理的 spawn/result 也一样，全部走 append-only 事件。`compact` 与 `clear`
不是新会话，也不删除历史；它们只追加事件。

`append` 不接受 `type:"kill"`，kill 只能走 `/kill`；这样终止路径只有一条。

## 2 `send` 的流水线

```
session id
   │
   ▼
解析 Configuration（id/revision/digest）→ Persona → Skills → 工具并集
   │
   ▼
append(user 输入)
   │
   ▼
编译 Context（Persona prompt + Skill instructions + 额外约束
             + 最近事件 + 读凭据 + todo + 链头；按预算裁剪）
   │
   ▼
Model Server ──▶ 文本 / 工具调用 / 停止原因
   │
   ├─ 纯文本 ──▶ append(最终 assistant，带本轮汇总用量与成本) ──▶ 结束
   │
   └─ 工具调用
          │
          ▼
     逐个 tool_call 交给 Executor；`subagent` 由 MCP Server 自己编排
          │
          ▼
     Executor：解析 → 鉴权 → 可逆性门 → 执行
          │
          ▼
     append(tool 结果 / 读凭据 / todo / spawn / result)
          │
          ▼
     下一轮（直到无工具调用或 max_steps）
```

规则：

- Context 编译结果必须可指认：Configuration id/revision/digest、Persona
  id/revision/digest、每个 Skill 的 id/revision、实际工具名与 Context 摘要。
- 模型输出只是**语言**；只有解析成 Operation 并通过执行侧校验，才可能碰世界。
  当前解析的结构化格式是 `tool_calls`；正文里的“请执行……”只是文本，不会执行。
- 解析失败、权限拒绝、不可逆拒绝都写回 Session，模型看得到拒绝原因；世界不动。
- `max_steps` 是硬边界；优先级是请求 > Configuration `budget.maxSteps` > 默认 8，
  到顶返回 `stopped:"max_steps"`，不静默截断。最小是 1。
- 请求里的 `provider` / `model` 与 Configuration 里的值冲突时返回 400；不静默
  采用其中一边。
- 没有配置 Model Server 时 `send` 返回 503；它不会假装调用了模型。
- MCP Server 不 import `filesystem` / `bash` / `agent` / `perm` / `reversibility` /
  `kernel`；执行只经 `executor` 接口，鉴权在 Executor 内部重新做一次。
- Trace：`Handler` 套了 `telemetry.Middleware("mcpserver", …)`；`new` / `append` /
  `send` / `compact` / `clear` / `kill` 入口都开 session span，Executor 的
  `tool.execute` 因此有父。join 规则见 [`TRACE.md`](TRACE.md) §2。

### 2.1 Configuration 与 Persona 绑定

- `configuration` 只带 id/revision/digest；`revision=0` 取最新。digest 给了就必须
  匹配，否则 409。
- `Revision.Persona` 是主 Persona id；`kind:"persona"` 组件只能钉住同一个 id 的
  revision。二者不一致或出现多个 persona 组件都是 400。
- `kind:"skill"` 组件按声明顺序追加到 Persona 预设 Skill 之后；同一个 Skill id
  只保留第一次出现。
- `kind:"tool"` 只在没有 Persona 也没有 Skill 时作为旧行为兼容；与 Persona 同时
  出现是 400。工具不能被 `tools` 字段或组件扩大，只能在已解析并集内收窄。
- 没有 Configuration 时使用启动参数给的 provider/model 与全部注册工具；这是一条
  显式的旧式路径，不是“空配置等于任意权限”。

## 3 子代理（`subagent` 工具）

`subagent` 是模型可见的一个工具，但由 MCP Server 直接编排，不经过 Executor：

- 参数是 `{prompt, persona?, max_steps?}`；`prompt` 必填。
- 只有当前能力带 `delegate` 位、深度未到上限、且本次 `send` 的派生配额未用完时
  才能创建。
- 深度上限 2，根会话深度 0；到上限的子会话不再获得 `subagent` 工具。
- 每次顶层 `send` 最多派生 4 个子会话，配额在同一棵调用树里共享；达到上限后
  `subagent` 工具返回错误，不创建子会话。
- 子会话的 provider/model 继承父会话；Persona 可以另选，但工具必须是父能力与子
  Persona 工具集的交集，**不能放宽**。越界直接作为工具错误返回，不创建子会话。
- 子会话 `max_steps` 取 `min(父 steps, 12)`，参数只能再往小调。
- 父日志追加 `spawn`（子会话 id、深度、Persona、能力摘要）与 `result`（子会话 id
  与结果摘要）；子会话自己的完整事件在子会话里。父 `result` 不复制子用量明细。
- 父 `send` 的响应与最终 assistant 事件汇总子会话的用量、成本与模型耗时，并标出
  `children`。

## 4 `compact` 与 `clear`

`compact`：

- 边界由 `keep_last` 决定，默认 6；只压 `keep_last` 之前的历史，没有更早历史时 400。
- 摘要优先让模型生成；没有 Model Server、模型失败或返回空摘要时，使用确定性摘要，
  带 `warning`，用量与成本按 0 记。因此离线也能压缩。
- 追加一条 `type:"compact"` 事件，带 `compact.from_seq/to_seq/keep_last/summary`、
  摘要调用的用量、`ms/ttft_ms`、成本、`priced` 与价格表版本。
- 旧事件一条不改；之后的 Context 是“这条摘要 + 边界之后的尾部”。

`clear`：

- 就是 kill：追加终止事件，清空上下文含义是“之后不再用这个会话”，不是删除历史。
- 已终止会话再 clear 返回 200 `{cleared:true,killed:true,already:true}`，保持幂等。
- 终止后 `append` / `send` / `compact` 都是 409；界面应引导新建会话。

## 5 用量、TPS 与价格

- `send` 响应里的 `usage` 是这次 send 的累计值，包含工具循环和子代理。
- 只有整次 send 的**最终 assistant 事件**携带累计 `input/cached/cache_write/
  output/reasoning`、`cost_usd`、`price_version`、`priced`；中间 assistant 与
  tool/result 事件不带用量，避免重复记账。
- `tps` / `total_tps` 用累计的模型调用时间（`ms`）与首 token 延迟（`ttft_ms`）算，
  不是整次 send 的墙钟时间；响应里的 `ms` 才是墙钟。
- 未知模型 `priced=false`，`cost_usd=0`，界面显示「未计价」，不显示 `$0`。
- 完整公式、Provider 归一化与字段定义见 [`TOKENS.md`](TOKENS.md)。

## 6 Executor 边界

Executor 是唯一把 Operation 变成世界改动的地方：

1. **解析与规范化**：工具名、参数、路径、命令；不认识的工具直接拒绝。
2. **鉴权**：按 Session 的能力检查 `read` / `write` / `execute` / `configure`；
   路径作用域无法证明时拒绝，尤其是 bash 写。
3. **可逆性门**：`reversible` 放行；`conditional` 标记 `needs_checkpoint`；
   `irreversible` 默认拒绝，只有显式允许才放行。`needs_checkpoint` 是计划期提示，
   不生成快照；真正的前置校验是链锁内的 `world.Checkpoint`。
4. **执行**：走 `filesystem.Manager`；世界写最终过 `world.Chain.WithWriteLock`，
   每个 atom 一条记录。
5. **返回结果**：输出、退出码、链位置、改动路径、读凭据、todo、Operation 记录。

Executor 不写 Session；结果由 MCP Server append。这样“执行发生了什么”与
“模型说了什么”分源记录。Executor 在真正执行前会再鉴权一次（见
[`FILESYSTEM.md`](FILESYSTEM.md)），MCP Server 的预检不是唯一防线。

## 7 与相邻层的边界

| 层 | 拥有什么 | 不拥有什么 |
|---|---|---|
| Model Server | 密钥、Provider、座位、用量、能力目录、回执 | Session 存储、世界文件、执行 |
| MCP Server | Session、Context 编译、模型调用编排、Persona 绑定、子代理、压缩 | 世界写入、权限判断、可逆性判断 |
| Executor | 解析、鉴权、可逆性门、执行、结果 | Session 历史、Provider 调用 |
| Kernel / Filesystem | 原子指令、写门、链、可逆记录 | 模型、Session、Provider |
| Telemetry | 每进程 `traces/*.jsonl` 的 Span（父子、属性、状态） | 链顺序、权限、Session 历史 |

## 8 端点

| 方法 | 路径 | 作用 |
|---|---|---|
| GET | `/v1/health` | 无需令牌 |
| GET | `/v1/sessions` | 列表 |
| POST | `/v1/sessions` | `new` |
| GET | `/v1/sessions/{id}` | 单会话全量事件与头部 |
| POST | `/v1/sessions/{id}/append` | `append` |
| POST | `/v1/sessions/{id}/send` | `send` |
| POST | `/v1/sessions/{id}/compact` | `compact` |
| POST | `/v1/sessions/{id}/clear` | `clear`（= kill） |
| POST | `/v1/sessions/{id}/kill` | `kill` |

请求体上限 1 MiB。没有 `/v1/context`、`/v1/exec`、`/v1/read`、`/v1/reads` 这些
旁路。读记录由 Executor 产生、MCP Server 通过 append 写入。没有 `/v1/traces`；
Session 事件已带 `trace_id`/`span_id`，按 trace 查询的端点仍未实现。

错误：

| 状态 | 含义 |
|---|---|
| 400 | 请求体坏、缺必填、provider/model 与 configuration 冲突、工具越界、没有可压缩历史 |
| 401 | 缺服务令牌 |
| 404 | 没有这个 session / configuration revision |
| 409 | session 已终止；configuration digest 不符 |
| 500 | 建会话、写会话、人格库重载等内部失败 |
| 502 | Model Server 调用失败 |
| 503 | 没有配置 Model Server（`send`） |

## 9 不变量

- M1：Session 只追加；`kill`/`clear` 不删除历史，kill 后不再接受 append/send/compact。
- M2：没有 session id 就没有 send；不存在全局执行入口。
- M3：模型输出不能直接成为世界写入；必须经过 Operation 解析、鉴权、可逆性门。
- M4：每个 `send` 的 Context、Configuration、Persona 与 Skill 版本都可从日志重建。
- M5：执行结果由 MCP Server append；Executor 不写 Session。
- M6：MCP Server 不 import 执行层实现；执行只经 Executor，且 Executor 执行前重新鉴权。
- M7：跨进程调用必须传播 `traceparent`；缺失或非法就新开根。入站
  `telemetry.Middleware("mcpserver", …)` 与出站（modelserver / llm 的 W3C 注入）都已接；
  仍缺的是按 trace 查询的端点与界面展示，不是传播本身。
- M8：子会话的工具集与能力不得大于父会话；深度与派生配额是硬上限。
- M9：`compact` 只追加边界事件，不改写旧历史；摘要失败有确定性回退，不丢会话。
- M10：同一 token 不重复记账：中间 assistant 与 tool/result 事件不带用量，只有最终
  assistant 与 compact 事件带汇总账。
