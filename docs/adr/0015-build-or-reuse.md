# ADR-0015 build or reuse 决策

状态：accepted

## 背景

G1–G4、Non-goal 1/5/6；[`../12-evaluation-criteria.md`](../12-evaluation-criteria.md)（默认不建）。重叠证据原 docs/06–11，见 git。用户 2026-11-11 授权。

## 决定

**REUSE**（借格式/契约/单向导入；无第二运行时，0006）：可逆引擎形态、effect 屏障、append-only 证据链、jsonl 耐撕、内容寻址/whiteout、conformance 形状、授权谓词落点（详见 git 历史 06–11 表）。  
**落点**：抄来的契约原文放在对应模块旁 `*.reuse/`（索引 [`../../src/REUSE.md`](../../src/REUSE.md)）；实现仍在同名 `.rs` / `web/`。

**BUILD**（仅两块）  
1. A/B 框架：两臂/可控条件/留痕 → `trial`（0014）。  
2. 配对反事实：首差、拒选优 → `first_difference`。  

撤回「注册契约判据」自建（违 Non-goal 5/6）。`verify_chain`/`prev_hash` **已落地** `record`（旁侧仍留契约原文）。

**STOP**：diff/trace **仪表盘**、跨框架 schema、编排/HITL、VM fork、第二对象库、feature manifest、**多语言端口/第二运行时**、**Wails**、**Electron**。  
**非 STOP**：Assay/Edit/Brief+Session；语言预替换（0033）；桌面 **Tauri**（[`0035`](0035-desktop-shell.md)，`desktop/` 脚手架）。

EPOV 脊梁在薄 `Monitor`/`Engine` 上演进（0025/0018），不另搭通用 log 平台。

## 后果

面收敛；A/B 靶心 0017。后续须过 12 的 BUILD 举证。
