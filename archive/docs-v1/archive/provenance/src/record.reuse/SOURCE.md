# `record.reuse` — alongside `record.rs`

**REUSE**: the append-only evidence-chain shape + jsonl tear resistance.  
**NOT REUSE**: the other party's durable backend, the Node crypto stack.

| File | Source | Our landing point |
|---|---|---|
| `evidence-ledger.ts` | agent-rewind `evidence-ledger.ts` @ `9adad7b` | chain fields: `seq`/`prevHash`/`hash`/`verifyChain`; authority chain `authorityChain`; `GENESIS_HASH` |
| `torn-tail.md` | DSH "zstandard-jsonl-session-logs" (2026-07-19) idea | already implemented: `RecordStore::open` → `repair_torn_tail` |

The current `events.jsonl` = `seq\tprev_hash\thash\tkind\tpayload` + tear resistance; `verify_chain` is in place (see [`../record.rs`](../record.rs)). The contract flows one-way from this file; the substrate is not being swapped.
