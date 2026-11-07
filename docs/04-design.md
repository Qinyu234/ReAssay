# Reassay 机制组装设计

更新 2026-11-05。约束全部来自 01，这里只写组装决策，不复制判据。

## 主干

目标：让「换工具会不会更好」有可复核的证据。**反目标**：把系统做成编排框架；把日志当回测；用补授权自证历史。

time travel 是脊柱（第一公民）：每一步都要能指认、能逆序复原，且父线一个字节不改。**fork 未实现**：今天没有分叉树，只有同一 checkpoint 上的两臂对照（见 ROADMAP）。

## 实现

| 决策 | 落地 |
|---|---|
| 内容寻址 + 帧 | `objects/<sha256>` 只读共享；每帧只存 `forward` / `backward` 两列 diff，全量只在 seed 与 checkpoint。**分叉树未实现**：journal 单线，一个 parent 一个孩子 |
| 只读回放 vs 回测 | 只读是「看」（`/ui/step`，不写历史）；回测是「重新执行」（同 checkpoint、pin 输入、两臂都跑、diff、只归因） |
| 调度 = 起点 0 + 相对增量 | `Emitter` 只记 `(origin=0, delta)`；调度差异单列 `Attribution.schedule`，不混进内容差异 |
| 顺序 | journal 的 `seq` 是唯一权威；id 是 HLC，只用于指认，不用于排序 |
| 授权 ≠ 开关 | 版本 + 时间段 `[issued_at, expires_at)` + 时间因果图；换工具＝同能力下一版本 + 新 `issued_by`，回测授权必须早于分叉点 |
| 逆元与补偿 | 每个写能力在注册时声明逆元，作为**同一文法的指令文本**记进帧（`backward_cmd`）；undo 把它送回门，重新授权、重新记录。不自动补偿 |
| 归因 ≠ 选择 | `Conclusion.claim` 只许 `attribution`；`selection` 直接拒绝，选择须整轮重跑 k 次给分布 |
| 证据链 | EXECUTION 与 VERIFICATION 分开、哈希链追加；`Verify` 只读，不修复 |

生长顺序：最小内核 → 快照与授权 → 闭环（fork 仍缺）→ 分发。统计口径已剪除，见 09。每加一步先问 00 的「是否让闭环更可信或覆盖更广」。

## 分支细节

L5 台账原设计含 PostgreSQL 三本台账（`SKIP LOCKED` 取件、分区、租约），**该后端已于 2026-11-04 删除**。Go 主干的存储只有两样：append-only JSONL 日志（`journal.jsonl`）与内容寻址对象库（`objects/<sha256>`），没有 SQLite、没有 git 依赖。生长顺序、人类核对项、验证平面细节见历史版本（git）。
