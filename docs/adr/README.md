# ADR

更新 2026-11-10。ADR 记录关键架构决定，不记录需求清单和排期。

## 规则

- 一篇 ADR 只写一个决定，且 ≤ 4096 字节。
- 状态：`proposed` → `accepted` / `rejected`；只有设计评审能改成 `accepted`。
- 每篇固定为状态行 + 背景、决定、后果三段。
- 新 ADR 须在背景段写明所依据的需求决策（00 的 G1–G4 / Non-goals 1–6，或 01 的 §范围）；既有 13 篇不追溯补写。
- 被推翻的决定保留 `rejected` 和新 ADR 指针，不原地改写历史。
- ADR 是设计评审的输出物；没有 ADR 不通过设计评审。

## 索引

| ADR | 决定 | 状态 |
|---|---|---|
| [`0001-three-gates.md`](0001-three-gates.md) | 三个评审 gate 是硬门槛 | proposed |
| [`0002-fs-workspace.md`](0002-fs-workspace.md) | FS 是工作区 | proposed |
| [`0003-reversible-commands.md`](0003-reversible-commands.md) | 只有可逆指令对可注册并修改实体 | proposed |
| [`0004-append-only-events.md`](0004-append-only-events.md) | 事件进 append-only 总监控室 | proposed |
| [`0005-ab-backtest.md`](0005-ab-backtest.md) | 能力增长先做 A/B backtest | proposed |
| [`0006-rust.md`](0006-rust.md) | 选 Rust 为唯一实现语言 | accepted |
| [`0007-rust-after-audit.md`](0007-rust-after-audit.md) | Go+htmx 审计后维持 Rust | accepted |
| [`0008-our-primitives.md`](0008-our-primitives.md) | 内部原语优先于 MCP 原语 | accepted |
| [`0009-subtree.md`](0009-subtree.md) | 工作区是被指认的子树 | accepted |
| [`0010-feature-extraction.md`](0010-feature-extraction.md) | 注册功能经提取，文件操作指令化，禁止 bash | accepted |
| [`0011-registered-instructions.md`](0011-registered-instructions.md) | 注册指令集采纳 Python tools/fixed + tools/append | accepted |
| [`0012-extraction-source-transform.md`](0012-extraction-source-transform.md) | 提取口径定为源码变换（函数替换），声明式 manifest 退役 | accepted |
| [`0013-desktop-shell.md`](0013-desktop-shell.md) | 桌面壳 Wails + htmx（无 SSR），Electron 为研究门控 fallback | accepted |
| [`0014-two-arm-trial-slice.md`](0014-two-arm-trial-slice.md) | 两臂比较切片（可撤实验） | proposed |
| [`0015-build-or-reuse.md`](0015-build-or-reuse.md) | build or reuse 决策：REUSE / BUILD / STOP 定稿 | accepted |

新增决定时按编号递增，并同步更新本表与 [`../README.md`](../README.md)。
