# Build or reuse 判断

更新 2026-11-11。依据 [`06`](06-overlap-audit.md) / [`07`](07-overlap-evidence.md) / [`08`](08-workplan-revision.md) / [`09`](09-prior-art.md) 一手调研，按新目标 G4 与 Non-goal 6 判定：能可靠复用就不自建，除非不满足关键约束。**关键约束未定义（见 [`10`](10-goal-audit.md) T2），凡依赖它的条目注明条件。**

## 判定口径

REUSE＝借格式/契约/单向导入，不搬第二运行时（ADR-0006）；BUILD＝外部无一手对手且直接服务 G1；STOP＝已商品化或违反 Non-goal。编号沿用 08 的 A/B/C 分类（B 表已被 09 修正）。

## REUSE（不再自建）

| 能力块 | 一手证据 | 借什么 |
|---|---|---|
| 可逆执行引擎：checkpoint / rewind / undo / 快照链 | `@agent-rewind/core` `WorldBackend`、DSH zcode-/checkpoint-/turn-rewind、LangGraph checkpointer、AgentFS | 语义与格式；G2 只要「够用」 |
| 外部效应屏障 / on effect 补偿 | `audit/effect-ledger.ts` refuse-and-record over `(scope, effectKey)` | 效应边界语义；09 已撤回「零外发独有」 |
| append-only 证据链 / 哈希链 / 独立可验 | `evidence-ledger.ts` `seq/hash/prevHash/verifyChain`；DSH `session.jsonl` | 信封与 canonical JSON + SHA-256 格式，单向导入 |
| 日志 fsync / 撕裂尾修复 / 崩溃恢复 | DSH 官方 `2026-07-19` session-log 笔记 | 工程做法（08 A2） |
| 内容寻址对象库 / whiteout | AgentFS `fs_whiteout`、zcode-rewind SHA-256 去重 | 落盘格式（08 A1）；tombstone 与 whiteout 同义 |
| conformance 套件形状 | LangGraph `checkpoint-conformance` base/extended + PASS/KNOWN-GAP | 可公开跑分的契约形状（08 A4） |
| 决策记录与交付账格式 | Agent Smith `chose/over/reason` + blocking hook | 记录格式，不搬其运行时（09 A7） |

## BUILD（仅存空档）

| 能力块 | 对应目标 | 一手空档 |
|---|---|---|
| **A/B 实验框架**：两臂、可控条件、过程与结果留痕 | **G1** | 06/09 无对应契约；上一代 Go 主干有，按 ADR-0007 只继承概念（08 B3） |
| **配对反事实比较**：两臂比世界、指认首个差异、拒绝选优 | **G1** | 09「仍成立但收窄」；Datom.world speculative continuations 概念相近，非两臂比世界 |
| **注册契约的可判定判据**：可逆性作为准入门槛 | G2 / G3 | Inverse Operation Registry 是模式层二手；lens/BX 三律是数学层；无 agent 工具层落地 |

BUILD 面收敛到三块，第三块**只作 conformance 断言，不建 View / Workflow / Task 抽象层**（Non-goal 5，见 10 T3）。

## STOP

快照 diff UI、trace viewer / 时间线、跨框架状态 schema、编排 / durable execution / HITL、VM 快照 fork、第二套对象库（06 A、08 C）；`src/feature.rs` 声明式 manifest 按 ADR-0012 已退役。Non-goal 1 / 5 / 6 共同排除。

## 条件项（随 T2 裁定变化）

| 条目 | 若保留旧关键约束 | 若重订关键约束 |
|---|---|---|
| 可逆执行引擎 | 改 **BUILD**：Node + FSL 许可 + 事后补算不满足强制可逆与单二进制；或降为离线/单向导入验证器 | 维持 REUSE |
| 授权矩阵 / 权限函数 | 窄 BUILD：09 收窄后未见「矩阵 + 重放重新过门」，但 `AuditEntry` 已有 `authorityChain` | 降为可选策略，不进核心（G3） |
| 6 语言端口、Wails 桌面壳 | 作为 G1 的**实验样本**保留，不作核心交付 | 停止或仅留参考（Non-goal 6） |

## 与 08 的关系

08 的 A1–A5 / A6–A7 已被 G4「优先复用」提前覆盖，不再算「迁移」而是默认口径；B1–B6 收缩为上述三块；C 停止项不变，新增 trajectory UI 与编排的明确排除。08 仍是需求评审输入，本表是同一评审下的取舍结论，不另立第二入口。
