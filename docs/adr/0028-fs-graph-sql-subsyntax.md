# ADR-0028 FS 图 SM（指令替代）与 SQL 子语法

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

状态：accepted

## 背景

G3、[`0019`](0019-event-instruction-stream.md)、[`0022`](0022-light-mcp.md)、[`0027`](0027-sql-event-log-profile.md)。用户裁定**语法分工**：① SQL 指令＝**子语法**（白名单语句形）；② FS 指令＝**图类型状态机** + **受限指令执行**，后者的实现＝**指令替代**（表面步 → 冻结 `Command` 正逆对），不是真 shell、也不是另套运行时。

## 决定

1. **两套入模方言（可同脚本分派，语义不混）**  
   - **SQL 子语法**：`sql_subset`；只生成/校验可回退 SQL；挂预注册库（sqlite/pgsql）执行。  
   - **FS 图 SM**：节点＝受限叶子 + `if/else/fi` 分支；边＝顺序与条件。解析后得到图（现实现为嵌套 `Step` 树，等价于可展开图）。
2. **FS 受限叶子**：写/读/列表及可逆扩展（`echo>`/`>>`/`cat`/`rm`/`cp`/`mv`/`ls`/`touch`/`edit`/`insert`/`restore`）；**只读** `grep` / `glob`。拒管道、替换、`&&`/`||`、真 shell。  
   **历史 / log**：本质＝对 `log_record` **现场拼 SQL**（DQL；见 [`0027`](0027-sql-event-log-profile.md)），不预设查询场景。未挂 SQL 时 jsonl 可有薄 `logq` 兜底；`for timeline { grep/glob }` 等业务场景明确后再写。
3. **指令替代（FS 写路径唯一实现）**：每个**改世界**的 FS 叶子 `substitute` → 一条 `Command`；再 `Engine::execute` 登记 `forward`+`inverse`。读/搜索叶子不替代为指令。禁止绕过替代直接改子树。
4. **非 FS**：`rustc`/`./NAME` 仍 Cap::Rust 旁路；`sql` 走 SQL 子语法，**不**经 FS 指令替代。
5. **覆盖 0022**：表面仍可像 bash；语义钉死为本条「图 SM + 指令替代」。0022 中「sql 永拒作 SM 动词」由 0027/本条改为「sql＝另一子语法入口」。

## 后果

- 好处：语法边界清楚；FS 回退＝指令流；SQL 回退＝子语法 inverse。  
- 代价：FS 永不承诺通用 bash；SQL 永不进 FS 图当普通叶子语义。
