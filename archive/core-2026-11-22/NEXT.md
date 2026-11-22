# 交接：做完的、要你定的、在跑的

> 快照，现状以 [`OVERVIEW.md`](OVERVIEW.md) 为准（2026-11-22）。

> 写于 2026-11-22。给回来看的人：先看 §2 的决策，不需要决策的可以只看 §1。
> 所有"做完"都带提交号和验法；没验过的会明说。

## 1 已经做完的（可核验）

| 项 | 提交 | 怎么验 |
|---|---|---|
| 架构基调定稿：微服务（microservice）+ 严格注册，File/Session 归内核 | `37f601d6` | 读 `core/DESIGN.md` §1、`core/DECISIONS.md` A0 |
| 用户态/内核态完整设计 + 功能优先表 | `48d59749`、`3c9b036a` | `core/DESIGN.md` §0.1 |
| 子代理行业考察（122 个来源） | `4b6dab4f` | `core/research/README.md` |
| 依赖 3 → 2（删 postgresql-parser，`go.sum` 少 334 行） | `b066a735` | `go build ./...` |
| **写入口 `go/kernel`**：跨进程锁、组内原子回滚、actor/owner/stamp | `5dc22f32` | `go test ./kernel/...` |
| **HLC 接线**：每条链记录带逻辑戳，节点标识在 `.reassay/node` | `5dc22f32` | `go test ./kernel/... -run TestStamps` |
| **形式化补新原语**：splice / splice_restore / unlink 进模型 | `3c9b036a` | `pwsh -File spec/verify.ps1` |
| **host 走 kernel 门**：对账搬进 kernel.Reconcile | `5429e99b` | `go test ./host/... ./kernel/...` |
| **受控保存端点**：GET /api/file 带 digest，POST /api/file 冲突 409 | `5429e99b` | `go test ./host/... -run TestFileSave` |
| **项目完成用例**：六门语言 × 修复/重构十二格，假厂商驱动真 agent 循环 | `65a63aff` | `cd go && go run ./cmd/cases`（12/12） |
| **filesystem 归因与逻辑戳**：bash 与 write/edit 都带 `actor` / `record.stamp` | `cc2e99ea` | `go test ./filesystem ./kernel ./cases` |
| **write/edit 落成最小差异**：已存在的文件走 `fs.splice` | `a56b17c0` | `go test ./filesystem` |
| **用例 C5：指令有依据**：17 种指令逐条登记 | `9f032801` | `go test ./cases -run TestOpRegistry` |
| **E1 读只在读取方记录**：读回 `filesystem.Read`，落会话事件，链零改动 | 本次提交 | `go test ./filesystem -run TestRead`；`go test ./store -run TestReadEvent` |
| **E2 逆元改补偿语义**：`spec/Compensation.dfy`（28 个验证单元）；卡口（gate）带 Law/Granularity/Anchor/Residual/Test | 本次提交 | `pwsh -File spec/verify.ps1`；`go test ./cases -run TestOpRegistry` |
| **E3 世界不再按 5000 拒跑**：对象库 zstd、快照并行、上限可配 | 本次提交 | `go test ./world ./bash`；`REASSAY_SCALE=1 go test ./world -run TestCapture20000Files` |
| **E4 modelserver / contextserver 两个服务** | 本次提交 | `go test ./modelserver ./contextserver ./localtoken` |
| **E5 工具链收敛到六种** | 本次提交 | `go test ./bash -run TestSupportedToolchains`；`go test ./cases -run TestGateToolchains` |

**没验的**：界面不变量这一轮一次都没跑（按你的要求没开浏览器/hostserver）；V14 / V15
是之后补的，见 §1.7。
界面的状态还是上次的结论，不要当成刚刚验过。`hostserver` 也还没接 modelserver/contextserver。

## 1.5 界面离「软件目标」还差什么

| 层 | 现状 | 缺什么 |
|---|---|---|
| 读（数据面） | 7 个 GET + SSE；三视图渲真数据 | 基本不缺。diff 仍由前端算 |
| 写（动作面） | 端点 2 个：`POST /api/sync`、`POST /api/file` | `POST /api/undo`、`/api/ask`、`/api/approve`；界面上 0 个真按钮 |
| 驱动（执行面） | `hostserver` 不 import `agent`/`llm`/`filesystem` | 让 hostserver 能跑一轮：会话 + 工具循环 + 流式回传（M3） |
| 服务（本轮新增） | `modelserver`、`contextserver` 是**独立二进制**，有测试；contextserver 的 `/v1/exec` 已能驱动执行 | `hostserver` 还没接它们；界面看不到 `/v1/context`，也没有按钮调 `/v1/exec` |
| 语义（Assay） | 旧的「只读执行图」 | D1 改成组件认证后视图要重写；数据源在 M6/M7 |
| 架构（A0） | 单进程 `hostserver` 自己开 world/chain/store | M5 拆 `filesystemserver`/`modelserver`/`hostserver`；现在 modelserver/contextserver 已就位，差 filesystemserver 与接线 |
| 权限 | `go/auth` 零生产引用 | 审批往返（P0-4） |

一句话：界面还是**仪表盘**，不是**控制台**。本轮把「服务侧」的两块地基补上了，
但按钮、审批、执行面还是空的。

## 1.6 记录与逆元的边界（实测，不是设计意图）

| 问题 | 结论 | 证据 |
|---|---|---|
| 每次写都记吗 | 世界内、非点路径、经本运行时执行的写：都记 | `go test ./filesystem -run 'TestWritesAreRecorded\|TestExternal\|TestRefused'` |
| 读会记吗 | **记，但只在会话侧**：`{path, digest, via, call, lines}`，链上一条不加；读不改世界，不能撤销 | `go test ./filesystem -run TestRead`、`go test ./store -run TestReadEvent` |
| 读的盲区 | 外部程序读了什么**看不见**（它绕过我们的门）；`cat a > b` 整条是写原子；不带路径的 `grep` 记零条；失败的原子不记 | `go/bash/readpaths.go` 的注释里有完整清单 |
| 点路径与世界外 | 不记，也拦不住（`go env -w`、缓存、用户目录） | README「外部程序」段 |
| 权限位与 mtime | 不记、不还原：写回固定 `0644`，时间戳由文件系统重给 | `world.WriteBytes` |
| 大工程 | 不再按 5000 直接拒绝。上限由 `REASSAY_MAX_FILES` 配（默认 20 万）；超了才拒绝，并说明怎么调 | `go/world/limits.go` |
| 大工程的真实代价 | 一次快照 **2.3 ms/文件**：2 万文件 ≈ 47 s，且**每次**外部命令前后各一次快照。压缩不是瓶颈（文本压缩到 6%），扫描才是 | `REASSAY_SCALE=1 go test ./world -run TestCapture20000Files -v` |
| 撤销 | 文件内容与路径逐字节回种子；12 格里每格都验过 | `go run ./cmd/cases` |
| 链被改过 | 拒绝记账，并明说「这次改动没有记入指令链」 | `stateTamperedError` |
| 逆元成立到哪一层 | 字节粒度 5 种、行粒度 4 种（sed）、路径粒度 6 种（含 2 种 world 外的 `ext.*` 效果）、子树粒度 2 种（mkdir/rmdir）；粒度外的残留逐条写在 `ops.go` 的 Residual 里 | `go/cases/ops.go`、`spec/Compensation.dfy` |

## 1.7 界面这一轮用截图核过什么

截图脚本是本轮临时写的（`?check=1` + 无头 Chrome，等 `#chain-head` 变成数字才拍），
拍在 1600×1000 与 1280×800，三视图逐张看过；不变量 `tools/ui-check.ps1` 同时跑到 V1–V15。

| 发现 | 性质 | 现状 |
|---|---|---|
| `go/web/api.js` 里 `post()` 的形参 `body` 与函数体内的 `let body` 重名 | **整个前端脚本不执行**：顶栏静态，三栏全空 | 已修：形参改 `payload` |
| 密度三档几乎不生效：`body` 恒 13px、时间线行恒 24px、图节点恒 40px，只有 `.code-line` 随档变 | ⑥ 只在 edit 的代码区成立 | 已修：字号/行高/块距走 `--content/--row-h/--gap`；新增 **V14**（三档必须逐档变小，否则 FAIL） |
| edit 的「改动」卡对 `fs.splice` 记录说「不含可反算的字节前像」 | **审计说谎**：`splice_restore` 的 `pre/post` 就是被删/被插的字节，byte-exact 可逆 | 已修：卡片改成「可逆 · 恢复点 #10 · 字节 21 −48B +239B」+ 行级 diff |
| assay 执行图的边画在错的坐标系：只剩短桩，另有一条长虚线穿过 RECORD 列，`×N` 全丢 | ④「每条边必须能说出出处」失效——边没连到节点 | 已修：边按节点实测盒子的左右边画，`×N` 回来；新增 **V15**（节点不许相交、边的端点必须落在节点边上） |
| brief 会话概况三个数字缺 `tabular-nums` | V8 | 已修 |

自检里 V14 / V15 各有反例（`-Selftest` 报 9 个违规节点全抓到）。

还剩的界面毛病（没修，记在这里）：1280 宽下执行图比中栏宽，靠容器横向滚动，
PATH 列会被切在人眼看得见的位置；RECORD 进、PATH 出的边束在窄屏上互相擦过；
命令行文本仍然只截到 12 个字符（`echo '- [ ] 补…>_`）。

## 2 要你裁的

按"不定就卡住"排序。每条给了建议——同意的话回一句"都按建议"就行。

### 本轮新出现的、真正卡住「大工程可用」的一条

**D22 要不要一个显式的排除名单（`.reassayignore`）？**
现状：2 万文件的工程，每条外部命令要 47 秒。这些文件里绝大多数是
`node_modules/`、`target/`、`.venv/`、`build/` —— 它们对「可逆」没有价值，但
现在全在被记账。
建议：**要**，但必须是**声明式**的：`.reassayignore` 写在工程根、可见、进链
（第一次出现时记一条声明），被排除的路径在界面上明确标成「不观察」。
不做的话，大工程只有两个下场：每条命令等一分钟，或者把上限调到「不记账」，
后者等于把可逆性关掉。
不定的后果：这条是 M3 之前唯一挡在「能在真工程上跑」前面的东西。

### 立刻卡住 M2 的两条（还没定）

**D19 两种注册表用同一套存储与 schema，还是各一套？** 建议：同一套。
**D14 fs op 要不要走同一套认证？** 建议：要。本轮的 `ops.go` 已经把
Law/Granularity/Anchor/Residual/Test 五件套写出来了，但它只是**当前卡口（gate），
不是内核注册表**；D14 选「要」就是把这张表升级成 M2 的注册表，选「不要」则
`ops.go` 停在用例包里的卡口。

### M6 之前要定的

**D13 组件粒度与种类**：建议先只做五种（指令/工具/skill/MCP/模型预设）。
**D16 `Artifact` 里包不包括「可用 op 集」与 grant？** 建议包。
**D15 三种认证证据哪些算数？** 建议分级：证明 > 测试 > 签署。

### 可以晚一点，但别忘了

**D17 部署粒度**：建议工程级，会话只能引用。
**D18 回测判定标准**：建议只做并排给人看 + 成本对比。
**D9 座位数从哪来**：建议可配常数，按 provider 一条。（本轮先做成 `-seats` 常数。）
**D11 允许 fork 吗**：建议先不允许。
**D7 子代理怎么写文件**：建议先 A（只读），M9 再谈 B。

### 一条我已经替你定了默认值的

**D21 保存端点用什么表示字节**：已按 **base64** 做。

## 3 在跑的

没有子代理在跑。本轮三个子代理（记录规模、补偿证明、读记录）都已回收，
diff 我看过，gates 我自己重跑过。

## 4 之后的顺序

1. **hostserver 接服务**：`/api/context` 代理到 contextserver，`/api/ask` 走 modelserver 起一轮
   （这是 M3 的一半，也是界面从仪表盘变控制台的第一步）。
2. M1.2 收尾：`POST /api/undo`、删 `cmd/undo`（第三个门）。
3. M2：操作注册表——把 `ops.go` 的五件套升级成带版本的注册表，链带 op 版本，
   `SEMANTICS.md` 的 Op 表与前端 `shortKind` 从注册表派生（现在有三份手抄副本）。
4. M4：会话四命令（进程内）；`run` 记 `artifact_hash`；「运行中」由事件推导。
5. M5：拆 `filesystemserver`；modelserver/contextserver 已经在进程外了，只差接线与 token 分发。
6. M6–M8：组件、认证、回测、权限接线。

"最轻"这条我记着：不引框架、不引打包器、不引 node 依赖。本轮唯一的依赖变化是
`github.com/klauspost/compress`（zstd，纯 Go）——为了 2 万文件的对象库不把磁盘
吃满；压缩比在合成工程上是 6%，真实工程会差一些。现在跑起来是两个可选服务加
一个 `hostserver.exe`，前端 4,724 行原生 ES modules 由 `//go:embed` 进二进制。
