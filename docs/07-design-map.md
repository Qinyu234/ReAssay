# Reassay 设计模块图

**更新：** 2026-11-02
**状态：** **设计意图，不是现状。** 这张图说"我打算让系统长成什么样"，不说"代码现在是什么样"。
**目的：** 给修改意见一个可指的位置——每个方框都能被"这个不要 / 这个该拆 / 这条线错了 / 这个名字不对"点到。

> **和 [05-module-map.md](05-module-map.md) 的分工**：
> 05 是**现状记录**（严格按 import 抽，只画跑得起来的东西）；07 是**设计意图**（画该有的东西，
> 并逐个标明它现在有没有）。**两份都不写判据**——判据在 [01](01-requirements.md)，层级定义在
> [02](02-architecture.md)，机制选型在 [04](04-design.md)。
>
> **改这份文档的规矩**：图里的每个方框、每条边，如果代码里**不存在**，必须带 `:::planned` 虚线样式
> 或明确写"未实现"。**不把"打算做的"画得跟"已经有的"一样**——那正是这份文档最容易变成谎话的地方。

---

## 0. 怎么读

| 我想…… | 看 |
|---|---|
| 先看全貌 | §1 全景 |
| 看我提的哪块属于哪一层 | §2 按层 |
| 看"消息从 API 厂商回来"那条链怎么走 | §3 到达链（本轮讨论的中心） |
| 看读和写怎么进去 | §4 两条入口 |
| 看代码里到底有没有 | §5 事实核对（**先看这张表再改图**） |
| 看我上次提的意见落在哪 | §6 变更待议清单 |
| 看已知的缺口和错位 | §7 缺口自述 |

**图例**：实线方框 = 代码里有；**虚线方框 `:::planned`** = 代码里没有，是设计提案。
实线箭头 = 现在就连着；**虚线箭头 `-.->`** = 打算连，现在没连（或只连了一半）。

---

## 1. 全景：三段，一道门

```mermaid
flowchart TB
    subgraph EXT["外部世界（不在本系统内）"]
        VENDOR["API 厂商 · 任何消息源"]
        HUMAN["人 · 浏览器 / TUI / CLI"]
        FS["文件系统 · 绕过接口的直接改动"]
    end

    subgraph S1["第一段 · 到达与排队（L6 边缘 + L3）"]
        INGRESS["外部接口<br/>**消息在这落地**<br/>api.py 有服务端，**收件端没有**"]:::planned
        Q["待处理队列<br/>一条消息 = 一条待处理<br/>**不存在**（文件系统方案已弃，见 §6-1）"]:::planned
    end

    subgraph S2["第二段 · 应用常驻（L3 → L4 → L5）"]
        ENG["engine.py · 193 行<br/>常驻循环：watch → 起跳 → 干活 → 落地<br/>**已存在，但没接上**"]
        SIG["pulse.py · 243 行<br/>中央处理：只认'变了'<br/>REPEATED / IDLE 两道不起跳"]
        PARSE["指令文本<br/>command.py 243 · tools.py 541<br/>前端拼出 → 后端解析"]
        KER["session.py · 1,647 行<br/>Kernel.submit：授权 → 预算 → 动作 → 记账"]
        TXT["指令文本<br/>**唯一接口**（06 §0）"]
    end

    subgraph S3["第三段 · 存储与复原（L5）"]
        WS["state.py · 909 行<br/>内容寻址 · CAS · 墓碑 · 时间戳"]
        WAL["持久化<br/>persist.py 589 / ledger_pg.py 1,047"]
        TICKLOG["ticks.jsonl<br/>起跳 / 落地 · 拍号 · 触发器"]
    end

    WATCH["被动监控 monitor.py · 471<br/>RDCW + USN<br/>**另一个问题，不进这条链**"]

    VENDOR -->|"消息到达 = 读写锁切换"| INGRESS
    HUMAN -->|"POST /v1/commands"| INGRESS
    INGRESS --> Q
    Q -.->|"取一条（尚未实现）"| ENG
    ENG --> SIG
    SIG -->|"起跳 +1"| TICKLOG
    SIG -.->|"这一拍有活"| PARSE
    PARSE --> TXT -.-> KER
    KER --> WS
    WS --> WAL
    SIG -->|"落地 +1"| TICKLOG
    FS -.->|"事后的感知"| WATCH
    WATCH -.->|"可能引起一拍"| SIG

    classDef planned stroke-dasharray: 5 5,fill:#fafafa

    style ENG fill:#eef6ee
    style SIG fill:#eef6ee
```

**三句话讲完这张图**：

1. **消息到达就是"读写锁切换"**（用户的说法）：写入方释放、观察方可以读了。它不触发任何业务逻辑，
   它只是**让待处理队列多一条**。
2. **engine 是那个"一直在转"的东西**，但它现在是**空转的**：`serve.py` 是唯一调用
   `KernelServer.start()` 的地方，而它**不传 `serve` / `watch`**，所以 `engine` 是 `None`。
3. **内核看不到外部世界**（01 §6.2）。所以"有没有变化"必须由**到达那一段**告诉它，
   内核自己取指纹必然取到"上一次处理完的样子"，会把真变更**吞掉**（这个 bug 踩过）。

---

## 2. 按层：现在有哪几块，缺哪几块

层号来自 [02 §3](02-architecture.md)。**没有任何模块是"按层建的"**——层是事后贴的标签。
这张图的价值在于：**你能直接看到哪些层是空的。**

```mermaid
flowchart TB
    subgraph L6["L6 · 交互与接入"]
        WEB["web/ 3,521 行<br/>真实工作台 + 预览骨架"]
        DESK["desktop/ Tauri 壳 · 258 行"]
        API["api.py 412<br/>路由表，**无 socket、无鉴权**"]
        SRV["server.py 443<br/>token · Host/Origin · 静态文件"]
        IF["interface.py 694<br/>Gateway 唯一门面"]
        ROWS["rows.py 288<br/>ViewState 与行"]
        TXT2["CLI · TUI · cli.py<br/>tui.py 489 · render.py 233"]
    end

    subgraph L3["L3 · 控制与协调"]
        ENG2["engine.py 193<br/>常驻循环"]
        SIG2["pulse.py 243<br/>中央处理"]
        TICK["tick.py 419<br/>起跳 / 落地 / 拍号"]
        ACT["actions.py 379<br/>pending 三态 · 租约"]
        TASK["tasks.py 290<br/>task 只是 execution 索引"]
        BUD["budget.py 165<br/>预留 / 结算"]
        SCHED["调度器<br/>**不存在**<br/>谁起跳谁落地已定 = engine"]:::planned
    end

    subgraph L4["L4 · 能力、授权与效应边界"]
        CMD["command.py 243<br/>前缀文法，纯函数"]
        TOOLS2["tools.py 541<br/>**静态注册表** 12 前缀"]
        ED["editing.py 267 · paths.py 256"]
        FROM["content_ref.py 311<br/>@from 只认工作区路径"]
        GR["grants.py 427<br/>显式 grant，默认拒绝"]
        PERM["permissions.py 166<br/>**占位**，恒放行"]
        SEC["secrets.py<br/>H5 机密带<br/>**零实现**"]:::planned
        APP["appcontainer.py 680<br/>OS 兜底，未接入"]
    end

    subgraph L5["L5 · 状态、版本与证据"]
        ST2["state.py 909<br/>快照 · CAS · 墓碑 · at"]
        PER2["persist.py 589<br/>对象库 + WAL"]
        PG["ledger_pg.py 1,047<br/>PG 台账 · SKIP LOCKED<br/>**没接进装配**"]
        GHG["git_history.py 490 · time_travel 173"]
        FAC["facts.py 276 · evidence 223"]
        TL2["timeline.py 161 · replay.py 434"]
    end

    L1["L1 · 工作契约：**空**<br/>Goal / Eval / Policy"]:::planned
    L2["L2 · Meta / Bootstrap：**空**"]:::planned

    SESS["session.py 1,647<br/>Kernel.submit 唯一入口<br/>（是内核，不是一层）"]
    REPO["git 仓 · 文件树"]

    WEB --> API
    DESK --> SRV
    SRV --> API --> IF
    IF --> ROWS
    TXT2 --> IF
    IF --> SESS
    IF --> TICK
    TICK --> SIG2
    SIG2 --> ENG2
    SESS --> GR
    SESS --> ACT
    SESS --> BUD
    SESS --> FAC
    SESS --> ST2
    SESS --> TOOLS2
    TOOLS2 --> PERM
    TOOLS2 --> CMD
    IF --> FROM
    IF --> ED
    ST2 --> PER2
    PER2 --> REPO
    PER2 --> TL2
    PG -.-> PER2
    GHG --> ST2
    FAC --> TL2

    classDef planned stroke-dasharray: 5 5,fill:#fafafa

    style SESS fill:#eef6ee
    style L1 fill:#fafafa
    style L2 fill:#fafafa
```

### 2.1 按层清点

| 层 | 现在有什么 | 缺什么（**只记"空"，不在这里裁决**） |
|---|---|---|
| **L0** 产品目的 | 只有 `01` 的文字 | H1–H6 没有一条被代码强制 |
| **L1** 工作契约 | **空** | Goal / Eval / Policy / IntentConfig 一个数据结构和一行代码都没有 |
| **L2** Meta / Bootstrap | **空** | `01 §6.6` 已定"后置" |
| **L3** 控制与协调 | `engine` / `pulse` / `tick` / `actions` / `budget` / `tasks` | **没有调度器**（已定由 engine 承担）§3；**没有待处理队列**（本轮新增，§3）§3；没有两层批 |
| **L4** 能力与效应 | `grants` / `command` / `tools` / `editing` / `paths` / `content_ref` / `permissions`（占位） | **执行类零工具**（`run_exec` 用户明说不存在）；`secrets.py` 零实现；`permissions` 无判据 |
| **L5** 状态与证据 | 12 个模块，最重的一层 | PG 台账**已写但没接进 `open_kernel`**；time travel 只有 commit/fork/undo，没有"重算" |
| **L6** 交互与接入 | `interface` / `rows` / `api` / `server` / `tui` / `cli` / `web` / `desktop` | **没有"等人裁决"的出口**（X-14）；**没有收件端**（§3） |
| **验证平面** | 只有 `tests/` | 设计期 Goal-Eval 校验、运行期证据核验都没有设施 |

---

## 3. 到达链：消息从 API 厂商回来

**这是本轮讨论的中心。** 讨论中出过一个定位错误并已更正，记在这里：

| 早先的说法 | 实际 | 后果 |
|---|---|---|
| 把 `monitor.py`（文件系统 RDCW 监听）当成这条链的监听器 | **它不是**——它监听的是"有人绕过接口改了文件" | 会把"主路径"和"事后感知"合成一个拍，重放对不上（§3 下表） |

**要注意的是这个错误本身**：`monitor.py` 的名字里没有"被动"两个字，它看起来就是"监听器"。
真正的到达链监听器**还不存在**，所以任何"已经接上了"的印象都来自把旁挂的东西当成了主路径。

用户 2026-11-01 说的是：

> **"比如从 api 厂商回来的消息，到达就是读写锁切换和指针进度落后，然后逐步处理，指令解析，传递等复杂逻辑。"**

于是"监听"这个词要拆成两个完全不同的东西：

| | 它回答什么 | 该由谁 | 现在是 |
|---|---|---|---|
| **到达** | "有新东西来了吗" | **入站那一段**（队列 / 收件箱） | **不存在** |
| **感知** | "有人绕过接口改了工作区吗" | `monitor.py`，被动监控（01 §6.2） | 有，**没接** |

**把这两件事归到一处是错的**：前者是**主路径**，后者是**兜底观测**。用一个 `watch()` 同时表达
"队列有消息"和"文件被改了"，会让"拍"的含义取决于谁先到，重放就对不上了。

```mermaid
sequenceDiagram
    autonumber
    participant V as API 厂商
    participant I as 外部接口（收件端）
    participant Q as 待处理队列
    participant E as engine
    participant S as pulse 中央处理
    participant K as Kernel.submit
    participant F as 工作区 / 台账

    V->>I: 一条消息到达
    Note over I: 到达 = 读写锁切换<br/>**不是业务逻辑**
    I->>Q: 落一条待处理（带来源与原文）
    Note over Q: 指针进度落后<br/>= 队列里有没取走的
    Q-->>E: watch() 取一条（**阻塞等到有**）
    E->>S: raise_(trigger, observation)
    alt 与上一次完全相同
        S-->>E: REPEATED —— **不写**
    else 变了但没活
        S-->>E: IDLE —— **不写**
    else 有活
        S->>F: 起跳 +1，定这一拍的基线
        S->>K: 干活：解析 → 授权 → 执行
        K->>F: 快照 / 事实 / 动作
        S->>F: 落地 +1
    end
    E->>E: 进入下一圈
```

### 3.1 "读写锁切换"和"指针进度落后"怎么落到代码

| 用户的说法 | 机制 | 依据 / 现状 |
|---|---|---|
| **读写锁切换** | `SELECT … FOR UPDATE SKIP LOCKED` | PG 官方的 queue-like table 用法：取件方锁住行，别的消费者**跳过**，不抢。`ledger_pg.py:647` 已经这么写了 |
| **指针进度落后** | `beat_seq()` 与"已处理到哪儿"的差 | `beat_seq()` **已有**；"已处理到哪儿"**由消费者自己记**，内核不维护（Cordis 的事件服务里也没有这一项） |
| **逐步处理** | engine 一圈取一条 | `engine.py` 已有，**没接上** |
| **指令解析、传递** | `command.py` → `tools.py` → `session.submit` | 全有 |

**租约还是长事务。** 行锁只在事务里有效，而"处理"横跨一拍。所以不能用长事务（跑得慢会撑爆连接），
要用 **租约**：取件时写 `lease_until`，处理完再提交，超时没提交就重投。**这个已经有了**——
`actions.Action.lease_until` / `lease_owner`，三态 pending/succeeded/failed，Temporal 语义。

### 3.2 但这台机器现在**不转**

```mermaid
flowchart LR
    A["serve.py:38<br/>KernelServer.start(dsn, paths, port, web_dir, allow_origins)"] --> B{"serve / watch 给了吗"}
    B -->|"都没给"| C["engine = None<br/>**HTTP 照常，拍一次都不跳**"]
    B -->|"两个都给"| D["build_engine → Engine<br/>线程 reassay-engine"]
    C -.->|"**现状**"| E["工作台能读写<br/>但没有一拍被记下"]
    D -.->|"**打算**"| F["常驻循环"]

    style C fill:#fafafa
    style E fill:#fafafa
```

`server.py:356` 的注释写得很准：**"没给 watch 就不起 engine——没有'变化从哪来'，转起来就是忙等"**。
所以现状是**诚实的**：它没有假装在转。但它也意味着**§3 的整条链一条都没跑过**。

---

## 4. 两条入口：读和写

```mermaid
flowchart LR
    subgraph 写["写"]
        W1["网页 / TUI 拼出<br/>write p &quot;正文&quot;"] --> W2["POST /v1/commands"]
        W2 --> W3["accept：解析 → 查表 → 看起跳"]
        W3 --> W4["submit：静态范围 → grant → 预算<br/>→ begin(pending) → 执行 → 事实"]
        W4 --> W5["CAS：旧值不符就 Superseded<br/>**不覆盖、不合并**"]
    end

    subgraph 读["读"]
        R1["GET /v1/view"] --> R2["Gateway.view() 装一帧"]
        R2 --> R3["ViewState · 只读帧"]
        R3 --> R4["前端只做字符串拼接<br/>**不回写状态**"]
    end

    subgraph 复原["复原"]
        X1["snapshots.jsonl<br/>每个快照带 at"] --> X2["按时间定位<br/>两个方向都能换算"]
        X1 --> X3["replay.py：重做一次改变的<br/>**最小指令**"]
    end

    W4 --> R2
```

**读这条线是干净的**：所有字段在服务端组装完，`ViewState` 是只读帧，前端不回写。
**写这条线的问题在 §4.1**。

### 4.1 `submit` 里塞了七件事

```mermaid
flowchart TB
    S1["① 静态校验<br/>能力存在？目标在工作区？"] -->|否| DENY
    S1 -->|是| S2{"② observes？"}
    S2 -->|是| OBS["只写 OBSERVATION"]
    S2 -->|否| S3{"③ 快照正确？"}
    S3 -->|否| DENY
    S3 -->|是| S4{"④ Grant"}
    S4 -->|Denied| DENY
    S4 -->|Grant| S5{"⑤ 计费？"}
    S5 --> S6["reserve"]
    S5 --> S7["⑥ begin(pending)"]
    S6 --> S7
    S7 --> S8["⑦ handler"]
    S8 -->|"失败"| AB["_abort()：**唯一一条失败出口**"]
    S8 -->|"成功"| OK["persist → succeed → EXECUTION → settle"]
    DENY --> OUT["Result"]
    AB --> OUT
    OK --> OUT

    style DENY fill:#fafafa
```

**七件事在一个 1,647 行的文件里**，任何一处改动都要读完整段。这是 §6 里我提的一条。

---

## 5. 事实核对：代码里到底有没有

**改这张图之前先看这个表。** 它把"画出来的"和"真的有的"对齐一遍。

| 图里的名字 | 在哪 | 有 | 备注 |
|---|---|---|---|
| `Engine` / `Signal` / `Observation` | `engine.py` / `pulse.py` | ✅ | 16 + 25 个用例；**`reassay.kernel.__init__` 没有 re-export 这两个** |
| `Tick` / `TickLog` | `tick.py` | ✅ | `beat` 只到 2，拍号是 `index` |
| 12 个前缀 | `tools.IMPLEMENTED` | ✅ | 静态常量，无运行时 `register()` |
| 墓碑 | `state.delete` / `restore_path` | ✅ | 看不见 + 锁住；`snapshot_id` 哈希**全表**，含墓碑 |
| `@from` | `content_ref.py` | ✅ | 只认工作区路径；`blob:` 与字面段**明确不做** |
| 按时间定位 | `state.at_time` / `first_at_or_after` | ✅ | `at` 进 JSON，**不进 `snapshot_id`** |
| **engine 常驻循环在跑** | `server.py` / `serve.py` | ❌ | **`serve` 与 `watch` 都没传，`engine is None`** |
| **外部接口收件端** | — | ❌ | 有服务端（`POST /v1/commands`），**没有"消息到达"的入口** |
| **待处理队列** | — | ❌ | 文件系统方案已弃（§6-1），PG 方案未写 |
| `SKIP LOCKED` 取件 | `ledger_pg.py:647` | ✅ | 但 `PgActionJournal` **没进 `open_kernel`**（`persist.py:543`） |
| 租约三态 | `actions.py` | ✅ | pending / succeeded / failed |
| PG 台账进装配 | `open_pg_kernel` | ❌ | 函数写了，**没有任何调用方** |
| `monitor.py` 接进拍 | — | ❌ | 471 行，**零调用方**（`tests/test_kernel_monitor.py` 6 个用例直测） |
| `secrets.py` | — | ❌ | H5 零实现 |
| `permissions.py` | — | ⚠️ | 占位，`IMPLEMENTED = False`，**零调用点** |
| `run_exec` | — | ❌ | 用户明说"并不实际存在" |
| L1 / L2 | — | ❌ | 空的 |
| "等人裁决"的出口（X-14） | — | ❌ | 拒绝只回到发起方 |

**规模**（2026-11-02 实测，`src` 下 41 个 `.py`）：

| 部分 | 文件 | 行数 |
|---|---|---|
| `src/reassay/kernel/` | 40 | 15,168 |
| `web/src/` | 12 | 3,521 |
| `desktop/src-tauri/src/` | 1 | 258 |
| `tests/` | 42（41 个 `test_*.py` + `conftest.py`） | 6,915 |
| **用例** | — | **614 passed / 11 skipped** |
| `mypy` | 41 文件 | 无错误 |

---

## 6. 变更待议清单

**这一节是给用户改的。** 每条都写成"图里现在是这样 → 我认为的问题 → 可选的改法"。**没有一条已经做。**

### 6-1 待处理队列用什么承载

- **图里**：`Q` 是虚线（不存在）。
- **问题**：我上一轮提过用**文件系统**做队列（消息 = 目录里的文件，到达 = 文件出现），
  用户否了。否得对：文件系统**没有原子"取一条"**，两个消费者会取到同一条，靠的就是我不该自己写的锁。
- **可选**：
  - **(a) PG 表 + `SKIP LOCKED` + 租约**：取件、超时重投都是现成的，`ledger_pg.py` 已经
    写好了 `FOR UPDATE SKIP LOCKED`。代价是**要 PG**，而 PG 现在没进装配。
  - **(b) 复用 `actions` 表**：不新开表，把"待处理消息"当成一种 pending 动作。代价是
    `actions` 现在的意思是"**发出去**而结果未知的动作"，塞进去会让这个词变成两个意思。
  - **(c) 单进程内存队列**：`queue.Queue`，最简单，与"一个应用一个 engine"的形态相符。
    代价是**重启即丢**，除非落盘——那就回到 (a)。

  **我的倾向是 (a)**：它不需要新机制，且 `SKIP LOCKED` 已经被 04 选定。但 (a) 有个前提条件
  先要做完：**把 `open_pg_kernel` 接进 `open_kernel`**，否则队列表建不起来。

### 6-2 `watch()` 挂在哪儿

- **图里**：`Q -.-> ENG`（虚线）。
- **问题**：`engine.py` 的契约是"`watch()` 是**取一个**，不是**看一眼**"——返回 `True` 却不消费，
  实测 0.2 秒堆 67 拍、115 行日志。所以 `watch()` 必须真的从队列里**取走**一条。
- **可选**：
  - **(a) 阻塞取件**：`watch()` = `queue.take(timeout=…)`，取到就 `True`，超时 `False`。
    **但**：`Engine._should_work()` 现在把 `False` 当"空转，统计 `idle`"，`while` 立刻再转一圈——
    **超时返回 `False` 会变成忙等**（0.2 秒几千圈）。要么 `watch()` 无限阻塞，
    要么 `Engine` 支持"阻塞式 `watch`"。
  - **(b) `watch()` 无限阻塞**：取不到就一直等，`Engine.run()` 停不下来——`stop()` 之后
    卡在 `watch()` 里，`shutdown()` 的 `join(timeout=5)` 会超时。

  **这是本轮最确定的一条缺陷**：现在的 `Engine` 契约只能配一个**非阻塞**的 `watch()`，
  而队列取件天然是**阻塞**的。§6-2 不是风格问题，是**接不上**。

### 6-3 `monitor.py` 放哪儿

- **图里**：单独挂在边上，`-.->` 到 `SIG`。
- **问题**：471 行、**零调用方**。它监听的是"有人绕过接口改了文件"，那是 01 §6.2 的被动监控，
  **不是**主路径。
- **可选**：(a) 保持旁挂，只做"事后感知"，不进拍；(b) 接进 `SIG` 当一个触发器来源，
  与队列来源**共用一个中央处理**（用户的"不论是指针还是读写锁变化"）；(c) 从图里去掉，承认它没被用。

  **我倾向 (b)**，因为用户原话"**不论是指针还是读写锁变化**，都算一次"——两种来源在监听器里
  **没有区别**。但这样 §6-2 的 `watch()` 就得同时等队列和文件事件，复杂度立刻上来。

### 6-4 `submit` 要不要拆

- **图里**：`session.py` 一个方框，`submit` 串七件事。
- **问题**：1,647 行；七件事里的任何一件改判据，都要读完整段。
- **可选**：(a) 不拆，先记着；(b) 按"校验 / 授权 / 动作 / 记账"拆成四个函数（**行为不变**）；
  (c) 拆成四个模块（**会动 import 图**，`persist` + `ledger_pg` 反向 import `session` 会变成环）。

  **我倾向 (b)**：零行为变化，能把 05 §5.4 那行"大文件"消掉一条。

### 6-5 `reassay.kernel.__init__` 没有 re-export `Engine` / `Signal`

- **问题**：这两样是**本轮的主角**，但 `__init__.py` 里查不到（我 grep 过，零命中）。
  测试都是 `from reassay.kernel.engine import Engine` 这么直接拿的。
- **可选**：(a) 补上 re-export；(b) 不补——它们是"装配时由 `server` 拉起的东西"，不是内核用户该碰的。

  **我倾向 (a)**，理由：`__init__.py` 已经 re-export 了 28 个模块，**唯独漏了这一轮的增量**。

### 6-6 这条链上"谁来起跳"其实还没定死

- **图里**：engine 一圈取一条。
- **问题**：01 §6.1 的表里，第 1 格（**监听器，内核外**）和第 4 格（落地后"监听器进入下一轮"）
  都写着"内核外"。但 `engine.py` 是**应用自己**起的线程，**在核外但不在"监听器"里**。
- **可选**：(a) 认为 engine **就是**那个"内核外监听器"（它的 `watch()` 才是真监听）；
  (b) 认为 engine 是**第四个东西**（应用常驻循环），监听器在它前面。

  这条会决定 §3 那张时序图里 `Q --> E` 是"推"还是"拉"。**现在是"拉"（`watch()` 取），
  用户说的"监听信号"更像"推"。** 我不敢替用户定，列在这里。

---

## 7. 缺口自述

**这份文档自己可能错在哪**：我把"该长什么样"画成图，而**"该长什么样"是用户的判断，不是我的**。
所以 §1–§4 的**实线部分**是代码事实（§5 逐条核过），**虚线部分全是我的提案**，一条都没被确认。

**这份文档没画的**：

- `tests/` 的测试文件（不是运行时结构，只在 §5 数了规模）；
- `research/` 下的参考库和 `docs/` 里的 HTML 原型（不是可执行部件）；
- `web/src/preview/`（mock，不发请求，不属于主路径）；
- `docs/A.md`（外部设计对照，只读）。

**已知的错位**（我认为是问题、但没在上面的清单里逐条展开）：

- **L1 和 L2 是空的**，而它们承接的是 Goal / Eval / Policy——`01 §6.6` 说后置，但"后置"不是"不需要"。
- **H5 / H6 / X-14 三条纪律没有任何判定点**（05 §5.3 也记着）。
- **`snapshot_id` 哈希全表（含墓碑）**：所以一次删除会改变快照 id，哪怕内容没变。
  这是墓碑落地时定的，有 23 个用例守着，**不改**——只记一笔。

---

## 8. 图本身怎么验证的

**本文 6 个 Mermaid 块全部用真实的 Mermaid 11 解析器跑过**（`mermaid.parse`，jsdom 环境），
不是靠肉眼数括号。方法是：`npm install mermaid@11 jsdom` 到仓库外的临时目录，
脚本读本文、抽 ` ```mermaid ` 块、逐块 `await mermaid.parse()` 并打印结果。**脚本不进仓库。**

解析器只保证"画得出来"，**不保证"画得对"**——对不对由 §5 的事实核对负责，
最终由用户改。改图之后请重跑一遍再提交：这张图以后会被当成"设计"引用，
**一个渲染不出来的图比没有图更糟**。
