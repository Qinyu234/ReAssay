# OpenCode session 操作信封（抄协议，不搬 TUI）

来源：OpenCode TUI docs（`/compact` `/new` `/sessions`；branch＝用压缩上下文开新会话的社区/文档叙述）。

| OpenCode | 语义 | 本仓 |
|---|---|---|
| `/new`（alias `/clear`） | 新会话 / 清空当前 | `session_ops::reset` → 清对话块 + system meta |
| `/compact`（alias `/summarize`） | 压缩当前会话 | `session_ops::compact(keep_recent)` |
| 从当前上下文开分支会话 | 新 id，带摘要前缀 | `session_ops::branch(from, to, keep)` |
| `/sessions` | 列/切会话 | 极简 UI：单 id 查询 `/api/session?id=` |

HTTP JSON 信封（本仓已用，准抄 0018）：

```json
{ "id": "main" }
{ "id": "main", "keep": 2 }
{ "id": "main", "to": "main_bxxxx" }
{ "id": "main", "role": "user", "body": "..." }
```

不抄：OpenCode 用 Git 做 `/undo` 文件回滚；本仓回滚走 `Engine` 指令链。
