# PRD

更新 2026-11-12。目标只在 [`00-goal.md`](00-goal.md)（G1–G4）。本文：背景、范围、术语、gate。

## 背景

**Fast · Trial and Error · From Zero。** Feature Restraint＝抑制规则（非 Non-goal）；评价 [`12-evaluation-criteria.md`](12-evaluation-criteria.md)；取舍 [`adr/0015-build-or-reuse.md`](adr/0015-build-or-reuse.md)。

1. 工作方式可实验、可比较、可撤。  
2. provider 漂移 → 扩展边界可控（G4）。  
3. 熵增移出可见区优先（G2）。  
4. 缺 A/B 的扩张是错误（G1）。

排除：多机/云；外效应冒充内部状态；无对照扩面；第二运行时（Electron/Wails/Node 壳）。

## 范围

1. A/B 优先（0014 / 0017）。  
2. 够用可逆。  
3. 最小核心；REUSE 契约旁侧 `src/*.reuse/`；不搬第二运行时（0006 / 0015）。  
4. 单机。**STOP**＝Electron/Wails、多语言*端口/第二运行时*、diff/trace 仪表盘——不是禁桌面壳、不是禁语言预替换。桌面壳＝Tauri（0035，脚手架未建）；语言 compiler＝预替换→FS/SQL（0033；仅 rust 挂 `rustc`/`runbin`）。  
5. 指令面在既有 `Engine`/`Registry` 上演进，不另起引擎产品；scripted `agent.rs`＝AB 夹具；产品框架＝compiler块 + model + MCP（0018）；MCP＝拦截式 bash→可逆 FS（0022）。  
6. UI＝**Assay / Edit / Brief**（设计自 git 三脸，仍有效）+ Session（Reset/Branch/Compact）；`web/` + `reassay-model ui`。深度 scrub 排期见 ROADMAP 提案。

## 术语（消歧）

| 词 | 含义 | 不是 |
|---|---|---|
| **流水线 compiler** | context / model / command（0018/0029） | 语言预替换 |
| **语言 compiler** | `compiler.{rust,go,py,ts}` 预替换为 FS/SQL 叶子（0033） | 宿主多语言端口 |
| **Agent 夹具** | `src/agent.rs` scripted 两臂脚本 | 产品框架 |
| **Agent 框架** | 预搭建 entity（基元上组合 compiler块/model/mcp；全权可改） | 第二内核 |
| **七模块** | EPOV 能力图（0026） | 运行时分区 |
| **三层/分区** | Kernel · Protected · External（0030–0033） | 七 crate |
| **两臂** | 同条件左右方案；世界＝子树 `(路径,字节)`；首差不评分 | 选优 |
| **事件 / 指令** | 外效应 vs Engine 变更；同序一流→模式（0019） | 第二时间线 |
| **EPOV** | Equivalence / Permission / Ordering / Verification（0025） | 通用 log 平台 |
| **危险授权** | 销毁五步（0034）；现码＝请求/风险/承诺校验/审计；销毁执行由调用方接 | 普通 Caps |
| **三脸 UI** | Assay / Edit / Brief（`d5f4cf9` IA）+ Session | 已删的 diff/trace 仪表盘 STOP |
| **桌面壳** | Tauri 选型（0035）；未装壳前浏览器共面 | Electron/Wails |
| **Euler6** | k=6；4032 倍延拓 + 步内动态模筛；profile 在账户旁、非保护区 | 受保护 FS |
| **用户树** | `user/accounts/<id>/{profile,projects}/`（运行）；另见 0027 扁平投影 | 入库源码 |
| **消息块** | FS 可交换单位；完成双同步（0020） | 隐藏 transcript |
| **子树 / 可见区** | 0009；熵增移出优先 | 整盘 |

## Gate

需求 → 设计（ADR）→ 交付。无 ADR＝设计未记。排期 [`../ROADMAP.md`](../ROADMAP.md)。
