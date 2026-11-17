# ADR-0019 事件+指令流是唯一模式源

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

> **被 [0045](0045-projection-first.md) 修正（2026-11-15）**：`denial`「拒入也入流」→ 这是 ReAssay 自造的那一格（标准 ES 不把拒绝当记录），`can(op,V)` 作一等投影。
> 术语以 [0047](0047-equivalence-and-observation.md) 为准：仓内 `event` 收敛为「有界观察」（记录「读到了什么」，只作重放输入替身、不构成世界真相；`EventKind` 四类混装待拆），≠标准 ES Event（已发生事实）；`instruction` 与 `Command` 是同一物两面，≈标准 Event + 显式逆元。正文第 19 行「event＝不可逆外效应」为历史表述，按惯例不重写。
> ADR 是事后决定记录，正文保持原样。

状态：accepted

## 背景

依据：G2、Non-goal 5；[`../01-prd.md`](../detail/01-prd.md) 术语「事件 / 指令」；核心已有 `monitor` 的 `instruction` | `event` | `denial` 同序 append（`events.jsonl`）。用户要求：三块 agent（ADR-0018）必须**保持「事件 + 指令流 → 模式」**，不得另起会话状态、隐藏 transcript 或把模型/MCP 记忆当成第二真相。

旧栈失败点（ADR-0007）：事件与指令混表、模型响应不入史、重放仍外发。本决定把对偶钉死。

## 决定

1. **唯一模式源**＝记录流上的 `instruction` | `event` | `denial`，与子树世界字节（含 **FS 内消息块**，见 0020）一起导出模式。  
   - **instruction**：经 `Engine` 改子树（含写/换/删消息块）；可 undo / verify。  
   - **event**：不可逆外效应；重放不得再执行副作用。  
   - **denial**：拒入也入流。  
   - **全局流 append-only**＝内部状态复原脊梁（四元组见 [`0025`](0025-append-only-log-epov.md)）。**Session 日志** append-only 仍可选；消息块可换可删，不是「文件不可删」。
2. **流向约束（事件+指令流 → 模式）**
   - Context compiler：读 FS 消息块（+ 可选 session 投影）→ 上下文；权威在树与入流的写，不在旁路缓存。
   - Model server：补全打 event；完成双同步见 0020；禁止「聊过但未入流/未落块」。
   - MCP server：成功工具＝`instruction`；禁止绕过 Engine 直写。
3. **禁止**：第二套 conversation store、独立 span DB、把 event 假装成可逆 instruction。
4. **A/B**：同一流文法 + 同一块约定；只换策略/公式/端点。

## 后果

- 好处：模式可重放、可 `verify`、可两臂对齐；三块不能偷藏状态。
- 代价：模型/MCP 必须同步打点；上下文编译要能消化流，不能只看树。
- 约束：扩展三块时若引入旁路真相，视为违反本 ADR、0018 与 0025。
