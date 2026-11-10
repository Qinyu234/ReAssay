# 重复造轮子审计：三分类

更新 2026-11-11。拉取源码后写，只定位重叠与兼容面，**不替用户拍板方向**。
源码在 `research/overlap-2026-11-11/`（`.gitignore` 忽略）。逐项一手出处见 [`07`](07-overlap-evidence.md)；上一轮结论见 git 历史 `75ca9ed`。**B 表已被 [`09`](09-prior-art.md) 修正。**

## 拉取结果

11 个目标：9 个拿到源码或文档，2 个不可得。开 proxy 后此前 6 个 `502 CONNECT tunnel failed` 全部变为 1–2 秒可达，smithers 与 Temporal 才补齐；`BOWLUNA/dsh-zcode-rewind`、`sirilee/dsh-rewind-plugin` 返回真 `Repository not found`（索引页在、源码无法复核），按二手处理。cordis 与 Temporal 服务端源码按裁定未展开。commit 清单见证据页。

## 定位

- 功能层已商品化：检查点、回溯、分叉、确定性重放、时间线 UI 四层都有成熟实现；一手源码确认 `75ca9ed` 的「做成平替必输」仍成立。
- 内部重复更贵：上一代 Go 主干已有反事实重放、A/B、逆元文本、append-only 链（ADR-0007），当前 Rust `src/` 是其概念子集。
- 最尖锐一条：已落地的 12 指令 / tombstone / verify 全在重叠区；差异化的授权矩阵（P2）、A/B backtest（S2）、形式化与极限负载（S3）一条未落地。

## A 不该再次实现

| 能力 | 谁已覆盖 | 处置 |
|---|---|---|
| 内容寻址 blob、去重、配额 | zcode-rewind（SHA-256 去重）、StateWeave `timetravel.py` | 不写第二套对象库 |
| 快照、逐工具检查点、行级 diff | checkpoint-rewind / turn-rewind / zcode-rewind | 不做 UI 级 rewind |
| 日志 fsync、撕裂修复、崩溃恢复 | DSH 官方 `2026-07-19-zstandard-jsonl-session-logs` | 借做法，不重造持久化层 |
| 时间线 / trajectory 视图 | DSH 官方 Trajectory、dsh-replay、traceview | 不做 trace viewer |
| 跨框架状态 schema | StateWeave Universal Schema v1（10 框架） | 不进适配广度竞争 |
| 编排 / durable execution / HITL | Temporal、LangGraph | 不写编排层 |
| 整机快照 fork | E2B、Daytona（`75ca9ed`） | 不碰 |

## B 应该实现

| 能力 | 一手空档 |
|---|---|
| 授权矩阵落在唯一写路径 | 各家均无 per-instruction 授权；AgentFS `tool_calls` 只是 insert-only 审计表，Temporal Command 不带授权谓词 |
| 逆元＝同一文法指令、重放重新过门 | DSH 靠先前内容哈希 / inverse delta，LangGraph 靠快照恢复；都不是可再授权的指令对 |
| 零外发重放 + 外部效应边界 | Temporal replay 重跑 workflow 代码；LangGraph `test_fork_always_re_runs_nodes` 证明 fork 重跑节点。本项目 `verify` 只读重建 |
| 配对反事实两臂比世界、指认首差、拒绝选优 | 一手材料中无对应契约；`75ca9ed` 结论 2 仍成立 |
| 形式化 / 属性测试 / 极端负载 gate、契约钉住 | 均未出现 |

## C 兼容让代码更有意义

| 兼容面 | 借什么 | 不借什么 |
|---|---|---|
| Temporal Command/Event 词汇 | 「请求动作 → 持久事件」信封，收口 DDL/DCL/TCL/DQL 类比 | 不借 replay 重跑代码；本项目 event 特指不可逆外部效应 |
| LangGraph `BaseCheckpointSaver` + conformance | 把记录链 / verify 适配成可跑 conformance 的契约，公开 PASS 与 KNOWN-GAP | 不引入 Python 运行时（ADR-0006） |
| DSH `session.jsonl` 事件信封 | 外来 trace 单向导入为事件，解接入成本漏斗 | 不接第二套文法作生产入口 |
| AgentFS `tool_calls` / `fs_whiteout` | 状态根落盘格式对齐，tombstone 与 whiteout 同义 | 不把世界搬进 SQLite 虚拟 FS |
| StateWeave `non_portable_warnings` | 不可迁移项必须显式声明 | 不借 10 框架适配器 |

## 边界

smithers 工作树 18264 文件未完整 checkout，结论取 `.git` 内 README 与 changeset 名；两个 DSH 插件为二手；Temporal 只读官方文档。未改方向、未写代码、未提交；采纳三分类须重走 gate 并出 ADR。
