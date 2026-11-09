# 可逆空间与效应通道（v1 裁决）

更新 2026-11-09。权威对齐 [`../00-product.md`](../00-product.md) · [`../04-design.md`](../04-design.md)。  
本文件只钉**缺什么、各归谁**；不写实现细节。

## 裁决（产品方）

| # | 面 | 裁决 |
|---|---|---|
| 0 | **实体实例** | **必须可建立命名实体**（如 `fs1` / `fs2` / `fs3`，以及后续 `pg1`、network 端点）。**种类 ≠ 单例**：`fs` 是 Module 种类，`fs1` 是已注册实例。没有实例名，扩展与**模型在实体间沟通**都会断。 |
| 1 | **DB** | **只支持 PostgreSQL**。可回溯交给 PG 自己（WAL / PITR）；ReAssay **不同发明一套 DB 时间旅行**。本系统做的是：把相关变更**同步进 journal**，再做对照 / 归因所需的处理。实例如 `pg1`。 |
| 2 | **Network** | **就是 event**。出站效应以注册的事件模板入史；不多建「网络运行时 / 协议栈产品」。 |
| 3 | **Local** | **交给 UI**。本机/进程内展示与交互事件不另开内核通道；内核不管 UI 以外的 local。 |
| 4 | **Model** | **就是 Network**。`model.call` 不是第三平面，是一类网络事件（出站请求 + 入站观测入史）。 |

## 实体（Entity）— 种类与实例

| 概念 | 含义 | 例 |
|---|---|---|
| **Kind** | Module / 通道类型，编译进宿主闭表 | `fs` · `pg` · `network` |
| **Entity** | 经 Registration 建立的**命名实例** | `fs1` · `fs2` · `pg1` |
| **Address** | 指令与授权必须能指到实体 | `fs1:read path` / grant 绑 `fs2`（文法后定，原则先钉） |

硬约束：

1. **可创建**：Registration 能登记新实体（名字、kind、绑定根/DSN/端点），变更入 journal。  
2. **可并存**：同 kind 多实例同时存在；Digest / Snapshot / Apply 按实体隔离。  
3. **可指称**：Agent / Model 的每一步必须知道自己在对**哪个实体**说话；禁止默认吞进唯一匿名世界。  
4. **沟通 = 显式**：实体间不靠隐式全局状态；跨实体只通过已注册指令 / 事件（谁读谁、谁写谁进史）。

现状缺口：运行时基本是**单 `fs` 世界**（`World.Mod` 一个）。最小 agent 已能跑指令，但**尚无多实体表**——下一步机制优先补实体注册与寻址，再谈模型跨实体编排。

## 与现状的边界

- **Journal + objects** 仍是内核事实链；PostgreSQL **不是**替换 `journal.jsonl` 的台账后端（旧 L5 PG 台账已删，不复活）。
- PG 是**已注册的可逆空间 / 资源服务**：有限指令、Registration 版本、同步与处理；恢复能力默认信任引擎，不在 Go 里重做 PITR。
- Network event 与 Model 共用同一事件通道；差异只在注册模板（目标、凭证、超时、载荷契约），不在机制分叉。
- Local = Brief / Edit / Assay 脸面自己的事；不设平行的 local event bus 给 Agent「偷偷」用。

## 生长顺序（机制，非 UI）

**2026-11-09 产品补充**：下一步开发以 **Filesystem 足够** 为前提——agent 体验只要求 ①可开发 ②基础指令解析 ③GUI 连上。不在此刻展开 PG / 多通道；命名多实体（`fs1`/`fs2`）仍保留为扩展原则，但**实现上先把单 FS（或同 kind 多 FS）路径做顺**。

1. **Agent 三条（下一步）**：可开发（跑得通、能迭代）· 指令解析（Admit 门）· GUI 连上（Brief/Assay ↔ `/v1/agent/runs`）。载体 = Filesystem。  
2. **最小 agent（已有骨架）**：`POST /v1/agent/runs`；`model` = Network event（可选）。  
3. **命名实体（原则已裁，实现顺延）**：需要跨实体沟通时再落 `fs1`/`fs2`；不挡 FS-only 下一步。  
4. Network event 重放 / 凭证、PG Module（`pg1`）——**晚于 FS agent 三条**。

## 明确不做（本轮）

- 多数据库方言（MySQL / SQLite-as-DB-module 等）  
- 通用网络中间件 / 抓包产品  
- 内核级 local 事件总线  
- 独立「Model Server」抽象（与 Network 重复）  
- 无名字的「第二个隐式世界」（必须是实体，不能靠旁路目录偷加）
