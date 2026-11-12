# jsonl 耐撕（DSH 思路 → `record.rs`）

一手参照：Durable Session History 系列文 *zstandard-jsonl-session-logs*（2026-07-19）——session 日志按行 append；崩溃时末行可能无 `\n`。

**借行为，不借实现：**

1. open 时若末字节不是 `\n`，截掉撕尾半行，再继续读。  
2. 每行 append 后 `sync`，保证完整行落盘。  
3. 空行跳过；不因半行让整段 open 失败。

本仓落点：`src/record.rs` 的 `repair_torn_tail`（打开 `events.jsonl` 时调用）。
