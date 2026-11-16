# 标准 ES + CQRS 对照与术语映射

更新 2026-11-16。**参考材料，不是决定，也不排期。** 从 [`0045`](adr/0045-projection-first.md) §8/§9 与 [`01-prd.md`](01-prd.md) 术语表分化合并而来；去重后只保留一份映射。现行机制见 [`contract.md`](contract.md)，决定见 [`adr/README.md`](adr/README.md)。Goal↔业界参考总表（设计期）见 [`research/goal-industry-alignment.md`](research/goal-industry-alignment.md)。

口径：按 Event Sourcing / CQRS 成熟实现命名（Fowler 2005 / [Microsoft Learn, CQRS pattern](https://learn.microsoft.com/en-us/azure/architecture/patterns/cqrs) / [Event Sourcing pattern](https://learn.microsoft.com/en-us/azure/architecture/patterns/event-sourcing) / EventStoreDB / Axon / Greg Young）。**ADR 不是唯一真相**：命名冲突与错误对应就地修正；宁可留空，不硬凑。

## 0. 口径修正（2026-11-15）：Event Sourcing → **Event Sourcing + CQRS**

用户 2026-11-15 明确「准确来说是 Event Sourcing + CQRS」。本仓此前在 `00-goal` Non-goal 8、`01-prd` 排除 8、`02-priority`、`features.md` §2.2 与本文写「**不借 CQRS 双模型（单机不需要）**」，**该结论错误，已全盘撤回**。错误点不在措辞，在把 CQRS 误当成「两个物理数据存储」：

- Microsoft Learn 明列两种实现，其中 **「Separate models in a single data store」被称为 *the foundational level of CQRS***：读写模型共享同一底层存储、只分离职责与逻辑。单机不构成排除理由。
- [「Combine the Event Sourcing and CQRS patterns」](https://learn.microsoft.com/en-us/azure/architecture/patterns/cqrs#combine-the-event-sourcing-and-cqrs-patterns) 原文：*The event store is the **write model** and the single source of truth. The **read model** generates materialized views from these events*。这正是本仓：append-only 链＝write model＋唯一真相，`V = fold(chain)`＝read model 的物化视图。
- Azure 列的 CQRS 收益之一即 *Security … only the appropriate … operations have permission to perform write actions*，与 `can(op,V)` 作写侧判定同向。

**本仓口径**：ES（记录链为 system of record）**＋** CQRS（写侧只接受能落链的操作；读侧一律走纯派生投影，查询不改数据、不带业务逻辑）。三视图＝**多个 read model**，不是「谁在看」的差别（[`views.md`](views.md) §2）。因读写共享同一条链、投影同步折叠，**不存在读写库分离带来的 eventual consistency / outbox 复杂度**——Azure 把这两项列为「不同数据存储」实现的问题。

**仍然不借**（与 CQRS 无关，撤回不涉及这些）：CloudEvents 信封、Aggregate / Saga / Process Manager、Event Modeling 的 UI 类积木；也不引入消息队列或读写库分离。注意「双模型」一词仍可能指 DDD 的写侧聚合模型，本仓不借该物；撤回的是「CQRS 整体不借」。

## 1. 结论

[`0045 §1`](adr/0045-projection-first.md) 的三层**不是自创，是 Event Sourcing + CQRS 的标准内核；不需要自己造。只有一格没有标准**：`denial` 入链 + `can(op,V)` 本身作一等投影。ES 把权限放命令端外部或硬编码 invariant；本仓 [`0019`](adr/0019-event-instruction-stream.md)「拒入也入流」已自造这一格。CQRS 侧的读写分离与接线见本文 §0、§2、§4。

## 2. 标准词 ↔ 仓内词（唯一一份）

| 标准词（Event Sourcing / CQRS） | 仓内词 | 关系 / 一手 |
|---|---|---|
| Event Log / Event Store（`E=⟨e₁…eₙ⟩` 不可变追加） | Record / 记录（append-only 链） | 借：不可变追加；事实标准 + 形式化 `S_k = fold(apply, S₀, e₁..e_k)`，`apply` 纯函数 · [Fowler 2005](https://martinfowler.com/eaaDev/EventSourcing.html)。CQRS 组合下它是 **write model + single source of truth** · [Microsoft Learn](https://learn.microsoft.com/en-us/azure/architecture/patterns/cqrs#combine-the-event-sourcing-and-cqrs-patterns) |
| `apply` / `fold`（纯函数） | `V = fold(chain)` | 借结构 |
| Projection / Read Model / Materialized View（纯派生、可丢、可随时重建） | 视图 `V`；三视图＝多个 read model | 借；「application state is purely derivable from the event log, you can cache it anywhere you like」· 同上；[Event Modeling](https://eventmodeling.org/)（Adam Dymitruk，3 积木 / 4 模式，**方法不是规范**）。Azure：*Queries never alter data … without any domain logic*，与本仓视图只读、不写世界一致 |
| **CQRS 读写职责分离**（commands update / queries retrieve；单数据存储内分离模型＝ *foundational level of CQRS*） | 写侧＝append 到链；读侧＝`fold` 投影；`can(op,V)` 在写侧判定 | **借**（本轮修正，见 §0）；一手 [Microsoft Learn, CQRS pattern](https://learn.microsoft.com/en-us/azure/architecture/patterns/cqrs)「Separate read models and write models」 |
| Command / Command Handler（从重放出的 Aggregate 状态验证命令，通过才 append） | Operation + `can(op, V)` | 借标准命令路径；并发用 expected-version 乐观锁；仓内把**判定本身**作权限 |
| revision / consistency token（[SpiceDB ZedToken / Zanzibar Zookie](https://authzed.com/docs/spicedb/concepts/consistency) 的 `at_least_as_fresh`） | `tip` | 借：起点 seal |
| expected-version 乐观并发 | 同名 | 借 |
| 「事件须为 difference 形式才能反转，否则存 prior values」（Fowler 2005） | `instruction` forward / inverse（[`0043`](adr/0043-reversibility-model-boundary.md)） | 借结构 |
| Event（已发生的状态变更事实） | `event`（**有界观察**，四类混装；见 [`0047`](adr/0047-equivalence-and-observation.md)） | **语义错位，不同物**；不是「内部指令流」；仓内 `instruction` 与 `Command` 是同一物的两面（记录 kind / 类型名），≈ 标准 Event + 显式逆元；标准 Command 在仓内无一等对应 |
| CloudEvents（信封）、Aggregate / Saga / Process Manager、Event Modeling 的 UI 类积木、读写库分离 + 消息中间件 | — | **不借**（见 §0；与 CQRS 本身无关） |
| —（无标准） | `denial` 入链 + `can(op,V)` 作一等投影 | **唯一自造一格** |

**借**：`fold/apply`、projection 可丢、revision 绑定（`tip` ≈ ZedToken / Zookie）、expected-version 乐观并发、Fowler 的 difference 形式事件才能反转，以及 **CQRS 的读写职责分离 / 多 read model**。

**不借**：[CloudEvents](https://cloudevents.io/)（CNCF Graduated 2024-01-25，v1.0.2；但只是信封 `id/source/specversion/type`，**不定义** append-only / fold / revision，引入会污染自有 wire 并违反从零性）、Aggregate / Saga / Process Manager、Event Modeling 的 UI 类积木、读写库物理分离及其带来的消息中间件 / outbox / 最终一致性。**「不借 CQRS」已撤回**（§0）。

**两个现成红利**：Fowler 2005 已明写「**multiple time-lines (analogous to branching in a version control system)**」，2017 [再进一步](https://www.martinfowler.com/articles/201701-event-driven.html)「**explore alternative histories by injecting hypothetical events when replaying**」→ **分叉 / backtest 是 ES 原生能力，不是新发明**；[`ADR-0014`](adr/0014-two-arm-trial-slice.md) 的『代价：不覆盖…A/B backtest』把它排除，等于放弃了所选范式的自带能力。另，Fowler 明说 system of record 可选 event log 或 current state——本仓选前者是**明确决定**，不是标准强制。

## 3. 术语警告：同名反义

仓内 `event` 收敛为「**有界观察**」——记录「读到了什么」，只作重放输入替身、不构成世界真相；`EventKind` 四类混装待拆（[`0047`](adr/0047-equivalence-and-observation.md)）。标准 ES 的 Event 指「已发生的状态变更事实」。

**最严重的一处同名反义**：仓内 `Command`（`src/instruction.rs` 的 11 个 FS 原语变体，带 forward/inverse、已落盘）与标准 ES 的 Command（可被拒绝的意图、从不存储）语义相反——仓内 `Command` 实际≈标准 Event，**同名而反义**。

**只借结构，不借名词**：引用标准 Command 时必须注明所指，不得直接等同；引用标准词汇须附本表，避免重演 `MCP` 五义 / `Role` 同名异义。`MCP` 五义收敛表见 [`01-prd.md`](01-prd.md) §术语。

## 4. 标准 ES 部件 ↔ 仓内组件（工业化命名与接线状态）

| 标准部件 | 工业定义 | 仓内组件 | 接线状态 |
|---|---|---|---|
| Event | 过去式、不可变、已发生的状态变更事实 | `instruction`；`Record.kind=instruction` | 已落链 |
| Integration Event / External Effect | 跨边界副作用；标准不参与世界重建 | `Record.kind=event`；`EventKind`: External/Outbound/Decision/Read —— **四类混装**，其中 `Read` 被 `plan.rs` 当内部流数据源、`ExternalRunIntent` 是执行意图，均非「外效应」 | 已落链；fold 时四类只计数；正确收敛＝ [`0047`](adr/0047-equivalence-and-observation.md) 的 observation（不作真相） |
| Rejection | 命令被拒；标准通常不落盘 | `denial`；`Record.kind=denial`；`ADR-0019`「拒入也入流」 | **仓内自造的一格** |
| Command | 可被拒绝的意图，**从不存储** | **无对应**；仓内 `Command`（`src/instruction.rs` 11 变体）是已落盘的状态变更原语 + 逆元，语义≈标准 Event，**同名反义**；与 `instruction` 为同一物两面 | 命名冲突，须消歧 |
| Decide / Command Handler | `decide(command,state)→events\|reject`，state 由该 stream fold | `Engine::execute` / `admit_protected` / `KindSet::admits`；`can(op,V)` 为设计 | 部分接线；`can` 未接 Engine |
| Event Store | append-only、按 stream 分区、expected-version、订阅 | `events.jsonl` + `log_record` + `Record{seq,prev_hash,hash}`；`verify_chain` | 已落链；**expected-version 未接**（append 无版本参数） |
| Stream / Consistency Boundary | 每聚合一条 stream，invariant 在 stream 内 | `plan::compile` → `StepPlan` / `PlanMap(plan_id→call_id)` + SQL 关系（设计） | 零件齐；分解器未落地、SQL 侧冻结、`_calls` 被丢弃 |
| Projection / Read Model | 另一个 fold，可丢可重建 | `reconstruct_world_through` / `replay_internal_state`；`reassay model`（四字段，待实现） | 前者已接线；后者待实现 |
| Snapshot | 派生缓存，可丢，不是真相 | `checkpoint` / `trial::snapshot` | 已接线（FS 支点） |
| Subscription Checkpoint | 订阅位点，与投影同事务存 | `query_log(from_seq,to_seq)` / `logq` | 检索用，非订阅位点 |
| Optimistic Concurrency | append 带 expected version，服务端拒冲突 | `prev_hash`/`hash` 哈希链（事后验链）+ `HlcStamp` + `order()` τ 排序 | 零件齐，**未接 append 入口**；`order()` 零消费者、HLC 信封被丢弃 |
| Clock | 标准：event 的 timestamp 元数据 | `HlcStamp`（deterministic simulation 范式，非 ES 标准） | 链外；`ADR-0041:55` 否决 τ 入链 |

**两处须记住的判定**：① `stream` 边界由 compile + SQL 存关系承接，乐观并发零件（`prev_hash` 链、HLC、`order()`）本仓已写好，但都**尚未接进 append / command 入口**——这不是缺部件，是接线；`crates/reassay-sql/{pg,sqlite}.rs` 为用户尚在编写的代码。② 三元（events / views / commands）作**最小词汇表**够，作 ES 结构不够；差的是 stream 边界与 expected-version 两个部件，不是第四元。

本节只钉命名与接线状态，不展开实现；`is_reversible`、`clock` 作 base event 等说法不作为定义保留。

## 5. 修正标注

- `0047` 修正：`event` 四类混装，不能统一定义为「不可逆外效应」；等价信息、fold/backtest 分野与时序绑定见 [`0047`](adr/0047-equivalence-and-observation.md)。
- `0048` / `0049` 补充：本仓当前回测口径、记录形状与塌缩原子化见 [`contract.md`](contract.md) §3–§6；语法层 / 准入层 / 事后层重排、形式化验证分工与已知缺口见 [`open-questions.md`](open-questions.md)。本节只钉命名与接线状态，不因补充而改写。
- **2026-11-15 口径修正（用户）**：ES → **Event Sourcing + CQRS**，撤回「不借 CQRS 双模型（单机不需要）」，依据与接线见 §0。历史 ADR 正文不重写；`0045 §8` 的结论句与本文同步修正，其余引用节号不变。
