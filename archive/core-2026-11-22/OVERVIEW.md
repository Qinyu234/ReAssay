# 设计总览

> 2026-11-22。这份文件是**地图**，不是规约全集：每一节只回答「整体怎么切、
> 边界在哪、现在到哪了」，细节指到唯一权威文档。所有「现状」都能用下面三条
> 命令复跑出来；写不出证据的，标成 ⛔ 或 🧭。
>
> ```
> cd go && go build ./... && go vet ./... && go test ./...
> pwsh -File spec/verify.ps1          # Dafny：99 个验证单元
> pwsh -File tools/ui-check.ps1       # 界面不变量 V1–V15
> ```

状态记号，全文一致：

| 记号 | 含义 |
|---|---|
| ✅ | 已落地，且有会红的 gate（测试 / 证明 / 检查器） |
| 🚧 | 部分落地：有代码，但边界或一处关键连接还缺 |
| ⛔ | 未实现；文档里只作为目标存在 |
| 🧭 | 目标形态（设计名，不代表代码里已有这个进程/类型） |

---

## 0 一句话与四条承诺

ReAssay 是一个**可撤回、可核对**的工程 agent 运行时：模型只能通过受控工具改
世界；每一次世界改动都以「正向指令 + 逆元」成对入链；撤销按链尾回退；模型调用
与上下文推导在另外两个进程里，各自持有自己那份状态。

四条承诺，后面每一节都是它们的展开：

1. **微服务**：按「谁拥有状态」切进程，不按代码目录切。只有 `modelserver` 出网、
   只有 `filesystemserver` 碰世界（🧭；当前由 `go/kernel` + `go/filesystem` 承担）。
2. **指令注册**：没登记的东西不能被使用。指令词表封闭，每种指令必须说明逆元靠
   什么成立、证据在哪；模型和视图都不能注册指令。
3. **可逆性**：逆元在执行**之前**算；它可以是补偿，但只在声明的粒度上成立，粒度
   外的差别必须写成显式残留。没有逆元的指令构造不出来。
4. **并发正确性**：写有全序，组内原子，读有屏障，提交即持久；能证明的进 Dafny，
   能测的进 Go 测试，只能运行时发现的（崩溃窗口、世界外效果）**明说，不假装**。

**反承诺**（同样重要）：不保证「世界之外」可逆（`git push`、docker daemon、
远端写）；不保证崩溃窗口原子（只留记号）；不保证链能发现尾部截断（需要带外
锚点）；不保证进程内状态在重启后还在（只有链与会话落盘）。

### 0.1 基线（2026-11-22，本工作树）

| 项 | 数 | 出处 |
|---|---:|---|
| Go 生产代码 / 测试代码 | 17,879 / 15,263 行 | `go/**/*.go` |
| 测试函数 | 489 个（`Test*` / `Fuzz*` / `Benchmark*`） | `Select-String '^func (Test|Fuzz|Benchmark)'` |
| Go 包 | 18 个库包（含 1 个只有测试的 `gate`）+ 9 个 `cmd/` 入口，共 27 个 | `go/` |
| 指令种类 | 17：15 种世界指令 + 2 种世界外效果 | `world.Kinds()` |
| 链记录 | 哈希连续、`fsync`、带 HLC 戳 | `world/chain.go` |
| 会话存储 | SQLite / PostgreSQL 同一套 SQL，两张表 | `store/` |
| 形式化证明 | 6 个 `.dfy`，99 个验证单元，0 errors / 0 warnings | `spec/verify.ps1` |
| 微服务 | 2 个独立进程（modelserver、contextserver）+ hostserver | `go/cmd/` |
| 界面 | 原生 ES modules，无框架、无构建，`//go:embed` | `go/web/` |

上面的 gate 在写这份文件时全部是绿的。**绿不等于完整**：第 8 节把「实现了」和
「设计要求」逐条对开。

---

## 1 全景

```
                     ┌──────────────────────────────┐
   浏览器 / 系统壳 ──▶│ hostserver（无状态 BFF）      │  GET /api/*  + SSE
   （cmd/reassay）    │  go/host + go/web            │  POST /api/sync | /api/file
                     └──────────────┬───────────────┘
                                    │ 只读查询 / 一次写入
                     ┌──────────────▼───────────────┐
                     │ 写门 go/kernel（🧭 filesystemserver 的一部分）│
                     │ 锁 · 组原子 · 先记账后改世界 · HLC │
                     └──────────────┬───────────────┘
                                    │ world.Op（正逆对）
                     ┌──────────────▼───────────────┐
                     │ 世界 go/world                 │
                     │ 文件 · 隐藏集 · 对象库 · 链    │
                     └──────────────────────────────┘

   模型路径（独立进程）：
   go/cmd/msg ──▶ go/agent ──▶ go/filesystem ──▶ go/bash ──▶ world.Op
                                  │  直接写链/世界（M1 待迁入 kernel）
                                  ▼
                              会话库 go/store

   服务路径：
   contextserver ──HTTP──▶ modelserver ──HTTPS──▶ 厂商
        │  自己开 world/chain/store；执行走 filesystem（**未过** kernel.Apply）
        └── /v1/context（推导） /v1/exec（推导→问模型→执行→记会话）
```

### 1.1 四份存储，两本账

| 存储 | 在哪 | 谁写 | 记什么 | 能不能重放 |
|---|---|---|---|---|
| 世界 | 工程目录的真实文件 | `kernel` / `filesystem` / 外部程序 | 当前字节 | **不能**，只能靠链撤回 |
| 链 | `<世界根>/.reassay/chain.jsonl` | `kernel` / `filesystem` / `chain.UndoN` | 每条记录的正逆对、分组、调用 id、HLC 戳 | 能：逆元就是重放材料 |
| 会话 | SQLite / PostgreSQL 的 `sessions` + `events` | `store.Session.Append`（唯一写入口） | 模型看见/说出的流水账、读凭据、todo、notice | 能：按 `seq` 读 |
| 组件与认证 | 另一组 SQL 表（🧭 M6+） | 未实现 | 组件版本、组合、认证、部署、回测 | 设计上能 |

**链和会话只通过 `call`（模型那次工具调用的 id）连接。** 两者不是同一本账：
链是内核证据（谁在什么时候把哪个字节改成了什么），会话是用户态流水（模型当时
看见了什么、说了什么）。不要拿会话去推断世界，也不要拿链去重建 prompt。

### 1.2 一次工具调用经过什么

1. `agent` 从厂商回应里拿到 `tool_call{id, name, args}`；
2. `filesystem.Run(ctx, script, call)`：`bash` 把脚本解析成原子，写原子抢票号；
3. 每个写原子：算逆元 → 应用 → 追加一条带 `call`/`group`/`stage` 的链记录；
4. 结果回给模型；会话里落一条 `tool` 事件（带 `fs_seq` / `fs_group` / `fs_atoms`）；
5. 读原子只落会话的读凭据（路径、摘要、行数），**链一条不加**。

### 1.3 当前的写入口（诚实版）

设计目标是「只有一个门」。现在实际存在三条独立写入口；另有一个只由门调用的
转换器（`world.MergeExternal`）：

| 路径 | 谁在用 | 有没有过 `kernel` 的锁 | 状态 |
|---|---|---|---|
| `kernel.Apply` / `WriteFile` / `Reconcile` | `host`（保存、补账） | 有（进程内 + `.reassay/lock`） | ✅ |
| `filesystem.Run` → `world.Op.Apply` + `chain.AppendAtom` | `cmd/msg`、`agent`、`contextserver` 的 bash 工具 | **没有**（只有自己的票号 + 读写锁） | 🚧 M1 待迁入 |
| `chain.UndoN` | `cmd/undo` | 没有文件锁 | 🚧 M1 待收进端点 |
| `world.MergeExternal` | 仅由 `kernel.Reconcile` 调用 | 有 | ✅ |

这是当前**最大的架构缺口**，不是措辞问题：两个进程同时写同一棵树时，票号只在
各自进程内有效。第 5.4 节把它列成 C1。

### 1.4 三条关键路径

**受控保存**（界面的「保存」）：

```
GET  /api/file?path=p        → 正文 + digest（base）
POST /api/file {path,text,base}
  → kernel 文件锁
  → checkBase：base 空 = 文件必须不存在；不匹配 → 409（世界不动、链不增）
  → 已存在则 world.SpliceOp(prior, text) 算最小窗口；否则 fs.redirect
  → applyLocked：Begin → 算逆元 → Apply → AppendAtomMeta → clock.Save → End
  → 回 {seq, hash, stamp, changed}
```

**补账**（人工/IDE 改完，点「补账」）：

```
POST /api/sync
  → kernel 文件锁
  → 读 baseline.json（没有就只建基准，created:true）
  → Capture 当前世界 → Compare(before, after)
  → MergeExternal：删除的先写回前像，再生成正逆对（不重放）
  → Begin → AppendAtomMeta（一条记录、一个 group）→ SaveBaseline → End
```

**撤销**（`cmd/undo`；M1 要收进 `POST /api/undo`）：

```
chain.UndoN(world, n)
  → Records + verifyRecords（坏链一条都不撤）
  → 取尾部 n 条，按「记录逆序 × pairs 逆序」摊平成逆元序列
  → Begin("undo n") → 逐条 Apply；任一条失败 → 用已应用逆元的正元回滚
  → AppendAtomMeta(kind:"undo", 自己的 group) → End
```

撤销撞上 `ext.effect` 时会在那一步拒绝：补偿命令打印出来，但不自动执行。

---

## 2 微服务

### 2.1 切分判据

不是「代码放在哪个目录」，而是三问：

1. **它拥有什么状态？**（密钥 / 世界 / 会话 / 界面）
2. **绕过它，这件事还能不能完成？** 不能 → 内核；能 → 用户态。
3. **它出错时，代价落在谁头上？** 重复计费、假上下文、错执行，是三笔不同的账。

按这条，`modelserver` 与 `contextserver` 必须是两个进程：前者全局一份（密钥、
座位、用量），后者每个工程一份（世界、链、会话）。混在一起，「最近读过哪些
文件」会跨工程串味，座位与用量又会被每个工程各算一份。见
[`SERVICES.md`](SERVICES.md) §0。

### 2.2 服务清单

| 服务 | 拥有 | 命令面 | 绝不做什么 | 现状 |
|---|---|---|---|---|
| `modelserver` | 密钥、座位、用量账本、请求回执 | `POST /v1/chat`（SSE 可选）、`GET /v1/usage`、`GET /v1/health` | 不碰文件、不执行命令、不认识世界 | ✅ 独立二进制 |
| `contextserver` | 这个工程的上下文推导、读记录；为了执行在进程内打开世界/链/会话（🧭 这些应由 `filesystemserver` 拥有） | `GET /v1/context`、`POST /v1/exec`、`POST /v1/read`、`GET /v1/reads`、`GET /v1/health` | 不持厂商密钥、不直接调厂商（经 modelserver）、不自己解析 bash | ✅ 独立二进制；执行走 `filesystem`，**不过** `kernel.Apply` |
| `hostserver` / `reassay` | 无状态；界面静态资源 | `GET /api/*`、`POST /api/sync`、`POST /api/file`、SSE | 不做决策、不认识模型密钥 | ✅；但**还没接**上面两个服务 |
| `filesystemserver` 🧭 | 世界、对象库、链、指令注册表、外部程序 spawn | `apply` `run` `spawn` `capture` `undo` | 不认识会话、模型、key | ⛔ 目标进程；当前由 `go/kernel` + `go/filesystem` 承担 |
| 壳 `reassay` | 只起 host、用系统浏览器开应用窗口 | `-root` `-addr` `-db` `-static` `-no-browser` | 不含 GUI 代码 | ✅ `cmd/reassay` + `go/shell` |

### 2.3 进程边界的三件套

| 项 | modelserver | contextserver | host |
|---|---|---|---|
| 鉴权 | `Authorization: Bearer <root>/token`（0600，首次生成）；只监听回环 | 同样 token 文件 | 只监听回环；写端点要求 `X-Reassay: 1` 且同源 |
| 超时 | 调用方 `context`；座位等待受 context 约束 | 单步执行受 context；`max_steps` 夹到 32 | HTTP `ReadHeaderTimeout`；SSE 长连接由 `Server.Close` 收尾 |
| 幂等 | **`id` 必填**：同 id 同内容回放回执，不再计费；同 id 不同内容 409 | 没有请求 id：`/v1/exec` 重放会再跑一轮 | 保存用 `base` digest 做 CAS；补账本身可能重复记一次（大声拒绝，不静默） |

### 2.4 命令面（现状全表）

```
modelserver
  GET  /v1/health                 {ok, seats, in_use, running, requests, root}
  POST /v1/chat                   {id, provider, model, messages, tools?, stream?}
  GET  /v1/usage                  {requests, recent[]}

contextserver
  GET  /v1/health                 {ok, root, chain, sessions}
  GET  /v1/context?session=&budget=   四段：目标 / 世界 / 改过什么 / 读过什么
  POST /v1/exec                   {session, prompt?, provider?, model?, max_steps?}
  POST /v1/read                   {session, path, via, call, lines, bytes}
  GET  /v1/reads?session=

host / hostserver
  GET  /api/workspace             root, chain:{head,hash,pending}, running, time
  GET  /api/sessions              [{id,title,time,events}]
  GET  /api/sessions/{id}         事件全量；不存在 404
  GET  /api/chain?before=&limit=  seq 降序，默认 100 / 上限 500
  GET  /api/chain/{seq}           单条；不存在 404
  GET  /api/files?path=           直接子项
  GET  /api/file?path=            正文 + digest；>512 KiB 截断
  POST /api/file                  {path,text(base64),base} → 受控保存
  GET  /api/sync                  {baseline,time}
  POST /api/sync                  人工/IDE 改动补账
  GET  /api/events?after=         SSE

setup（本地注册 + BYOK；见 core/SETUP-API.md）
  GET  /api/setup                  状态；不含密钥，只给 key_set / key_hint
  GET  /api/setup/providers        厂商目录
  POST /api/setup/profile          {name,owner,project,workspace}
  POST /api/setup/provider         {vendor,model,api_key}
  POST /api/setup/check            格式检查，不出网
```

### 2.5 当前拓扑与差距

- ✅ `modelserver`、`contextserver` 已经进程外，各有真世界 / 真 SQLite / 假厂商测试。
- 🚧 `contextserver` 已经能驱动执行：`/v1/exec` 推导上下文 → 问 modelserver →
  用 `agent.Execute` 走 `filesystem` 执行 → 记回会话。它虽然 `kernel.Open` 了，
  但工具执行**不经过** `kernel.Apply`，所以「只有一条写路径」在这里还不成立。
- ⛔ `hostserver` **不 import** 这两个服务：界面还看不到 `/v1/context`，也没有按钮
  调 `/v1/exec`。`cmd/msg` 也仍自己 `new llm.Client`，不走 modelserver。
- ⛔ 没有 `filesystemserver` 进程：`go/kernel` 是进程内的门，`go/filesystem` 是另一条写路径。

### 2.6 失败模式（应该成立，且部分有测试）

| 杀谁 | 应该发生什么 | 现状 |
|---|---|---|
| `modelserver` | 文件读写不受影响；`/v1/exec` 502；重试同 `id` 不重复计费 | ✅ 设计如此；modelserver 测试覆盖回放/409 |
| `contextserver` | 世界与链不被它改坏；重启后从会话/链恢复 | 🚧 重启恢复靠 `store`/`chain`，未做专门集成测试 |
| `hostserver` | 链已 `fsync`，重启 `Verify` 后继续；中断记号会报出来 | ✅ `host.Open` 先验链 |
| 两个 host | 理论上文件锁保证写互斥；读可能看到组中间态 | 🚧 锁只在 `kernel` 内；直接读不取锁；跨进程测试未做 |

---

## 3 指令注册

### 3.1 为什么要注册表

同一个词表现在至少有三份副本：`core/SEMANTICS.md` 的 Op 表、`world/instruction.go`
的 `switch`、前端 `shortKind` 的映射。三份各自维护，改一处就漂。注册表把它们
收成一个**唯一来源**：名字、版本、参数形状、前置条件、逆元、证明义务、兜底测试
都在一处，其余从它派生。

设计目标见 [`DESIGN.md`](DESIGN.md) K2；当前落地的是「封闭词表 + 登记卡口」，
不是完整的带版本注册表。

### 3.2 三层结构

```
① Kind（封闭词表）        world.Kinds()：17 个常量，新增必须同时改这里与 SEMANTICS
        │
② 逆元 / 前置（执行语义）  world.Op.Inverse / Op.Apply：不认识的名字在这里被拒
        │
③ 注册表（证据与元数据）    🧭 kernel.OpSpec；当前形态：cases.opLaws（测试卡口）
```

目标注册项（[`DESIGN.md`](DESIGN.md) K2）：

```go
type OpSpec struct {
    Name    string   // "fs.splice"
    Version int      // 改逆元含义必须 +1
    Args    Schema   // 参数形状，用于校验，不用于执行
    Check   func(op Op, w World) error   // 前置条件
    Inverse func(op Op, prior Snapshot) (Op, error)
    Proof   []string // spec/*.dfy 里的引理 id
    Test    string   // 兜底测试
}
```

### 3.3 注册规则（R1–R7）

| # | 规则 | 现状 |
|---|---|---|
| R1 | 未注册的指令名 → 拒绝执行，且不入链 | ✅ 结构上成立：`Op.Inverse` 的 `default` 在任何写之前报 `unregistered command kind` |
| R2 | 注册表属于内核；模型与视图不能注册 | 🚧 现在只有测试包里的变量，生产代码没有「注册」动作，因此也没有「模型注册」的入口；但也没有内核强制 |
| R3 | 链记录带 `op` 名与 `version`；撤销校验版本 | ⛔ 记录里有 `pairs[].forward.kind`，没有 `version` |
| R4 | 每种指令的逆元定律是一条证明义务，证据在 `spec/*.dfy` | 🚧 15 种世界指令有证明（其中 mkdir/rmdir 在 S 上恒等）；2 种效果显式未证 |
| R5 | 注册项必须写清 `Law / Granularity / Anchor / Residual / Why` | ✅ `cases.checkOpLaws` 逐条查，空着就红 |
| R6 | 已证的必须能在 spec 里找到真实 lemma；有测试的必须能找到真实函数 | ✅ `checkSpecReferences` / `checkTestReferences` |
| R7 | 词表与注册表双向一致（死条目、漏登记都红） | ✅ `checkOpRegistry` |

### 3.4 现在的 17 种指令

| Kind | 定律 | 粒度 | 证明 | 兜底测试 |
|---|---|---|---|---|
| `fs.redirect` | exact | bytes | `T2_Redirect` | `TestRedirectRoundTripExistingFile` |
| `fs.redirect_append` | exact | bytes | `T2_RedirectAppend` | `TestRedirectAppendRoundTrip` |
| `fs.sed_subst` | compensate | lines | `T2_SedSubst` | `TestSedSubstRoundTrip` |
| `fs.sed_insert` | compensate | lines | `T2_SedInsert` | `TestSedInsertRoundTrip` |
| `fs.sed_delete` | compensate | lines | `T2_SedDelete` | `TestSedDeleteRoundTrip` |
| `fs.sed_restore` | compensate | lines | `T2_SedRestore` | `TestSedRestoreIsContentAnchored` |
| `fs.splice` | exact | bytes | `T2_Splice` | `TestSpliceRejectsOutOfBounds` |
| `fs.splice_restore` | exact | bytes | `T2_SpliceRestore` | `TestSpliceRestoreIsContentAnchored` |
| `fs.rm` | exact | paths | `T2_Rm`（前提：H 完整） | `TestRmUndoRejectsTamperedHiddenPreImage` |
| `fs.rm_undo` | exact | paths | `T2_RmUndo` | `TestRmUndoAfterPathRecreated` |
| `fs.unlink` | exact | paths | `T2_Unlink` | `TestUnlinkLeavesNoHiddenCopy` |
| `fs.cp` | exact | bytes | `T2_Cp` | `TestCpRoundTripExistingTarget` |
| `fs.mv` | exact | paths | `T2_Mv`（前提：`d ∉ S`） | `TestMvRoundTrip` |
| `fs.mkdir` | exact | tree | `T2_Mkdir`（在 S 上恒等） | `TestMkdirRoundTrip` |
| `fs.rmdir` | exact | tree | `T2_Rmdir`（在 S 上恒等） | `TestRmdirRoundTrip` |
| `ext.effect` | compensate | paths | ⛔ 世界外，不进字节模型 | `TestEffectIsRecorded` |
| `ext.effect_undo` | compensate | paths | ⛔ 只拒绝并打印补偿命令 | `TestUndoRefusesAtEffect` |

**「exact / compensate」不是形容词，是义务**：`exact` 要求在 `≈` 下回到原状态；
`compensate` 只要求在声明的粒度 `g` 上成立，`g` 之外必须在 `Residual` 里点名。
字节粒度 + 无残留的 `compensate` 会被 `checkOpLaws` 判成自相矛盾。

### 3.5 新增一种指令的清单

1. `world.Kind` 加常量，加进 `Kinds()`；
2. `Op.Apply` 与 `Op.Inverse` 都实现；未知名字要落到 `default` 拒绝；
3. `cases.opLaws` 加一行：`Law / Granularity / Anchor / Residual / Why`；
4. 能证的：在 `spec/` 加 lemma，把 `Spec` 指过去，`Proven: true`；
   不能证的：`Proven: false`，`Why` 写清靠什么兜底；
5. 加一条真实存在的测试，把 `Test` 指过去；
6. `core/SEMANTICS.md` 的词表与 `world.Kinds()` 同步（`TestVocabularyIsDocumented` 会红）；
7. 跑 `go test ./cases -run TestOpRegistry` 与 `pwsh -File spec/verify.ps1`。

### 3.6 细节

- 语义与义务：[`SEMANTICS.md`](SEMANTICS.md) §3–§4
- 注册表设计：[`DESIGN.md`](DESIGN.md) K2
- 当前卡口：`go/cases/ops.go`
- 形式化：[`../spec/README.md`](../spec/README.md)

---

## 4 可逆性

### 4.1 状态模型

| 符号 | 是什么 | 代码 |
|---|---|---|
| `S` | 世界里的文件字节：`Path ⇀ Bytes` | 工程目录（点开头路径不在世界内） |
| `H` | 隐藏集：被 `rm` 搬走的旧字节 | `.reassay/hidden/` |
| `O` | 对象库：快照与外部程序的前像 | `.reassay/objects/` |
| `E` | 世界外效果：git / docker / 远端 | 只记 `ext.effect` 欠条 |
| `P` | 崩溃记号：`pending.json` | `.reassay/pending.json` |

可观察等价 `≈` 只比 `S`；`H` 的完整性与 `E` 的不可见性都必须单独声明。这也是
为什么 `rm` 的证明要带前提「H 完整」，而 `ext.effect` 根本不进字节模型。

### 4.2 正逆对

一条链记录是 `Pair{Forward, Inverse}` 的列表。逆元在**应用之前**算出来：

```
Inverse(w) 读的是 old bytes → 算不出逆元就不 Apply → 应用成功后整组 Append
```

因此「没有逆元的指令构造不出来」是执行顺序保证的，不是约定。逆元按**内容锚定**
（旧字节、行内容、路径 + 摘要），不绑行号——别人插过行之后行号会指错。

### 4.3 补偿定律

```
pre(s, op)  ⟹  apply(apply(s, op), comp)  ≈_g  s
```

- `g ∈ {bytes, lines, paths, tree}`；
- `g` 上必须是**等式**，不是「差不多」；
- `g` 之外没恢复的东西写成 `Residual`（mode/mtime、父目录、隐藏标记、目录树）；
- 残留空着写「compensate」会被 `checkOpLaws` 拒绝。

这条定律是 2026-11-22 的 E2 决议（[`DECISIONS.md`](DECISIONS.md)）：以前暗含
「逆元必须与正向同构」，现在允许补偿，但不许把补偿当近似用。

### 4.4 撤销语义

- `undo` 是一条**新记录**（`kind:"undo"`），内容是这次应用的逆元；所以再撤一次
  就是重做；
- 只撤链尾：`undo -n` 撤最后 n 条；`undo -last` 撤链尾同一 `group` 的连续段；
  `undo -g <group>` 只认链尾那一组，别的位置拒绝；
- 撤销记录落在自己的组里（`undo@<seq>`），避免连续两次 undo 被当成一组；
- 撤销前先 `Verify()` 整条链，失败就一条都不撤；
- 撞上 `ext.effect` 时**拒绝**并打印补偿命令，不自动执行（`reset --hard` 会吃掉
  未提交改动，不能由撤销偷偷跑）。

### 4.5 崩溃窗口

改文件和入链是两步，中间没有事务。当前的处理是「承认 + 标记」，不是「修复」：

1. 动世界之前 `chain.Begin(cmd)` 写 `pending.json`（命令 + 时刻，落盘）；
2. 改完并入链之后 `chain.End()` 删掉；
3. 下次 `Open` 发现记号还在 → 报「上一次执行没走完」，拼进下一轮 system，并往
   会话写一条 `notice`；
4. 留不下记号就**不许动世界**；确认一个字节都没动的失败会撤掉记号。

真正的修复需要 intent 表 + 启动对账（见 [`DESIGN.md`](DESIGN.md) 待裁决），
现在不做，也不假装。

### 4.6 世界之外的效果

| 档 | 例子 | 记什么 | 撤销 |
|---|---|---|---|
| 0 | `echo > f`、编译器产物 | 世界字节的正逆对 | 按字节还原 |
| 1 | `git commit`、`docker run` | `ext.effect{tier:1}` + 补偿命令 | 拒绝执行，打印命令 |
| 2 | `curl`、`push` | `ext.effect{tier:2}` + 原因 | 拒绝执行，说明补不了 |

细节：[`EFFECTS.md`](EFFECTS.md)。要点是：效果记录排在 diff 之后、同一次原子、
同一个 group；观察失败绝不让用户命令失败；`ext.effect` 的正元 `Apply` 是空操作，
逆元返回 `ErrIrreversible`。

### 4.7 证据

| 证据 | 覆盖 | 怎么跑 |
|---|---|---|
| Dafny 91 单元 | T1 帧、T2 逆元/补偿、T3 帧条件、L2 δ 有限、T4 两条撤、反例 | `pwsh -File spec/verify.ps1` |
| Go 往返测试 | 17 种 Kind 的 apply → inverse → 字节/行/路径比对 | `go test ./world ./filesystem` |
| 十二格用例 | 六门语言 × 修复/重构，验完项目再撤回种子 | `cd go && go run ./cmd/cases` |
| probe | 规格与实现的五处已知偏差（创建型写的逆元、mv 隐藏标记、父目录…） | `cd spec/probe && go run .` |

**证了什么、没证什么**：见 [`../spec/README.md`](../spec/README.md)「没证什么」。
一句话：字节级 15 种世界指令有模型；sed 是行粒度补偿；目录在 S 上恒等；失败路径
被建模成 no-op，证不了「失败时世界不变」；世界外效果不进模型。

---

## 5 并发正确性

### 5.1 并发模型

理想顺序：命令在触发瞬间生效，延迟为零，顺序 = 提交顺序。实际实现取最常用的
那条并发模型（`go/filesystem/filesystem.go` 包注释）：

| 规则 | 实现 | 现状 |
|---|---|---|
| 写原子抢**票号**，按票号全序落地 | `filesystem.submitWrite` / `waitWrite` | ✅ 进程内 |
| 读原子之间并行 | `filesystem.rw` 读锁 | ✅ 进程内 |
| 读与写不可交换；一次调用先过屏障 | `filesystem.barrier` | ✅ 进程内 |
| `cd` 不占写锁（`δ(cd)=∅`） | 读锁路径 | ✅ |
| 组内原子：一组指令要么全成，要么回滚 | `kernel.applyLocked` + `abort` | ✅ 仅 `kernel` 路径 |
| 跨进程写互斥 | `.reassay/lock`（`LockFileEx` / `Flock`） | 🚧 仅 `kernel` 持锁 |
| 先记账后改世界 | `chain.Begin` 失败就不动世界 | ✅ `kernel`；`filesystem` 也留 pending |
| 提交即持久 | `chain.Append` 写入后 `fsync` | ✅ |
| 每个写事件带 HLC 戳 | `kernel` 每次 `Apply` 推进并持久化 | 🚧 链有；会话没有 |
| 保存的丢失更新防护 | `base` digest 不匹配 → 409、世界不动、链不增 | ✅ `kernel.WriteFile` |

### 5.2 线性化点

| 对象 | 线性化点 | 保护 |
|---|---|---|
| 一组世界改动 | `kernel.applyLocked` 的 `chain.AppendAtomMeta`（锁内、`fsync` 后返回） | 进程互斥 + 文件锁 |
| 一条 `filesystem` 原子 | 票号轮到的 `chain.AppendAtom` | 票号 + 读写锁 |
| 一次保存 | `kernel.WriteFile` 内的 `checkBase` → `applyLocked` | 文件锁 + CAS |
| 一次撤销 | `chain.UndoN` 的 `appendRecord` | **无文件锁**（C1） |
| 会话事件 | `store.Session.Append` 的 SQL 事务（`max(seq)+1` + insert + update） | SQLite WAL / PG 事务 |
| 模型请求 | `modelserver.begin(id,digest)` 的回执 | 进程内 single-flight + 回执文件 |

### 5.3 并发不变量（C1–C10）

| # | 不变量 | 执行点 | 证据 | 状态 |
|---|---|---|---|---|
| C1 | 任一时刻最多一个写者（系统级） | `.reassay/lock` | kernel 测试；跨进程 filesystem 未接 | 🚧 |
| C2 | 组内原子：失败 → 世界回到组前 | `kernel.abort` | `kernel_test` 组内第 2 条失败 | ✅ |
| C3 | 读先过屏障，读得见自己与更早的写 | `filesystem.barrier` | `filesystem` 并发测试 | ✅ 进程内 |
| C4 | 写按票号全序；链顺序 = 提交顺序 | `filesystem` 票号 | `filesystem` 测试 | ✅ 进程内 |
| C5 | 链哈希连续、不可换序/删中间 | `chain.verifyRecords` | `chain_integrity_test` | ✅ |
| C6 | 追加前先验旧链；坏的链不追加 | `chain.appendRecord` | `chain_integrity_test` | ✅ |
| C7 | 保存不覆盖未读过的版本 | `kernel.checkBase` | `host_file_test` 409 | ✅ |
| C8 | 撤销前验链；坏链一条不撤 | `chain.UndoN` | `chain_undo_test` | ✅ |
| C9 | HLC 单调，跨重启不回退 | `hlc.Clock` + `clock.Save` | `hlc_test` / `kernel` stamps | 🚧 会话侧缺 |
| C10 | 同请求 id 不重复计费/不重复入链 | modelserver 回执；`base` CAS | modelserver 测试；exec 无 request id | 🚧 |

### 5.4 已知并发缺口

1. **两个写域**：`kernel` 与 `filesystem` 各自加锁、各自开链。两个进程同时写同一棵
   树时，票号无效；链可能交错。修法：`filesystem` 全部改走 `kernel.Apply`（M1）。
2. **读不取锁**：`host` 的 `/api/file` 直接读世界，可能看到 `kernel` 组内改到
   一半的状态（组内多条指令时）。修法：读也过门，或改用快照 + 版本校验。
3. **组可能不连续**：票号是**每原子**的，两次并发 `Run` 会交错入链；`undo -last`
   按「尾部连续同组」计数，只能撤到其中一段。修法：票号升到整次调用，或撤销按
   组集合。已记录在 README「没做的」。
4. **HLC 只接到链**：会话事件没有戳，I6/I7 只对链成立。
5. **撤销没有文件锁**：`cmd/undo` 是第三个门，M1 要收进 `POST /api/undo`。
6. **`-race` 没跑成**：本机没 cgo；并发测试是逻辑覆盖，不是数据竞争检测。

---

## 5.5 分层与并行

「要不要分内核态/用户态、哪些能并行」的完整判据与三张矩阵在
[`LAYERS.md`](LAYERS.md)。一句话：**按权限与状态主人分层，不按进程数量分层；
按不相交的 `δ` 并行，按共享的线性化点串行。**

内核态不是「更快的态」，是「绕不过去的态」；拆进程不改变语义，只改变部署与
失败模式。当前真正只有内核能做的只有会话与座位/回执，世界与链都还有第二条
写路径——这正好对应 §1.3 与 §5.4 的缺口。

## 6 不变量总表

SEMANTICS 的 I1–I8 是「世界/链/会话」层的不变量；本节把注册与并发两条线并进来。
编号保持与 [`SEMANTICS.md`](SEMANTICS.md) §10 一致，新增的用 C/R 前缀。

| # | 陈述 | 归属 | 现状 |
|---|---|---|---|
| I1 | 链哈希连续 | `Chain.Verify` | ✅ |
| I2 | 世界摘要与链头一致（或 `P≠⊥`） | 启动检查 | ⛔ |
| I3 | `Path` 单射（不同 key ⇒ 不同文件） | 路径禁令 | ✅ |
| I4 | `H` 完整：`hash(H(p))` 与链里记的一致 | `rm_undo` 前验 | ✅ |
| I5 | 单写者 | 文件锁 | 🚧 见 C1 |
| I6 | 每个事件带 HLC 戳 | 链 + 会话 | 🚧 链 ✅ / 会话 ⛔ |
| I7 | HLC 单调、跨重启不回退 | 打开时取 max | 🚧 |
| I8 | 原子在 session 权限内；权限单调不增 | `auth` + 落地判定 | 🚧 包有，未接线 |
| R1 | 未注册指令名不能执行、不能入链 | `Op.Inverse` default | ✅ |
| R2 | 模型/视图不能注册 | 内核构建期 | 🚧 无注册入口，也无可注册入口 |
| R3 | 链记录带指令版本，撤销校验版本 | 记录 schema | ⛔ |
| C1 | 系统级单写者 | `.reassay/lock` | 🚧 |
| C2 | 组内原子 | `kernel.abort` | ✅ |
| C3 | 读屏障 | `filesystem.barrier` | ✅ 进程内 |
| C4 | 票号全序 | `filesystem` | ✅ 进程内 |
| C5 | 链追加前验证 | `appendRecord` | ✅ |
| C6 | 保存 CAS | `kernel.checkBase` | ✅ |
| C7 | 撤销前验证 | `chain.UndoN` | ✅ |
| C8 | 请求幂等 | modelserver `id` / 保存 `base` | 🚧 exec 无 request id |

**怎么读这张表**：✅ 只说明「代码里有这条检查且有会红的 gate」，不说明做过形式
证明。形式证明覆盖的是 T1–T4 与补偿定律（第 4.7 节），并发（C 系列）**没有**
形式化模型；SEMANTICS §7 里列的 TLA+ / Porcupine 仍是待建。

---

## 7 演进路线

| 里程碑 | 内容 | 验收 | 现状 |
|---|---|---|---|
| M0 | `hlc` 接线：每次写入推进时钟并落戳 | 两次写入戳严格递增；重启不倒退 | ✅ |
| M1 | 一个门：跨进程锁 + 组原子 + `POST /api/file` + `POST /api/undo`，删 `cmd/undo` | K1 四条验收 | 🚧 门/锁/保存已做；undo 端点与 `filesystem` 迁入待做 |
| M2 | 指令注册表：17 种注册进去，链带版本，词表从注册表派生 | 未注册名被拒、缺测试就 fail | 🚧 词表 + 卡口有；版本/schema/内核强制没有 |
| M3 | `Diff` 纯化；bash 只产 Op；补账走同一个函数 | 往返测试 + 不重复记账 | 🚧 部分 |
| M4 | 会话四命令（进程内）；`run` 记 `artifact_hash`；运行态由事件推导 | 只读 `query`、kill 后仍可回看 | ⛔ |
| M5 | 拆进程：`filesystemserver` / `modelserver` + token + request id；host 变纯网关 | 杀 modelserver 不影响文件读写；同 id 不重复入链 | 🚧 modelserver/contextserver 已在进程外；filesystemserver 与接线缺 |
| M6 | 组件/版本/Release + 只读 Assay 数据面 | 组件库显示真实版本与状态 | ⛔ |
| M7 | 认证与回测（证明跑 `spec/`，回测跑历史会话） | 一次认证产出可审阅的 attestation | ⛔ |
| M8 | 权限接线：Op 关 + Spawn 关 | A1–A6 + 五条集成测试 | ⛔ |
| M9 | 子代理 | 未设计（D3/D7 定形状后） | ⛔ |

顺序理由：M1 修「三个写者」，M2 把词表收成一处，M3 分开转换与执行，M4 才有真
数据。拆进程排 M5：命令面先在单进程里做对，拆进程不改变语义，只改变部署与失败
模式。

---

## 8 设计 vs 实现（逐条对开）

| 设计承诺 | 代码里有什么 | 缺口 |
|---|---|---|
| 只有 `filesystemserver` 碰世界 | `kernel` 是门；`host` 写走它 | `filesystem`（含 contextserver 的工具执行）仍直接写；没有独立进程 |
| 只有 `modelserver` 出网、持 key | 独立二进制、token、座位、幂等、用量 | `cmd/msg` 仍自己出网；`contextserver` 走 HTTP 但仍需配置 |
| 未注册指令不能执行 | `Op.Inverse` default 拒绝 | 没有内核查注册表；没有版本；没有 `Check` 字段 |
| 逆元执行前算、按内容锚定 | `kernel.applyLocked` 先 `Inverse` 再 `Apply`；各 op 锚点 | 失败路径未形式化；目录/模式/时间戳残留 |
| 撤销只撤链尾、整组 | `chain.UndoN` / `UndoGroup`；undo 有自己的组 | 组可能不连续；无端点；无文件锁 |
| 崩溃窗口明说 | `pending.json` + 启动提醒 | 不修复；无启动对账 |
| 世界外效果不假装可逆 | `ext.effect` 三档 + 拒绝撤销 | 观察是采样的；集群/远端看不见 |
| 读只在读取方记录 | `filesystem.Reads` + `store` 读事件 | 外部程序读看不见；失败原子不记 |
| 界面所有写都过门 | 保存/补账过 `kernel` | 界面仍无 undo/ask/approve；`running:false` |
| 单写者 | `kernel` 文件锁 | `filesystem` / `cmd/undo` 未接入 |
| 上下文可推导 | `contextserver.Derive` 四段 + 裁剪 | host 未接；工具轮次跨请求不回放 |

---

## 9 术语表（全仓统一）

改术语先改这里，再改文档和代码；不要造同义词。

| 术语 | 英文 / 代码名 | 定义 | 不要写成 |
|---|---|---|---|
| 世界 | world | 世界根下的普通文件；点开头路径不在世界内 | 工作区（仅指界面语境） |
| 世界根 | world root / `-root` | 挂载到虚拟根的真实工程目录 | 项目根（歧义） |
| 指令 | instruction / `world.Op` | 一次可逆的世界改动，正逆对入链 | 操作（operations 泛指时可用） |
| 指令种类 | kind / `world.Kind` | `fs.*` / `ext.*` 的封闭词表 | op 类型 |
| 逆元 | inverse / compensation / `comp` | 执行前算出的补偿指令；在粒度 `g` 上恢复 | 反操作（口语可用） |
| 补偿定律 | compensation law | `pre ⇒ apply(apply(s,op),comp) ≈_g s` | 近似、尽量还原 |
| 粒度 | granularity | `bytes` / `lines` / `paths` / `tree` | 精度 |
| 残留 | residual | 粒度外显式声明不恢复的东西 | 误差（不是误差） |
| 注册表 | registry / `OpSpec` | 指令的元数据与证据的唯一来源；🧭 M2 | 登记表（旧称，统一改掉） |
| 卡口 | gate | 当前 `go/cases/ops.go` 的测试期检查 | 注册表（它不是内核注册表） |
| 门 | kernel / write gate | 唯一写入口；锁、组原子、先记账后改世界 | 网关（那是 host） |
| 链 | chain / `chain.jsonl` | 只追加的哈希链，记录正逆对 | 日志（会话才是日志） |
| 记录 | record | 链上的一行；含 `seq`/`pairs`/`group`/`call`/`stamp` | 事件（事件属于会话） |
| 组 | group | 一次复合执行的分组号，撤销单位 | 批次（batch 不用） |
| 票号 | ticket | `filesystem` 内写原子的全序编号 | 序号（seq 是链的） |
| 屏障 | barrier | 一次调用开始前等更早的写落地 | 同步点 |
| 会话 | session | append-only 的事件日志；唯一写入口 `Append` | 对话、聊天记录 |
| 事件 | event | 会话里的一行：`message`/`todo`/`notice`/读凭据 | 记录（链的才叫记录） |
| 读凭据 | read receipt | 会话里记的 `{path,digest,via,call,lines,bytes}` | 读日志 |
| 上下文 | context | 每轮由会话、链、世界**推导**出来的 system 文本 | 提示词（prompt 是一轮消息） |
| 座位 | seat | modelserver 内部的并发位置；不出现在接口/链/会话 | 槽位、并发数 |
| 效果 | effect / `ext.effect` | 世界之外发生的状态变化，只记欠条 | 副作用（口语可用） |
| 欠条 | IOU | 效果记录里「能补到什么程度」的说明 | 补偿（补偿是动作） |
| 微服务 | microservice | 按状态主人切的独立进程 | micro server（统一为 microservice） |
| 中断记号 | pending marker | `.reassay/pending.json`，表示上次停在两步之间 | 事务日志 |

---

## 10 文档地图

**权威层级**：规约 > 总览 > 快照/提案。冲突时以规约为准，并把总览/快照改过来；
规约本身要改，先记进 [`DECISIONS.md`](DECISIONS.md)。

| 文档 | 是什么 | 权威性 |
|---|---|---|
| [`../README.md`](../README.md) | 入口：怎么跑、目录、已知偏差 | 导航 + 使用说明 |
| **本文件** | 整体设计总览：边界、注册、可逆、并发、现状 | 总览（派生） |
| [`DESIGN.md`](DESIGN.md) | 内核/用户态分层、K1–K6、里程碑、待裁决 | 规约（目标态） |
| [`SEMANTICS.md`](SEMANTICS.md) | 状态、指令语义、定理、攻击模型、不变量 I1–I8 | 规约（语义） |
| [`DECISIONS.md`](DECISIONS.md) | 已定的决议（D/A/E 系列）与理由 | 规约（决议） |
| [`SERVICES.md`](SERVICES.md) | modelserver / contextserver 的端点、幂等、座位、边界 | 规约（服务） |
| [`HOST-API.md`](HOST-API.md) | 界面与运行时的唯一一层：封套、对账、接口 | 规约（API） |
| [`SETUP-API.md`](SETUP-API.md) | 本地注册、BYOK、密钥存储与 stub 边界 | 规约（API） |
| [`LAYERS.md`](LAYERS.md) | 内核态/用户态的权限矩阵、并行度矩阵、线性化点 | 补充（派生） |
| [`COUPLING.md`](COUPLING.md) | 内聚/耦合分析：fan-in/out、不稳定度、改动半径、拆分建议 | 分析（可复跑） |
| [`GUI.md`](GUI.md) | 三模式、原则、V1–V15 | 规约（界面） |
| [`NAMESPACE.md`](NAMESPACE.md) | 伪装根 N0–N5 | 规约（路径） |
| [`EFFECTS.md`](EFFECTS.md) | 世界外效果三档 | 规约（效果） |
| [`IGNORE.md`](IGNORE.md) | `.reassayignore` 提案（D22 未决） | 提案 |
| [`SHELL.md`](SHELL.md) | 分发壳选型与实测 | 提案/记录 |
| [`GAPS.md`](GAPS.md) | 缺口清单、验证成本地图 | 快照 |
| [`ASSESSMENT.md`](ASSESSMENT.md) | 2026-11-22 现状评估、C1–C7 | 快照 |
| [`NEXT.md`](NEXT.md) | 交接：做完的、要裁的、在跑的 | 快照 |
| [`research/README.md`](research/README.md) | 子代理考察（D3） | 考察 |
| [`../spec/README.md`](../spec/README.md) | Dafny 证明清单、模型↔Go 对应、缺口 | 证明索引 |

**读法建议**：先读本文件第 0–2 节建立边界感，再按你要核对的问题跳：
微服务 → §2 + `SERVICES.md`；注册 → §3 + `DESIGN.md` K2；可逆 → §4 +
`SEMANTICS.md`；并发 → §5 + `kernel/`；界面 → `HOST-API.md` + `GUI.md`。

---

## 11 给你核对的十个问题

下面每一条都能用一句话回答「是/不是/现在不是但目标是」。如果你想象的设计与
这里不一致，先改本文件，再改代码——不要反过来让代码迁就一份没对齐的地图。

1. **世界是不是一个进程独占？** 目标是；现在是两个写域（`kernel`、`filesystem`），
   文件锁只保护前者。
2. **模型能不能绕过工具直接写文件？** 不能：它没有 shell，只能发 `bash`/
   `write`/`edit`；但外部程序仍能用环境权限写世界外，这部分只记账不阻止。
3. **没注册的指令能不能执行？** 不能：`world.Op.Inverse` 的 `default` 在写之前
   拒绝；但「注册表」目前只是测试卡口，不是内核数据。
4. **逆元是不是一定存在？** 世界内、词表内的指令是；`ext.effect` 没有可执行逆元，
   撤销会拒绝并打印补偿命令。
5. **撤销是不是只撤链尾？** 是；`-g` 也只认链尾那一组。中间记录不能单独撤。
6. **并发写是不是全序？** 单个 `filesystem` 进程内是（票号）；跨进程不是（缺口 C1）。
7. **读会不会被写挡住？** 会过屏障；但直接 `GET /api/file` 不取写锁，可能看到
   组中间态。
8. **崩在「改完、没入链」之间会怎样？** 下次开机报中断记号，提醒先核对；那种
   改动撤不回来，系统不假装能撤。
9. **世界外的 git/docker/curl 记不记？** 记欠条（`ext.effect`），不假装字节可逆。
10. **两个微服务现在能用了吗？** 各自能跑、有测试；`hostserver` 还没接线，
    界面还看不到它们。

---

## 12 这份总览的边界

- 这份总览本身只写地图与导航；同轮改了生产代码：`fsman` → `filesystem`、`fsd` →
  `filesystemserver`（文档名）、新增 `go/setup` 与 setup API（注册/BYOK，stub）。
  代码结构见 [`../go/README.md`](../go/README.md)。
- 它引用的 99 个验证单元、489 个测试、fuzz/mutation 结果来自同轮的子任务，
  见 [`../tools/README.md`](../tools/README.md)。
- 界面 V1–V15 已用 `tools/ui-check.ps1` 跑过（PASS）；新加的 setup 面板默认隐藏，
  **没有**纳入 V1–V15 的断言范围——它是 stub，不是产品界面。
- 没有把「设计 vs 实现」的缺口修掉；第 8 节是清单，不是承诺。
