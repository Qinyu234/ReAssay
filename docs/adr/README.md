# ADR 索引

更新 2026-11-14。只索引现行决定。过程稿见 git。

**功能排序不在 ADR 里**——见 [`../02-priority.md`](../02-priority.md)。ADR 是**事后决定记录**，读工作不需要它们。一篇一事 ≤4096B；背景只引用 00/01/02。

| 组 | ADR |
|---|---|
| **边界** | [`0009`](0009-subtree.md) 工作区＝子树 · [`0006`](0006-rust.md) 唯一语言＝Rust |
| **指令与可逆** | [`0016`](0016-minimal-agent-rewind.md) 脚本面＝既有指令面 · [`0019`](0019-event-instruction-stream.md) 事件+指令同流 · [`0025`](0025-append-only-log-epov.md) Log EPOV · [`0028`](0028-fs-graph-sql-subsyntax.md) FS 图 SM / SQL 子语法 · [`0030`](0030-kernel-meta-registry.md) Kernel 元注册 · [`0031`](0031-two-worlds-event-mandatory.md) 三层 · [`0033`](0033-kernel-zones-registry.md) 分区与预替换 · [`0034`](0034-dangerous-operation-auth.md) 危险五步 · [`0039`](0039-decision-points-in-chain.md) 决策点入链 · [`0041`](0041-atomic-call-time-and-commutativity.md) τ 与可交换 · [`0041a`](0041a-grammar-vs-atoms.md) 语法 vs 原子 |
| **记忆** | [`0040`](0040-agent-memory.md) 三层＋4KB 记录（记忆住在世界，不另造 API） |
| **A/B** | [`0014`](0014-two-arm-trial-slice.md) 两臂切片 · [`0017`](0017-ab-target.md) 靶心 AB0 |
| **工程** | [`0001`](0001-three-gates.md) 三 gate · [`0015`](0015-build-or-reuse.md) REUSE/BUILD/STOP · [`0032`](0032-reuse-boundaries-yolofs-wal-snapshot-sandbox.md) 复用边界 · [`0038`](0038-delete-render-layer.md) 删渲染层（0035/0036/0037 随之废止） · [`0042`](0042-ordering-module-reuse.md) 排序模块 BUILD · [`0043`](0043-reversibility-model-boundary.md) 可逆性的模型边界 · [`0044`](0044-registration-is-a-role.md) 注册＝声明角色 |
| **冻结** | [`0018`](0018-agent-three-blocks.md) Agent 三块 · [`0020`](0020-context-in-fs.md) 上下文在 FS · [`0022`](0022-light-mcp.md) 轻量 MCP · [`0027`](0027-sql-event-log-profile.md) SQL 事件库 · [`0029`](0029-kernel-compilers-draft.md) 流水线三 compiler · [`0026`](0026-v1-modules.md) 七模块 |
| **已废止** | [`0024`](0024-port-unification.md) Port 内核 |

「冻结」组＝不在 T0 路径、也无两臂举证，按 [`02-priority.md`](../02-priority.md) T3 保持原样不动。

未出现的编号 0002-0005、0007-0008、0010-0013、0021、0023 是过程稿，未保留在现行索引；不补号、不重排。
