# L5 存储引擎与追加日志实证：三本台账的底座候选

**版本：** 0.1
**日期：** 2026-10-28
**状态：** 证据核对，**不是设计**；净结论是调研建议，**不是已批准的设计决定**
**对应判据：** [02-architecture.md](../02-architecture.md) §8 登记规则；[01-requirements.md](../01-requirements.md) §6.1/§6.2、X-3/X-10/X-12；[03-kernel.md](../03-kernel.md) §4.1 的崩溃原子性留白
**排序依据（用户 2026-10-28）：** SQL 优先 PostgreSQL；开源 + OS 原生/通用能力优先；选领域专家
**前提澄清（重要）**：01 §7 禁的是**自研**存储引擎；02 §3.1 的"没有 schema、没有事务、没有索引"是**产品语义纪律**，不是禁引擎。产品语义（快照/事实/台账对用户可见为普通文件、`git cat-file` 可读）必须保留；JSONL+fsync 只是其下的一种实现，用成熟引擎实现其下不违反任何一条——但"一致性单位是快照不是事务"仍成立，引擎事务只用于单条记录落盘。

---

## 1. PostgreSQL（本地服务形态）— 领域标准，首选候选

- **是什么**：对象关系数据库；事实链/动作台账/预算台账共用其 WAL、事务、索引、分区。
- **成熟度**：稳定版 **18.6**（2026-08-13）；PostgreSQL Global Development Group；**PostgreSQL License**（OSI，BSD/MIT 类）；Windows 原生（EDB 安装器 + 免安装 zip）。**一手**：postgresql.org（download/windows、licence）。
- **可照搬**：崩溃原子性（pg_wal）、行级 MVCC 快照（X-11 读版本的引擎级实现）、约束/部分索引钉住 H1/H3 判定点；单机一个库一个角色。**不照搬**：连接/用户/库管理复杂度。
- **内置扩展的对应关系**（一手官方文档）：
  - `LISTEN/NOTIFY`（pg_notify）：跨进程异步通知不轮询——01 §6.1"能解释为什么这次等待了"；
  - `pg_trgm`：LIKE/ILIKE 模糊检索——01 §7"授权内的检索"；
  - **声明式分区**：旧分区 detach 即归档——01 §6.2"长间隔归档不能拖慢高频操作"；
  - `JSONB + GIN`：X-3"每条记录自带完整来源"的载荷可索引——"没有 schema"纪律的**局部让渡**（结构字段仍显式，载荷 JSONB）。
- **意外度**：与"文件树就是数据库"看似冲突的领域标准，其 WAL+MVCC 恰好逐条对应 02 §3.1 的两条说死前提。

## 2. PGlite — 进程内 Postgres：存在，但有结构性边界

- **是什么**：ElectricSQL 把 Postgres 源码编译到 WASM 的进程内嵌入（"Embeddable Postgres"）。
- **成熟度**：核心 `@electric-sql/pglite` 0.5.13（2026-10-28）、**Apache-2.0**、npm 周下载 1300 万+、**未到 1.0**。**一手**：GitHub API、官方 v0.4 博客。
- **Python 形态**：官方无 PyPI 包；社区 **pytest-pglite 0.4.1**（Alpha，Apache-2.0）把 PG 17.5 的 WASM 构建经 Wasmtime 跑进 Python 进程，**真 wire protocol**（psycopg/asyncpg/SQLAlchemy 可用），**Windows 走 TCP 可跑**，打包 pgvector/pg_trgm 等。**硬限制**：32 位 WASM 堆只涨不缩（≈4 GiB 上限）、单用户单库、**LISTEN/NOTIFY 未实现**、要求 Python ≥3.14。**一手**：PyPI JSON。
- **名字陷阱**：PyPI 上的 `pglite` 是 Oslandia 的另一个项目（LGPL，本地 PG 集群管理器）——选型文档必须写全名区分。
- **意外度**：领域标准的嵌入形态已存在且 Windows 能跑，但 pg_notify 恰好是它缺的；4 GiB 堆与单用户使它不是无代价替代。

## 3. psycopg3 — 驱动

- **成熟度**：3.3.6（2026-09-18），Production/Stable；**LGPL-3.0-only**（唯一许可证注意点）；Windows 轮子含 libpq 二进制；async 一等公民；`conn.notifies()` 原生接 LISTEN/NOTIFY。**一手**：PyPI JSON + LICENSE.txt。

## 4. SQLite — 嵌入式备选：自带论证，也自带暗礁

- **成熟度**：3.54.1（2026-10-16）；public domain；**本机实测** venv CPython 3.12.14 内置 3.53.1（threadsafety=3）。
- **两个真实暗礁**（一手 wal.html）：
  1. WAL 的 `-wal/-shm` 旁文件被官方自评 "less appealing for use as an application file-format"；
  2. **WAL-reset 数据损坏 bug**（影响 3.7.0–3.51.2，2026-03-13 的 3.51.3 才修复）→ 依赖内置 sqlite3 时必须锁最低版本 ≥3.51.3。
- **本机实测的免费件**：stdlib 自带 **FTS5**（事实链 BM25 检索零安装）；**sessions extension 未编译**（需自编 DLL；其 invert changeset = "撤销=移除 diff" 与 01 §6.2 逐字对应，但藏在编译开关后）。
- **Litestream**（备份侧）：v0.5.x、Apache-2.0、**官方 Windows 服务与 zip**——SQLite 路线的备份无缺口。一手：litestream.io/guides/windows。

## 5. Redis 7 multi-part AOF — 03 §4.1 留白的教科书答案

- **是什么**：base（快照）+ 若干 incremental + **manifest 文件**；重写完成后**原子交换 manifest**；崩溃截断默认容忍（尾部半条丢弃并告警）。
- **对应需要**：03 §4.1"快照落盘和事实落盘还不是一个原子操作"——**加一个一次改名的 manifest 作为换代原子点**就是答案。
- **许可证警告**：Redis 已非 BSD（7.4 起 RSALv2/SSPLv1，8.0 起 AGPLv3 组合）——**借文件设计不受影响，跑服务不行**。一手：redis.io persistence 文档、GitHub API。
- **注意**：其重写用 fork+COW 实现——Windows 无 fork，实现要换（语义可抄，机制换）。

## 6. Kafka segment 布局 — 三本台账的滚动与索引

- **是什么**：分区日志 = 一串 `{baseOffset 20 位零填充}.log` + `.index` + `.timeindex`（官方源码注释："so that ls sorts the files numerically"）。
- **对应需要**：03 §4.1 单一 JSONL 台账的滚段与检索布局；滚段=天然归档单位（X-10 显式保留，不悄悄合并）。
- **成熟度**：Kafka 4.4，Apache-2.0；布局事实核证自 apache/kafka trunk 源码（LogFileUtils.java / UnifiedLog.java）。滚段大小默认值**未核对**。

## 7. 只读对账层：DuckDB — 查询层独立于写入层，选型可后置

- **是什么**：进程内列式分析引擎，直接对 JSONL/Parquet/SQLite 跑 SQL，不改源文件。
- **成熟度**：**v2.0.0 "Cyanoptera"**（2026-10-21）；**MIT**；Windows CLI 二进制随发布。**一手**：GitHub API + releases。
- **意义**：timeline/pending 对账 = "DuckDB attach 台账目录 + SQL"，内核零改；它让"写入层用 PG 还是 SQLite 还是 JSONL"可以后置决定。
- 配套：pyarrow 26.0.0（Apache-2.0，Windows 轮子）、Parquet（冷归档格式）——组合免费拿到"十年后还能查"的审计层。

## 8. 事件溯源框架 — 语义可抄，服务别用

| 项 | 事实 | 判定 |
|---|---|---|
| **KurrentDB**（原 EventStoreDB） | **已改名**（同仓库 kurrent-io/KurrentDB），v26.2.3，许可证 "Other"（非 OSI） | 事件=唯一真相、投影重建、stream 序号语义可抄；**连名字和许可证都不稳定，服务别用** |
| **Marten** | MIT，.NET，**跑在 PostgreSQL 之上**（不是独立服务） | 证明"事件存储 = PG 上的一组表 + 追加纪律"——若选 PG 底座，事实链就是事件表，不需要第二个引擎 |
| **Axon** | Apache-2.0，Java；Axon Server 许可证未核对 | 仅设计参照 |

## 9. 嵌入式 KV（对照项）

- **LMDB**：0.9.33，OpenLDAP Public License 2.8；Python 绑定已改名 `lmdb`（原 py-lmdb）3.0.0（2026-10-02），**Windows x86-64/ARM64 轮子齐全**。MVCC 读快照 = X-11 引擎级实现；但**单写者** + 打开时固定 mapsize 与高频追加台账是真实摩擦。
- **RocksDB**：v11.12，双许可 Apache-2.0 或 GPL-2.0；**python-rocksdb 已死**（2019 最后版，无轮子）；活口是 **rocksdict 0.3.29**（MIT，Rust，Windows 轮子）。无 schema/查询语言，对"文件树"语义贡献最少。

---

## 10. 证据强度与未核对

| 项 | 等级 |
|---|---|
| PostgreSQL 版本/许可证/Windows 下载 | 一手（官方站） |
| PGlite / pytest-pglite 版本、许可证、限制 | 一手（GitHub API、PyPI JSON、官方博客） |
| psycopg3 版本/许可证/Windows | 一手（PyPI JSON、LICENSE.txt） |
| SQLite 版本/WAL 暗礁/FTS5/sessions | 一手（官方文档）+ 本机实测 |
| Redis AOF multi-part 语义与许可证变化 | 一手（官方文档、GitHub API） |
| Kafka segment 布局 | 一手（trunk 源码） |
| DuckDB v2.0.0 / pyarrow / Parquet | 一手（GitHub API、PyPI JSON、parquet.apache.org） |
| KurrentDB 改名与许可证 / Marten / Axon | 一手（GitHub API） |
| Kafka 滚段默认值、Redis 8 组合许可证全文、Axon Server 许可证 | **未核对** |
| DuckDB PyPI 包字段、sqlite extension 文档页、libmdbx、esdbclient | DuckDB PyPI **已补核**：`duckdb` 2.0.0，**MIT**（classifier），Production/Stable，Python ≥3.11，维护者 DuckDB Foundation，官方描述"zero external dependencies, runs in-process"，可读 CSV/Parquet/JSON；其余仍未核对 |

> **规则提醒**：进入设计前还要过 02 §8 登记规则 #1 与人类批准；"产品语义保留、引擎只实现其下"的圈定范围（schema/索引让渡到哪）是设计决策，本文件只记录事实。
