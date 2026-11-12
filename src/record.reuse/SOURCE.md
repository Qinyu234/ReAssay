# `record.reuse` — 旁侧于 `record.rs`

**REUSE**：append-only 证据链形状 + jsonl 耐撕。  
**不 REUSE**：对方 durable 后端、Node crypto 栈。

| 文件 | 一手 | 我们落点 |
|---|---|---|
| `evidence-ledger.ts` | agent-rewind `evidence-ledger.ts` @ `9adad7b` | 链字段：`seq`/`prevHash`/`hash`/`verifyChain`；权威链 `authorityChain`；`GENESIS_HASH` |
| `torn-tail.md` | DSH《zstandard-jsonl-session-logs》(2026-07-19) 思路 | 已实现：`RecordStore::open` → `repair_torn_tail` |

当前 `events.jsonl`＝tab 行 + 耐撕；**无** `prevHash`/`hash`/`verifyChain`（契约 only，见 [`../REUSE.md`](../REUSE.md)）。补进时单向导入本文件形状，不换底座。
