# ADR-0008 内部原语优先于 MCP 原语

状态：accepted

## 背景

用户裁定：参照 MCP 开源实现，但采用不同思路，大部分场合优先选择我们自己的原语。查证见 [`../03-mcp-audit.md`](../03-mcp-audit.md)：MCP `2026-07-28` 的原语是 tools / resources / prompts / elicitation，roots、sampling、logging 已 deprecated；官方 Rust SDK `rmcp` 与 filesystem reference server 都不提供逆元、操作日志或确定性重放，且明确 POST 不重试（server 可能已处理）。

PRD 的硬约束（只有可逆指令对可注册、只有注册指令可改实体、任意指令必须记录、内部状态重放含事件流状态）与 provider 漂移、能力增长需 A/B backtest 的背景，要求原语面向世界状态，而不是面向模型调用面。

## 决定

1. 内部只用自有原语：指令（可逆对、极端严格注册、全量记录）、事件（外部事件 / 发往外部的消息，进 append-only 总监控室）、FS 工作区（硬边界）、记录链重放、A/B backtest。
2. MCP 只作外部参照与边缘适配层，不作内部抽象；tools / resources / prompts / roots / sampling / notifications / tasks 均不进入核心。
3. 只借工程做法：per-request 显式版本与能力声明（落到事件信封，用于契约钉住）、确定性列表顺序、协议错误与执行错误分离、取消传播、conformance 测试纪律。借来的做法不得改变记录链全序与零外发重放。
4. 核心不依赖官方 SDK，不引入第二运行时；接适配器须新开 ADR，并通过设计评审与 A/B backtest。

## 后果

- 好处：可逆、可撤销、可重放留在类型与注册门里，不被「一个可重试的 RPC」稀释；provider 漂移由事件信封的版本字段暴露，而非靠模型适配。
- 代价：不能直接复用 MCP 生态的 server、工具清单与客户端；要接生态就自己写适配器并承担契约维护。
- 约束：把 MCP tool 直接注册为指令、用 resources 当世界视图、用 roots 当 FS 边界，都视为绕过本决定。最小实现见 `src/` 的指令门与总监控室骨架，仍是骨架，不等于 PRD 已满足。
