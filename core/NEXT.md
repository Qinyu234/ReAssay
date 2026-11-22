# 交接：做完的、要你定的、在跑的

> 写于 2026-11-22。给回来看的人：先看 §2 的决策，不需要决策的可以只看 §1。
> 所有"做完"都带提交号和验法；没验过的会明说。

## 1 已经做完的（可核验）

| 项 | 提交 | 怎么验 |
|---|---|---|
| 架构基调定稿：micro server + 严格注册，File/Session 归内核 | `37f601d6` | 读 `core/DESIGN.md` §1、`core/DECISIONS.md` A0 |
| 用户态/内核态完整设计 + 功能优先表 | `48d59749`、`3c9b036a` | `core/DESIGN.md` §0.1 |
| 子代理行业考察（122 个来源） | `4b6dab4f` | `core/research/README.md` |
| 依赖 3 → 2（删 postgresql-parser，`go.sum` 少 334 行） | `b066a735` | `go build ./...` |
| **写入口 `go/kernel`**：跨进程锁、组内原子回滚、actor/owner/stamp | `5dc22f32` | `go test ./kernel/...`（9 条，含真起子进程验互斥） |
| **HLC 接线**：每条链记录带逻辑戳，节点标识在 `.reassay/node` | `5dc22f32` | `go test ./kernel/... -run TestStamps` |
| **形式化补新原语**：splice / splice_restore / unlink 进模型，T2+T3 证完 | `3c9b036a` | `pwsh -File spec/verify.ps1` → 63 units, 0 errors |
| **host 走 kernel 门**：对账搬进 kernel.Reconcile，删 syncMu 与临时回卷 | `5429e99b` | `go test ./host/... ./kernel/...`（kernel 5 条对账、host 5 条保存） |
| **受控保存端点**：GET /api/file 带 digest，POST /api/file base64+base，冲突 409 | `5429e99b` | `go test ./host/... -run TestFileSave` |
| **端口契约与文档对齐**：README / GAPS / SEMANTICS / GUI / HOST-API / DESIGN 按现状改 | 本次提交 | 读 `core/HOST-API.md` 路由表 |
| **项目完成用例**：六门语言 × 修复/重构十二格，假厂商驱动真 agent 循环 | `65a63aff` | `cd go && go run ./cmd/cases`（12/12，约 45 s） |
| **fsman 归因与逻辑戳**：bash 与 write/edit 都带 `actor` / `record.stamp` | `cc2e99ea` | `go test ./fsman ./kernel ./cases` |
| **write/edit 落成最小差异**：已存在的文件走 `fs.splice`，不再整文件重写 | `a56b17c0` | `go test ./fsman`；十二格里 edit 的指令变成 `fs.splice` |
| **用例 C5：指令有依据**：15 种 op 逐条登记，已证的必须能在 `spec/` 找到 lemma | `9f032801` | `go test ./cases -run TestOpRegistry` |

全套 Go 测试 360 个顶层测试通过（另有 cases 的 12 个子测试），`gofmt`/`go vet` 干净。

**没验的**：界面 V1–V13 这一轮一次都没跑（按你的要求没开浏览器/hostd）。
所以界面的状态还是上次的结论，不要当成刚刚验过。

## 1.5 界面离「软件目标」还差什么

读的那一层基本齐了；缺的是「让界面能做事」的几层。

| 层 | 现状 | 缺什么 |
|---|---|---|
| 读（数据面） | 7 个 GET + SSE；三视图都渲染真数据；`checks.js` 有 V1–V13 检查器 | 基本不缺。diff 仍由前端自己算（P1-8 可下沉到服务端） |
| 写（动作面） | 端点 2 个：`POST /api/sync`、`POST /api/file` | `POST /api/undo`、`/api/ask`、`/api/approve`；界面上 0 个真按钮（保存/发送/审批全是灰的 `未接线`） |
| 驱动（执行面） | `hostd` 不 import `agent`/`llm`/`fsman`，只轮询链头 | 让 hostd 能跑一轮：会话 + 工具循环 + 流式回传。这是最大的一格（M3） |
| 语义（Assay） | 旧的「只读执行图」 | D1 改成组件认证后视图要重写；数据源在 M6/M7，现在没有 |
| 架构（A0） | 单进程 `hostd` 自己开 world/chain/store | M5 拆 `fsd`/`modeld`/`hostd`；M2 注册表还没起，「严格注册」两条现在都是空的 |
| 权限 | `go/auth` 零生产引用 | 审批往返（P0-4）；没有它 `/api/approve` 只能是摆设 |

一句话：界面现在是**仪表盘**，还不是**控制台**。差的是 M1.2（undo 端点）+ M3（ask/审批/diff/claims）+ M4（会话四命令）+ M5 + M6/M7 + M8，其中 M3 决定它能不能「发起」而不只是「回看」。

**C5 暴露的形式化缺口**：`spec/Inverse.dfy` 的 `T2_AllOps` 覆盖 10 个构造子
（Redirect/RedirectAppend/Cp/Mv/Mkdir/Rmdir/Rm/Unlink/Splice/SpliceRestore），
`fs.sed_subst`、`sed_insert`、`sed_delete`、`sed_restore` 与 `fs.rm_undo` 没有模型，
登记表里标成「未证，靠单测兜底」。十二格实际用到 `sed_subst`（跨文件改名），
所以它每天都在跑、但没有形式化保证。## 1.6 记录与逆元的边界（实测，不是设计意图）

| 问题 | 结论 | 证据 |
|---|---|---|
| 每次写都记吗 | 世界内、非点路径、经本运行时执行的写：都记。工具 `write`、`echo >`、`mkdir`、`mv`、`rm`、`sed -i`、`gofmt -w` 各一条；外部程序写了一半点再失败也记 | `go test ./fsman -run 'TestWritesAreRecorded|TestExternal|TestRefused'` |
| 读会记吗 | 不记。`cat`/`grep`/`ls`/`go version` 一条都没有 | `TestReadsLeaveNoRecord` |
| 点路径与世界外 | 不记，也拦不住（`go env -w`、缓存、用户目录） | README「外部程序」段已有 |
| 权限位与 mtime | 不记、不还原：写回固定 `0644`，时间戳由文件系统重给 | `world.WriteBytes` |
| 大工程 | 世界超过 **5000** 个文件时，外部程序**直接拒绝执行**（不跑、不记，说明原因） | `bash/external.go` `maxExternalFiles` |
| 外部程序中途失败 | 已落盘的改动照样进链——失败不等于没发生 | `TestExternalProgramFailureStillRecords` |
| 撤销 | 文件内容与路径逐字节回种子；目录也回（`mkdir` 的逆元会删目录）；12 格里每格都验过 | `go run ./cmd/cases` |
| 链被改过 | 拒绝记账，并明说「这次改动没有记入指令链」，不往可疑的链上追加 | `stateTamperedError` / `linkTamperedError` |
## 2 要你裁的

按"不定就卡住"排序。每条给了建议——同意的话回一句"都按建议"就行。

### 立刻卡住 M2 的两条

**D19 两种注册表用同一套存储与 schema，还是各一套？**
建议：同一套。op 和组件的注册项同构（名字+版本+不可变+证据），一份实现省两遍。
不定会怎样：M2 的表结构一天之内就要写，改起来要迁移。

**D14 fs op 要不要走同一套认证（版本 + 证明义务 + 认证证据）？**
建议：要。逆元定律本来就有证明义务（`spec/*.dfy` 已经证了），注册表里留 `Proof` 字段就是为它。
代价：每个新 op 多一道"补证明"的手续；收益：注册表不只是白名单，是"证过的白名单"。
不定会怎样：M2 的 `OpSpec` 结构里少一个字段，之后加要改所有注册项。

### M6 之前要定的

**D13 组件的粒度与种类**：指令 / 工具 / skill / MCP / 模型预设，够不够？还要别的吗？
建议：先只做这五种，够用再加。粒度 = 一个不可变快照，不按文件切。

**D16 `Artifact` 里包不包括"可用 op 集"和 grant？**
建议：包。部署一个 artifact 同时部署一套权限，"部署"才有意义。这条影响 M6/M7 的接口。

**D15 三种认证证据（形式化证明 / 测试 / 人签署）哪些算数？**
建议：分级——证明 > 测试 > 签署，展示时标明等级，不合并成一个"已认证"。

### 可以晚一点，但别忘了

**D17 部署粒度**：工程 / 会话 / 全局？一个工程能否同时有多个部署（按会话覆盖）？
建议：工程级，会话只能引用不能覆盖（否则"现在生效的是哪一版"说不清）。

**D18 回测的判定标准**：行为一致、成本、还是都要人看？
建议：先只做"并排给人看 + 成本对比"，自动判定"等价"在有模型的系统里不可信。

**D9 座位数从哪来**：可配常数 / 按厂商配置。
建议：可配常数，按 provider 一条。别推导。

**D11 允许 fork 吗**：append-only 下 fork = 新 id 复制事件。
建议：先不允许。允许之后"哪条是主干"是新问题，现在没有需要它的功能。

**D7 子代理怎么写文件**：A 只读 / B 独立 worktree / C OS 沙箱。
建议：先 A，M9 再谈 B。C 在 Windows 上是 1–2 周，不是现在的事。

### 一条我已经替你定了默认值的

**D21 保存端点用什么表示字节**：我已按 **base64** 做（世界是字节精确的，JSON 字符串会弄坏非 UTF-8）。
如果你更想要人对可读的纯文本，说一声，我加 `?text=1` 的宽松模式，但默认仍是字节。

## 3 在跑的

两个子代理（回来我会先看 diff 再跑 gates，不会直接合）：

1. `host` 改成调 `kernel`，删 `syncMu`；`GET /api/file` 加 `digest`；新增 `POST /api/file`（base64 + `base`，冲突 409）+ 5 条测试。
2. 文档对齐：`README` / `GAPS` / `SEMANTICS` I6–I7 / `GUI` §5 的 assay / `HOST-API` 里过时的说法。

## 4 之后的顺序

1. M1.2 收尾：`POST /api/undo`、删 `cmd/undo`（第三个门）、`fsman` 的锁删掉改走门。
2. M2：操作注册表——15 个 op 注册进去，链带 op 版本，`SEMANTICS.md` 的 Op 表和前端 `shortKind` 从注册表派生（现在有三份手抄副本）。
3. M3：`Diff` 纯化，bash 只产 Op。
4. M4：会话四命令（进程内）；`run` 记 `artifact_hash`；"运行中"由事件推导（现在写死 `Running:false`）。
5. M5：拆进程（`fsd`/`modeld` + token 文件 + request id）。
6. M6–M7：组件、认证、回测；M8 权限接线；M9 子代理。

"最轻"这条我记着：不引框架、不引打包器、不引 node 依赖。现在跑起来只有一个
`hostd.exe` 加一个浏览器标签页，前端 4,724 行原生 ES modules 由 `//go:embed` 进二进制。
