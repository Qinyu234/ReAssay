# PRD

更新 2026-11-12。目标只在 [`00-goal.md`](00-goal.md)。本文：背景、范围、术语、gate。

## 背景

**Fast · Trial and Error · From Zero。** Feature Restraint＝抑制规则；评价 [`12-evaluation-criteria.md`](12-evaluation-criteria.md)；取舍 [`adr/0015-build-or-reuse.md`](adr/0015-build-or-reuse.md)。

1. 工作方式可实验、可比较、可撤。  
2. provider 漂移 → 扩展边界可控（G4）。  
3. 熵增移出可见区优先（G2）。  
4. 缺 A/B 的扩张是错误（G1）。

排除：多机/云；外效应冒充内部状态；无对照扩面；第二运行时（Electron/Wails/Node 壳）。

## 范围

1. A/B 优先（0014 / 0017）。  
2. 够用可逆。  
3. 最小核心；REUSE 旁侧 `src/*.reuse/`；不搬第二运行时（0006 / 0015）。  
4. 单机。**STOP**＝Electron/Wails、多语言*端口/第二运行时*、diff/trace 仪表盘——**不禁**桌面壳、不禁语言预替换。桌面＝Tauri（0035，`desktop/` 脚手架）；语言 compiler＝预替换→FS/SQL（0033；仅 rust 挂 `rustc`/`runbin`）。  
5. 指令面在 `Engine`/`Registry` 演进；`agent.rs`＝AB 夹具；产品框架＝compiler块+model+MCP（0018）；MCP＝拦截 bash→可逆 FS（0022）。  
6. UI＝Assay/Edit/Brief + Session；`web/` + `reassay-model ui`；桌面壳包同一面（见 ROADMAP D1–D3）。

## 术语

| 词 | 含义 | 不是 |
|---|---|---|
| **流水线 compiler** | context / model / command（0018/0029） | 语言预替换 |
| **语言 compiler** | `compiler.{rust,go,py,ts}`→FS/SQL（0033） | 宿主多语言端口 |
| **Agent 夹具** | `src/agent.rs` 两臂脚本 | 产品框架 |
| **Agent 框架** | 预搭建 entity（compiler块/model/mcp；全权可改） | 第二内核 |
| **七模块** | EPOV 能力图（0026） | 运行时分区 |
| **三层/分区** | Kernel · Protected · External（0030–0033） | 七 crate |
| **两臂** | 同条件左右方案；首差不评分 | 选优 |
| **事件 / 指令** | 外效应 vs Engine 变更；同序一流（0019） | 第二时间线 |
| **EPOV** | Equivalence / Permission / Ordering / Verification（0025） | 通用 log 平台 |
| **危险授权** | 五步（0034）；现码含 `danger_execute` | 普通 Caps |
| **三脸 UI** | Assay/Edit/Brief + Session | 已删 diff/trace 仪表盘 |
| **桌面壳** | Tauri（0035）；浏览器与壳共面 | Electron/Wails |
| **Euler6** | k=6；4032 步；profile 非保护区 | 受保护 FS |
| **用户树** | `user/accounts/<id>/{profile,projects}/` | 入库源码 |
| **消息块** | FS 可交换单位（0020） | 隐藏 transcript |
| **子树 / 可见区** | 0009 | 整盘 |

## Gate

需求 → 设计（ADR）→ 交付。排期 [`../ROADMAP.md`](../ROADMAP.md)。
