# ADR-0010 注册功能经过提取，文件操作指令化

状态：accepted

## 背景

用户要求以 swe-mini 的 agent 能力为目标实现功能；允许注册 py3(uv) / rust / go / TS / Java / C 与 sqlite / pgsql；被注册的功能由编译器做一次提取，把内部文件操作换成我们的指令，禁止直接 bash。用户明确「要不要专门注册指令还在犹豫」，该点不得预先拍板。

上一代 Go 主干的 `exec` / `process` 原子允许自由 shell，[`../02-stack-audit.md`](../02-stack-audit.md) 已列为不移植项；MCP filesystem server 也只把 `idempotentHint` 当提示，不保证可逆或入史（见 [`../03-mcp-audit.md`](../03-mcp-audit.md)）。

## 决定

1. 提取＝把功能声明**全量**编译成 `fs.write` / `fs.remove` 指令与 `read` 观测事件；不启动任何进程，不提供字符串命令执行接口。
2. 改世界的操作经唯一注册门；逆元从执行前子树计算；指令对入 append-only 记录链。读作为 `external` 观测事件入史，重放零外发。
3. 白名单外 provider、未知动词、自由 shell 痕迹一律 fail-closed 并记 denial；提取失败不得留下部分世界改动。
4. 允许类别虽已列出，真实编译器 / 数据库进程属外部效应，须先过外部事件、契约钉住与 A/B backtest（S1 / S2），本轮不接。
5. 「是否为注册功能专门注册指令」**已裁定＝注册**：指令集采纳 Python `tools/fixed` + `tools/append`（用户此前从 bash 选出、py 最完整）；决定见 [`0011-registered-instructions.md`](0011-registered-instructions.md)。本 ADR 不再新增指令种类、不改注册门。

## 后果

- 好处：功能带来的 FS 改动全部可逆、可撤销、可重放；自由 shell 无法绕过记录链；工具进程不会穿透子树边界。
- 代价：本轮不能真的跑 `cargo test` / `uv` / `psql`；能力只到「声明式提取与指令化」，不是完整 coding agent。
- 约束：任何「起一个 bash 再补记日志」或「把 exec 当作可逆指令」的改动视为绕过本决定。方案与验收见 [`../05-feature-extraction.md`](../05-feature-extraction.md)。

补充（2026-11-10）：提取口径（声明式 / 源码变换 / 运行时拦截）已决——**源码变换为主**，声明式 manifest 退役；详见 [`0012-extraction-source-transform.md`](0012-extraction-source-transform.md)。本 ADR 第 1 点的「声明式」路径随之降为退役的次要路径，执行引擎（唯一门/逆元/记录链）不变。
