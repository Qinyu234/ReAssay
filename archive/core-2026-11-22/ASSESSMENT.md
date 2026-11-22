# 现状评估：用户态 / 内核态

> 快照，现状以 [`OVERVIEW.md`](OVERVIEW.md) 为准（2026-11-22）。

> 这是**评估快照**，不是规约。数字来自 `d3aa2e8a` 的工作树，`go test ./...` 全绿。
> 第 5 节的方案**未经裁决**：采纳之后才写进 `core/SEMANTICS.md` 和 `core/GUI.md`，
> 在此之前它们只是提案。

## 1. 手上有什么

15 个 Go 包，生产 12,783 行，测试 10,654 行，343 个测试，12 个包有测试。
前端 8 个 JS（4,724 行）+ 4 个 CSS（1,232 行），无框架、无构建、无 npm。

| 包 | 生产 | 测试 | 是什么 |
|---|---:|---:|---|
| `world` | 2,803 | 3,097 | 路径、对象库、Op 与逆元、链、快照、指纹 |
| `bash` | 3,503 | 1,573 | 解析 → 原子 → 执行；含 read 动词 |
| `llm` | 1,204 | 579 | 四家协议的编解码与流式 |
| `host` | 940 | 950 | HTTP 读 API + `/api/sync` + SSE |
| `store` | 826 | 975 | 会话/消息（SQLite 或 Postgres） |
| `agent` | 674 | 465 | 模型 → 工具 → 模型的循环 |
| `auth` | 594 | 984 | 权限衰减代数（**零消费者**） |
| `cmd/msg` | 520 | 194 | 模型进程入口 |
| `filesystem` | 502 | 1,180 | 写票号 + 读写锁 + 调 bash 执行 |
| `cmd/seed` | 377 | 0 | 造数据 |
| `hlc` | 347 | 486 | 混合逻辑时钟（**零消费者**） |
| `cmd/msglog` | 277 | 99 | 日志查询 |
| `cmd/undo` | 106 | 72 | 撤销（第三个门） |
| `cmd/hostserver` | 99 | 0 | 服务入口 |
| `web` | 11 | 0 | `//go:embed` |

**直接依赖只有两个**：`jackc/pgx/v5`（`store/postgres.go`）、`modernc.org/sqlite`
（`store/sqlite.go`）。其余全是这两家的传递依赖。

（评估发布时是三个，第三个 `auxten/postgresql-parser` 只用在 `store/sql_pg_test.go`；
按 D5 已删除，`go.sum` 少了 334 行。）

**没有消费者的代码**：`auth`（A1–A6 的目标是权限只能减，但生产代码零 import）、
`hlc`（零 import）。两者共 941 行生产代码、1,470 行测试。它们不是错的，是没有门。

**每个新文件要有头注释**这条规矩现在基本成立：15 个包都有 package doc；46 个生产
文件里 27 个把文件注释写在 `package` 之后（`world/doc.go`、`bash/run.go` 都是这个
写法），`go doc` 印不出来，人看得到。不用修，M1 的新文件照着写就行。

## 2. 用户态 vs 内核态：拿现有代码划一遍

判据只有一句：**绕过它之后，这件事还能完成吗？** 能 → 用户态。不能 → 内核态。

| 关注点 | 现在住在哪 | 应该在哪 |
|---|---|---|
| 文件内容、路径解析、挂载 | `world/world.go`、`path.go` | 内核（数据的真身） |
| Op 与逆元、字节级切片 | `world/instruction.go` | 内核 |
| 链、摘要、篡改检测 | `world/chain.go` | 内核 |
| 对象库、隐藏前像 | `world/objects.go` | 内核 |
| 崩溃记号 | `world/chain.go` | 内核 |
| **执行一个 Op** | `bash/run.go:273 applyPair` → `world/instruction.go:91 Apply` | **归属不明** |
| 解析（脚本 → Op） | `bash/script.go`、`step.go`、`sed.go` | 用户态（只产 Op） |
| 写互斥 | `filesystem.rw`（`filesystem.go:195`）、`host.syncMu` | 内核（现在有两把，各管各的） |
| 权限 | `auth`（无执行点） | 内核（未接线） |
| 会话语义 | `store` | 用户态 |
| 三视图 | `web/views` | 用户态 |

**关键发现：Op 这道边界其实已经存在，只是「执行」这个动作站错了边。**

模型路径：`bash.ParseScript` → 每个 `Atom` → `filesystem.runAtom` → `bash.Run` →
`applyPair` → `world.Op.Apply`。GUI 路径：`host.handleSync` →
`world.MergeExternal` → `markPairs` → 同样落到 `Op.Apply`。

两条路径都在执行 Op，但**各自加锁、各自开链**，而链是 `O_APPEND` 打开、
没有任何跨进程互斥（`world/chain.go:245`）。两个进程同时对同一棵树写，
今天不出事是因为没人同时跑。这就是"内核态"在定义上缺席的地方。

推论：把 `applyPair` + `Op.Apply` + `chain.Begin/Append/End` 收进一个包，
两边都调它，边界的形状就成立了，而不是靠约定。`bash` 于是回到它该有的角色：
**一个只负责把脚本翻成 Op 的用户态翻译器**（它现在叫 `Run`，实际在改世界，
名字和职责对不上）。

## 3. 三个面（加一个实验）对现状

| 面 | 起点抽象 | 代码 | 数据源 | 缺什么 |
|---|---|---|---|---|
| Edit | File | `views/edit.js` 797 + `edit.css` 279 | `GET /api/files`、`/api/file`、`/api/chain` | 不能保存（按钮 `aria-disabled` + `data-unwired`，`edit.js:263-267`）；diff 在前端算 |
| Brief | Session | `views/brief.js` 1,298 + `brief.css` 422 | `GET /api/sessions`、`/api/sessions/{id}`、`/api/events` | 不能发起（`brief.js:269`）；没有审批；没有子代理；`running` 恒为 `false`（`host.go:253`，`host_test.go:117` 还断言了这一点） |
| Assay | Context | `views/assay.js` 625 + `assay-model.js` 392 + `assay.css` 192 | `GET /api/chain`、`/api/sessions/{id}` | **做的是执行图/时间线**：按 D1 那是 Brief 的。Context 本身没有载体 |
| Experiment | 历史场景 | 无 | 无 | 没有记录每次调用的完整请求，无法回放 |

Assay 缺载体这件事是硬的：`system` 是命令行 flag（`cmd/msg/main.go:36`），
工具表硬编码在 `agent/tools.go`，没有 persona、没有 MCP、没有 skills、
没有项目上下文装载器。`llm.Request` 里有 `System`/`Tools`/`Model`/参数，
但**没有任何一处把实际发出去的请求留下来**。所以现在给 Assay 写多少 UI 都是假数。

## 4. 冲突与风险

| # | 冲突 | 证据 | 后果 |
|---|---|---|---|
| C1 | 写路径两个主人，跨进程无互斥 | `filesystem.go:204-215` 与 `host.go:479-506`；`chain.go:245` 无锁 | 并发时链可能交错/坏尾；`Verify` 事后才发现 |
| C2 | Assay 的抽象换了 | 现有 assay = 执行审查 | 1,100 行 UI 站错位置，但可整体平移 |
| C3 | Context 无载体 | 见 §3 | Assay 无对象；Experiment 无输入 |
| C4 | 权限库未接线 | `auth` 零 import | "Deterministic Floor"只存在于测试里；子代理"权限只能减"不可能成立 |
| C5 | 两套账本 | SQL 会话 + JSONL 链，join key 只有 `call` | 它们属于不同层（链=内核证据，会话=用户态），但没人明说 |
| C6 | 补账会重复记账 | 基线只存快照，不存链头 | 人改 → 外部程序已入链 → 再点补账，同一次改动记两遍 |
| C7 | 第三个门 | `cmd/undo` 直接 `chain.UndoN` | 三条路径三种约束 |

C1 是 bug，不是缺功能。它排在所有新功能前面。

## 5. 第一个里程碑（提案）

### M1 — 一个门：Op 只在一个地方被执行

范围：

1. `go/kernel/kernel.go`（新）：`K` 持 `*world.World` + `*world.Chain` + 文件锁。
   `Apply(meta, ops)` 在一个锁内做 `Begin → 执行 → Append → End`；`Capture`、`Undo`、
   `WriteFile(path, text, baseDigest)`。文件头写清"做什么/怎么做"。
2. `go/kernel/lock_windows.go` / `lock_unix.go`：`.reassay/lock`，
   `syscall.LockFileEx` / `syscall.Flock`。与现有 `world/link_*.go` 同款，
   无 cgo、无新依赖。
3. `go/world/snapshot.go`：把 `minimalSplice` 导出成 `DiffOps(before, after) []Op`，
   补账与保存共用同一个转换器。
4. `go/filesystem/filesystem.go`：删 `rw`；`runAtom` 调 `k.Apply`。票号留着——那是**公平性**，
   不是互斥，属于用户态的调度。
5. `go/host/host.go`：`/api/sync` 改走 `k.Apply`；新增 `POST /api/file`（带 `base`，
   不匹配则 409 且不落链）、`POST /api/undo`；沿用同一个 `onlyPost` + CSRF 契约。
6. 删 `go/cmd/undo`（功能进端点后它是第三个门）。
7. `views/edit.js`：保存按钮接上，提交时带 `base`。

接口草案：

```go
type Actor string // "human" | "model" | "external"
type Meta struct { Actor Actor; Call, Group, Cmd string; Stage int }
type Receipt struct { Seq int64; Hash string; Changed []string }

func Open(root string) (*K, error)
func (k *K) Apply(m Meta, ops []world.Op) (Receipt, error)
func (k *K) WriteFile(path, text, baseDigest string) (Receipt, error) // 409 语义在这里
func (k *K) Undo(n int) (Receipt, error)
func (k *K) Capture() (*world.Snapshot, error)
```

`Record` 加 `Actor` 字段，`omitempty`，老记录字节不变（与 `call` 同款）。

验收（都要能自动跑）：

1. **跨进程**：测试起两个子进程各 `kernel.Open` 同一 root，交替写，
   断言 `seq` 连续、`Verify()` 通过。
2. **竞争保存**：`base` 过期 → 409、世界不变、链不增。
3. **同一形状**：`human` 与 `model` 两条路径产生的记录字段集合相同，
   差别只有 `Actor`/`Call`/`Group`。
4. **静态**：`world.Op.Apply` 只被 `kernel` 引用。
5. undo 端点之后 `Verify()` 仍通过。

不做：进程隔离、权限检查、子代理、调用证据、任何 UI 改版（除保存按钮）。

估算 600 行含测试，两个提交。

### M1' — 备选：把发出去的请求记下来

`llm.Client` 加一个 exchange 回调；`agent.Runner` 每步往 `.reassay/calls.jsonl`
追加 `{at, call, provider, model, system_sha, system_bytes, tools[], messages,
max_tokens, temperature, usage, ttft}`。Assay 第一版只读它：显示"实际生效的上下文"
和相邻调用的 diff。

为什么排第二：它不修门；而且在门定下来之前插入第四本条子，等于再造一个没有主人的账本。
但它是 Assay、Experiment、Brief 成本统计三件事共同的**唯一前置**——这是 M2，
不是可选项。

## 6. 待裁决

> **这一节是发布当时（`72ba8e8d`）的清单，已经过时。** D1/D2/D4/D5/D6 已裁，
> 见 [`DECISIONS.md`](DECISIONS.md)；新的未决项在 [`DESIGN.md`](DESIGN.md) §8。
> 保留原文作为裁决时的上下文。

- **D1** Assay 换成 Context 之后，现有执行图/时间线是**搬进 Brief**（我建议），
  还是删掉重做？搬的话是一个机械提交，1,100 行不浪费。
- **D2** 门要不要真的跨进程？两条路：(a) 保留文件锁，`cmd/msg` 直接写；
  (b) 只允许 `hostserver` 写，`cmd/msg` 改成客户端。我建议 (a) 的锁 + (b) 的常驻写者，
  锁作为兜底。
- **D3** 子代理的进程语义现在设计，还是等 M3？建议推迟，但 `Record` 先留 `Owner`。
- **D4** Context 第一版：只记录事实（M1'），还是先做 persona 文件格式？建议只记事实。
- **D5** `postgresql-parser` 只在测试里用；删掉它（改成断言手写 SQL 的占位符形状），
  还是保留？
- **D6** `auth` 接在哪一层？建议 kernel（否则模型路径绕过它，C4 不成立）。

## 7. 这份评估没有做的事

没改一行代码；没把新的三视图写进 `core/GUI.md`；没动 README；没启动任何进程
（`hostserver`、浏览器、seed 都没跑）。所以界面的不变量仍然是上一次的结论，不是这一次的。
