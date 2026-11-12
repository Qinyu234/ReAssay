# 调研：PenguinHarness（参考，不入库）

更新 2026-11-12。一手：[penguin-harness](https://github.com/Prism-Shadow/penguin-harness)（Apache-2.0）、[架构](https://penguin.ooo/docs/architecture/)。  
按 0015：只借契约形状；不搬 TS / Electron。

## 要点

本地 agent harness：模型固定，演进 prompts/Skills/tools。面＝CLI+Web+Electron+SDK。叙事＝RSI（多 toolkit 同跑记分）。

| 层 | 职责 |
|---|---|
| CLI/Web | 纯渲染；HTTP + AMSP/SSE |
| Server | Human 边界；**非** Trace 真相 |
| core | ReAct 编排三接口 |
| `~/.penguin/data` | 状态 + **append-only Trace JSONL** |

三界：Human · LLM · Environment。错误变入流消息。工具逐步审批。进化只动可编辑文件态。

## 对照 ReAssay

| | Penguin | ReAssay | 0015 |
|---|---|---|---|
| 真相链 | Trace JSONL | Monitor jsonl/SQL + hash 链 | REUSE 形状；不搬 AMSP |
| 可逆 | 快照 tar | 正逆指令 + checkpoint | BUILD＝两臂首差 |
| 桌面 | Electron | **Tauri**（STOP Electron） | 借「面纯渲染」 |
| 栈 | TS | Rust（0006） | 单向字段/流程 |

**可借**：Trace＝恢复源；逐步审批；错误入流；三分界；进化不动 harness 核。  
**STOP**：Electron、整仓 SDK、AMSP/MMSP 第二协议、RSI 全家桶、多用户 Server 核心交付。

一手文档级；未克隆入库。
