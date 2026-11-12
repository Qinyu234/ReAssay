# ADR-0029 Kernel 与三编译器（初稿）· 已注册世界＝FS/SQL

状态：proposed

## 背景

G1–G4；[`0025`](0025-append-only-log-epov.md)、[`0026`](0026-v1-modules.md)、[`0027`](0027-sql-event-log-profile.md)、[`0028`](0028-fs-graph-sql-subsyntax.md)。用户裁定：① 仓库按 **`src/`（源码）+ `data/`（已注册世界资产）** 排列；② **当前注册系统约只有 FS、SQL**；③ agent 未定；context compiler / model server / command compiler 仅初稿；④ 交流由 **kernel 统一管理**，**timetravel 与鉴权同级**（同一门内的两类门控，非旁路）。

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

1. **Context compiler**：做出发送用 message，保证**信息等价**（与树/流一致，不另藏 transcript）。落点草稿：`context` / `message` / `complete` 组块。  
2. **Model server**：在服务内组装 message 全文，交推理，等结果。落点草稿：`crates/reassay-model`。  
3. **结果双分叉**：① **录入数据库/日志**（`log_record` 或 jsonl）；② **指令解析** → command compiler。  
4. **Command compiler**：把模型输出编成**每个已注册实体允许的形式**——今：FS＝图 SM+指令替代；SQL＝族分类+子语法。拒未注册实体。落点草稿：`machine` / `sql_subset` / `instruction`。  
5. **Kernel**：统一管理交流；**鉴权与 timetravel 同级**。升格见 [`0030`](0030-kernel-meta-registry.md)：元注册、HLC、Bus、Log≠FS、鉴权模板、可逆检测。落点：`src/kernel/` + `engine`/`monitor`。  
6. **已注册世界**：仅 **FS** 与 **SQL**。Agent＝未定。  
7. **布局**：`src/`+`crates/`＝代码；`data/`＝世界资产；`docs/`＝决策；`user/` ignore。

## 非目标（本稿）

定稿 agent 形态；多实体插件市场；把 DDL/DCL 当默认可 rewind instruction。

## 后果

- 好处：流水线可讲；注册面收窄到 FS/SQL；kernel 一门含鉴权与时间旅行。  
- 代价：三编译器仍是映射初稿，模块名未全部改名。  
- 升级：agent 有思路后再开 ADR；本篇转 accepted 需设计评审。
