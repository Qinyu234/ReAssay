# ADR-0015 build or reuse 决策

> **被 [0045](0045-projection-first.md) 修正（2026-11-15）**：STOP 列表中的「VM fork / 第二对象库」是历史决定；分叉/backtest 是 Event Sourcing 原生能力（Fowler 2005 multiple time-lines），当前顺序＝先投影（`reassay model`）再分叉，在投影通过冷启动续跑验收前冻结；STOP 的其余条目仍然有效（diff/trace 仪表盘、编排/HITL、第二运行时、渲染层等）。
> ADR 是事后决定记录，正文保持原样。
> **被 [0046](0046-three-views.md) 补充（2026-11-15）**：Assay/Edit/Brief 以「三个 fold_id、UI 零本地真相、全部记录」的新定义另记为设计记录；**不恢复** 0038 删除的旧渲染层，0038 的 STOP 条件未解除。本行不改变撤回决定。

状态：accepted

## 背景

G1–G4、Non-goal 1/5/6；[`../12-evaluation-criteria.md`](../detail/12-evaluation-criteria.md)（默认不建）。重叠证据原 docs/06–11，见 git。用户 2026-11-11 授权。

## 决定

**REUSE**（借格式/契约/单向导入；无第二运行时，0006）：可逆引擎形态、effect 屏障、append-only 证据链、jsonl 耐撕、内容寻址/whiteout、conformance 形状、授权谓词落点（详见 git 历史 06–11 表）。  
**落点**：抄来的契约原文放在对应模块旁 `*.reuse/`（索引 [`../../src/REUSE.md`](../../src/REUSE.md)）；实现仍在同名 `.rs`。

**BUILD**（仅两块）  
1. A/B 框架：两臂/可控条件/留痕 → `trial`（0014）。  
2. 配对反事实：首差、拒选优 → `first_difference`。  

撤回「注册契约判据」自建（违 Non-goal 5/6）。`verify_chain`/`prev_hash` **已落地** `record`（旁侧仍留契约原文）。

**STOP**：diff/trace **仪表盘**、跨框架 schema、编排/HITL、VM fork、第二对象库、feature manifest、**多语言端口/第二运行时**、**Wails**、**Electron**。  
**非 STOP**：语言预替换（0033）。**撤回**：Assay/Edit/Brief+Session 与桌面 Tauri 脚手架——渲染层整层删除（[`0038`](0038-delete-render-layer.md)）。

EPOV 脊梁在薄 `Monitor`/`Engine` 上演进（0025/0018），不另搭通用 log 平台。

## 后果

面收敛；A/B 靶心 0017。后续须过 12 的 BUILD 举证。
