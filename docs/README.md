# 文档

更新 2026-11-10。

## 硬限制

**每篇活跃文档 ≤ 4096 字节。** 范围是根 `README.md`、`ROADMAP.md` 与 `docs/**/*.md`；以 `wc -c` 为准。超限即不合格：压缩、拆分或删除，不设例外。

检查命令：

```bash
find README.md ROADMAP.md docs -type f -name '*.md' -size +4096c -print
```

无输出即通过。

## 当前文档

| 文件 | 内容 |
|---|---|
| [`00-goal.md`](00-goal.md) | 唯一目标：接入 FS 系统，让 FS 是工作区 |
| [`01-prd.md`](01-prd.md) | 背景、范围、术语、三个评审 gate |
| [`02-stack-audit.md`](02-stack-audit.md) | 上一代 Go + htmx 技术栈审计 |
| [`03-mcp-audit.md`](03-mcp-audit.md) | MCP 开源实现对照，原语优先 |
| [`04-subtree.md`](04-subtree.md) | 子树方案、风险与 P0 验收 |
| [`05-feature-extraction.md`](05-feature-extraction.md) | 功能提取方案、风险与 S0 验收 |
| [`06-overlap-audit.md`](06-overlap-audit.md) | 拉取源码后的重复造轮子审计与三分类 |
| [`07-overlap-evidence.md`](07-overlap-evidence.md) | 上篇的逐项目一手证据与出处 |
| [`08-workplan-revision.md`](08-workplan-revision.md) | 修正版工作计划：立刻迁移 / 重写 / 停止 |
| [`09-prior-art.md`](09-prior-art.md) | 既有实现谱系；修正 06 的 B 表与 08 的 A/B 清单 |
| [`10-goal-audit.md`](10-goal-audit.md) | 目标重定向审计：新旧对照、支持论据、四处待裁定张力 |
| [`11-build-or-reuse.md`](11-build-or-reuse.md) | 按 G4 / Non-goal 6 的 build / reuse / stop 取舍 |
| [`adr/README.md`](adr/README.md) | ADR 索引与规则 |
| [`README.md`](README.md) | 本索引与硬限制 |

根目录 [`../README.md`](../README.md) 只是仓库入口；[`../ROADMAP.md`](../ROADMAP.md) 是执行顺序与三个 gate 状态的入口。

## 当前骨架

`src/` 是零依赖 Rust CLI：`init / list / read / write / remove / undo / event / records / verify / feature / tools`；模块划分见根 [`../README.md`](../README.md) 的文件导航。

- 世界＝子树快照 `snapshot()`；状态根在子树外并启动时断言；硬链接、符号链接、Windows 保留名与备用数据流按「不属于子树」拒绝。
- 只有注册的 12 条指令能改子树（8 可变：`write` `edit` `insert` `append` `delete_path` `restore_path` `copy_path` `move_path`；4 只读观测：`read` `list_dir` `stat_path` `stat_blob`）；每条可变指令先算逆元、再执行、再连同逆元入记录链；被拒绝的指令也入链。
- `delete_path` 是墓碑：字节留状态根下对象库、文件不可见；`restore_path` 解墓碑。
- 事件分 `external` / `outbound`，带契约版本；`verify` 只读地按记录链重放内部状态（含 tombstone 簿记），与真实子树比对，零外发。
- `cargo test`：30 项，覆盖撤销、拒绝、二进制内容、保留名、硬链接逃逸、状态根外置、tombstone 往返、全 12 动词提取与带外篡改检测。
- `tools/`：同契约的 5 种参考端口（py3/go/ts/java/c），见 [`../tools/README.md`](../tools/README.md)；CI 不编译。

仍是骨架：未接模型、未做 A/B backtest、形式化验证与极限负载标定。

## 规则

- 00 只写唯一目标；PRD 写背景与范围，不另立目标。
- 一篇 ADR 只写一个决定，固定四段：背景、决定、后果、状态。
- 三个评审 gate 是硬门槛；设计评审必须输出 ADR；顺序与当前状态只写在 ROADMAP。
- 不写状态台账、估时、覆盖率清单和多层判据编号；排期只写顺序与依赖，不写时间。
- 没实现的东西不写成已完成。
- 新增内容先看能否放进现有文档且仍小于 4096 字节；不能才新增，并同步更新本表。
- 旧实现与旧文档只从 git 历史查；不新建归档，不把历史材料重新变回主干。
