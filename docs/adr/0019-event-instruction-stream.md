# ADR-0019 事件+指令流是唯一模式源

状态：accepted

## 背景

依据：G2、Non-goal 5；[`../01-prd.md`](../01-prd.md) 术语「事件 / 指令」；核心已有 `monitor` 的 `instruction` | `event` | `denial` 同序 append（`events.jsonl`）。用户要求：三块 agent（ADR-0018）必须**保持「事件 + 指令流 → 模式」**，不得另起会话状态、隐藏 transcript 或把模型/MCP 记忆当成第二真相。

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
