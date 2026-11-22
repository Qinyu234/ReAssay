# 两个微服务：modeld 与 contextd

> 写于 2026-11-22。这篇只说**已经能跑的东西**：端点的形状、拒绝的条件、
> 状态放在哪。没实现的部分在 §3 明说。

## 0 为什么是两个，而不是一个进程里两个包

A0 的切法是「按状态的主人切」，不是按代码目录切。

| | modeld | contextd |
|---|---|---|
| 状态 | 密钥、座位、用量账本、请求回执 | 这个工程的世界、链、会话库 |
| 作用域 | 全局（一台机器一份） | 每个工程一份 |
| 出错代价 | 重复计费、限流打爆 | 模型看见假的「改过什么」，或者执行错东西 |
| 只读/可写 | 只写自己的账 | 装配上下文；`/v1/step` 经写门执行模型要求的改动 |

混在一起最直接的坏处：`最近读了哪些文件` 会变成跨工程串味；座位与用量又会被
每个工程各算一份。所以是两个二进制。

## 1 modeld

```
modeld -addr 127.0.0.1:8790 -seats 4 [-root ~/.reassay/modeld]
```

| 端点 | 鉴权 | 说明 |
|---|---|---|
| `GET /v1/health` | 无 | `{ok, seats, in_use, running, requests, root}` |
| `POST /v1/chat` | Bearer | 一次调用；`stream:true` 时回 SSE |
| `GET /v1/usage` | Bearer | `{requests, recent[]}` |

### 1.1 幂等：`id` 是必填的

请求必须带 `id`。同一个 `id` 再发一次：

- 内容相同 → 回放上次的回执，`replayed:true`，**不再调厂商、不再计一次费**；
- 内容不同 → `409`，明说「这个请求 id 已经用于另一份不同的内容」。

回执落在 `<root>/requests/<sha256(id)>.json`，所以**重启之后**同一个 id 还是
回放。摘要不包含 `stream` 与 `timeout_ms`：换个传输方式不是换一次调用。

失败不缓存：厂商报错时回执不落盘，重试会真的重试。代价是「已经打到厂商但中途
断了」的那种失败，重试会重复计费——这是选「重试要能成功」而不是「绝不重复」的
结果，写在代码注释里。

### 1.2 座位

每个厂商一个信号量，默认 4（`-seats`）。等不到座位就等 context，不静默排队、
也不直接 429 让调用方自己退避。为什么按厂商分：限流本来就是按厂商的。

### 1.3 用量账本

`<root>/usage.jsonl`，一行一次**真实**调用（回放不记）。失败的调用也记，带
`error` 字段：超时和半截流也可能已经产生费用。账本写失败不阻断回答，但会在
回应里带 `warning`——钱花了没记上，这件事必须被看见。

### 1.4 流式的形状

```
data: {"delta":"…"}
data: {"done":true,"response":{…}}
data: {"error":"…"}
```

回放时，回执里存了片段就原样重放；没存就整段当一片。**回放保证的是内容，不是
当时的分片节奏。**

### 1.5 令牌

`<root>/token`，0600，没有就生成。除 `/v1/health` 外都要求
`Authorization: Bearer <token>`。只监听回环：它防的是同机其它进程顺手调它。

## 2 contextd

```
contextd -root . -addr 127.0.0.1:8791 [-db <会话库>] [-model http://127.0.0.1:8790]
         [-model-token-file <文件>] [-owner <名>] [-project <名>]
```

| 端点 | 鉴权 | 说明 |
|---|---|---|
| `GET /v1/health` | 无 | `{ok, root, chain, sessions}` |
| `GET /v1/context?session=&budget=` | Bearer | 装配一次上下文 |
| `POST /v1/step` | Bearer | 读上下文 → 问模型 → 过写门执行 → 记回会话；循环 |
| `POST /v1/read` | Bearer | 记一次读：`{session, path, via, call, lines, bytes}` |
| `GET /v1/reads?session=` | Bearer | 这个会话的读取账 |

contextd 的本职是 **context → exec**：`GET /v1/context` 产出的 Text 是模型
这一轮的 system，`POST /v1/step` 才把模型要求的动作真正落到世界与链上。
文字是中间产物，不是产品。

### 2.1 `/v1/read` 只记账，不执行读

真正读文件是 `/v1/step` 里经过 FS manager 的 read/bash 工具（那里有视角、
读屏障、行号）。`/v1/read` 只回答「读到的是哪一版」：**摘要由世界现算**，
不采信调用方报上来的值。

读记录落**会话**，不落链：读不改世界、不能撤销、也不该占一个链号。这是
「读操作只有读取方记录」的落点。

### 2.2 装配的优先级

`/v1/context` 拼的是四段，顺序就是可信度：目标（最近一条用户消息）、世界（链头）、
改过什么（链尾 200 条里每个路径的最后一条）、读过什么（会话里的读事件，同一路径
只留最新一版，标 `[已变]` 表示世界已经不是那一版）。

裁剪顺序有讲究：先丢最老的读，再动目标。目标被截掉时 `truncated:true`，
被丢掉的读条目数在 `dropped_reads` 里报出来——**悄悄丢，模型会以为自己看过**。

上下文里不会出现模型没读过的文件正文：出现了，就等于替它做了一个它不知道
自己做了的观察。

### 2.3 `/v1/step`：把上下文变成执行

请求：

```json
{"session":"s1","prompt":"把 a.txt 改对","provider":"openai","model":"gpt-x","max_steps":8}
```

`prompt` 非空时先作为 `user` 消息追加进会话，再开始循环。`provider` / `model`
缺省用服务启动参数；`max_steps` 缺省 8，硬上限 32（写再大也夹到 32）。

每一步：

1. `Assemble` 当前上下文，取它的 Text 作 system；messages 是会话里
   user/assistant 的**文本**历史；
2. 用 `POST /v1/chat` 问 modeld（工具是 `agent.Tools()` 的五个：bash /
   read / write / edit / todo）；
3. 没有工具调用 → 追加最终 assistant 事件（带 Input/Cached/Output/Ms/TTFT），
   返回；
4. 有工具调用 → 追加 assistant 事件（带 `tool_calls`），对每个调用走
   `agent.Execute`：bash 过 FS manager，其余四个走它的 Toolbox。读凭据先落
   `read` 事件，再落 `tool` 事件（带 `fs_seq` / `fs_group` / `fs_atoms`）；
   执行结果同时拼回这一轮的 messages，下一步模型看得见。

回应：

```json
{"session":"s1","text":"改好了。","steps":2,"stopped":"done","records":1,"reads":1,
 "executed":[{"call":"call-01","tool":"bash","exit":0,"fs_seq":1,"output":"..."}],
 "usage":{"input":20,"output":10},"ms":1234}
```

`stopped` 只有两个值：`done`（模型给出不带工具调用的回答）和 `max_steps`
（步数用完）。`max_steps` 不是静默截断：已经发生的步骤、执行结果和会话事件
都在，调用方看得见它停在哪。`records` 是这次请求让链头前进了几条，`reads`
是这次落下的读事件数。

错误：没有令牌 401、没有会话 404、`ModelURL` 没配 503（明说启动 modeld 并
用 `-model` 指过来）、modeld 调用失败 502、请求体坏了 400。

### 2.4 `/v1/step` 的诚实边界

- **历史只回放 user/assistant 的文本**。上一轮留在会话里的 `tool` 事件不拼
  回协议消息：它需要与同一轮的 assistant `tool_calls` 配对，而会话保存的是
  结果、不是完整协议形状。配错比不配更坏——模型会把结果当成另一次调用的输出。
  本次请求内部的 assistant/tool 轮次是完整接回去的。
- **步数用完看得见**，见上面的 `stopped`。
- **模型服务必须配置**，否则端点直接 503；不会拿空地址去调，也不 panic。
- 执行仍然只有一条写路径：contextd 用 `kernel.Open` 打开世界，FS manager 拿
  `k.World()` / `k.Chain()`；contextd 不自己改盘。
- 中途取消只到 HTTP 请求边界：调用方断开后 `r.Context()` 会传到 modeld 与
  执行器，但没有单独的“停在这一步”的控制端点。

## 3 还没接上的地方（诚实清单）

- `hostd` 还不 import 这两个服务：界面现在还看不到 `/v1/context`，也没有按钮
  会调 `/v1/step`。contextd 已经能驱动执行，但 hostd 还没把请求接过来。
- `msg` 也不走 modeld：它自己 new `llm.Client`。走服务要等 hostd 先接。
- contextd 的读记录现在有两个来源：`POST /v1/read`，以及 `/v1/step` 里执行
  read/bash 时由 FS manager 回的 `Reads`。两条路写的是同一张表，也都在
  contextd 里，但入口仍是两个。
- `/v1/step` 的历史只回放文本消息（见 §2.4），工具轮次跨请求不重放。
- 座位是常数，不是按厂商配置（D9 还没定）。
- 没有 `qps` 限速、没有总预算上限、没有跨进程的账本锁（单进程 append 是原子的）。

## 4 怎么验

```
cd go
go test ./modeld ./contextd ./localtoken ./agent
```

modeld 用假厂商（本地 httptest，说 openai-chat 协议）：座位、幂等、记账、鉴权、
客户端（`client.go`）各有会红的用例。contextd 用真世界 + 真链 + 真 SQLite，
只有 modeld 是本地假货：读的版本、`[已变]`、预算裁剪、链号出现在上下文里，
以及 `/v1/step` 的写穿写门、读只落会话、`max_steps`、未配置 503、鉴权，
各有会红的用例。
