# 可逆空间与效应通道（v1 裁决）

更新 2026-11-09。权威对齐 [`../00-product.md`](../00-product.md) · [`../04-design.md`](../04-design.md)。  
本文件只钉**缺什么、各归谁**；不写实现细节。

## 裁决（产品方）

| # | 面 | 裁决 |
|---|---|---|
| 1 | **DB** | **只支持 PostgreSQL**。可回溯交给 PG 自己（WAL / PITR）；ReAssay **不同发明一套 DB 时间旅行**。本系统做的是：把相关变更**同步进 journal**，再做对照 / 归因所需的处理。 |
| 2 | **Network** | **就是 event**。出站效应以注册的事件模板入史；不多建「网络运行时 / 协议栈产品」。 |
| 3 | **Local** | **交给 UI**。本机/进程内展示与交互事件不另开内核通道；内核不管 UI 以外的 local。 |
| 4 | **Model** | **就是 Network**。`model.call` 不是第三平面，是一类网络事件（出站请求 + 入站观测入史）。 |

## 与现状的边界

- **Journal + objects** 仍是内核事实链；PostgreSQL **不是**替换 `journal.jsonl` 的台账后端（旧 L5 PG 台账已删，不复活）。
- PG 是**已注册的可逆空间 / 资源服务**：有限指令、Registration 版本、同步与处理；恢复能力默认信任引擎，不在 Go 里重做 PITR。
- Network event 与 Model 共用同一事件通道；差异只在注册模板（目标、凭证、超时、载荷契约），不在机制分叉。
- Local = Brief / Edit / Assay 脸面自己的事；不设平行的 local event bus 给 Agent「偷偷」用。

## 生长顺序（机制，非 UI）

1. **最小 agent（已落地骨架）**：`POST /v1/agent/runs` — `planner=scripted|model`；每步过 `Admit` + 执行器门。`model` = Network event（`REASSAY_MODEL_URL`）。Brief 本地脸面可投递 scripted 行。  
2. 钉 Network event 重放范围（task 自身回溯不重放对外动作）与凭证门。  
3. 钉 PG Module 同步点：哪些语句/事务边界写入 journal、Digest 比什么、失败怎么诚实标。  
4. UI local 保持在脸面；不进本规格的内核清单。

## 明确不做（本轮）

- 多数据库方言（MySQL / SQLite-as-DB-module 等）  
- 通用网络中间件 / 抓包产品  
- 内核级 local 事件总线  
- 独立「Model Server」抽象（与 Network 重复）
