# jsonl tear resistance (DSH idea → `record.rs`)

Source reference: the Durable Session History series article *zstandard-jsonl-session-logs* (2026-07-19) — session logs are appended line by line; on a crash the last line may lack `\n`.

**Borrow the behaviour, not the implementation:**

1. On open, if the last byte is not `\n`, truncate the torn half-line, then continue reading.  
2. `sync` after each line append, ensuring complete lines reach disk.  
3. Skip empty lines; do not let a half-line fail the whole open.

Our landing point: `repair_torn_tail` in `src/record.rs` (called when opening `events.jsonl`).
