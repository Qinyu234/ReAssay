# 调研：PenguinHarness（参考，不入库克隆）

更新 2026-11-12。一手：[Prism-Shadow/penguin-harness](https://github.com/Prism-Shadow/penguin-harness)（Apache-2.0）、[架构](https://penguin.ooo/docs/architecture/)、[介绍](https://penguin.ooo/blog/introducing-penguinharness/)。  
定位：与 ReAssay 对照的**外部 harness / RSI 平台**；按 0015 只借契约形状，不搬 TS 运行时 / Electron 壳。

## 它是什么

本地优先的 **agent harness**：模型固定，演进的是 prompts / Skills / tools / hooks。产品面＝CLI + Web + Desktop(Electron) + SDK（`@prismshadow/penguin-core`）。核心叙事＝**RSI**（多套自进化 toolkit 同跑 Benchmark / 记分板 / 快照）。

## 架构要点（一手）

| 层 | 职责 |
|---|---|
| CLI / Web | 纯渲染；HTTP + **AMSP over SSE** |
| Server (Hono + SQLite) | Human 边界实现；多用户索引；**不**当 Trace 真相 |
| `penguin-core` | ReAct `context_engine`；只编排三接口 |
| 文件层 `~/.penguin/data` | Agent State、**append-only Trace JSONL**、Skills、快照 |

**三接口边界**：Human（`session.run` + approve）· LLM（经 MMSP）· Environment（已批准 tool）。  
**一条协议三职**：AMSP record＝SDK 外接口＝盘上 Trace＝引擎内部货币。  
**错误变消息**：LLM/Env 不向引擎抛；`request_end.status` ∈ completed/retryable/fatal/aborted。  
**工具审批**：每个 `tool_call` 一次 `approve`；审计留痕。  
**自进化边界（CONTRACT）**：只改 Workspace/Skills；不改 harness 核心；改前快照可回滚。

## 与 ReAssay 对照

| 点 | PenguinHarness | ReAssay | 0015 口径 |
|---|---|---|---|
| 真相链 | Trace JSONL（AMSP） | Monitor `instruction`/`event`/`denial`（jsonl/SQL） | **REUSE 形状**：append-only + 恢复自链；不搬 AMSP 运行时 |
| 可逆 / rewind | 版本快照 tar；Session 自 Trace 恢复 | 指令正逆 + checkpoint + trial | 概念对齐；我方 BUILD＝两臂首差 |
| 外效应 | Environment + 审批 | Caps + denial + effect 屏障契约 | **REUSE**：admit-once / refuse 叙事 |
| 模型 | MMSP 网关，agent≠绑死模型 | `reassay-model` 边车 + greedy | 解耦一致；不搬 MMSP |
| UI | 重 Web / Electron | Assay/Edit/Brief + Session；桌面＝**Tauri**（STOP Electron） | 借「面纯渲染、引擎在下」；不借 Electron |
| 演进对象 | Skills/prompts 文件 | 工作策略 A/B（G1）、预搭建 agent entity | **STOP** 整仓 RSI 产品；可借「改前快照 + 记分」形状给 trial |
| 语言栈 | TS monorepo | Rust 核心（0006） | 单向：字段/流程；无第二运行时 |

## 可借 / 勿借

**可借（契约级）**

1. Trace＝唯一恢复源；索引库（SQLite）不抢真相。  
2. 工具逐步审批 + 审计。  
3. 错误收敛为可入流记录，而非引擎崩溃。  
4. Human / Model / Environment 三分界（对照我方 Boundary / Model / Protected）。  
5. 「进化只动可编辑文件态」——对照我方 FS 世界 + Caps，不改 Kernel。

**勿借 / STOP**

- Electron 桌面、整仓 `@prismshadow/*`、AMSP/MMSP 作为第二协议栈。  
- 内置 RSI toolkit 全家桶与 Benchmark 产品（违 Non-goal 通用框架 / Feature Restraint）。  
- 多用户 Server 作为核心交付。

## 对 ROADMAP 的启示

- **P1 Assay scrub**：对方 Trajectory/Trace 页＝「按记录 scrub」；我方应对 **Monitor seq**，不是另起 Trace 产品。  
- **P5 hash 链**：对方靠 JSONL 完整行；我方另有 REUSE verifyChain——仍按旁侧补，不抄 AMSP。  
- **G1**：对方 Optimizer×Evaluator 是选优向 RSI；我方保持两臂首差、拒选优（0017）。

## 证据等级

一手：官方 README / architecture docs / Apache-2.0 仓库说明。未克隆源码入 `research/`（体量大；需要时本机只读 clone，仍 gitignore）。
