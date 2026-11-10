# ADR-0015 build or reuse 决策

状态：accepted

## 背景

依据需求决策：G1（A/B Testing First）、G2（Sufficient Reversibility）、G3（最小核心）、G4（受控复用）、Non-goal 1 / 5 / 6；判定规则见 [`../12-evaluation-criteria.md`](../12-evaluation-criteria.md)（默认不建，BUILD 须举证）；一手证据见 [`../06`](../06-overlap-audit.md)、[`../07`](../07-overlap-evidence.md)、[`../08`](../08-workplan-revision.md)、[`../09`](../09-prior-art.md) 与 [`../11`](../11-build-or-reuse.md)。

用户 2026-11-11 授权本次决策。此前 11 留有条件分支；本次按 12 的默认动作直接定死。

## 决定

**REUSE** — 借格式 / 契约 / 单向导入，不引入第二运行时（ADR-0006 不变）。

| 能力 | 一手依据 |
|---|---|
| 可逆执行引擎：checkpoint / rewind / undo / 快照链 | `@agent-rewind/core` `WorldBackend`(`9adad7b`)、DSH 三个 rewind 插件、LangGraph checkpointer、AgentFS |
| 外部效应屏障 / on effect 补偿 | `audit/effect-ledger.ts`：`EFFECT_EMITTED` / `EFFECT_REPLAY_REFUSED`、admit-once refuse-and-record |
| append-only 证据链 / 独立可验 | `audit/evidence-ledger.ts`：`hash` / `prevHash` / `verifyChain`、canonical JSON + SHA-256 |
| 日志撕裂修复 / 崩溃恢复 | DSH `2026-07-19-zstandard-jsonl-session-logs` |
| 内容寻址对象库 / whiteout | AgentFS `fs_whiteout`、zcode-rewind SHA-256 去重 |
| conformance 套件形状 | LangGraph `libs/checkpoint-conformance` base/extended + PASS/KNOWN-GAP |
| 授权谓词落点 | `AuditEntry` 的 `actorId/objectId/action/authorityChain`、注入式 resolver、PreToolUse 阻断 |

**BUILD** — 仅两块，举证如下。

| 能力 | 守哪条限制 | 举证与落点 |
|---|---|---|
| A/B 实验框架：两臂、可控条件、留痕 | 面单调、试错前置 | 06/09 无对应契约；无运行物则 G1 无可比结果。已落地第一切片 `src/trial.rs` + `trial` CLI（ADR-0014） |
| 配对反事实比较：两臂比世界、指认首差、拒绝选优 | 面单调、构造性 | 09「仍成立但收窄」；Datom.world speculative continuations 概念相近但非两臂比世界。`trial.rs::first_difference` 已实现首差且不产生优劣 |

**撤回原第三块 BUILD（注册契约的可判定判据）**：按 12「举证不成立即回退 REUSE/STOP」处理。「拒绝在入口 / 构造性 / 跃迁可判定」在 REUSE 的 PreToolUse 阻断与 `verifyChain` fail-closed 已有对应机制；G2 已从强制可逆降为 sufficient，09 里「逆元＝同一文法指令」这条空档失去需求侧依据。自建即重复实现且新增抽象层，违反 Non-goal 5 / 6。

**STOP** — 快照 diff UI、trace viewer / 时间线、跨框架状态 schema、编排 / durable execution / HITL、VM 快照 fork、第二套对象库、`src/feature.rs` 声明式 manifest、`tools/` 的 6 语言端口与 Wails 桌面壳。已有文件留在工作树但不作为系统组成部分、不维护、不进 CI；恢复靠 git 历史。

## 后果

- `src/` 现有 12 指令引擎、tombstone 对象库、`verify`、`feature` **停止演进**，保留为可读参考，不删除、不新增能力。新工作只在两臂比较这条线上继续。
- ADR-0010 / 0011 / 0012 / 0013 的结论不再作为执行依据；按 [`README.md`](README.md) 第 10 条保留原状态与历史，由本 ADR 统一覆盖，不原地改写。
- 好处：可执行面收敛到两块，依赖面与抽象层不增，符合 Feature Restraint / From Zero；`docs/11` 降为本决定的证据索引。
- 代价：外部事件、契约钉住、A/B backtest 完整留痕仍无运行物；属后续实验，不在本次决定范围。
