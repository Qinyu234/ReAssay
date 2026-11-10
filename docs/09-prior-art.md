# 既有实现谱系与结论修正

更新 2026-11-11。核查用户判断「我做的工作应该早就有操作了」。
**本文修正 [`06`](06-overlap-audit.md) 的 B 表与 [`08`](08-workplan-revision.md) 的 A/B 清单。** 源码在 `research/overlap-2026-11-11/`（不入库）。

## 结论

能力层：成立，且比 06 写的更严重。方法论层：也成立。契约层：仍有空档，但窄得多。

## 新拉到的一手

| 项目 | commit | 事实 |
|---|---|---|
| `DarkStar616/rewind`（`@agent-rewind/core`） | `9adad7b` | 整树 checkpoint/rewind、效应屏障、SHA-256 证据链 |
| `holgerleichsenring/agent-smith` | `27b142d` | 1524 specs、1261 decisions、10944 测试、blocking commit hook |
| TimeToBuildBob《Checkpoints Are Recovery, Not History》 | 2026-04-23 | 区分恢复与历史，点名五家实现 |

## 逐条命中（agent-rewind 一手源码）

- `audit/effect-ledger.ts`：`EFFECT_EMITTED` / `EFFECT_REPLAY_REFUSED`；admit-once / refuse-and-record over `(scope, effectKey)`；拒绝原因写回链且交还 agent。常量原文即「效应发生在工作区外、跨 revert 不可重放」。
- `audit/evidence-ledger.ts`：`AuditEntry(scopeLabel, seq, hash, prevHash, action, actorId, objectId, onBehalfOf, authorityChain, correlationId)`；canonical JSON + SHA-256；`verifyChain` fail-closed；链可独立验证。
- `core/README.md`：`WorldBackend` append-only snapshot chain + 失败可回滚的原子 restore；明确「默认 tier 是 reversibility，不是 isolation 或 security」。许可 FSL-1.1-ALv2。

本项目上述四条被同一产品逐条实现，且多了 refuse-and-record 与独立可验。

## 对 06 B 表的修正（诚实下调）

| 06 原判 | 修正 |
|---|---|
| 零外发重放 + 外部效应边界＝外部没占住 | **撤回**。agent-rewind 已实现且更完整 |
| 各家均无 per-instruction 授权 | **收窄**。`AuditEntry` 已有 actorId / objectId / action / authorityChain 与注入式 resolver，Agent Smith 有 feat-fs path authorization；未见的是「矩阵 + 重放重新过门」 |
| 逆元＝同一文法指令、重放重新过门 | **仍成立**。都用快照恢复，不用指令对逆元 |
| 配对反事实两臂比世界、指认首差、拒绝选优 | **仍成立但收窄**。Datom.world 的 speculative continuations 概念相近，非两臂比世界 |
| 形式化 / 属性 / 极限负载 gate | **收窄**。Agent Smith 有 10944 测试 + architecture tests 作 blocking gate，非形式化 |

## 方法论层也早有

Agent Smith factory 的 `.agentsmith/`：`specs/` 1524、`decisions/` 1261（每条 `chose` / `over` / `reason`）、`result.md` 交付账、测试未绿时**阻止提交存在**的 blocking hook；README 自报 1332 specs / 6806 decisions。覆盖「三 gate + ADR + 交付评审」的执行形态（非同一语义）。

TimeToBuildBob 已写明「checkpoints＝恢复、commits＝历史、journals＝意图」的分工并点名五家实现，原话「隐藏快照是本地恢复点，不是持久审计踪迹」。这正是本项目记录链的定位，别人已写清。

## 对 08 计划的修正

- A 类扩大：A6 效应屏障与证据链对齐 `(scope, effectKey)` / `prevHash` / `authorityChain`（借契约，不搬 Node 运行时）；A7 决策记录借 `chose/over/reason` 三元组。
- B 类收缩为四条：授权矩阵（重新界定为「矩阵 + 重放过门」）、逆元指令对、配对反事实比较、形式化 gate。B5 / B6 维持「不做 UI」。
- **新增方向（已由 [`adr/0015`](adr/0015-build-or-reuse.md) 定稿）**：可逆执行层已有 3+ 实现，本项目不再自建 `src/` 引擎，改为 REUSE 外部能力；A 与 B 的边界以该 ADR 为准。

## 未拉到（二手）

`6morpheus6/agent_smith-reloaded`（Byte-Exact Revert All + changeLedger）、`moholo-founder/agent-rewind`（append-only journal + compensator + policy gate）、`synw/agent-smith`（feat-fs path authorization）：批次超时未 clone，不升一手。
