# ADR-0018 Agent 三块：compiler / model / mcp

> **被 [0045](0045-projection-first.md) 修正（2026-11-15）**：三块（Compiler/Model/MCP）的名词口径 → 以 0045 为准：对应用户三段论（model server / context worker / `CommandCompiler`），MCP 五义收敛为「请求面」；模型返回后处理用既有词 `CommandCompiler`，不另起名。
> 三块是流水线位置，不是注册项。
> ADR 是事后决定记录，正文保持原样。

状态：accepted

## 背景

G1–G4、Non-goal 1/2/5/6；0015–0017。产品 agent≠scripted 面；须 compiler + model + MCP，挂 [`0019`](0019-event-instruction-stream.md) 流。两臂＝同一 `machine` 脚本面（0016）。用户钉死：FS/SQL＝entity **基元**；本三块＝**预搭建的 agent 框架 entity**，默认完全权限、可改。

## 决定

1. **定位**：Agent 框架＝用 FS·SQL 基元预先搭建的 entity（非第二内核）；Caps 默认真全开，运行期可收紧/改写。≠ 两臂脚本面（0016）。  
2. **三块**（流水线；≠ 0033 语言预替换）  
   - **Compiler**：FS 消息块→有界上下文（0020）；greedy 单对话截断；无网络。  
   - **Model**：块进出；外发＝event；完成双同步（0020）；重放拒外发。边车 `reassay-model`。  
   - **MCP**：message + **拦截式 bash→可逆 FS**（0022）；无重型 `rmcp`。  
3. **抄代码**：准抄协议/信封/HTTP JSON；契约旁侧 `src/*.reuse/`；不准搬第二运行时。  
4. **仓**：核心零依赖；model 依赖不回流。  
5. **非目标**：通用框架产品、插件市场、选优、diff 仪表盘；把框架冻成不可改黑盒。渲染层已删（[`0038`](0038-delete-render-layer.md)）。

## 后果

三块可换以便 G1；须防绕过 `Engine`。0016 降为夹具。与 [`0030`](0030-kernel-meta-registry.md) entity 口径一致。
