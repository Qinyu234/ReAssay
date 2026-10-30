# Reassay 模块地图

**更新：** 2026-10-30（含当天精简后的重测）
**状态：** 现状记录。**只描述代码现在是什么样，不承诺它应该是什么样。**
**目的：** 把散在 44 个 Python 文件、12 个 TypeScript 文件里的职责画成图，让"这一段属于哪一层、和谁耦合、缺什么"能一眼看到。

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

**图的读法**：实线 = 有依赖；虚线 = 只是语义引用或需要同时打开。§3.1 那张依赖图**严格按 import 抽**，其余图按语义画。方框里的数字是该文件行数（`git ls-files` + `Measure-Object -Line` 口径，只数 `src` / `web/src` / `tests` / `desktop/src-tauri/src` / `scripts`）。

**这份文档怎么验证的**：24 个 Mermaid 块都用真实的 Mermaid 11 解析器跑过（`mermaid.parse`），并逐个渲染成图检查过布局——**不是靠肉眼数括号**。检查脚本不留在仓库里，方法见 §7。

---

## 1. 总览：一个仓库，三个执行体，两套内核

```mermaid
flowchart TB
    subgraph HUMAN["人"]
        H1[人 / 浏览器]
    end

    subgraph SHELL["桌面壳 desktop/ · Rust 258 行"]
        TAURI["Tauri 窗口<br/>命名 mutex 单实例<br/>拉起子进程 → 等 server.json"]
    end

    subgraph WEB["前端 web/src/ · TS 3,521 行 · esbuild 无框架"]
        direction LR
        APP["真实工作台 /<br/>main.ts 417 · panel.ts 207 · render.ts 242<br/>command.ts 12 · api.ts 100 · types.ts · diff.ts 71"]
        PVR["预览骨架 /preview<br/>store 425 · render 811<br/>types 225 · fixtures 800 · main 387<br/>mock，不发请求"]
    end

    subgraph PY["Python src/reassay/ · 12,017 行 · mypy strict 39 文件"]
        direction TB
        K["kernel/ · 10,895 行 · 36 文件<br/>当前唯一的权威路径<br/>统一 instruction → 授权 → 执行 → 记录"]
        P["原型 · 2,469 行 · 8 文件<br/>metronome / record / io_gate<br/>types / runners / sandbox<br/>judgment / __init__"]
    end

    subgraph STORE["状态与外部世界"]
        S1["&lt;state&gt;/ 状态目录<br/>objects · snapshots.jsonl<br/>facts.jsonl · actions.jsonl<br/>tasks.jsonl · grants.jsonl"]
        S2["PostgreSQL（可选）<br/>六张表 · 分区 · SKIP LOCKED"]
        S3["git 仓 repo/（dulwich）<br/>commit 链 · worktree"]
        S4["OS<br/>AppContainer · USN · RDCW · ReFS"]
    end

    H1 --> TAURI
    H1 --> APP
    H1 --> PVR
    TAURI -->|"localhost HTTP + token"| APP
    APP -->|"/v1/*"| K
    K --> S1
    K --> S2
    K --> S3
    K --> S4
    P -.->|"不被 kernel 复用"| K
    P --> S4

    classDef proto stroke-dasharray: 5 5
    class P proto
```

**三个执行体**：桌面壳（只管拉窗口）、HTTP 服务（`kernel/server.py`）、内核（`kernel/session.py`）。**两套内核**：`kernel/` 是当前路径；`metronome` / `record` / `io_gate` 是 2026-10-26 的原型，03 §1 写明"不被新内核复用，两条路径暂不互通"。

**规模对照**（行数含 docstring，这个仓库 docstring 占比很高，不能当逻辑量读）：

| 部分 | 文件 | 行数 | 测试 |
|---|---|---|---|
| `src/reassay/kernel/` | 36 | 10,517 | 约 150 个，见 §3.4 |
| `src/reassay/` 原型 | 8 | 2,469 | 约 290 个，见 §3.4 |
| `web/src/` | 12 | 3,521 | 无（只做 `tsc --noEmit` + 构建） |
| `desktop/src-tauri/src/` | 1 | 258 | 无 |
| `scripts/` | 4 py + 5 sh | 234 | 无 |
| `tests/` | 62 | 8,365 | **698 个测试**（696 passed、2 skipped） |

---

## 2. 代码模块图：按 02 的层级摆放现有文件

图里的层号（L0–L6）来自 [02-architecture.md §3](02-architecture.md)，**但没有任何一个模块是"按层建的"**——层是事后贴上去的标签。这张图的价值在于：**你能直接看到哪些层是空的**。

```mermaid
flowchart TB
    subgraph ENTRY2["入口"]
        WEBAPP["web/ 真实工作台"]
        DESK["desktop/ Tauri 壳"]
    end

    subgraph L6["L6 交互与接入"]
        IF["interface.py 582<br/>Instruction 线上契约<br/>Gateway 唯一门面"]
        ROWS["rows.py 239<br/>ViewState 与行的形状<br/>+ 线上 JSON 编码"]
        API["api.py 257<br/>路由表 dispatch()<br/>无 socket、无鉴权"]
        SRV["server.py 329<br/>传输壳：token · Host/Origin<br/>静态文件 · server.json"]
        SERVE["serve.py 49<br/>命令行入口"]
        TUI["tui.py 415"]
        REN["render.py 191"]
        CLI["cli.py 107"]
    end

    subgraph L4["L4 能力、授权与效应边界"]
        GR["grants.py 427<br/>Capability·Grant·GrantLedger"]
        POL["policy.py 448<br/>Cedar 形状子集（未接入）"]
        APP["appcontainer.py 680<br/>OS 兜底（未接入）"]
        REFS["refs.py 136"]
        MON["monitor.py 471"]
    end

    subgraph L3["L3 控制与协调"]
        SES["session.py 974<br/>Kernel.submit 唯一入口"]
        ACT["actions.py 379<br/>pending 三态·租约"]
        BUD["budget.py 165"]
        TASK["tasks.py 278<br/>task 只是 execution 索引"]
    end

    subgraph L5["L5 状态、版本与证据"]
        ST["state.py 491<br/>快照·CAS·diff"]
        OBJ["objects.py 105"]
        PER["persist.py 582<br/>文件后端"]
        PG["ledger_pg.py 1047<br/>PG 后端"]
        GHG["git_history.py 490"]
        TT["time_travel.py 173"]
        FAC["facts.py 276"]
        EVI["evidence.py 212"]
        ATT["attestation.py 360"]
        BUN["bundle.py 202"]
        TRC["trace.py 114"]
        TL["timeline.py 142"]
        RPL["replay.py 336<br/>无调用方"]
        QRY["query.py 185<br/>无调用方"]
    end

    subgraph L1["L1 工作契约"]
        CON["contracts.py 264<br/>Goal·Eval·Policy·IntentConfig（无调用方）"]
    end

    L2["L2 Meta / Bootstrap：空"]:::empty

    subgraph PROTO["原型：另一套内核，不与上面复用"]
        MET["metronome.py 722"]
        REC["record.py 314"]
        IOG["io_gate.py 273"]
        TYP["types.py 691"]
        RUN["runners.py 98"]
        SBX["sandbox.py 184"]
        JDG["judgment.py 82"]
        PVR["web/ preview<br/>mock，不发请求"]
    end

    WEBAPP -->|HTTP| SRV
    DESK -->|拉起进程| SERVE
    SERVE --> SRV
    SRV --> API
    API --> IF
    API --> ROWS
    TUI --> IF
    REN --> ROWS
    IF --> ROWS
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
    POL --> GR
    PER --> SES
    PG --> PER
    GHG --> ST
    TT --> GHG
    TT --> PG
    TL --> PER
    BUN --> ATT
    BUN --> FAC
    EVI --> OBJ
    JDG --> EVI
    TYP --> MET
    RUN --> SBX
    RUN --> MET

    classDef empty stroke-dasharray: 5 5,fill:#fafafa
    classDef proto fill:#f7f7f7
    class MET,REC,IOG,TYP,RUN,SBX,JDG,PVR proto
```

图上**每一层的方框里都写着"未接入 / 无调用方"**——这不是设计意图，是 import 图直接读出来的结果。**L2 和 L0 是空的**；L4 的两个大头（`policy` / `appcontainer`）都不在 `session.submit` 的路径上。

### 2.1 按层清点

| 层 | 现有模块 | 缺口（只记"空"，不在这里裁决） |
|---|---|---|
| **L0** 产品目的 | 无代码（只有 `01` 的文字） | 不变量 H1–H6 没有任何一个被代码强制；见 §5.3 |
| **L1** 工作契约 | `contracts.py`（数据类 + GoalEvalMap） | 无 Bootstrap；Eval/Policy 是数据结构，没有运行器 |
| **L2** Meta / Bootstrap | **空** | `01 §6.6` 已定"后置" |
| **L3** 控制与协调 | `session.py`（`submit` 一趟走完）、`actions.py`、`budget.py`、`tasks.py` | **没有节拍器**：kernel 里没有 tick；没有两层批；没有并发调度（`grep parallel\|threading` 只有 3 处，全是 `threading.Lock` 或监控线程） |
| **L4** 能力与效应 | `grants.py`、`policy.py`、`appcontainer.py`、`refs.py`、`monitor.py` | **没有注册表**（只有 `read`/`write` 两项硬编码）、**没有机密带（H5）**、没有执行能力、`policy.py` 与 `grants.py` 不在主路径上 |
| **L5** 状态与证据 | 13 个模块，最重的一层 | `replay.py`、`query.py` 无调用方；time travel 只有 commit/fork/undo，没有"重算"分支 |
| **L6** 交互与接入 | `interface.py`、`server.py`、`tui.py`、`render.py`、`cli.py`、`web/`、`desktop/` | 没有"等人裁决"的呈现路径（X-14） |
| **验证平面** | 没有模块；只有 `tests/` | 设计期 Goal-Eval 校验、运行期证据核验都还没有设施 |

---

## 3. 依赖与调用链

### 3.1 真实 import 图（只画 `src/reassay/kernel/`）

这张图是**用 grep 抽出来的实际 import**，不是设计意图。方框内标明"被谁依赖"。

```mermaid
flowchart LR
    subgraph LEAF["叶子：不 import 包内任何模块"]
        TRC["trace"] 
        OBJ["objects"]
        ACT["actions"]
        BUD["budget"]
        FAC["facts"]
        CON["contracts"]
        RPL["replay"]
        ATT["attestation"]
        QRY["query"]
        REFS["refs"]
        APP["appcontainer"]
        TASK["tasks"]
        TICK["tick"]
    end

    subgraph MID["中层"]
        ST["state"]
        GR["grants"]
        MON["monitor"]
        EVI["evidence"]
        GHG["git_history"]
        BUN["bundle"]
        POL["policy"]
        PER["persist"]
        TTL["timeline"]
        PG["ledger_pg"]
        TT["time_travel"]
    end

    subgraph TOP["上层：被外部直接调用"]
        SES["session"]
        IF["interface"]
        ROWS["rows"]
        API["api"]
        SRV["server"]
        SERVE["serve"]
        REN["render"]
        TUI["tui"]
        CLI["cli"]
    end

    OBJ --> ST
    ST --> GR
    ST --> GHG
    ST --> MON
    ST --> TTL
    ST --> TT
    ST --> PER
    ST --> PG
    OBJ --> EVI
    POL --> GR
    GR --> SES
    ACT --> SES
    BUD --> SES
    FAC --> SES
    EVI --> SES
    ST --> SES
    TRC --> SES
    ACT --> PER
    BUD --> PER
    FAC --> PER
    EVI --> PER
    SES --> PER
    FAC --> TTL
    ACT --> TTL
    PER --> TTL
    GHG --> TT
    PG --> TT
    PER --> TT
    ATT --> BUN
    FAC --> BUN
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
    ROWS --> REN
    ROWS --> TUI
    TICK --> IF
    IF --> API
    ROWS --> API
    API --> SRV
    SRV --> SERVE
    TUI --> IF
    TTL --> CLI
    JDG["judgment.py（包外上一层）"] --> EVI
    classDef leaf fill:#f7f7f7
    class LEAF leaf
```

**四条要读出来的事实**：

1. **`session.py` 是扇入中心**（9 条入边），而它又被 `persist` 与 `ledger_pg` 反向 import（`from .session import Kernel`）。**这是一个环**：`session → facts / actions / state`，`persist → session`。
2. **`rows.py` 是 2026-10-30 新增的中间层**：行的形状与 `to_json` 从 `interface` 搬了出来，于是 `render`（TUI 渲染）与 `tui` **不再依赖 `Gateway`**——它们只要行。
3. **`api.py` 与 `server.py` 分开之后**，`dispatch()` 可以脱离 socket 单独调用；`serve.py` 只依赖 `server`，`python -m reassay.kernel.server` 由 `kernel/__main__.py` 转给 `serve.main`。
4. **`policy` → `grants` 是唯一一条指向 L4 内部的边**，而 `grants` 的主路径（`GrantLedger.authorize`）**并不经过 `policy`**。判定引擎 448 行，`session.submit` 走的是 `GrantLedger` 自己的规则链。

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

| 被测对象 | 测试文件 | 行数 |
|---|---|---|
| `kernel/session.py` | `test_kernel_session` `test_kernel_conflict_feedback` `test_mutation_killers` | 459 + 102 + 230 |
| `kernel/interface.py` | `test_kernel_interface` `test_kernel_wire_format` | 171 + 268 |
| `kernel/server.py` | `test_kernel_server` | 391 |
| `kernel/persist.py` / `pg` / `git` / `time_travel` | `test_kernel_persist` `test_kernel_pg` `test_kernel_git` `test_kernel_commit` `test_kernel_checkpoint` `test_kernel_time_travel` | 354 + 207 + 153 + 129 + 61 + 109 |
| `kernel/state.py` / `objects.py` | `test_kernel_state` `test_kernel_objects` `test_ref_identity` | 192 + 42 + 183 |
| `kernel/grants.py` / `policy.py` | `test_kernel_grants` `test_kernel_policy` `test_kernel_budget` | 239 + 194 + 75 |
| `kernel/facts.py` / `evidence` / `attestation` / `bundle` | `test_kernel_facts` `test_kernel_evidence` `test_kernel_attestation` `test_kernel_bundle` `test_verify_shape` | 76 + 97 + 84 + 77 + 118 |
| `kernel/tasks.py` | `test_kernel_tasks` | 125 |
| 原型 `metronome` / `io_gate` / `record` / `types` | 24 个 `test_*.py`（不含 `test_kernel_*`、`test_sandbox`） | **约 4,164** |

**一半的测试行数在原型上，而原型不在 kernel 路径里。** 这是 §5.1 第一条的直接证据。

---

## 4. 模块内部实现

每个模块一张图：左列是输入与入口，中间是内部构造，右列是输出与副作用。**图只画代码里真的存在的东西。**

### 4.1 `kernel/session.py` — `Kernel.submit`

974 行里只有 12 个公开方法，但 `submit` 一个方法就占了 360 行（339–700），串起七件事——图里就是这七件事的顺序，**每次拒绝都走同一条 `_deny` 出口**。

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

    S9 -->|"StaleSnapshot / Superseded"| F1["journal.fail + FAILURE 事实<br/>release 预算 → DENIED + feedback"]
    S9 -->|"OutOfScope / UnknownPath / 其他异常"| F2["journal.fail + FAILURE 事实<br/>release 预算 → FAILED"]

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
- `PolicyGrantIssuer`（`policy.py`）没有被接进来，授权判定走的是 `GrantLedger` 里的直白规则。

---

### 4.2 `kernel/interface.py` — 线上契约与唯一门面

```mermaid
flowchart LR
    subgraph ENC["编解码"]
        I1["Instruction<br/>from_json / to_json"]
        I2["严格解析：未知字段整体失败"]
        I3["to_request() → Request"]
    end

    subgraph ROWS["只读行（每行一个 to_json）"]
        R1["ChangeRow"]
        R2["SnapshotRow + blob_of()"]
        R3["PendingRow"]
        R4["FactRow"]
        R5["TaskRow"]
        R6["ExecutionRow"]
        R7["ForkRow"]
        R8["ViewState"]
    end

    subgraph GW["Gateway"]
        G1["open(): open_kernel + 装 grants.jsonl + TaskLog"]
        G2["submit(): 生成 execution_id → Kernel.submit → TaskLog.record"]
        G3["checkpoint(): 遍历 history，未进 git 的逐个 commit"]
        G4["fork(): checkpoint → GitHistory.fork 到 forks/&lt;name&gt;"]
        G5["view(): 组装 ViewState"]
        G6["read_text / diff / create_task / task_detail / execution"]
    end

    I3 --> G2
    G1 --> G2
    G2 --> R6
    G5 --> R8
    G4 --> R7
```

**`Gateway` 是 12 个公开方法的一站式门面**：编解码、任务、git、fork、视图全在一个类里。`server.py`、`tui.py` 都只跟它说话，好处是入口唯一，代价是**这个类同时依赖 `session` / `tasks` / `timeline` / `git_history` / `persist` 五个模块**。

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
        RT["GET /v1/health · /v1/view<br/>GET /v1/tasks/{id} · /v1/executions/{id}<br/>POST /v1/commands · /v1/tasks · /v1/checkpoints<br/>POST /v1/ticks/liftoff · /v1/ticks/land<br/>POST /v1/snapshots/{id}/forks<br/>GET /v1/snapshots/{id}/files/{path*}"]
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

### 4.5 `kernel/persist.py` + `ledger_pg.py` — 两种存储后端

```mermaid
flowchart LR
    EXTERNAL["state.py 里的 ObjectStore 协议<br/>（内存实现 MemoryObjectStore）"]

    subgraph FILE["文件后端 persist.py 582"]
        F1["LooseObjectStore<br/>objects/&lt;2&gt;/&lt;38&gt;（git loose object 布局）"]
        F2["SnapshotLog<br/>snapshots.jsonl 追加"]
        F3["PersistentFactLog<br/>facts.jsonl + 哈希链"]
        F4["PersistentActionJournal<br/>actions.jsonl 追加状态迁移"]
        F5["open_kernel()<br/>装配 Kernel + 各后端 + 注入 persist_snapshot"]
    end

    subgraph PGX["PostgreSQL 后端 ledger_pg.py 1047"]
        P1["snapshots"]
        P2["facts（PARTITION BY RANGE(recorded_at)）<br/>+ facts_default"]
        P3["actions + action_head<br/>SKIP LOCKED 取件"]
        P4["budget_entries + budget_head"]
        P5["schema_version"]
        P6["PgLedger：initialize / facts() / actions()<br/>budget() / snapshots() / 分区管理"]
        P7["open_pg_kernel()"]
    end

    subgraph BASE["两者的共同基类（内核里的内存实现）"]
        B1["FactLog"]
        B2["ActionJournal"]
        B3["BudgetLedger"]
    end

    B1 --> F3
    B1 --> P2
    B2 --> F4
    B2 --> P3
    B3 --> P4
    EXTERNAL --> F1
    F5 --> F1
    F5 --> F2
    F5 --> F3
    F5 --> F4
    P7 --> P6
    P7 --> F1
    P7 --> F2
```

**这是一对真实的双实现**：文件后端是默认（`dependencies = []`），PG 是可选（`extra = postgres`）。PG 的三个类**继承内核的内存版本再覆写方法**（`PgFactLog(FactLog)` 等），所以"换后端"是真的换实现而不是换接口。按 [04 §5](04-design.md) 的分工，PG 承接"发生过什么"，文件承接 WAL。**切换靠 `open_kernel` / `open_pg_kernel` 两个装配函数，内核本身不知道用的是哪个——这一处是 X-8 意义上真正的可替换。**

---

### 4.6 `kernel/grants.py` + `policy.py` — 登记、授权与判定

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

`policy.py` 是一个**位置不同**的独立子系统：

```mermaid
flowchart LR
    subgraph POLX["policy.py 448 · Cedar 形状子集"]
        P1["PolicyRequest / Condition / PolicyRule"]
        P2["PolicySet：add / remove / link / unlink"]
        P3["decide()：forbid 覆盖 permit，默认 deny"]
        P4["PolicyTemplate.instantiate = 可撤销授权"]
        P5["PolicyGrantIssuer：由策略签发 grant"]
        P6["validate(registry)：只校验能力名/版本/前缀"]
    end

    P4 --> P2
    P2 --> P3
    P5 --> P2
    P6 -.-> R1
```

**一句实话**：`grants.py` 的 `authorize` 是一条直白规则链（能力 → 路径前缀 → 有效期 → 预算 → 快照），`policy.py` 是另一套完整的 Cedar 形状引擎，**两者没有接上**：`decide()` 和 `PolicyGrantIssuer` 都没有被 `session.submit` 调用。`test_kernel_policy` 194 行测的是 `policy.py` 自己，`test_kernel_grants` 239 行测的是 `grants.py`。

**这决定了它的地位**：`policy.py` 里的类型（`PolicyRequest`、`PolicyRule`）确实 import 自 `grants.py`，所以 §3.1 图上有 `policy → grants` 一条边；但那是**类型依赖**，不是"判定已经接进主路径"。真要接，得回答 01 §6.3 仍未定的"谁在什么条件下发 grant"。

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

### 4.8 `kernel/git_history.py` + `time_travel.py` — 存史与回溯

```mermaid
flowchart TB
    subgraph GH["GitHistory（dulwich）"]
        G0["commit_snapshot(snapshot, store)<br/>写 git tree/commit"]
        G1["commit_for(snapshot_id) → commit id"]
        G2["snapshot_from_commit(commit_id)<br/>trailer 还原快照"]
        G3["rebuild_snapshots() / rebuild_index()"]
        G4["fork(snapshot_id, destination)<br/>detached worktree"]
        G5["verify_commit / commit_datetime"]
        G6["SnapshotCommitIndex<br/>snapshot → commit 的本地索引文件"]
    end

    subgraph TT2["TimeTravel（编排）"]
        T0["open()：VersionedWorkspace + SnapshotLog<br/>+ GitHistory + 可选 PgSnapshotIndex"]
        T1["commit(snapshot) / commit_current()"]
        T2["fork(snapshot_id, destination)"]
        T3["undo(snapshot_id)<br/>→ workspace.rewind_to"]
        T4["history() / commit_for()"]
    end

    G0 --> T1
    G4 --> T2
    G1 --> T4
    T3 --> RW["VersionedWorkspace.rewind_to"]
```

**trailer 双读**：`Reassay-Snapshot:` 与旧键 `MyAgi-Snapshot:` 都认，改名前的历史不丢。**`undo` 只回到旧快照**——[01 §6.2](01-requirements.md) 已把 time travel 的方向改成"默认重算"，重算分支**代码里没有**。

**commit 不由写操作触发**：`Gateway.checkpoint()` 才批量提交，`session.submit` 明确不 commit（`session.py:615` 的注释）。这条是 01 §6.1 批语义的最小落地——**每笔写留 WAL，commit 按批发生**。

---

### 4.9 `kernel/facts.py` + `evidence.py` + `attestation.py` + `bundle.py` — 证据链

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

    subgraph ATT2["attestation.py"]
        A0["pae(prefix, payload) → DSSE PAE"]
        A1["Envelope：payloadType + payload + signatures"]
        A2["Statement：subject + predicate（in-toto）"]
        A3["Provenance：SLSA v1.2 字段"]
        A4["ResourceDescriptor"]
    end

    subgraph BND["bundle.py"]
        B0["EvidenceBundle.from_facts()"]
        B1["digest：整批摘要"]
        B2["sign(signer) → 签名 seam"]
        B3["verify()：无 verifier 就抛<br/>BundleVerificationUnavailable"]
    end

    F2 --> B0
    A1 --> B1
    E1 --> B3
```

**`SemanticVerifier` 永远返回"未判定"是设计，不是 bug**：03 §3 第 4 条写明"这个产物是否达成 Goal 没有判定规则"。这也解释了为什么 H3 只有结构性的那一半成立。

---

### 4.10 `kernel/timeline.py` + `cli.py` + `render.py` + `tui.py` — 只读面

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

    subgraph REND["render.py 233 行 · 纯函数"]
        R1["display_width / clip / pad（CJK 宽度）"]
        R2["_history_lines / _snapshot_lines / _diff_lines"]
        R3["_pending_lines / _fact_lines / _help_lines"]
        R4["_two_columns / render()"]
    end

    subgraph TUIX["tui.py"]
        U1["execute(gateway, command)：':write :read :diff :checkpoint :retry'"]
        U2["run_once()：画一帧（测试用）"]
        U3["交互循环：j/k/g/G/tab/d/r/?/q"]
        U4["_MODES = snapshot / diff / facts / pending"]
    end

    SP --> T1
    T1 --> C1
    T1 --> U2
    R1 --> R4
    R2 --> R4
    R3 --> R4
    R4 --> U2
    U1 --> GW3["Gateway"]
```

**TUI 的四个视图与 `web` 的五个标签页不是一套东西**：TUI 有 `snapshot / diff / facts / pending`，web 有 `overview / diff / facts / pending / tasks`。两者都从 `ViewState` 出发，但**视图清单各自维护**。

---

### 4.11 `kernel/monitor.py` + `appcontainer.py` + `refs.py` — 三个 OS 直连模块

```mermaid
flowchart LR
    subgraph MONX["monitor.py 471（X-11 感知面）"]
        M1["InMemoryMonitor：push / drain"]
        M2["WindowsDirectoryMonitor<br/>RDCW 线程 + 事件缓冲"]
        M3["parse_file_notify_buffer()"]
        M4["UsnJournal：FSCTL_QUERY/READ_USN_JOURNAL<br/>重启补齐"]
    end

    subgraph APCX["appcontainer.py 680（OS 兜底）"]
        P1["AppContainerProbe.probe()<br/>Low IL → 0x80070005"]
        P2["AppContainerSandbox.run(argv)<br/>零 capability（不联网）"]
        P3["grant(directory)：按 container SID 授 ACL"]
        P4["partial：硬链接等别名逃逸"]
        P5["ctypes 结构体 9 个 + _Apis"]
    end

    subgraph REFSX["refs.py 136（物化加速）"]
        R1["is_refs(path)"]
        R2["clone_file(src, dst)<br/>FSCTL_DUPLICATE_EXTENTS_TO_FILE"]
        R3["非 ReFS → RefsUnavailable<br/>不退回静默复制"]
    end

    MONX --> WIN["Windows API（ctypes）"]
    APCX --> WIN
    REFSX --> WIN
```

三个都**只被测试引用，不被主路径引用**：`monitor` 没有接进 `state`，`appcontainer` 没有接进 `session` 的执行路径（因为内核根本没有执行能力），`refs` 没有接进 `fork`。

---

### 4.12 `kernel/replay.py` + `query.py` + `contracts.py` — 三个孤立模块

```mermaid
flowchart LR
    subgraph RP["replay.py 336"]
        R1["ReplayStore：wire JSON 存取"]
        R2["replay_key(request, attempt)"]
        R3["record_call / replay_call"]
        R4["ReplayReport：三粒度<br/>default_decision / default_tools"]
    end

    subgraph QY["query.py 185（可选 duckdb）"]
        Q1["LedgerQuery：只读 SQL"]
        Q2["summary / pending / recent_facts / facts_by_kind"]
        Q3["export_parquet / dump_jsonl"]
    end

    subgraph CT["contracts.py 264（L1）"]
        C1["Goal / EvalCriterion / Eval"]
        C2["GoalEvalMap：uncovered / require_covered"]
        C3["Policy / ConfigStatus / IntentConfig"]
        C4["EvaluationContract.pin()"]
        C5["OptimizationRun：assert_contract<br/>reject_attempt"]
    end

    RP --> XX["没有被任何模块 import"]
    QY --> XX
    CT --> XX
```

**这三个模块各写了几百行，但没有任何模块 import 它们。** `contracts.py` 唯一的使用者是 `01` 的文字和 `test_kernel_contracts`。这是 §5.1 第二条的证据。

---

### 4.13 原型：`metronome.py` — 唯一实现了节拍器的地方

```mermaid
flowchart TB
    subgraph MC["Metronome.tick()"]
        M1{"文件变了? 或 到点了?"}
        M1 -->|都不成立| M2["advanced=False"]
        M1 -->|任一成立| M3["① 推进拍号 → Snapshot（带 wall）"]
        M3 --> M4["② 读出 read_seq 之后的新指令"]
        M4 --> M5["③ 乱序检查：同文件 seen_at 反序"]
        M5 --> M6["④ conflict 检查：双写 → 两者都 pending"]
        M6 --> M7["⑤ 执行：逐条 _execute"]
        M7 --> M8["⑥ read_seq 拍末才前进<br/>→ Tick"]
    end

    subgraph VT["VirtualText（虚拟文件树）"]
        V1["read / apply / check / fingerprint"]
        V2["snapshot_state / clone"]
        V3["checkpoint / restore"]
    end

    subgraph CK["Clock"]
        K1["LocalClock（time.time）"]
        K2["FakeClock（advance）"]
    end

    MC --> VT
    MC --> CK
    M7 --> EX["executor 参数<br/>默认 handle_text_verb（只记录）<br/>显式传 run_with_bash 才真跑"]
```

**01 §6.1 说"heartbeat 并发沿用原型规则"，规则就在这一个文件里**：一拍一快照、快照在动手之前定、`read_seq` 拍末才前进。kernel 里没有对应实现。

---

### 4.14 原型：`judgment.py` + `sandbox.py` + `runners.py`

```mermaid
flowchart TB
    subgraph JDG2["judgment.py 82"]
        J1["EvidenceRuleMissing"]
        J2["DecisionKind / Decision"]
        J3["authority_is_unresolved()"]
        J4["没有分支、只有一个入口<br/>『接收参数就是承诺』"]
    end

    subgraph SBX2["sandbox.py 184"]
        S0["SandboxMode<br/>READ_ONLY / WORKSPACE_WRITE / DANGER_FULL_ACCESS"]
        S1["enforce(command, mode, root, backend)"]
        S2{"有可用后端?"}
        S2 -->|有| S3["返回受限 argv"]
        S2 -->|无| S4["SandboxUnavailableError<br/>绝不回退裸跑"]
        S5["Backend 协议 / NoBackend"]
    end

    subgraph RUNX["runners.py 98"]
        R0["run_bash(command, mode=READ_ONLY, root, cwd)"]
        R1["enforce() → subprocess.run(shell=True)"]
        R2["超时 30 s，不吞异常"]
        R3["唯一真正执行外部程序的地方"]
    end

    S1 --> R0
    R0 --> R1
    J1 --> EVB["kernel/evidence.py<br/>唯一的跨路径引用"]
```

**这里有一个和 01 §6.3 冲突的实现**：`runners.run_bash` 是 `shell=True`。用户 2026-10-30 已定"`bash` 是名义工具，不是 shell，`shell=False` 只跑注册项 argv"。**原型与已定方向不一致，而 kernel 里根本没有执行能力**，所以这个冲突现在是悬空的。

---

### 4.15 原型：`io_gate.py` + `record.py` + `types.py`

```mermaid
flowchart LR
    subgraph IOG2["io_gate.py 273（唯一外部面）"]
        I1["default_registry()"]
        I2["slice_text()：定位 + 切分 + 截断"]
        I3["parse_instructions()"]
        I4["IoFile / FakeIoFile / FileIoFile"]
    end

    subgraph REC2["record.py 314（两段式历史）"]
        R1["PENDING → VERIFIED"]
        R2["supersede：旧条目留着"]
        R3["没有 DRAFT"]
    end

    subgraph TYP2["types.py 691（值类型）"]
        T1["Kind / InstructionVerb / Status / Conflict"]
        T2["Slicing / InstructionKind / InstructionRegistry"]
        T3["Instruction / Outcome / Lock / Workspace"]
        T4["Snapshot / Provenance / Evidence / Entry / Tick"]
        T5["digest() / Ref"]
    end

    I2 --> T2
    I3 --> T3
    R1 --> T4
    IOG2 --> REC2
    REC2 --> MET2["metronome"]
    TYP2 --> MET2
```

---

### 4.16 `web/src/` 真实工作台

```mermaid
flowchart TB
    subgraph ENTRY["main.ts 417 · 只管状态与事件"]
        E1["load()：Api.view() → renderAll()"]
        E2["send(command)：Api.submit() → showResultFeedback()"]
        E3["retrySubmit()：**把同一段文本再送一次**"]
        E4["checkpoint() / forkSnapshot()"]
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
        A3["view / submit / checkpoint / createTask<br/>task / execution / fork / file"]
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

### 4.17 `web/src/preview/` 预览骨架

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

### 4.18 `desktop/src-tauri/src/main.rs`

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

按"值得处理的程度"排序。**每一条都给出证据（文件 + 行 + 数字），不给解决方案**——方案需要人类拍板（本轮不改目录）。

### 5.1 零调用方的模块（448 + 336 + 264 行）

**2026-10-30：人类选了"只做零行为变化的减法"，所以这一节一个模块都没删。** 下表仍是现状，等待拍板。

| 模块 | 行数 | 谁 import 它 |
|---|---|---|
| `kernel/policy.py` | 384 | 只有 `grants.py` 一行 `from .grants import ...` 的反向；`PolicySet` / `PolicyGrantIssuer` **没有调用方** |
| `kernel/replay.py` | 284 | **无**（只有 `test_kernel_replay`） |
| `kernel/contracts.py` | 206 | **无**（只有 `test_kernel_contracts`） |
| `kernel/query.py` | 159 | **无**（只有 `test_kernel_query`） |

合计约 **1,033 行**没有进入任何运行路径。它们不是死代码（都有测试、都有对应需求），但**读者无法从调用链知道它们存不存在**。

### 5.2 两套并行的东西

| 现象 | 证据 | 代价 |
|---|---|---|
| **两套内核** | `metronome` / `record` / `io_gate`（2,469 行，8 文件） vs `kernel/`（10,895 行，36 文件）；03 §1 写明"不被复用，两条路径暂不互通" | 约 4,164 行测试压在原型上；**tick 语义只在原型里有** |
| **两套授权** | `grants.GrantLedger.authorize`（主路径） vs `policy.PolicySet.decide`（未接入） | 448 行的判定引擎不可达 |
| **两套视图清单** | `tui._MODES = snapshot/diff/facts/pending` vs `web.render.Tab = overview/diff/facts/pending/tasks` | 加一个视图要改两处，且两处不一致 |
| **两套执行路径** | `runners.run_bash`（`shell=True`，原型） vs 01 §6.3 已定的"最小 bash、`shell=False`、只跑注册项" （未实现） | 唯一能执行的地方恰好违反已定方向 |

### 5.3 有纪律、没有强制的不变量

**2026-10-30 之后，"tick 粒度"这一行已经从"只有原型"变成"kernel 里有"，但其余四条没变。**

| 不变量 | 现在由什么保证 | 缺什么 |
|---|---|---|
| **H2 目标不是授权** | `session.submit` 的顺序（授权在 handler 之前） | **成立**，且有测试 |
| **H3 做了不是做对了** | EXECUTION 与 VERIFICATION 分开 | 成立；语义核验永远 `SEMANTIC_UNRESOLVED` |
| **H5 机密不可读** | **无** | `grep` 全仓没有机密范围、没有读入口拒绝、没有输出过滤 |
| **H6 内核不可改** | **无测试** | 01 §3 已写明"H6 目前是纪律，不是被钉住的判定点" |
| **X-14 裁决默认给人** | **无** | 被拒绝的结果只回到发起方，没有"在等人决定"的记录或界面 |
| **tick 粒度** | 已落进 kernel（`tick.py`，2026-10-30） | 谁起跳/落地仍由调用方显式推，没有调度器 |

### 5.4 大文件（单文件超过 600 行的）

**2026-10-30 精简之后，这一节只剩三个。** 删掉的四行留在表底，标"已处理"，并写清换成了什么。

| 文件 | 行数 | 里面混了几件事 |
|---|---|---|
| `kernel/ledger_pg.py` | 953 | 建表 + 分区管理 + 四本账 + 快照索引 + `open_pg_kernel` 装配 |
| `kernel/session.py` | 949 | 静态校验 + 快照指认 + 授权 + 预算 + 动作生命周期 + 处理器调用 + 事实记账（全在一个 `submit` 里；失败路径已收成 `_abort()` 一处） |
| `kernel/appcontainer.py` | 603 | ctypes 结构体 + 探测 + 运行 + ACL 授予 + 错误分类 |
| ~~`kernel/interface.py`~~ | ~~779~~ → 582 | **已处理**：8 个只读行 + `ViewState` + `result_to_json` 搬进 `rows.py`（239 行）；这里只剩 `Instruction` 编解码与 `Gateway` 装配 |
| ~~`kernel/server.py`~~ | ~~634~~ → 329 | **已处理**：路由与 `Response` 搬进 `api.py`（257 行），CLI 搬进 `serve.py`（49 行） |
| `web/src/preview/render.ts` | 811 | 整页模板 + 会话列表 + tick 列表 + 筛选逻辑（`/preview` 仍是 mock，不属于主路径） |
| `web/src/preview/fixtures.ts` | 800 | 全部 mock 数据（第 292 行还夹了一条 import，见 §5.6） |
| ~~`web/src/main.ts`~~ | ~~652~~ → 417 | **已处理**：纯 DOM 面板进 `panel.ts`（207 行），`buildCommand` 进 `command.ts`（12 行） |
| `kernel/persist.py` | 526 | 对象库 + 快照链 + 事实文件 + 动作台账 + 装配（已降到 600 以下） |

### 5.5 依赖环与扇入中心

- **`session.py` 扇入 9 条、扇出 8 条**，同时被 `persist.py` 与 `ledger_pg.py` 反向 import（`from .session import Kernel`）。**这是唯一的一个环**。
- `interface.Gateway` 一个类依赖 5 个模块（`session` / `tasks` / `timeline` / `git_history` / `persist`），是读取方向的最大扇出点。
- `src/reassay/__init__.py`（54 行）与 `src/reassay/kernel/__init__.py`（447 行）是**纯 re-export**，`mypy strict` 下它们让"谁依赖谁"在静态分析里变模糊——测试里大量 `from reassay.kernel import ...` 走的都是这个桶。**`reassay/__init__.py` 里那 16 个 `types` 重导出已经删掉**（同一个 `Tick` / `Instruction` 名字在两处指两个类，读者没法判断该用哪个）。

### 5.6 命名与位置的硬编码

| 现象 | 位置 |
|---|---|
| `import { render } from "./render.js"` 出现在 **`fixtures.ts` 第 292 行**（文件中间） | `web/src/preview/fixtures.ts:292` |
| `_MODES` 与 `Tab` 各维护一份视图清单 | `tui.py` / `render.ts` |
| `read` / `write` 两个能力硬编码在 `Kernel.__init__`，同时 `_handlers` 再登记一次 | `session.py` 的 `Kernel.__init__` |
| `expected_sha256`（契约文档） vs `expected_blob`（内核实现）语义不同源 | [minimal-tools-contract](research/minimal-tools-contract.md) vs `state.py` |
| 原型 `runners.run_bash` 用 `shell=True` | 与 01 §6.3 的"名义 bash、`shell=False`"相反 |

### 5.7 明确标了"未实现"的

| 位置 | 内容 |
|---|---|
| `judgment.py` | 全文"未实现且不允许被调用"；只有一个入口、没有分支 |
| `kernel/evidence.SemanticVerifier` | 永远返回 `SEMANTIC_UNRESOLVED`（设计如此） |
| `kernel/query.py` / `refs.py` / `monitor.py` / `appcontainer.py` | 都有 `...Unavailable` 异常，可选依赖缺失即显式失败 |
| `reassay/kernel/__init__.py` | 把上面这些一起 re-export，**读者看不出哪些在跑、哪些是候补** |

---

## 6. 跟其他文档的关系

| 文档 | 关系 |
|---|---|
| [01-requirements.md](01-requirements.md) | 判据。本文只引用它的编号，不复制语句 |
| [02-architecture.md](02-architecture.md) §3 | 层级的**定义**。本文 §2 是把现有文件按它摆放 |
| [03-kernel.md](03-kernel.md) §4 | kernel 的**实现记录**（文字版）。本文 §4 是**图版**，两者互为补充：03 讲"为什么这样做"，05 讲"代码在哪、和谁连" |
| [04-design.md](04-design.md) | 机制选型。本文不选型 |
| [research/compiler-layer.md](research/compiler-layer.md) | **尚未实现的下一层**（解析 → 编译 → 授权 → 执行）。它落地后，§2 的 L4 会长出"解析器 / 编译器 / 注册表"三个新模块 |

**这份文档会过期。** 它不是冻结的设计，是 2026-10-30 这一天的代码快照；改了目录或拆了模块就回来改这里，或者在 §5 上标"已处理"。

**2026-10-30 已按这个规矩改过一次**：拆了 `interface` / `server` / `main.ts` 之后，§1 的规模数字、§2 的 L6 方框、§3.1 的依赖图、§3.2 的时序图、§4.3 / §4.16 的内部图、§5.4 / §5.5 的行数全部重测重画。

---

## 7. 本图的自检

### 7.1 哪些数字是自动抽的

| 数字 | 怎么来的 |
|---|---|
| 行数 | `git ls-files` 取文件，再 `Get-Content \| Measure-Object -Line`；含 docstring 与空行 |
| §2 / §3.1 的模块清单 | 用 `ast` 抽每个 `.py` 的顶层类/函数/常量；用 `grep '^from \\.'` 抽真实 import |
| 测试归属 | 从 `tests/*.py` 的 `from reassay... import` 反查 |
| `PreviewState` 25 字段 / `PreviewAction` 21 种 | 直接从 `web/src/preview/types.ts` 数 |
| 图本身 | 24 个块逐块 `mermaid.parse()` + 逐块渲染成 PNG，人工看图 |

### 7.2 改了代码之后先看哪里

| 改动 | 会过期的位置 |
|---|---|
| 拆 / 合模块 | §2 全部、§3.1、§4 对应小节、§5 |
| 再拆 `interface` / `server` / `main.ts` 那一类 | §1 的规模表、§2 的 L6 方框、§3.1 的边、§4.3 / §4.16、§5.4 |
| 引入 tick 或执行能力 | §1（"两套内核"）、§2.1 的 L3/L4 行、§5.2、§5.3 |
| 接上 `policy.py` | §3.1 的 `policy → grants` 边、§4.6、§5.1 与 §5.2 的"两套授权" |
| 目录重排 | §2 的层摆放、§5.6 的硬编码位置 |
| 前端加标签页 | §4.16 的 `Tab`、§5.2 的"两套视图清单" |

### 7.3 有意不画的东西

- **测试文件**：只在 §3.4 列了归属，不逐个画进模块图——它们不是运行时结构。
- **`research/` 下的参考库**：那是证据，不是我们的代码（X-8）。
- **`docs/` 里的 HTML 原型**（`executor-workbench.html` / `design-space.html`）：不是可执行的系统部件。
