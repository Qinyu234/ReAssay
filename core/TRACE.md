# 轨迹

> 本文回答一个问题：**一次运行里「谁因为谁而发生」怎么记、怎么连、怎么查。**
>
> 证据来源在 `go/telemetry`；链记录字段在 [`FILESYSTEM.md`](FILESYSTEM.md) §5；
> 界面要不要显示在 [`UI.md`](UI.md) §2 ④⑤。

## 0 问题

本系统有三本账，各自都只回答一半：

| 账 | 回答 | 不回答 |
|---|---|---|
| 链 `chain.jsonl` | 世界改了哪些字节、按什么顺序、怎么撤 | 这次改动是哪个模型请求、哪次工具调用引起的 |
| 会话库 | 模型说了什么、工具返回了什么 | 写门内部按哪一步提交、哪条记录对应提交的哪个阶段 |
| 进程日志 | 某进程在什么时候报了什么错 | 跨进程、跨服务的前后关系 |

缺的是因果链。只有时间戳不够：两个进程的墙钟可以相同、可以回拨；日志行号也不够，
它们只在一个文件里有意义。**Trace 就是把「同一次运行」变成可 join 的标识。**

## 1 模型

Trace 是一次运行的 **DAG**，节点是 Span。

| 概念 | 定义 | 代码名 |
|---|---|---|
| Trace | 一次运行的全部 Span，共享一个 16 字节 `trace_id` | `TraceID` |
| Span | 一段有开始、结束、名字、种类、属性的工作 | `Span` |
| TraceContext | `trace_id` + 当前 `span_id` + 采样位 + `tracestate` | `SpanContext` |
| 根 Span | 没有父的 Span；一个 Trace 在正常情况下一个根 | `parent_span_id` 为空 |
| 子 Span | 由父 Span 的 context 派生 | 父子关系只由 context 传播 |

三条硬规则：

1. **父只能由 context 给出。** 子 Span 从 `ctx` 里已有的 SpanContext 派生；不许手写
   `parent_span_id`，不许把两个无关的 Trace 拼在一起。
2. **没有合法 context 就是根。** 入站请求缺 `traceparent`、格式不对、`trace_id` 全零，
   一律新开一个 Trace，不猜、不继承上一条请求。
3. **Span 只记录，不授权。** 有 `trace_id` 不代表这次调用被允许；权限、可逆性、
   CAS 各自独立判定，见 §6。

已接线的 Span 名字：

| 名字 | 种类 | 谁开 | 属性 |
|---|---|---|---|
| `session.send` | `SPAN_KIND_SERVER` | `mcpserver.Server.startSession`（`new` / `send` / `append` / `compact` / `clear` / `kill` 入口） | `session.operation`、`session.id`、`gen_ai.provider.name`、`gen_ai.request.model` |
| `model.chat` | `SPAN_KIND_SERVER` | `modelserver` 的 `handleChat` | `gen_ai.provider.name`、`gen_ai.request.model`、`gen_ai.request.stream`、`reassay.configuration_id` |
| `tool.execute` | `SPAN_KIND_INTERNAL` | `executor.Execute` | 工具名、`call_id`、`session_id` |
| `<component>.http` | `SPAN_KIND_SERVER` | `telemetry.Recorder.Middleware` | method、`url.path`、`reassay.component` |

层级是：

```
mcpserver.http          （入站请求没有合法 traceparent 时是根）
  └── session.send
        ├── tool.execute
        │     └── world.commit   （未实现）
        └── modelserver.http     （跨进程，由 W3C traceparent 连上）
              └── model.chat
```

`<component>.http` 是每个进程自己的入站根；正常 UI 请求没有上游 `traceparent`，所以
`host.http` / `mcpserver.http` / `modelserver.http` 各自是根。`send` 调 Model Server
时注入 `traceparent`，对端的 `modelserver.http` 因此成为 `session.send` 的子，
`model.chat` 再挂在它下面；不能把 `model.chat` 直接画成 `session.send` 的子而省掉
HTTP 这一层。

`world.commit` 是可选子节点，因为读工具、被拒绝的工具、纯查询都不写链。它目前
只是债务：链记录能对上 `tool.execute`，但对不上写门内部的提交阶段。

子代理不另开 HTTP 入口，所以没有独立的 `session.send` 根；它的 `model.chat` 与
`tool.execute` 仍挂在父 `send` 的 Span 下，靠子会话事件里的 `session.id`、
`parent`、`depth` 区分。压缩 `compact` 与清空 `clear` 各有一条自己的
`session.send` Span（`session.operation=compact/clear`），不伪造子代理的父 Span。

## 2 三条记录怎么 join

join 键是 `(trace_id, span_id)` 这一对，不是单独一个。

| 记录 | 有 `trace_id`/`span_id` 吗 | 说明 |
|---|---|---|
| 链记录 `chain.jsonl` | 有 | `Record.TraceID` / `Record.SpanID`，写进 `hash` 的摘要输入 |
| `kernel.Receipt` | 有 | 从 `RecordMeta` 带出，返回给调用方 |
| `executor.Operation` | 有 | `tool.execute` 开始时写入，随后原样交给 Executor |
| 会话事件 `store.Event` | 有 | `Event.TraceID` / `Event.SpanID`，append 时由 `telemetry.TraceIDs(ctx)` 写入 |
| `store.Operation` | 有 | `mcpserver` 的 `storeOperation` 从 `executor.Operation` 复制这两个字段 |
| SSE `event.data` | 有 | 直接把整条链记录序列化进 `data`，所以带 trace 字段 |

因此现在能回答「这条链记录属于哪个 `tool.execute`」，也能回答「这条会话事件属于
哪次 `session.send`」。`world.commit` 还没有，写门内部的提交阶段仍只有链记录。

`span_id` 指向**产生这次写入的那个 Span**，不指向链记录本身。链记录没有自己的 Span；
它的顺序由 `prev` 与 `seq` 决定，不由 Trace 决定。

## 3 传播契约

格式与提取规则依据 [W3C Trace Context](https://www.w3.org/TR/trace-context/)；
Span / SpanContext / 父由 context 传播的语义依据
[OpenTelemetry Trace API](https://pkg.go.dev/go.opentelemetry.io/otel/trace)。

### 3.1 入站

HTTP 服务端用 `Recorder.Middleware` 包住 handler：

1. 从请求头按 W3C Trace Context 提取 `traceparent` 与 `tracestate`；
2. 提取失败或缺失 → 以新根开始，不返回错误；
3. 开一个 `<component>.http` 的 SERVER Span，把新 context 放进 `req.Context()`。

### 3.2 出站

进程内调用用 context 传；跨进程 HTTP 调用用 `Recorder.Inject(ctx, header)` 写回
`traceparent`，`tracestate` 只在原本存在时透传。没有 context 的调用不发头，
下游因此新开根——这是允许的，不伪造。

### 3.3 回写

`Middleware` 把自己这个 SERVER Span 的 `traceparent` 写进**响应头**，方便调用方
对上号。写端点的 JSON 回执另外带 `trace_id`/`span_id` 字段；这是各端点自己加的，
不是中间件的通用行为。

### 3.4 无效与缺失

| 情况 | 行为 |
|---|---|
| 无 `traceparent` | 新根，正常处理 |
| 版本不是 `00` | 按 W3C 规则不解析，新根 |
| `trace_id` 全零或长度不对 | 新根 |
| `tracestate` 存在 | 原样透传，不解释内容 |
| 只有 `tracestate` 没有 `traceparent` | 丢弃，新根 |

## 4 存储

轨迹是**每进程一个 JSONL 文件**，不是数据库：

```
<世界根>/.reassay/traces/<pid>-<startUnixNano>.jsonl        host / mcpserver
<Home>/.reassay/modelserver/traces/<pid>-<startUnixNano>.jsonl  modelserver
```

`modelserver` 是每台机器一份，不属于某个世界，所以轨迹落在它自己的状态目录
（`REASSAY_HOME` 设置时是 `$REASSAY_HOME/modelserver/traces`）。两个位置都是
「进程打开时建目录、退出时关文件」，文件名里的 `<pid>` 与启动纳秒保证同机多进程
不覆盖。

- 目录 `0755`，文件 `0600`；文件以 `O_APPEND|O_CREATE|O_WRONLY` 打开。
- 一行一个 Span，`SimpleSpanProcessor` 在 `Span.End()` 时同步写出；不批量、不丢缓冲。
- 不用 OTLP，不注册全局 provider：只有拿到 `Recorder` 的 context 才会记录。
- 关闭时 `provider.Shutdown` 有 3 秒上限，然后关文件。

每行的字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| `traceId` | string | 32 位小写十六进制 |
| `spanId` | string | 16 位小写十六进制 |
| `parentSpanId` | string，省略 | 根 Span 没有这个字段 |
| `name` | string | Span 名 |
| `kind` | string | `SPAN_KIND_INTERNAL` / `SERVER` / `CLIENT` / `PRODUCER` / `CONSUMER` / `UNSPECIFIED` |
| `startTimeUnixNano` | string | 十进制纳秒；字符串避免 JSON 数字精度丢失 |
| `endTimeUnixNano` | string | 同上 |
| `attributes` | object，省略 | 值统一转成字符串 |
| `status.code` | string | `STATUS_CODE_UNSET` / `OK` / `ERROR` |
| `events` | array，省略 | `{name, timeUnixNano}`；错误用 `RecordError` 记 |

没有 `resource`、没有 `instrumentation_scope`、没有 `links`。要加先改
`spanRecord` 与本文，再改测试。

## 5 采样与导出

采样器固定 `AlwaysSample`。理由不是「数据少」，而是三条具体的：
1. 这是**本地溯源**，不是指标管道：样本丢失等于链条断裂，无法事后补采。
2. 一次会话的 Span 数量由工具调用决定，上限已被 `MaxSteps` 与链长度约束。
3. 采样决策一旦发生就必须在 `traceparent` 里传播；部分采样会让「父子都在、中间缺失」
   看起来像实现错误。

没有 OTLP exporter、没有远端收集器、没有采样率配置。接远端是另一个决定，本文不预支。
采样位仍按 [W3C Trace Context](https://www.w3.org/TR/trace-context/) 的规则随
`traceparent` 传播；相关 API 语义见
[OpenTelemetry Trace API](https://pkg.go.dev/go.opentelemetry.io/otel/trace)。

## 6 与并发正确性的关系

Trace 与写门解决的是两个不同问题，不能互相替代：

| | Trace | 写门 |
|---|---|---|
| 保证 | 因果可追：谁由谁触发 | 状态正确：谁先写、写不写得进去 |
| 顺序来源 | 父子 Span + 时间戳 | `seq` + `prev` 哈希链 |
| 冲突处理 | 不处理 | `base` CAS 与锁内 `prev` 校验，冲突返回 409 |
| 失败后果 | 少一条线索 | 世界可能停在半途，靠 `pending.json` 报出 |

具体地：

- **Span 的父子是 happens-before 的观察证据。** 父 Span 结束前子 Span 开始，说明调用
  在同一因果路径上；它不保证两个并发写谁先落盘。
- **链的 `prev` 才是写顺序。** 谁拿到写锁、谁先 append，谁就在前面。Trace 不参与这个
  判定，也不能用来重排记录。
- **trace 字段进摘要。** `trace_id`/`span_id` 是 `hash` 的输入，append 后不可改；所以
  一条记录声称的因果不能事后伪造。但摘要只证明「这行没被改」，不证明「这个 Span
  真的执行过」。
- **不能用 Trace 代替锁或 CAS。** 两个请求可以有同一个父 Span 却同时写同一路径；
  没有 `base` 校验与锁内检查，后写的仍然会覆盖先写的。

## 7 隐私

轨迹文件与世界同目录，权限 0600，但仍然按「会被拷走」对待：

- 不记提示词正文、不记模型输出正文、不记文件内容、不记密钥与令牌。
- 属性只放标识与结构化事实：工具名、`call_id`、`session_id`、路径、状态码。
- 路径可能含用户目录名；这是必要信息，不额外脱敏，但文档必须说明。
- 错误事件只记错误类型与短消息，不回传完整堆栈到轨迹文件。

## 8 现状与债务

| 项 | 现状 | 影响 |
|---|---|---|
| `world.commit` 子 Span | 未实现 | 链记录能对上 `tool.execute`，但对不上写门内部的提交阶段 |
| 界面显示 | 未实现 | 三个视图都不显示 `trace_id`/`span_id`，见 [`UI.md`](UI.md) §2 ④ |
| 按 trace 查询 | 未实现 | 没有 `/api/traces`，界面也没有过滤入口；只能读 JSONL 或按链记录翻 |
| OTLP / 远端收集 | 未实现 | 只有本地 JSONL；没有 exporter、没有采样率配置 |
| 全局 provider | 未采用 | 只有拿到 `Recorder` 的 context 才记录；`cmd/undo` 等 CLI 不产生轨迹 |

`go test ./telemetry` 覆盖父子关系、跨服务 `traceparent` 往返、JSON 字段与文件权限；
`host` / `mcpserver` / `modelserver` / `llm` 的 `trace_test.go` 覆盖各自入口的落库与
注入。表格里的查询、界面与提交阶段缺口不在这些测试范围内。

## 9 验收

改这一层时，至少满足：

1. `cd go && go test ./telemetry ./host ./mcpserver ./modelserver ./llm -count=1` 通过。
2. 子 Span 的 `parentSpanId` 等于父 Span 的 `spanId`，且两者 `traceId` 相同。
3. 跨进程：调用方 `Inject` 的 `traceparent` 被服务端 `Middleware` 接受，服务端 Span
   与调用方 Span 同 `traceId`、父为调用方 `spanId`。
4. 无头或非法 `traceparent` 时新开根，不报错、不继承旧 Trace。
5. 轨迹文件权限为 0600，每行是合法 JSON，字段名与 §4 一致。
6. 链记录的 `trace_id`/`span_id` 改动后 `hash` 校验失败——即字段确实在摘要里。
