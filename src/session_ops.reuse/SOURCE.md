# `session_ops.reuse` — 旁侧于 `session_ops.rs`

**REUSE**：OpenCode 单 session 操作信封（new/reset · compact · 从上下文拉出新会话）。  
**不 REUSE**：OpenCode TUI/服务端、其 Git undo、整仓。

| 文件 | 一手 | 我们落点 |
|---|---|---|
| `opencode-session-ops.md` | https://opencode.ai/docs/tui/ | `reset` / `compact` / `branch`；UI：`web/faces/session.*` |

UI 旁侧另见 [`../../web/faces/session.reuse/`](../../web/faces/session.reuse/)。
