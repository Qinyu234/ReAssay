# 决议记录

只记**已经定了的事**和为什么。要实现的形状在 [`DESIGN.md`](DESIGN.md)；
还没定的（D9、D11、D13–D20）在 [`DESIGN.md`](DESIGN.md) §8，别混进来。

## 基调：微服务（microservice）+ 严格注册

三个微服务：

| 服务 | 拥有 | 绝不做什么 |
|---|---|---|
| `filesystemserver` | 世界、对象库、链、**op 注册表**、外部程序 spawn | 不认识会话、模型、key |
| `modelserver` | 会话日志、key、厂商调用、座位、artifact 解析 | 不碰文件、不执行命令 |
| `hostserver` | 无状态网关（界面与 CLI 的入口） | 不做决策 |

**两种注册表，同一条规矩：没登记的东西不能被使用。** op 不进注册表不能执行；
组件不进组件库不能部署。注册项都是「名字 + 版本 + 不可变 + 证据」。

这三条是**拓扑性质，不是纪律**：只有 `filesystemserver` 碰世界，所以模型改文件必须发命令，没有旁路；
只有 `modelserver` 出网，所以 key 与厂商调用不散落；外部程序由 `filesystemserver` spawn，所以 grant 与
沙箱在一处。

拆进程排在 M5：命令面先在单进程里做对（不可变参数、无共享句柄、显式错误码），
拆进程只改部署与失败模式，不改语义。

| # | 问题 | 决议 | 状态 |
|---|---|---|---|
| D1 | 执行图与时间线归谁 | Brief。Assay 的起点抽象是 Context | 定了 |
| D2 | 写入口要不要跨进程互斥 | (b) 只让常驻服务写，锁作为兜底 | 定了 |
| D3 | 子代理的进程语义 | 先做行业考察，考完再设计 | 考察完成 |
| D4 | Context 第一版记什么 | 座位是内部位置，表达并发与上下文上限，不对外暴露 | 定了 |
| D5 | `postgresql-parser` 去留 | 删除，测试改反向清单 | 已执行 |
| D6 | 权限在哪一层执行 | 内核，不是用户态 | 定了 |
| D7 | 子代理怎么写文件 | 只读 / 独立 worktree / OS 沙箱 | 未定 |
| A0 | 底层架构 | 微服务（microservice）+ 严格注册；File/Session 属内核，Context 属用户态 | 定了 |
| D12 | `hlc` 退役还是接线 | 接线。将来手机会发消息，跨设备要有总序 | 已执行 |

## D1 Brief 拥有 session 的时序

Brief 是 session based：

- 可以选 session；
- 可以看这个 session 的**时序图**；
- 可以以**模型第一人称**回看（它当时收到什么、看到什么、做了什么）。

推论：

- 现有 `views/assay.js` / `assay-model.js` 里的因果图与时间线，**是 Brief 的东西**，
  不是 Assay 的。Assay 的起点抽象是 Context，具体形状是**组件的认证与部署流水线**
  （组合 / 版本 / 注册 / 认证 / 证明 / 编译 / 证据 / 部署 / 变更 / 回测），
  见 [`DESIGN.md`](DESIGN.md) §2。
- 但**现在不搬**。Brief 的目标形态是带泳道的时序图 + 第一人称回放，现在那张
  四列因果图（session → tool → chain → path）不是它。等 M2 重做 Brief 时一起搬，
  免得搬两次、改两遍。
- 第一人称回放要的输入是「每次模型调用实际收到的消息序列」，与 M1' 的记录
  是同一份数据。所以 M1' 不只是给 Assay 用的。

## D2 只让常驻服务写

选 (b)：常驻服务持内核，是唯一的写者。命令行那个进程改成客户端（`cmd/msg` 在 M4 并进
模型服务）。跨进程文件锁仍然保留，作为崩溃与手动操作时的兜底——锁不是策略，是安全带。

## D3 子代理：考察完成，未设计

三份笔记在 [`core/research/`](research/)：产品怎么分 session 与 subagent、OS 的进程先例、
权限在哪执行。结论页 [`research/README.md`](research/README.md) 只写收敛的不变量和
"对我们的意义"，不给方案。

最重要的一条：**"子代理 = 另一个 session"不成立**。OpenHands 的文档原话是"共享沙箱的
另一个会话不是安全边界"。认真做的系统都分三层：定义 / 拥有文件的执行环境（带生命周期）/
外层审批权。我们现在这三样压在同一个 session 上。

第二条：**在工具参数上做检查只是劝告**。模型可以调外部程序，用环境权限写文件；
我们用补账事后记账。能阻止的是 OS，能证明的是链——这两件事要分开说。

设计留到 D7 定形状之后。

## D4 座位：内部位置，不对外

四条答案收拢成一句定义：**座位是模型服务内部的并发位置，用来表达厂商并发与上下文上限；
它不出现在任何接口、链记录、会话事件里。**

由此确定的：

- 座位不是会话的身份或状态。会话的定义只有 append-only 的事件日志：
  `store.Session.Append` 是唯一写入口，没有 update / rewrite / delete，
  任何「改会话」都是新的 append；座位属于模型服务。
- 分配：空位优先；满了优先复用已被击杀的会话的位置（历史都在库里，不会丢），
  否则换出上次激活最远的一个。
- 因为只是位置，换出**无损**：不涉及上下文重建，也没有"半途请求怎么办"的问题——
  位的意义就是"此刻允许几个在跑"。
- 座位数是个可配的上限（D9），不是推导出来的。

实现细节在 [`DESIGN.md`](DESIGN.md) §4。

## D5 删除 postgresql-parser

直接依赖三项 → 两项（`pgx`、`modernc.org/sqlite`），`go.sum` 少 334 行。

代价说清楚：`store/sql_pg_test.go` 从"真语法解析"降级成"反向清单"——
只拦 SQLite 专有写法（`autoincrement`、`insert or replace`、`pragma`、
`without rowid`、`integer primary key`、`ifnull(` 等），拦不住没列进来的方言。
换来零依赖、毫秒级、读得懂。这个检查的职责是拦住**我们真会写错**的那几种，
不是证明 SQL 合法。

## D6 权限属于内核

`auth` 的执行点在 `kernel.Apply` 之前的检查，不在 `host` 层，不在 UI。
理由：模型路径不经过 host；权限一旦放在用户态，"模型没有特权旁路"就不成立。

## D7 子代理怎么写文件（未定）

三个形状，代价和能说的话都不一样：

| | 形状 | 代价 | 能说 |
|---|---|---|---|
| A | 只读，写请求回到父 | 最小 | "它改不了" |
| B | 写独立 worktree，合并显式 | 中 | "它只改了自己那棵树" |
| C | OS 沙箱（token+ACL / Landlock） | 1–2 周 | "它不能" |

这台机器是 Windows：没有 Landlock；Job Object 只给包含与上限、不给文件权限；
最便宜的强制是 restricted token + 目录 ACL + job object。于是"便宜"和"能写"
不能同时成立，除非给它单独的树。

只有 C 能让 A1–A6 从"单元测试里成立"变成"系统里成立"。先 A 还是先 B，待裁决。

## D12 `hlc` 接线，不退役

理由是未来的使用场景：手机会发消息，同一段历史可能由两台设备追加。链的顺序是
单机文件顺序，跨设备比不了；**总序必须有逻辑时钟**，物理时间不够（时钟会回退，
手机时间和台式机时间本来就不一致）。

落地点是门：每次 `Apply` 推进一次时钟，把戳写进记录（`record.stamp`）。
节点标识存在 `.reassay/node`，第一次生成后不再变——跨设备比较时它是打破并列的
最后一级。时钟状态存 `.reassay/hlc.json`，每次写入后持久化，重启不回退。

M1.1 已执行：`Record` 多了 `stamp`，`chain.AppendAtomMeta` 写它，
`go/kernel` 持有时钟。`SEMANTICS.md` 的 I6/I7 因此从"待建"变成"部分成立"
（链上有戳了；会话事件还没带）。


## 2026-11-22：五条改造的决议

用户给了五条指示，改的是**语义**而不是措辞。记在这里，免得以后有人按旧文档
把其中一条改回去。

| # | 决议 | 落在哪 |
|---|---|---|
| E1 | 读操作只在读取方记录：读不改世界、不进链、不能撤销，但要落会话（谁、读了哪个路径、那一刻是哪一版） | `go/filesystem/reads.go`、`store.Event.Read`、`filesystem.Read`、`Session.Reads()` |
| E2 | 逆元是**补偿**，不是一对一：只要求在声明的粒度（字节/行/路径/子树）上恢复，粒度外的差别写成显式残留 | `spec/Compensation.dfy`、`go/cases/ops.go` 的 Law/Granularity/Residual |
| E3 | 世界规模不设硬上限：对象库实时 zstd 压缩、快照并行流式、上限由 `REASSAY_MAX_FILES` 配（默认 20 万） | `go/world/objects.go`、`snapshot.go`、`limits.go` |
| E4 | modelserver 与 contextserver 要实现，并且是**两个**服务：钱/座位/幂等归 modelserver，这个工程的读取面归 contextserver | `go/modelserver`、`go/contextserver`、`core/SERVICES.md` |
| E5 | 工具链只支持六种：python3 / TypeScript / Go / Rust / Java / clang；`git`、容器与网络程序是「效果程序」，能跑，但世界外的效果只记欠条 | `go/bash/toolchains_test.go`、`SEMANTICS.md` §4.6、`EFFECTS.md` |

E2 是这几条里唯一**推翻既有措辞**的一条：以前 `T2` 的写法暗示逆元必须与正向
同构（`inverse(s, op)` 一条条对下去）。现在允许补偿，但「补偿」不许当「近似」
用：`≈_g` 在 g 上是等式，g 之外必须写在 Residual 里。谁把 residual 空着写
「compensate/bytes」，`checkOpLaws` 会红。
