# 修正版工作计划：迁移与重写

更新 2026-11-11。依据 [`06-overlap-audit.md`](06-overlap-audit.md) 三分类。**A/B 清单已被 [`09-prior-art.md`](09-prior-art.md) 修正。**
**需求评审输入**：清单已确立，确认前不改 [`../ROADMAP.md`](../ROADMAP.md) 的 gate 状态；确认后并入，不另立第二入口。目标仍以 [`00-goal.md`](00-goal.md) 为准。

## 前提

- 迁移＝采用外部格式 / 契约 / 工程做法，不搬第二语言运行时（ADR-0006），不把世界搬进 SQLite 虚拟 FS（00 目标）。
- 重写＝Rust `src/` 内实现；上一代 Go 主干只继承概念与测试策略（ADR-0007）。

## A 立刻迁移（停止自建）

| # | 迁移什么 | 借自 | 落点 | 验收 |
|---|---|---|---|---|
| A1 | 对象库改内容寻址去重；tombstone 与 whiteout 同义 | AgentFS `fs_whiteout`、zcode-rewind blob | `engine.rs` `object_path`/`retain_object` | 同内容只存一份；`verify` 仍 matched |
| A2 | 记录链补 checksum、撕裂尾修复 | DSH `2026-07-19` session-log 笔记 | `record.rs` `append`/`open` | 注入半行尾后重开可恢复 |
| A3 | 事件信封加「请求动作 → 已发生事件」标记 | Temporal Command/Event 词汇 | `monitor.rs` `EventKind` | 每条可判两类；重放零外发 |
| A4 | conformance：base 必测 / extended 可选，公开 PASS 与 KNOWN-GAP | LangGraph `checkpoint-conformance` | Rust 测试模块 | 一页可跑，缺口明写 |
| A5 | 外来 trace 单向导入为事件 | DSH `session.jsonl` | 新 CLI 入口 | 导入后可 replay |

现状：`record.rs` 有 append+sync 但无 checksum / 撕裂修复；`engine.rs` 按路径全量写字节、无去重；`monitor.rs` 有指令 / 事件二分但无 Command/Event 标记。

## B 重写（外部没占住）

| # | 重写什么 | 一手空档 | 落点 |
|---|---|---|---|
| B1 | 授权矩阵：借 DDL/DCL/TCL/DQL 分类，规则与主体类别解耦，grant 与 effect 同序入链 | 各家唯一写路径均无 per-instruction 授权 | 新 `policy.rs` + `engine.rs` 唯一门 |
| B2 | 逆元＝同一文法指令，重放时重新过门 | DSH 靠内容哈希 / delta、LangGraph 靠快照，都不是可再授权指令对 | `monitor.rs` / `instruction.rs` |
| B3 | 反事实两臂比世界、指认首差、拒绝选优；A/B backtest 与契约钉住 | 一手材料无对应契约；上一代 Go 有，按 ADR-0007 只继承概念 | 新 `backtest.rs` |
| B4 | 形式化 / 属性测试 / 极端负载 gate | 各家均未出现 | 测试层 |
| B5 | go/ts/java/c 按 py3 PoC 重构为拦截式 shim（权限 + 逆元门 + 编译前替换） | ADR-0012 已定，四端口仍是纯参考 | `tools/*` |
| B6 | 桌面壳只做 htmx 状态展示，不自建 rewind / 时间线 UI | 时间线 UI 已商品化 | `tools/desktop/frontend` |

## C 停止与退役

不写第二套对象库、快照 diff UI、trace viewer、编排 / HITL / VM fork；`src/feature.rs` 声明式 manifest 按 ADR-0012 退役（留测试夹具）；不引入 Python/Node 运行时。

## 顺序与 gate

1. 需求评审：确认清单与优先级。
2. 设计评审：出 ADR（迁移项格式兼容决策、B1 范围）；无 ADR 视为方案未记录。
3. 实现：A1→A2→A3→A4（地基）→B1→B2（核心）→A5→B3→B4→B5→B6。
4. 交付评审：验收结论、Bug 清单、回滚方案写回 ROADMAP。

只写顺序与依赖，不写估时、状态台账、覆盖率清单。

## 未决

B1 授权矩阵范围（spec §9 #14 未裁定）；DDL/DCL/TCL/DQL 是否正式成为指令分类（上轮为疑问语气，本计划只借词汇）；Wails 与 Tauri（ADR-0013 已 accepted Wails，双运行时张力仍在）。本轮未改 ROADMAP。
