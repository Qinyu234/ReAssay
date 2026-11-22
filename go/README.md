# go/ —— 实现层导航

这一层回答「代码长什么样、东西放哪、怎么跑」。设计意图在
[`../core/README.md`](../core/README.md)；两者对不上的地方见根
[`../README.md`](../README.md) 的「已知偏差」。

## 分层

依赖只能向下，不能向上；跨层调用必须经过命令面（函数参数/HTTP），不共享句柄。

```
L3 入口     cmd/msg  cmd/msglog  cmd/undo  cmd/hostserver  cmd/reassay
            cmd/modelserver  cmd/contextserver  cmd/seed  cmd/cases
              │
L2 编排     agent  host  modelserver  contextserver  cases
              │        │        │            │
L1 机制     filesystem  kernel  bash  shell  localtoken  setup
              │       │      │
L0 基础     world  store  llm  hlc  auth
              │
            （标准库）
```

| 层 | 规则 | 现在是否被自动检查 |
|---|---|---|
| L0 | 不 import 任何 `reassay/*`（`world` 也不该认识 session/kernel） | ✅ `go/gate` |
| L1 | 只 import L0；`kernel` 只碰 `world` + `hlc` | ✅ `go/gate` |
| L2 | 可以 import L1/L0；`host` **不许** import `filesystem`/`bash` | ✅ `go/gate` |
| L3 | 只做参数解析与进程生命周期，不放业务规则 | ⛔ 未查（WIP） |

> 加这条 gate 的原因：`host` 一旦 import `filesystem`，界面就多了一条绕过写门的路径，
> 而且编译能过、测试可能也过。依赖方向必须由 `go list -deps` 来判，不靠人看。

## 包一览

| 包 | 是什么 | 关键入口 | 测试 |
|---|---|---|---|
| `world` | 世界：路径规则、隐藏集、对象库、指令与逆元、链、快照、指纹 | `Open`、`Op.Apply/Inverse`、`OpenChain`、`Capture` | 17 个 `_test.go`，含链完整性、路径敌对输入、splice |
| `store` | 会话日志：SQLite/PG 同一套 SQL，两张表 | `Open`、`Session.Append`、`Resume`、`List` | SQL 语义、PG 离线/在线、读事件、todo |
| `llm` | 四种 wire 的编解码、厂商表、鉴权、流式 | `Client.Chat`、`Canonical` | 4 个 `_test.go` |
| `hlc` | 混合逻辑时钟 | `Open`、`Clock.Now`、`Save` | 单调、重启、并列 |
| `auth` | 权限衰减代数（A1–A6） | `Attenuate`、`Within` | 3 个 `_test.go`；**生产零引用** |
| `bash` | 被拦截的 bash：切词、拆段、解析、管道、sed、外部程序识别 | `ParseScript`、`Run`、`Read` | 10 个 `_test.go`，含词表、效果、工具链 |
| `filesystem` | FS manager：票号、读写锁、屏障、把脚本落成原子并写链 | `New`、`Run`、`Read` | 8 个 `_test.go` |
| `kernel` | 写门：进程内互斥 + 文件锁、组原子、先记账后改世界、HLC | `Open`、`Apply`、`WriteFile`、`Reconcile` | 2 个 `_test.go` |
| `agent` | 「模型 → 工具 → 模型」循环 + 五个工具 | `Runner.Run`、`Tools()`、`Execute` | 2 个 `_test.go` |
| `host` | 界面的 HTTP 层：只读 API + SSE + 两个写端点 | `Open`、`Handler`、`Serve` | 5 个 `_test.go` |
| `web` | `//go:embed` 前端资源 | `FS` | — |
| `modelserver` | 模型侧微服务：密钥、座位、用量、幂等回执 | `Open`、`Handler`、`Client` | 2 个 `_test.go` |
| `contextserver` | 上下文侧微服务：推导、执行、读记录 | `Open`、`Derive`、`Handler` | 2 个 `_test.go` |
| `localtoken` | 回环服务共用令牌 | `Ensure`、`Require` | 1 个 |
| `setup` | 本地注册与 BYOK：profile、厂商密钥、状态；密钥只落盘不回读 | `Open`、`Register`、`SetProvider`、`Key` | 1 个 |
| `shell` | 用系统浏览器开应用窗口 | `Open` | 1 个 |
| `gate` | 文档/代码/证明一致性检查（只有测试） | `Test01`–`Test10` | 1 个（本身是测试） |
| `cases` | 十二格项目完成用例 + 指令注册卡口 | `Run`、`opLaws` | 1 个（很重，含 12 格） |

`go/core/` 与 `go/pricing/` 是空目录（历史占位），不要往里面放东西；要么删，
要么在第一次真正使用时连同 README 一起建。

## 二进制

| 命令 | 用途 | 典型调用 |
|---|---|---|
| `cmd/reassay` | **分发给用户的入口**：起 host，用系统浏览器开应用窗口 | `go run ./cmd/reassay -root .` |
| `cmd/hostserver` | 开发用：固定端口、不弹浏览器 | `go run ./cmd/hostserver -root . -addr 127.0.0.1:8787` |
| `cmd/msg` | 发一条消息，追加一轮 | `go run ./cmd/msg -model gpt-5.2 "你好"` |
| `cmd/msglog` | 看会话历史 / 导出 JSONL | `go run ./cmd/msglog s1` |
| `cmd/undo` | 按链撤销（第三个门，尚未收进端点） | `go run ./cmd/undo -last` |
| `cmd/modelserver` | 模型微服务 | `go run ./cmd/modelserver -addr 127.0.0.1:8790 -seats 4` |
| `cmd/contextserver` | 上下文微服务 | `go run ./cmd/contextserver -root . -addr 127.0.0.1:8791 -model http://127.0.0.1:8790` |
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
    lock             跨进程写锁（kernel）
  <工程文件>          世界本身（S）

<Home>/reassay.db    会话库（SQLite；PG 用 -db 地址）
```

## 跑与测

```sh
cd go
go build ./... && go vet ./...     # 编译 + 静态检查
go test ./... -count=1             # 全量（约 2–3 分钟）
go test ./world ./kernel -count=1  # 改世界/链/门时先跑这两个
go test ./filesystem ./bash -count=1    # 改工具/解析时
go test ./setup ./host ./store -count=1  # 改注册/BYOK、界面 API、会话时
go run ./cmd/cases                 # 十二格（约 1 分钟）
REASSAY_TEST_PG='postgres://…' go test ./store -count=1   # 真 PG
```

跨层的门在别处：

```sh
pwsh -File ../spec/verify.ps1               # Dafny 99 单元
pwsh -File ../tools/ui-check.ps1            # 界面 V1–V15（无头 Edge）
pwsh -File ../tools/consistency.ps1         # 文档/代码一致性（go/gate）
```

## 新增代码放哪

1. **新的世界改动** → `world` 加 `Kind` + `Apply` + `Inverse`，再去 `cases/opLaws`
   登记（[`../core/FILESYSTEM.md`](../core/FILESYSTEM.md) §3.3 有完整清单）。不要直接改 `filesystem` 的 switch。
2. **新的 bash 动词** → `bash`（词法/语法/执行）+ `world` 指令（如果要落盘）+
   [`../core/FILESYSTEM.md`](../core/FILESYSTEM.md) §3.3 词表。解析不出的东西必须拒绝，不降级。
3. **新的工具** → `agent/tools.go` 注册 + `filesystem.Toolbox` 执行；只读工具不写链。
4. **新的 HTTP 端点** → `host`（界面）或 `modelserver`/`contextserver`（服务）。
   先改 [`../core/API.md`](../core/API.md) 的接口表，再加 handler。
5. **新的持久状态** → 先回答「谁能重放它」：能重放 → 链/会话；不能 → 文件 +
   启动检查。不要新增第三本没有主人的账。
6. **新的进程** → 先看 [`../core/DESIGN.md`](../core/DESIGN.md) §0.2–§0.3 的内核起点与矩阵；
   只有状态主人不同才值得切进程。

## 注释

生产代码与测试里的注释已全部删除；只保留 `//go:build`、`//go:embed` 这类
编译指令。行为说明在 [`../core/`](../core/README.md)，可执行契约在测试里。

## 结构债务（改之前先看）

| 债务 | 证据 | 影响 |
|---|---|---|
| `world` 是垃圾桶 | 路径/对象库/隐藏集/指令/行模型/链/快照/指纹都在一个包 | 改链格式会牵动全部测试；`chain` 本可独立 |
| 两个写域 | `filesystem` 直接 `Op.Apply` + `chain.AppendAtom`；`kernel` 另有一套 | 跨进程不互斥；见 [`../core/FILESYSTEM.md`](../core/FILESYSTEM.md) §6.1 |
| `host` 读不取锁 | `/api/file` 直接 `World.ReadBytes` | 可能看到组中间态 |
| `auth` 零消费者 | 生产代码无 import | 权限只是格子，不是闸门 |
| `cmd/undo` 是第三个门 | 直接 `chain.UndoN` | 三条写路径三种约束 |
| 前端 diff 两套 | `web/views/edit.js` 的 LCS + `world/doc.go` 行模型 | 解释可能不一致 |
| 文档三份副本 | [`../core/FILESYSTEM.md`](../core/FILESYSTEM.md) §3.3 指令表 / `world.Kind` / 前端 `shortKind` | 注册表要收掉 |

## 相关导航

- 命令入口说明：[`cmd/README.md`](cmd/README.md)
- 前端结构：[`web/README.md`](web/README.md)
- 证明索引：[`../spec/README.md`](../spec/README.md)
- 检查器：[`../tools/README.md`](../tools/README.md)
