# `checkpoint.reuse` — 旁侧于 `checkpoint.rs`

**REUSE**：整树 snapshot/restore 接口形状（WorldBackend 叙事）。  
**不 REUSE**：git Tier-0 后端、对方 engine 包。

| 文件 | 一手 | 我们落点 |
|---|---|---|
| `agent-rewind-core-README.md` | `@agent-rewind/core` | `checkpoint::{save,restore}`；restore 经 `Engine::execute` 入链（0016） |

快照可丢；真相仍 append-only log（0025 / 0026）。
