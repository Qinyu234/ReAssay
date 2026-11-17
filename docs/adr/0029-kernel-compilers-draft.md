# ADR-0029 Kernel 与流水线三 compiler（初稿）

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

状态：accepted

## 背景

G1–G4；[`0025`](0025-append-only-log-epov.md)、[`0026`](0026-v1-modules.md)、[`0027`](0027-sql-event-log-profile.md)、[`0028`](0028-fs-graph-sql-subsyntax.md)。用户裁定：① 仓库按 **`src/` + `data/`** 排列；② **entity 基元＝FS、SQL**；③ **Agent 框架＝预搭建 entity**；④ 交流由 **kernel 统一管理**，**timetravel 与鉴权同级**。

**消歧**：本稿「三 compiler」＝**流水线** context · model · command（产品面 0018）。**≠** [`0033`](0033-kernel-zones-registry.md) 的 **语言** `compiler.{rust,go,py,ts}` 预替换。术语见 [`../01-prd.md`](../detail/01-prd.md)。

## 决定（初稿流水线）

```
context compiler ──(信息等价的 message 块)──► model server
                                                 │ 组装全文 → 推理 → 结果
                     ┌───────────────────────────┴──────────────────────────┐
                     ▼                                                      ▼
              录入 log（DB/jsonl）                                command compiler
                     │                                      解析 → 各实体允许形
                     └──────────────► kernel 交流 ◄─────────────────────────┘
                                      鉴权 · timetravel · 入世界
```

1. **Context compiler**：发送用 message，信息等价。草稿：`context` / `message` / `complete`。  
2. **Model server**：组装全文、推理。草稿：`crates/reassay-model`。  
3. **结果双分叉**：① 录入 log；② → command compiler。  
4. **Command compiler**：编成已注册实体允许形——FS / SQL。草稿：`machine` / `sql_subset` / `instruction`。  
5. **Kernel**：升格见 [`0030`](0030-kernel-meta-registry.md)。落点：`src/kernel/` + `engine`/`monitor`。  
6. **Entity**：基元＝FS+SQL；Agent 框架＝预搭建（0018）；≠ 两臂脚本面。  
7. **布局**：`src/`+`crates/`＝代码；`data/`＝世界资产；`docs/`＝决策；`user/` ignore。

## 非目标（本稿）

第二内核；多实体插件市场；DDL/DCL 默认可 rewind。

## 后果

- 好处：流水线可讲；与 0033 语言 compiler 词面分离。  
- 代价：Bus 全强制仍是目标（0030 现况）；模块名未全部改名。  
- 2026-11-12 评审：接受为**流水线地图**（非实现完成证明）；语言预替换以 0033 为准。
