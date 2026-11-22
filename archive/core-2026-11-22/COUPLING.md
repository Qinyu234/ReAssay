# 内聚与耦合分析

> 2026-11-22。分析对象是**当前工作树**（含未提交改动），不是某个提交。
> 所有数字都能用 §1 的命令复跑；没有覆盖率、没有 `-race`，原因见 §9。
> 记号沿用 [`OVERVIEW.md`](OVERVIEW.md)：✅ 有会红的 gate；🚧 部分；⛔ 未实现；🧭 目标形态。

## 0 六条结论

1. 依赖图是 DAG：27 个包、58 条内部边、**0 循环**。最底层 `world` 被 11 个包直接依赖、
   15 个包传递依赖，不稳定度 I=0。
2. 当前 58 条边**没有一条**违背稳定依赖原则；但 M1 一旦让 `filesystem` import `kernel`，
   就会出现第一条（I 0.38 → 0.50，稳定包指向不稳定包）。
3. 内聚问题集中在三个包：`world`（8 个变化原因）、`contextserver`（服务 + 推导 + 执行）、
   `host`（HTTP + SSE + setup）。`hlc`/`llm`/`store` 的内聚是好的。
4. 最大的耦合不是 import 边，是**类型**：`host` 直接把 `world.Record` 序列化成 API
   （`go/host/host.go:208`），所以链的记录格式就是界面契约。
5. 并行开发的串行点是 4 个文件/表：链格式、指令词表、写门、`web/api.js`+`app.js`；
   不是包数。
6. 分析期间工具与文档在漂移，现已收口：`go/README.md` 的 gate 状态改成 ✅，`OVERVIEW.md`
   的基线改成 27 包 / 17,879 生产行 / 15,263 测试行；本文件 §2 的逐包表是 11:28 快照
   （与最终树有少量时点差），结构与比例不受影响，见 §9。

---

## 1 方法

### 1.1 口径

| 项 | 口径 |
|---|---|
| 包 | `go list ./...` 的 27 个包：18 个库包 + 9 个 `cmd/` 入口 |
| 生产行数 | 包目录内全部非 `_test.go` 的 `.go` 行数（空行、注释都算） |
| 测试行数 | 包目录内全部 `*_test.go` 的行数（含外部测试包 `package foo_test`） |
| 文件数 | 生产 / 测试分开数，只数包目录内的 `.go` |
| 内部 fan-out (Ce) | 该包**生产文件**直接 import 的 `reassay/*` 去重个数 |
| 内部 fan-in (Ca) | 直接 import 该包的内部包个数（含 `cmd/`） |
| 不稳定度 | `I = Ce / (Ce + Ca)`；`Ce = Ca = 0` 记 `—`。I→0 稳定，I→1 不稳定 |
| 层 | 沿用 [`../go/README.md`](../go/README.md) 的 L0–L3；`setup` 按实际依赖补进 L1，`gate` 标 T（检查器） |
| 测试 import | **不计入** fan-in/fan-out；否则 `cases`↔`world` 会出现第二圈假边 |

### 1.2 取数命令

原始数据只有两条命令，其余都是对输出的计数：

```sh
cd go

# 1) 包与直接 import（fan-in / fan-out 的唯一来源）
go list -f '{{.ImportPath}}|{{join .Imports " "}}' ./...

# 2) 包目录、生产/测试文件与行数
go list -f '{{.ImportPath}}|{{.Dir}}' ./...
```

计数脚本（PowerShell 7，2026-11-22 实际跑过的那一版）：

```powershell
cd go
$rows = go list -f '{{.ImportPath}}|{{.Dir}}|{{join .Imports " "}}' ./...
$all=@(); $imp=@{}; $prod=@{}; $test=@{}; $pf=@{}; $tf=@{}
foreach ($r in $rows) {
  $p,$d,$i = $r -split '\|'
  $all += $p
  $imp[$p] = @($i -split ' ' | Where-Object { $_ -like 'reassay/*' })
  $prod[$p] = [int](Get-ChildItem $d -Filter *.go -File |
    Where-Object { $_.Name -notlike '*_test.go' } |
    ForEach-Object { (Get-Content $_.FullName).Count } | Measure-Object -Sum).Sum
  $test[$p] = [int](Get-ChildItem $d -Filter *_test.go -File |
    ForEach-Object { (Get-Content $_.FullName).Count } | Measure-Object -Sum).Sum
  $pf[$p] = @(Get-ChildItem $d -Filter *.go -File | Where-Object { $_.Name -notlike '*_test.go' }).Count
  $tf[$p] = @(Get-ChildItem $d -Filter *_test.go -File).Count
}
$ca=@{}; foreach ($p in $all) { $ca[$p] = 0 }
foreach ($p in $all) { foreach ($q in $imp[$p]) { if ($ca.ContainsKey($q)) { $ca[$q]++ } } }
foreach ($p in $all) {
  $ce = $imp[$p].Count
  $i = if (($ce + $ca[$p]) -eq 0) { '—' } else { [math]::Round($ce / ($ce + $ca[$p]), 2) }
  "$p|$($prod[$p])|$($test[$p])|$($pf[$p])|$($tf[$p])|$ce|$($ca[$p])|$i"
}
```

测试函数与循环依赖：

```powershell
cd go
Select-String -Path (Get-ChildItem -Recurse -Filter *_test.go).FullName `
  -Pattern '^func (Test|Fuzz|Benchmark|Example)'                                 # 489 个
go build ./...; go vet ./...; go list -deps ./...                                # 全部 exit 0
go test ./... -count=1                                                           # 最终树全绿
```

循环依赖的确认不是靠「`go list` 没报错」这一句：把 §1.2 第 1 条输出的边建反图，
对 27 个包做 DFS，得到 **27 个节点 / 58 条边 / 0 个环**；`go list -deps ./...` 也
exit 0。Go 工具链本身会在编译期拒绝 import 环，这两条是同一个事实的两种取法。

### 1.3 局限

- **LOC 不是复杂度**。`world/instruction.go` 的 579 行是一个 17 路 `switch`，
  `world/world.go` 的 484 行是文件系统调用；两者行数接近，认知负担不同。
- **import 只说明静态依赖**。文件锁、跨进程写、HTTP 调用、SSE 背压都不在图上；
  `kernel` 与 `filesystem` 的「两个写域」是行为耦合，不是 import 边。
- **fan-in/out 按包计，不按类型/函数计**。`host` 对 `world` 只算 1 条边，但它直接
  序列化 `world.Record`，这是比一条 import 更紧的耦合（§5.5）。
- **没有历史共变数据**。§6 的「改动半径」是静态引用半径，不是 `git log` 里
  「过去总是一起改」的频率；两者可能不一致。
- **没有覆盖率**。全文的「测试覆盖」指职责面有没有断言，不是行覆盖。
- **数字是工作树，而且树在动**。OVERVIEW §0.1 是 17,879 / 15,263（最终树）；
  本文件 §2 的逐包表是 11:28 快照，两者有少量时点差（并发新增测试与改名），
  结构与比例不变。以 OVERVIEW 的总量为准。

---

## 2 总表

全仓：**27 个包**（18 库 + 9 入口）、**77 个生产 `.go` / 77 个测试 `.go`**、
**17,879 生产行 / 15,263 测试行（最终树；下表逐包为 11:28 快照）**、**58 条内部 import 边**（35 条库内 + 23 条入口边）、
**489 个 `Test`/`Fuzz`/`Benchmark` 函数**（另有 5 个在 `cases/testdata` 的 fixture 里，
不计入包统计）。

### 2.1 库包（18）

| 包 | 层 | 生产 | 测试 | 文件(产/测) | Ce | Ca | I | 一句话职责 |
|---|---|---:|---:|---:|---:|---:|---:|---|
| `agent` | L2 | 700 | 465 | 3/2 | 3 | 3 | 0.50 | 模型→工具→模型的循环 + 五个工具 |
| `host` | L2 | 1,149 | 1,332 | 5/5 | 5 | 2 | 0.71 | 界面 HTTP：只读 API + SSE + 两个写端点 + setup |
| `modelserver` | L2 | 931 | 649 | 3/2 | 2 | 3 | 0.40 | 模型侧服务：密钥、座位、用量、幂等回执 |
| `contextserver` | L2 | 1,143 | 663 | 3/2 | 10 | 1 | 0.91 | 上下文服务：推导 + 读回执 + `/v1/exec` |
| `cases` | L2 | 1,350 | 127 | 5/1 | 7 | 1 | 0.88 | 十二格用例 + 指令注册卡口 |
| `filesystem` | L1 | 646 | 1,589 | 3/8 | 3 | 5 | 0.38 | FS 调度器：票号、屏障、原子写链（第二写域） |
| `kernel` | L1 | 560 | 446 | 3/2 | 2 | 2 | 0.50 | 写门：锁、组原子、先记账后改世界、HLC |
| `bash` | L1 | 3,969 | 2,080 | 14/12 | 1 | 5 | 0.17 | 被拦截的 bash：切词、解析、执行、外部程序 |
| `setup` | L1 | 412 | 198 | 1/1 | 2 | 2 | 0.50 | 本地账户与 BYOK 的落盘 |
| `localtoken` | L1 | 57 | 80 | 1/1 | 0 | 2 | 0.00 | 回环服务共用令牌 |
| `shell` | L1 | 259 | 152 | 1/1 | 0 | 1 | 0.00 | 用系统浏览器开应用窗口 |
| `world` | L0 | 3,277 | 4,287 | 14/19 | 0 | 11 | 0.00 | 世界、对象库、隐藏集、指令、链、快照、指纹 |
| `store` | L0 | 856 | 1,043 | 3/9 | 0 | 7 | 0.00 | 会话日志（SQLite / PostgreSQL） |
| `llm` | L0 | 1,204 | 655 | 4/3 | 0 | 6 | 0.00 | 四种 wire 的编解码与流式 |
| `hlc` | L0 | 409 | 486 | 2/1 | 0 | 6 | 0.00 | 混合逻辑时钟 |
| `auth` | L0 | 594 | 984 | 2/3 | 0 | 0 | — | 权限衰减代数；生产零引用 |
| `web` | L0 | 11 | 0 | 1/0 | 0 | 1 | 0.00 | `//go:embed` 静态资源，无 Go 逻辑 |
| `gate` | T | 0 | 812 | 0/1 | 0 | 0 | — | 文档/代码/证明一致性检查，只有测试 |

### 2.2 入口（9）

| 包 | 生产 | 测试 | 文件(产/测) | Ce | Ca | I | 职责 |
|---|---:|---:|---:|---:|---:|---:|---|
| `cmd/cases` | 107 | 0 | 1/0 | 1 | 0 | 1.00 | 跑十二格用例 |
| `cmd/contextserver` | 139 | 0 | 1/0 | 3 | 0 | 1.00 | 起 contextserver |
| `cmd/hostserver` | 50 | 0 | 1/0 | 1 | 0 | 1.00 | 开发用 host，固定端口 |
| `cmd/modelserver` | 74 | 0 | 1/0 | 1 | 0 | 1.00 | 起 modelserver |
| `cmd/msg` | 549 | 233 | 1/1 | 7 | 0 | 1.00 | 发一条消息，追加一轮 |
| `cmd/msglog` | 277 | 99 | 1/1 | 1 | 0 | 1.00 | 看会话 / 导出 JSONL |
| `cmd/reassay` | 92 | 134 | 1/1 | 3 | 0 | 1.00 | 分发壳：起 host + 系统浏览器 |
| `cmd/seed` | 381 | 0 | 1/0 | 5 | 0 | 1.00 | 造演示世界与会话 |
| `cmd/undo` | 106 | 72 | 1/1 | 1 | 0 | 1.00 | 第三个写入口：按链撤销 |

入口的 I 全是 1.00（Ca=0），符合预期：它们是叶子，只被 `main` 调用。

### 2.3 测试面

| 包 | 测试函数 | 断言的是哪一面 | 备注 |
|---|---:|---|---|
| `world` | 123 | 路径、对象库、隐藏集、指令往返、链完整性、撤销、行模型、快照、fuzz | 6 个 chain 测试 1,171 行 |
| `bash` | 74 | 切词、语法、词表、sed、管道、外部程序、命名空间 | 1 个 fuzz |
| `filesystem` | 70 | 票号、屏障、工具、读凭据 | 测试行数是生产的 2.46 倍 |
| `host` | 33 | API、SSE、保存 CAS、补账、setup | 5 个测试文件 1,332 行 |
| `auth` | 25 | 权限衰减 A1–A6 | 生产零引用；测试比生产多 390 行 |
| `store` | 24 | SQL 语义、PG 离线/在线、读事件、todo | 1 个外部测试包 |
| `llm` | 20 | 四种 wire 编解码、流式、SSE | 1 个 fuzz |
| `agent` | 19 | 循环、工具、截断 | — |
| `kernel` | 15 | 组原子、锁、保存 CAS | — |
| `hlc` | 13 | 单调、重启、并列 | — |
| `modelserver` | 13 | 回放、409、座位、用量 | 只有外部测试包 |
| `contextserver` | 12 | 推导、exec、读回执 | 只有外部测试包 |
| `gate` | 10 | 层级/命名/词表/UI/依赖/路由/命令/链接/fuzz/证明单元 | 只有测试的包 |
| `cmd/msg` | 8 | 一轮消息的落盘 | — |
| `setup` | 7 | 注册、密钥、格式检查 | — |
| `shell` | 6 | 选浏览器、回退 | — |
| `cmd/msglog` | 4 | 列表 / 导出 | — |
| `localtoken` | 3 | 令牌生成、常数时间比较 | 只有外部测试包 |
| `cases` | 3 | 词表卡口、十二格 | 单个测试 66 秒 |
| `cmd/reassay` | 1 | 起服务、开界面 | 全绿 |
| `cmd/undo` | 1 | 按链撤销 | — |

**没有测试文件的包**：`cmd/cases`、`cmd/contextserver`、`cmd/hostserver`、
`cmd/modelserver`、`cmd/seed`、`web`。前五个是组装代码（`cmd/` 里没有规则），
`web` 的检查在 `tools/ui-check.ps1`，不在 Go 测试里。

**只有外部测试包的包**：`contextserver`、`modelserver`、`localtoken`。测试只走
导出 API，这对服务边界是好事：内部重构不会因为测试在同一包里而变容易，也就不会
偷偷依赖实现细节。`world` 的 fuzz 也是外部包（`world_test`）。

Fuzz 目标 4 个：`bash.FuzzParseScript`、`llm.FuzzWireDecode`、`world.FuzzResolvePath`、
`world.FuzzSpliceOp`。

---

## 3 依赖图

箭头 = 生产 import 方向。测试 import 不画。层号沿用 `go/README.md`；`setup` 补进
L1，`web` 放 L0（静态资源，无内部依赖），`gate` 是检查器（T）。

```
L3 入口
  cmd/reassay ─────▶ host, setup, shell
  cmd/hostserver ──▶ host
  cmd/contextserver ▶ contextserver, modelserver, world
  cmd/modelserver ─▶ modelserver
  cmd/msg ─────────▶ agent, bash, filesystem, hlc, llm, store, world
  cmd/msglog ──────▶ store
  cmd/seed ────────▶ bash, filesystem, hlc, store, world
  cmd/cases ───────▶ cases
  cmd/undo ────────▶ world

L2 编排
  agent ───────────▶ filesystem, llm, store
  host ────────────▶ kernel, setup, store, web, world
  modelserver ─────▶ llm, localtoken
  contextserver ───▶ agent, bash, filesystem, hlc, kernel, llm,
                     localtoken, modelserver, store, world   (10 条，最宽)
  cases ───────────▶ agent, bash, filesystem, hlc, llm, store, world (7 条)

L1 机制
  filesystem ──────▶ bash, hlc, world
  kernel ──────────▶ world, hlc
  bash ────────────▶ world
  setup ───────────▶ llm, world
  localtoken ──────▶ （无）
  shell ───────────▶ （无）

L0 基础
  world ───────────▶ （无）
  store ───────────▶ （无）
  llm ─────────────▶ （无）
  hlc ─────────────▶ （无）
  auth ────────────▶ （无；也没有消费者）
  web ─────────────▶ （无）
```

读图：

- **所有边都向下**，没有回边，也没有跨过 L1 直接写 L0 的 L2 包——`host` 虽然 import
  `world`，读的是只读视图，写走 `kernel`。这是分层成立的部分。
- `contextserver` 是唯一同时 import `kernel` 与 `filesystem` 的包（§5.2）。
- `cases` 横跨 7 个包，但它只被 `cmd/cases` 依赖（Ca=1），是「叶子上的集成器」。
- `world` 被 11 个包直接依赖；去掉 `cmd/` 后仍有 7 个库包。它是图中的汇点。
- `auth` 在图上是一个孤点：没有出边，也没有入边。✅ 测试覆盖它，但生产代码没有
  任何一处 import。

---

## 4 内聚评估

判定口径：一个包有几种「变化原因」（改 A 会不会顺手改 B），证据看文件和入口，
不看行数。下面每条都给出文件/函数。

### 4.1 `world`：8 个变化原因挤在一个 I=0 的包里 🚧

3,277 生产行 / 14 个文件（Windows 构建 13 个，`link_unix.go` 16 行不参与）。
按职责拆开看：

| 职责 | 文件（行数） | 关键函数 |
|---|---|---|
| 路径解析与世界读写 | `path.go` 334、`world.go` 484 | `resolve:41`、`ValidSegment:233`、`ReadBytes:201`、`List:407` |
| 隐藏集 H | `world.go` | `Hide:101`、`Unhide:157`、`clearHiddenMarker:183` |
| 对象库 O | `objects.go` 246、`limits.go` 31 | `openObjects:39`、`put:85`、`get:142` |
| 指令与逆元 | `instruction.go` 579、`effect.go` 119 | `Kinds:55`、`Apply:101`、`Inverse:240` |
| 链 | `chain.go` 545 | `Append:222`、`Verify:335`、`UndoN:490` |
| 快照与对账 | `snapshot.go` 344、`baseline.go` 77 | `Capture:32`、`MergeExternal:187`、`SpliceOp:326` |
| 行模型 | `doc.go` 317 | `ParseDoc:32`、`SpliceLines:116`、`RestoreBytes:281` |
| 指纹与摘要 | `fingerprint.go` 148、`digest.go` 15 | `Fingerprint:38`、`ScanFingerprint:50` |

判断：**确实过多**，但不是「文件多」，而是三件事被绑在一起：

1. **类型与执行绑在一起**。`world.Op` 是链的记录格式，`Op.Apply`/`Op.Inverse`
   又直接操作 `*World`。改一个指令名要同时动「数据形状」和「执行语义」。
2. **链与世界绑在一起**。`chain.UndoN(w *World, count int)`（`chain.go:490`）
   和 `UndoGroup(w *World, ...)`（`chain.go:431`）让链反向依赖世界执行。
   这是拆 `chain` 的真障碍，不是 545 行这个数字。`chain.go` 的 6 个测试文件
   共 1,171 行，也说明链已经是包内的独立子域。
3. **转换与执行绑在一起**。`MergeExternal`/`SpliceOp`（`snapshot.go:187/326`）
   是「把外部改动变成 Op」的转换器，和「把 Op 落到盘上」是两种变化原因。M3 的
   「Diff 纯化、bash 只产 Op」正是冲这一点。

反面证据（说明它内聚「够用」）：14 个文件没有互相乱引用，`world.go` 不认识
`Chain`（`chain.go` 之外几乎没有 `Chain` 类型引用），`doc.go` 是纯函数、不碰
文件系统。所以现在能做的是**切出子域**，不是重写。

### 4.2 `host`：三个变化原因，但每个都很薄 🚧

1,149 生产行 / 5 个文件：

| 职责 | 文件 | 证据 |
|---|---|---|
| HTTP 形状：14 条路由、10 个 handler、响应结构、错误映射 | `host.go` 648 | `buildRoutes:117`；`handleFile:437`、`handleFileSave:460`、`handleSync:503` |
| SSE：hub、轮询、断线重连 | `events.go` 287 | `newHub:55`、`publish:61`、`handleEvents:223` |
| 本地 setup：5 个 handler | `setup.go` 144 | `handleSetup:45`…`handleSetupCheck:102` |
| 监听与生命周期 | `serve.go` 43、`loopback.go` 27 | `Serve:16`、`RequireLoopback:14` |

判断：偏胖，但**不混乱**。三个变化原因之间不共享可变状态（hub 只在 `events.go`），
也没有业务规则。真正的问题不是职责数量，是并发边界：`handleFile` 直接读世界、
不取 `kernel` 的锁（OVERVIEW §5.4 第 2 条）。拆文件只能让「648 行」好看一点，
不会让读写变安全。

### 4.3 `contextserver`：服务 + 推导 + 执行 🚧

1,143 生产行 / 3 个文件：

- `contextserver.go` 445：进程装配、挂载解析、token、health、`/v1/read`、`/v1/reads`、
  `/v1/context`、`resolveMount:380`、`validMountName:420`。
- `derive.go` 322：`Derive:77`、`changes:145`、`reads:177`、`stale:223`、`render:238`。
- `exec.go` 376：`handleExec:84` 一条约 230 行的路径，串起「取历史 → 推导 → 问
  modelserver → `agent.Execute` → 记会话 → 回收读凭据」。

判断：按**进程**看，它的状态主人是一个（这个工程的读面），切得对；按**包**看，
三个变化原因（端点形状、渲染策略、执行循环）都在一个包里，而且 `exec.go` 同时
依赖 `agent`/`filesystem`/`kernel`/`modelserver`/`store` 五个执行相关包。它 I=0.91
（最不稳定），这是合理的——它本来就该跟着变化走；代价是 10 条内部依赖，改一处
执行语义要同时看三个文件。

可以拆的最小单元是 `exec.go` 里的「消息转换」四个小函数
（`execHistory:315`、`execTools:339`、`storeToolCalls:351`、`execReadRef:361`），
但收益中等，见 §7。

### 4.4 `cases`：一个目的，五种手段 ✅（用途上）

1,350 生产行 / 5 个文件：`cases.go` 132（剧本加载）、`fake.go` 137（假厂商）、
`run.go` 501（执行与四条断言）、`gates.go` 176（工具链 gate）、`ops.go` 404
（17 条 `opLaws` 注册卡口）。

判断：作为「验证器」内聚成立——所有文件都为同一个目的服务。要注意的是它**不是
测试包**：5 个文件都是非 `_test.go`，会被编进 `cmd/cases`。它只被 `cmd/cases`
import（Ca=1），所以别的生产包不要 import 它；现在没有，但也没有规则挡。

### 4.5 内聚好的包

| 包 | 证据 | 判断 |
|---|---|---|
| `hlc` | 409 行 / 2 文件，零内部依赖，一个不变量（单调、跨重启不回退），13 个测试 | ✅ 样板 |
| `llm` | 1,204 行 / 4 文件，零内部依赖，按「方向」分文件：`wire.go` 475、`stream.go` 342、`sse.go` 85、`llm.go` 302 | ✅ 样板：复杂度都在 wire，没有第二件事 |
| `store` | 856 行 / 3 文件，零内部依赖，一个状态（会话），24 个测试覆盖两种数据库 | ✅ 包内聚；但 `store.go` 732 行混了 schema、SQL、todo 渲染、摘要、`Home`/`ProjectKey`/`Root` 路径推导，属于「文件胖、包不胖」 |
| `localtoken` | 57 行 / 1 文件，一个判断（常数时间比较 + 0600） | ✅ |
| `modelserver` | 931 行 / 3 文件：`chat.go` 488、`modelserver.go` 319、`client.go` 124 | ✅ 转发与记账两件事，边界清楚 |
| `auth` | 594 行 / 2 文件，权限代数自洽 | ✅ 内聚，但零消费者——这是接线问题，不是内聚问题 |

---

## 5 耦合评估

### 5.1 稳定依赖原则：现在 0 条违背，M1 会造出第 1 条

对 58 条边逐条比较 `I(源) >= I(目标)`，**没有一条违背**。稳定性从低到高：

```
I=0.00  world store llm hlc web localtoken      （auth 无依赖边，记 —）
I=0.17  bash
I=0.38  filesystem
I=0.40  modelserver
I=0.50  kernel setup agent
I=0.71  host
I=0.88  cases
I=0.91  contextserver
I=1.00  全部 cmd/
```

接近违背 / 将来会违背的两处：

| 边 | I(源) | I(目标) | 现在 | 说明 |
|---|---:|---:|---|---|
| `filesystem → kernel`（M1 计划） | 0.38 | 0.50 | 不存在 | 一旦加上就是**违背**：更稳定的 `filesystem`（5 个依赖者）指向更不稳定的 `kernel`（2 个依赖者） |
| `contextserver → kernel` | 0.91 | 0.50 | 不违背 | 但 contextserver 只用了 `kernel.Open/World/Chain`，没调用 `Apply`（§5.2），是「借道」不是「过门」 |

M1 之前要先想清楚第一条：如果 `filesystem` 迁进 `kernel`，应该让 `kernel` 的 Ca
从 2 涨到 4（host + filesystem + contextserver 的写路径 + 可能的 cmd/undo），
I 降到 ~0.33，边就顺了；或者干脆把两个包合成一个「写门」包。**先加边、再解释
稳定性，会留下一条长期逆向依赖。**

### 5.2 `contextserver` 同时 import `kernel` 与 `filesystem` 的含义

事实：

- `contextserver.go:103` `kernel.Open(cfg.Root)`，`:134`
  `filesystem.New(k.World(), k.Chain(), mount)`；`:97` 的注释自己写着
  「FS manager 拿的是 k.World()/k.Chain()，执行走 filesystem；kernel 写门尚未接入」。
- 全包没有一处 `k.Apply`；`exec.go` 走的是 `agent.Execute → filesystem.Run`。

三层含义：

1. **这个 import 不提供门的任何保证**。锁、组原子、先记账后改世界、HLC 推进都在
   `kernel.Apply` 里；contextserver 拿到的是 `World`/`Chain` 句柄，绕过门不需要改
   import，只要调用 `World.WriteBytes` 即可。import 层面的边界挡不住能力层面的绕行。
2. **`kernel` 被当成构造函数用**。它的职责是「唯一写入口」，现在多了一个「打开
   世界与链」的职责；`contextserver` 因此依赖 `kernel` 的 0.50 稳定性，只为拿两个
   指针。这是职责外溢，也是 §5.1 里那条「不违背但不健康」的边。
3. **同一进程里有两个写域**。`filesystem` 有票号与读写锁，`kernel` 有文件锁；两者
   互不知道。M1 要拆的不是 import，是「谁持有链的追加权」。

### 5.3 `cases` 依赖 7 个包：合理

数据：`agent`、`bash`、`filesystem`、`hlc`、`llm`、`store`、`world`，共 **7 个**
（有的统计会数成 8；按当前工作树的 `go list` 输出复核是 7）。Ca=1、I=0.88。

判断：**合理**。它是端到端验证器，被测的就是「假厂商 → llm → agent → filesystem →
世界/链 → store」这条链路；只依赖两三个包就测不到链路。它的断言直接读
`record.Pairs`/`pair.Forward.Kind`（`run.go:166`、`:232`），链格式一变就红——这是
期望行为（会红的 gate），不是耦合缺陷。

真正的风险不是依赖多，是**没有规则阻止生产包 import 它**。今天只有 `cmd/cases`
依赖（Ca=1），但 `cases` 是普通库包，任何包都能 import 它并顺手拿到假厂商与
十二格逻辑。建议在 `go/gate` 里加一条「除 `cmd/cases` 外不得 import `reassay/cases`」。

### 5.4 `host` 不 import `filesystem`/`bash`：边界成立，但是目录边界

事实：`host` 的内部 import 是 `kernel`、`setup`、`store`、`web`、`world` 五个，
没有 `filesystem`/`bash`。`go/gate` 的 `Test05DependencyDirections`
（`gate_test.go:331`）会挡 `reassay/fsman`、`reassay/filesystem`、`reassay/bash`，
`go test ./gate` 绿。

这条边界保证的是「界面不经过 FS 调度器」，**不保证**：

- **不直接读世界**。`handleFile`（`host.go:437`）调 `world` 的读接口，不取
  `kernel` 的文件锁；组内改到一半时可能读到中间态。
- **不认识模型密钥**。`host → setup → llm` 是一条新的传递依赖：host 自己不 import
  `llm`，但链接进了厂商表。目前「host 不认识密钥」靠的是**没人调用**
  `setup.Store.Key`（`setup/setup.go:238`；生产代码零调用，只有
  `setup/setup_test.go:130` 用），而不是类型隔离。写密钥的路径已经通了，读密钥的
  路径还没有消费者（见 §7 第 5 条）。

结论：边界成立，但它是一条 import 边界，不是能力边界。

### 5.5 其余耦合点

- **`bash` 既解析又执行**。`ParseScript`（`bash/script.go:115`）产出 `Script`，
  `Run`（`bash/atom.go:27`）和 `run.go:273 applyPair` 直接落 `world.Op`。
  `filesystem.Run` 只是调度，真正的写语义在 `bash` 里。M3 的「bash 只产 Op」会同时
  动 `bash` 与 `filesystem`。
- **命名空间规则有两份**。`setup` 用 `world.ValidSegment`（`setup.go:155`）校验
  owner/project；`contextserver` 用自己的 `validMountName`（`contextserver.go:420`）
  校验挂载名。两者不同：前者允许 Unicode、拒绝点开头；后者只允许 ASCII 字母数字
  `-` `_`。**注册时通过的名字，可能在 `/v1/context` 挂载时被拒**。
- **链记录直接是 API**。`host.go:208` 的 `Records []world.Record` 和
  `events.go:37` 的注释（「data 对 chain/record 而言就是 world.Record 本身」）意味着
  `Record` 的 JSON tag 一改，界面契约就变。`web/views/assay-model.js:289` 直接读
  `record.pairs`/`forward.kind`。
- **`cmd/msg` 直连 `llm`**。`cmd/msg` import 7 个包，自己 `new llm.Client`，不走
  `modelserver`。这不是包耦合，是部署耦合：密钥与出网因此有两个入口。
- **`auth` 零消费者**。`I=—`、Ca=0；权限格子存在，但没有任何写路径问过它。

---

## 6 变更耦合

### 6.1 改动半径表

「牵动包」只数直接引用点；「测试面」是会被迫改/会红的测试文件组。

| 改动 | 直接引用点 | 牵动 Go 包 | 测试面 | 半径 |
|---|---|---|---|---:|
| 新增/修改一条指令 | `world/instruction.go:55/101/240`；`cases/ops.go:68` 的 `opLaws`；`spec/*.dfy`；`core/SEMANTICS.md` §3–§4；`core/OVERVIEW.md` §3.4；`web/views/assay-model.js:398` 的 `shortKind`；`gate_test.go:209` 的硬编码 17 | 2（`world`、`cases`）+ gate | `world` 19 个测试文件 4,287 行；`cases` 3；`gate` 10 | 中 |
| 改链记录格式 | `world/chain.go:39` 的 `Record`、`:87` 的 `recordDigestInput`、`:106` 的 `digest`；`filesystem/filesystem.go:262`；`kernel/kernel.go`（`AppendAtomMeta` 调用）；`host/host.go:208`；`host/events.go:37`；`contextserver/derive.go:145`；`cases/run.go:232`；`cmd/undo`；`web/views/assay-model.js:289` | 6 库包（`world`、`filesystem`、`kernel`、`host`、`contextserver`、`cases`）+ `cmd/undo` + 前端 | `world` 6 个 chain 测试 1,171 行；`host` 5 个 1,332 行；`contextserver` 12；`cases` 3 | **大** |
| 改 HTTP API | `host/host.go:117` 的 14 条路由 / 10 个 handler；`host/setup.go` 5 个 handler；`web/api.js` + 其余 8 个 JS；`core/HOST-API.md`；`gate_test.go:449` 会要求路由写进表 | 1（`host`） | `host` 5 个 1,332 行；`web` 无 Go 测试，靠 `tools/ui-check.ps1` | 中（契约面） |
| 改 bash 词表/语法 | `bash/step.go` 567、`script.go` 438、`vocab.go` 39、`run.go` 648；`core/SEMANTICS.md` §4；`cases/gates.go:176` 的工具链 gate | 1（`bash`）+ 下游 `filesystem`、`cases` | `bash` 12 个测试文件 2,080 行 | 中 |
| 改 setup 注册/密钥 | `setup/setup.go:128/186/238`；`host/setup.go:45–102`；`web/views/setup.js` 224；`core/SETUP-API.md` | 2（`setup`、`host`） | `setup` 7；`host` 33 | 小 |

### 6.2 三条读法

- **指令是横向半径，链是纵向半径**。改指令主要动 `world` + `cases` + 证明 + 前端
  词表，不动 `host`；改链要穿过 `world → host → web` 三层，因为 `Record` 就是
  API 的序列化形状。前者宽而浅，后者窄而深。
- **半径最大的不是行数最多的包，是一个类型**。`world.Record` 在 `world` 之外被
  6 个包引用（`filesystem` 7 处、`host` 5 处、`cases` 3 处、`cmd/msg` 2 处、
  `cmd/undo` 1 处、`kernel` 2 处），它的 JSON tag 是界面契约。改它之前先跑
  `go test ./world ./host ./contextserver ./cases`。
- **API 的半径看起来小（1 个 Go 包），实际是「一个热文件 + 8 个冷文件」**。
  `host/host.go` 648 行里放着 14 条路由和全部响应结构，两个人同时加端点必冲突；
  `web/api.js` 是所有视图的公共入口，也是热点。

一个具体的漂移证据：`chain.go:87` 的 `recordDigestInput` 注释说它是「除 Hash 外的
全部字段，顺序是 seq, at, cmd, pairs, group, stage, call, kind, prev」——9 个字段；
结构体实际有 12 个（多了 `actor`、`owner`、`stamp`）。链格式已经长过注释，改格式的
人不能只读注释。

---

## 7 拆分/合并建议

按「收益 / 成本」排序，最多 6 条。每条都标注现在做、等 M1/M2、还是不该做。

| # | 建议 | 类别 | 收益 | 成本 / 风险 | 证据 |
|---|---|---|---|---|---|
| 1 | **统一 owner/mount 名的校验规则** | 现在就该做 | 消掉「注册通过、挂载被拒」的坑；命名空间只有一处定义 | 改 1 个谓词 + 2 处调用 + 测试。若统一到 ASCII 规则，已有 Unicode owner 会被拒，需要提示重填 | `setup/setup.go:155` 用 `world.ValidSegment`；`contextserver/contextserver.go:420` 用 `validMountName` |
| 2 | **给 `go/gate` 补 4 条依赖规则**：`contextserver`、`setup`、`filesystem`、`cases` | 现在就该做 | 把「现在恰好成立」变成「会红」；尤其 `cases` 只能被 `cmd/cases` import | 约 4 条 `depRule`，几十行；注意 `cases` 必须允许横跨 7 个包，规则要写「谁可以 import 它」而不是「它不许 import 谁」 | `gate_test.go:331` 目前只覆盖 host/world/kernel/llm/modelserver/store 六个包 |
| 3 | **`kernel` 收窄 + `filesystem` 迁入（M1）** | 等 M1 | 去掉第二写域；跨进程单写者成立；`contextserver` 不再需要「kernel 只用来 Open」 | 大：`filesystem` 5 个依赖者、1,589 行测试；先做跨进程锁测试；注意 I 反转（0.38 → 0.50） | `contextserver.go:97` 自认「kernel 写门尚未接入」；OVERVIEW §1.3/§5.4 |
| 4 | **`chain` 拆包（M2 之后）；`convert` 拆分（M3）** | 等 M2/M3 | 链独立后，改链格式不再牵动 `world` 的另外 7 个职责 | `UndoN(*World)` 必须先解（移到调用方或改成接口）；6 个 chain 测试文件 1,171 行要跟着搬；`world` 的 Ca=11 不会因此下降 | `world/chain.go:431/490`；`world/snapshot.go:187/326` |
| 5 | **`setup` 保持独立 L1，不并进 `host`** | 不该做（合并） | 两个消费者（`host`、`cmd/reassay`）；写的是 home 配置不是世界；已有 7 个测试 | 并进 host 会让 `cmd/reassay` 绕 HTTP 或复制逻辑；下放到 `llm` 或 `world` 更糟（它们不认识账户） | `host/host.go:53/82`；`cmd/reassay/main.go:70` |
| 6 | **不为微服务继续拆 Go 包** | 不该做 | — | 拆包不改变失败模式；现在 27 个包、2 个进程外服务，缺的是进程与接线 | `host` 不 import `contextserver`/`modelserver`；OVERVIEW §2.5 第 3 条 |

### 7.1 三个被点名的问题

**`world` 要不要拆 `chain` / `convert`？**

- `chain`：**现在不拆**。障碍是 `UndoN(w *World)` / `UndoGroup(w *World)` 的反向
  依赖（`chain.go:431/490`），不是文件数。真要拆，先把撤销移到「调用方持有世界」
  的一层，或让链只负责「读/验/追加」，撤销留在 `world`。6 个测试文件 1,171 行
  跟着搬，收益要等 M2 的链版本化才明显。
- `convert`：**等 M3**。`MergeExternal`/`SpliceOp` 是「外部改动 → Op」的转换器；
  M3 的目标是「Diff 纯化、bash 只产 Op、补账走同一个函数」。转换先纯化，再谈拆包；
  顺序反了会把 `bash` 的执行语义也拖进来。
- 现在最便宜的拆分其实是 `doc.go` 的行模型（317 行，纯函数，被 `instruction.go`
  和 `bash/sed.go` 用），但收益主要是命名，**也不建议现在做**——它会新增一个
  fan-in 2 的小包，换来一次全仓 import 改动。

**`setup` 应放哪层？**

L1，独立包，保持现状。理由：它拥有「本机账户」这一份状态；消费者有两个
（`host` 的 5 个 handler、`cmd/reassay` 的 onboarding 判断）；它不碰世界、不出网、
不认识模型调用。不要并进 `host`（`cmd/reassay` 会绕路），也不要下放到 `llm`
（厂商客户端不该认识 profile）或 `world`（世界不该认识账户）。
需要补的是「读密钥的人」：`setup.Store.Key` 现在只有测试在调；在 M5 把
`modelserver` 接上之前，BYOK 的写路径是通的、读路径是悬空的。

**是否值得为微服务继续拆包？**

不值得。当前的服务边界是进程边界（`modelserver`、`contextserver` 独立二进制），
不是包边界；再拆包不会让「杀 modelserver 不影响文件读写」更成立。缺的三件事是：
`filesystemserver` 进程（🧭）、`host → contextserver` 的接线（host 目前不 import
它）、`/v1/exec` 的 request id（重放会再跑一轮）。这三件都不靠新增包解决。

---

## 8 并行开发建议

### 8.1 可以两个人同时改（依赖方向 + 文件边界）

| A | B | 为什么安全 |
|---|---|---|
| `bash` 解析/词表 | `host` API/SSE | 无共同文件；`host` 不 import `bash`，gate 会挡 |
| `store` | `llm` / `hlc` | 三者零内部依赖，测试不共享 fixture |
| `web/views/edit.js` | `modelserver/chat.go` | 不同进程、不同文件、不同测试面 |
| `setup` | `cases` | `setup` 只被 `host`/`cmd/reassay` 用；`cases` 只被 `cmd/cases` 用 |
| `contextserver/derive.go` | `host/events.go` | 都只读链，不改链格式；一个渲染，一个推送 |

前提是**不改 `world.Op` 与 `world.Record`**。这两个类型是 A/B 的接缝；要改就先
停一个人。

### 8.2 必须串行

| 串行点 | 涉及文件 | 冲突形式 |
|---|---|---|
| 链格式 | `world/chain.go` + `host` 序列化 + `web/views/assay-model.js` + `cases/run.go` | 编译过、断言红；旧链验不过 |
| 指令词表 | `world/instruction.go` + `cases/ops.go` + `spec/*.dfy` + `SEMANTICS.md` + `gate` 的 17 | 卡口红；证明对不上 |
| 写门 | `kernel` + `filesystem` + `contextserver/exec.go` | 语义冲突（锁、组、票号），不是文本冲突 |
| 厂商表 | `llm.Vendors` + `setup` 的目录 + `modelserver` 配置 | 两处名单漂 |
| 文档/契约热点 | `core/OVERVIEW.md`、`go/README.md`、`web/api.js`、`host/host.go` | 文本冲突；路由与文档不一致 |

### 8.3 两人怎么切

- **A：写路径**——`world`（instruction/chain/objects）、`kernel`、`filesystem`、`bash`。
- **B：读路径与界面**——`host`、`web`、`setup`、`contextserver/derive.go`。
- **共享裁判**：`cases`、`gate`、`spec`。谁改词表或链，谁负责跑裁判；不要两个人
  同时改 `cases/ops.go`。
- 接缝只有两个类型（`world.Op`、`world.Record`）和两个文档（`SEMANTICS.md`、
  `HOST-API.md`）。这四处改动按「先文档、再代码、后前端」串行。

---

## 9 不知道 / 没测的

- **没有行覆盖率**。没跑 `go test -cover`；「有测试」只说明职责面有断言，不说明
  分支覆盖。
- **没有 `-race`**。`CGO_ENABLED=0`，实测 `go test -race ./hlc` 报
  `go: -race requires cgo; enable cgo by setting CGO_ENABLED=1`。并发测试是逻辑
  覆盖，不是数据竞争检测。
- **全量测试已在最终树重跑**：`go test ./... -count=1` 全绿。分析中途
  11:15 的一次失败（`cmd/reassay` 的 Content-Type）是并发编辑中的中间态，已修；
  不是稳定结论。
- **工作树在分析期间被并发修改**。基线之后新增了 `core/LAYERS.md`、
  `go/world/mutation_gap_test.go`（8 个测试）；`world` 的测试函数从 115 变成 123。
  §2 的逐包数字是 11:28 快照，与最终树有少量时点差；结构与比例不受影响。
- **没有历史共变分析**。§6 是静态引用半径；没有用 `git log` 统计「哪些文件过去
  总是一起改」。两者可能不一致。
- **没测运行时耦合**：跨进程同时写同一棵树、SSE 背压/断线、真实模型调用、崩溃窗口。
  import 图看不见这些。
- **fan-in 只数本仓库**。这是一个应用仓库，当前没有仓库外消费者数据。
- **LOC 含构建标签变体**。`kernel/lock_unix.go` 50 行、`world/link_unix.go` 16 行
  在 Windows 构建里不参与；按构建口径，`kernel` 少 50 行、`world` 少 16 行。
- **文档与树的漂移只核了三处**：包数（25 → 27）、行数（17,365 → 17,879）、
  gate 状态（README 曾写 ⛔，实际 `go/gate` 已有 10 项检查且绿，已改 ✅）。没有逐条核
  `OVERVIEW.md` §8 的其余条目。
- **没跑 `cmd/cases` 的十二格端到端**。只跑了 `go test ./cases`（通过，66 秒）；
  `go run ./cmd/cases` 的耗时与成功率未知。
