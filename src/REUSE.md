# REUSE placements (beside modules)

Per [`docs/adr/0015-build-or-reuse.md`](../docs/adr/0015-build-or-reuse.md): borrow only **formats / contracts / one-way imports**; do not port a second runtime.  
The copied source text lives in `*.reuse/` beside the corresponding module; the implementation stays in the same-named `.rs`.

| 0015 item | Module | Beside | Copied from | **Status** |
|---|---|---|---|---|
| Reversible engine shape / effect barrier | `engine.rs` | [`engine.reuse/`](engine.reuse/) | agent-rewind `effect-ledger.ts` | **Partial**: refuse-to-send / replay semantics live in Engine·Monitor; not a verbatim TS import |
| append-only evidence chain / verifyChain | `record.rs` | [`record.reuse/`](record.reuse/) | `evidence-ledger.ts` | **Landed** `prev_hash`/`hash`/`verify_chain` (SHA-256, zero dependencies) |
| jsonl tear resistance | `record.rs` | [`record.reuse/`](record.reuse/) `torn-tail.md` | DSH jsonl approach | **Landed** `repair_torn_tail` |
| Content addressing / whiteout | `fs_workspace.rs` | [`fs_workspace.reuse/`](fs_workspace.reuse/) | AgentFS whiteout summary | **Contract only**: path world + delete inverse |
| WorldBackend / checkpoint shape | `checkpoint.rs` | [`checkpoint.reuse/`](checkpoint.reuse/) | agent-rewind README | **Landed** save/restore via Engine |
| conformance suite shape | `trial.rs` | [`trial.reuse/`](trial.reuse/) | LangGraph conformance README | **Shape reference**; A/B = BUILD |
| Authorization predicate placement | `kernel/auth.rs` | [`kernel/auth.reuse/`](kernel/auth.reuse/) | `authorityChain` / resolver | **Contract only**: current code = `AuthTemplate`∩Caps |
| session Reset/Branch/Compact | `session_ops` | [`session_ops.reuse/`](session_ops.reuse/) | OpenCode envelope | **Landed** state machine; UI surface removed (2026-11-13), no render layer |

**STOP (not placed here)**: whole-repo Node/TS runtime, YoloFS kernel, Electron/Wails, a second object store, any render layer. See 0015 / 0032.
