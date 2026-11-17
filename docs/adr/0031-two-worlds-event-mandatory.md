# ADR-0031 三层：Kernel · 受保护服务 · 外部扩展

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

状态：accepted

## 背景

[`0025`](0025-append-only-log-epov.md)、[`0027`](0027-sql-event-log-profile.md)、[`0028`](0028-fs-graph-sql-subsyntax.md)、[`0030`](0030-kernel-meta-registry.md)。用户钉死分层用语：

| 层 | 定义 |
|---|---|
| **Kernel** | **工作区状态变化的统一控制与验证层** |
| **FS / SQL** | 两种具有**独立操作语义**、但遵守**统一事件与恢复协议**的**受保护服务** |
| **外部系统** | **按需接入**的扩展服务 |

FS 与受限 SQL 能靠 append-only 复现时间状态；表面差在可见性与 bash/SQL 习惯。保护面＝两套安全指令集。外部：**event 必记**；内部 log **按需**。分区注册见 [`0033`](0033-kernel-zones-registry.md)。

## 决定

1. **Kernel**：凡工作区状态变化，一律经其**控制**（鉴权模板·HLC·Bus·入流）与**验证**（可逆检测·timetravel/verify）。Log＝append-only，**≠FS**。  
2. **受保护服务基元＝仅 FS、SQL**（不扩第三*基元*服务，除非另开 ADR）。  
   - **独立操作语义**：FS＝图 SM+指令替代；SQL＝族门+子语法。  
   - **统一协议**：状态变更 → instruction（forward/backward）；对外可观察副作用 → event；拒入 → denial；恢复＝按 log 回放/undo。  
   - **语言 compiler**（`compiler.{rust,go,py,ts}`，0033）＝Protected **适配器**：调用时**预替换**为 FS/SQL 叶子后入同一协议；**不是**第三套世界语义。仅 rust 另挂 `rustc`/`./NAME`；go/py/ts 现状＝落源文件（+可选 SQL）。  
3. **外部系统**（模型 HTTP、未登记适配器等）：按需接入；**必须**打 `event`（及必要 `denial`）；不强制镜像完整内部 instruction log。  
4. **覆盖**：FS/SQL 不是「异质保护区」，是同协议下的两服务；异质仅操作语义。

## 后果

- 好处：三层用语可对外陈述；Kernel 职责清晰；外部按需、成本低；与 0033 无「仅 FS/SQL vs 四 compiler」歧义。  
- 代价：外部默认无全量内部 log；Bus/HLC 全入流仍是目标态（见 0030 现况注）。  
- 落点：`src/kernel/` · `machine`/`sql_subset` · `compilers` · model 边车。
