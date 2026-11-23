# go/ —— 实现层导航

这一层回答「代码长什么样、东西放哪、怎么跑」。设计意图在
[`../core/README.md`](../core/README.md)；两者对不上的地方见根
[`../README.md`](../README.md) 的「已知偏差」。

## 分层

依赖只能向下，不能向上；跨层调用必须经过命令面（函数参数/HTTP），不共享句柄。

```
L3 入口     cmd/msg  cmd/msglog  cmd/undo  cmd/hostserver  cmd/reassay
            cmd/modelserver  cmd/mcpserver  cmd/seed  cmd/cases
              │
L2 编排     agent  host  modelserver  mcpserver  executor  cases
              │        │        │            │
L1 机制     filesystem  kernel  bash  shell  desktop  localtoken  setup  objects  configuration
              │       │      │
L0 基础     world  store  llm  hlc  auth  telemetry
              │
            （标准库）
```

| 层 | 规则 | 现在是否被自动检查 |
|---|---|---|
| L0 | 不 import 任何上层 `reassay/*`；唯一例外是 `llm` → `telemetry`（出站 W3C 注入），`telemetry` 自身不得反向依赖 | ✅ `go/gate` |
| L1 | 只 import L0；`kernel` 只碰 `world` + `hlc` | ✅ `go/gate` |
| L2 | 可以 import L1/L0；`host` **不许** import `filesystem`/`bash` | ✅ `go/gate` |
| L3 | 只做参数解析与进程生命周期，不放业务规则 | ⛔ 未查（WIP） |

> 加这条 gate 的原因：`host` 一旦 import `filesystem`，界面就多了一条绕过写门的路径，
> 而且编译能过、测试可能也过。依赖方向必须由 `go list -deps` 来判，不靠人看。

## 包一览

| 包 | 是什么 | 关键入口 | 测试 |
|---|---|---|---|
| `world` | 世界：路径规则、隐藏集、对象库、指令与逆元、链、快照、指纹 | `Open`、`Op.Apply/Inverse`、`OpenChain`、`Capture` | 21 个 `_test.go`，含链完整性、路径敌对输入、splice |
| `store` | 会话日志：SQLite/PG 同一套 SQL，两张表 | `Open`、`Session.Append`、`Resume`、`List` | SQL 语义、PG 离线/在线、读事件、todo |
| `llm` | 四种 wire 的编解码、厂商表、鉴权、流式 | `Client.Chat`、`Canonical` | 4 个 `_test.go` |
| `hlc` | 混合逻辑时钟 | `Open`、`Clock.Now`、`Save` | 单调、重启、并列 |
| `auth` | 权限衰减代数（A1–A6） | `Attenuate`、`Within` | 3 个 `_test.go`；由 `perm` 包消费 |
| `perm` | 能力层：read/write/execute/configure/delegate + 作用域 + 稳定摘要 | `Grant`、`Attenuate`、`Allows` | 1 个 `_test.go`；已接 executor 执行路径 |
| `subagent` | 子代理策略：深度上限 2、能力衰减；不碰 Session 存储 | `Attenuate`、`CheckDepth` | 1 个 `_test.go` |
| `persona` | Persona/Skill 目录：不可变 revision、CAS 发布、解析工具并集、原子 0600 文件 | `Open`、`Resolve`、`PublishPersona`、`PublishSkill`、`Reload` | 1 个 `_test.go` |
| `pricing` | 本地版本化价格表：USD/1M、缓存分项、未知模型不猜价、TPS | `Lookup`、`QuoteFor`、`Throughput` | 1 个 `_test.go` |
| `compaction` | 会话压缩：边界、尾部、确定性摘要 | `Latest`、`Tail`、`Older`、`Deterministic` | 1 个 `_test.go` |
| `reversibility` | 17 种指令的可逆性分类；`needs_checkpoint` 只是提示 | `ClassOf`、`Analyze` | 1 个 `_test.go`；真正的门是锁内 `world.Checkpoint` |
| `bash` | 被拦截的 bash：切词、拆段、解析、管道、sed、外部程序识别 | `ParseScript`、`Run`、`Read` | 13 个 `_test.go`，含词表、效果、工具链 |
| `filesystem` | FS manager：拆原子、逐 atom 取链锁、把脚本落成原子并写链 | `New`、`Run`、`Read` | 8 个 `_test.go` |
| `kernel` | 写门客户端：验旧链、`base` CAS、原子提交、HLC；锁在 `world.Chain` | `Open`、`Apply`、`WriteFile`、`Reconcile` | 2 个 `_test.go` |
| `agent` | 「模型 → 工具 → 模型」循环 + 五个工具 | `Runner.Run`、`Tools()`、`Execute` | 2 个 `_test.go` |
| `objects` | 用户态对象索引：Workspace / Project / Experiment；JSON 持久化、版本 CAS、非级联删除 | `Open`、`List`、`Create`、`Update`、`Delete` | 1 个 `_test.go`，含并发、CAS、非级联 |
| `configuration` | Configuration 内核对象：稳定身份 + 不可变 revision、CAS 发布、原子持久化、内容摘要 | `Open`、`List`、`Get`、`Create`、`Publish`、`Revisions`、`Digest` | 1 个 `_test.go`，含并发发布、CAS、不可变历史、摘要 |
| `host` | 界面的 HTTP 层：只读 API + SSE + 对象/Configuration/Persona 版本 + 文件/补账写端点 + MCP 代理 | `Open`、`Handler`、`Serve` | 11 个 `_test.go` |
| `web` | `//go:embed` 前端资源 | `FS` | — |
| `modelserver` | 模型侧微服务：Configuration 绑定、能力目录、BYOK、密钥、座位、用量、幂等回执 | `New`、`Handler`、`Client` | 5 个 `_test.go` |
| `mcpserver` | MCP / 模型接口：Session 四操作与 compact/clear、Configuration/Persona 绑定、Context 编译、子代理、模型调用、转发操作 | `New`、`Derive`、`Handler` | 10 个 `_test.go`，含端到端 |
| `executor` | 执行器：Operation 解析、能力鉴权、可逆性门、执行；不写 Session | `Open`、`Execute`、`Tools` | 4 个 `_test.go` |
| `telemetry` | Trace：`Recorder`、W3C `traceparent` 提取/注入、JSONL 写出 | `Open`、`Start`、`Middleware`、`Inject` | 1 个 `_test.go`，含父子关系、跨服务往返、文件权限 |
| `localtoken` | 回环服务共用令牌 | `Ensure`、`Require` | 1 个 |
| `setup` | 本地注册与 BYOK：profile、厂商密钥、状态；密钥只落盘不回读 | `Open`、`Register`、`SetProvider`、`Key` | 1 个 |
| `shell` | 浏览器兜底：用系统浏览器开应用窗口 | `Open` | 1 个 |
| `desktop` | Wails v2.16.0 桌面壳：`web.FS` + `host.Handler` 走 AssetServer，Windows 用 WebView2 运行时；无 cgo、无 Node | `Run` | 1 个（AssetServer 同源路由） |
| `gate` | 文档/代码/证明一致性检查（只有测试） | `Test01`–`Test11` | 2 个（本身是测试） |
| `commentlint` | 扫描 Go/JS/CSS/HTML/Dafny/PowerShell 源码中的注释，只放行编译指令与 shebang | `Scan` | 1 个 |
| `cases` | 十二格项目完成用例 + 指令注册卡口 | `Run`、`opLaws` | 1 个（很重，含 12 格） |

`go/pricing/` 已落地；历史占位目录 `go/core/` 已删除。

## 二进制

| 命令 | 用途 | 典型调用 |
|---|---|---|
| `cmd/reassay` | **分发给用户的入口**：起 host，默认开 Wails 桌面窗口（`-browser` 回退 loopback + 系统浏览器） | `go run -tags production ./cmd/reassay -root .` |
| `cmd/hostserver` | 开发用：固定端口、不弹浏览器 | `go run ./cmd/hostserver -root . -addr 127.0.0.1:8787` |
| `cmd/msg` | 发一条消息，追加一轮 | `go run ./cmd/msg -model gpt-5.2 "你好"` |
| `cmd/msglog` | 看会话历史 / 导出 JSONL | `go run ./cmd/msglog s1` |
| `cmd/undo` | 按链撤销（与写端点共用链锁，未暴露成 HTTP） | `go run ./cmd/undo -last` |
| `cmd/modelserver` | 模型微服务 | `go run ./cmd/modelserver -addr 127.0.0.1:8790 -seats 4` |
| `cmd/mcpserver` | MCP / 模型接口 | `go run ./cmd/mcpserver -root . -addr 127.0.0.1:8791 -model http://127.0.0.1:8790 -configurations ~/.reassay/configurations.json` |
| `cmd/seed` | 造演示世界/会话 | `go run ./cmd/seed` |
| `cmd/cases` | 跑十二格用例 | `go run ./cmd/cases -only go-` |

## 状态落在哪

```
<世界根>/
  .reassay/
    chain.jsonl      指令链：只追加、哈希连续、每行一条记录
    hidden/          rm 搬走的旧字节（H）
    objects/         对象库：快照前像，zstd
    baseline.json    人工/IDE 改动的对账基准
    pending.json     中断记号：改世界之前写，入链之后删
    hlc.json         逻辑时钟持久化
    node             节点标识（跨设备比较时打破并列）
    lock             跨进程写锁（world.Chain）
    traces/          每进程一个 Span JSONL（`<pid>-<UnixNano>.jsonl`）
  <工程文件>          世界本身（S）

<Home>/reassay.db    会话库（SQLite；PG 用 -db 地址）
<Home>/.reassay/modelserver/ 模型服务状态（token、requests/ 回执、usage.jsonl、traces/）
<Home>/.reassay/objects.json        用户态对象索引（Workspace/Project/Experiment；0600，原子写）
<Home>/.reassay/configurations.json  Configuration 与不可变 revision（0600，原子写）
<Home>/.reassay/webview2/   Wails/WebView2 用户数据（显式 WebviewUserDataPath；默认 %APPDATA%\<exe>.exe 在 WebView2 157 上会 8000ffff）
```

## 跑与测

```sh
cd go
go build ./... && go vet ./...     # 编译 + 静态检查
go build -tags production -trimpath -ldflags "-s -w -H=windowsgui" -o ../ReAssay.exe ./cmd/reassay   # 发布：单 exe，无控制台
# Wails 必须带 production tag；desktop.Run 在开窗前设置 per-monitor DPI，并显式指定 WebView2 用户数据目录
go run -tags production ./cmd/reassay -root .   # 开发：仍带控制台；Wails 必须 production tag
go test ./... -count=1             # 全量（约 2–3 分钟）
go test ./world ./kernel -count=1  # 改世界/链/门时先跑这两个
go test ./filesystem ./bash -count=1    # 改工具/解析时
go test ./setup ./host ./store -count=1  # 改注册/BYOK、界面 API、会话时
go run ./cmd/cases                 # 十二格（约 1 分钟）
REASSAY_TEST_PG='postgres://…' go test ./store -count=1   # 真 PG
REASSAY_SCALE=1 go test ./world -run TestCaptureLargeWorld
```

跨层的门在别处：

```sh
pwsh -File ../spec/verify.ps1               # Dafny 114 单元
pwsh -File ../tools/ui-check.ps1            # 界面 V1–V16（无头 Edge）
pwsh -File ../tools/consistency.ps1         # 文档/代码一致性（go/gate）
```

## 新增代码放哪

1. **新的世界改动** → `world` 加 `Kind` + `Apply` + `Inverse`，再去 `cases/opLaws`
   登记（[`../core/FILESYSTEM.md`](../core/FILESYSTEM.md) §3.3 有完整清单）。不要直接改 `filesystem` 的 switch。
2. **新的 bash 动词** → `bash`（词法/语法/执行）+ `world` 指令（如果要落盘）+
   [`../core/FILESYSTEM.md`](../core/FILESYSTEM.md) §3.3 词表。解析不出的东西必须拒绝，不降级。
3. **新的工具** → `agent/tools.go` 注册 + `filesystem.Toolbox` 执行；只读工具不写链。
4. **新的 HTTP 端点** → `host`（界面）或 `modelserver`/`mcpserver`（服务）。
   先改 [`../core/API.md`](../core/API.md) 的接口表，再加 handler。
5. **新的持久状态** → 先回答「谁能重放它」：能重放 → 链/会话；不能 → 文件 +
   启动检查。不要新增第三本没有主人的账。
6. **新的进程** → 先看 [`../core/DESIGN.md`](../core/DESIGN.md) §0.2–§0.3 的内核对象与弱联系；
   只有状态主人不同才值得切进程。

## 注释

注释检查覆盖 Go、JavaScript、CSS、HTML、Dafny、PowerShell 源文件（`.go`、`.js`、
`.css`、`.html`、`.dfy`、`.ps1`），只允许 `//go:build`、`//go:embed` 两种编译
指令与 `.ps1` 第一行的 `#!` shebang，其余注释一律算失败。PowerShell 按词法扫描：
单双引号字符串可跨行，here-string、`a#b` 这类裸词、URL 片段和 `${name#pattern}`
里的 `#` 都不算注释。行为说明在 [`../core/`](../core/README.md)，可执行契约在测试里。

```sh
cd go; go run ./cmd/commentlint -root ..
```

违规时逐条打印 `路径:行:列: 注释` 并以 1 退出；无违规打印 `注释检查通过`。
这项检查也通过 `go test ./gate` 进入 `tools/consistency.ps1`。

## 结构债务（改之前先看）

| 债务 | 证据 | 影响 |
|---|---|---|
| `world` 是垃圾桶 | 路径/对象库/隐藏集/指令/行模型/链/快照/指纹都在一个包 | 改链格式会牵动全部测试；`chain` 本可独立 |
| 两套提交逻辑 | `filesystem` 与 `kernel` 各自算逆元、调 `Chain`；但都取 `world.Chain.WithWriteLock` | 锁只有一个，重复的是提交代码，改一处要同步另一处 |
| `host` 读不取锁 | `/api/file` 直接 `World.ReadBytes` | 可能看到组中间态 |
| `perm` 只接了一条执行路径 | `executor` 的工具调用会过权限门；`filesystem` / `host` 的写路径仍未接 | 同一个世界有两套授权语义，不能把 executor 的门当成全局门 |
| 检查点只做结构校验 | `world.Checkpoint` 校验逆元对形状，不重读字节比对前像 | 内容被外部改过时，校验能过但撤销未必回得去 |
| `cmd/undo` 与写端点共用锁，但入口分离 | 直接 `chain.UndoN`（锁内） | 约束一致；只是还没有 HTTP 入口 |
| 前端 diff 两套 | `web/views/edit.js` 的 LCS + `world/doc.go` 行模型 | 解释可能不一致 |
| 文档三份副本 | [`../core/FILESYSTEM.md`](../core/FILESYSTEM.md) §3.3 指令表 / `world.Kind` / 前端 `shortKind` | 注册表要收掉 |

## 相关导航

- 命令入口说明：[`cmd/README.md`](cmd/README.md)
- 前端结构：[`web/README.md`](web/README.md)
- 证明索引：[`../spec/README.md`](../spec/README.md)
- 检查器：[`../tools/README.md`](../tools/README.md)
