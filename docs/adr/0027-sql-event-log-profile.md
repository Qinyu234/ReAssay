# ADR-0027 SQL 事件库 + profile + 可回退 SQL 子集

状态：accepted

## 背景

G2/G3、[`0019`](0019-event-instruction-stream.md)、[`0025`](0025-append-only-log-epov.md)。用户空间须像常见 agent：`user/projects/<名>`、`user/profile/`。事件 / 指令 / forward·backward 强关联，落**一条**可 JSON 的长日志。**SQLite 与 PostgreSQL 是预先注册的数据库后端**——地位同已采用的 Filesystem：不是“必须处处上 SQL”，而是系统已登记、可挂接的实现，与 FS 并列可选。指令侧若任意 DDL/无键删除，则任意事件回退不可证。

## 决定

1. **用户树（运行期，不入库）**  
   - **账户布局（现码主路径）**：`user/accounts/<id>/profile/` · `user/accounts/<id>/projects/<名>/`（Euler6 / UI / `account.rs`）。  
   - **扁平投影（`user_layout`）**：亦可直接开 `user/profile/` + `user/projects/<id>/`（无账户前缀的便利根）。  
   - 权威 profile 行在已挂接的 SQL 库；目录可有导出文件。
2. **复原脊梁**＝同一 append-only 表 `log_record(seq, kind, project_id, body_json)`；`kind∈{instruction,event,denial}`。instruction 的 `body_json` 含 `forward`+`inverse`（FS 命令或 **安全 SQL 对**）。禁止用户 SQL **改** `log_*`。**读 log**＝DQL 现场组装（`SELECT … FROM log_record WHERE …`），不设预设查询场景。jsonl 仍可作未挂库时的兼容落盘。
3. **预注册后端**：Filesystem（已采用）· **SQLite** · **PostgreSQL**。后两者同构 schema（JSON＝TEXT/JSONB）。部署择一挂接，不强制双开。核心零依赖只定子集；执行在 `reassay-sql`。
4. **先按族分类，再谈回退**（`SqlFamily`）：  

   | 族 | 例 | agent 回退门 |
   |---|---|---|
   | **DML** | INSERT/UPDATE/DELETE | 可 instruction；须 inverse（现行唯一放开） |
   | **DQL** | SELECT… | 只读；不进 instruction |
   | **DDL** | CREATE/ALTER/DROP… | agent 拒；仅迁移通道（不假装可任意 rewind） |
   | **DCL** | GRANT/REVOKE | agent 拒；权限＝Gate2 预设角色（pgsql 等），zero-trust 仍过 Gate1 |

5. **DML 子语法**（与 FS 图 SM 分派，见 [`0028`](0028-fs-graph-sql-subsyntax.md)）  
   - 表白名单：`profile_meta`、`profile_trait`。  
   - `INSERT … VALUES`；`UPDATE/DELETE … WHERE <pk>=<字面量>`。  
   - 禁：多语句、JOIN、子查询、`OR`/`IN`、改 `log_*`。  
   - 执行前合成 inverse；回退＝inverse，不重放外效应。  
   - 可追溯性：以官方审计承诺 + 实测矩阵为准（如 PG 核心 GRANT≠审计日志；pgAudit 需另开），不默认「DELETE 不可追溯」。
6. **双关 zero-trust**：Gate1＝族分类+子语法；Gate2＝预注册库角色/authorizer。缺一不可。
7. **Capability**：`sql`＝上表；不是任意 SQL / 未注册引擎。

## 后果

- 好处：族一门；DML 可回溯路径清晰；DDL/DCL 不混进 rewind。  
- 代价：DDL 迁移另通道；表达力窄。  
- 覆盖：废止「sql 永拒」；未挂库时 jsonl/FS 仍可用。
