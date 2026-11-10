# Build or reuse 证据索引

更新 2026-11-11。**决定见 [`adr/0015-build-or-reuse.md`](adr/0015-build-or-reuse.md)（accepted）。本文只列一手证据。**

## 判定口径

默认不建；BUILD 须举证「不做就守不住 [`12`](12-evaluation-criteria.md) 的哪条限制」；REUSE 只借格式 / 契约 / 单向导入，不搬第二运行时（ADR-0006）。「外部没人做」不是 BUILD 的理由。

## REUSE 的证据

| 能力 | 一手出处 |
|---|---|
| 可逆执行引擎 / checkpoint / rewind / undo | `@agent-rewind/core` `WorldBackend`(`9adad7b`)、DSH zcode-/checkpoint-/turn-rewind、LangGraph checkpointer、AgentFS |
| 外部效应屏障 / on effect 补偿 | `audit/effect-ledger.ts` admit-once refuse-and-record |
| append-only 证据链 / 独立可验 | `audit/evidence-ledger.ts` `prevHash/hash/verifyChain` |
| 日志撕裂修复 / 崩溃恢复 | DSH `2026-07-19-zstandard-jsonl-session-logs` |
| 内容寻址对象库 / whiteout | AgentFS `fs_whiteout`、zcode-rewind 去重 |
| conformance 套件形状 | LangGraph `libs/checkpoint-conformance` |
| 授权谓词落点 | `AuditEntry` `authorityChain` + 注入式 resolver、PreToolUse 阻断 |

## BUILD 的证据

| 能力 | 一手空档 | 落点 |
|---|---|---|
| A/B 实验框架（两臂、可控条件、留痕） | 06/09 无对应契约；上一代 Go 主干有，按 ADR-0007 只继承概念 | `src/trial.rs` + `trial` CLI（ADR-0014） |
| 配对反事实比较（首差、拒绝选优） | 09「仍成立但收窄」；Datom.world 概念相近，非两臂比世界 | `trial.rs::first_difference` |

## 撤回的一块

「注册契约的可判定判据」原列 BUILD，ADR-0015 按 12「举证不成立即回退」撤回：入口拒绝与 fail-closed 校验在 `effect-ledger` / `evidence-ledger` 已有；G2 降为 sufficient 后，09 的「逆元＝同一文法指令」失去需求依据。Inverse Operation Registry 只是二手模式层，lens/BX 是数学层，无工具层落地不构成举证。

## STOP 的依据

06 A / 08 C 与 Non-goal 1 / 5 / 6：快照 diff UI、trace viewer、跨框架 schema、编排 / HITL、VM fork、第二套对象库、`src/feature.rs` manifest、`tools/` 6 端口与 Wails 桌面壳。文件留在工作树但不作为系统组成部分，恢复靠 git 历史。

## 与 08 的关系

08 的 A1–A7、B1–B6、C 三类已被 ADR-0015 吸收；08 保留为需求评审输入，不再单独作为取舍依据。
