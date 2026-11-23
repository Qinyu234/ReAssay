# HTTP API

> 本文是系统对外的 HTTP 契约：界面 BFF（`hostserver` / `reassay`）、本地注册与
> BYOK、MCP Server（模型接口）。模型服务自己的 `/v1/*` 在
> [`MODELSERVER.md`](MODELSERVER.md) §1，MCP 的语义在 [`MCP.md`](MCP.md)。
>
> 只列**已注册**的路由。没有的路由不要写成「预留」；预留会变成假接口。

## 0 三个服务面

| 服务 | 监听 | 状态 | 谁调 |
|---|---|---|---|
| `hostserver` / `reassay` | 回环，默认随机端口 | 用户态对象索引 + Configuration 版本 + 静态资源 + BFF；存在 `<Home>/.reassay/` | 浏览器 |
| `mcpserver` | 回环，默认 `127.0.0.1:8791` | 每个工程一份：Session 四操作、Context 编译、操作转发、Compact | host 的代理端点 / 运维 |
| `modelserver` | 回环，默认 `127.0.0.1:8790` | 每台机器一份：密钥、位置、用量、Configuration 绑定、能力目录 | mcpserver 的模型客户端 |

三者只监听回环。进程间鉴权用启动时生成的 token 文件（0600），不是用户密码。

## 1 host / BFF

### 1.1 约定

- 写端点（POST / PATCH / DELETE）要求同源且带 `X-Reassay: 1`，缺了返回 403；
  `OPTIONS` 不回应，避免把 CORS 预检变成攻击面。GET 没有同源检查，只靠回环监听。
- 请求体是 JSON；错误统一 `{"error":"…"}`，HTTP 状态码表达类别。
- 读接口不取写锁；可能看到一组写的中途状态。这是已知边界，不是原子读。
- 写端点共用 `world.Chain.WithWriteLock` 这一把锁；`kernel.Receipt` 与
  `fileSaveResponse` 都带 `trace_id`/`span_id`（`omitempty`），所以响应回执会带。
  链记录与 SSE 的 `event.data` 也带同一对标识。见 [`TRACE.md`](TRACE.md) §2。
- SSE 长连接由 `Server.Close` 收尾；`?check=1` 时前端不连事件流。

### 1.2 接口表

| 方法 | 路径 | 作用 | 关键返回 |
|---|---|---|---|
| GET | `/api/workspace` | 当前世界与链头 | `{root, chain:{head,hash,pending}, running, time}` |
| GET | `/api/sessions` | 会话列表 | `[{id,title,time,events}]` |
| POST | `/api/sessions` | 代理 MCP 新建会话 | 原样转发上游 JSON；未配置 503，连不上 502 |
| GET | `/api/sessions/{id}` | 单个会话的事件全量 | `{id,title,time,parent,root,depth,kind,provider,model,events}`；不存在 404 |
| GET | `/api/chain` | 链记录，`seq` 降序 | `?before=&limit=`，默认 100 / 上限 500 |
| GET | `/api/chain/{seq}` | 单条链记录 | 记录；不存在 404 |
| GET | `/api/files` | 目录直接子项 | `?path=`，不递归 |
| GET | `/api/file` | 文件正文 + 摘要 | `?path=`；>512 KiB 截断 |
| GET | `/api/references` | 文件级引用索引：`引用` / `被引用` | `?path=&line=` → `{path,line,outgoing:[{path,line,text,kind}],incoming:[…],truncated}` |
| GET | `/api/objects` | 用户态对象：Workspace / Project / Experiment | `{workspaces:[],projects:[],experiments:[]}`；`?kind=` 时 → `{objects:[]}` |
| POST | `/api/objects` | 建一个用户态对象 | 201 + 对象；Kind/Name/Root 校验失败 400 |
| GET | `/api/objects/{id}` | 单个对象 | 对象；不存在 404 |
| PATCH | `/api/objects/{id}` | CAS 更新；`expectedVersion` 不符 409 | 更新后的对象 |
| DELETE | `/api/objects/{id}` | 只删这一行用户态对象 | 204；不级联删除 File/Session/Configuration |
| GET | `/api/configurations` | Configuration 列表 | `{configurations:[{id,name,latestRevision,createdAt,updatedAt}]}` |
| POST | `/api/configurations` | 建 Configuration 并发布第 1 版 | 201 `{configuration,revision}` |
| GET | `/api/configurations/{id}` | 当前 Configuration 与最新版本 | `{configuration,revision}`；不存在 404 |
| GET | `/api/configurations/{id}/revisions` | 不可变版本历史，新版本在前 | `{revisions:[{revision,createdAt}]}` |
| GET | `/api/configurations/{id}/revisions/{revision}` | 指定历史版本 | `{configuration,revision}`；不存在 404 |
| POST | `/api/configurations/{id}/revisions` | CAS 发布新版本 | 201 `{configuration,revision}`；`expectedRevision` 不符 409 |
| GET | `/api/personas` | Persona 目录 | `{personas:[{id,name,description,revision,skills:[{id,revision}]}]}` |
| POST | `/api/personas` | 新建 Persona | 201 `{persona}`；`expected` 必须为 0，已存在 409 |
| GET | `/api/personas/{id}` | Persona 详情与展开技能 | `{persona,skills:[…],tools:[…]}`；`?revision=`；不存在 404 |
| POST | `/api/personas/{id}/revisions` | CAS 发布 Persona 新版本 | 201 `{persona}`；`expected` 不符 409，未知 skill 400 |
| GET | `/api/skills` | Skill 目录 | `{skills:[{id,name,description,revision,tools}]}` |
| POST | `/api/skills` | 新建 Skill | 201 `{skill}`；`expected` 必须为 0，已存在 409 |
| GET | `/api/skills/{id}` | Skill 详情 | `{skill}`；`?revision=`；不存在 404 |
| POST | `/api/skills/{id}/revisions` | CAS 发布 Skill 新版本 | 201 `{skill}`；`expected` 不符 409 |
| POST | `/api/sessions/{id}/send` | 代理 MCP 发送消息 | 原样转发状态码与 JSON（200/400/409/500/502/503）；未配置 503，连不上 502 |
| POST | `/api/sessions/{id}/compact` | 代理 MCP 压缩会话 | 原样转发上游状态码与 JSON；未配置 503，连不上 502 |
| POST | `/api/sessions/{id}/clear` | 代理 MCP 终止会话 | 原样转发上游状态码与 JSON；未配置 503，连不上 502 |
| POST | `/api/file` | 受控保存 | `{path,text(base64),base}` → `{seq,hash,stamp,changed}` |
| POST | `/api/file/rename` | 受控重命名 | `{from,to}` → `{seq,hash,stamp,changed}`；目标已存在 409，父目录缺失 400 |
| POST | `/api/file/delete` | 受控删除（移入隐藏区） | `{path}` → `{seq,hash,stamp,changed}`；不存在 404 |
| GET | `/api/sync` | 补账基线状态 | `{baseline,time}` |
| POST | `/api/sync` | 人工/IDE 改动补账 | 一条 `group` 的链记录 |
| GET | `/api/events` | SSE 事件流 | `?after=`；`source` 目前只有 `actual` |
| GET | `/api/setup` | 注册状态，不含密钥 | `{registered,profile,provider:{…,key_hint},key_set,config_path}` |
| GET | `/api/setup/providers` | 厂商目录 | `{providers:[{vendor,wire,base,env}]}` |
| POST | `/api/setup/profile` | 本地注册/更新 profile | 与 `GET /api/setup` 同形状 |
| POST | `/api/setup/provider` | 保存 BYOK | 状态 + `key_hint` |
| POST | `/api/setup/check` | **格式**检查，不出网 | `{ok,mode:"format",checks[],note}` |

未知 `/api/*` 返回 404；`/` 返回嵌入的静态资源。

`/api/references` 只做**文件级**引用索引：`line` 可选出参、只回显，不按行过滤；
`outgoing` 是当前文件引用了谁，`incoming` 是谁引用了当前文件，`kind` 为
`link` / `import` / `path`。索引只读可见的文本文件，上限 1000 个文件、8 MiB、
单文件 512 KiB，每个方向最多 200 条；触顶时 `truncated:true`。路径均为世界相对
路径，不返回宿主绝对路径。

`/api/objects` 是弱联系对象索引：三种对象各自独立，`workspaceId` / `projectId` /
`sessionIds` / `candidateConfigurationIds` 等引用可选、非包含、非级联。删除一个
对象只删这一行；被它引用的对象保留，引用可以悬空，界面标成「未解析」。写操作
要求 `X-Reassay: 1`，CAS 用 `expectedVersion`，冲突返回 409。

`/api/configurations` 是 Configuration 内核对象。一个 Configuration 有稳定 `id`，
每次发布产生一个不可变 `revision`（从 1 递增）；历史版本只追加、不修改、不删除。
版本内容是：

```json
{"provider":"openai","model":"gpt-x","persona":"architect",
 "instructions":["instruction_a"],
 "components":[{"kind":"mcp","id":"mcp_a","version":"1.2"}],
 "budget":{"contextTokens":32000,"maxSteps":8,"concurrency":3},
 "params":{"temperature":0.7,"maxOutput":2048,"thinking":"medium"}}
```

`instructions` 是已启用 Instruction 的标识列表，不在这里存规则正文；规则正文属于
Instruction 对象，尚未建模。`provider` / `model` / `persona` 可为空（草稿）；`kind`
只能是 `mcp` / `skill` / `tool` / `persona`；`thinking` 只能是空、`low` / `medium` / `high`。
发布带 `expectedRevision`，不匹配返回 409，不自动合并。存储默认在 `objects.json`
同目录的 `configurations.json`，由 `host.Config.ConfigurationsPath` 覆盖；目录 0700、
文件 0600。`modelserver` / `mcpserver` 在每次解析绑定前重读该文件，所以发布
新版本后不需要重启服务。

Persona / Skill 目录固定从世界根的 `.reassay/personas.json` 读取（不是 Setup 目录），
host 每次请求重新打开并 `Reload`，不缓存；`Reload` 失败时读接口 500、写接口直接失败
不落盘。两者都是不可变版本：`revision` 从 1 递增，`0` 表示
最新版；读详情的 `?revision=` 省略即取最新，非法值 400，不存在 404。写入口都要求
`X-Reassay: 1` 且同源；新建用 `expected=0`，发布新版本用必填的正 `expected`，不匹配
409、参数非法 400、Persona 引用未知 Skill 400。`POST /api/sessions`、`POST /api/sessions/{id}/send`、
`POST /api/sessions/{id}/compact`、`POST /api/sessions/{id}/clear` 只做 MCP 代理：
请求体原样转发（空体发 `{}`），带 `Authorization: Bearer`，上游状态码与 JSON 原样
返回；`-mcp` 为空时 503，连接失败 502，token 文件读取失败 500。send 额外要求请求体
是合法 JSON（否则 400），且不强制客户端带 `Content-Type`。

### 1.3 受控保存与文件生命周期

```
GET  /api/file?path=p        → 正文 + digest（base）
POST /api/file {path,text,base}
  → 链锁（kernel.withLock）
  → checkBase：base 空 = 文件必须不存在；不匹配 → 409（世界不动、链不增）
  → Begin：写 pending.json
  → 算逆元 → Apply → 追加链（锁内 Checkpoint + fsync）→ 保存时钟 → End
  → {seq, hash, stamp, changed}

POST /api/file/rename {from,to}
  → 链锁
  → from 必须存在；to 必须不存在，或与 from 指向同一目录项（仅大小写变化）；
    to 的父目录必须已存在
  → Begin → fs.mv(from,to) 与逆元 → Apply → 追加链 → End
  → {seq, hash, stamp, changed}

POST /api/file/delete {path}
  → 链锁
  → 只接受可见的普通文件；目录、缺失路径 → 4xx（世界不动、链不增）
  → Begin → fs.rm(path) 与逆元（前像摘要）→ Apply → 追加链 → End
  → {seq, hash, stamp, changed}
```

CAS 的语义是「保存不覆盖未读过的版本」。`base` 不是可选的优化，是丢失更新防护。

重命名是原子的 `fs.mv`，链上逆元把目标换回原路径。同一文件仅改变大小写是允许的；
目标是已存在的另一个文件或目录时 409 `目标已存在`，源缺失时 404，父目录缺失或
路径越界时 400。删除是 `fs.rm`：文件移入世界根的 `.reassay` 隐藏区，内容进入
对象库，链上逆元 `fs.rm_undo` 带前像摘要，可沿链恢复；它不删除对象库内容，也不是
「永久删除」。删除后对同一路径再次保存（`base` 空）会创建新文件并清掉隐藏标记，
作为新文件入链。两个端点都要求 `X-Reassay: 1` 且同源，与 `POST /api/file` 相同。

### 1.4 补账

```
POST /api/sync
  → 链锁
  → 读 baseline.json（没有就只建基准，created:true）
  → 拍当前世界 → 与基准比较
  → 删除的先写回前像，再生成正逆对（不重放）
  → Begin → 追加一条记录（一个 group）→ 保存基准 → End
```

补账是「世界已经被外部程序改完，只补记录」；它不重放用户操作。第一次补账只建
基准，之前发生过的改动无从知道——必须在调用前说清。

### 1.5 SSE

```
event: chain/record
data: {"seq":12,"type":"chain/record","time":…,"data":{…record…},"source":"actual"}
```

事件只表示「链上多了一条实际发生的记录」；模型的声称、用户的审批、系统的推导
不混进这条流。界面按来源分栏显示。断流补不齐时发 `event: gap` 与
`{"skipped":n}`，不静默跳号。

## 2 MCP Server（模型接口）

```
mcpserver -root . -addr 127.0.0.1:8791 [-db <会话库>]
          [-model http://127.0.0.1:8790] [-model-token-file <文件>]
          [-configurations <配置库>] [-personas <人格库>]
          [-provider <默认厂商>] [-model-name <默认模型>]
          [-allow-irreversible] [-owner <名>] [-project <名>]
```

| 方法 | 路径 | 作用 |
|---|---|---|
| GET | `/v1/health` | `{ok, root, chain, sessions}` |
| GET | `/v1/sessions` | `{sessions:[{id,project,cwd,provider,model,created_at,events}]}`；`events` 是条数 |
| POST | `/v1/sessions` | `new`：`{cwd,provider,model}`；provider/model 必须能从请求或启动参数确定 |
| GET | `/v1/sessions/{id}` | 单会话头部与全量事件；不存在 404 |
| POST | `/v1/sessions/{id}/append` | `append`：追加一个事件；`seq` 必须为 0，`type=kill` 走 kill 端点 |
| POST | `/v1/sessions/{id}/send` | `send`：追加输入 → 编译 Context → 问模型 → tool_calls 交给 Executor → 结果 append |
| POST | `/v1/sessions/{id}/compact` | `compact`：`{keep_last,max_tokens,configuration}`；追加摘要边界，不改旧事件 |
| POST | `/v1/sessions/{id}/clear` | `clear`：`{reason}`；等价 kill，已终止时幂等 200 |
| POST | `/v1/sessions/{id}/kill` | `kill`：`{reason}`；后续 append/send/compact 返回 409 |

没有 `/v1/context`、`/v1/exec`、`/v1/read`、`/v1/reads` 这些旁路。Session 的模型操作
仍是 `new` / `append` / `send` / `kill`；`compact` / `clear` 是维护操作，不是新会话，
也不改写历史。`send` 的 session id 只从路径取。除 `/v1/health` 外都要求 Bearer token。

`-configurations` 空表示禁用 Configuration 绑定；非空时打开该 JSON 库。
`-personas` 默认 `<root>/.reassay/personas.json`；目录只由 host 写，mcpserver 每次
send 前重读，写接口不在这里。`-allow-irreversible` 默认关闭：被分类为
`irreversible` 的调用在可逆性门被拒绝（例如 `git push`、`docker run`、未列为只读的
`curl`）；打开它表示明确接受「这些改动撤不回来」。它放行的是所有不可逆操作，不只是
外部程序。检查点本身是 `world.Checkpoint`（锁内逆元对校验），不是「没有实现」。

### 2.1 `send`

```json
{"prompt":"把 a.txt 改对","provider":"openai","model":"gpt-x",
 "max_steps":8,
 "configuration":{"id":"configuration_…","revision":3,"digest":"…"}}
```

- `prompt` 非空时先 append 一条 user 事件。
- `provider` / `model` 缺省用启动参数；给了 `configuration` 时再与 revision 绑定值
  核对，冲突返回 400。
- `configuration.revision` 为 0 表示最新版；`digest` 可选，给了就必须与
  `configuration.Digest` 一致，否则 409。
- `max_steps` 缺省用 `configuration.budget.maxSteps`，再缺省为 8，硬上限 32。
- 绑定 Configuration 时，工具来自 Persona 的 Skill 并集；`kind:"skill"` 组件按序
  追加，`kind:"tool"` 只能在并集内收窄，不能扩大。没有 Persona/Skill 时才保留旧式
  `kind:"tool"` 目录语义；没有组件表示全部注册工具。未知 Persona/Skill/工具都是
  400，不静默跳过。规则见 [`PERSONA.md`](PERSONA.md) §3。
- 每一步：编译 Context → 记一条 `context` 事件（配置 id/revision/digest、Persona
  id/revision/digest、实际工具名、Context 摘要）→ `POST /v1/chat` → 无工具调用则
  结束；有则逐项交给 Executor 解析成 Operation、鉴权、过可逆性门、执行，再把结果
  拼回下一轮消息。
- 返回 `{session,text,steps,stopped,records,reads,executions,usage,tps,total_tps,
  price,children,ms,capability,configuration,context_digest}`。
- `usage` 是整次 send 的累计值（含子代理）；`tps`/`total_tps` 用模型调用时间算，
  `ms` 是墙钟。未计价模型 `price.priced=false`、`cost_usd=0`；明细见
  [`TOKENS.md`](TOKENS.md)。
- `executions[]` 带 `{call,tool,exit,fs_seq,output,denied,operation}`；`operation`
  是统一信封（`kind/tool/path/command/reversibility/needs_checkpoint/residuals/
  reason/denied`）。被拒的调用不会执行，但会作为 tool 结果回给模型。
- `stopped` 只有 `done` 与 `max_steps`；`max_steps` 不是静默截断。

**解析边界**：Executor 只把模型的结构化 `tool_calls` 解析成 Operation；纯文本里的
“请执行……”不会被当成命令。解析失败、权限拒绝、不可逆拒绝都作为 tool 结果
写回 Session，世界不动。

**执行边界**：MCP Server 不 import `filesystem` / `bash` / `agent` / `perm` /
`reversibility`；这些只在 Executor。历史只回放 user/assistant 的文本；上一轮的
tool 事件不跨请求拼回协议。`conditional` 操作会标 `needs_checkpoint`，真正的门是
`world.Checkpoint`：它在 append 的锁内校验逆元对是否可恢复，不生成快照；
`irreversible` 默认拒绝，只有显式 `-allow-irreversible` 才放行。详见
[`FILESYSTEM.md`](FILESYSTEM.md) §4.2 与 [`MCP.md`](MCP.md)。

### 2.2 `compact` 与 `clear`

```json
POST /v1/sessions/{id}/compact
{"keep_last":6,"max_tokens":1200,
 "configuration":{"id":"configuration_…","revision":3}}
```

- `keep_last` 缺省 6，负数夹到 0；`max_tokens` 缺省 1200，硬上限 4096。
- 只压 `keep_last` 之前的历史；没有更早历史返回 400。
- 返回 `{session,from_seq,to_seq,summary,warning,usage,tps,total_tps,price,keep_last}`；
  摘要失败或没有 modelserver 时回退确定性摘要，带 `warning`、零用量。
- 追加一条 `type:"compact"` 事件，带边界与摘要；旧事件不改。

```json
POST /v1/sessions/{id}/clear
{"reason":"用户清空上下文"}
```

- 等价 `kill`；`reason` 缺省「用户清空上下文」。
- 返回 `{id,cleared:true,killed:true}`；已终止返回 200 且 `already:true`。
- 之后 `append` / `send` / `compact` 都是 409；界面应引导新建会话。

### 2.3 Context 组织

Context 由两部分拼成，Persona 部分在前：

1. Persona 的 `prompt`，按声明顺序拼接的 Skill `instructions`；
2. 基础推导的四段：目标、世界链头、最近改过的路径、会话里读过的路径。

顺序就是可信度；裁剪先丢最老的读，再动目标。Persona/Skill 指令不参与裁剪，也不
被模型没读过的文件正文污染。目标被截断时 `truncated:true`，丢掉的读条目数在
`dropped_reads` 里报出。`Revision.Instructions` 是 Instruction 标识列表，正文尚未
建模，因此当前不进入 Context；不要把它说成已生效的提示词。

`compact` 之后的基础推导只取“最近一条 compact 摘要 + 边界之后的尾部”，不重放被
压缩的旧事件。读凭据不是独立端点：Executor 的读结果由 `send` 以 `type:"read"`
事件 append。

## 3 本地注册

「注册」是本地 profile，不是云账户。没有账号服务器、没有密码/邮箱/找回，也不把
注册信息发到远端。注册只要求 profile；BYOK 是独立、可选的步骤，没有密钥也能
完成注册并浏览世界/链/会话。

```json
POST /api/setup/profile
{"name":"Alice","owner":"alice","project":"reassay","workspace":"C:\\Work\\reassay"}
```

- `workspace` 空 → 用 host 的 `-root`。
- `owner` 空 → 当前系统用户名（去 `DOMAIN\` 前缀；不合法退回 `me`）。
- `project` 空 → `workspace` 的 base name。
- `name` 空 → 用 `owner`。
- 校验：`workspace` 必须存在且是目录；`owner` / `project` 满足路径段规则；
  `name` ≤ 80 字符。
- 错误 400：JSON 坏、世界根不存在/不是目录、名字不合法。

## 4 BYOK（可选）

BYOK 是独立、可选的步骤，可以跳过；没有密钥也能完成注册并浏览世界、链与会话。
需要真正发一轮请求时再配置。

```json
POST /api/setup/provider
{"vendor":"openai","model":"gpt-x","api_key":"sk-..."}
```

- `vendor` 可以是 `Vendors` 里的名字，也可以是 `http(s)://` 网关地址。
- `model` 必填，原样传给厂商。
- `api_key` 为空表示**沿用**已保存的密钥，但必须同 vendor；换 vendor 必须重填。
- 响应只给 `key_set:true` 与 `key_hint`（后四位），不返回密钥。

### 4.1 存储

```
<Home>/.reassay/
  setup.json       0600  显示名、owner/project、世界根；不含密钥
  credential.json  0600  当前厂商 + 密钥
  objects.json     0600  用户态对象索引
  configurations.json 0600  Configuration 与不可变 revision
```

- `<Home>` 默认 `~/.reassay`；`REASSAY_HOME` 可改。
- 目录 0700，文件 0600；写入用 temp + rename，半截文件不会变成「注册成功」。
- 密钥按**单厂商**保存：换厂商会覆盖上一条。
- 没有读密钥的端点，也没有导出；忘了就重新填。

### 4.2 安全边界

| 风险 | 处理 | 没做 |
|---|---|---|
| 任意网页 POST 回环 | `X-Reassay: 1` + 同源检查；`OPTIONS` 不回应 | 没有 token；同机进程可直接调 |
| 密钥进日志/响应 | 只给 `key_hint`；`setup.json` 不含密钥 | 没有内存擦除、没有加密存储 |
| 路径穿越 | `owner`/`project` 用 `world.ValidSegment` | 没有校验 workspace 是否可写 |
| 把格式检查当连通测试 | `mode:"format"` + `note` 明说没出网 | 没有真实连通性测试 |

## 5 错误约定

| 状态 | 含义 |
|---|---|
| 400 | 请求体坏、缺必填、名字/路径不合法、重命名目标目录不存在 |
| 401 | 缺 token 或 token 不匹配（服务间） |
| 403 | 缺 `X-Reassay` 或跨源（host 写端点） |
| 404 | 会话/链记录/路径不存在；重命名源或删除目标不存在 |
| 409 | `base` 过期；重命名目标已存在；`expectedRevision` 过期；configuration 摘要不符；同一 request id 不同内容；会话已终止 |
| 413 | 请求体过大 |
| 503 | 依赖服务未配置（例如 modelserver 地址为空） |

错误响应不包含宿主绝对路径、密钥、内部堆栈。引擎错误在边界处剥掉世界根，
只留世界相对路径。

## 6 还没接的

- `/api/ask`、`/api/approve`、`/api/undo` 不存在。撤销只有 `cmd/undo` CLI，它和写
  端点共用同一把链锁，但没暴露成 HTTP。
- Session 的 `new` / `send` / `compact` / `clear` 已由 host 代理到 mcpserver；
  `append` / `kill` 只有 mcpserver 直连端点，host 没有代理。`-mcp` 为空时界面发消息
  返回 503，这是“没有启动模型接口”，不是界面假装成功。
- `hostserver` 不 import `modelserver` / `mcpserver`：它只做 HTTP 代理，不内嵌模型
  调用，也不会替 mcpserver 伪造会话。
- Experiment 的创建能落对象，但运行、候选配置比较与结果还没有后端。
- `cmd/msg` 仍自己 `new llm.Client`，不走 modelserver；它是遗留 CLI，不是界面路径。
- 没有从 `setup.json` 自动打开世界；`-root` 仍由命令行决定。
- 没有 `/api/traces`，也没有按 trace 过滤链记录的参数；链记录里的 `trace_id`/
  `span_id` 只能从 `/api/chain` 或 SSE 的 `event.data` 里拿到。
- 没有 TUI；Edit 底部的终端区仍是未来工作，界面不提供假终端。
- Persona/Skill 目录只有 host 能写；mcpserver 只读并在每次 send 前重载。没有跨进程
  的目录锁，写冲突靠 `expected` 与原子替换。
- `Revision.Instructions` 只有标识，没有 Instruction 正文模型；不要把它当成已生效
  的提示词。
