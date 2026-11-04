# Reassay 模块地图

**更新：** 2026-11-04（剔除无消费方模块之后的现状；§1 规模表仍是 2026-11-03 的数）
**状态：** 现状记录。**只描述代码现在是什么样，不承诺它应该是什么样。**
**目的：** 把散在 33 个 Python 文件、12 个 TypeScript 文件里的职责画成图，让"这一段属于哪一层、和谁耦合、缺什么"能一眼看到。

> **维护边界：** 判据在 [01-requirements.md](01-requirements.md)，层级职责在 [02-architecture.md](02-architecture.md)，机制选型在 [04-design.md](04-design.md)，kernel 实现记录在 [03-kernel.md](03-kernel.md)。**本文不写判据、不选机制**；它只回答一个问题：**代码长什么样。**
> 目录重排**尚未发生**：本文 §5 的清单是候选，等人类拍板。当天已按"零行为变化"删掉了几处重复（§5.4 / §5.5 标了"已处理"）。

---

## 0. 怎么读这份文档

| 我想知道 | 看 |
|---|---|
| 整个系统现在有几个包、谁在给谁供数据 | §1 总览 |
| 每个模块属于哪一层、有多少行 | §2 代码模块图 |
| 谁 import 谁（真实依赖，不是设计意图） | §3 依赖与调用链 |
| **每个模块内部是怎么实现的** | §4 模块内部实现（逐个模块） |
| 哪里散、哪里重、哪里该拆 | §5 散装清单 |
| 以后代码搬家了，哪些地方会过期 | §7 本图的自检 |

**图的读法**：实线 = 有依赖；虚线 = 只是语义引用或需要同时打开。§3.1 那张依赖图**严格按 import 抽**，其余图按语义画。方框里的数字是该文件行数（`git ls-files` + `Measure-Object -Line` 口径，只数 `src` / `web/src` / `tests` / `desktop/` / `scripts`）。

**这份文档怎么验证的**：当初的 24 个 Mermaid 块都用真实的 Mermaid 11 解析器跑过（`mermaid.parse`），并逐个渲染成图检查过布局——**不是靠肉眼数括号**。2026-10-30 删掉原型与四个模块后剩 **19 个块**，改动过的块（§1、§2、§3.1、§4.6、§5 相关的）按同样方法重跑过；没有重跑的只改了文字。检查脚本不留在仓库里，方法见 §7。

---

## 1. 总览：一个仓库，三个执行体，**一套内核**

```mermaid
flowchart TB
    subgraph HUMAN["人"]
        H1[人 / 浏览器]
    end

    subgraph SHELL["桌面壳 desktop/ · Rust 258 行"]
        TAURI["Electron 窗口<br/>单实例锁<br/>拉起子进程 → 等 server.json"]
    end

    subgraph WEB["前端 web/src/ · TS 3,521 行 · esbuild 无框架"]
        direction LR
        APP["真实工作台 /<br/>main.ts 417 · panel.ts 207 · render.ts 242<br/>command.ts 12 · api.ts 100 · types.ts · diff.ts 71"]
        PVR["预览骨架 /preview<br/>store 425 · render 811<br/>types 225 · fixtures 800 · main 387<br/>mock，不发请求"]
    end

    subgraph PY["Python src/reassay/ · 9,809 行（2026-09 口径）· mypy strict"]
        K["kernel/ · **唯一的路径**<br/>指令文本 → 授权 → 执行 → 记录<br/>+ fork / backtest 闭环"]
    end

    subgraph STORE["状态与外部世界"]
        S1["&lt;state&gt;/ 状态目录（SQLite + JSONL）<br/>objects · snapshots.jsonl<br/>facts.jsonl · actions.jsonl<br/>tasks.jsonl · grants.jsonl · ticks.jsonl"]
        S3["git 仓 repo/（dulwich）<br/>commit 链 · worktree"]
        S4["OS<br/>AppContainer · USN · RDCW"]
    end

    H1 --> TAURI
    H1 --> APP
    H1 --> PVR
    TAURI -->|"localhost HTTP + token"| APP
    APP -->|"/v1/commands · /v1/backtests"| K
    K --> S1
    K --> S3
    K --> S4
```

**三个执行体**：桌面壳（只管拉窗口）、HTTP 服务（`kernel/server.py`）、内核（`kernel/session.py`）。
**2026-10-30 起只有一套内核**：`metronome` / `record` / `io_gate` 那一套原型连同它的测试一起删掉了
（原型里唯一的独有能力——tick 语义——已经在 `kernel/tick.py` 里）。在这里记一笔是因为**删掉的
东西不该从图里悄悄消失**：它们在 `fd0cfa9` 之前一直存在，读旧文档的人需要知道去哪了。

**规模对照**（行数含 docstring，这个仓库 docstring 占比很高，不能当逻辑量读）：

| 部分 | 文件 | 行数 |
|---|---|---|
| `src/reassay/kernel/` | 61 | 16,356 |
| `src/reassay/` 其余 | 1（空包 `__init__.py`） | 15 |
| `web/src/` | 23（每张脸一个目录 + 共享 chrome/api/types/diff） | 8,688 |
| `desktop/main.mjs` | 1 | ~200 |
| `scripts/` | 2 sh + 1 cmd + README | 234 |
| `tests/` | **58**（57 个 `test_*.py` + `conftest.py`） | **14,358**（**893 个用例：892 passed、1 skipped**） |

**2026-11-04 实测**（`src/reassay` 共 **60 个 .py / 19,101 行**）：
剔除了 6 个无消费方模块后，`src` 从 66 个文件降到 60 个；测试文件从 61 个降到 58 个，
用例数 **893**（跳过的那 1 个是 Windows 之外才跑的东西；原来跳过的 11 个里有 10 个是
PostgreSQL 测试，随 `ledger_pg` 一起删掉了）。

（2026-11-03 复核：上面这组数是当天的；更早那张 32 文件/9,794 行的表是 2026-10-30 的。
**2026-11-04 起这批数字全部失效**：删了 6 个模块（`attestation` / `bundle` / `monitor` / `refs` /
`time_travel` / `ledger_pg`）、加了 `fork.py` / `backtest.py` / `emitter.py` / `repos.py`，
这一轮没有重量；§3.4 的测试行数只重测了新模块的几行。）

| 删除前后 | Python 文件 | 行数 | 用例 |
|---|---|---|---|
| 删之前（`e46ef64`） | 44 | 12,276 | 759 |
| 删之后（`fd0cfa9`） | 33 | 9,809 | 317 |

---

## 2. 代码模块图：按 02 的层级摆放现有文件

图里的层号（L0–L6）来自 [02-architecture.md §3](02-architecture.md)，**但没有任何一个模块是"按层建的"**——层是事后贴上去的标签。这张图的价值在于：**你能直接看到哪些层是空的**。

> **2026-11-04：剔除无消费方模块（attestation / bundle / monitor / refs / time_travel / ledger_pg）**
> 同一天加了四个有消费方的：`fork.py`、`backtest.py`、`emitter.py`、`repos.py`。
> PostgreSQL 后端随 `ledger_pg.py` 一起消失——它没有别的实现，所以**存储现在只有 SQLite + git**。

```mermaid
flowchart TB
    subgraph ENTRY2["入口"]
        WEBAPP["web/ 真实工作台"]
        DESK["desktop/ Electron 壳"]
    end

    subgraph L6["L6 交互与接入"]
        IF["interface.py 582<br/>Instruction 线上契约<br/>Gateway 唯一门面"]
        ROWS["rows.py 239<br/>ViewState 与行的形状<br/>+ 线上 JSON 编码"]
        API["api.py 257<br/>路由表 dispatch()<br/>无 socket、无鉴权"]
        SRV["server.py 329<br/>传输壳：token · Host/Origin<br/>静态文件 · server.json"]
        SERVE["serve.py 49<br/>命令行入口"]
        CLI["cli.py 107"]
    end

    subgraph L4["L4 能力、授权与效应边界"]
        GR["grants.py 370<br/>Capability·Grant·GrantLedger"]
        CMD["command.py 154<br/>指令文本解析（纯函数）"]
        TOOLS["tools/ · 2026-11-03<br/>**一个前缀一个文件**（fixed/ + append/）<br/>写工具**自带 inverse()**，注册期强制"]
        CMDS["commands.py · 2026-11-03<br/>**forward / reverse 两张表**<br/>撤销 = 逆序重放逆指令"]
        EDIT["editing.py 340<br/>string replace / insert / line offset<br/>+ CRLF→LF 归一（06 §3）"]
        PATHS["paths.py · 2026-10-30<br/>目录是**投影**：list_dir / stat_path<br/>（06 §3.6）"]
        PERM["permissions.py · 2026-10-30<br/>读 / 写 / 执行 **三类占位**<br/>IMPLEMENTED=False，恒放行"]
        FROM["content_ref.py 249 · 2026-10-30<br/>**@from**：正文按段取<br/>只认工作区路径（06 §4）"]
        SEC["secrets.py · 未实现<br/>H5 的机密范围<br/>（挡的是所有读入口）"]
        ACC["access.py · 2026-11-03<br/>**token → subject**<br/>摘要入库，明文一次"]
        APR["approvals.py · 2026-11-03<br/>**待批准队列**<br/>三个事件，状态靠投影"]
        SRCH["search.py · 2026-11-03<br/>**全库检索**<br/>索引=可丢弃缓存"]
        APP["appcontainer.py<br/>OS 兜底（未接入）"]
    end

    subgraph L3["L3 控制与协调"]
        SES["session.py<br/>Kernel.submit 唯一入口"]
        ACT["actions.py<br/>pending 三态·租约"]
        BUD["budget.py"]
        TASK["tasks.py<br/>task 只是 execution 索引"]
        TICK["tick.py<br/>起跳 / 落地"]
    end

    subgraph L5["L5 状态、版本与证据"]
        ST["state.py<br/>快照·CAS·diff"]
        OBJ["objects.py"]
        PER["persist.py<br/>文件后端（SQLite + JSONL）"]
        GHG["git_history.py"]
        FAC["facts.py"]
        EVI["evidence.py"]
        TRC["trace.py"]
        TL["timeline.py"]
        FK["fork.py · 2026-11-04<br/>manifest fork：引用父线，不复制<br/>自己的拍，**从不碰父线（H7）**"]
    end

    subgraph L6B["L6 闭环驱动 + 仓库选择（2026-11-04）"]
        BT["backtest.py<br/>快照 → fork → 换工具 → 重跑 → diff → 归因<br/>Mode（replay / explore）· NotReproducible"]
        EM["emitter.py<br/>虚拟事件发射器<br/>起点 0 + 相对增量 · 轴 TICK/TIME/SIGNAL"]
        REPO["repos.py<br/>仓库登记：选仓库、选时间窗<br/>（切仓库只换一个指针）"]
    end

    L1["L1 工作契约：空（contracts.py 已删）"]:::empty
    L2["L2 Meta / Bootstrap：空"]:::empty

    WEBAPP -->|HTTP| SRV
    DESK -->|拉起进程| SERVE
    SERVE --> SRV
    SRV --> API
    API --> IF
    API --> ROWS
    IF --> ROWS
    IF --> CMD
    IF --> TICK
    CLI --> TL
    IF --> SES
    IF --> GHG
    IF --> TASK
    IF --> TL
    SES --> GR
    SES --> ACT
    SES --> BUD
    SES --> FAC
    SES --> EVI
    SES --> ST
    SES --> PATHS
    TOOLS --> PERM
    TICK --> ROWS
    PER --> SES
    GHG --> ST
    TL --> PER
    EVI --> OBJ
    FK --> OBJ
    FK --> ST
    BT --> FK
    BT --> EM
    BT --> SES
    BT --> IF
    BT --> TL
    API --> BT
    API --> REPO

    classDef empty stroke-dasharray: 5 5,fill:#fafafa
```

**2026-10-30 删掉的东西留在图外，记在这段话里**：`policy.py`（448 行，L4 的判定引擎）、
`replay.py`（284）、`contracts.py`（206，L1 唯一的内容）、`query.py`（159），以及整个原型
（`metronome` / `record` / `io_gate` / `types` / `runners` / `sandbox` / `judgment`）。
**L1 因此又空了**——这不是进步，是承认它还没做。H5 / H6 / X-14 依旧没有任何代码在强制。

**2026-11-04 删掉的六个也记在这里**：`attestation.py` / `bundle.py`（L5 的证据链尾段）、
`monitor.py` / `refs.py`（L4 的 OS 直连）、`time_travel.py`（L5 的编排）、
`ledger_pg.py`（L5 的 PG 后端）。理由逐条写在 §4.9 / §4.11 / §4.5。
**`fork.py` 不是"又做了一遍 fork"**：`git_history.GitHistory.fork()` 之后改名为
`Gateway.export()`（§4.2）——它是 git worktree 铺文件，是**导出**；`fork` 现在只指
`fork.py` 的 manifest fork，唯一入口是 `POST /v1/backtests`。

### 2.1 按层清点

> **2026-11-04：剔除无消费方模块（attestation / bundle / monitor / refs / time_travel / ledger_pg）**

| 层 | 现有模块 | 缺口（只记"空"，不在这里裁决） |
|---|---|---|
| **L0** 产品目的 | 无代码（只有 `01` 的文字） | 不变量 H1–H6 没有任何一个被代码强制；见 §5.3 |
| **L1** 工作契约 | **空** | Goal / Eval / Policy / IntentConfig 的数据结构也删了；01 §6.6 定的是"地基完成后才做" |
| **L2** Meta / Bootstrap | **空** | `01 §6.6` 已定"后置" |
| **L3** 控制与协调 | `session.py`（`submit` 一趟走完）、`actions.py`、`budget.py`、`tasks.py`、`tick.py`、`pulse.py`、`engine.py`、`changes.py` | **没有调度器**：心跳由 `pulse`/`engine` 驱动，`changes.ChangeSource` 只是"看一次取一次"的信号源；没有两层批；没有并发仲裁 |
| **L4** 能力与效应 | 在跑的：`grants.py`（含 `GrantLog`：授权 + 撤销两个只追加文件）、`access.py`（**令牌换 subject**）、`approvals.py`（**待批准队列**）、`search.py`（**全库检索**，SQLite FTS5）、`command.py`、`tools/`（一个前缀一个文件，写工具自带 `inverse()`）、`commands.py`（**forward / reverse 两张表**，撤销依据）、`rollback.py`（逆序重放）、`editing.py`、`paths.py`、`replay.py`、`content_ref.py`、`permissions.py`、`secrets.py`、`appcontainer.py` | 三类权限**已分文件**；**执行类一个工具都没有**——`run_exec` 用户说了不实际存在（06 §1）；**逆元已接进 `submit`**，回滚 = 逆序重放逆指令（09 已有一键 API：`/v1/rollback`）；**身份与授权管理已接**（2026-11-03）：`human:` 才能发/撤，模型不能；**待批准队列已接**：未授权开单、人批、原样恢复一次；**检索已接**（U-3）；**重建已接**（P0-3）：写只进 forward 表，打开时从最后一个快照重放 |
| **L5** 状态与证据 | `state.py`、`objects.py`、`persist.py`（**唯一的后端：SQLite + JSONL**）、`git_history.py`、`facts.py`、`evidence.py`、`trace.py`、`timeline.py`、`fork.py`（2026-11-04） | time travel **没有模块了**（`time_travel.py` 已删）：commit 走 `Gateway.checkpoint`，`undo` 只剩 `workspace.rewind_to`；"重算"分支由 `backtest.py` 以 fork 形式承接，不再是 time travel 的一个动作 |
| **L6** 交互与接入 | `interface.py`、`rows.py`、`api.py`、`server.py`、`serve.py`、`cli.py`、`web/`、`desktop/`；**闭环驱动**：`backtest.py`（`Mode` / `NotReproducible`）、`emitter.py`；**仓库选择**：`repos.py` | 没有"等人裁决"的呈现路径（X-14）；**产品面只有 `web/`**；`backtest` 属 L6 是**位置判定不是职责判定**：它是唯一把五步串成闭环的地方，`POST /v1/backtests` 是它唯一入口 |
| **验证平面** | 没有模块；只有 `tests/` | 设计期 Goal-Eval 校验、运行期证据核验都还没有设施 |

---

## 3. 依赖与调用链

### 3.1 真实 import 图（只画 `src/reassay/kernel/`）

这张图是**用 grep 抽出来的实际 import**，不是设计意图。方框内标明"被谁依赖"。

> **2026-11-04：剔除无消费方模块（attestation / bundle / monitor / refs / time_travel / ledger_pg）**
> 图里同时补进 `fork` / `backtest` / `emitter` / `repos` 的真实 import。
> 注意 `backtest → interface` **又是一条环**：`interface` 不认识 `backtest`，但 `backtest` 拿
> `Gateway` 当执行面——所以 `backtest` 只能在 `interface` 之下、在 `session` 之上。

```mermaid
flowchart LR
    subgraph LEAF["叶子：不 import 包内任何模块"]
        TRC["trace"] 
        OBJ["objects"]
        ACT["actions"]
        BUD["budget"]
        FAC["facts"]
        EM["emitter"]
        REPO["repos"]
        APP["appcontainer"]
        TASK["tasks"]
        TICK["tick"]
    end

    subgraph MID["中层"]
        ST["state"]
        GR["grants"]
        EVI["evidence"]
        GHG["git_history"]
        FK["fork"]
        TTL["timeline"]
        PER["persist"]
        CMD2["command"]
        CMDS["commands"]
    end

    subgraph TOP["上层：被外部直接调用"]
        SES["session"]
        BT["backtest"]
        IF["interface"]
        ROWS["rows"]
        API["api"]
        SRV["server"]
        SERVE["serve"]
        CLI["cli"]
    end

    OBJ --> ST
    OBJ --> FK
    ST --> GR
    ST --> GHG
    ST --> TTL
    ST --> PER
    ST --> FK
    ST --> SES
    OBJ --> EVI
    GR --> SES
    ACT --> SES
    BUD --> SES
    FAC --> SES
    EVI --> SES
    TRC --> SES
    ACT --> PER
    BUD --> PER
    FAC --> PER
    EVI --> PER
    SES --> PER
    FAC --> TTL
    ACT --> TTL
    PER --> TTL
    PER --> FK
    GHG --> IF
    GR --> IF
    SES --> IF
    TASK --> IF
    TTL --> IF
    TRC --> IF
    PER --> IF
    SES --> ROWS
    TASK --> ROWS
    TICK --> ROWS
    ROWS --> IF
    TICK --> IF
    IF --> API
    ROWS --> API
    API --> SRV
    ACC --> SRV
    APR --> SES
    SRCH --> IF
    SRV --> SERVE
    TTL --> CLI
    CMD2 --> BT
    CMDS --> BT
    EM --> BT
    FK --> BT
    GR --> BT
    IF --> BT
    PER --> BT
    SES --> BT
    TTL --> BT
    TASK --> BT
    TICK --> BT
    API --> BT
    API --> REPO
    classDef leaf fill:#f7f7f7
    class LEAF leaf
```

**四条要读出来的事实**：

1. **`session.py` 是扇入中心**，而它又被 `persist` 反向 import（`from .session import Kernel`）。**这是一个环**：`session → facts / actions / state`，`persist → session`。（`ledger_pg` 曾经是第二个反向 import 它的模块，2026-11-04 随该文件一起没了。）
2. **`rows.py` 是 2026-10-30 新增的中间层**：行的形状与 `to_json` 从 `interface` 搬了出来，于是 `api` 与网页 **不依赖 `Gateway` 的实现**——它们只要行。
3. **`api.py` 与 `server.py` 分开之后**，`dispatch()` 可以脱离 socket 单独调用；`serve.py` 只依赖 `server`，`python -m reassay.kernel.server` 由 `kernel/__main__.py` 转给 `serve.main`。
4. **`command.py` 现在只依赖标准库**（叶子）。这是删掉 `to_instruction()` 换来的：它以前要靠延迟导入 `Instruction` 才能不形成环，现在根本不需要认识它。
5. **（2026-11-04 追加）`backtest.py` 几乎 import 了整个下层**：`command` / `commands` / `emitter` / `fork` / `grants` / `interface` / `persist` / `session` / `state` / `tasks` / `tick` / `timeline` —— 12 个。**这不是失控，这是"闭环的唯一实现处"的定义**：它之所以能说"这五步走得通"，是因为它把五步各自的模块都摆在一起。反过来说，**任何一步改了形状，这里都会红**。

### 3.2 一条指令的完整调用链（`/v1/commands`）

```mermaid
sequenceDiagram
    autonumber
    participant U as 浏览器
    participant W as web/main.ts
    participant S as api.Api.dispatch
    participant H as server._Handler
    participant G as interface.Gateway
    participant T as tasks.TaskLog
    participant K as session.Kernel
    participant A as actions.ActionJournal
    participant L as grants.GrantLedger
    participant B as budget.BudgetLedger
    participant X as 处理器 read/write
    participant F as facts.FactLog
    participant P as persist.WAL

    U->>W: 填 target + 内容，点提交
    W->>W: command.ts 拼出 `write <path> "<content>"`（**唯一输出**）
    W->>H: POST /v1/commands {user_id, command}
    H->>H: _authorized() / _host_allowed() / _read_body()
    H->>S: dispatch(POST, /v1/commands, body)
    S->>G: accept(text, user_id)
    G->>G: parse_command → command_arguments（语法/前缀表）
    G->>G: _pin()：有打开的拍就用**拍初快照**做基线
    G->>K: submit(Request{pin})
    G->>G: execution_id = exec_<hex>（授权之前就生成）
    G->>T: task(task_id)（task 只是索引）
    K->>K: registry.get / contains / permits（静态范围）
    alt 观察类能力
        K->>F: append OBSERVATION
    else 变更类能力
        K->>K: 检查 request.snapshot 必填且等于当前（X-5）
        K->>L: authorize(subject, capability, path, cost, now)
        L-->>K: Grant 或 Denied
        K->>B: reserve(quote)
        K->>A: begin(pending)
        K->>F: append AUTHORIZATION
        K->>X: handler(HandlerContext)
        X-->>K: HandlerResult 或 StaleSnapshot / Superseded
        opt 处理器抛异常
            K->>K: _abort()：失败事实 + fail + 退预扣（**只有这一条路**）
        end
        K->>P: persist_snapshot（快照先进 WAL）
        K->>A: succeed()
        K->>F: append EXECUTION（不写"成功"）
        K->>B: settle()
    end
    K-->>G: Result
    G->>T: record(execution，含原始指令文本)
    G->>G: 有打开的拍就 note 一条 instruction
    G-->>S: Result
    S-->>H: Response → JSON
    H-->>W: 200 + Result
    W->>W: renderPanel()
```

**这说明了两件事**：授权确实在动作之前（H2 成立）；执行与"成功"是两条事实（H3 成立）。**但有两处要看清**：

- `execution_id` 在授权之前生成，`denied` 也记一条 execution——**这是对的**（挂起与拒绝都留痕）。
- **denied 的结果只回到发起方**，没有"报给人"的出口（X-14）。拒绝在数据里看得见，在流程里没有去向。

### 3.3 一次读取的调用链（`/v1/view`）

```mermaid
flowchart LR
    V["GET /v1/view?facts=N"] --> GV["Gateway.view(fact_limit)"]
    GV --> WS["kernel.workspace.history()"]
    GV --> JA["kernel.journal.pending()"]
    GV --> FL["kernel.facts.entries() 取尾 N 条"]
    GV --> TL2["TaskLog.tasks() / executions()"]
    WS --> VS["ViewState<br/>current · paths · snapshots<br/>pending · facts · tasks · executions"]
    JA --> VS
    FL --> VS
    TL2 --> VS
    VS --> J["to_json()"]
    J --> R["web/render.ts<br/>renderSnapshots / renderContent<br/>renderTasksTab"]
```

`ViewState` 是**只读帧**：所有字段都在服务端组装完，前端只负责字符串拼接。这条线是干净的，没有前端状态回写。

### 3.4 测试归属

**2026-10-30 之前这里有 60 个测试文件、一半行数压在原型上；删干净之后只剩 30 个，全部对着在跑的代码。**
同日随注册表落地又长到 **37 个**（`test_kernel_tools` / `_editing` / `_paths` / `_paths_tools` /
`_permissions` / `_replay` / `_content_ref`）。

> **2026-11-04：剔除无消费方模块（attestation / bundle / monitor / refs / time_travel / ledger_pg）**
> 下表的五行随测试文件一起删掉：`test_kernel_attestation` / `test_kernel_bundle` /
> `test_kernel_refs` / `test_kernel_time_travel` / `test_kernel_pg`。**行数不补**：这一轮没重测。

| 被测对象 | 测试文件 | 行数 |
|---|---|---|
| `kernel/session.py` | `test_kernel_session` `test_kernel_conflict_feedback` | 459 + 102 |
| `kernel/interface.py` / `rows.py` | `test_kernel_interface` | 171 |
| `kernel/api.py` / `server.py` / `serve.py` | `test_kernel_server` `test_kernel_tick_server` | 499 + 120 |
| `kernel/command.py` / `tick.py` | `test_kernel_command` `test_kernel_tick` | 143 + 150 |
| `kernel/tools/`（注册表，一个前缀一个文件） | `test_kernel_tools` `test_kernel_inverse`（逆元往返、逐字节） | 234 + 297 |
| `kernel/commands.py`（forward / reverse 两张表） | `test_kernel_commands` | 297 |
| `kernel/rollback.py`（回滚引擎 + API） | `test_kernel_rollback` | 268 |
| `kernel/editing.py` | `test_kernel_editing` | 239 |
| `kernel/paths.py` | `test_kernel_paths`（纯函数）`test_kernel_paths_tools`（经内核） | 115 + 353 |
| `kernel/content_ref.py`（`@from`） | `test_kernel_content_ref` | 296 |
| `kernel/replay.py`（最小重放） | `test_kernel_replay` | 210 |
| `kernel/permissions.py`（占位） | `test_kernel_permissions` | 78 |
| `kernel/persist.py` / `git` | `test_kernel_persist` `test_kernel_git` `test_kernel_commit` `test_kernel_checkpoint` | 354 + 153 + 129 + 61 |
| `kernel/state.py` / `objects.py` | `test_kernel_state` `test_kernel_objects` | 192 + 42 |
| `kernel/grants.py` / `budget.py` / `actions.py` | `test_kernel_grants` `test_kernel_budget` `test_kernel_actions` | 239 + 75 + 135 |
| `kernel/facts.py` / `evidence.py` | `test_kernel_facts` `test_kernel_evidence` | 76 + 97 |
| **`kernel/fork.py`**（2026-11-04） | `test_kernel_fork_branches` | 198 |
| **`kernel/backtest.py`**（2026-11-04） | `test_kernel_backtest` `_backtest_modes` `_backtest_branches` `_backtest_api` | 463 + 281 + 150 + 183 |
| **`kernel/emitter.py`**（2026-11-04） | `test_kernel_emitter` `_emitter_mapping` `_emitter_wire` | 149 + 219 + 160 |
| **`kernel/repos.py`**（2026-11-04） | `test_kernel_repos` | 194 |
| 跨模块的静态约束 | `test_module_boundaries` | 80 |

**没有"测了但没人用"的测试了**——这是删除那一轮最大的直接收益：以前约 4,164 行测试在守一个
不被复用的原型。

---

## 4. 模块内部实现

每个模块一张图：左列是输入与入口，中间是内部构造，右列是输出与副作用。**图只画代码里真的存在的东西。**

> 2026-10-30 的两处变化已经落进下面的图：`submit` 的**三条失败路径收成了一条 `_abort()`**（4.1），
> `interface` 的**行与 `to_json` 搬去了 `rows.py`**（4.2）。契约里还没写的那个模块
> （`secrets`）**不进 §4**——§4 只画在跑的东西，它的位置见 §5.6。

### 4.1 `kernel/session.py` — `Kernel.submit`

**1428 行**里只有 12 个公开方法，`submit` 一个方法串起七件事——图里就是这七件事的顺序，
**每次拒绝都走同一条 `_deny` 出口，每次处理器失败都走同一条 `_abort()` 出口**。

**2026-10-30 加的一件事**：正文引用（`@from`）在**授权之前**落定
（`_resolve_content_meta`，06 §4.2）。取不到就 `_deny`，连 `journal.begin` 都不做——
账上不留一条"动作曾经开始"，否则"什么都没发生"与"账里有它"就对不上了。

```mermaid
flowchart TB
    REQ["Request<br/>capability · target · snapshot<br/>quote · idempotency_key · trace"] --> S1

    S1{"① 静态校验<br/>能力存在？目标在工作区？<br/>在能力范围内？"}
    S1 -->|否| DENY
    S1 -->|是| S2{"② capability.observes？"}

    S2 -->|是| OBS["_observe()<br/>只写 OBSERVATION，不做动作"]
    S2 -->|否| S3{"③ mutates 且快照正确？<br/>必填 + 等于当前"}

    S3 -->|否| DENY
    S3 -->|是| S4{"④ GrantLedger.authorize"}
    S4 -->|Denied| DENY

    S4 -->|Grant| S5{"⑤ 计费？"}
    S5 -->|是| S6["BudgetLedger.reserve<br/>无预算 → UNPRICED<br/>超额 → BUDGET_EXCEEDED"]
    S5 -->|否| S7
    S6 --> S7["⑥ ActionJournal.begin(pending)<br/>重复 id → DUPLICATE_ACTION"]
    S7 --> S8["facts.append(AUTHORIZATION)"]
    S8 --> S9{"handler(HandlerContext)"}

    S9 -->|"StaleSnapshot / Superseded"| F1["_abort()：journal.fail + FAILURE 事实<br/>**带 ConflictFeedback** → DENIED"]
    S9 -->|"OutOfScope / UnknownPath / 其他异常"| F2["_abort()：journal.fail + FAILURE 事实<br/>无 feedback → FAILED"]

    S9 -->|"HandlerResult"| S10{"⑦ persist_snapshot<br/>快照先进 WAL"}
    S10 -->|写不进| F3["SnapshotPersistFailed<br/>不重试，先对账"]
    S10 -->|写进| S11["journal.succeed"]
    S11 --> S12["facts.append(EXECUTION)<br/>不写「成功」"]
    S12 --> S13{"_settle 预算<br/>超报价？"}
    S13 -->|超报价| F4["再记一条 FAILURE 事实<br/>→ FAILED"]
    S13 -->|正常| OK["Result(OK)"]

    DENY["_deny(...)<br/>denial / feedback / refusal"]
    DENY --> OUT["Result<br/>status · snapshot · action_id<br/>grant_id · refusal · feedback · data"]
    F1 --> OUT
    F2 --> OUT
    OK --> OUT
    F4 --> OUT
```

**内部构造**：

| 成员 | 作用 | 备注 |
|---|---|---|
| `_registry: CapabilityRegistry` | 能力登记 | **只登记 `read` / `write` 两项，硬编码在 `__init__`**，然后 `finalize()` |
| `_ledger: GrantLedger` | 授权账 | 从 `grants.jsonl` 装入，默认拒绝 |
| `_journal: ActionJournal` | 动作三态 | 内存版或 `PersistentActionJournal` |
| `_facts: FactLog` | 追加式事实链 | 内存版或 `PersistentFactLog` |
| `_budget: BudgetLedger \| None` | 预算 | **可以没有**——没有预算时计费调用直接拒 |
| `_handlers: dict[(name, version), Handler]` | 处理器表 | 只有 `(read,1)` `(write,1)` |
| `_persist_snapshot` | WAL 钩子 | 由 `persist.open_kernel` 注入 |

**这一层的三个问题**（只记录，不在这里修）：

- `submit` 一个函数里七个阶段，任何一处改动都要读完整 360 行；
- 处理器表与注册表**两处登记**（`Capability` 一处、`_handlers` 一处），可以不一致；
- **没有任何判定策略**：授权只校验已经发出的 grant（`GrantLedger` 的直白规则链）。
  曾经有一台 Cedar 形状引擎（`policy.py`），从没接进来，已删（§4.12）。

---

### 4.2 `kernel/interface.py` + `rows.py` — 装配与行（2026-10-30 拆开）

**`interface.py` 只做装配**；行的形状与 `to_json` 在 **`rows.py`**。
（方框里的行数是 2026-11-03 的口径，此后又长高过；这一轮没有重量。）

```mermaid
flowchart LR
    subgraph IF2["interface.py · 装配"]
        I1["Instruction<br/>from_json / to_json（严格：未知字段整体失败）"]
        I3["to_request(pin) → Request"]
        G1["Gateway.open()<br/>open_kernel + 装 grants.jsonl + TaskLog + TickLog"]
        G2["accept(text, user_id)<br/>parse → 前缀表 → _pin() → _submit"]
        G3["submit(Instruction) → _submit → TaskLog.record"]
        G4["liftoff / land / current_tick / ticks / pulse / beat_seq"]
        G5["checkpoint() / export()"]
        G6["view() 装配一帧"]
        G7["read_text / diff / create_task / task_detail / execution"]
    end

    subgraph ROWS2["rows.py · 行"]
        R1["ChangeRow · SnapshotRow · PendingRow<br/>FactRow · TaskRow · ExecutionRow · ForkRow"]
        R2["ViewState"]
        R3["change_rows / execution_row / task_row"]
        R4["result_to_json()"]
    end

    I3 --> G3
    G2 --> G3
    G6 --> R2
    G6 --> R3
    G5 --> R1
    G3 --> R4
```

**`Gateway` 仍是 9 个公开方法的一站式门面**（`open` / `accept` / `submit` / `liftoff` / `land` /
`current_tick` / `ticks` / `checkpoint` / `export`，加读取面的 `view` / `diff` / `read_text` /
`create_task` / `task_detail` / `execution`）。它照旧同时依赖 `session` / `tasks` / `tick` /
`git_history` / `persist` 五个模块——**这是读取方向的最大扇出点**。

**`fork()` → `export()`（2026-11-04 改名，行为不变）**：这个方法做的是 `GitHistory` 的
detached worktree 检出——**把历史快照铺成文件**。它产出的是一个**导出目录**，不是一棵能重跑的树，
所以叫 fork 是错的：`fork` 现在专指 `fork.py` 的 manifest fork（§4.8.1），唯一入口
`POST /v1/backtests`。返回的行仍是 `ForkRow`（旧名留着没改，形状就是"一次导出"）。

**拆分带来的两条边**：`api.py` 从 `rows` 取 `result_to_json` 与行的形状，而不是从
`interface`；网页只需 `ViewState` 的 JSON，不依赖 `Gateway` 的实现。

---

### 4.3 `kernel/api.py` + `server.py` + `serve.py` — 本地 HTTP（2026-10-30 一拆三）

```mermaid
flowchart TB
    subgraph WIRE["server.py · 传输 _Handler（BaseHTTPRequestHandler）"]
        D1["do_GET / do_POST / do_OPTIONS"]
        D2["_host_allowed()：只认 127.0.0.1 / localhost"]
        D3["_authorized()：Bearer token"]
        D4["_read_body()：最大 1 MiB，慢客户端 30 s 超时 → 408"]
        D5["_send()：CSP / frame-ancestors none / no-referrer"]
        ST1["静态：非 /v1/* → web/dist<br/>/preview → preview.html"]
        KS["KernelServer.start()<br/>Gateway.open → token → Api → HTTPServer<br/>线程 serve_forever<br/>写 server.json 发现文件"]
    end

    subgraph ROUTE["api.py · 路由 Api.dispatch（没有 socket）"]
        RT["GET /v1/health · /v1/view<br/>GET /v1/tasks/{id} · /v1/executions/{id}<br/>POST /v1/commands · /v1/tasks · /v1/checkpoints<br/>POST /v1/ticks/liftoff · /v1/ticks/land<br/>POST /v1/snapshots/{id}/exports<br/>GET /v1/snapshots?since=&until= · /v1/snapshots/at?when=<br/>**GET/POST /v1/backtests** · **GET/POST /v1/repos**<br/>GET /v1/snapshots/{id}/files/{path*}"]
        ERR["ApiError → JSON error<br/>SnapshotPersistFailed → 503<br/>KeyError/TypeError/ValueError → 400"]
    end

    subgraph ENTRY["serve.py · 命令行"]
        CLI2["--state / --paths / --port / --web-dir<br/>--allow-origin / --open"]
    end

    D1 --> D2 --> D3 --> D4 --> ROUTE
    ROUTE --> GW2["Gateway"]
    ROUTE --> ERR
    D1 --> ST1
    ENTRY --> KS
    KS --> WIRE
```

**分工**：`Api.dispatch(method, target, body)` 是纯函数式的——**没有 socket、没有鉴权**，所以能直接测。
2026-10-30 把 685 行的 `server.py` 按这三块切开之后，**每一块都能单独读**：`api.py` 257 行只有路由与编码，
`server.py` 329 行只有字节进出，`serve.py` 49 行只有参数。[`__main__.py`](../src/reassay/kernel/__main__.py)
把 `python -m reassay.kernel.server` 转给 `serve.main`。

---

### 4.4 `kernel/state.py` — 版本化工作区

```mermaid
flowchart LR
    subgraph WS["VersionedWorkspace"]
        W1["write(path, data, *, base_snapshot, expected_blob)"]
        W2["read(path, *, snapshot_id)"]
        W3["diff(before, after)"]
        W4["rewind_to(snapshot_id)"]
        W5["restore(...)"]
    end

    subgraph SNAP["StateSnapshot（不可变）"]
        SS1["path → blob id 映射"]
        SS2["snapshot_id = 内容摘要"]
        SS3["version_of / to_json / from_json"]
    end

    subgraph OBJ2["ObjectStore（协议）"]
        OS1["MemoryObjectStore"]
    end

    W1 -->|"expected_blob 不符"| SUP["Superseded（不覆盖）"]
    W1 -->|"base 不是当前"| STALE["StaleSnapshot"]
    W1 -->|"路径逃出根"| OOS["OutOfScope"]
    W1 --> SNAP
    W2 --> SNAP
    W3 --> CHG["SnapshotDiff<br/>Add / Modify / Delete"]
    W4 --> W1
    SNAP --> OBJ2

    NRM["normalize_path()<br/>反斜杠统一 · .. 逃出即拒"]
    NRM --> W1
```

**七个语义在 03 §3 已定**：快照是读写共同前提、CAS 不符即 `superseded`、路径规范化不碰盘。这条线是 H6 里"CAS 写入"的实现处。

---

### 4.5 `kernel/persist.py` — **唯一的存储后端（SQLite + git）**

> **2026-11-04：剔除无消费方模块（attestation / bundle / monitor / refs / time_travel / ledger_pg）**
> `ledger_pg.py` 是这一节的另一半，它被删掉之后 **PostgreSQL 支持整个消失**：`postgres` 这个
> optional extra 与 `REASSAY_TEST_PG_DSN` 一并移除（`pyproject.toml` 的 `dependencies = []` 只剩
> `git = ["dulwich"]`）。**"两种后端可替换"这句结论随之作废**——现在没有第二个实现可换。

```mermaid
flowchart LR
    EXTERNAL["state.py 里的 ObjectStore 协议<br/>（内存实现 MemoryObjectStore）"]

    subgraph FILE["文件后端 persist.py"]
        F1["LooseObjectStore<br/>objects/&lt;2&gt;/&lt;38&gt;（git loose object 布局）"]
        F2["SnapshotLog<br/>snapshots.jsonl 追加"]
        F3["PersistentFactLog<br/>facts.jsonl + 哈希链"]
        F4["PersistentActionJournal<br/>actions.jsonl 追加状态迁移"]
        F5["open_kernel()<br/>装配 Kernel + 各后端 + 注入 persist_snapshot"]
    end

    subgraph BASE["内存版本（内核里的实现，文件后端继承它们）"]
        B1["FactLog"]
        B2["ActionJournal"]
        B3["BudgetLedger"]
        B4["SnapshotIndex（内存）<br/>SQLite 索引由 search.py 那边提供"]
    end

    B1 --> F3
    B2 --> F4
    EXTERNAL --> F1
    F5 --> F1
    F5 --> F2
    F5 --> F3
    F5 --> F4
```

**这不是"一对双实现"，是"一个实现 + 一个内存替身"**：`persist.py` 的类继承内核的内存版本再覆写方法
（`PersistentFactLog(FactLog)` 等），所以"换后端"只是在"落盘"与"不落盘"之间换，**不是两种存储之间的选择**。
按 [04 §5](04-design.md) 的分工，本地状态目录承接"发生过什么"，`git_history` 承接 commit 链——**两者都留在磁盘上，没有服务端数据库**。

---

### 4.6 `kernel/grants.py` — 登记、授权（**现在只有这一套**）

```mermaid
flowchart TB
    subgraph REG["CapabilityRegistry"]
        R1["register(capability)<br/>重名 / 无逆元 / 范围非法 → 拒"]
        R2["finalize()：之后不再接受注册"]
        R3["get / permits(name, path) / names"]
    end

    subgraph CAP["Capability"]
        C1["name · version"]
        C2["mutates / observes / priced"]
        C3["inverse：补偿动作名（必填于 mutates）"]
        C4["prefixes：静态范围"]
    end

    subgraph GRANT["Grant / GrantLedger"]
        G1["Grant：grant_id · subject · capability<br/>paths · max_cost · expires_at · snapshot"]
        G2["issue / revoke / active / get"]
        G3["authorize(subject, capability, path, cost, now, snapshot)"]
        G4["Denial 枚举 → Denied 异常"]
    end

    C1 --> R1
    C1 --> G1
    R1 --> R3
    R3 --> G3
    G3 --> G4
```

**一句实话**：`grants.py` 的 `authorize` 是一条直白规则链（能力 → 路径前缀 → 有效期 → 预算 → 快照）。
**它没有判定策略**：只校验**已经发出的** grant，谁来发、在什么条件下发，01 §6.3 仍未定，
所以这里也没有。`policy.py` 曾经是一套完整的 Cedar 形状引擎（448 行），**从未接进这条链**，
2026-10-30 删掉了（见 §4.12）。真要接，得先回答同一个问题。

---

### 4.7 `kernel/actions.py` + `budget.py` + `tasks.py` + `trace.py` — L3 的四个小块

```mermaid
flowchart LR
    subgraph ACT2["ActionJournal"]
        A0["ActionState<br/>PENDING → SUCCEEDED / FAILED"]
        A1["begin(action_id)<br/>同 id 二次 → DuplicateAction"]
        A2["succeed / fail / cancel"]
        A3["claim(lease) / release_lease"]
        A4["expired(now) / reconcile_expired()"]
        A5["cancel 不改终态，只写原因"]
    end

    subgraph BUD2["BudgetLedger"]
        B0["Quote(amount) 是上限"]
        B1["reserve → Settlement"]
        B2["settle(actual)<br/>超报价 → QuoteViolated"]
        B3["release：未执行的预留回滚"]
    end

    subgraph TSK["TaskLog"]
        T0["Task(task_id, name, created_at)"]
        T1["Execution(execution_id, instruction, status, refusal)"]
        T2["task_status()：由 executions 派生"]
        T3["append-only JSONL<br/>threading.Lock 保护一句写"]
    end

    subgraph TRC2["TraceContext"]
        C0["W3C traceparent<br/>00-&lt;32hex&gt;-&lt;16hex&gt;-&lt;2hex&gt;"]
        C1["全零非法 · 采样/tracestate 不抄"]
    end
```

`budget.py` 与 `trace.py` 各 100 多行，职责单一，是整个仓库里最容易替换的两块。`actions.py` 的 `expired` / `reconcile_expired` 对应 04 §5.4 的重启对账，**但没有调度器去定时调它**——它只有被调用时才工作。

---

### 4.8 `kernel/git_history.py` — 存史（`time_travel.py` 已删）

> **2026-11-04：剔除无消费方模块（attestation / bundle / monitor / refs / time_travel / ledger_pg）**
> `time_travel.py` 是 `git_history` 上面的一层编排，产品路径从没走过它：`Gateway.checkpoint()`
> 直接调 `GitHistory`，`undo` 直接调 `workspace.rewind_to`。**`commit` / `history` 的能力没丢，
> 只是不再有一个叫 "TimeTravel" 的对象把它包起来。**

```mermaid
flowchart TB
    subgraph GH["GitHistory（dulwich）"]
        G0["commit_snapshot(snapshot, store)<br/>写 git tree/commit"]
        G1["commit_for(snapshot_id) → commit id"]
        G2["snapshot_from_commit(commit_id)<br/>trailer 还原快照"]
        G3["rebuild_snapshots() / rebuild_index()"]
        G4["fork(snapshot_id, destination)<br/>detached worktree → **经 Gateway.export() 暴露**"]
        G5["verify_commit / commit_datetime"]
        G6["SnapshotCommitIndex<br/>snapshot → commit 的本地索引文件"]
    end

    G0 --> CK["Gateway.checkpoint()"]
    G4 --> EX["Gateway.export()"]
    G1 --> CF["Gateway / rows 的读取面"]
    G3 --> RB["重建（P0-3，从最后一个快照重放）"]
```

**trailer 双读**：`Reassay-Snapshot:` 与旧键 `MyAgi-Snapshot:` 都认，改名前的历史不丢。
**回到旧状态只有一条路**：`VersionedWorkspace.rewind_to`（经由 `/v1/rollback` 的逆序重放，或直接调）。
"[01 §6.2](01-requirements.md) 默认重算"那条方向**不再是 time travel 的一个动作**——它由
`backtest.py` 以 fork 的形式承接（§4.8.2），**不在父线上原地重算**。

**commit 不由写操作触发**：`Gateway.checkpoint()` 才批量提交，`session.submit` 明确不 commit。这条是 01 §6.1 批语义的最小落地——**每笔写留 WAL，commit 按批发生**。

---

### 4.8.1 `kernel/fork.py` — manifest fork（2026-11-04）

```mermaid
flowchart TB
    subgraph MFT["ForkManifest（manifest.json）"]
        M1["父线 id · 分叉点 · 分叉序号 · 路径范围"]
        M2["MANIFEST_VERSION = 1"]
        M3["to_json / from_json"]
    end

    subgraph TRE["ForkTree"]
        T1["base_snapshot / base / layout"]
        T2["open_fork_tree() / read_manifest()"]
        T3["restore_fork_workspace()"]
        T4["fork_name(base_snapshot)"]
        T5["_check_parent()：父目录不合法就 ForkError"]
    end

    subgraph SOS["StackedObjectStore"]
        S1["put()：**只进自己的 objects/**"]
        S2["get() / has()：先自己，再父线"]
    end

    subgraph CON["Conclusion（归因的唯一形状）"]
        C1["Claim：**必填**"]
        C2["selection 在写结论时被拒"]
    end

    M1 --> T2
    M3 --> T2
    T2 --> T3
    T3 --> S1
    T3 --> S2
    T5 --> T2
    C1 --> C2
```

**fork 目录只放"分叉之后的事"**：`manifest.json` / `snapshots.jsonl`（从分叉点那条起）/
`forward.jsonl` / `reverse.jsonl` / `ticks.jsonl` / 自己的 `objects/`。
父线 0..k 的快照**与父线逐条同 id**（同内容同地址）——所以复用父线对象库是安全的，
**这不是"共享可写目录"，是共享只读内容**。

**"从不碰父线"（H7）**是这一节的硬约束：`put()` 只写自己那份，`_check_parent()` 在打开时就把
不合规的父目录挡掉。**fork 是契约不是开关**：必须有分叉点、必须有 manifest、必须能独立重开，
没有 `--no-fork` 之类的降级形态（[00-product](00-product.md) §8）。

---

### 4.8.2 `kernel/backtest.py` — 闭环驱动 + `Mode` + `NotReproducible`（2026-11-04）

```mermaid
flowchart TB
    RUN["Backtest.run()<br/>**唯一被认作闭环的入口**"] --> S1["① open_fork()<br/>从父线分叉点开新工作区"]
    S1 --> S2["② swap_tool(SwapPlan)<br/>换能力的处理器，**不绕过任何判定**"]
    S2 --> S3["③ rerun()<br/>按 Emitter 的拍喂给 Gateway"]
    S3 --> S4["④ diff()<br/>父线 vs fork 的快照差异"]
    S4 --> S5{"差异非空？"}
    S5 -->|是| S6["⑤ attribute()<br/>必须交出一条 Conclusion"]
    S5 -->|否| S7["finish()：changed=False"]
    S6 --> OUT["BacktestResult<br/>changed · detail · to_json()"]

    MODE["Mode<br/>REPLAY / EXPLORE"] --> S3
    CHK["check_reproducible()<br/>replay 与父线不一致 → **NotReproducible**"] --> OUT
```

| `Mode` | 回答 | 只读工具的输出 | 允许换工具 | 有差异时 |
|---|---|---|---|---|
| `REPLAY` | "当时到底发生了什么" | **沿用父线记录的那一份** | **不许** | `NotReproducible`（告警） |
| `EXPLORE` | "换掉这个会怎样" | **重新取一次** | 允许 | 差异就是证据，去归因 |

**`NotReproducible` 是告警，不是结论**：它说的是"这条历史不能被重新问一遍"，因此任何基于它的归因都不可信。
宁可说"复现不了"，也不给一个看起来干净的假结果。**它不叫 `ReplayDivergence`**——那个名字已经是
`session.ReplayDivergence`（重建 forward 表时状态目录坏了），是存储层的事，同名会让人以为是同一个。

**拍从哪来**：`rerun` 的拍边界来自 `Emitter`（由父线的 ticks 拼出来），不是 fork 自己另发明一套节律。
fork 的 `ticks.jsonl` 序号**从 0 起**——它是这棵树自己的拍号，与父线拍号不相减。

---

### 4.8.3 `kernel/emitter.py` — 虚拟事件发射器（2026-11-04）

```mermaid
flowchart LR
    subgraph EMI["Emitter"]
        E0["起点 0 + 相对增量 delta_ns<br/>**不记绝对时刻**"]
        E1["Axis：TICK / TIME / SIGNAL<br/>同一种模式、不同轴"]
        E2["PatternEvent / EventKind<br/>起拍 → 动作 →（拒绝）→ 落地"]
        E3["from_ticks()：从父线 ticks 拼出来"]
        E4["emissions() / span_ns / counts"]
    end

    subgraph DEL["ScheduleDelta"]
        D0["compare_schedules(parent, fork)"]
        D1["**调度差异单独一栏**：多一拍空转、晚了 40ms"]
        D2["内容差异：这条指令根本没发生过"]
    end

    E3 --> E4
    E4 --> D0
    D0 --> D1
    D0 --> D2
```

**`Emitter` 只排程，不执行**：它不调内核、不写盘、不授权，只产出一串 `Emission`，由 `Backtest` 按时喂给 `Gateway`。
**被拒的动作与空转的拍都是模式**：丢掉它们，重跑就不再是同一个场景——而归因最需要知道的恰恰是"父线在这里被拒了一次"。
**调度差异与内容差异必须分开报**，否则会把"机器慢了一点"说成"策略变了"。

---

### 4.8.4 `kernel/repos.py` — 仓库登记（2026-11-04）

```mermaid
flowchart LR
    subgraph REG2["RepoRegistry"]
        R0["entries() / current() / current_paths()"]
        R1["add(name, path, roots)<br/>路径必须在允许的根下"]
        R2["select(name)：**只换一个指针**"]
        R3["resolve(name) / load() / _save()"]
    end

    subgraph DISC["发现"]
        D0["discover_repos(*roots)"]
        D1["RepoEntry：名字 · 路径 · 能不能打开"]
    end

    D0 --> D1
    D1 --> R0
    R1 --> R3
    R2 --> R0
```

**为什么有它**：回测一多，"这次跑在哪条历史上"就不能靠"当前进程绑定的那个状态目录"来回答。
所以服务不再是"一个状态目录"，而是**一条仓库列表 + 一个当前选中项**（`GET /v1/repos`、`POST /v1/repos/select`）。
**切换是只读的安全操作**：它不写任何仓库；**打开失败就退回原仓库**（半个切换比没有切换更坏）；
写入锁跟着仓库走，所以 `select` 不会在一次提交的中途把 `Gateway` 换掉。

---

### 4.9 `kernel/facts.py` + `evidence.py` — 证据链（`attestation.py` / `bundle.py` 已删）

> **2026-11-04：剔除无消费方模块（attestation / bundle / monitor / refs / time_travel / ledger_pg）**
> **`attestation.py` 与 `bundle.py` 在 2026-11-04 被删除，理由是没有产品路径调用它们。**
> 它们唯一的行为是让 `kernel/__init__.py` 多导出一批名字：DSSE 信封、in-toto statement、
> SLSA provenance、`EvidenceBundle.sign/verify` 都没有任何一个路由、指令或装配函数走进去过。
> 删的时候没有替代物——**签名与整批证据打包现在就是"没有"**，不是"藏在别处"。

```mermaid
flowchart LR
    subgraph FACT["FactLog"]
        F0["Fact：seq · kind · subject<br/>snapshot · payload · digest · prev"]
        F1["FactKind：OBSERVATION /<br/>EXECUTION / VERIFICATION /<br/>AUTHORIZATION / FAILURE"]
        F2["append() 算链 · verify() 断链即抛"]
    end

    subgraph EVID["evidence.py"]
        E0["Evidence：kind · subject · digest"]
        E1["Verifier 协议"]
        E2["ArtifactVerifier<br/>重算 blob 哈希"]
        E3["SemanticVerifier<br/>永远返回 SEMANTIC_UNRESOLVED"]
        E4["独立性检查<br/>签名者 ≠ 陈述者"]
    end

    F2 --> SVC["session.verify(action_id, evidence)"]
    E1 --> SVC
    E2 --> SVC
    E3 --> SVC
    SVC --> FC["facts.append(VERIFICATION)"]
```

**`SemanticVerifier` 永远返回"未判定"是设计，不是 bug**：03 §3 第 4 条写明"这个产物是否达成 Goal 没有判定规则"。这也解释了为什么 H3 只有结构性的那一半成立。

**删掉 attestation / bundle 之后证据链的现状**：`facts.py` 的哈希链 + `evidence.py` 的两种 verifier 都在跑，
链是完整的、可校验的；**"把一批证据打包签名、交给外人验"这一段没有了**。它曾经有过、能跑、有测试，
但从来不在调用链上——判据和 §4.12 是同一把尺子。

---

### 4.10 `kernel/timeline.py` + `cli.py` — 只读面

```mermaid
flowchart TB
    subgraph PATHS["StatePaths（目录布局的唯一来源）"]
        SP["root / objects / snapshots<br/>facts / actions / tasks"]
    end

    subgraph TL2["Timeline（只读）"]
        T1["open(state_dir, paths)"]
        T2["current / history / snapshot(id)"]
        T3["diff / latest_diff / read"]
        T4["pending / recent_facts / summary"]
    end

    subgraph CLIX["cli.py"]
        C1["--state / --paths<br/>current / history / diff / facts / pending"]
    end

    SP --> T1
    T1 --> C1
```

**只读面只剩两条消费方**：排障用的 `cli.py`，以及网页（`web/` 从 `api.py` 拿 `ViewState` 的
JSON）。**2026-11-03 起没有 TUI**：用户判定"终端几乎没人看，只做 app、web 的 GUI 就好"，
`tui.py` 与专为它写的 `render.py` 一并删除（`git log -- src/reassay/kernel/tui.py` 可找回）。

---

### 4.11 `kernel/appcontainer.py` — OS 直连模块，**只剩这一个**

> **2026-11-04：剔除无消费方模块（attestation / bundle / monitor / refs / time_travel / ledger_pg）**
> 这一节原本是三个模块。**`monitor.py` 与 `refs.py` 已删除**：它们都**只被测试引用，不被主路径引用**——
> `monitor` 没有接进 `state`（感知面一直是"看一眼取一次"），`refs` 没有接进 `fork`
> （物化加速只在复制大文件时才有意义，而 manifest fork 根本不复制）。
> **`appcontainer.py` 按用户要求保留**：它是唯一真的在执行边界上起作用的那一层（§4.13 的复核）。

```mermaid
flowchart LR
    subgraph APCX["appcontainer.py（OS 兜底）"]
        P1["AppContainerProbe.probe()<br/>Low IL → 0x80070005"]
        P2["AppContainerSandbox.run(argv)<br/>零 capability（不联网）"]
        P3["grant(directory)：按 container SID 授 ACL"]
        P4["partial：硬链接等别名逃逸"]
        P5["ctypes 结构体 9 个 + _Apis"]
    end

    APCX --> WIN["Windows API（ctypes）"]
```

**它是这一层里唯一留下的模块，而且仍然没接进主路径**：`session` 的执行路径里没有它，
因为内核根本没有执行能力（`run_exec` 用户说了不实际存在，06 §1）。保留它是因为它
**已经是真的边界**——真起进程、Low IL 如实拒绝——而不是因为它现在被谁调用。

---

### 4.12 2026-10-30 删掉的：`policy.py` / `replay.py` / `contracts.py` / `query.py`

**这一节不是"还留着的小节"，是墓碑。** 四个模块各写了几百行，但没有任何进入运行路径的
import——不连 `kernel/__init__.py` 的重导出都没有调用方。删之前的样子记在这里，是因为
**以后要重写它们时，得知道曾经有什么、为什么不够**：

| 模块 | 行数 | 里面有过什么 | 为什么删 |
|---|---|---|---|
| `policy.py` | 384 | Cedar 形状子集：`PolicyRequest` / `Condition` / `PolicyRule` / `PolicySet.decide()`（forbid 覆盖 permit）/ `PolicyTemplate.instantiate` / `PolicyGrantIssuer` | `GrantLedger.authorize` 走的是自己的直白规则链，**`decide()` 从来没有被 `session.submit` 调用**。两套授权只能留一套，留的是在跑的那套 |
| `replay.py` | 284 | `ReplayStore`（wire JSON 存取）/ `replay_key` / `record_call` / `replay_call` / 三粒度 `ReplayReport` | "每一步能复原"现在靠**存原始指令文本 + 快照**（06 §5），不需要第二套 wire 记录 |
| `contracts.py` | 206 | `Goal` / `Eval` / `GoalEvalMap` / `IntentConfig` / `EvaluationContract.pin()` / `OptimizationRun` | 01 §6.6 定的是"地基完成后才做"；先写数据结构等于替人类拍板 |
| `query.py` | 159 | `LedgerQuery`：DuckDB 只读 SQL（`summary` / `pending` / `facts_by_kind` / `export_parquet`） | 可选依赖、没有入口。真要查账，`/v1/view` 与 `cli.py` 已经够用 |

**共同点：都有测试、都能跑，但没有一个在调用链上。** 判据是"能不能从调用链证明它存在"，
不是"有没有测试"——这是这一轮删除的标准。

---

### 4.13 已删的原型：`metronome` / `record` / `io_gate` / `types` / `runners` / `sandbox` / `judgment`

**这一节也是墓碑。** 7 个文件、2,467 行、约 4,164 行测试，2026-10-26 的上一版内核：

| 文件 | 行数 | 里面有过什么 | 现在在哪 |
|---|---|---|---|
| `metronome.py` | 560 | `Metronome.tick()`：文件变了或到点了才推进；一拍一快照、`read_seq` 拍末前进 | **搬进了 `kernel/tick.py`**（起跳/落地），这是唯一有独有能力的文件 |
| `types.py` | 518 | 不可变值类型（`Instruction` / `Workspace` / `Lock` / `Kind` …） | 与 `kernel` 的同名类**语义不同**，两套并存只会让人看错 |
| `io_gate.py` | 211 | I/O 面：截取 / 切分 / 截断 / 类型注册 | kernel 里没有 I/O 面（指令从 HTTP 直进） |
| `record.py` | 252 | 两段式历史：`pending` → `resolved` | `kernel/actions.py` 的三态 + `facts.py` 的哈希链是现行做法 |
| `runners.py` | 68 | `run_bash`：`subprocess.run(shell=True)` | **与 01 §6.3 相反**（用户已定 `shell=False`、只跑注册项）。删掉它顺带消掉了一处"唯一能执行的地方恰好违反已定方向" |
| `sandbox.py` | 132 | 三种 `SandboxMode` + `Backend` 协议 + **没后端就 `SandboxUnavailableError`**（fail-closed） | **只留下了强制那一层**：`kernel/appcontainer.py` 的 `AppContainerSandbox.run(argv)` / `probe()` / `AppContainerUnavailable`（不可用就拒绝，不降级裸跑）。**策略层（模式枚举、后端选择、`SandboxUnavailableError`）现在没有**——它只在"要有 `run_exec`"时才需要，当前执行类零工具（06 §1） |
| `judgment.py` | 54 | `EvidenceRuleMissing` + `authority_is_unresolved()` | `EvidenceRuleMissing` **留下并搬进 `kernel/evidence.py`**，其余删掉 |

**2026-11-03 复核（用户：「sandbox 这种说不定早就有了」）**：确实有，但只有一层。
`appcontainer.py` 是**执行边界**（真起进程、Low IL 如实拒绝）；被删的 `sandbox.py`
是**策略层**（三种模式 / 选后端 / fail-closed 错误类型）。所以"没有沙箱"的说法
不对，"沙箱已完整"也不对：**能强制，但没有模式与后端选择**。恢复它的触发条件是
做 `run_exec`（第一个真的执行外部命令的前缀）——那时 `run_exec` 必须先过
`SandboxMode` 判定，再走 `AppContainerSandbox`。

**唯一被留下的东西**：`EvidenceRuleMissing`——语义核验"规则未定所以不判断"用的类型。
它现在住在唯一使用它的地方，不再依赖原型。

---

### 4.14 `web/src/` 真实工作台

```mermaid
flowchart TB
    subgraph ENTRY["main.ts 417 · 只管状态与事件"]
        E1["load()：Api.view() → renderAll()"]
        E2["send(command)：Api.submit() → showResultFeedback()"]
        E3["retrySubmit()：**把同一段文本再送一次**"]
        E4["checkpoint() / exportSnapshot()"]
        E5["openFile / openDiff / openExecution / loadTaskDetail / createTask"]
        E6["事件绑定：快照、标签页、任务选择、阅读器、定时刷新"]
    end

    subgraph CMD["command.ts 12 · 前端唯一的输出"]
        C1["buildCommand(target, data)<br/>→ `write <path> &quot;<content>&quot;`"]
    end

    subgraph PANEL2["panel.ts 207 · 只读面板"]
        P1["el：全部 getElementById 收在一处"]
        P2["toast / setConnection / showReader / fillReader / closeReader"]
        P3["renderTasks / renderExecutions"]
        P4["renderPanel(state)：整页铺一帧"]
        P5["showFeedback(html)：反馈条"]
    end

    subgraph API2["api.ts 100"]
        A1["token 来自 meta[name=reassay-token]"]
        A2["request()：Authorization Bearer + JSON"]
        A3["view / submit / checkpoint / createTask<br/>task / execution / export / file"]
        A4["ApiError(status, code, message)"]
    end

    subgraph VIEW["render.ts 242 · 纯字符串"]
        V1["esc / short / factText / statusMark / timeText"]
        V2["renderSnapshots / renderContent"]
        V3["renderTasksTab"]
        V4["renderContext / renderFeedback"]
        V5["Tab = overview|diff|facts|pending|tasks"]
    end

    subgraph DIFF2["diff.ts 71"]
        D1["lineDiff(before, after)<br/>最长公共子序列"]
        D2["DIFF_LIMIT = 600"]
    end

    TYPES2["types.ts 123<br/>ChangeRow / VersionRow / SnapshotRow<br/>PendingRow / FactRow / TaskRow / ExecutionRow<br/>ViewState / TaskDetail / ForkResult / Feedback<br/>InstructionResult / CommandRequest"]

    E1 --> A1
    A2 --> A4
    E2 --> A3
    E2 --> C1
    E1 --> P4
    E2 --> P5
    E5 --> D1
    E5 --> P2
    P4 --> V2
    P5 --> V4
    V1 --> V2
    TYPES2 --> A2
    TYPES2 --> V2
    TYPES2 --> C1
    TYPES2 --> P4
```

**数据流是一条单向线**：`Api` 拿 JSON → `renderPanel` 把它铺进 `#snapshot-list` / `#content` / `#feedback`。
**没有前端 store，没有路由，没有组件**——所有状态就是 `main.ts` 里的十个模块级变量 + DOM 本身。
2026-10-30 把纯 DOM 的 `panel.ts` 与只拼字符串的 `command.ts` 分出去之后，`main.ts` 只剩"谁改了什么状态"。

---

### 4.15 `web/src/preview/` 预览骨架

```mermaid
flowchart TB
    subgraph STORE2["store.ts 425（稳定边界）"]
        S1["createPreviewStore(seed)"]
        S2["getState() → Readonly&lt;PreviewState&gt;"]
        S3["dispatch(PreviewAction)：纯 reducer"]
        S4["setDraft / setQuery / setTickQuery<br/>高频输入不整页重绘"]
        S5["subscribe(listener)"]
    end

    subgraph FX["fixtures.ts 800（mock 数据）"]
        F1["createSeed()：project / session / messages<br/>tasks / ticks / files"]
        F2["Seed 接口"]
    end

    subgraph RD["render.ts 811 · 纯字符串"]
        R1["renderPreview(state) → 整页 HTML"]
        R2["renderSessionList / renderTickList（局部重绘）"]
        R3["filteredTicks(state)：搜索 + 日期 + 类型 + limit"]
    end

    subgraph MAIN2["main.ts 387"]
        M1["root.addEventListener('click', ...) 事件委托"]
        M2["paint()：整页重绘"]
        M3["sessionListOnly() / tickListOnly()：局部重绘"]
        M4["sendMessage()：650 ms 后假回复"]
    end

    TYP3["types.ts 225<br/>Mode / RightTab / Provider / Effort / TaskStatus<br/>PreviewState（25 字段）<br/>PreviewAction（21 种 action）<br/>PreviewStore（稳定接口）"]

    F1 --> S1
    S1 --> S2
    M1 --> S3
    S3 --> S2
    S2 --> R1
    S2 --> R3
    R1 --> M2
    R2 --> M3
    TYP3 --> S1
    TYP3 --> RD
    TYP3 --> MAIN2
```

**和真实工作台的对比**：`preview` 有 store、有 action 枚举、有订阅，**但渲染仍是整页字符串替换**（`root.innerHTML = renderPreview(...)`）。它不发任何请求，和 `/v1` 没有关系。

---

### 4.16 `desktop/src-tauri/src/main.rs`

```mermaid
flowchart TB
    M["main()"] --> L1["claim_or_focus(title, mutex_name)<br/>CreateMutexW"]
    L1 -->|已有实例| FOCUS["把已有窗口提到前台 → 退出"]
    L1 -->|首个实例| L2["find_root() / walk_up()"]
    L2 --> L3["start_and_navigate()"]
    L3 --> L4["删旧的 server.json<br/>启动 uv run python -m reassay.kernel.server"]
    L4 --> L5["轮询等 server.json"]
    L5 -->|超时| ERR["show_error"]
    L5 -->|出现| NAV["navigate(app, url)"]
    NAV --> EXIT["窗口关闭 → stop_server<br/>taskkill /T 清进程树"]
```

**它不是模块**，是一个 258 行的启动器：**不复制前端、不复制内核**，只负责拉进程、等发现文件、导航窗口、退出清理。

---

## 5. 散装清单

按"值得处理的程度"排序。**每一条都给出证据（文件 + 行 + 数字），不给解决方案**——方案需要人类拍板。

### 5.1 零调用方的模块：**已清空（第二轮）**

`fd0cfa9` 删掉了 `policy.py`（384）/ `replay.py`（284）/ `contracts.py`（206）/ `query.py`（159），
共 **1,033 行**。它们唯一的调用方是 `kernel/__init__.py` 的重导出。**这一节现在是空的。**

> **2026-11-04：剔除无消费方模块（attestation / bundle / monitor / refs / time_travel / ledger_pg）**
> 同一条判据又清掉六个：`attestation.py` / `bundle.py` / `monitor.py` / `refs.py` /
> `time_travel.py` / `ledger_pg.py`，**行数不补**（这一轮没重量）。删它们的理由和 `fd0cfa9`
> 那一轮完全一样：**能从 `kernel/__init__.py` 被 `import`，但不能从调用链被证明存在。**
> `appcontainer.py` 是这一节**唯一的例外，且是用户明确要求保留的**——它仍是"没有主路径调用、但保留"的一个模块。

### 5.2 两套并行的东西：**只剩一处**

| 现象 | 证据 | 状态 |
|---|---|---|
| ~~两套内核~~ | 原型 vs `kernel/` | **已消除**：原型 7 个文件连同约 4,164 行测试一起删掉（§4.13） |
| ~~两套授权~~ | `GrantLedger.authorize` vs `PolicySet.decide` | **已消除**：删的是没接进来的那一套（§4.12） |
| ~~两套执行路径~~ | `runners.run_bash`（`shell=True`） | **已消除**：随 `runners.py` 一起删掉 |
| ~~两套视图清单~~ | `tui._MODES` vs `web.render.Tab` | **已消**：2026-11-03 删 TUI，视图清单只剩网页一份 |

### 5.3 有纪律、没有强制的不变量

**删掉四个模块不改变这一节任何一条**——H5 / H6 / X-14 依旧是纪律，不是判定点。

| 不变量 | 现在由什么保证 | 缺什么 |
|---|---|---|
| **H2 目标不是授权** | `session.submit` 的顺序（授权在 handler 之前） | **成立**，且有测试 |
| **H3 做了不是做对了** | EXECUTION 与 VERIFICATION 分开 | 成立；语义核验永远 `SEMANTIC_UNRESOLVED` |
| **H5 机密不可读** | **无** | 全仓没有机密范围、没有读入口拒绝、没有输出过滤 |
| **H6 内核不可改** | **无测试** | 01 §3 已写明"H6 目前是纪律，不是被钉住的判定点" |
| **X-14 裁决默认给人** | **无** | 被拒绝的结果只回到发起方，没有"在等人决定"的记录或界面 |
| **tick 粒度** | 已落进 kernel（`tick.py`，2026-10-30） | 谁起跳/落地仍由调用方显式推，没有调度器 |

### 5.4 大文件（单文件超过 600 行的）

> **2026-11-04：剔除无消费方模块（attestation / bundle / monitor / refs / time_travel / ledger_pg）**
> `ledger_pg.py`（953 行）那一行随文件一起删掉。**新加的三个模块里 `backtest.py` 已经过 600 行**，
> 但这一轮按规矩不往表里填没重测的数字——它进表是下一轮的事。

| 文件 | 行数 | 里面混了几件事 |
|---|---|---|
| `kernel/session.py` | 949 | 静态校验 + 快照指认 + 授权 + 预算 + 动作生命周期 + 处理器调用 + 事实记账（全在一个 `submit` 里；失败路径已收成 `_abort()` 一处） |
| `kernel/appcontainer.py` | 603 | ctypes 结构体 + 探测 + 运行 + ACL 授予 + 错误分类 |
| `web/src/preview/render.ts` | 811 | 整页模板 + 会话列表 + tick 列表 + 筛选逻辑（`/preview` 仍是 mock，不属于主路径） |
| `web/src/preview/fixtures.ts` | 800 | 全部 mock 数据（第 292 行还夹了一条 import，见 §5.6） |

**已处理的四行**（留在这里是为了说明"曾经大、现在不大"）：`interface.py` 779 → 582（`rows.py`）、
`server.py` 634 → 329（`api.py` + `serve.py`）、`main.ts` 652 → 417（`panel.ts` + `command.ts`）、
`persist.py` 582 → 526。

### 5.5 依赖环与扇入中心

- **`session.py` 扇入最多**，被 `persist.py` 反向 import（`from .session import Kernel`）。**这是第一个环。**
- **2026-11-04 多出第二个环**：`backtest.py → interface.Gateway`，而 `interface` 不认识 `backtest`。
  方向是单向的（`api → backtest → interface → session`），**但它让 `backtest` 的位置被钉死在中间**：
  `backtest` 既不能下沉到 L5（它要用 `Gateway`），也不能上浮到 `api` 之上（`api` 要调它）。
- `interface.Gateway` 一个类依赖 5 个模块（`session` / `tasks` / `timeline` / `git_history` / `persist`），是读取方向的最大扇出点。
- `src/reassay/__init__.py`（15 行，**空包**）与 `src/reassay/kernel/__init__.py` 是 re-export 面。**包级那一层现在什么都不导**，只剩 kernel 这一桶——测试里大量 `from reassay.kernel import ...` 走的都是它。
  **2026-11-04 起 `attestation` / `bundle` / `monitor` / `refs` / `time_travel` / `ledger_pg` 不再从它导出**，导出面小了；`fork` / `backtest` / `emitter` / `repos` **没有**加进去——它们已经能被 `api` 直接 import，不需要第三个门。

### 5.6 契约要求、代码没有：一个**该有但还没有**的模块

06（接口契约）在 2026-10-30 定下四件事，它们都需要新模块。**`editing.py`、`paths.py`、
`permissions.py`、`content_ref.py` 都已落地**；只剩 `secrets.py` 没有——它的判据
（机密范围与维护者）本来就没定。

| 模块（建议名） | 契约出处 | 它要做什么 | 卡在哪 |
|---|---|---|---|
| ~~`editing.py`~~ | 06 §3.1–§3.5 | **2026-10-30 已落**：`editing.py`（三种形态 + LF 归一）+ 注册表两行（`Edit` / `Insert`）+ 两个内核处理器。失败码走 `Result.reason`，改不动时什么都不发生。 | **已处理** |
| ~~`paths.py`~~ | 06 §3.6 | **2026-10-30 已落**：目录投影（`list_dir` / `stat_path`）+ 注册表六行（含 `delete_path` / `move_path` / `copy_path` / `stat_blob`）+ 状态层两条原语（`delete` / `rename`）。**目录不是条目**，代价写在 06 §3.6.1。 | **已处理** |
| ~~`permissions.py`~~ | 01 §6.3 + 用户 2026-10-30 | **2026-10-30 已落（占位）**：三类各一个策略类，`check()` 恒放行、`reason="stub"`，`IMPLEMENTED=False`。**一个调用点都没接**——默认拒绝仍在 `grants.py`。 | **占位**（等真判据） |
| ~~`content_ref.py`~~ | 06 §4 | **2026-10-30 已落**：多段拼接、1-based 含两端的行范围、只认工作区路径。取不到就**在记账之前**返回（`deny + invalid_request + reason`），所以账是自洽的。 | **已处理**（`blob:` 与字面段明确不做） |
| `secrets.py` | 06 §4.3 + 01 H5 | 机密范围本身 + 在**每个读入口**挡一次（`read` / `edit` 返回点 / `@from` 取字节前） | **机密范围的内容与维护者未定**（01 §8）；H5 至今零实现（§5.3） |

**`content_ref.py` 落地时改了一个顺序判断。** 早先的计划是"`@from` 必须在 `secrets.py`
之后"——因为先做 `@from`，它就会成为绕过读入口的那条路。用户 2026-10-30 改了分工：
「**机密检查只是读/写检查负责的，现在不需要管。**」所以 `@from` 先落，**旁路开着**
（06 §4.3 写着，不假装它被挡住了）。`secrets.py` 接上时要挡的是**读入口**
（`workspace.read` 那一层），而不只是 `read` 指令——否则 `@from` 照样绕过去。

`permissions.py` 的占位**不阻塞任何东西**——它只是把"还没设计"画成了能跑的形状
（06 §3.6.6）。

### 5.7 命名与位置的硬编码

| 现象 | 位置 |
|---|---|
| `import { render } from "./render.js"` 出现在 **`fixtures.ts` 第 292 行**（文件中间） | `web/src/preview/fixtures.ts:292` |
| ~~`_MODES` 与 `Tab` 各维护一份视图清单~~ | 已消（TUI 删除） |
| ~~`read` / `write` 两个能力硬编码在 `Kernel.__init__`，`_handlers` 再登记一次，前缀表在 `_ARGUMENTS` 里又是第三份~~ | **2026-10-30 已合并**：前缀、参数、权限在 `tools/` 目录里（2026-11-03 从 `tools.py` 拆成一个前缀一个文件）；`Kernel.__init__` 按表登记能力，`_handlers` 只剩处理器本身 |
| `expected_sha256`（契约文档） vs `expected_blob`（内核实现）语义不同源 | [minimal-tools-contract](research/minimal-tools-contract.md) vs `state.py` |

### 5.8 明确标了"未实现"的

| 位置 | 内容 |
|---|---|
| `kernel/evidence.SemanticVerifier` | 永远抛 `EvidenceRuleMissing`（设计如此：规则未定就不判断） |
| `kernel/appcontainer.py` | 有 `...Unavailable` 异常，平台不支持即显式失败（`refs.py` / `monitor.py` 那两个同类异常已随文件删除，2026-11-04） |
| `reassay/kernel/__init__.py` | 把上面这些一起 re-export，**读者看不出哪些在跑、哪些是候补**（仍成立；只是候补少了很多） |

---

## 6. 跟其他文档的关系

| 文档 | 关系 |
|---|---|
| [01-requirements.md](01-requirements.md) | 判据。本文只引用它的编号，不复制语句 |
| [02-architecture.md](02-architecture.md) §3 | 层级的**定义**。本文 §2 是把现有文件按它摆放 |
| [03-kernel.md](03-kernel.md) §4 | kernel 的**实现记录**（文字版）。本文 §4 是**图版**，两者互为补充：03 讲"为什么这样做"，05 讲"代码在哪、和谁连" |
| [04-design.md](04-design.md) | 机制选型。本文不选型 |
| [06-interface.md](06-interface.md) | **接口契约**。本文 §4 画的 `command.py` / `interface.py` 就是实现它的地方；06 §1 表里标"设计稿"的只剩 `run_exec` 一行，而它用户说了不实际存在，所以**代码与契约现在是一致的** |
| [research/compiler-layer.md](research/compiler-layer.md) | **尚未实现的下一层**（解析 → 编译 → 授权 → 执行）。它落地后，§2 的 L4 会长出"解析器 / 编译器 / 注册表"三个新模块 |

**这份文档会过期。** 它不是冻结的设计，是 2026-10-30 这一天的代码快照；改了目录或拆了模块就回来改这里。

**2026-10-30 这一天改过两次**：第一次拆了 `interface` / `server` / `main.ts`（§1 规模、§2 的 L6 方框、
§3.1 依赖图、§4.3 / §4.14 内部图、§5.4 行数全部重测重画）；第二次**删了原型与四个零调用方模块**
（§1 从"两套内核"变"一套"、§2 去掉原型子图并空出 L1、§3.1 去掉 4 个节点、§3.4 重写测试归属、
§4.12 / §4.13 改成墓碑、§5.1 / §5.2 清空）。

**2026-11-04：剔除无消费方模块（attestation / bundle / monitor / refs / time_travel / ledger_pg）**，
同一轮加进 `fork.py` / `backtest.py` / `emitter.py` / `repos.py`，`Gateway.fork()` 改名为 `export()`，
PostgreSQL 后端整体移除。被改到的小节：**§1**（去掉 PG 节点）、**§2 / §2.1**（去六个节点、加四个，
图后补一段"删掉的记在这里"）、**§3.1**（补 `fork` / `backtest` / `emitter` / `repos` 的真实边）、
**§3.4**（删五行测试、加四行新测试）、**§4.2**（`fork()` → `export()`）、**§4.3**（路由表）、
**§4.5**（只剩一个后端）、**§4.8**（拆成 4.8 / 4.8.1 fork / 4.8.2 backtest / 4.8.3 emitter / 4.8.4 repos）、
**§4.9**（删 attestation / bundle）、**§4.11**（只剩 appcontainer）、**§5.1 / §5.4 / §5.5 / §5.8**（去掉指向已删文件的引用）。
**这一轮没有重测任何规模数字**，所以 §1 的规模表和 §2 方框里的行数都还是 2026-11-03 的口径。

---

## 7. 本图的自检

### 7.1 哪些数字是自动抽的

| 数字 | 怎么来的 |
|---|---|
| 行数 | `git ls-files` 取文件，再 `Get-Content \| Measure-Object -Line`；含 docstring 与空行 |
| §2 / §3.1 的模块清单 | 用 `ast` 抽每个 `.py` 的顶层类/函数/常量；用 `grep '^from \\.'` 抽真实 import |
| 测试归属 | 从 `tests/*.py` 的 `from reassay... import` 反查 |
| `PreviewState` 25 字段 / `PreviewAction` 21 种 | 直接从 `web/src/preview/types.ts` 数 |
| 图本身 | 当初 24 个块逐块 `mermaid.parse()` + 逐块渲染成 PNG，人工看图；2026-10-30 删减后剩 19 块。**2026-11-04 改过的块（§1 / §2 / §3.1 / §4.2 / §4.3 / §4.5 / §4.8–4.8.4 / §4.9 / §4.11）没有重跑解析器**——这一轮只删节点与边、没有改画法，但"验过"这句话不覆盖它们 |

### 7.2 改了代码之后先看哪里

| 改动 | 会过期的位置 |
|---|---|
| 拆 / 合模块 | §2 全部、§3.1、§4 对应小节、§5 |
| 再拆 `interface` / `server` / `main.ts` 那一类 | §1 的规模表、§2 的 L6 方框、§3.1 的边、§4.3 / §4.14、§5.4 |
| 引入 tick 或执行能力 | §2.1 的 L3/L4 行、§5.2、§5.3 |
| **实现 06 里设计稿的前缀**（`run_exec` …） | §2 的 L4 方框（`secrets.py` 那个「未实现」）、§2.1 的 L4 行、§5.6、§6 的对照表。**注意 `run_exec` 不是"没写"**：用户说它"并不实际存在"，要做得先从"注册项"那一层开始 |
| 目录重排 | §2 的层摆放、§5.6 的硬编码位置 |
| 前端加标签页 | §4.14 的 `Tab`、§5.2 的"两套视图清单" |

### 7.3 有意不画的东西

- **测试文件**：只在 §3.4 列了归属，不逐个画进模块图——它们不是运行时结构。
- **`research/` 下的参考库**：那是证据，不是我们的代码（X-8）。
- **`docs/` 里的 HTML 原型**（`executor-workbench.html` / `design-space.html`）：不是可执行的系统部件。
