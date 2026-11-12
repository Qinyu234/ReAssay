# REUSE 落点（模块旁）

依据 [`docs/adr/0015-build-or-reuse.md`](../docs/adr/0015-build-or-reuse.md)：只借**格式 / 契约 / 单向导入**；不搬第二运行时。  
抄来的原文在对应模块旁 `*.reuse/`；实现仍在同名 `.rs`（或 `web/`）。

| 0015 项 | 模块 | 旁侧 | 抄自 | **状态** |
|---|---|---|---|---|
| 可逆引擎形态 / effect 屏障 | `engine.rs` | [`engine.reuse/`](engine.reuse/) | agent-rewind `effect-ledger.ts` | **部分**：拒外发/重放语义在 Engine·Monitor；非 TS 原样导入 |
| append-only 证据链 / verifyChain | `record.rs` | [`record.reuse/`](record.reuse/) | `evidence-ledger.ts` | **已落地** `prev_hash`/`hash`/`verify_chain`（SHA-256，零依赖） |
| jsonl 耐撕 | `record.rs` | [`record.reuse/`](record.reuse/) `torn-tail.md` | DSH jsonl 思路 | **已落地** `repair_torn_tail` |
| 内容寻址 / whiteout | `fs_workspace.rs` | [`fs_workspace.reuse/`](fs_workspace.reuse/) | AgentFS whiteout 摘要 | **契约 only**：路径世界 + delete 逆元 |
| WorldBackend / checkpoint 形状 | `checkpoint.rs` | [`checkpoint.reuse/`](checkpoint.reuse/) | agent-rewind README | **已落地** save/restore 经 Engine |
| conformance 套件形状 | `trial.rs` | [`trial.reuse/`](trial.reuse/) | LangGraph conformance README | **形状参照**；A/B＝BUILD |
| 授权谓词落点 | `kernel/auth.rs` | [`kernel/auth.reuse/`](kernel/auth.reuse/) | `authorityChain` / resolver | **契约 only**：现码＝`AuthTemplate`∩Caps |
| session Reset/Branch/Compact | `session_ops` + `web/` | [`session_ops.reuse/`](session_ops.reuse/) · [`../web/faces/session.reuse/`](../web/faces/session.reuse/) | OpenCode 信封 | **已落地** 极简面 |

**STOP（不放这里）**：整仓 Node/TS 运行时、YoloFS 内核、Electron/Wails、第二对象库。见 0015 / 0032 / 0035。
