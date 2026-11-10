# MCP 开源实现对照：原语优先

更新 2026-11-10。查证对象：MCP `2026-07-28` 官方规范、`modelcontextprotocol` 组织开源仓库（49 个，含 10 个官方 SDK、reference servers、registry、conformance）、官方 Rust SDK `rmcp`、filesystem reference server。本文只做对照；决定见 [`adr/0008-our-primitives.md`](adr/0008-our-primitives.md)。

## 查到的事实

MCP 数据层原语是「服务端能向模型提供什么」：

| 原语 | 方法 | 控制方 |
|---|---|---|
| Tools | `tools/list` / `tools/call` | 模型 |
| Resources | `resources/list` / `resources/read` | 应用 |
| Prompts | `prompts/list` / `prompts/get` | 用户 |
| Elicitation | `elicitation/create` | 服务端向用户要输入 |

`sampling` / `roots` / `logging` 已 deprecated。协议无状态：每个请求在 `_meta` 带 `protocolVersion` / `clientInfo` / `clientCapabilities`，用 `server/discover` 发现能力。传输为 stdio 与 Streamable HTTP；扩展有 Tasks、MCP Apps、企业授权。

开源实现两处关键事实：

1. `rmcp`（官方 Rust SDK）：`tokio` + `serde` + `schemars`，宏生成 tool router，features 切 transport。README 明确无 `Last-Event-ID` 恢复、POST 不重试（server 可能已处理）、不保证跨请求内存状态；没有逆元、journal 或 replay。
2. filesystem reference server：15 个工具，允许目录由命令行参数给定；`Roots` 是 deprecated 的 2025-era 便利机制，规范原文说它是「informational guidance rather than an access-control mechanism」，协议不强制。路径检查基于名字，hard link 是已知 caveat；`write_file` 明确非崩溃原子。`idempotentHint` / `destructiveHint` 只是 hints，不是保证。没有 undo、操作日志或确定性重放。

servers 仓库自述「not production-ready」。

## 差异不在语言，在轴的取向

MCP 原语是**面向调用方的能力描述**：谁能调、参数长什么样、结果怎么回。它不承诺世界状态、不要求逆元、不要求记录；规范把安全与授权留给实现方。

我们的原语是**面向世界状态的承诺**（[`01-prd.md`](01-prd.md)）：指令＝强制可逆的指令对 + 注册 + 全量记录；事件＝不可逆，分外部事件与发往外部的消息，由 append-only 总监控室记录并分发；FS 工作区是硬边界；内部状态重放包含指令与事件流状态；能力增长先过 A/B backtest。

一句话：`tools/call` 是一次可能被重试、可能已生效、没有逆元的 RPC；我们的指令是一次留下前后对照、可撤销、可回放的状态变更。两者不在同一层，不能互相翻译。

## 逐项裁定

| MCP | 裁定 | 理由 |
|---|---|---|
| Tools / `tools/call` | 不进内部 | 无逆元、无记录要求；副作用可能重复投递 |
| Resources | 不进内部 | 只读投影；「读走内存投影」已被 02 审计否掉 |
| Roots | 不进内部 | 已 deprecated 且非访问控制；FS 边界须由系统强制 |
| Sampling | 不进内部 | 已 deprecated；模型走外部事件 |
| Notifications / subscriptions | 不进内部 | 推送不是 append-only 事实链 |
| Tasks | 不作状态真值 | 句柄可由事件承载，历史只认记录链 |
| 动态工具清单 / 能力增长 | 不直接采用 | 能力增长须先过 A/B backtest（ADR-0005） |
| `_meta` 版本与能力显式声明 | 借工程做法 | 作为事件信封字段钉住 provider 契约 |
| 确定性 list 顺序、错误分类、取消传播、conformance 测试 | 借工程做法 | 属 gate 证据与传输细节 |

## 边界规则

将来若要说 MCP，只能在边缘做适配器：入站请求先翻译成**候选指令**，过唯一注册门；出站请求与响应分别记为发往外部的消息与外部事件；会话状态、工具清单、缓存都不作为世界真值；任何 MCP 工具不得直接注册为我们的指令。核心不依赖 `rmcp`，不引入第二运行时。

参照它怎么把协议讲清楚、怎么测一致性；不参照它把能力暴露给模型的方式。
