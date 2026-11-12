# ADR

更新 2026-11-12。只索引现行决定。过程稿见 git。

规则：一篇一事 ≤4096B；`proposed`→`accepted`/`rejected`；背景引用 00/01。

| ADR | 决定 | 状态 |
|---|---|---|
| [`0001`](0001-three-gates.md) | 三 gate 硬门槛 | accepted |
| [`0006`](0006-rust.md) | 唯一语言＝Rust | accepted |
| [`0007`](0007-rust-after-audit.md) | 不回迁 Go+htmx | accepted |
| [`0009`](0009-subtree.md) | 工作区＝子树 | accepted |
| [`0014`](0014-two-arm-trial-slice.md) | 两臂比较切片 | accepted |
| [`0015`](0015-build-or-reuse.md) | REUSE/BUILD/STOP；`*.reuse/` | accepted |
| [`0016`](0016-minimal-agent-rewind.md) | 最小 agent + checkpoint | accepted |
| [`0017`](0017-ab-target.md) | A/B 靶心 / AB0 | accepted |
| [`0018`](0018-agent-three-blocks.md) | Agent 框架＝预搭建 entity | accepted |
| [`0019`](0019-event-instruction-stream.md) | 事件+指令流＝模式源 | accepted |
| [`0020`](0020-context-in-fs.md) | 上下文在 FS | accepted |
| [`0021`](0021-model-pricing-greedy.md) | 计价 SQL + greedy | accepted |
| [`0022`](0022-light-mcp.md) | 轻量 MCP→可逆 FS | accepted |
| [`0023`](0023-greedy-session-batch.md) | 多 session 比价 | accepted |
| [`0024`](0024-port-unification.md) | Port 不作内核轴 | rejected |
| [`0025`](0025-append-only-log-epov.md) | Log EPOV | accepted |
| [`0026`](0026-v1-modules.md) | 七模块能力图 | accepted |
| [`0027`](0027-sql-event-log-profile.md) | SQL 事件库 + profile | accepted |
| [`0028`](0028-fs-graph-sql-subsyntax.md) | FS 图 SM；SQL 子语法 | accepted |
| [`0029`](0029-kernel-compilers-draft.md) | 流水线三 compiler（≠语言） | accepted |
| [`0030`](0030-kernel-meta-registry.md) | Kernel 元注册；Engine∋Kernel | accepted |
| [`0031`](0031-two-worlds-event-mandatory.md) | 三层；FS/SQL 基元 | accepted |
| [`0032`](0032-reuse-boundaries-yolofs-wal-snapshot-sandbox.md) | YoloFS/WAL 等复用边界 | accepted |
| [`0033`](0033-kernel-zones-registry.md) | 分区；预替换；仅 rust 可 rustc | accepted |
| [`0034`](0034-dangerous-operation-auth.md) | 危险五步；`danger_execute` | accepted |
| [`0035`](0035-desktop-shell.md) | 桌面＝Tauri；`desktop/` 脚手架 | accepted |
| [`0036`](0036-assay-scrub-monitor-seq.md) | Assay 按 Monitor seq scrub | accepted |
| [`0037`](0037-ui-evidence-console-tokens.md) | Claude Code 表面 token | accepted |
