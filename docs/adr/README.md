# ADR

更新 2026-11-12。只索引**现行**决定。被覆盖或过程性 ADR 已删，内容在 git 历史。

## 规则

- 一篇一事，≤4096 字节；状态 `proposed` → `accepted` / `rejected`。
- 背景须引用需求决策（00 的 G1–G4 / Non-goals，或 01 范围）。
- 设计评审才能把状态改为 accepted。

## 现行索引

| ADR | 决定 | 状态 |
|---|---|---|
| [`0001-three-gates.md`](0001-three-gates.md) | 三个评审 gate 是硬门槛 | accepted |
| [`0006-rust.md`](0006-rust.md) | 唯一实现语言＝Rust | accepted |
| [`0007-rust-after-audit.md`](0007-rust-after-audit.md) | 不回迁 Go + htmx | accepted |
| [`0009-subtree.md`](0009-subtree.md) | 工作区＝被指认子树 | accepted |
| [`0014-two-arm-trial-slice.md`](0014-two-arm-trial-slice.md) | 两臂比较切片 | accepted |
| [`0015-build-or-reuse.md`](0015-build-or-reuse.md) | REUSE / BUILD / STOP；旁侧 `*.reuse/`；澄清 UI/Tauri/多语言 | accepted |
| [`0016-minimal-agent-rewind.md`](0016-minimal-agent-rewind.md) | 最小 agent + checkpoint/restore | accepted |
| [`0017-ab-target.md`](0017-ab-target.md) | A/B 测试目标与首轮 AB0 | accepted |
| [`0018-agent-three-blocks.md`](0018-agent-three-blocks.md) | Agent 框架＝预搭建 entity（compiler/model/mcp；全权可改） | accepted |
| [`0019-event-instruction-stream.md`](0019-event-instruction-stream.md) | 事件+指令流＝唯一模式源 | accepted |
| [`0020-context-in-fs.md`](0020-context-in-fs.md) | 上下文在 FS：消息块、双同步、可选 session | accepted |
| [`0021-model-pricing-greedy.md`](0021-model-pricing-greedy.md) | 计价进 SQL；公开 feed 同步；greedy（含 output/batch） | accepted |
| [`0022-light-mcp.md`](0022-light-mcp.md) | 轻量 MCP：拦截式 bash→可逆 FS | accepted |
| [`0023-greedy-session-batch.md`](0023-greedy-session-batch.md) | 多 session 比价 + batch/speed（废止 2×fresh） | accepted |
| [`0024-port-unification.md`](0024-port-unification.md) | 挂接四类/Port 不作内核轴心 | rejected |
| [`0025-append-only-log-epov.md`](0025-append-only-log-epov.md) | Log：Equivalence / Permission / Ordering / Verification | accepted |
| [`0026-v1-modules.md`](0026-v1-modules.md) | 第一版七模块：FS / Log / Snapshot / Reconstruct / Adapter / Registry / Boundary | accepted |
| [`0027-sql-event-log-profile.md`](0027-sql-event-log-profile.md) | SQL 事件库 + `user/profile|projects` + 可回退 SQL 子集（sqlite/pgsql） | accepted |
| [`0028-fs-graph-sql-subsyntax.md`](0028-fs-graph-sql-subsyntax.md) | FS＝图 SM+指令替代；SQL＝子语法（与 FS 分派） | accepted |
| [`0029-kernel-compilers-draft.md`](0029-kernel-compilers-draft.md) | 流水线三 compiler 地图（≠语言预替换） | accepted |
| [`0036-assay-scrub-monitor-seq.md`](0036-assay-scrub-monitor-seq.md) | Assay 按 Monitor seq 只读 scrub | accepted |
| [`0037-ui-evidence-console-tokens.md`](0037-ui-evidence-console-tokens.md) | UI 借 Archify Evidence Console token | accepted |
| [`0030-kernel-meta-registry.md`](0030-kernel-meta-registry.md) | Kernel 元注册；HLC/Bus 目标 vs 现况 | accepted |
| [`0031-two-worlds-event-mandatory.md`](0031-two-worlds-event-mandatory.md) | 三层；基元 FS/SQL；语言 compiler＝适配器 | accepted |
| [`0032-reuse-boundaries-yolofs-wal-snapshot-sandbox.md`](0032-reuse-boundaries-yolofs-wal-snapshot-sandbox.md) | YoloFS/WAL/快照/sandbox 与 Kernel 协议的复用边界 | accepted |
| [`0033-kernel-zones-registry.md`](0033-kernel-zones-registry.md) | 分区；预替换仅 rust 可 rustc/runbin | accepted |
| [`0034-dangerous-operation-auth.md`](0034-dangerous-operation-auth.md) | 危险五步；`danger_execute` 已接 | accepted |
| [`0035-desktop-shell.md`](0035-desktop-shell.md) | 桌面＝Tauri 选型；脚手架未建 | accepted |
