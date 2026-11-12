# `engine.reuse` — 旁侧于 `engine.rs`

**REUSE**：可逆引擎形态 + 外部效应屏障（admit-once / refuse-and-record）。  
**不 REUSE**：`@agent-rewind/core` 的 Node 运行时、git WorldBackend 实现、整仓产品。

| 文件 | 一手 | 我们落点 |
|---|---|---|
| `effect-ledger.ts` | DarkStar616/rewind `@agent-rewind/core` `9adad7b` · FSL-1.1-ALv2 | `Engine` 外发 event 后拒重放；`Monitor::denial` 记拒绝 |
| `agent-rewind-core-README.md` | 同上 | 形态参照；实现仍本仓 `Engine`+`Monitor`+`Registry` |

借字段/语义：`EFFECT_EMITTED` / `EFFECT_REPLAY_REFUSED`、`(scope, effectKey)`、`REPLAY_REFUSED_REASON`。  
单向：从此目录读契约 → 写进 Rust；不反向依赖对方包。
