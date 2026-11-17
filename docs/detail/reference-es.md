# 标准 ES + CQRS 对照与术语映射

更新 2026-11-16。**参考材料，不是决定，也不排期。** 现行机制见 [`contract.md`](../contract.md)，仓内消歧见 [`01-prd.md`](01-prd.md) §术语，决定见 [`adr/README.md`](../README.md)。

口径：按 Event Sourcing / CQRS 成熟实现命名（Fowler 2005 / [Microsoft Learn, CQRS](https://learn.microsoft.com/en-us/azure/architecture/patterns/cqrs) / [Event Sourcing](https://learn.microsoft.com/en-us/azure/architecture/patterns/event-sourcing)）。**叙事优先借业界名词**；仅在同名冲突处加限定语。旧仓内词降为**废弃别名**（迁移用），权威叙述不用它们当一等名。

## 0. 禁词与不起名（2026-11-16）

| 禁止当一等名 | 改用 | 说明 |
|---|---|---|
| **`world` / `World` / 「世界」品牌化** | **不起名**。按需说「FS+SQL 受保护内容」「gitignore 形保护面下的 `(path, bytes)` 快照」「受保护树」 | 说白了＝gitignore 形保护面 + 随可 A/B 注册脚本扩充的 FS+SQL 混合结构；**不是**领域抽象层 |
| 仓内类型名 `Command`（已落盘）当「命令」讲 | **stored event**（difference-form Event + 显式逆元） | 与标准 Command（意图、从不存储）**同名反义** |
| 仓内 `event` 当「事件」讲 | **observation**（有界观察） | 与标准 Event（已发生状态变更）错位 |
| `instruction` 当第三套词 | 并入 **stored event** 叙述 | 代码模块名过渡期可留 |
| 「改世界」 | 写侧 append 导致的 **投影状态变化** / 写入 FS+SQL 受保护内容 | — |
| 「记录 → 视图 → 操作」当品牌三层名 | **Event store → Projection (read model) → Command path (`can`)** | 结构不变，用词换标准 |

**仍允许的唯一自造格**：`denial` 入链 + `can(op, V)` 作一等投影。

**纪律**：不再写「只借结构、不借名词」。对照表保留旧词→标准词，供迁移；新写文档用标准词。

## 1. Event Sourcing + CQRS（本仓内核）

写侧：append-only **event store**＝write model＋唯一真相。读侧：`V = fold(store)`＝**projection / read model**，可丢可重建。单数据存储内职责分离＝CQRS *foundational level*（Microsoft Learn）。不引入读写库物理分离 / 消息中间件 / outbox。

唯一自造：`denial` + `can(op,V)`。不借：CloudEvents、Aggregate、Saga、Process Manager。

## 2. 标准词主栏（权威叙述用这列）

| 标准词 | 本仓落点（叙述） | 废弃别名（勿新写） | 一手 |
|---|---|---|---|
| **Event store / Event log** | append-only 链（`seq` / `prev_hash` / `hash`） | 「记录层」单独品牌化 | Fowler 2005；MS Learn CQRS+ES |
| **Event**（已发生、difference 可反转） | 落链的正向/逆向配对事实 | `instruction`；仓内类型名 `Command` | Fowler：difference 才能反转 |
| **Observation** | 有界观察（读到了什么）；不进比较域真相 | 仓内 `event` / `EventKind` 混装 | 见 [`0047`](../adr/0047-equivalence-and-observation.md) |
| **Command**（意图，可拒，**不存储**） | 写侧意图 + `can(op,V)` 判定路径 | 勿与仓内 `Command` 类型等同 | MS Learn / Greg Young |
| **Projection / Read model** | `V = fold(store)`；`reassay model` 四字段 | — | MS Learn；Fowler derivable state |
| **Revision / consistency token** | 末条 `seq`+`hash`（代码字段仍可叫 `tip`） | 把 revision 叫成「world 哈希」 | SpiceDB ZedToken 结构 |
| **expected-version** | 乐观并发（零件齐、入口未全接） | — | Event store 惯例 |
| **FS+SQL 受保护内容** | gitignore 形保护面下的 `(path, bytes)` 与 SQL 子集；随注册脚本扩充 | **`world`** | 用户 2026-11-16：不起名 |
| **denial** + **can(op,V)** | 拒入入链；判定作投影 | — | **唯一自造** |

**借**：`fold/apply`、projection 可丢、revision、expected-version、difference 事件、CQRS 读写职责分离、multiple time-lines（分叉/backtest 是 ES 原生）。

**不借**：CloudEvents、Aggregate / Saga / Process Manager、读写库分离 + 消息中间件。

## 3. 同名冲突（必须加限定语）

1. **标准 Command** ≠ 仓内类型 `Command`：后者≈**stored event**。新文档说「命令」时＝意图路径；说落盘原语时＝stored event。
2. **标准 Event** ≠ 仓内旧词 `event`：后者＝**observation**。
3. **Projection 字段**已改名 `contents`（JSON 键同）；叙述称「FS+SQL 内容快照」。仓内类型 `StoredEvent`＝落盘 difference 事实；**勿**与 `std::process::Command`（起进程）或标准 CQRS Command（意图）混淆。

## 4. 部件接线（工业化命名）

| 标准部件 | 仓内实现线索 | 状态 |
|---|---|---|
| Event (stored) | `Record.kind=instruction` + forward/inverse | 已落链 |
| Observation | `Record.kind=event`；宜收敛为 observation | 已落链；四类混装待拆 |
| Rejection → denial | `Record.kind=denial` | 自造；已落链 |
| Command path | `Engine` / `KindSet` / 设计中的 `can(op,V)` | `can` 未接 Engine |
| Event store | `events.jsonl` + `verify_chain` | expected-version 未接入口 |
| Projection | `reconstruct_*` / `reassay model` | 已交付 F06 |
| Snapshot cache | `checkpoint` / `trial::snapshot` | 可丢 |

## 5. 修正标注

- **2026-11-16 语义对齐**：废止 `world` 一等名；叙事改业界名词；旧「只借结构不借名词」撤回。历史 ADR 正文不重写，冲突见顶部标注或本文。
- 2026-11-15：ES → ES+CQRS；撤回「不借 CQRS」。
- `0047` / `0048` / `0049`：机制细节见 [`contract.md`](../contract.md)；未决见 [`open-questions.md`](open-questions.md)。
