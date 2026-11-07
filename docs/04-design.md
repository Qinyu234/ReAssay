# Reassay 机制组装设计

更新 2026-11-05。约束全部来自 01，这里只写组装决策，不复制判据。

## 主干

目标：让「换工具会不会更好」有可复核的证据。**反目标**：把系统做成编排框架；把日志当回测；用补授权自证历史。

time travel 是脊柱（第一公民）：每一步都要能指认、能 fork、能逆序复原，且父线一个字节不改。

## 实现

| 决策 | 落地 |
|---|---|
| 快照内容寻址 + manifest 引用 | fork 只放 `manifest.json`（父线 id、分叉点、路径范围）+ 自己的链；对象库按内容地址只读共享，两条库都读、只写自己那份 |
| 只读回放 vs 回测 fork | 只读是「看」（一条指令，不产生拍）；回测是「重新执行」（new 工作区 + 虚拟事件发射器，按现有 ticks 发） |
| 调度 = 起点 0 + 相对增量 | `emitter.py` 只记 `(origin=0, delta)`；时间 / 拍 / 信号是同一模式的不同驱动轴；`Attribution.schedule` 单独一栏，调度差异不混进内容差异 |
| 拍号 | fork 树自己的 `ticks.jsonl` 从 0 起；HLC `(wall_ms, logical)` 全局单调，跨树看后者、树内看前者 |
| 授权 ≠ 开关 | 版本 + 时间段 `[issued_at, expires_at)` + 时间因果图；换工具＝登记同能力下一版本并给 `issued_by`，回测授权必须早于分叉点 |
| 逆元与补偿 | 每个写工具自带 `inverse(Mutation)`，执行时构造；forward/reverse 双表，回滚逆序重放 |
| 归因 ≠ 选择 | `Conclusion.claim` 只许 `attribution`；`selection` 直接拒绝，选择须整轮重跑 k 次给分布 |
| 证据链 | EXECUTION 与 VERIFICATION 分开、哈希链追加；语义未就绪时 `SEMANTIC_UNRESOLVED` |

生长顺序：最小内核 → 快照与授权 → 闭环 → 统计口径；每加一步先问 00 的「是否让闭环更可信或覆盖更广」。

## 分支细节

L5 台账原设计含 PostgreSQL 三本台账（`SKIP LOCKED` 取件、分区、租约），**该后端已于 2026-11-04 删除**。Go 主干的存储只有两样：append-only JSONL 日志（`journal.jsonl`）与内容寻址对象库（`objects/<sha256>`），没有 SQLite、没有 git 依赖。生长顺序、人类核对项、验证平面细节见历史版本（git）。
