# HTTP API

> 本文是系统对外的 HTTP 契约：界面 BFF（`hostserver` / `reassay`）、本地注册与
> BYOK、上下文推导服务。模型服务自己的 `/v1/*` 在
> [`MODELSERVER.md`](MODELSERVER.md) §1，不在这里重复。
>
> 只列**已注册**的路由。没有的路由不要写成「预留」；预留会变成假接口。

## 0 三个服务面

| 服务 | 监听 | 状态 | 谁调 |
|---|---|---|---|
| `hostserver` / `reassay` | 回环，默认随机端口 | 无状态；静态资源 + BFF | 浏览器 |
| `contextserver` | 回环，默认 `127.0.0.1:8791` | 每个工程一份：推导、读凭据、执行 | host（尚未接）/ 运维 |
| `modelserver` | 回环，默认 `127.0.0.1:8790` | 每台机器一份：密钥、位置、用量 | contextserver / `cmd/msg` |

三者只监听回环。进程间鉴权用启动时生成的 token 文件（0600），不是用户密码。

## 1 host / BFF

### 1.1 约定

- 写端点（POST）要求同源且带 `X-Reassay: 1`，缺了返回 403；`OPTIONS` 不回应，
  避免把 CORS 预检变成攻击面。GET 没有同源检查，只靠回环监听。
- 请求体是 JSON；错误统一 `{"error":"…"}`，HTTP 状态码表达类别。
- 读接口不取写锁；可能看到一组写的中途状态。这是已知边界，不是原子读。
- SSE 长连接由 `Server.Close` 收尾；`?check=1` 时前端不连事件流。

### 1.2 接口表

| 方法 | 路径 | 作用 | 关键返回 |
|---|---|---|---|
| GET | `/api/workspace` | 当前世界与链头 | `{root, chain:{head,hash,pending}, running, time}` |
| GET | `/api/sessions` | 会话列表 | `[{id,title,time,events}]` |
| GET | `/api/sessions/{id}` | 单个会话的事件全量 | 事件数组；不存在 404 |
| GET | `/api/chain` | 链记录，`seq` 降序 | `?before=&limit=`，默认 100 / 上限 500 |
| GET | `/api/chain/{seq}` | 单条链记录 | 记录；不存在 404 |
| GET | `/api/files` | 目录直接子项 | `?path=`，不递归 |
| GET | `/api/file` | 文件正文 + 摘要 | `?path=`；>512 KiB 截断 |
| POST | `/api/file` | 受控保存 | `{path,text(base64),base}` → `{seq,hash,stamp,changed}` |
| GET | `/api/sync` | 补账基线状态 | `{baseline,time}` |
| POST | `/api/sync` | 人工/IDE 改动补账 | 一条 `group` 的链记录 |
| GET | `/api/events` | SSE 事件流 | `?after=`；`source` 目前只有 `actual` |
| GET | `/api/setup` | 注册状态，不含密钥 | `{registered,profile,provider:{…,key_hint},key_set,config_path}` |
| GET | `/api/setup/providers` | 厂商目录 | `{providers:[{vendor,wire,base,env}]}` |
| POST | `/api/setup/profile` | 本地注册/更新 profile | 与 `GET /api/setup` 同形状 |
| POST | `/api/setup/provider` | 保存 BYOK | 状态 + `key_hint` |
| POST | `/api/setup/check` | **格式**检查，不出网 | `{ok,mode:"format",checks[],note}` |

未知 `/api/*` 返回 404；`/` 返回嵌入的静态资源。

### 1.3 受控保存

```
GET  /api/file?path=p        → 正文 + digest（base）
POST /api/file {path,text,base}
  → 文件锁
  → checkBase：base 空 = 文件必须不存在；不匹配 → 409（世界不动、链不增）
  → 已存在则算最小窗口；否则创建
  → Begin → 算逆元 → Apply → 追加链 → 保存时钟 → End
  → {seq, hash, stamp, changed}
```

CAS 的语义是「保存不覆盖未读过的版本」。`base` 不是可选的优化，是丢失更新防护。

### 1.4 补账

```
POST /api/sync
  → 文件锁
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

## 2 上下文推导服务

```
contextserver -root . -addr 127.0.0.1:8791 [-db <会话库>]
              [-model http://127.0.0.1:8790] [-model-token-file <文件>]
              [-owner <名>] [-project <名>]
```

| 方法 | 路径 | 作用 |
|---|---|---|
| GET | `/v1/health` | `{ok, root, chain, sessions}` |
| GET | `/v1/context?session=&budget=` | 从会话、链、世界推导一轮文本（derived prompt） |
| POST | `/v1/exec` | 推导 → 问模型 → 执行工具 → 记回会话；循环 |
| POST | `/v1/read` | 记一次读：`{session,path,via,call,lines,bytes}` |
| GET | `/v1/reads?session=` | 该会话的读账 |

除 `/v1/health` 外都要求 Bearer token。

### 2.1 推导文本的四段

这里的「Context」是历史 API 名，返回的是给模型这一轮用的 **derived prompt 文本**，
不是 Assay 的 Context（生效配置）。顺序就是可信度：

1. **目标**：最近一条用户消息。
2. **世界**：链头。
3. **改过什么**：链尾 200 条里每个路径的最后一条。
4. **读过什么**：会话里的读事件，同一路径只留最新一版；世界已变时标 `[已变]`。

裁剪顺序：先丢最老的读，再动目标。目标被截断时 `truncated:true`，丢掉的读条目
数在 `dropped_reads` 里报出——悄悄丢，模型会以为自己看过。

推导文本里不出现模型没读过的文件正文；出现就等于替它做了一个它不知道自己做了的
观察。

### 2.2 `/v1/exec`

```json
{"session":"s1","prompt":"把 a.txt 改对","provider":"openai","model":"gpt-x","max_steps":8}
```

- `prompt` 非空时先 append 一条 user 事件。
- `provider` / `model` 缺省用启动参数。
- `max_steps` 缺省 8，硬上限 32。
- 每一步：推导文本 → `POST /v1/chat` → 无工具调用则结束；有则逐个执行，
  结果拼回下一轮消息。
- 返回 `{session,text,steps,stopped,records,reads,executions,usage,ms}`。
- `stopped` 只有 `done` 与 `max_steps`；`max_steps` 不是静默截断。

**边界**：历史只回放 user/assistant 的文本；上一轮的 tool 事件不跨请求拼回协议，
因为会话保存的是结果、不是完整协议形状。执行走文件管理器，**不经过**
`kernel.Apply`；没有门锁与组内原子。

## 3 本地注册

「注册」是本地 profile，不是云账户。没有账号服务器、没有密码/邮箱/找回，也不把
注册信息发到远端。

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

## 4 BYOK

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
<Home>/reassay/
  setup.json       0600  显示名、owner/project、世界根；不含密钥
  credential.json  0600  当前厂商 + 密钥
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
| 400 | 请求体坏、缺必填、名字/路径不合法 |
| 401 | 缺 token 或 token 不匹配（服务间） |
| 403 | 缺 `X-Reassay` 或跨源（host 写端点） |
| 404 | 会话/链记录/路径不存在 |
| 409 | `base` 过期；或同 request id 不同内容 |
| 413 | 请求体过大 |
| 503 | 依赖服务未配置（例如 modelserver 地址为空） |

错误响应不包含宿主绝对路径、密钥、内部堆栈。引擎错误在边界处剥掉世界根，
只留世界相对路径。

## 6 还没接的

- `/api/ask`、`/api/approve`、`/api/undo` 不存在；注册完还不能真正发一轮。
- `POST /api/file` 已存在，但界面保存按钮还没接。
- `hostserver` 不 import `modelserver` / `contextserver`：界面看不到 `/v1/context`，
  也没有按钮调 `/v1/exec`。
- `cmd/msg` 仍自己 `new llm.Client`，不走 modelserver。
- 没有从 `setup.json` 自动打开世界；`-root` 仍由命令行决定。
