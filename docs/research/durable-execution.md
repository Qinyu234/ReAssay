# L3 持久执行与批语义实证：pending 收敛抄谁、不装谁

**版本：** 0.1
**日期：** 2026-10-28
**状态：** 证据核对，**不是设计**；净结论是调研建议，**不是已批准的设计决定**
**对应判据：** [02-architecture.md](../02-architecture.md) §8 登记规则；[01-requirements.md](../01-requirements.md) §6.1（动作三态、批冻结、失败分流、共享预算）
**排序依据（用户 2026-10-28）：** 开源 + OS 原生/通用能力优先、选领域专家；Agent 专用框架只作语义参考

---

## 0. 净结论（供裁决，不是决定）

1. **动作三态 / 取消留痕 / 幂等 / 失败分流**：维持"参考 Temporal 状态机"，抄 5 条语义（见 §4）；**一处显式分歧**：我们的"取消不收敛、留 pending"（03 §3 语义决定 6）与 Temporal"取消最终收敛为 failure"相反——**照搬状态机时显式改写，不无脑抄**。
2. **pending 收敛的持久化**：继续用 03 已有的 `PersistentActionJournal` + **补 lease 字段**（超时点）；重启对账 = 扫 lease 过期的 pending，语义抄 Temporal start-to-close timeout。
3. **两层批**：抄 OpenAI/Anthropic 的批状态词汇，落在自研两层批上；**无组件可引、也不必引**。
4. **不装任何 durable 服务**：进程内嵌入只有 Hatchet（embedded sidecar）和 DBOS（库+Postgres），都带外部底座，与 L5 文件数据库冲突。

---

## 1. PostgreSQL `FOR UPDATE ... SKIP LOCKED` — pending 收敛的最小原语

- **是什么**：SQL 行锁原语。官方文档原文：可用于"multiple consumers accessing a queue-like table"避免锁争用。
- **对应需要**：01 §6.1 多路取件不重复、pending 可查可收敛；03 §4.1 动作台账对账留白。
- **成熟度**：PostgreSQL 18 文档（当前版）；PostgreSQL 许可证；全平台含 Windows。**一手**：https://www.postgresql.org/docs/current/sql-select.html#SQL-FOR-UPDATE-SHARE
- **可照搬/不照搬**：照搬三件套——事务内锁行取件 → 心跳更新时间戳 → 终态提交；不照搬任何队列引擎（Hatchet 的 Postgres 队列就是这套原语的工程化）。若 L5 坚持文件数据库，这条只能作语义参照。
- **意外度**：高。官方文档直接背书 queue-like table 用法；durable 框架只是把它包了一层。
- **归类**：通用基础件。

## 2. arq 的"悲观执行" — Python 队列里唯一做对 pending 收敛的主流实现

- **是什么**：asyncio + Redis 的轻量任务队列；**jobs 成功或失败才出队**（pessimistic execution），worker 崩溃任务留在队列重跑；`Job.abort()` 取消留痕；job id 事务级唯一（幂等）。
- **对应需要**：01 §6.1"pending 不允许消失"、取消留痕、幂等。
- **成熟度**：v0.28.0；**maintenance-only 模式**（issue #510）；MIT（README badge；LICENSE 文件未单独核对）；纯 Python。**一手**：https://arq-docs.helpmanual.io/
- **可照搬/不照搬**：抄"不出队直到终态"的收敛语义（几行代码的事）；不照搬 Redis 依赖与维护停滞的库本身。
- **意外度**：高。**领域专家 Celery 恰恰没有真正的 pending 收敛**（见 §3）——"pending 不允许消失"在通用队列里并未普及，抄谁不抄谁由此钉死。
- **归类**：通用基础件（库）。

## 3. Celery — 领域专家，但 PENDING=未知、at-most-once

- **是什么**：Python 分布式任务队列的事实标准（2009 至今）。
- **对应需要**：01 §6.1 三态命名、失败分流、重试退避。
- **成熟度**：5.6.3；BSD-3-Clause；官方 PyPI 描述明言 **"we don't support Microsoft Windows"**。**一手**：PyPI JSON + Celery docs。
- **可照搬/不照搬**：照搬状态命名与单向前进（PENDING→RECEIVED→STARTED→SUCCESS/FAILURE/RETRY/REVOKED）与 `acks_late` 表达的交付保证两难；**不照搬** PENDING=未知的语义与默认执行前 ack（崩溃任务永远停在 PENDING 无人收敛）。
- **意外度**：高（反常识）。若照抄专家会抄错对象——它证明 01 §6.1 的三态设计不是自创，也证明"pending 必须可收敛"是 Reassay 自己的强要求。
- **归类**：通用基础件（库）。

## 4. Temporal — 领域专家；抄 5 条语义，不装服务

- **是什么**：行业标准 durable execution 平台；**Standalone Activity**：无 workflow 的独立 activity、独立 ID 空间、dedup、客户端句柄取结果——它自己已把"动作状态机"从"流程编排"里拆出来单卖，这正是我们要抄的最小单元。
- **成熟度**：server v1.32.1（2026-10-08），**MIT**（server 与 Python SDK 均 MIT，一手 LICENSE/SDK README）；release 资产含 windows_amd64/arm64（一手）；dev server 官方声明非生产（一手）。**一手**：https://docs.temporal.io/activity-execution.md
- **抄的 5 条语义**（逐条核对于官方页）：
  1. **start-to-close timeout 即对账**："an Activity Task either runs or timeouts"——超时即重试/收敛，正是 03 §6 对账留白的规则；
  2. **Asynchronous Activity Completion**：函数返回后凭 task token 由外部 complete/heartbeat——"pending 可查询、可经对账收敛"的教科书实现；
  3. **heartbeat 换取消**：必须 heartbeat 才能收到取消，取消只发一次、可接受可忽略；
  4. **Standalone Activity 独立 ID 空间 + dedup**（幂等的现成形态）；
  5. **失败分流**：retry policy + non-retryable errors。
- **显式分歧**：Temporal 取消最终收敛为 failure；**我们保留 03 §3 的"取消不收敛、留 pending"**。
- **不照搬**：服务端、事件历史存储、replay（其持久化模型与 L5 文件数据库是第二套事实存储，违反 01 §6.1"事实记录单一"）。
- **归类**：专用框架（语义来源）。

## 5. 其余专用框架的净判定

| 框架 | 版本/许可证（证据） | 判定 |
|---|---|---|
| **Restate** | v1.8.1；server **BUSL-1.1**（4 年后转 Apache-2.0）；无 Windows 原生二进制（一手 LICENSE/release API） | 出局。抄两个语义：awakeable/promise（等外部补结果）、cancel 与 kill 是**两个动词**（协作取消 vs 强杀） |
| **Hatchet** | engine v0.114.2；MIT；有 Windows 资产；**唯一官方进程内嵌入**（embedded sidecar + embedded-postgres，一手 docs.hatchet.run/v1/embedded.md） | 唯一"抄实现"候选，但 14MB 引擎 + Postgres 仍与 L5 冲突 → 维持"参考语义" |
| **DBOS (Transact)** | dbos-transact 主仓库 MIT；dbos-transact-py v3.3.0（Python 仓库许可证未核对） | 抄 workflow status 枚举（pending/executing/completed/failed 单向迁移）；不照搬强制 Postgres |
| **Inngest** | **SSPL-1.0**（3 年后转 Apache-2.0）；自托管单二进制 Beta（一手 LICENSE/docs） | 出局。抄 step 级失败隔离（"批内单条失败不拖累其余"的现成词汇） |
| **Prefect** | Apache-2.0；库可用但状态持久化在外（API server） | 抄 task state 机词汇（Scheduled/Pending/Running/Completed/Failed/Crashed/Cancelled） |
| **Dagster** | Apache-2.0；`execute_in_process` + `DagsterInstance.ephemeral()` 是无服务器进程内执行的一等 API（一手源码） | 抄两段式取消 CANCELING→CANCELED（"取消留痕"的现成写法）；不照搬资产图/daemon |
| **Dramatiq** | LGPL（一手 README）；版本未核对 | 对照用；LGPL 在"可嵌入"清单垫底 |

## 6. 外部服务批 API（对应"两层批、冻结提交"）

- **OpenAI Batch API**：50% 折扣；completion_window 仅 24h；每文件单模型；**8 态单向状态机**（validating→in_progress→finalizing→completed|expired；cancelling→cancelled）；取消非即时（≤10 分钟 drain、已完成部分计费）；expired 仍返回部分结果；输出 30 天过期。**二手**（hivebook.wiki 2026 年复核记录，官方页被拦截）。
- **Anthropic Message Batches**：50% 折扣；≤100k 请求/256MB；24h 窗口；结果保留 29 天；**逐条三型 succeeded/errored/expired**；取消后进入 "canceling"。**一手**（anthropics/skills 文档，jsdelivr 镜像）。
- **Vertex/Gemini 批量**：官方页抓取失败，**未核对**。
- **可照搬**：批冻结、批内单条失败不拖累其余、终态不可回退、显式结果保留期——落在自研两层批上。
- **意外度**：高。供应商把"冻结批 + 单向状态机 + 过期部分结算"做成了 API 契约，验证 01 §6.1 不是自创。

---

## 7. 证据强度与未核对

| 项 | 等级 |
|---|---|
| PostgreSQL SKIP LOCKED 原文 | 一手（PG18 官方文档） |
| Temporal 语义五条 / Standalone Activity | 一手（官方 activity-execution 页、SDK README、server LICENSE） |
| Celery 状态与 acks_late、无 Windows 支持声明 | 一手（官方 docs + PyPI JSON） |
| arq 悲观执行语义 | 一手（官方 docs） |
| Restate/Hatchet/Inngest/DBOS/Prefect/Dagster 许可证 | 一手（各 repo LICENSE/README/文档） |
| OpenAI Batch 参数与 8 态 | **二手**（hivebook.wiki，官方页 403） |
| Anthropic Batches 三型 | 一手（官方 skills 仓库） |
| Vertex/Gemini 批量参数 | **未核对** |
| DBOS Python 仓库许可证、Dramatiq 版本、arq/Dramatiq Windows 声明 | **未核对** |

> **规则提醒**：净结论是调研建议；进入设计前还要过 02 §8 登记规则 #1 与人类批准。取消语义的分歧点（我们留 pending vs Temporal 收敛为失败）是**已定语义**（03 §3），调研只负责标出分歧，不负责改它。
