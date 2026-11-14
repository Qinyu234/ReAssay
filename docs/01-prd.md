# PRD

更新 2026-11-13。目标只在 [`00-goal.md`](00-goal.md)，**功能排序只在 [`02-priority.md`](02-priority.md)**。本文：背景、范围、术语、gate。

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
4. 单机。**STOP**＝Electron/Wails、多语言*端口/第二运行时*、diff/trace 仪表盘、**任何渲染层**（UI/桌面壳/设计稿，2026-11-13 已整层删除）；语言 compiler＝预替换→FS/SQL（0033；仅 rust 挂 `rustc`/`./NAME`）。  
5. 指令面在 `Engine`/`Registry` 演进；**指令脚本＝一道 bash 形面**，两臂跑同一面、不另设夹具语法。**三句判据**：可逆性优先 → 在此前提下还原 bash 能力 → 目前只做 FS 命令。答不出正逆配对的操作用拒在入口处理（[`02-priority.md`](02-priority.md) T0）。产品框架＝compiler块+model+MCP（0018）；MCP＝拦截 bash→可逆 FS（0022）。  
6. 输出只看命令行与 log；可读面以 `records`/`verify`/`trial` 为准，不以图形界面为交付。

## 术语

实体意义与交互**只在** [`05-entities.md`](05-entities.md)；下表只做消歧。

| 词 | 含义 | 不是 |
|---|---|---|
| **流水线 compiler** | context / model / command（0018/0029） | 语言预替换 |
| **语言 compiler** | `compiler.{rust,go,py,ts}`→FS/SQL（0033） | 宿主多语言端口 |
| **指令脚本** | `machine::parse` 的 bash 形面；两臂同用；FS 命令为主，外加受控脚本例外（`python`/`node`，先静态扫描） | 另设夹具 DSL |
| **外部工具** | `cargo`/`git`/`rustc`/`rustfmt`：经预替换进影子，效果合并成 `fs.*`（[`02b`](02b-t0b-external-tools.md)） | FS 命令；可直接写世界 |
| **Agent 框架** | 预搭建 entity（compiler块/model/mcp；全权可改） | 第二内核 |
| **七模块** | EPOV 能力图（0026） | 运行时分区 |
| **三层/分区** | Kernel · Protected · External（0030–0033） | 七 crate |
| **两臂** | 同条件左右方案；首差不评分 | 选优 |
| **事件 / 指令** | 外效应 vs Engine 变更；同序一流（0019） | 第二时间线 |
| **EPOV** | Equivalence / Permission / Ordering / Verification（0025） | 通用 log 平台 |
| **危险授权** | 五步（0034）；现码含 `danger_execute` | 普通 Caps |
| **Euler6** | k=6；4032 步；profile 非保护区 | 受保护 FS |
| **用户树** | `user/accounts/<id>/{profile,projects}/` | 入库源码 |
| **消息块** | FS 可交换单位（0020） | 隐藏 transcript |
| **子树 / 可见区** | 0009 | 整盘 |

## Gate

需求 → 设计（ADR）→ 交付。排期 [`../ROADMAP.md`](../ROADMAP.md)。
