# 最小工作情景

更新 2026-11-16。**基础工作**定义与验收指针。强制判决见 [`decision-plan-build-reuse.md`](decision-plan-build-reuse.md)「最小工作情景」。

## 一句话

能在本仓受保护内容里，用 **Py（ML）+ Go（web／敏捷）+ TS（现代界面）+ Rust（性能次要）+ Java（GC／OOP／旧系统）** 写小项目、编译／跑；协作边界用 **Rust 出口的超薄 C ABI**（**无** `.c`／`.cpp`）。Agent 底盘＝0040 记忆 + context／model／command 三块。

## 与 agent 三块

| 块 | 本情景要求 | 落点 |
|---|---|---|
| Memory | claude-like：笔记在世界、≤4KB、有 `source_seq` | `src/memory.rs`（0040） |
| Context | 信息等价 message | 既有 `context`／`message` |
| Model | prefix maxing／batch／streaming **按需** | 计价／前缀 REUSE `reassay-model`；streaming **延后 BUILD** |
| Command | 截断、解析重试、路由 | `src/command_route.rs`（薄） |

三块允许紧耦合；不另起框架。

## 验收

见 `tests/min_work_scenario.rs`：写入五语源、工具准入、可选执行；memory 正反；ABI 无 cpp；command 重试一次。
