# 设计：内核与用户态

> 上一版的错误：把 **File** 和 **Session** 划进了用户态。它们不是视图，是内核要建立的东西。
> 这一版按「谁建立、谁持有、谁能绕过」重排，Assay 按给定的术语表重写。
>
> Session 的定义不变：**append-only context**。

## 0 三个原语分属两层

判据还是那一句：**绕过它，这件事还能不能完成。**

| 原语 | 建立什么 | 层 | 能绕过吗 |
|---|---|---|---|
| File | file system（含**操作注册表**） | 内核 | 不能。没有文件就没有工作 |
| Session | append-only 日志 + 四类命令 | 内核（由 model server 服侍） | 不能。没有日志就没有历史 |
| Context | 组件、版本、认证、部署 | 用户态 | **能**。可以裸跑，只是没有任何保证 |

所以三层关系是：**File 和 Session 是内核的红线，Context 是用户态的选择。**
Assay 之所以是用户态，不是因为它不重要，是因为"不认证也能跑"——认证是给你**证据**，
不是给系统**能力**。

### 0.1 功能优先：先列功能，再问它落在哪一层

表不是"先分层、再往里塞功能"，是反过来：**每个功能先回答"用户拿它做什么"，
再问"绕不绕得过去"**。绕不过去的进内核。

| 功能 | 用户拿它做什么 | 绕得过去吗 | 层 | 现状 |
|---|---|---|---|---|
| 读文件 | 看代码 | 绕不过：没有文件就没有工作 | 内核 | ✅ |
| 保存文件 | 改代码，且必须留下逆元 | 同上 | 内核 | 🚧 端点待接 |
| 撤销 | 改错了回退 | 绕不过：逆元在链上 | 内核 | 🚧 |
| 查历史改动 | 查谁在什么时候改的 | 绕不过：证据在内核 | 内核 | ⚠️ 有链，查询面没做 |
| 配模型 / 加 key | 换模型、换厂商 | 绕不过：key 不能给模型 | 内核 | ❌ |
| 发起一轮对话 | 让模型干活 | 绕不过：要占座位、要出网 | 内核 | ⚠️ 有，但散在 `cmd/msg` |
| 看会话 | 回看发生过什么 | 绕得过去：只看链也能知道改动 | 用户态 | ✅ |
| 认证组件 | 决定信不信这一版 | 绕得过去：不认证也能跑 | 用户态 | ❌ |
| 部署组合 | 让新上下文生效 | 绕不过：生效=写进内核 | 用户态产、内核装 | ❌ |
| 回测 | 比较两版的行为 | 绕得过去 | 用户态 | ❌ |
| 子代理 | 并行干活、隔离风险 | 取决于选哪个形状（D7） | 内核（执行） | ❌ |

这张表是**行为的清单**，不是模块的清单。以后每加一个功能，先往这张表上加一行、
回答"绕不绕得过去"，再决定写在哪一层——而不是先想"这属于哪个包"。

模型相关的部分（请求形状、工具表、system 的位置、用量与缓存、流式）一律照
**Anthropic Messages / OpenAI Responses / Google generateContent** 的公开规格，
不自造字段：`core/WIRE-SPEC.md` 是这三家的差异表。

## 1 内核：微服务 + 严格注册

两条基调，后面所有细节都是它们的推论：

1. **每个部件是一个微服务**：只认命令，不共享内存、不共享句柄、不共享锁。
2. **一切能被使用的东西必须先注册**：op 进 op 注册表才能执行，组件进组件库才能部署。
   两种注册表，同一条规矩——**没登记的东西不能被使用**。

| 服务 | 拥有 | 命令 | 绝不做什么 |
|---|---|---|---|
| `fsd` | 世界、对象库、链、**op 注册表**、外部程序 spawn | `apply` `run` `spawn` `capture` `undo` | 不认识会话、模型、key |
| `modelserver` | 会话日志、key、厂商调用、座位、artifact 解析 | `config` `run` `query` `append` | 不碰文件、不执行命令 |
| `hostserver` | 无状态；界面的 BFF 与静态资源 | 转发 + CSRF | 不做决策 |

三个推论：

- **只有 `fsd` 碰世界**，模型要改文件只能发 `run`/`apply`。**只有 `modelserver` 出网**，
  要调厂商只能走它。这条把"模型没有特权旁路"变成拓扑性质，而不是纪律。
- **外部程序由 `fsd` spawn**，因为 grant 与沙箱在那边。`modelserver` 不 exec 任何东西。
- **一命令一批 op，不是一 op 一次 RPC**。`run` 收整段脚本（现有上限 64 段原子），
  在 `fsd` 内部拆开执行——否则 `sed` 循环就是 64 次往返。

进程边界带来三件必须写清的事，不能赖掉：**鉴权**（回环 + 每次启动生成的 token 文件，
0600）、**超时**、**幂等**（命令带 request id，重试不重复入链）。

**拆分时机**：命令面和注册表先在**一个进程里**做对，再拆进程。拆进程不改变语义，
只改变部署与失败模式——所以它排在 M5，不挡 M1–M4。但如果命令面一开始就按"跨进程"
设计（不可变参数、无共享句柄、显式错误码），拆分就是机械的。

### K1 门

**必须保证**：

1. 同一时刻只有一个写者：进程内互斥 + 进程间 `.reassay/lock`（`LockFileEx`/`Flock`，
   两个 build tag 文件，照 `world/link_*.go` 的写法，无 cgo、无依赖）。
2. **组内原子**：一组 Op 中途失败 → 世界回到组前，链上不留记录。现在是"可能已经改了一半"。
3. **先记账后改世界**：`Begin` 落不下就不动世界；入链成功才撤记号。
4. 每条记录带 `actor`、`owner`，值由门给，不由调用方猜。

```go
type Meta struct { Actor, Owner, Call, Group, Cmd string }
type Receipt struct { Seq int64; Hash string; Changed []string }

func Open(root string) (*K, error)
func (k *K) Apply(m Meta, g Grant, ops []Op) (Receipt, error)
func (k *K) WriteFile(m Meta, g Grant, path string, text []byte, base Digest) (Receipt, error)
func (k *K) Undo(m Meta, g Grant, n int) (Receipt, error)
func (k *K) Capture() (Snapshot, error) // 读，不过门
```

**已落地（2026-11-22）**：`Apply`、`WriteFile`、`Reconcile` 三个写动作已实现并接进
`host`（`POST /api/sync` 与 `POST /api/file`）。`Reconcile` 是对账那一面：世界已经
被外部程序改完，只补记录不重放，但读基准、拍快照、写链、存基准必须在同一个临界区
里——放到 `host` 里做，两个并发对账会各拍一张快照，后一张的前像还是旧基准。`Undo`
与 `Grant` 还没接。

**怎么验**：两个子进程各持一个 `K` 交替写，`seq` 连续、`Verify` 过；`base` 过期 → 409
且链不增；组内第 2 个 Op 失败 → 世界与组前逐字节相同；杀在 `Begin`/`Append` 之间 →
下次 `Open` 报中断，先对账再允许写。

### K2 file system：一切可执行的 fs 操作都必须先注册

这是上一版缺的那一层。**不是"实现了 15 种 Op"，是"有一张注册表，表里没有的操作不能执行"。**

注册项：

```go
type OpSpec struct {
    Name    string      // "fs.splice"
    Version int         // 语义版本；改了逆元含义必须 +1
    Args    Schema      // 参数形状（用于校验，不用于执行）
    Inverse func(op Op, prior Snapshot) (Op, error)
    Check   func(op Op, w World) error   // 前置条件
    Proof   []string    // 证明义务的 id，对应 spec/*.dfy 里的引理
}
```

**必须保证**：

1. 未注册的 op 名 → 拒绝执行，而且**拒绝入链**（它不是一次世界改动，是一次非法请求）。
2. 注册表是内核的一部分，**模型和视图都不能注册 op**。否则注册一个 `fs.anything`
   就把整套不变量绕过去了。
3. 链记录带 `op` 名与 `version`；撤销时校验版本——版本变了，旧逆元可能已经不成立，
   这时必须拒绝而不是猜。
4. 每个 op 的**逆元定律**是一条证明义务，证据在 `spec/*.dfy` + `spec/verify.ps1`。
   注册一个没有证明义务的 op 是允许的（比如 `fs.unlink` 的逆元依赖前像），但
   注册表里要写明它靠什么保证。

**为什么注册表值得单独做**：它把"词表"和"执行"绑在一处。现在 `SEMANTICS.md` 的 15 行
Op 表、`instruction.go` 的 `switch`、前端 `shortKind` 的映射是**三份各自维护的副本**。
注册表是唯一来源，其余从它派生。

**怎么验**：注册表里每个 op 必须有一条往返测试，缺一条测试就 fail（不是靠人记）；
拿一个未注册的名字调 `Apply` → 拒绝且链不增。

### K3 链

**必须保证**：摘要覆盖除 `Hash` 外每个字段（含 `actor`/`owner`/`op_version`）；改字节、
换顺序、删中间都能被 `Verify` 抓出；尾部截断不算篡改（那是崩溃）。

**接口**：`Begin/AppendAtom/End`、`Records/Head/Tail`、`Verify`。

**怎么验**：已有 `chain_integrity_test.go`；新增字段必须进 `digestInput`，否则
`TestDigestInputCoversEveryRecordField` 会红。

### K4 会话日志：四类命令

日志本身是 append-only 的表；**对外是一个服务**（model server），只接四类命令：

| 命令 | 做什么 | 硬约束 |
|---|---|---|
| `config` | 模型更新、厂商 API 变化、加 key | key 进得去出不来；变更记**配置日志**，不记进会话 |
| `run` | 跑一个会话的一轮，处理响应 | 必须先有 artifact 与 grant；内部会产生 `append` |
| `query` | 对整体历史库检索 | 只读；不改；不做隐式写 |
| `append` | 追加事件（工具结果、用户输入、kill） | 只增；`seq` 稠密；没有 update/delete |

现在已经落地的是 `store.Session.Append`：它是会话**唯一**的写入口。
`session append` 是会话唯一支持的语法——没有 session update、没有 session rewrite、
没有 session delete；任何看起来像「改会话」的动作都是一次新的 append。
`Store` 也只有 `Resume` / `Load` / `List` / `Append` / `Close`。

**从"append-only"直接推出来的**：

1. SQL 里不能有 `UPDATE`/`DELETE`。加一条测试扫 `store.Queries()`，出现就红。
2. "被击杀"是一条事件，杀的是执行不是历史。
3. "运行中"从事件推（最后一个事件是工具调用且没有结果），不能写死 `Running: false`。
4. fork 只能是新 id，老会话一个字节不动。

**座位**：模型服务内部的位置，表达厂商并发与上下文上限；**不出现在任何接口、链、
会话事件里**。分配是纯函数：空位优先 → 已被击杀的优先（历史都在库里，不会丢）→
上次激活最远的。座位数可配（D9）。

**怎么验**：`query` 在只读连接上跑（拿一个只读句柄，写就报错）；座位分配器单测；
一个会话被 kill 后再 `run` → 拒绝，但 `query` 仍然看得到全部历史。

### K5 模型网关

**必须保证**：唯一出网的地方；唯一持 key 的地方；请求编码只在这里（四家 wire 的差异
不泄漏给上层）；每次调用记 `artifact_hash` 与用量。

**边界**：key 从 `config` 命令进来，存在内核侧，**没有任何读回接口**——只有"是否已配置"。
模型看不到 key，视图也看不到。

### K6 权限与归因

**必须保证**：衰减代数（`auth` 的 A1–A6）在门里被调用，不是被引用；两道关：

1. **Op 关**：op 名必须在注册表里，**且**在 grant 允许的集合里；写路径必须落在写集内。
   拒绝也入链（谁在什么时候被拒）。
2. **Spawn 关**：外部程序 `argv[0]` 在白名单里，且**沙箱从 grant 构造**，不从模型给的
   参数构造（Windows：restricted token + 目录 ACL + job object；Linux：Landlock）。

**为什么必须两道**：只看调用参数是劝告——子进程会用自己的环境权限把事情做完。
`gofmt`、`git`、`npm` 都在白名单里。

**归因**：`Record` 加 `actor`（human/model/external）、`owner`（spawn 时分配、不可变），
都 `omitempty`，老记录字节不变。

## 2 用户态：Assay

Assay 的第一概念是**组件的认证与部署**，不是执行审查。术语按给定的表定下来：

| 对象 / 操作 | 术语 | 是什么 |
|---|---|---|
| 尚未认证的组合 | **Configuration / Composition** | 一组组件版本的引用，还没被认证 |
| 组件版本 | **Component Version** | 不可变的组件快照（指令、工具、skill、MCP、模型预设） |
| 组件正式注册 | **Release / Publish** | 把一个版本登记进组件库，之后不可改 |
| 认证 | **Certification** | 对某个组合给出的判定（通过 / 拒绝），绑定证据 |
| 形式化证明 | **Verification / Proof** | 机器检查过的义务，比如逆元定律（`spec/*.dfy`） |
| 编译 | **Compilation / Build** | 把组合解析成可执行产物：请求模板 + 可用 op 集 |
| 认证证据 | **Attestation** | 产物哈希 ↔ 证据哈希 ↔ 认证者的绑定记录 |
| 应用到 Project | **Deployment / Apply** | 让一个产物成为某工程的生效上下文 |
| 组件增量修改 | **Configuration Change** | 基于已部署组合派生新组合，旧认证不继承 |
| 回测 | **Regression Testing / Benchmark** | 在历史会话上跑候选产物，比较行为与成本 |

流水线：

```
Component Version ──publish──▶ Release
        │
        └──compose──▶ Composition ──certify──▶ Certification
                                                   │ evidence:
                                                   │   Proof（形式化）
                                                   │   Test / Benchmark（经验）
                                                   │   Sign-off（人）
                                                   ▼
                                              Attestation
                                                   │
                                            build ─┴─▶ Artifact(hash)
                                                            │
                                                    apply ──▶ Deployment(project)
                                                            │
                                          config change ──▶ 新 Composition（旧认证不继承）
                                                            │
                                          regression ──────▶ Benchmark vs 历史会话
```

四条不变式：

1. **Release 之后版本不可变。** 改就是新版本；老版本永远可复现。
2. **没有 attestation 的 artifact 不能 apply。** 这是"Deterministic Floor"用在上下文上。
3. **Configuration Change 产生新组合，旧认证不继承**，必须重新认证。
4. **Artifact 是会话的锚点**：`run` 记录 `artifact_hash`，第一人称回放拿它还原"模型当时
   看到了什么"——不需要重放整段历史去猜。

**编译产出什么**（提案）：`Artifact{ system, tools[], params, op_set[], refs[] }` + 哈希。
确定性、可比较、可存。这也是"上下文上限"能被度量的前提：长度和 token 数在编译时就知道。

**Assay 视图显示什么**：组件库（版本、状态）、组合（哪些还没认证）、认证详情（证据、
证明、谁签的）、部署（哪个工程在用哪个 artifact）、变更（与上一个部署的差）、
回测结果。全部来自存储的记录，没有一条是现算的。

## 3 三个视图只是客户端

- Edit = file system 的客户端（读、写、diff、历史）。
- Brief = 会话日志的客户端（选会话、时序、第一人称回放）。
- Assay = 认证流水线的客户端（组件、认证、部署、回测）。

三者都不持有状态，都不加锁，都通过命令面说话。

## 4 边界上的两条禁令

1. **模型不能注册 op。** 注册表只能由内核的构建过程扩充。
2. **模型不能读 key，也不能跳过 artifact。** `run` 必须带一个已部署的 artifact；
   "裸跑"是用户在 Assay 里显式选择的产物，不是模型的自由。

## 5 数据形状

**链记录**：`+ actor`、`+ owner`、`+ op_version`（都 `omitempty`）。

**会话事件**：现有四种（`session`/`message`/`todo`/`notice`）之外加 `context`（记
`artifact_hash`）、`kill`。

**认证面**：`components`（name, kind, version, payload_hash）、`releases`、
`compositions`、`certifications`（verdict + evidence refs）、`artifacts`（hash, payload）、
`deployments`（project, artifact_hash, at）、`benchmarks`（artifact_hash, session refs,
results）。

**四份存储，两本账**：世界在磁盘；链在 `.reassay/chain.jsonl`；会话在 SQL；组件与认证
在 SQL（另一组表）。链和会话只通过 `call` 连接；认证面和会话只通过 `artifact_hash` 连接。

## 6 删除清单

| 删什么 | 为什么 | 什么时候 |
|---|---|---|
| `cmd/undo` | 第三个门；功能进 `POST /api/undo` | M1 |
| `fsman` 的 `rw`/`cond` | 锁归门 | M1 |
| `host` 的 `syncMu` | 同上 | M1 |
| `bash.applyPair` 与 `Run` 里改世界的部分 | bash 只产 Op | M2 |
| `MergeExternal` 的"写回前像"分支 | `Diff` 纯化后不需要 | M2 |
| `host` 的 `Running: false` | 改成事件推导 | M3 |
| `cmd/msg` | 并进模型服务，自己变成客户端 | M4 |
| `SEMANTICS.md` 的 Op 表 / 前端 `shortKind` | 从注册表派生，不再手抄 | M2 |

`auth` 不在清单：D6 定了权限归内核，它缺的是调用点。

**`hlc` 已按 D12 接线**（M0 已做）：门每次 `Apply` 推进一次时钟，戳写进
`record.stamp`；节点标识在 `.reassay/node`，跨设备比较靠它打破并列。

## 7 里程碑

| | 做什么 | 验收 | 依赖 |
|---|---|---|---|
| M0 | **接线 `hlc`**：门每次写入推进时钟并落戳（D12） | 两次写入戳严格递增；重启不倒退 | ✅ 已做 |
| M1 | 门 + 跨进程锁 + `POST /api/file` + `POST /api/undo`，删 `cmd/undo` | K1 四条验收 | 🚧 门、锁、`POST /api/file` 已做；`POST /api/undo` 与删 `cmd/undo` 待接 |
| M2 | **操作注册表**：15 个 op 注册进去，链带版本，词表从注册表派生 | 未注册名被拒、缺测试就 fail | M1 |
| M3 | `Diff` 纯化；bash 只产 Op；补账走同一个函数 | 往返测试 + 不重复记账 | M2 |
| M4 | 会话四命令（进程内）；`run` 记 `artifact_hash`；运行态由事件推导 | 只读 `query`、kill 后仍可回看 | M3 |
| M5 | **拆进程**：`fsd` / `modelserver` + token 文件 + request id；`hostserver` 变纯网关 | 杀掉 `modelserver` 不影响文件读写；重放同一 request id 不重复入链 | M4 |
| M6 | 组件/版本/Release + 只读 Assay 数据面 | 组件库显示真实版本与状态 | M5 |
| M7 | 认证与回测（证明跑 `spec/`，回测跑历史会话） | 一次认证产出可审阅的 attestation | M6 |
| M8 | 权限接线：Op 关 + Spawn 关 | A1–A6 + 五条集成测试 | M7 |
| M9 | 子代理 | 未设计（D3/D7 定形状后） | M8 |

顺序理由：M1 修 bug（三个写者），M2 把词表收成一处，M3 分开转换与执行，M4 才有真数据。
**拆进程放 M5**：命令面和注册表先在一个进程里做对，拆进程不改变语义，只改变部署与
失败模式——但命令面必须从 M1 起就按跨进程设计（不可变参数、无共享句柄、显式错误码）。
M6/M7 才谈得上"认证"：认证的对象必须是不可变的东西，前五步都还没做到不可变。

## 8 待裁决

- **D12** `hlc` 退役还是接线。
- **D13** 组件的粒度与种类：指令 / 工具 / skill / MCP / 模型预设，够不够？还要别的吗？
- **D14** fs op 要不要走同一套认证？我倾向要——逆元定律本来就有证明义务，注册表里
  带 `Proof` 字段就是为这个。
- **D15** 认证的三种证据（形式化证明 / 测试 / 人签署）哪些算数、谁签？还是分级？
- **D16** `Artifact` 里包不包括"可用 op 集"和 grant？如果包，部署一个 artifact 就等于
  同时部署了一套权限——这是我倾向的，但要你确认。
- **D17** Deploy 的粒度：工程 / 会话 / 全局？一个工程能同时有多个部署吗（按会话覆盖）？
- **D18** 回测的判定：行为一致、成本、还是都要人看？自动判定意味着要定义"等价"，
  这在有模型的系统里很难。
- **D19** 两种注册表（op / 组件）用同一套存储与 schema，还是各一套？同构的部分是
  "名字+版本+不可变+证据"；我倾向同一套，省一份实现。
- **D20** `modelserver` 与 `fsd` 之间的传输：回环 HTTP，还是 Windows 命名管道？HTTP 能复用
  现有 `host`，管道省一层但只在 Windows 上好写。我倾向 HTTP + token。
- **D9** 座位数从哪来（可配常数 / 按厂商）。
- **D11** 允许 fork 吗。
