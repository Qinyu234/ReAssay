# 缺口清单：必须但没做、做了但耦合、以及验证成本

> 快照，现状以 [`OVERVIEW.md`](OVERVIEW.md) 为准（2026-11-22）。

这份文件回答四个问题，答案都对着代码，不写愿景：

1. 哪些功能是**必须但没有实现**；
2. 哪些**实现了但很差**（耦合 / 内聚 / 重复）；
3. 哪些需求**容易行为测试**（要跑）；
4. 哪些需求**容易静态验证**（不跑也能证明）。

口径：`必须` = 三个视角各自的定义要求的动作，缺了那个视角就不成立（见 §4）。

---

## 0 三个视角的定义（这一版重写了 §1）

| 视角 | 一句话 | 人在这里做什么 | 缺了这个视角就不成立的动作 |
|---|---|---|---|
| **Edit** | Direct manipulation | 直接操作资源、理解代码与结构，保留古典 IDE 的阅读与编辑习惯 | 写回、撤销、定位（引用/被引用） |
| **Brief** | Delegation & supervision | 管理执行主体、任务、权限、运行状态、结果接收 | 发起、审批、看见谁在跑、接收结果 |
| **Assay** | System inspection | 审查规则、架构、历史实验、回放、系统级回归 | 历史可查、影响可追（规则 / 回放 / fork 这一版不做，见 §4） |

按这个定义，**edit 现在是只读浏览器，brief 是聊天记录查看器，assay 是只读的历史与影响视图**。下面逐条说差在哪。

---

## 1 必须但没有实现（按「缺了它哪个视角不成立」排）

| # | 缺什么 | 哪个视角因此不成立 | 现状证据 | 需要什么 | 验证方式 |
|---|---|---|---|---|---|
| P0-1 | **受控保存**：编辑器写回世界 | Edit | `views/edit.js` 的保存按钮仍是 `cursor:not-allowed` + `未接线`；`POST /api/file` 已接（`host` 走 `go/kernel.WriteFile`）；写门 `go/kernel.WriteFile` 已就绪（DESIGN K1/M1） | 前端把保存按钮接到 `POST /api/file`（端点已接，走 `go/kernel.WriteFile`，入链） | 行为：写后可读、链上有记录、undo 还原；静态：路由表里有它 |
| P0-2 | **撤销入口** | Edit / Assay | 只有 `cmd/undo` 这个进程；界面上没有任何按钮；`go/kernel` 门已落地，但 `Undo` 与端点均未接（DESIGN K1/M1） | `POST /api/undo`（按 seq 或 group），UI 给「撤销这一组」并显示 preflight（影响哪几个路径） | 行为：撤一组 → 世界回到之前；重复撤 → 重做 |
| P0-3 | **发起**（ask） | Brief | 输入框 `disabled`；`cmd/msg` 是唯一的入口进程，且是人机二分的 CLI | `POST /api/ask`：把一条用户消息变成一次回合，回合的每个 tool call 带 `call_id` 回来 | 行为：问一句 → 会话多两条事件、链上 call 对得上 |
| P0-4 | **审批往返** | Brief | `go/auth` 有 Rights/Grant/Attenuate，**生产代码零 import**（只有 `external_test.go` 引它） | `POST /api/approve` + agent 侧阻塞等待 + `approval` 事件类型；权限实际参与执行判定 | 行为：需确认的写被挡住，直到批准；静态：`auth` 在非测试代码里被 import |
| P0-5 | **运行状态** | Brief / Assay | `host.handleWorkspace` 里 `Running: false` 是硬编码，注释写着「切片 1 没有运行状态可查」 | 运行表（run/turn/tool 三层）+ 心跳；谁的进程、哪一步、卡在哪 | 行为：跑一条长命令，界面能看到它的阶段 |
| P0-6 | **补账与链的重叠** | — | 见 §2-B：会重复记 | 补账只处理「链上没有覆盖的路径」（baseline 记链头，跳过之后记录触及的路径） | 行为：跑外部程序后再补账，pairs 应为 0 |
| P1-7 | 反查（引用/被引用）与评论 | Edit | 左栏底部与右栏各一行 `未接线` | 需要索引：符号/引用抽取，或至少路径级双向引用 | 行为：改一个被引用的文件，另一侧的引用列表出现它 |
| P1-8 | diff 下沉到服务端 | Edit | `views/edit.js` 自己算行级 LCS；世界那边有另一套行模型 | `GET /api/diff?seq=`（HOST-API 切片 5） | 静态：前端不再有 LCS 实现 |
| P1-9 | 链头锚定会话 | — | `HeadHash` 没写进会话，链可以被整条重算 | 每次工具调用把链头写进会话；启动时比对 | 行为：改一行链 → 启动即报 |
| P1-10 | 并发 group 连续 | — | 票号是**每原子**的，两次并发 Run 会交错，`undo -last` 只撤到一段 | 票号升到整次调用，或撤销按 group 集合 | 行为：两个 goroutine 同时写，撤销能整组还原 |
| P1-11 | HLC 接入执行路径（部分完成） | — | 链已完成：`go/kernel.Apply` 推进时钟并写 `record.stamp`（DESIGN M0/D12）；会话事件仍未带戳（SEMANTICS I6） | 链已接；会话事件带戳待做 | 行为：两个进程写，seq 单调且因果一致 |
| P1-12 | Assay 只读版 | Assay | 已做：执行图 + 时间线 + 检查器 | undo / 规则 / fork 明确不做 | 模型层 10 个单测；界面待浏览器验 |

**判据**：P0 里没有一条能靠改前端补上，全是后端/GUI 契约的洞。

---

## 2 实现了但很差：耦合、内聚、重复

### A. 写路径有两个主人，跨进程没有互斥（最严重）

**2026-11-22 更新（部分已修）**：写门 `go/kernel` 已落地——进程内互斥 + 进程间 `.reassay/lock`、组内原子回滚、`actor`/`owner`/`stamp`（见 DESIGN K1/M1、代码 `go/kernel/`）。`host` 的补账与保存已改走门；`filesystem` 尚未迁入，只要旧路径还在，下面记录的窗口就仍在。原文保留。

`filesystem` 是理想中的唯一写者：票号 + 读写锁 + `pending.json` 记号。
但 `POST /api/sync` 在 `host` 里直接 `world.Capture()` / `world.MergeExternal()` / `chain.Begin()`，
用的是它自己的 `syncMu`——**只和它自己互斥**。

后果：agent 正在跑（`cmd/msg` → `filesystem`）时，浏览器点一下补账，
`Capture` 可能读到某个原子写了一半的世界（`filesystem` 的 `rw.Lock` 在另一个进程里，管不到它）。
拿一张半截快照去 diff，会记下一条与真实改动不一致的指令对。

**修法（三选一，成本递增）**
1. 文件锁：`.reassay/lock`，所有写者（filesystem / host / 未来的 undo）先拿它；简单，能验证。
2. 单一写者：hostserver 不经手世界，把补账转发给运行时进程（需要 IPC，成本高）。
3. 承认并标注：像 `pending.json` 那样，把「可能读到并发写」写进已知偏差（不改代码，但这条会一直咬人）。

### B. 两套补账账本互不知情 → 会重复记录

补账的 before 是 `baseline.json`（上次点按钮时）；外部程序补账的 before 是**内存里刚拍的快照**。
两者互不更新。

具体复现（不需要并发）：
1. 点补账，建立 baseline（此时文件 X 是旧内容）；
2. 人改 X；
3. agent 跑 `gofmt`（外部程序），`MergeExternal` 把 X 的改动**记进链**了；
4. 人再点补账 → 与旧 baseline 比 → X 仍然不同 → **又记一遍**。

链上于是有两条描述同一改动的记录；撤销第一条能回去，撤销第二条会大声拒绝（找不到那段字节）。
不丢数据，但审计语义错。

**修法**：`baseline.json` 里记下当时的链头 `seq`。补账时先取 `seq` 之后的记录，
把它们触及的路径集合 P′ 算出来（`Record.Paths()` 现成的）；diff 里属于 P′ 的路径跳过。
这条规则小、精确、可测（造一个「外部程序先记」的场景断言 `pairs==0`）。

### C. `world.MergeExternal` 既转换又执行

它读快照、算最小切片、**还会把删除的前像写回磁盘再走 `fs.rm`**（`snapshot.go`）。
于是「转换」不是纯函数：不能脱离磁盘测；「记录」和「执行」两个职责长在一个函数里。

后果：单测只能造一个真世界；换一种写者（host / 未来的 undo）要重新拼一遍。

**修法**：拆成
- `convert.Lower(before, after, blobs) []world.Op`：纯函数，输入两张 digest 表 + 字节取用，输出有序指令；
- 执行归写门 `go/kernel`；`filesystem` 尚未迁入（M1 待接）。
这样「最小窗口 / 改名识别 / 非空 post」全部可以在内存里表驱动测试。

### D. `world` 包是一个垃圾桶

一个包里 7 个职责：路径规则（`path.go` 334）、对象库（`objects.go`）、隐藏集（`world.go`）、
指令与逆元（`instruction.go` 549）、行模型（`doc.go` 317）、链（`chain.go` 512）、
快照与转换（`snapshot.go`）、指纹（`fingerprint.go`）。

后果：任何一处改动都可能牵动「链的字节格式」；`world` 的测试要 3 秒（真磁盘）。
`chain` 其实只依赖 `os` + `json`，完全可以独立成包，被 host、cmd/undo 共用而不带整个世界。

**修法（渐进）**：先抽 `chain`（纯持久化，无 world 依赖）；再抽 `convert`（纯函数）。
`world` 留路径 + 隐藏集 + 对象库 + 写原语。

### E. 前端视图是「数据 + 渲染 + 交互」三合一

`brief.js` 1298 行、`edit.js` 797 行、`checks.js` 992 行、`app.js` 428 行。
没有可测的纯层：想验「tool_call 与链记录怎么配对」，只能开浏览器点。

后果：V1–V15 只能验**渲染结果**，验不到判定逻辑；对账逻辑（`brief.js:734` 起）藏在视图里。

**修法**：把 `reconcile(events, records) → rows`、`diffLines(before, after)` 这类提成纯函数模块，
用 `node --test`（无依赖）跑；视图只负责把结果摆上去。

### F. DOM 契约没有单一来源

视图手写 `data-emphasis` / `data-focus-slot` / `data-num` / `data-unwired` 字符串，
`checks.js` 再手写一遍同样的字符串。两边任何一次拼写不一致，检查器就静默漏检。

**修法**：一个 `contract.js` 导出常量；`checks.js` 引用同一份。静态断言：全仓 grep 只剩这一处字面量。

### G. diff 有两套实现

前端行级 LCS（`edit.js`）与世界那边的行模型（`doc.go` / `instruction.go`）各一套。
两边对「末行有没有换行」的处理不一定一致，而 diff 是用来解释链的——不一致就是解释错。

### H. 顶栏一个文件里五个状态机

`app.js` 同时管：模式、密度、URL、SSE 重连、补账按钮、两个焦点槽。
补账按钮的三态与 SSE 的断线态没有任何共享抽象，都是 `if`。

### I. 检查器只有一种输入

`checks.js` 只能吃「渲染后的 DOM」。好处是可信，坏处是：
所有判据都必须先有一个能渲染的页面。于是「数据契约」类判据（路由表、文档对不齐）
根本进不去，只能肉眼对。

---

## 3 验证成本地图

### 3.1 容易行为测试（已有范式，照着加就行）

| 需求 | 范式 | 现状 |
|---|---|---|
| 可逆性往返 | `instruction_test.go` 的 `roundTrip`（apply → inverse → 比对字节） | 每种 Op 都有；新加 Kind 照抄 |
| 转换器下限化 | 造 before/after → 断言指令序列与最小性 | 有；但依赖真世界（见 §2-C） |
| 链完整性 / 篡改 | `chain_integrity_test.go`（改字段、换序、删中间） | 有 |
| 补账幂等 / CSRF / 405 | `host/sync_test.go` | 有；缺「外部程序先记」那一条（§2-B） |
| 路径敌对输入 | `path_hostile_test.go`（`..`、大小写、junction） | 有 |

### 3.2 难行为测试（目前零覆盖或只能人肉）

| 需求 | 为什么难 | 需要什么 |
|---|---|---|
| 并发顺序（票号） | 要造交错并证明全序 | 每个原子注入延迟 + 线性一致性检查（Porcupine 思路），或模型检验 |
| 跨进程写（§2-A） | 需要两个进程 + 文件锁 | 起两个 `hostserver`/filesystem 实例的集成测试 |
| 前端交互（点击、SSE、状态保留） | 要真浏览器，慢且脆 | 现在只有 V1–V15 的静态快照；交互靠人点 |
| 崩溃窗口（pending） | 要精确在两步之间杀进程 | 子进程 + 注入点；目前只测「标记存在时会报」 |

### 3.3 容易静态验证（不跑程序，只看代码/文档/DOM）

| 命题 | 怎么验 | 现状 |
|---|---|---|
| 词表 ↔ 文档一致 | `TestVocabularyIsDocumented` 扫 Kinds 与 SEMANTICS | 有 |
| digest 覆盖每个字段 | `TestDigestInputCoversEveryRecordField` | 有 |
| 依赖方向：host 不碰 filesystem/bash | `go list -deps ./host` 里不许出现这两个包 | **没有**（现在恰好成立，靠自觉） |
| 路由表 ↔ HOST-API §4 表格 | 解析文档表格与 `buildRoutes` 的注册清单比对 | **没有** |
| 零第三方依赖 / 无 cgo / 无 webfont / 无外链 | `go.mod` 无 require；CSS 无 `@font-face`、无 `http` | **没有**（能 grep） |
| 界面不变量 V1–V15 | 渲染 DOM + computed style（要浏览器，但不要交互） | 有（`tools/ui-check.ps1`） |
| 「未接线」必须有 `title`、「数字」必须有出处 | 静态 DOM 断言 | 有（V5 / V12） |
| 不许有框 / 硬线 | 静态 DOM 断言 | 有（V13） |
| 栏宽与密度与 CSS 变量一致 | 解析 CSS 与 V4 的期望值 | 部分（V4 只验渲染值，不验文档数字） |

**结论**：这个仓库的静态验证已经很强（词表、digest、V1–V15），**行为验证在单进程内也强**
（可逆性、链完整性），**弱在跨进程与交互**——而那正好是 P0 那批新功能所在的地方。
下一步加功能，先把「跨进程写」这条缝补上，否则新功能都会长在两条互不知情的写路径上。

---

## 4 Assay：重启的落点（已定）

参考 `.scratch/gui-mock/` 那一稿的骨架，但按下面的裁决重做：

- **上：Execution Graph**，表达因果与依赖；**下：Event Timeline**，表达时间、状态变化与执行事实。
- **右：节点检查器**，解释选中节点的「输入 / 依据 / 决策 / 调用 / 返回」。参考 OpenTelemetry 的 span 详情与 Temporal 的 Event History。
- **范围：只读的历史检查与影响分析**（Historical Inspection & Impact Analysis）。
- **undo 不属于 Assay**：撤销是一个动作，不是审查；在 edit / brief 里搜到目标、执行它的全部逆元即可。
- **规则面板不做**（未想清楚形态之前不做假绿）。
- **Fork / 修改原始结构不做**（连 run 表都没有）。

上一稿有两个问题，这一版正面处理：

1. **边是编的**。真实数据里能给出出处的边只有两类：`call_id ↔ chain.call`（会话 → 记录）、
   `forward/inverse 的路径`（记录 → 路径）。所以图上每条边都必须能点开成 `seq` 列表，否则不画。
2. **实验面板没有后端**。这一版直接去掉，不留假按钮。

已实现：`views/assay.js`（三栏）、`views/assay-model.js`（纯模型，浏览器外可测）、
`tools/js/assay-model.test.mjs`（10 个用例）。

---

## 5 下一步的优先级（按「缺了它哪个视角不成立」）

1. **写路径收成一个主人**（§2-A / §2-B）：先修重复记录，再决定文件锁还是单一写者。
   不修的话，后面每加一个写入口都会再长出一条互不知情的账本。
2. **`POST /api/file`**：edit 的「直接操作」现在只有读的一半。
3. **`POST /api/undo`**：撤销必须从 CLI 回到界面，否则链在界面上没有断点。
4. **`POST /api/ask` + 审批**：brief 的「委派与监督」现在完全没有。
5. **运行状态**：`running:false` 是假的；不接 run 表，brief 与 assay 都只能看历史。

