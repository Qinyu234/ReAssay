# ReAssay

2026-11-22。基于 PI 开发。

发一条消息，拿回回答，再把这一轮追加进日志。

## 导航

每一层目录都有 README，作为该层的导航文件：

| 层 | 导航 | 回答什么 |
|---|---|---|
| 根 | 本文件 | 怎么跑、有哪些命令、已知偏差 |
| 规约导航 | [core/README.md](core/README.md) | 每篇设计文档回答什么问题、先读哪篇 |
| 对象与机制 | [core/OBJECTS.md](core/OBJECTS.md) | 六个弱联系概念、十种机制、可逆三类、MCP Server / Model Server / Executor |
| 产品设计 | [core/DESIGN.md](core/DESIGN.md) | 三视图 Edit/Brief/Assay、三个用户对象 Workspace/Project/Experiment、三个内核对象 File/Session/Configuration、原则、Trace/Bench |
| 文件系统 | [core/FILESYSTEM.md](core/FILESYSTEM.md) | 世界、解析→原子、17 条注册指令、可逆性、链、并发 |
| 外部程序 | [core/TOOLS.md](core/TOOLS.md) | 工具链与效果程序；git/cargo/docker/curl 怎么跑、怎么记 |
| 模型服务 | [core/MODELSERVER.md](core/MODELSERVER.md) | 模型网关、座位、用量、provider/wire 差异 |
| Persona / Skill | [core/PERSONA.md](core/PERSONA.md) | 前置提示词、Skill 工具归属、版本与衰减 |
| Token / TPS / 价格 | [core/TOKENS.md](core/TOKENS.md) | 五类用量、成本、吞吐与价格表 |
| MCP / 模型接口 | [core/MCP.md](core/MCP.md) | Session 四操作与 compact/clear、Context 编译、子代理、tool_calls 转发边界 |
| HTTP API | [core/API.md](core/API.md) | host 路由、本地注册/BYOK、mcpserver 端点 |
| 界面 | [core/UI.md](core/UI.md) | 三视图、Assay 作为控制面、视觉规则、V1–V16 |
| 扩展场景与路线 | [core/UX.md](core/UX.md) | session/文件第一视角、时序图、多场景、P0/P1 |
| 扩展契约 | [core/EXTENDING.md](core/EXTENDING.md) | 注册指令/实体/复合指令改哪里、哪些还是缺口 |
| 命名空间 | [core/NAMESPACE.md](core/NAMESPACE.md) | 伪装根与路径规则 |
| 实现 | [go/README.md](go/README.md) | 代码长什么样、东西放哪、怎么测 |
| 入口 | [go/cmd/README.md](go/cmd/README.md) | 每个进程的职责与参数 |
| 界面实现 | [go/web/README.md](go/web/README.md) | 三视图的实现、数据流、V1–V16 |
| 证明 | [spec/README.md](spec/README.md) | Dafny 证了什么、没证什么 |
| 工具 | [tools/README.md](tools/README.md) | 检查器、截图、fuzz、mutation |

第一次读：本文件 → [core/OBJECTS.md](core/OBJECTS.md)（六个概念与机制）→
[core/DESIGN.md](core/DESIGN.md)（产品与内核边界）→ 按改动面选一篇：
改世界读 [core/FILESYSTEM.md](core/FILESYSTEM.md)，改外部程序读 [core/TOOLS.md](core/TOOLS.md)，
改模型服务读 [core/MODELSERVER.md](core/MODELSERVER.md)，改接口读 [core/API.md](core/API.md)，
改界面读 [core/UI.md](core/UI.md)。

## 直接打开

双击仓库根的 **`ReAssay.exe`**，默认打开 Wails v2.16.0 原生桌面窗口（标题 `ReAssay`，1200×760，最小 960×640），
不弹系统浏览器，也没有控制台窗口。首次启动自动弹出本地注册面板：**本地注册必填，BYOK 可选、可跳过**；
没有密钥也能注册、浏览世界、看链与会话。注册后，下次双击会用注册里填的 workspace 作为世界根（显式 `-root` 仍优先）。

默认桌面路径不监听回环端口：Go 二进制内嵌 `go/web` 的静态资源，相对 `/api/*` 请求由 Wails AssetServer 直接转给
`host.Server.Handler()`。它不是 Electron/Node，也不外挂系统浏览器；分发产物是单个 exe，依赖 Windows 10+ 的 WebView2 运行时。
需要 loopback 或浏览器时用 `-browser`（调试/兜底），`-no-browser` 只起服务并打印 URL；桌面模式在状态菜单里显示
`桌面轮询`，每 2 秒轮询 `/api/workspace`，SSE 只用于浏览器路径。

当前工作台能浏览真世界、看真链/真会话、管理 Configuration 与 Persona/Skill 的不可变
版本；文件新建/保存/重命名/删除、发消息、压缩、清空（终止）已经接到界面；
撤销与审批仍只有 CLI/未实现，界面只在区域级说明，不放假按钮。

当前 `ReAssay.exe`：21,706,240 bytes，SHA256 `DE623F2DC30E3E4D2E333FB878A22E2CAC652B7E7303432C0156F13DABD51F2F`。

## 跑

```sh
cd go
go run ./cmd/msg -model gpt-5.2 "你好"
```

密钥和默认厂商/模型从环境变量读（`OPENAI_API_KEY`、`LLM_PROVIDER`、`LLM_MODEL`，见 [.env.example](.env.example)）。

```sh
# 换厂商
go run ./cmd/msg -provider anthropic -model claude-x "你好"

# 自建网关：直接给地址，按 OpenAI 形状发
go run ./cmd/msg -provider http://127.0.0.1:8000/v1 -model local "你好"

# 带工具：可逆 bash + read/write/edit/todo
go run ./cmd/msg -model gpt-5.2 -tools "看一下当前目录"

# 写文件用 write 一次写完，不用八条 echo
#   模型会调 write(path="main.go", content="package main\n...")

# 撤销刚才那几步
go run ./cmd/undo            # 撤最后一条
go run ./cmd/undo -n 2       # 撤两条
go run ./cmd/undo -last      # 撤链尾那一组（一次工具调用的全部原子）
go run ./cmd/undo -g g1a2b3c4  # 撤指定的链尾组
go run ./cmd/undo -list      # 只列出指令链

# 从文件或 stdin
go run ./cmd/msg -model gpt-5.2 msg.txt
go run ./cmd/msg -model gpt-5.2 - < msg.txt

# 界面：只读 API + 写端点（补账、保存、重命名、删除已接）+ 内嵌界面
go run -tags production ./cmd/reassay -root .   # 开发：Wails 桌面窗口，带控制台（生产 tag 必需）
go build -tags production -trimpath -ldflags "-s -w -H=windowsgui" -o ../ReAssay.exe ./cmd/reassay   # 发布：单 exe，无控制台
go run ./cmd/hostserver -root .          # 开发用：固定 127.0.0.1:8787，不弹浏览器
#   GET /api/workspace | /api/chain?before=&limit= | /api/chain/{seq}
#       /api/sessions | /api/sessions/{id} | /api/files?path= | /api/file?path=
#       /api/sync（有没有基准）
#   POST /api/sync  写：把人工/IDE 的改动补进指令链（顶栏「补账」按钮调它）
#   POST /api/file  写：受控保存（走 go/kernel；base 用 GET 的 digest）
#   POST /api/file/rename  写：受控重命名（{from,to}；目标存在 409）
#   POST /api/file/delete  写：移入 .reassay 隐藏区，可沿链恢复（{path}）
#       /api/events?after=     ← SSE
#   只监听回环；没有认证，所以不接受 0.0.0.0

# 两个微服务（独立进程；host 通过 HTTP 代理，见 core/API.md §2）
go run ./cmd/modelserver -addr 127.0.0.1:8790 -seats 4
go run ./cmd/mcpserver -root . -addr 127.0.0.1:8791 \
    -model http://127.0.0.1:8790
#   modelserver: GET /v1/health | /v1/usage；POST /v1/chat | /v1/catalog
#   mcpserver:   GET /v1/health | /v1/sessions | /v1/sessions/{id}
#                POST /v1/sessions | /v1/sessions/{id}/append
#                     /v1/sessions/{id}/send | /v1/sessions/{id}/compact
#                     /v1/sessions/{id}/clear | /v1/sessions/{id}/kill
#   send: 追加输入 → 绑定 Persona/Skill → 编译 Context → 问模型 →
#         tool_calls 交 Executor 解析/鉴权/执行 → 结果 append；不暴露 /v1/exec

# 想看点真数据：造一个演示世界/会话，再指过去
go run ./cmd/seed                    # 落在 ../.tmp/demo 与 ../.tmp/demo.db
go run ./cmd/hostserver -root ../.tmp/demo -db ../.tmp/demo.db

# 本地注册与 BYOK（BYOK 可选、可跳过；注册/目录写盘已接）
go run ./cmd/hostserver -root . -setup ../.tmp/setup      # 起服务
#   GET  /api/setup | /api/setup/providers
#   POST /api/setup/profile | /api/setup/provider | /api/setup/check
#   Persona/Skill 目录：GET/POST /api/personas*、/api/skills*
#   首次用 cmd/reassay 启动会自动打开注册面板；密钥只落盘、不回读

# 界面不变量：V1–V16，任一 FAIL 退出码 1（从仓库根跑）
.\tools\ui-check.ps1
.\tools\ui-check.ps1 -Selftest       # 先注入故意违规的节点，验证检查器不是摆设
```

输出：

```
47
— deepseek-flash [s1] | 输入 53 未命中 + 0 命中 | 输出 33 | TTFT 302ms | 总 958ms | 56 tok/s
```

`TTFT` 是首个 token 到达的耗时；`—` 表示没测到（非流式，或者这个形状还没实现流式）。`未命中` 是这次真正读进去的新 token，`命中` 是前缀缓存省下来的——两个数分开报，因为它们的价钱不一样。

看历史：

```sh
go run ./cmd/msglog              # 各段会话：轮数、输入、命中、输出、平均 TTFT、平均耗时
go run ./cmd/msglog s3           # 某一段的全文，每轮后面跟该轮的测量值
go run ./cmd/msglog -export s3   # 把 s3 按 JSONL 打到 stdout
```

## 会话

会话**不是参数，是算出来的**：库里同一个 `(provider, model, project)` 组合最后写过的哪一段，就接着哪一段。

会话是**流水账，不是状态**：它只记两个方向的事件——`out` 是我组装好发出去的（提问、工具结果），`in` 是我从厂商那里听来的（回答、工具调用）。它不参与撤销，撤销的是 FS 的指令链；会话里只留指针。

会话存在 SQL 里，默认是 `<Home>/reassay.db`（`~/.reassay/reassay.db`；家目录不可写时退到 `<cwd>/.reassay/`）。换库给 `-db`，或设 `REASSAY_DB`：

```sh
go run ./cmd/msg -db /tmp/reassay.db -model gpt-5.2 "你好"      # SQLite，一个文件
go run ./cmd/msg -db 'postgres://me:pass@127.0.0.1:5432/reassay?sslmode=disable' "你好"   # PostgreSQL
```

地址是 `postgres://` / `postgresql://` 开头就走 PG，否则当文件路径。两种库跑**同一套 SQL**：文本里占位符一律写 `?`，只有一处 `rebind` 把它换成 PG 的 `$1..$n`。

库只有两张表：`sessions` 存会话头（`updated_at` 给 `Resume` 排序），`events` 存事件；`events.payload` 是整条事件补齐 `seq`/`time` 之后的 JSON，`time`、`type`、`dir`、`role`、`fs_seq`、`fs_group` 这些列只是给查询用的冗余。列类型只用 `BIGINT` / `TEXT`，时间一律是 64 位整数毫秒。轮数与用量不落库，`Summarize` 从事件现算，避免两套账。

`BIGINT` 不是随手写的：SQLite 的 `INTEGER` 本来就是 64 位，PostgreSQL 的 `INTEGER` **只有 32 位**，毫秒时间戳（约 1.8×10¹²）一进去就溢出。这个错在 SQLite 上永远看不见，一上 PG 就报 `is greater than maximum value for int4`。

### 本地跑一个 PostgreSQL

PostgreSQL 装在 `C:\Program Files\PostgreSQL\17`（16/17/18 都在）。不用下载、不用装服务，用它的 `initdb` 自己起一个集群就够：

```powershell
$pg = 'C:\Program Files\PostgreSQL\17\bin'
$data = 'C:\tmp\pgdata'

& "$pg\initdb.exe" -D $data -U postgres -A trust -E UTF8 --locale=C
& "$pg\pg_ctl.exe" -D $data -o '"-p 55432"' -l "$data\server.log" start

# 建一个**不用超级用户**的角色和库
& "$pg\psql.exe" -h 127.0.0.1 -p 55432 -U postgres -c "create role reassay login password 'reassay'"
& "$pg\psql.exe" -h 127.0.0.1 -p 55432 -U postgres -c "create database reassay owner reassay"

# 查
& "$pg\psql.exe" -h 127.0.0.1 -p 55432 -U reassay -d reassay -c "select * from sessions"
& "$pg\psql.exe" -h 127.0.0.1 -p 55432 -U reassay -d reassay -c "select session_id, seq, role from events order by seq"
```

`pg_ctl ... start` 会一直占着终端（它在前台等），另开一个窗口即可；停：

```powershell
& "$pg\pg_ctl.exe" -D $data stop
```

跑测试时把地址给它，整套 `store` 断言就在 PG 上跑一遍（每个用例自己建一个 schema，跑完删掉）：

```powershell
$env:REASSAY_TEST_PG = 'postgres://reassay:reassay@127.0.0.1:55432/reassay?sslmode=disable'
go test ./store/ -count=1 -v
```

不设这个变量就还是跑 SQLite。两个绿色才算数。

### 为什么只留这两个

选型不是在挑最常见的两个，是**排除会偷偷改数据的那些**。这个库依赖引擎做四件事，每一件都有测试盯着（`go/store/sql_semantics_test.go`），而且 SQLite 和 PostgreSQL 上都要过：

1. **文本比较逐字节**。会话名 `S1` 和 `s1` 是两段会话。MySQL 默认排序规则不区分大小写，两条会合成一条，还不报错。
2. **主键是不限长的文本**。就是 `id text primary key`；有的引擎要求把 `text` 换成带长度前缀的写法，主键于是只比前几十个字节。
3. **整数是整数**。毫秒时间戳和 `seq` 一旦被当浮点存就会丢位，丢一位就是另一条记录。
4. **文本原样往返**。会话内容被截断、非法字符被换成 `?` 而只给 warning，记录就是假的——比报错糟得多。

PostgreSQL 还额外提供两层：**更窄的方言**（SQLite 为了让 SQL 好写接受很多非标准写法，写成 PG 也认的样子就只走两家都认的路），以及**真正的权限模型**。这个应用连上来**不是**超级用户，也不当 owner，只要求对那个库有 `CREATE`——`TestPostgresNeedsNoSuperuser` 就是拿这个前提跑的。往上加权限是运维的事，代码不该要求它。

`go/store/sql_pg_test.go` 是离线的那一层：纯 Go 的 PG 解析器逐条解析 `store.Queries()`，不需要服务器；`go/store/sql_pg_live_test.go` 是真连的，设了 `REASSAY_TEST_PG` 才跑。

事件形状不变：

```
{"type":"session","version":1,"id":"s1","cwd":"...","provider":"deepseek","model":"deepseek-chat","created_at":1795198916231}
{"seq":0,"type":"message","dir":"out","time":...,"id":"9f3a1c2b","role":"user","content":"..."}
{"seq":3,"type":"message","dir":"out","time":...,"role":"tool","tool_call_id":"...","fs_seq":9,"fs_group":"g63c70db8","fs_atoms":[{"stage":1,"seq":7},{"stage":2,"seq":8},{"stage":9,"exit":0}]}
{"seq":4,"type":"todo","dir":"in","time":...,"items":[{"content":"写 main.go","status":"pending"},{"content":"跑测试","status":"in_progress"}]}
{"seq":5,"type":"notice","dir":"out","time":...,"content":"世界在会话之后被回退过（链尾 #5 是一次撤销）；不要假定上次改动还在。"}
```

`seq` 从 0 密集编号，`time` 是毫秒。`Append` 在一个事务里取 `max(seq)+1`、插事件、更新 `updated_at`；SQLite 用 WAL + `busy_timeout`，两个进程同时写会在超时内排队，而不是立刻报 locked。

- 接着说 → 同一个 `provider*model` 组合，接着写同一段
- 换模型 → 新会话（`s2`），历史从空开始
- 换工程 → 另一个 `project`，天然分开
- 导出 → `msglog -export s1`：第一行是会话头，后面一行一个事件。JSONL 不再是存储，只是**出口**
- 工具事件只存**指针**：`fs_seq` 是这次调用最后落在链的哪一条，`fs_group` 是这次调用的分组号，`fs_atoms` 是拆出来的每段各自落在哪一条、退出码是多少。真正的内容在 `<cwd>/.reassay/chain.jsonl`，不在这里复制。`fs_atoms` 就是复合命令的**动态对应**：`a && b` 拆成两段，链里两条记录同时带着同一个 group 和段号。
- `todo` 是模型自己的清单（全量替换、按顺序保留）；`notice` 是世界版本对不上的提醒。两者都是旁注：`Session.Messages()` 只把 `message` 拿去重建 prompt。
- 世界版本同步：判据是「链尾是撤销记录（`kind` 为 `undo`）且它的 `seq` 大于会话最后一次写入（最大的 `fs_seq`）」。成立说明世界在会话之后被回退过，这时往 `System` 追加「世界在会话之后被回退过（链尾 #<seq> 是一次撤销）；不要假定上次改动还在。」，并往会话写一条 `notice`。

链仍在 `<cwd>/.reassay/chain.jsonl`，由 `go/world` 管；撤销、组、`fs_seq` 都只与那条链有关，和 SQL 无关。

按 `provider*model` 分组是因为**缓存的前缀只在同一个 provider*model 内才有意义**，
别的组合之间连比较都不成立。

`REASSAY_HOME` 可以改根目录（默认 `~/.reassay`），默认库也跟着挪。

消息文件是另一回事：分段的文本，续行自动接上。`-system` 只作用于这一次调用，不写进日志。

```
system: 你是助手
user: 第一问
assistant: 第一答
user: 第二问
```

没有角色前缀时，整份文件当成一条 user 消息。

## 可逆 bash

工具叫 `bash`，但**没有 shell**：命令由 `go/bash/` 解析，拆成原子指令，交给 `go/filesystem/`（FS manager）执行；写之前先算逆元，然后连同逆元一起进链。

`-tools` 一共注册五个工具。除了 `todo`，路径都是**世界根相对**的，和 bash 里的 `cd` 无关；点开头的路径（`.git`、`.env`、`.reassay`）、绝对路径、盘符、`..` 一律拒绝。

模型看到的根是**伪装的**：`pwd` 返回 `/<注册名>/<项目名>`，`cd /` 下只有那个注册名，`/etc`、`C:\`、同注册名下的兄弟项目一律「不存在」。磁盘上仍然是真实工程目录，虚拟前缀只是坐标系——链、快照、错误消息里落的都是世界相对路径，因为宿主绝对路径是硬泄漏，而虚拟前缀对撤销没有信息量。挂载点由 `-owner` / `-project` 给出（默认取系统用户名与工程目录名），非法就直接拒绝启动：没有「不挂载」这种模式，退回宿主坐标系等于把根以上的路径全泄漏出去。规格见 [core/NAMESPACE.md](core/NAMESPACE.md)。

| 工具 | 参数 | 做什么 | 撤销 |
|---|---|---|---|
| `bash` | `command` | 被拦截的 bash；`cd` 只活在这一条命令里 | 写进链，可撤销 |
| `read` | `path`, `offset?`, `limit?` | 带行号的正文；默认 2000 行，单次最多 100KB | 只读，不进链 |
| `write` | `path`, `content` | 整文件写入；内容原样落盘，父目录按需建 | 进链：撤销恢复旧内容，新建的则消失 |
| `edit` | `path`, `old`, `new` | 把唯一一处 `old` 换成 `new`；不唯一就一个字节都不写 | 进链，规则同 `write` |
| `todo` | `items` | 全量替换模型自己的清单 | **不可撤销**，只属于会话 |

`write` 一次写完一个文件，不用 `echo a >> f` 八次；每次调用只留一条链记录（`stage` 是 1）。

`todo` 是模型**跨轮的记忆**，不是一次性回显：`items` 是整张表，每次调用全量替换；它落成会话里的 `{"type":"todo","dir":"in","items":[...]}`，不碰世界、不进链。每轮组装请求时 `cmd/msg` 把最后一条 todo 渲染成「当前清单：…」追加进 `System`，所以进程重启后模型也不会重新列一遍。

- 世界就是工程目录本身（真实文件），状态在 `.reassay/`：`chain.jsonl` 是指令链，`hidden/` 存放被 `rm` 搬出去的字节。
- 逆元是**执行前**从旧内容算出来的：新文件 → 逆元是 `rm`；旧文件 → 逆元是把旧字节写回；行编辑 → 逆元是内容锚定的行块还原（不是行号，行号在别人插过行之后会指错）。
- 认不出的东西一律拒绝，不降级到真 shell：裸 `&`（后台）、`$()`、`${}`、反引号、`printf` 这类没接的动词、点开头的路径（`.env`、`.git`）。
- 一段脚本**先整段解析再执行**：有一行认不出就一条都不跑，不会留下改了一半的世界。

支持的动词：

```
读   cat ls grep head tail wc find diff pwd
写   echo > echo >> touch cp mv rm mkdir [-p] rmdir sed -i
连接 ;（都跑） &&（失败就停） ||（成功就跳过）   —— 左结合
视角 cd            调用级：每次工具调用都从世界根开始，cd 只活在这一条命令里
管道 cat/grep/sort/uniq/cut/head/tail/wc，右边可以接 > 落盘
sed  s///（可带 N[,M] 地址）、N[,M]d、N[,M]c、N[,M]a、N[,M]i
```

`sed` 的替换是**纯子串**，不是正则：`s/./X/` 只换字面的点。

`cd` 不跨调用：真 bash 工具每次调用都是新进程，把视角留着会让下一条命令落到 `app/app` 里去。`cd` 不产生指令对（世界没变），所以撤销不关心它；但链里的路径永远是**根相对**的，撤销才不会因为「当时在哪个目录」而打错地方。

外部程序（`cargo`、`go`、`npm`、`node`、`python`、`git`、`java`、`rustc`、`curl`、`make`… 默认白名单）不逐条拦截，而是**前后两张快照 + diff 补账**：跑之前把每个文件的字节存进对象库，跑完比对，新增/修改/删除的每个文件补成一条带逆元的指令。`NAME=value cmd` 的前缀照 bash 认，只对外部程序生效。

补账时**不整文件重写**：修改的文件用公共前后缀裁出最小差异窗口，记一条 `fs.splice`（字节窗口，不是行）；字节没变只是换了名字的记一条 `fs.mv`；整批改动仍是一条链记录、一个 `group`，所以一次 `gofmt` 或一次 IDE 重构就是一个撤销单元。两万字节的文件改一个字符，链上多的是那一两个字节，不是两份全文。

```
⟩ go build -o app.exe        exit 0 · 12.5s

undo -list
1   go build -o app.exe      1 条指令

undo
撤销 1  go build -o app.exe      → app.exe 消失
```

复合命令拆成的每个原子共享一个 `group`，链里还带着段号。`undo -last` 撤链尾那一组，`undo -g <group>` 撤指定的组；两者都只认**链尾那一组**，别的位置会报 `组 <g> 不在链尾，不能只撤它`。撤销本身会记成一条新记录，所以再撤一次是重做。

外部程序的临时目录换到 `.reassay/tmp/`（`TMP`/`TEMP`/`TMPDIR`）：点开头，所以不进世界、不进快照，也不会在系统临时目录被沙箱挡住时让编译器失败。

代价是每条外部命令都要把世界读一遍（跑前一张快照、跑后一张），所以成本随文件数线性涨：实测约 2.3 ms/文件，两万文件的工程一次命令 ≈ 47 秒。仍然有上限，但它是可配的（`REASSAY_MAX_FILES`，默认 20 万），超了才拒绝执行，并说清实际数量与怎么调——不会跑完悄悄不记账。对象库的前像按 zstd 存，文本工程压到约 6%。

### 中断

改文件和入链是**两步**，中间没有事务。两步之间被杀（断电、OOM、`kill`、沙箱超时），就会留下一个「改过、但链上没有」的改动——逆元从来没写下来，那种改动撤不回来。

这一版不假装它是原子的，只把它标出来。动世界之前先写 `.reassay/pending.json`（命令 + 时刻，落盘），改完并入链之后删掉。下次开机如果这个文件还在，就说明上一次停在了中间：

```
[环境] 上一次执行没走完就被打断了（11-21 03:14，命令：echo x > a.txt）。
世界可能已被改动而链上没有记录，那种改动撤不回来；先核对文件再动手。
```

这句话拼在这一轮的用户消息前面，同时往会话写一条 `notice`。记号在下一次成功写入时自己消失，所以这条提醒只出现一次，不会每轮重复。

留不下记号就不许动世界：宁可拒绝这次写，也不留一个查不出的改动。确认一个字节都没动的失败（路径非法、`edit` 的 old 不唯一）会撤掉记号——没东西需要发现。

要真正**修掉**这个洞，得让「逆元和已应用」在一个事务里落库（SQL 的 intent 表），代价是撤销史离开工程目录、工程拷走就没了撤销史。见「没做的」。

### 并发

写世界的门只有一个：`world.Chain.WithWriteLock`（进程内 mutex + `<stateDir>/lock` 文件锁，5 秒超时，见 [core/FILESYSTEM.md](core/FILESYSTEM.md) §6）。`go/kernel` 与 `go/filesystem` 都是这个门的客户端，不是两条独立写路径。**理想顺序**是：命令在触发时立即生效，顺序就是提交顺序。

实际实现照最常用的那条并发模型：

- 每次写入在锁内**验旧链 → 算逆元 → 过 `world.Checkpoint` → 应用 → 入链 → fsync**。锁内链头决定 `prev`；调用方的 `base` 只是期望摘要 CAS，过期返回 409。
- `filesystem.Run` 按 **atom** 逐次取锁：一个 atom 一条记录。同一次调用共享 `group`，但跨 atom 不是原子的。
- `cd` 不写世界、不入链、没有逆元，所以不取写锁。
- 读者不取写锁，只按链头读；因此可能看到多文件改动的中途，见 [core/FILESYSTEM.md](core/FILESYSTEM.md) §6.3。
- 拒绝优先：解析不出、路径非法、前置条件不满足，就在那一段停下报错，不猜也不降级。已经落地的 atom 留在链里，撤销照常。

### 预算

替代「步数」的三道闸：

| 闸 | 值 | 超了怎样 |
|---|---|---|
| 工具来回 | 24 步（`Runner.MaxSteps`） | 停下，报「工具调用 24 步还没结束」 |
| 单轮墙钟 | 300s（`cmd/msg` 的 `context.WithTimeout`） | 这一轮失败，日志照常留下完整往返 |
| 输出 token | 32000（`Runner.MaxOutputTokens`，0 用默认） | 停下，报「token 预算用完了」 |

## 四种形状

`openai-chat` 是基准，另外三种是偏离。加厂商是加数据，加形状才要写代码。

| wire | 路径 | 鉴权 | 谁用 |
|---|---|---|---|
| `openai-chat` | `POST /chat/completions` | `Authorization: Bearer` | OpenAI、DeepSeek、Kimi、Qwen、OpenRouter、所有自建网关 |
| `anthropic` | `POST /messages` | `x-api-key` + `anthropic-version` | Anthropic |
| `gemini` | `POST /models/{m}:generateContent` | `x-goog-api-key` | Google |
| `openai-responses` | `POST /responses` | `Authorization: Bearer` | 代码里有，默认不走 |

差异清单和厂商细节在 [core/MODELSERVER.md](core/MODELSERVER.md) §6。

## 设计规则

- 记录只追加；提交即持久。
- 状态能重放，世界不能重放：撤销靠记录，不靠进程内回调。
- 只有一个写入口：写世界都取 `world.Chain.WithWriteLock`；`go/kernel` 与 `go/filesystem` 是它的客户端。见 [core/FILESYSTEM.md](core/FILESYSTEM.md) §6。
- 正向、逆向、撤销后要恢复的样子同时存在；没有逆元的指令构造不出来。
- 逆元在应用之前算，按内容锚定，不绑行号。
- 拒绝优先：解析不出、路径非法、前置条件不满足，就停下，不猜也不降级。
- 读与写不互斥：读者不取写锁，写者之间按链锁全序；代价是读者可能看到多文件改动的中途。
- 世界里的每个差异都指得回一条记录。
- 执行和入链之间的窗口不假装原子：动世界之前留记号，下一次开机报出来。
- 点开头的路径在世界之外。

## 目录

| 路径 | 是什么 |
|---|---|
| `go/llm/` | 调用本身：四种 wire 的编解码、厂商表、鉴权 |
| `go/agent/` | 工具循环：注册五个工具（bash + read/write/edit/todo）、执行、把结果接回消息 |
| `go/filesystem/` | FS manager：拆原子、逐 atom 取链锁、记账；bash 与读写工具都经它 |
| `go/kernel/` | 写门客户端：`Apply` / 文件写 / 撤销；与 `filesystem` 共用 `world` 的链锁 |
| `go/bash/` | 被拦截的 bash：切词、拆段、解析、管道、sed 脚本 |
| `go/world/` | 世界：路径规则、隐藏集、前像对象库、指令链与撤销 |
| `go/store/` | 会话库：建表、事务化追加、会话推导、汇总；SQLite 与 PostgreSQL 同一套 SQL；JSONL 只用于导出 |
| `go/cmd/msg/` | 发一条消息，追加一轮 |
| `go/cmd/msglog/` | 看历史：列会话、看某段全文、导出 JSONL |
| `go/cmd/undo/` | 按指令链撤销世界改动 |
| `go/cmd/hostserver/` | Host API + 内嵌界面的入口（开发用，固定端口） |
| `go/cmd/reassay/` | 分发给用户的入口：起 Host，默认开 Wails v2.16.0 原生桌面窗口（`-browser` 回退 loopback + 系统浏览器） |
| `go/cmd/modelserver/` | 模型微服务入口：Configuration 绑定、能力目录、BYOK、座位、用量、幂等回执 |
| `go/cmd/mcpserver/` | MCP / 模型接口入口：Session 四操作、Configuration 绑定、Context 编译、操作转发 |
| `go/executor/` | 执行器：把工具调用解析成 Operation、鉴权、过可逆性门、执行；不写 Session |
| `go/cmd/seed/` | 造演示世界与会话（真走 filesystem/store），给界面和检查器用 |
| `go/host/` | HTTP 层：只读端点 + SSE + 对象 / Configuration / 补账 / 受控保存、重命名、删除；写链经 `world.Chain.WithWriteLock` |
| `go/telemetry/` | Trace：`Recorder`、W3C `traceparent` 提取与注入、JSONL 写出 |
| `go/objects/` | 用户态对象索引：Workspace / Project / Experiment，版本 CAS、非级联删除 |
| `go/configuration/` | Configuration 内核对象：稳定身份 + 不可变 revision、CAS 发布、原子持久化、内容摘要 |
| `go/modelserver/` | 模型侧微服务：唯一出网、持 key、按 Configuration 绑定、过滤能力目录、管座位、记用量 |
| `go/mcpserver/` | MCP / 模型接口：Session 四操作、Context 编译、模型调用；工具调用交给 `go/executor`，不碰文件系统/权限/可逆性 |
| `go/kernel/` | 写门：跨进程锁、组内原子、actor/owner/stamp |
| `go/shell/` | 浏览器兜底：用系统浏览器把回环 URL 开成应用窗口（无 GUI 代码） |
| `go/desktop/` | Wails v2.16.0 桌面壳：把 `web.FS` + `host.Handler` 交给 AssetServer，无 cgo、无 Node/Electron |
| `go/cases/` | 项目完成用例：假厂商 + 真 agent 循环，六门语言 × 修复/重构十二格，验完项目再撤回种子 |
| `go/cmd/cases/` | 跑这十二格：`-only <前缀>` 挑一格，`-json` 出机器可读结论 |
| `go/web/` | 界面本体：原生 ES modules，无框架无构建，`//go:embed` 进二进制 |
| `tools/ui-check.ps1` | 界面不变量 V1–V16 的检查器（无头 Edge 抓 DOM，FAIL 退出码 1） |
| `tools/shot.ps1` | 无头 Edge 截图，调研与回归用 |
| `tools/README.md` | 检查器、截图、fuzz、mutation 的用法 |
| `core/README.md` | 规约层导航：每篇文档回答什么问题、先读哪篇 |
| `core/OBJECTS.md` | 六个弱联系概念、十种机制、可逆三类、对象不变量 O1–O9 |
| `core/DESIGN.md` | 规范产品设计：三视图、三个用户对象、三个内核对象、设计原则、Trace/Bench |
| `core/FILESYSTEM.md` | 世界、解析→原子、17 条注册指令、可逆性、链、并发 |
| `core/TOOLS.md` | 外部程序与工具链：git/cargo/docker/curl 怎么跑、怎么记 |
| `core/TRACE.md` | 一次运行怎么 join：Span、`traceparent`、JSONL 存储、债务 |
| `core/LANGUAGES.md` | 六种语言的能力矩阵、缺口与最小工具接口 |
| `core/MODELSERVER.md` | 模型网关：座位、用量、provider/wire 差异 |
| `core/MCP.md` | MCP / 模型接口：Session 四操作、Context 编译、tool_calls 转发边界 |
| `core/API.md` | HTTP API：host 路由、本地注册/BYOK、mcpserver 端点 |
| `core/UI.md` | 三视图与视觉规则；Assay 是控制面，界面不变量 V1–V16 |
| `core/NAMESPACE.md` | 伪装根、存在性、夹取、链与日志里的路径 |
| `go/README.md` | 实现层导航：分层、包一览、二进制、状态落在哪、结构债务 |

## 已知偏差

- `mv` / `cp` / `touch` / `>` 的目标父目录不存在时已与 bash 对齐：报错，不替它建目录。实现上 `Rename` / `Unhide` 用 `resolve(目标路径, false)`，bash 侧的 `touch` / `cp` 也做前置检查。只有工具面的 `write` / `edit` 是**有意保留的例外**：`go/world/world.go` 的 `WriteBytes` 仍按需建父目录（模型说「写到 a/b/c.go」时替它建目录是合理的），那些新建的目录**不进指令链**（目录不在 `S` 里），所以撤销之后目录仍然留在世界上。规范见 [core/FILESYSTEM.md](core/FILESYSTEM.md) §3–§4。

## 没做的

- 流式四种形状都实现了（照 PI 的实现核对），但只有 openai 形状对着真厂商跑过；Anthropic/Gemini/responses 只有假服务器验过。
- 工具调用只有 openai 形状（Anthropic/Gemini 的工具格式还没写）；多模态、思考块回传也没有。
- `tee`、`du`、`sed -n`、`printf` 还没接；管道只能落在文件里，不能落回世界之外。
- `2>` 这类 fd 重定向是**显式拒绝**，不是「没接」：以前它会被读成「数字 2 是 echo 的参数」，悄悄把 `hi 2` 写进文件。写词表测试时抓到的，见 [core/FILESYSTEM.md](core/FILESYSTEM.md) §2.3。
- 两种库都在**本机**跑过了（SQLite 每次 `go test`；PostgreSQL 17.11 本地集群，`REASSAY_TEST_PG` 一设就整组跑）。没跑过的是别的 PG 大版本、别的排序规则（`--locale` 不是 C 时）、以及 PG 的高可用/复制场景。PG 驱动让二进制从 15MB 长到 21MB，这是它的价格。
- 连接池、超时、重连都没调过：`sql.DB` 用默认值。长跑的进程遇到 PG 重启会靠驱动自己重试，这块没验证。
- 并发测过（多写全序、多读一致），但 `-race` 没跑成：本机没 cgo。
- 「执行」和「入链」之间那个窗口只是**标出来**（`.reassay/pending.json`），没有对账把它修回来。真修需要 intent 表 + 启动对账，见「中断」。
- 外部程序的记账是整棵树 diff：每条命令前后各拍一张快照，成本随文件数线性涨（约 2.3 ms/文件）。上限可配（`REASSAY_MAX_FILES`，默认 20 万），但没有排除名单，`node_modules` 这类目录也会被逐个记账。
- **人类直接在 IDE 里改的那部分，要人点一下「补账」。** 转换器接了两条路：跑外部程序时自动补，以及顶栏状态菜单里的 `补账` 动作（`POST /api/sync`）——它拿 `.reassay/baseline.json` 与现在比，有差别就写一条链记录。不是文件监听，也不是守护进程：改完不点，链就不知道。另外第一次补账只建基准，之前发生过的改动无从知道，界面在点之前就说清楚。
- **补账和链之间有一个窗口。** 顺序是「入链 → 写基准」：反过来（先写基准再入链）在崩溃时会让改动**静默**没记录，这个方向的错不可接受，所以选了「可能重复记一次」。真在两步之间被杀，下次补账会为同一批改动再写一条记录：撤销第一次能回退，撤销第二次会**大声**拒绝（找不到那段字节），不会静默改错。
- **补账基准与「最后一次外部程序」的基线互不知道。** 外部程序自己存快照补账，人工改动走 baseline，两者都只与自己上次的基准比。中间若有人既改了文件又跑了程序，同一次改动可能被其中一方记到、也可能两次都记到（同上，会有重复记录，不会丢改动）。
- **没有权限闸门，只有权限格子。** `go/auth` 实现了能力衰减（`Attenuate` 只能派生更小的权限、`Within` 判断包含、预算三态）并有测试，但执行路径一次都没调用它，所以现在实质上还是「能读就能写」，靠点开头的路径挡住密钥文件。v1 的 ACL / 密文改写 / 证据行都没有移植。
- **链没有带外锚点。** 哈希链不带密钥，能写 `.reassay/chain.jsonl` 的人可以把整条链重算成任意内容而不被发现。唯一的修法是把 `HeadHash` 写进会话（会话在 SQL 库里，与链不同介质），启动时对一眼——没做。
- **读到过时版本只有粗粒度提示。** 精确判定（每次读记 `(paths, stamp)`，与之后触及这些路径的记录比对）没有实现，现在只有「世界可能脏了」这个笼统信号。
- **HLC 已接链、会话未接。** `go/kernel` 每次 `Apply` 推进时钟并写 `record.stamp`（[core/FILESYSTEM.md](core/FILESYSTEM.md) §5）；会话事件还没带戳。所以链上有时刻，会话侧仍缺「链尾/会话最大」这一级。
- **并发下 `group` 可能不连续。** 锁是**每原子**取的，两次并发 `Run` 会交错入链，而 `undo -last` 按「尾部连续同组」计数，只能撤到其中一段。修法是按组集合撤销，而不是依赖尾段连续。
- **界面已有六个概念的入口，但只有一部分接写。** `go/web` 仍是原生 ES modules、无框架、`//go:embed`：顶栏三个可选对象槽（Workspace / Project / Experiment）走 `/api/objects`，Edit 按 Workspace 显示文件树并保留引用/被引用，Brief 在 Project 槽下显示 `Project 未接线` 而不伪造过滤，Assay 已移除执行图，改成 Configuration 列表 / 当前版本 / 版本历史，接 `/api/configurations` 的创建与 CAS 发布。文件的新建/保存/重命名/删除和对象 CRUD 已接；Session 的 new/append/kill、Experiment 运行仍没有后端，界面只用一行文字说明，不放假按钮。
- **对账只在网页客户端里。** brief 拿会话事件的 `tool_call_id` 去对链记录的 `call`，对不上就红框 `NO CHAIN RECORD`——比较是真的，但它发生在客户端，服务端没有 `/api/claims` 这个权威判定。Wails 窗口和浏览器共用这套前端。
- **界面的不变量是自动查的。** `tools/ui-check.ps1` 用无头 Edge 抓 `?check=1` 的 DOM，跑 V1–V16（底色不变、彩色对象 ≤2、没有框与硬线、无横向滚动、固定栏宽、对比度、焦点可见、数字有出处、密度三档、控件行不重叠、每视图最多一个主操作…）；`-Selftest` 会先注入故意违规的节点，抓不到就算检查器失效。截图仍在，但截图验的是好不好用，不是对不对。
- 外部程序只能按**世界的 diff** 记账：它改世界之外的东西（缓存、`go env -w` 写进用户配置、全局包目录）既拦不住也撤不回。演示时就踩到一次——模型把 `go env -w` 指向一个不存在的目录，把整台机器的 `go` 弄坏了。
- **桌面窗口是 Wails v2.16.0 + WebView2 运行时。** Windows 10+ 通常自带 WebView2；缺失时 `ReAssay.exe` 明确报错并回退到 loopback + 系统浏览器。分发产物是单个 Go exe，不打包 Electron/Node；界面仍是 `go/web` 的内嵌资源。桌面模式没有 SSE，状态菜单里显示 `桌面轮询`，每 2 秒轮询 `/api/workspace`。
- **不要删掉显式 `WebviewUserDataPath`。** Wails 默认把用户数据放在 `%APPDATA%\<exe名>.exe`；在 WebView2 157 运行时上这个默认路径会让 `CreateCoreWebView2Controller` 返回 `8000ffff`。`go/desktop` 因此显式传 `WebviewUserDataPath` 到 `<Home>/.reassay/webview2`（`-setup` 改根时跟着挪），并在开窗前 `MkdirAll`。
- 重试和退避。失败就是失败。
- 密钥加密存储。现在读环境变量——它是保护密钥的，和调通无关，等需要再包。
- 缓存优化。前缀缓存是厂商自动做的，我们既看不到也影响不了，见 [core/MODELSERVER.md](core/MODELSERVER.md) §6 的缓存字段差异。
