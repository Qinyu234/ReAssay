# tools/ —— 检查器与实验工具导航

这一层放「不改产品代码、只验产品代码」的东西。全部 Windows 原生、无第三方依赖：
PowerShell + 系统自带 Edge + Go 标准库。

| 工具 | 验什么 | 会红的条件 | 典型耗时 |
|---|---|---|---|
| `ui-check.ps1` | 界面不变量 V1–V15（真 DOM + computed style） | 任一 FAIL / 报告缺失 / V 不全 / `-Selftest` 抓不到故意违规 | 20–40 s |
| `shot.ps1` | 截图（人工看「好不好用」，不判对错） | 找不到 Edge / 超时 | 8–15 s |
| `js/assay-model.test.mjs` | Assay 纯模型（图、时间线、影响面、`shortKind`） | `node --test` 失败 | <1 s |
| `consistency.ps1` | 文档 ↔ 代码 ↔ 证明的一致性静态检查 | 任一条不一致 | 5–15 s |
| `fuzz.ps1` | Go 原生 fuzz（解析、路径、指令、链记录） | 发现 panic / 不变量破坏 / 不可复现 | 每个目标 20–60 s |
| `mutate.ps1` | 变异测试：改一处源码，看测试会不会红 | 存活变异（测试没抓住）超阈值 | 5–15 min |

## 跑

从仓库根跑（脚本自己定位仓库根，不依赖当前目录的 `..`）：

```powershell
# 界面：先造种子、起 hostserver、无头 Edge 抓 DOM
pwsh -File tools/ui-check.ps1
pwsh -File tools/ui-check.ps1 -Selftest
pwsh -File tools/ui-check.ps1 -NoSeed -Root .tmp\demo -Db .tmp\demo.db

# 截图
pwsh -File tools/shot.ps1 -Url 'http://127.0.0.1:8787/?check=1#brief' -Out .tmp/shots/brief.png

# 纯模型单测
node --test tools/js/assay-model.test.mjs

# 文档/代码一致性
pwsh -File tools/consistency.ps1

# fuzz（可指定目标与时长）
pwsh -File tools/fuzz.ps1 -Fuzztime 30s
pwsh -File tools/fuzz.ps1 -Target FuzzParseScript -Fuzztime 60s

# mutation（可指定包与阈值）
pwsh -File tools/mutate.ps1 -Package world -MaxSurvivors 2
```

## ui-check 的约定

- **必须有真数据**：空世界里的 PASS 只证明空状态不丑。默认每次 `cmd/seed` 重建。
- **只读渲染结果**：不改界面、不点按钮、不连 SSE（`?check=1` 本来就不连）。
- **`-Selftest` 先注入违规**：如果检查器连故意坏的节点都抓不到，它已经失效，
  后面的 PASS 不算数。
- 退出码：全 PASS 为 0；任一 FAIL / SELFTEST FAIL / 报告缺失 / V1–V15 不全为 1。

## consistency 的约定

它只查**能机械判定的不一致**，不评价文风：

1. 分层 README 全部存在（根 / core / go / go/cmd / go/web / spec / tools）。
2. 依赖方向：`host` 不 import `filesystem`/`bash`；`world` 不 import `store`/`kernel`；
   `kernel` 只 import `world`/`hlc`；`modelserver` 不 import `world`/`store`。
3. 指令词表：`world.Kinds()` 的条数与 `core/FILESYSTEM.md` §3.3 的「17 / 15+2」一致；
   `cases.opLaws` 与词表双向一致。
4. 界面不变量：`go/web/checks.js` 的 `V*` 与 `core/UI.md`、README、`ui-check.ps1`
   的「V1–V15」一致。
5. 路由：`host.buildRoutes` 注册的 `/api/*` 与 `core/API.md` §1.2 的接口表一致。
6. 过时名字：全仓不再出现三个已废弃的 *d 服务名（model/context/host 加 d 的那种）；历史文档里的引用需改写。
7. 文档内链：所有相对 Markdown 链接指向真实文件。
8. 命令存在：README 里的 `go run ./cmd/X` 都能在 `go/cmd/X` 找到。

它是 `go/gate` 包的 test 的薄封装；`go test ./gate` 也会跑同一套断言。

## fuzz 的约定

- 每个目标允许的失败只有三类：panic、不变量破坏（例如路径逃出世界根）、
  同一输入两次结果不同。
- 发现失败先落 `testdata/fuzz/<FuzzName>/` 再修；语料要提交，回归要能重放。
- 默认短跑（20–30 s）是**回归**，不是证明；长跑（几分钟以上）才可能发现新路径。
- fuzz 不替代单元测试：它只证明「这一段没崩」，不证明「语义对」。

## mutation 的约定

- 只变异**语义关键**的文件：`world/instruction.go`、`world/path.go`、`kernel/kernel.go`、
  `hlc/hlc.go`、`store` 的 SQL 断言。
- 每个变异体只跑**相关包的测试**（不跑全仓），否则 15 分钟跑不完。
- 存活变异不是 bug，是**测试缺口**：要么补测试，要么在报告里写明为什么这个
  变异等价（等价变异不算存活）。
- 报告落 `.tmp/mutation/report.md`，包含：文件、行、原算子、变异后、是否杀死、
  哪条测试杀死的。

## 为什么不用框架

仓库的硬约束是「一个二进制拷走就能跑、无 npm、无 cgo、无第三方检查器」。这些
工具因此只依赖 PowerShell、Edge、Go；代价是脚本稍长，收益是十年后还能跑。
