# Kernel v1：一条可运行的纵向切片

**更新：** 2026-10-30
**状态：** 实现设计（候选）。判据仍只在 [01-requirements.md](01-requirements.md)；层级仍以 [02-architecture.md](02-architecture.md) 为准。
**本轮增量（2026-10-30）：** 用户九条决定先在判据层落定——[01 §3](01-requirements.md) 新增 **H5 机密不可读**、**H6 内核不可改**；§4 新增 **X-13**、**X-14**；§6.1/§6.2/§6.3/§6.6/§6.7 与 §8 收窄（heartbeat 沿用原型、time travel 默认重算、权限收成读/写/执行、执行收敛到最小 bash、C ABI 冻结、裁决默认给人、executor 等注册表、Goal/Eval/Policy 后置）。**kernel 代码本轮未改**；对应留白写进 §6 的 H5/H6 两行。
**目的：** 把 02 §7 的生长顺序第 1、2 步落成代码：先钉住语义，再跑通
`输入 → 授权 → 受控读写 → 记录 → 独立核验`。**没有设计的地方留白，不补默认值。**
**本轮增量（2026-10-29）：** 按 [04-design.md](04-design.md) §9 的步骤 1–4 落了
PostgreSQL 台账、租约对账、记录-重放、git commit/tree + worktree fork、
DSSE 证据格式，以及一层 thin 的 time travel 编排。随后落了用户两条补充
（naive 判定引擎、race 默认反馈）与步骤 5/6/8/9/10 的可执行部分；本轮再补
**L6 契约**（Instruction + Gateway）、`Kernel.submit` 的崩溃顺序、
步骤 7 的 AppContainer 门（原语落地；先报 0x80070005，定位为 Low 完整性后正向通过）；
以及**本地 HTTP 接入 + TypeScript 浏览器客户端**（`server.py` + `web/`）。
功能测试后又补了三处：HTTP 慢客户端超时与 404/413 错误映射、快照文件只读查看、
桌面单实例锁。再补一条纵向切片：**task / execution 索引**——UI 可建任务，
每条 instruction 都留下 execution（denied 也在内），task 状态由 execution 派生；
本轮把任务页、单条执行审计和快照 fork 入口接到浏览器。

**实现状态（2026-10-30）：** `src/reassay/kernel/` 可导入；全仓 **732 个测试，730 passed、2 skipped**
（PG 10 个测试现在全部对**本机 PostgreSQL 18.6** 真库跑通；剩下 2 个 skip 与库无关：
ReFS 正向测试因本机无 ReFS 卷，AppContainer 的拒绝路径在可用机器上显式 skip）；
`mypy` 在 40 个源文件上无错误。新增第三方依赖是**可选的**：`psycopg`
（PostgreSQL）、`dulwich`（git commit/tree）、`duckdb`（只读对账），
默认 `dependencies = []` 不变；浏览器客户端另有 `web/`（TypeScript + esbuild，
构建产物已入库）。具体命令见 §7。

---

## 1. 范围

这一版只做 02 的 L1/L3/L4/L5/L6 各取一小块。**内核本身在内存中运行；
持久化是显式选择**（`persist.py`），开关不在内核里偷偷打开。

| 层 | 这一版落什么 | 不落什么 |
|---|---|---|
| L1 工作契约 | **空**——`contracts.py` 的数据结构曾在这里，2026-10-30 删掉了（01 §6.6：地基完成后才做） | 评分流程、自动评审、bootstrap 生成 |
| L3 控制协调 | 动作三态 `PENDING / SUCCEEDED / FAILED`；同 id 幂等；取消后仍是 pending；预算预留/结算 | 两层批、超时、并发调度 |
| L4 能力与效应 | 指令文本解析（`command.py`，与 `bash` 同一份前缀文法）、能力登记（含逆元声明）、显式 `Grant`、默认拒绝、路径/有效期/预算/快照校验；**令牌换 subject（`access.py`）+ 经 API 发/撤授权**；AppContainer 受控原语与正向验证（Low IL 显式拒绝并提示修复） | 通用授权策略（谁在什么条件下发 grant——本机场景已答：`human:` 可以）、**判定引擎**（`policy.py` 曾有过，没接进来，已删）、待批准队列、OS 边界的完整强制 |
| L5 状态与证据 | git blob 寻址、不可变对象库、版本化快照、CAS 写入、快照 diff、追加式事实链、执行事实与核验事实分开；git 兼容的 loose object、快照链与事实文件；可选 PG 台账、commit/tree、worktree fork、撤销当前快照；RDCW/USN 监控原语 | 读守卫/工作集、冲突仲裁、重算、补偿执行、**记录-重放与 DuckDB 对账**（模块已删） |
| L6 交互接入 | 统一请求信封（来源、能力、目标、trace、所依据快照）；`Instruction` 线上形态、`Gateway`、`ViewState`；网页工作台（`web/`，读 / 写 / 差异 / 编辑 / 任务 / 快照） | web、任务/收件箱模型、多客户端并发、两种交互形式的切换 |

**2026-10-30：上一版原型（`metronome` / `record` / `io_gate` / `types` / `runners` / `sandbox` / `judgment`）
已删**，`src/reassay/kernel/` 现在是唯一的实现。原型里唯一有独有能力的是 tick 语义，它已经在
`kernel/tick.py` 里；`EvidenceRuleMissing` 搬进了 `kernel/evidence.py`。

---

## 2. 机制来源（按 01 §6.7 / 02 §8）

只采用**协议与语义**。`psycopg` 与 `dulwich` 是**可选适配器**，不进默认依赖树；
没有安装时对应能力显式报 `LedgerUnavailable` / `GitUnavailable`，不静默降级。
每一条都写明抄了什么、砍了什么。

| 需求 | 采用的开源机制 | 处置 | 抄了什么 | 没抄什么 |
|---|---|---|---|---|
| 因果标识 | W3C Trace Context（`traceparent`） | 照搬格式 | `00-<32hex>-<16hex>-<2hex>`、全零非法 | 采样、tracestate、导出器 |
| 不可变寻址 | git object model（blob 哈希） | 照搬寻址 | `sha1("blob <len>\0" + data)`、内容即 id | packfile、tree/commit、工作区 |
| 快照与替换 | git 的不可变对象 + CAS | 参考 | 旧值不符即 `superseded`，不原地覆盖 | 分支、合并、垃圾回收 |
| 动作三态 | durable execution 的 activity 状态机（Temporal 等） | 参考语义 | pending 可查询、终态不可回退、取消留 pending | 持久化引擎、重试调度 |
| 成本核算 | 供应商报价 + 预算台账 | 参考接口 | 先报价后提交、超限显式失败、结算记录 | usage API、OTel 导出 |
| 能力声明 | MCP manifest / driver manifest | 参考 | 稳定名字 + 版本 + 范围 + 逆元声明；注册期静态校验 | 传输协议、工具发现 |
| 事实链 | append-only log + 哈希链 | 参考 | 单序、可重放、改一条即断链 | 分布式共识 |
| 台账底座 | PostgreSQL 18 + psycopg3 | 照搬事务 / 行锁 / 分区 / JSONB | WAL、`SKIP LOCKED`、RANGE 分区、GIN 可加 | 服务部署自动化、连接池 |
| 快照存史 | git tree/commit（dulwich）+ `git worktree` | 照搬对象格式与原语 | 内容寻址、commit 链、detached worktree | packfile、分支合并、GC |
| 证据格式 | DSSE v1.0.2 + in-toto Statement + SLSA v1.2 字段 | 照搬格式 | PAE、subject+digest、resolvedDependencies | 签名、时间戳、布局验证 |
| 被动监控 | Windows RDCW + USN change journal | 照搬 OS API | 在线事件、重启补齐、USN_RECORD_V2 | ETW/ProjFS、拦截 |
| 只读对账 | DuckDB 2.x | 可选照搬 | 直接读 JSONL/Parquet、只读 SQL | 写入、自动同步 |

---

## 3. 语义决定

这些是本实现**自己定下**的、02 没有逐字写出的细节。都是实现决定，不是需求。

1. **授权是数据，不是推断。** `Grant` 由调用方显式构造；没有 grant 就是拒绝。
   `GrantLedger` 不提供"根据目标/来源自动发 grant"的入口。**谁有权发 grant 仍未定**。
2. **快照是读与写的共同前提。** 读返回 `snapshot_id`；写必须带 `expected_blob`
   （`None` 表示"应当不存在"）。当前内容不符 → `Superseded`，不覆盖、不合并。
3. **事实分三类落链**：`OBSERVATION`（看到什么）、`EXECUTION`（做了什么）、
   `VERIFICATION`（独立证据核验了什么）。`EXECUTION` 永远不写成"成功"。
4. **核验只做结构核验。** `ArtifactVerifier` 只能证明"产物字节与证据里的哈希一致"；
   "这个产物是否达成 Goal"没有判定规则，返回 `SEMANTIC_UNRESOLVED`。
5. **预算以整数微单位计。** 报价是上限；结算超过报价是报价违约，显式失败并记账。
6. **取消不收敛。** `cancel` 只把原因写进 pending 记录；动作不会因此变成失败。
7. **路径规范化不碰盘。** 反斜杠统一、`..` 逃出根即拒绝；工作区前缀在规范化后比较。

---

## 4. 模块

```text
src/reassay/kernel/
├── trace.py      W3C traceparent
├── objects.py    git blob 哈希 + 内存对象库
├── state.py      版本化工作区、快照、CAS 写入、rewind_to
├── grants.py     能力登记、Grant、默认拒绝
├── budget.py     报价、预留、结算
├── actions.py    pending / succeeded / failed、租约、过期对账
├── facts.py      追加式、哈希链事实、DSSE 证据字段
├── attestation.py DSSE 信封 + in-toto Statement + SLSA 字段语义
├── bundle.py     证据 bundle 装配、整批摘要、签名 seam
├── evidence.py   证据独立性 + 结构核验（语义核验留白）
├── session.py    统一请求 → 授权 → 执行 → 记账
├── persist.py    git loose object / 快照链 / 事实文件 / 动作台账
├── ledger_pg.py  PostgreSQL 三本台账 + 分区 + 快照索引镜像
├── git_history.py 快照 → git tree/commit；worktree fork
├── time_travel.py 指认 → commit → fork → undo 的最小编排
├── monitor.py    RDCW 在线事件 + USN 重启补齐（Windows）
├── refs.py       ReFS block cloning 受控原语（可选）
├── timeline.py   只读时间线（快照 + 动作 + 事实）
├── interface.py  L6 契约：Instruction 编解码 + Gateway（只做装配）
├── rows.py       ViewState 与各行的形状、到线上 JSON 的编码（不调判定）
├── command.py    指令文本：解析（前缀文法）、`@名字=值` 元数据、写回文本
├── tools/        工具注册表：一个前缀一个文件（`fixed/` + `append/`），写工具自带 `inverse()`
├── commands.py   **forward / reverse 两张表**：指令原文与它的逆指令，同 `action_id`
├── rollback.py   回滚引擎：逆序重放 reverse 表（每条逆指令走同一个 `accept()`）
├── editing.py    三种改法（string replace / insert / line offset）+ CRLF→LF 归一
├── paths.py      目录投影：`list_dir` / `stat_path` / 墓碑可见性
├── replay.py     最小重放指令（把一次改动压成最短的一组指令）
├── permissions.py 三类权限的判据（读 / 写 / 执行）
├── access.py     访问令牌：**token → subject**（摘要入库，明文只出现一次）
├── approvals.py  **待批准队列**：请求 / 决定 / 消费，三个事件只追加
├── search.py     全库检索：**索引是可丢弃缓存**（SQLite FTS5 trigram）
├── secrets.py    机密带（H5）：读入口上的拒绝范围，不是第四类权限
├── changes.py    `ChangeSource`：外部变化的 `watch` / `observe` / `process`
├── engine.py     心跳执行器：一拍 = raise_ → work → settle
├── pulse.py      `Signal`：起跳 / 落地、去重、空拍不进日志
├── tick.py       心跳：两次一组（起跳定基线 / 落地推读点），`ticks.jsonl`
├── tasks.py      task / execution 索引（append-only，denied 也记录）
├── api.py        路由表：`dispatch(method, target, body) → Response`（无 socket、无鉴权）
├── server.py     本地 HTTP 传输壳（token / Host / Origin / 静态文件 / 端口与发现文件）
├── serve.py      命令行入口 `python -m reassay.kernel.serve`
├── appcontainer.py 步骤 7 的 AppContainer 门（ctypes；Low IL 拒绝）
└── cli.py        只读检查 CLI（`python -m reassay.kernel.cli`）
```

依赖方向：`session` 依赖其余模块；`persist` 依赖 `objects`/`state`/`facts`/`session`；
`command` 只依赖标准库（解析是纯函数），被 `interface` 引用；
`tick` 是叶子（只碰自己的 `ticks.jsonl`），被 `rows` 与 `interface` 引用；
`rows` 依赖 `session`/`state`/`tasks`/`tick`，**不被 `interface` 以外的东西引用**；
`ledger_pg` 依赖 `persist`/`session`/`facts`/`actions`/`budget`；
`git_history` 依赖 `objects`/`state`；`time_travel` 依赖 `git_history`/`ledger_pg`/`persist`；
`monitor` 依赖 `state`（路径规范化）；`bundle` 依赖 `attestation`/`facts`；
`refs` 是可选叶子（ctypes）；
`attestation` 是叶子；`timeline` 依赖 `persist`/`state`/`actions`/`facts`；
`interface` 依赖 `session`/`rows`/`timeline`/`grants`；
`api` 依赖 `interface`/`rows`/`session`；`server` 依赖 `api` 并负责 socket；
`serve` 只依赖 `server`（`python -m reassay.kernel.server` 由 `__main__.py` 转给 `serve.main`）；
`appcontainer` 是 ctypes 叶子；`cli` 依赖 `timeline`；`evidence` 依赖 `facts` 与 `objects`；
`access` 是叶子（只依赖标准库），被 `server`（解析身份）与 `api`（发/撤令牌）引用；
`approvals` 也是叶子，被 `session`（未授权时开单）与 `interface`（决定 / 恢复）引用；
`search` 只依赖标准库（PG 后端才要 psycopg），被 `interface` 在写成功后喂、被 `api` 查；
`grants.GrantLog` 只依赖 `grants`，被 `interface`（装载/追加）引用。

### 4.1 持久化（`persist.py`）

只做"重启后还能指认同一段历史"，不做并发与崩溃事务：

| 类 | 落盘形态 | 加载时校验 |
|---|---|---|
| `LooseObjectStore` | git loose object：`objects/ab/cdef…`，zlib，`blob <len>\0` 头 | 解压、头、长度、重算哈希 |
| `SnapshotLog` | 每条快照一行 JSONL | 序号从 0 连续、父链、重算 snapshot id |
| `PersistentFactLog` | 每条事实一行 JSONL，追加后 fsync | 重放并验哈希链 |
| `PersistentActionJournal` | 每次动作状态转移一行 JSONL | 重放、不可变字段一致、终态不可改写 |

`open_kernel(...)` 是组合入口，返回 `(kernel, snapshot_log)`。**写成功时快照
先进入 WAL（`snapshots.jsonl`），再写动作台账与执行事实**：
`Kernel(persist_snapshot=...)` 在 `journal.succeed` 之前调用；写不进 WAL 会把
动作记为 failed 并抛 `SnapshotPersistFailed`，不报告成功（§4.13）。调用方不再
需要、也不应该手工 `snapshot_log.append(...)`。

**WAL 不是 git commit。** 每条写都进 WAL（廉价追加），git commit 存的是全量
快照树，按 `Gateway.checkpoint()` 批量提交（§4.3）；不按心跳逐个 commit。
动作台账通过 `actions_path=` 接入，pending 重启后仍可查询。

`LooseObjectStore.at_git_dir(<repo>/.git)` 的对象可被 `git cat-file -p` 直接读出，
测试 `test_kernel_persist.py::test_loose_store_is_git_compatible` 用 git CLI 核对过。

**边界：** 快照与事实仍不是同一个原子操作，但顺序已经固定为
"WAL → 台账 → 事实"。崩溃可能留下"WAL 已写、事实未写"或"WAL 有尾部、
checkpoint 未覆盖"；不会再留下"台账说成功、任何存储里都没有这个快照"。
pending 动作会留下来。文件路径的 `PersistentActionJournal` 现在支持租约与
过期对账（§4.2）。

### 4.2 PostgreSQL 台账（`ledger_pg.py`）

可选适配器，默认不启用。`PgLedger(dsn).initialize()` 建 schema、三本台账、
默认分区与当月/下月分区；`initialize()` 幂等。

| 表 | 落什么 | 关键点 |
|---|---|---|
| `snapshots` | 快照索引镜像：ordinal / snapshot_id / parent / commit_id | 权威是 git；`rebuild_from_git()` 可从 commit 数据 blob 重建整表 |
| `facts` | 事实链：seq / kind / payload JSONB / payload_text / evidence JSONB / evidence_text / digest | `payload_text` 与 `evidence_text` 保住哈希的逐字输入；RANGE(recorded_at) 分区 |
| `actions` | 动作每次状态转移一行，`(action_id, revision)` 主键 | `action_head` 指向当前 revision；带 `lease_until` / `lease_owner` |
| `budget_entries` + `budget_head` | 预留 / 结算 / 释放只增行；head 保存 limit/spent | 超报价仍记账，异常在事务提交后抛出 |

语义：

- **事实链**追加用 advisory lock + 单事务；加载时重验整条链。载荷不一致会
  断链，不静默修。
- **动作取件**用 `SELECT ... FOR UPDATE SKIP LOCKED`；拿不到行或租约未过期
  都抛 `LeaseHeld`（不是失败）。过期 pending 用 `expired()` 报告，
  `reconcile_expired(succeeded=..., detail=...)` 必须显式给结论；取消仍留 pending。
- **快照索引**不是权威；`PgSnapshotIndex.truncate()` 只删索引，不删 git 对象。
- **预算**沿用 `BudgetLedger` 的内存语义，再把每条 reserve/settle/release
  追加到 PG；重启后从 entries 重建未结算预留。

已知边界：单写者假设（同一进程/连接）；多进程并发只做到行锁串行化，
没有做连接池、重试与分区自动维护。若默认分区已经收下当月行，再补建
同月 RANGE 分区会被 PostgreSQL 拒绝；当前只在 `initialize()` 建当月/下月，
不自动搬迁默认分区里的历史行。

### 4.3 git 存史与 time travel（`git_history.py` / `time_travel.py`）

- `GitHistory.commit_snapshot(snapshot, store=...)` 把快照版本表写成 git tree
  与 commit，commit message 带 `Reassay-Snapshot: <id>` 与
  `Reassay-Snapshot-Data: <blob>` 两个 trailer；同一快照幂等。
- `GitHistory.snapshot_from_commit()` 只读 git 对象即可恢复逐字快照；
  `rebuild_snapshots()` 从 commit 链重建全部快照。
- `GitHistory.fork(snapshot_id, destination)` 用
  `git worktree add --detach <commit>` 从历史快照开独立工作区。
- `Gateway.fork(snapshot_id, name=None)` 先 checkpoint，再把目标锁进
  `<state>/forks/<name>`；名字只保留安全字符，不做路径拼接。HTTP 入口是
  `POST /v1/snapshots/{id}/forks`，前端「Fork」按钮走这条。
- `GitHistory.rebuild_index()` 从 commit trailer 重建 `reassay-commits.jsonl`，
  证明权威方向是 **git → 索引**。
- `TimeTravel.open(state_dir=..., paths=...)` 让工作区对象库直接使用
  `<state>/repo/.git/objects`，不产生第二份对象库。
- `TimeTravel.commit()` 顺序固定为：**先 git commit，再快照 JSONL，再 PG 索引**；
  崩溃只留孤儿对象，索引可重建。
- **commit 是 checkpoint，不是每条写**：`Gateway.checkpoint()` 把 WAL 里尚未
  进 git 的快照按序批量写成 commit（同一快照幂等）；测试
  `test_kernel_checkpoint.py` 断言"三次写 + 一次 checkpoint = 四个 commit
  （含初始快照），再 checkpoint 不新增"。恢复 = 最近 checkpoint + WAL 尾部。
- `TimeTravel.undo()` 只撤销**当前快照**：用 `VersionedWorkspace.rewind_to(parent)`
  产生一个新快照（历史只作废不删除），再 commit 成新 commit。撤销历史中间节点
  被显式拒绝；先 fork 再处理。

**没做**：`--at-op` 的继续写、分歧操作（divergent op）表示、重算分支、
补偿执行、冲突仲裁。`rewind_to` 是状态层原语，不检查 grant；外部副作用的
撤销仍必须走 L4 的授权与逆元执行。

### 4.3x 已删：`replay.py` / `policy.py` / `query.py`

三个模块整段删掉了（2026-10-30，`fd0cfa9`）。它们有过、没接进来的东西：

- **`replay.py`**（284 行）：`ReplayStore` 按 `sha256(原始请求字节):attempt` 追加 JSONL，
  同键不同响应报 `ReplayConflict`；`compare_wire` 分三粒度报告（DFAH 语义）。
  **现在的位置**：06 §5 —— "每一步能复原"靠的是**存原始指令文本 + 基线快照**，
  重放就是把那行文本再送进同一个入口，不需要第二套 wire 记录。
- **`policy.py`**（384 行）：纯 Python 的 Cedar 形状子集（permit/forbid、默认 deny、
  forbid 覆盖 permit、模板链接即可撤销授权、`validate(registry)`）。
  **现在的位置**：`grants.py` 的直白规则链。判定策略本身仍未定（01 §6.3）。
- **`query.py`**（159 行）：DuckDB 只读对账（`summary` / `pending` / `recent_facts` /
  `export_parquet`）。**现在的位置**：`/v1/view` 与 `cli.py`。

判定标准是**能不能从调用链证明它存在**，不是有没有测试。

---

### 4.4 证据格式（`attestation.py`）

- DSSE v1.0.2 PAE：`DSSEv1 <len(type)> <type> <len(payload)> <payload>`；
  信封 JSON 用 base64 保存 payload 与 signature。
- in-toto Statement：`subject`（name + digest）+ `predicateType` + `predicate`。
- SLSA provenance v1.2 字段语义：`buildDefinition`（external/internal parameters、
  `resolvedDependencies`）与 `runDetails`；`builder.id` 只作为字段，不引入信任集中点。
- `Fact.evidence` 存信封 JSON 文本；有证据时证据进哈希链，没有证据的旧事实
  仍按旧公式验链。

**没做**：签名（sigstore）、RFC 3161 时间戳、布局验证（in-toto layout/link）；
这些按 04 §8 的步骤 8 阈值触发。

### 4.5 只读时间线与 CLI（`timeline.py` / `cli.py`）

`Timeline.open(state_dir=..., paths=...)` 只读加载状态目录，提供
`history()` / `diff()` / `latest_diff()` / `pending()` / `recent_facts()` / `summary()`。
它**不创建文件、不追加、不修改**；空目录只会得到内存里的空基线。

```powershell
python -m reassay.kernel.cli --state .reassay --paths docs status
python -m reassay.kernel.cli --state .reassay --paths docs history
python -m reassay.kernel.cli --state .reassay --paths docs diff <before> <after>
python -m reassay.kernel.cli --state .reassay --paths docs pending
```

这不是产品交互面——产品面只有网页。它只是让"现在在哪、历史是什么、谁还没收敛"
在终端里可读，给排障和脚本用。

### 4.6 竞争反馈（`session.ConflictFeedback`）

2026-10-29 用户补充：**race 的默认接收者是反馈，不是人类**。

- `Kernel.submit` 在基线过期（`STALE_SNAPSHOT`）或 CAS 失败（`SUPERSEDED`）时
  返回 `Result.status = DENIED` + `Result.feedback`；
- `ConflictFeedback` 带 `kind/path/base_snapshot/current_snapshot/expected_blob/
  actual_blob/retryable/detail`，正好够发起方重读后重试；模型可以受理；
- 反馈同时写进 `DENIAL` / `FAILURE` 事实的 payload，时间线可审计；
- **不按来源分叉**（X-7），也不写"human_pending"；只有反馈无法收敛或涉及
  不可逆外部效应时，才进入"暂停 + 双方审计"的语义冲突路径。

### 4.7 被动监控（`monitor.py`）

- `WindowsDirectoryMonitor`：`ReadDirectoryChangesW` 后台线程 + 缓冲区解析，
  在线事件转成 `FileEvent`；只感知，不拦截。
- `UsnJournal`：`FSCTL_QUERY_USN_JOURNAL` / `FSCTL_READ_USN_JOURNAL` +
  `USN_RECORD_V2` 解析，做重启补齐；文件名与父引用保留，完整路径由调用方解析。
- `InMemoryMonitor` 是测试/回放源；非 Windows 显式 `MonitorUnavailable`，
  不静默退回轮询。
- 本机实测：RDCW 在线冒烟与 `C:` 的 USN 查询都通过；**尚未接**"读后被他人
  修改"的工作区读守卫（X-11 的消费端）。

### 4.8 证据 bundle（`bundle.py`）

- `EvidenceBundle.from_facts()` 收集带 `Fact.evidence` 的事实，解析 DSSE 信封，
  对整批事实摘要（subject）只做一次；
- `sign(signer, keyid)` / `verify(verifier)` 是**注入式 seam**：签名机制
  （sigstore、本地密钥、HSM）由外部提供；
- 有签名但没有 verifier 时抛 `BundleVerificationUnavailable`，**不把
  "有签名字节"说成"已验证"**；
- JSON 往返会校验整批摘要；篡改任何信封或时间戳都会被发现。

**没做**：sigstore 证书/OIDC、RFC 3161 时间戳、in-toto layout/link 验证；
这些是步骤 8 的外部审计配件。

### 4.9 ReFS block cloning（`refs.py`）

- `is_refs(path)` 只读查询卷文件系统名；
- `clone_file(src, dst)` 只在源/目标都在 ReFS 卷上时发
  `FSCTL_DUPLICATE_EXTENTS_TO_FILE`，否则 `RefsUnavailable`；
- 不做 NTFS 上的"悄悄普通复制"；本机无 ReFS 卷，所以正向测试显式跳过。
- 它是 fork 物化的**可选加速**，不是 fork 语义的替代；git worktree 仍是默认。

### 4.10 L6 接入契约（`interface.py` / `rows.py` / `web/`）

**唯一写入口是一条 `Instruction`**；前端只编译，不判定、不持有权威状态。

| 件 | 作用 |
|---|---|
| `Instruction` | source / subject / capability / target / arguments / version / snapshot / expected_blob / idempotency_key / trace；**严格解析，未知字段整体失败** |
| `Instruction.to_request()` | 编译成内核 `Request`，之后与 CLI、未来的 web 完全同一条路径 |
| `Gateway.open` | 打开状态目录，装入 `grants.jsonl`（**已发出的授权**，不是前端状态）；文件不存在等于没有授权 |
| `Gateway.submit` | 返回 `Result`，含 `ConflictFeedback`；denied 不吞 |
| `ViewState` | 当前快照、历史（含每步 diff）、pending、最近事实；**`versions` 只含可见版本**（墓碑不上线，`paths` 同样） |

前端只做三件事：编译指令、读 `ViewState`、显示 `Result`。网页（`web/`，TypeScript）
就是它唯一的形态：

- 写文件用 `write` / `edit` / `insert`，编辑页把"选区替换 / 删行 / 插行"编译成指令文本，
  撤销是**把逆指令再发一遍**（`web/src/edit/humanEdit.ts`）；
- 竞争返回 `stale_snapshot` / `superseded` 时，前端用当前快照与当前 blob 重编译同一条
  指令——**race 默认回到发起方**（`ConflictFeedback.retryable`）；
- `checkpoint` 把 WAL 里未提交的快照批量写进 git，**不是每条写自动 commit**。

**不做的**：多客户端并发、密码登录与多用户。身份已经接上（每个客户端一条令牌），
但**没有登录页**——本机页面直接读 `web-token.txt`。

### 4.11 AppContainer 门（`appcontainer.py`）

步骤 7 的原语：`CreateAppContainerProfile` + `PROC_THREAD_ATTRIBUTE_SECURITY_CAPABILITIES`。
`probe()` 是**实测**，不是能力声明。

**2026-10-29 的 HRESULT 追查（修正了上一版结论）**：第一次调用返回 `0x80070005`，
但根因不是 API 不可用，而是**调用进程处于 Low 完整性**——`.venv` 被打了 Low
标签，Python 以 Low IL 运行。改用 Medium+ 解释器后：

```text
CreateAppContainerProfile              → S_OK
CreateProcess(security capabilities)   → 0
```

修复是环境动作、不进仓库：`icacls .venv /setintegritylevel "(OI)(CI)Medium" /T`。
`probe()` 现在会在失败时读取当前进程的完整性级别；Low IL 会直接在 `detail`
里给出这条修复提示，而不是只说"没有权限"。

**正向验证**：`AppContainerSandbox.run(["cmd.exe","/c","echo hello > out.txt"])`
在容器内写出文件；死循环命令被超时终止。`test_kernel_appcontainer.py` 的正向
用例现在真实运行（不再 skip）；不可用环境仍 skip。

**仍然保留的边界**：不可用即拒绝，不降级为裸跑；AppContainer 是 partial，
硬链接等别名逃逸仍在，是否可接受属 01 §6.3 的未定项，本模块不代答。

### 4.12 本地 HTTP 与浏览器客户端（`api.py` / `server.py` / `serve.py` / `web/`）

**传输是壳，语义仍是同一套。** 2026-10-30 起，**前端只送 `user_id` + 指令文本**，
服务端负责解析、翻译、钉基线、授权、执行、记账：

| 方法 | 路径 | 说明 |
|---|---|---|
| `POST` | `/v1/commands` | body = `{user_id, command}`，返回 `Result`（**唯一写入入口**） |
| `GET` | `/v1/view?facts=N` | 返回 `ViewState` |
| `GET` | `/v1/snapshots/{id}/files/{path}` | 读快照里的文件字节（等价于 `read` 指令；批量视图仍走这里） |
| `POST` | `/v1/checkpoints` | 显式 checkpoint，返回 commit |
| `POST` | `/v1/tasks` | 建 task |
| `GET` | `/v1/tasks/{id}` | task 的**全部** execution（不受 view 50 条限制） |
| `GET` | `/v1/executions/{id}` | 单条执行审计，含完整 instruction **与原始指令文本** |
| `POST` | `/v1/snapshots/{id}/forks` | checkpoint 后把快照 fork 到 `<state>/forks/<name>` |
| `GET` | `/v1/health` | 契约版本（`contract` / `command_contract`）、状态目录、当前快照 |
| `POST` | `/v1/backtests` | 一次回测（快照 → fork → 换工具 → 重跑 → diff → 归因） |
| `POST` | `/v1/experiments` | **一键跑完一场实验**：起点 × 数据集（历史重放 / 拟合数据 / benchmark）× 变量，基线 + 各臂一次交齐，带内容级 diff |
| `GET` | `/v1/experiments/variants` | **能换什么**：变体表（名字 + 换掉哪个能力 + 换上之后什么可观察地为真） |

**`variables` 只收变体名，不收代码。** 变体表在
[`variants.py`](../src/reassay/kernel/variants.py) 里写死；表外的名字返回
400 `unknown_variant`。这不是小气：一旦这个字段能指向任意实现，
`POST /v1/experiments` 就是远程代码执行。

**语义结果永远 200**：`denied` / `failed` 是正常业务结果，body 的 `status` 才是
权威；4xx 只表示格式/鉴权/路由错误——**解析或翻译失败也走 4xx**（`invalid_command`
/ `unknown_command`），因为那时什么都没发生。这样浏览器不会把竞争反馈当成网络故障。

**这一个文件拆成了三件事**（2026-10-30 精简）：`api.py` 是路由表与 JSON 编码
（`dispatch(method, target, body) → Response`，无 socket、无鉴权）；`server.py` 是传输壳
（token、Host/Origin、慢客户端、静态文件、端口与 `server.json`）；`serve.py` 是命令行入口，
`python -m reassay.kernel.server` 仍可用（`__main__.py` 转给 `serve.main`）。
`/v1/instructions` **已删**——写入入口只有一条，旧形状不再维护，`404` 有测试钉住。

**本地安全信封**（回环不是安全边界）：

- 只绑 `127.0.0.1`，端口由系统分配，写进 `<state>/server.json`；
- 启动时确保有一条 `human:web` 令牌（`tokens.jsonl` 里存摘要，明文落 `web-token.txt`），
  同一份明文写进发现文件与首页 `<meta name="reassay-token">`；每个请求按摘要解析出 subject，**body 里的 `user_id` 只能与它相同**；
- `Host` 只接受 `127.0.0.1:<port>` / `localhost:<port>`（挡 DNS rebinding）；
- `Origin` 不在白名单直接 403；默认只看同源，开发期用 `--allow-origin`；
- 强制 JSON POST、`Content-Length` 上限 1 MiB、拒绝 chunked；
- 慢客户端有 30 s socket 超时：声明了 `Content-Length` 却不发 body → `408` 并关闭连接，
  不会永久占住一个线程；body 超限 → `413`；未知快照 / 不存在文件 / 越界路径 → `404`。
  这些是传输错误；**语义拒绝仍然是 200**；
- `X-Frame-Options: DENY` + `frame-ancestors 'none'`。

**浏览器客户端**：`web/` 是 TypeScript + esbuild，构建产物 `web/dist` 入库，
所以没有 Node 也能直接起服务。**2026-11-03 起是五张脸 + 一个 legacy 工作台**：

| 路径 | 是什么 |
|---|---|
| `/assay` | **Assay**：监视器式回放（快照链 + 步内 diff + 证据对齐）；任务集 / 只读维度 / 策略摘要；Eval 只有派生计数 |
| `/edit` | **Edit**：VS Code 结构的编辑器（48 活动栏 / 300 侧栏 / 35 标签条 / 22 状态栏），人类编辑 → 指令，撤销 = 发逆指令 |
| `/brief` | **Brief**：Workspace + Sessions(task) + 真实 instruction stream + composer；模型选择是明确占位 |
| `/search` | **Search**：查所有曾经存在过的内容（U-3），命中带 `tick / path / snapshot` |
| `/authority` | **Access**：审批（approve/deny/run once）、授权、令牌 |
| `/` | **legacy ops 工作台**：历史 / 快照详情 / 当前状态三栏，是工程参考，不是任何一张脸的方向 |

共同纪律：**不在前端缓存权威状态**，每次渲染来自 `/v1/view`；文件内容一律走
`/v1/snapshots/{id}/files/{path}`；写入仍走 instruction 与授权；「Fork」会把选中快照
checkpoint 后开到 `<state>/forks/<name>`，只做检查/外部继续，不复制 ReFS 或第二套对象库。
规格与验收见 [design/interaction-spec.md](design/interaction-spec.md)。

![任务与执行](assets/tasks.png)

收件箱/挂起模型仍未做：`hangup` 有状态与派生规则，但还没有产生它的入口。

**预览骨架（2026-10-29，纯前端）**：`/preview` 把主流 agent 工作台的结构先搭出来：
左侧 project/session/新建，中间消息流 + provider/model/思考强度/附件，右侧浏览器/任务追踪/
任务发布，顶部切对话与 IDE。左侧还可以切到**工作区时间线**：按 metronome tick 列出当前
project 最近 20 拍，支持按 task / intent / 标题搜索，按今天、7 天、全部或具体日期以及
步骤类型筛选；选中一拍看改动文件、读取记录和这一拍的记录。**不调用后端 API**，数据在
`web/src/preview/fixtures.ts`；渲染层只读 `PreviewState`、只发 `PreviewAction`，
`PreviewStore` 是以后接后端的稳定边界。它不碰 `tasks.jsonl` / `Instruction` 的语义，
也不假装调用模型。详见 [`web/src/preview/README.md`](../web/src/preview/README.md)。

![预览骨架](assets/preview.png)

![工作区时间线](assets/preview-timeline.png)

![一拍详情](assets/preview-tick.png)

![预览骨架 IDE](assets/preview-ide.png)

![浏览器工作台](assets/webui.png)

**不做**：REST 资源树、WebSocket、TLS、多用户、HTTP 层自动 checkpoint。
`dispatch()` 不碰 socket，将来加 stdio 是同一函数的第二个适配器。

### 4.13 Electron 桌面壳（`desktop/`）

**薄到只做进程生命周期。** Electron（Chromium；与 VS Code 同族）；窗口内容仍是
`http://127.0.0.1:<port>`，不复制前端、不复制内核。2026-11-02 起替换原先的
Tauri / WebView2 壳（DSH Low IL 下 WebView2 易 `E_ACCESSDENIED`）。

```text
electron .
  → 找仓库根（REASSAY_ROOT 或向上找 pyproject.toml）
  → uv run python -m reassay.kernel --state <state> --paths <paths> --bootstrap-grants
  → 等 <state>/server.json
  → BrowserWindow.loadURL(url)
  → 退出时 taskkill /PID <uv> /T /F，删 server.json
```

- 启动参数用环境变量：`REASSAY_STATE`、`REASSAY_PATHS`（`;` 分隔）、`REASSAY_ROOT`；
- 服务日志写 `<state>/desktop-server.log`，启动失败显示在加载页；
- **没有捆绑 Python**：依赖仓库与 `uv`，打包是后续独立任务；
- **单实例锁**：`app.requestSingleInstanceLock()`；第二个实例把已有窗口提到前台。

![桌面壳](assets/desktop.png)

### 4.14 任务与执行记录（`tasks.py`）

**task 是人类可读的索引，不是授权。** 一条 instruction 对应一条 execution；
`execution_id` 在 `Gateway.submit` 入口生成，早于授权判定，所以 denied 也有 id，
也能挂回 task。task 不存状态，状态从 execution 派生：

| execution 状态 | 含义 |
|---|---|
| `succeeded` | 执行方报告完成（仍不等于核验通过） |
| `failed` | 执行了但失败 |
| `denied` | 授权/范围拒绝，副作用没发生；算 task 的失败 |
| `hangup` | 挂起/中断，结果未决；不等于失败 |

派生规则：有 `hangup` → task `hangup`；否则有 `denied`/`failed` → `failed`；
否则有 execution → `succeeded`；没有 → `open`。

存储是 `<state>/tasks.jsonl` 的 append-only 文本，一行一个 task 或 execution。
execution 保留完整 instruction（含 arguments），所以能在事后调回；task 只持有
`execution_id` 索引，不复制指令。HTTP 侧：

- `POST /v1/tasks` `{"name": "debug login"}` → task；
- `POST /v1/commands` 的 body 可带 `task_id`，那条执行就归到这个 task；
- `GET /v1/view` 返回 `tasks` 与最近 50 条 `executions`；
- `GET /v1/tasks/{id}` 返回 task 与**全部** execution；
- `GET /v1/executions/{id}` 返回单条执行，含完整 instruction（审计用）。

浏览器工作台顶部有任务选择/新建，右栏「执行」显示当前任务的最近记录；
「任务」标签页总览全部 task，点开单条 execution 可看完整指令与结果。
denied 也会出现在这里，并把任务标成失败。executor/workflow 仍未建表——等有真实
执行结构再接，不提前抽象。

---

### 4.15 身份与授权管理（`access.py` / `grants.GrantLog` / `api.py` / `web/authority`）

**问题**：`user_id` 是请求体里的自称，而服务端只有一个共享 bearer token。授权判得再细，
只要"我是谁"是客户端说的，模型就能把自己写成 `human:web`。判定层假设 `subject` 可信——
这一层就是让那个假设成立。

```text
Authorization: Bearer rt_…  → sha256 → tokens.jsonl → subject
                                        │
Api.dispatch(subject=…)  ───────────────┘
  → 内核：静态范围 → 权限层 → GrantLedger（默认拒绝）→ 执行 → 记账
```

| 件 | 作用 |
|---|---|
| `access.AccessToken` | `token_id / name / subject / digest / issued_at / expires_at / revoked_at`；**没有明文字段** |
| `access.TokenLedger` | `issue()` 返回 `(行, 明文)`（明文只此一次）、`resolve()` 按摘要查（过期/撤销都返回 `None`）、`revoke()` 追加事件 |
| `access.is_administrator` | 只有 `human:` 能发/撤授权；`model:` 403 |
| `grants.GrantLog` | 两个只追加文件：`grants.jsonl`（授权）与 `revocations.jsonl`（撤销）；加载时先装授权再盖撤销 |
| `Gateway.issue_grant / revoke_grant / grants` | **先落文件、再进台账、最后写一条 `AUTHORIZATION` 事实** |
| `Api` 的 `/v1/grants`、`/v1/tokens`、`/v1/me` | 列 / 发 / 撤；`/v1/me` 告诉前端自己是不是管理员 |
| `web/authority`（`/authority`） | 授权页：我是谁、授权表、令牌表、发/撤表单；非管理员只读 |

**顺序为什么是"文件 → 台账 → 事实"**：文件是重启后的唯一来源。先落它、再让内存认；
两者之间崩掉，最坏是"文件里有、内存没有"（重启即恢复）。反过来是"内存允许、重启后消失"，
那是**权限凭空出现**。

**没做的**：待批准队列（被拒即终止）；通用授权策略引擎（01 §6.3 仍然留白，这里只回答了
本机场景：人坐在机器前，人发 grant）。

---

### 4.16 待批准队列（`approvals.py`）

**问题**：没有授权就 `denied` 然后结束。模型想写一个没授权的路径，只有"失败 → 人去改
`grants.jsonl` → 重试"这一条，中间没有"等人回答"的位置。

形状照 Kubernetes CSR（[证据](../research/evidence/p0-1-approval-queue.md)）：

| 件 | 作用 |
|---|---|
| `Approval` | 一条请求 + 它收到的决定与消费；**状态由 `state_at(now)` 投影**，没有可变状态列 |
| `ApprovalLog` | `approvals.jsonl` 三个事件：`requested` / `decided` / `consumed`；只追加 |
| `command_digest` | 指令原文的 sha256：执行前比对，挡"批了 A、执行 B" |
| `Kernel._request_approval` | 未授权时开单（同一主体 + 同一指令不重复开） |
| `Kernel._permit_problem` | `resume` 前的校验：状态 / 主体 / 能力 / 目标 / 摘要，五项全对才放行 |
| `Gateway.resume_approval` | 用**审批记录里的原文**、以**申请人的身份**再交一次，成功才消费 |
| `/v1/approvals`、`/v1/approvals/<id>/decide`、`…/resume` | 列表 / 决定 / 恢复 |
| `/authority` 的 Approvals 面板 | 人点 Approve / Deny / Run once |

**为什么状态是投影**：文件里只有事件。过期不写 `expired` 行，读取时按 `now` 算——
一旦写成字段，它就变成"可以争论"的状态，而事件是"发生过"的事实。

**批准 ≠ 授权**：`resume` 绕过 `GrantLedger` 一次，`AUTHORIZATION` 事实里
`grant_id=None`、`approval_id` 有值。两条线各自回答"长期允许什么"与"这一次为什么可以"。

**没做的**：批准权按路径细分（能力表是指令前缀表，放不进一个没有处理器的
`approval.decide`）；`auto approved` / `break-glass`。

---

### 4.17 检索索引（`search.py`）

**问题**：U-3 要求"给一个词，在所有曾经存在过的内容里找到它，并指出什么时候"。
`api.py` 里 `search` 曾经出现 0 次。

```text
blob(digest, body)                      倒排 / trigram：词出现在哪些 blob
occurrence(digest, tick, path, snapshot) 这些 blob 在哪一拍、哪个路径出现过
```

| 决定 | 理由 |
|---|---|
| 索引**独立文件**（`<state>/index/search.db`），不进事实链 | 它是派生物：删掉重建，不影响历史 |
| 同一 digest 只索引一次 | 内容寻址：同样内容出现在第 3、7、12 拍是三行坐标、一份正文 |
| 短查询（<3 字符）走 `LIKE` | FTS5 trigram 的最小匹配是 3 个码点，中文两字词比它短 |
| 写成功后才索引，**索引失败不影响写** | 索引坏了 = 搜不到，不是写不进去 |
| 墓碑内容照样可搜 | "曾经存在过"就是 U-3 的判据 |
| **现在只有 SQLite** | 用户 2026-11-03："先用 sqlite 做全部开发，以后再迁徙"；协议 + `open_index()` 是迁徙接缝 |

**重建**：`POST /v1/search/rebuild` 遍历快照、**只给每拍变了的路径记一条坐标**（与实时写入同一口径，
否则同一文件的坐标会随拍数膨胀）。**没做的**：分词与相关性排序（现在是子串匹配）。

---

### 4.18 重建（`persist._replay_forward` + `Kernel.replay`）

**问题**：`Gateway.open` 以前每写一次都往 `snapshots.jsonl` 追加一整张"路径 → blob"表
（虽然只是 manifest，不是正文），重启才拿得回状态。用户 2026-11-03 定的是
"**snapshot 功能保留，但不是每一步必须储存**"。

现在三件事：

| 件 | 行为 |
|---|---|
| 写 | **只进 forward 表**；`snapshots.jsonl` 不增长 |
| checkpoint | 把 WAL 里还没有的快照按链序补齐（**整段补**，只补当前会让 parent 断链），并提交 git |
| 打开 | 从最后一个快照起，**按 forward 表逐条重放**；每条比对 `snapshot_after`，不等即 `ReplayDivergence` |

**重放不是授权**：`Kernel.replay` 用 `submit(..., replay=True)`，跳过 grant、journal、
事实、快照与两张表的写入——这些在第一次执行时已经发生过。重放失败（被拒或摘要不等）
就抛 `ReplayDivergence`，**不会给出一个错的世界**。

**顺手修掉一个真 bug**：`JSONLCommandLog._load()` 调的是 `self.record`，而子类的
`record` 会往文件追加——**每重开一次，两张表翻一倍**。现在加载走父类的内存版
（`CommandLog.record`）。这个 bug 以前没暴露，是因为没有"重开"这条路径。

**没做的**：重放失败后的修复命令（现在只能人看日志）；跨 checkpoint 的并行重放。

---

### 4.19 拍号全局化（`tick.TickClock` / `uuid7`）

**问题（2026-11-01 起记着的那条错）**：`Tick.index` 是**每个 `ticks.jsonl` 自己数的**，
所以两个状态目录的"第 3 拍"是两个时刻。用户 2026-11-03 批准改法（"P0-4我赞同"）。

| 件 | 现在的样子 |
|---|---|
| 存储 | `(wall_ms, logical)`：物理毫秒 + 同毫秒计数，**严格单调**；HLC 规则与 CockroachDB `NowAsClockTimestamp` 一致 |
| 对外标识 | `tick_id`：**UUIDv7**（48 位毫秒 + 版本 7 + 12 位计数器），词典序即时间序 |
| 分配 | `<state>/clock.json` 存高水位；读-比-写在同一把锁里（单机写者串行 = 全序） |
| 回退 | 容忍 2 s（NTP step 会拨钟）；超过 5 min **主动失败**，不把未来钉在错的高水位上 |
| 重启 | `clock.json` + `ticks.jsonl` 里见过的最大对一起抬高水位；不带这两个字段的老记录是 `None` |
| `index` | **不变**：仍是本目录内的序号（显示与排序用）。全局先后看 `(wall_ms, logical)`，**两者别混** |

**为什么不是纯时间戳**：Windows 的 `time.time()` 在 Python 3.11 是粗粒度
（`GetSystemTimeAsFileTime`），同一毫秒内多次起跳是常态；只靠时间戳会给出相等甚至
倒流的号。`logical` 就是为这件事存在的。

---

## 5. 对判据的落点

| 判据 | 代码位置 | 测试 |
|---|---|---|
| H1 提案不是事实 | `facts.record_execution` 与 `facts.record_verification` 分开；`evidence` 只返回结构结论 | `test_kernel_evidence.py` |
| H2 目标不是授权 | `grants.GrantLedger.authorize` 默认拒绝（**唯一一套判定**；`policy.py` 已删） | `test_kernel_grants.py` |
| H3 做了不是做对了 | `actions.ActionState` 终态 + `VERIFICATION` 独立事实 | `test_kernel_actions.py`、`test_kernel_session.py` |
| X-3 全量寻址 | `objects` 的 blob id；`facts.Fact.previous` 链 | `test_kernel_objects.py`、`test_kernel_facts.py` |
| X-5 指认快照 | `state.ReadResult.snapshot_id`；写请求必须带 `expected_blob` | `test_kernel_state.py` |
| X-6 不静默替换 | `state.VersionedWorkspace.write` 抛 `Superseded` | `test_kernel_state.py` |
| X-2/X-11 差异只读 | `state.diff` 只描述 added/modified/removed，不改历史 | `test_kernel_state.py` |
| X-11 读版本 | 读可钉住任意历史快照；写拒绝过期快照 | `test_kernel_state.py` |
| X-12 成本先核算 | `budget.reserve` 必须带 `Quote`；无报价/超限显式失败 | `test_kernel_budget.py` |
| X-3/X-11 持久历史 | `persist` 的快照链与事实链可重启恢复，历史快照仍可读 | `test_kernel_persist.py` |
| 只读检查 | `timeline`/`cli` 不创建、不追加、不修改状态目录 | `test_kernel_timeline.py`、`test_kernel_cli.py` |
| R-3.2 结构性判定点 | `actions` 与 `evidence` 的类型边界，可被 mutation 杀掉 | 全部 kernel 测试 |
| 04 步骤 1：PG 三本台账 | `ledger_pg.PgLedger` / `PgFactLog` / `PgActionJournal` / `PgBudgetLedger` | `test_kernel_pg.py` |
| 04 步骤 1：DSSE 证据字段 | `attestation` 信封；`Fact.evidence` 进哈希链 | `test_kernel_attestation.py` |
| 04 步骤 2：租约对账 | `ActionJournal.claim/expired/reconcile_expired` 与 PG 行锁 | `test_kernel_actions.py`、`test_kernel_pg.py` |
| 04 步骤 4：git 存史/fork/undo | `git_history.GitHistory`、`time_travel.TimeTravel` | `test_kernel_git.py`、`test_kernel_time_travel.py` |
| 04 §5.1 权威方向 git → PG | commit trailer 可重建索引；`PgSnapshotIndex` 可 truncate 重建 | `test_kernel_git.py`、`test_kernel_pg.py` |
| race 默认反馈 | `session.ConflictFeedback`；`Result.feedback`；不默认 human | `test_kernel_conflict_feedback.py`、`test_kernel_session.py` |
| 04 步骤 5：被动监控 | `monitor.WindowsDirectoryMonitor` / `UsnJournal` / 解析函数 | `test_kernel_monitor.py` |
| 04 步骤 8：证据 bundle | `bundle.EvidenceBundle` 整批摘要 + 签名 seam | `test_kernel_bundle.py` |
| 04 步骤 9：ReFS 物化 | `refs.is_refs` / `refs.clone_file`（受控原语） | `test_kernel_refs.py` |
| L6：指令唯一入口 | `interface.Instruction` 编解码；`Gateway.accept` 走后端五步，`Gateway.submit` 编译成 `Request` | `test_kernel_interface.py`、`test_kernel_command.py` |
| 界面不持有状态 | `ViewState` 每次从 Kernel/Timeline 重读；前端不写状态目录 | `test_kernel_interface.py` |
| **身份**：令牌 → subject | `access.TokenLedger` 存 sha256；过期/撤销都不认；body 自称别的 subject → 403 | `test_kernel_access.py`、`test_kernel_authority_api.py`、`test_kernel_server.py` |
| **授权可发可撤** | `grants.jsonl` + `revocations.jsonl` 只追加；`human:` 才能发；发/撤各留一条 `AUTHORIZATION` 事实 | `test_kernel_access.py`、`test_kernel_authority_api.py` |
| **待批准队列** | 未授权开单并回 `approval_id`；互斥终态、不能自批、过期读时算、摘要绑定、一次消费 | `test_kernel_approvals.py`、`test_kernel_authority_api.py` |
| **拍号全局（P0-4）** | `(wall_ms, logical)` 单调、UUIDv7 是身份、时钟回退有容忍与硬停 | `test_kernel_tick_clock.py` |
| **重建（P0-3）** | 写只进 forward；checkpoint 才补快照；打开时重放到当前，逐条比对 `snapshot_after` | `test_kernel_rebuild.py`、`test_kernel_checkpoint.py` |
| **检索（U-3）** | 索引是缓存：同内容一次、坐标每拍一条、墓碑仍可搜；中英文子串都命中；`GET /v1/search` | `test_kernel_search.py`、`test_kernel_server.py` |
| 崩溃顺序 | `Kernel(persist_snapshot=...)` 在 `journal.succeed` 之前；失败抛 `SnapshotPersistFailed` | `test_kernel_commit.py` |
| WAL 与 checkpoint 分离 | 每条写只进 `snapshots.jsonl`；`Gateway.checkpoint()` 批量 commit | `test_kernel_checkpoint.py` |
| 04 步骤 7：OS 门 | `appcontainer.probe` / `AppContainerSandbox` 显式拒绝 | `test_kernel_appcontainer.py` |
| L6：HTTP 接入 | `api.Api.dispatch` 与 socket 分离（`server._Handler` 只管字节）；Host/Origin/token 三层校验；旧 `/v1/instructions` 已删且有 404 测试 | `test_kernel_server.py` |
| 浏览器客户端 | `web/src/*.ts`：指令文本、反馈、快照/差异/事实/待办 | 手工冒烟 + 截图 `docs/assets/webui.png` |
| 桌面壳 | `desktop/main.mjs`：拉服务、等 `server.json`、导航、清理进程树 | 手工启动 + 窗口截图 `docs/assets/desktop.png` |

---

## 6. 留白（明确不实现）

| 留白 | 卡在 | 现在的行为 |
|---|---|---|
| **机密不可读（H5）** | 01 §3、§8.10、§8.11；机密范围的内容与维护者未定；间接读取的挡法未比较 | **完全没有实现**。`read` 能力、bash 输出、`/v1/snapshots/{id}/files/{path}` 路由、快照收录、事实落盘都没有机密判断；`docs/` 下任何文件都能进快照与事实。这不是"没做完"，是**这一层还不存在** |
| **内核不可改的路径检查（H6）** | 01 §3；需要遍历全部入口，尚未设计 | 五项语义各自成立（默认拒绝、CAS `superseded`、事实链、WAL 先于台账、一拍一快照的意图），但**没有一条测试在验"不存在绕过路径"**；H6 目前是纪律，不是被钉住的判定点 |
| **裁决默认给人（X-14）** | 01 §4；待裁决队列与前端裁决面板未建 | 现状相反：`ConflictFeedback` 直接回发起方，前端给「基于当前快照重试」按钮。**没有"报错给人"的通道** |
| **执行能力（最小 bash 路径）** | 01 §6.3、§8.12；形态已定（名义工具 + 解析器 + 注册表，见 [契约](research/minimal-tools-contract.md) §3.4） | kernel **没有 exec 能力**（`session.py` 只登记 `read`/`write`）；**没有 argv 执行路径**。2026-10-30 已补**文本解析器**（`command.py`，与 bash 同一份前缀文法）与前缀参数表，但表里只有 `read` / `write`——**注册表与 argv 执行仍未做**；原型 `runners.run_bash` 走 `shell=True`，与被否掉的做法一致，不会被复用 |
| **`edit` 能力** | [最小工具契约](research/minimal-tools-contract.md) 给了参数级形态（`path` + `edits[]{old_text,new_text}` + `expected_sha256`）；实现未做 | kernel **没有 `edit` 能力**，只有 `write`（整份覆盖）；`edit_no_match` / `edit_not_unique` / `edit_overlap` 三个错误码都不存在 |
| **`read` 的 `offset` / `limit`** | 契约已定（1-based，缺省 1 / 2000，硬上限 2000 行 50 KiB） | `read <path> [offset] [limit]` 的**参数已经能被解析并进入 `arguments`**，但内核的 `read` 处理器仍**只返回全文**——分段还没实现 |
| **CAS 基线用哪个指纹** | 契约写 `expected_sha256`，内核现有 `expected_blob`（git blob id）。**两者语义不同源，必须二选一** | 内核用 `expected_blob`；`write` 已按它工作 |
| **工具返回值入记录前的机密判定** | H5 + X-13；要在 `read` / `bash` / `edit` 三个返回点各挡一次，挡法未比较 | **一个都没有**。工具结果直接进事实与上下文 |
| ~~**tick 粒度索引（heartbeat 并发）**~~ | 01 §6.1（**两次一组，每次看起跳**）、§8.13 | **2026-10-30 已落**：`tick.py` + `ticks.jsonl`，`Gateway.liftoff()/land()`；`accept()` 有打开的拍就用**拍初快照**做基线，拍内第二次写拿到 `stale_snapshot`（这就是"每次看起跳"）。**2026-11-01**："谁起跳/落地"已定——**engine 随应用启动**（`pulse.py` + `engine.py`，挂在 `KernelServer.start/shutdown`）。仍留白的：`watch()` 的实现（谁来监听外部变化；没给 `watch` 就不起 engine）；失败恢复时是**续拍**还是**作废重跳**（用户未定，倾向后者）；`/preview` 的时间线仍是前端 mock |
| **Goal / Eval / Policy 本体** | 01 §6.6：地基完成后才做 | **连数据结构都没有**（`contracts.py` 2026-10-30 删掉）；等真要做时按新判据重写 |
| 授权策略：谁、在什么条件下发 grant | 01 §6.3 未定；需能负责的人 | `GrantLedger` 只校验已发出的 grant，不产生 grant |
| 授权策略内容（谁写规则、默认值） | 01 §6.3 未定，需能负责的人 | 已有 naive 判定引擎；**没有预置策略内容** |
| 语义核验：产物是否达成 Goal/Eval | 01 §2.3、§6.5；评测基础设施未就绪 | `VerificationStatus.SEMANTIC_UNRESOLVED` |
| Eval 评分与 Policy 比较 | 01 §8.1、§8.2 | 只有数据结构与覆盖检查 |
| Bootstrap / IntentConfig 生成 | 01 §6.4、§8.5 | 只有 `IntentConfig` 数据与确认状态 |
| time travel 的 `--at-op` 继续写 / 分歧操作 | 01 §8.9 | 已能按快照只读、fork、撤销当前快照；不能从历史中间节点继续写。**方向已定：默认重算，快照是例外**（01 §6.2） |
| 重算（重新推理）本体 | 需要 provider 与 batch invariance | 只有记录-重放；**不假装重算已实现**。注意方向已改：重算成为主干，重放降为配件。**2026-11-01**：形态三档已定——**整轮**（接受决策唯一合法形态）/ **分叉**（诊断，样本相关不得用于选择）/ **反事实**（归因），比较 = 蒙特卡洛 + 置信区间（01 §2.9/§8.9）；实现仍缺 |
| 冻结窗判定（起跳即冻结，落地即降级） | 01 §6.2/§8.9（2026-11-01 v2）；重试批的拍数 k 与每拍步数/时长未定 | **数据已经在了**：`Tick.started_at` / `landed_at` 就是窗的两端，`tick.py` 已能判"这一拍还在不在"。缺的**不是字段**，是两件事：① 没有任何代码把"已落地的拍"当过期基线去拒（`Gateway.accept` 只在有打开的拍时用拍初快照，没有拍就退回当前快照——**它不拒绝**）；② `Tick` 没有步数上限，拍只靠落地结束，"步数控制"里的步数还没定义 |
| 补偿执行 | 需要真实外部副作用与 H2 授权 | **2026-11-03 本地状态这条路通了**：`kernel/tools/` 每个写工具自带 `inverse(Mutation)`；`Kernel.submit` 在成功之后**执行时构造**逆指令，并写 **forward / reverse 两张表**（`forward.jsonl` / `reverse.jsonl`，同 `action_id`）；回滚 = 逆序把 reverse 表里的指令再走一遍 `accept()`。**API 也有了**：`GET /v1/rollback/plan` 看计划、`POST /v1/rollback` 逆序重放（无特权：授权照判，被拒就停在那一步）。没接的只剩外部副作用的补偿（要真副作用 + 授权） |
| 语义冲突仲裁（暂停 + 双方审计） | 01 §6.2 已确认，无成熟整体可抄 | 未实现；typed feedback 有，审计编排仍缺 |
| OS 强制执行（正向） | 01 §6.2 已确认归 OS 层；AppContainer 是 partial | 原语与拒绝路径已实现；Medium+ 下正向通过；Low IL 报 `0x80070005` 并提示修复 |
| 被动监控接入工作区 | 已有 RDCW 在线事件 + USN 读取 | 未实现"读后检测 → 反馈/重取"的读守卫；未接工作集范围 |
| 两层批、超时、并发仲裁 | 01 §6.1 未定 | 单线程、同步调用；节拍级并发按原型规则，尚未移植 |
| pending 跨进程收敛 | 单进程已可对账；无调度器/重试策略 | 手动调用 `expired()` / `reconcile_expired()`；取消仍留 pending |
| 签名 / 时间戳 / 布局验证 | 04 §9 步骤 8 阈值未到 | bundle 装配与签名 seam 已有；sigstore、RFC 3161、布局验证未接 |
| 物化加速（ReFS block cloning） | 已有受控原语；本机无 ReFS 卷 | `refs.clone_file` 在非 ReFS 显式拒绝；正向测试跳过 |
| 台账查询与写入同步 | 只读 DuckDB 层已有 | 导出/同步与 Parquet 冷归档调度未做 |
| checkpoint 调度 | 01 §6.1 批参数未定 | `Gateway.checkpoint()` 手动/前端触发；没有自动节奏，也不按写提交 |
| 网页之外的交互面 | 01 §6.6 的收件箱模型 | HTTP + 浏览器 + Electron 壳 + task/execution 索引已落地；executor/workflow、stdio 第二传输、安装包与 Python 打包留白。**产品面只有网页**（2026-11-03 起） |

---

## 7. 怎么跑
```powershell
.\.venv\Scripts\python.exe -m pytest tests -k kernel -q
.\.venv\Scripts\python.exe -m pytest -q
.\.venv\Scripts\python.exe -m mypy
```

PostgreSQL 集成测试需要**真实数据库**；没有 DSN 时 10 个测试显式跳过，
不伪装成通过：

```powershell
$env:REASSAY_TEST_PG_DSN = "postgresql://postgres:<密码>@127.0.0.1:5432/postgres?connect_timeout=5"
.\.venv\Scripts\python.exe -m pytest tests/test_kernel_pg.py -q
```

**本机没有固定的集群路径**：数据目录、`bin/` 位置、密码都取决于你装的版本与安装位置，
所以这份文档不写死它们。DSN 一设，同一批测试就跑；换版本不用改代码。

**版本口径**：DDL/查询只用 PostgreSQL 16 与 18 共有的特性（声明式分区、`SKIP LOCKED`、
JSONB、advisory lock），16 / 17 / 18 都跑得通。

**2026-10-30 的实测记录（供后续排查参考）**：18.6 用 `initdb` 自建的**用户态集群**跑过全部
10 个测试，全绿——所以"代码在 18 上能跑"这一条已经验证过。**但官方 18 安装器的
`initcluster.ps1` 在本机有 bug**：它用 `-not $CheckACL` 判空，而安装器传的最后一个参数是
`"0"`，非空字符串取反为假，脚本直接打 `Usage:` 然后 `exit 1`，导致数据目录没建、
服务没注册。这与空格、中文路径无关（`C:\PostgreSQL\18` 同样失败），换 17 或改用
`initdb` 自建都能绕开。

历史上（2026-10-29）的验证用的是 WSL Ubuntu 24.04 的 PostgreSQL **16.15**。

默认安装不引入第三方依赖。需要台账 / git 存史 / 对账时：

```powershell
uv pip install "psycopg[binary]>=3.3.6" "dulwich>=1.2.20"
uv pip install "duckdb>=2.0"   # 只读对账层，可选
# 或：uv sync --extra postgres --extra git --extra analytics
```

可选依赖写在 `pyproject.toml` 的 `[project.optional-dependencies]`；
`dev` 组已包含它们，便于跑完整测试。

### 7.1 授权文件与网页

状态目录要有 `grants.jsonl` 才允许写（默认拒绝）；每行一个 grant，
由人或策略引擎写入，前端只读：

```json
{"grant_id":"g1","subject":"human:web","capability":"write","version":1,"paths":["docs/"],"issued_by":"human:alice","issued_at":0,"expires_at":1790000000,"max_cost":0,"snapshot":null}
```

```powershell
# 起服务（会写出 <state>/server.json，里面有 token）
.\.venv\Scripts\python.exe -m reassay.kernel.serve --state .state --paths docs --bootstrap-grants
```

打开 `server.json` 里的 URL。**网页是唯一的产品面**（2026-11-03 用户：
"TUI 没有必要，只做 app，web 的 GUI 就好了"）——原来的 Python TUI 与它的
`render.py` 已删除，`git log -- src/reassay/kernel/tui.py` 里还能找回。

### 7.2 本地 HTTP 与浏览器

浏览器的主体是 `human:web`，需要在同一份 `grants.jsonl` 里给它单独发 grant
（把 §7.1 示例的 `subject` 换掉；授权不是按来源自动继承的）。

```powershell
# 构建一次前端（Node 22+）。web/dist 已入库，没有 Node 也能跳过。
cd web
npm install
npm run build
cd ..

# 起服务；--open 会打开浏览器
uv run python -m reassay.kernel.server --state .state --paths docs --open
```

服务只绑 `127.0.0.1`，URL 与 token 写在 `.state/server.json`；`Ctrl-C` 停止并
删掉该文件。首页的 token 由服务端注入，不需要手工填。

界面顶部先建任务（`＋`），再填路径和内容写入；右栏「执行」会显示当前任务的
execution 列表，denied 也在这里并把任务标成失败。任务存 `<state>/tasks.jsonl`。
「任务」标签页可看全部任务与执行审计；「Fork」把当前/选中快照开到
`<state>/forks/`，路径会出现在 toast 里。

### 7.3 Electron 桌面壳

```powershell
cd desktop
.\build.ps1                 # npm install if needed, then electron .
# or: npm install; npm start
```

壳会自己拉起 `uv run python -m reassay.kernel --bootstrap-grants`，等 `server.json`
后把窗口导航过去；关闭窗口时 `taskkill /T` 清掉进程树并删 `server.json`。

---

## 8. 与 04 §9 生长顺序的对照

| 步 | 状态 | 说明 |
|---|---|---|
| 1 台账迁 PG | **本轮落地** | 三表 + lease + 分区 + DSSE 字段；快照索引镜像 |
| 2 重启对账 | **本轮落地** | `expired()` / `reconcile_expired()`；PG `SKIP LOCKED` 取件 |
| 3 记录-重放 | **本轮落地 seam** | 原字节记录与回放、三粒度报告；真实 provider 仍由人类定 |
| 4 fork/撤销 | **本轮部分落地** | commit/tree、worktree fork、当前快照 undo；commit 按 checkpoint 批量；`--at-op` 与分歧操作未做 |
| 5 被动监控 | **本轮落地原语** | RDCW 在线 + USN 查询/解析；读守卫与工作集范围未接 |
| 6 Grant 判定 | **本轮落地引擎，策略未定** | naive 引擎（Cedar 形状子集）；cedarpy 撤出；规则内容仍由能负责的人定义 |
| 7 OS 兜底 | **本轮正向验证** | `appcontainer.probe`/`AppContainerSandbox`；定位 Low IL 后 profile 与容器进程成功，echo/超时用例通过；不可用环境仍拒绝 |
| 8 证据 bundle | **本轮落地格式/seam** | `EvidenceBundle` 整批摘要 + 注入式签名；sigstore/RFC3161/布局验证未接 |
| 9 物化加速 | **本轮落地受控原语** | `refs.is_refs`/`clone_file`；本机无 ReFS，正向测试跳过 |
| 10 对账面 DuckDB | **模块已删**（`query.py`，2026-10-30） | 只剩 `/v1/view` 与 `cli.py` |
