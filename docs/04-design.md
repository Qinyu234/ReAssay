# Reassay 机制组装设计

更新 2026-11-09。约束全部来自 01，这里只写组装决策，不复制判据。

## 主干

目标：让「换工具会不会更好」有可复核的证据。**反目标**：把系统做成编排框架；把日志当回测；用补授权自证历史；把一切强行变成文件。

time travel 是脊柱（第一公民）：每一步都要能指认、能逆序复原，且父线一个字节不改。**fork 是临时重放**（`/v1/replay`）：从检查点重放其后记录的指令，最多换掉一句，两臂逐步比较模块摘要；没有分叉树，重放跑完即弃、不写历史。

## 实现

| 决策 | 落地 |
|---|---|
| 内容寻址 + 帧 | `objects/<sha256>` 只读共享；每帧只存 `forward` / `backward` 两列 diff，全量只在 seed 与 checkpoint。**分叉树不做**：journal 单线；反事实由临时两臂承担 |
| 对象压缩 | 写入 **zstd**；**寻址哈希 = 未压缩明文** 的 sha256。读：zstd magic → 解压校验；否则按裸字节兼容旧库。唯一允许的非标准库依赖：`github.com/klauspost/compress/zstd`（纯 Go，vendor 进 `go/vendor/`，`GOPROXY=off` 可建） |
| 只读回放 vs 反事实重放 | 只读是「看」（`/ui/step`，不写历史）；反事实是「重跑」（检查点 + 记录下来的指令 + 最多换一句，两臂都过门，逐步比世界） |
| 调度 = 起点 0 + 相对增量 | `Emitter` 只记 `(origin=0, delta)`；调度差异单列 `Attribution.schedule`，不混进内容差异 |
| 顺序与指认 | journal 的 `seq` 是唯一权威序；记录 id 是 **HLC**，只用于指认，不用于排序 |
| 授权 ≠ 开关 | 版本 + 时间段 `[issued_at, expires_at)` + 时间因果图；换工具＝同能力下一版本 + 新 `issued_by`，回测授权必须早于分叉点 |
| 逆元与补偿 | 每个写能力在注册时声明逆元，作为**同一文法的指令文本**记进帧（`backward_cmd`）；undo 把它送回门，重新授权、重新记录。不自动补偿 |
| 归因 ≠ 选择 | `Conclusion.claim` 只许 `attribution`；`selection` 直接拒绝，选择须整轮重跑 k 次给分布 |
| 证据链 | EXECUTION 与 VERIFICATION 分开、哈希链追加；`Verify` 只读，不修复 |

### Reversible spaces & entity registration

Filesystem 是第一个可逆空间，**不是唯一空间**。

- **可逆空间** = 已注册的 `Module`（`Name` / `Validate` / `Snapshot` / `Apply` / `Digest`）。中心不解释键义、不碰磁盘、不构造逆元。FS 已编译；Registry / DB / Process 等按同一契约扩展。
- **可逆性四类**（如实声明，不假装全可逆）：严格逆 · 补偿 · 可重放 · 不可逆。
- **Journal = 记录的记录**：调用、许可、帧、结论只追加。目标态：Registration 变更也必须是 journal 事件（现状缺口：`registry.json` 仍在 journal 外——见 ROADMAP；实现跟进，本文件钉目标）。
- **实体注册（v1 枚举）**：Capability/Manifest · Module · Actor · Grant ·（未来）Compiler / Process / DB 服务。注册 ≠ 授权；版本边界是 Registration。
- **不注册为内核实体**：Task、Composition、外部工作流策略。
- **外部运行（替代自由 exec）**：FS 登记脚本 → 注册指令 → Compiler 出二进制（内容寻址）→ Process 跑二进制并入史。中间没有「指令即 shell」。自由 `bash -c` 永不为产品门；Compiler/Process 未落地前，`exec` 指令解析后拒绝。

生长顺序：最小内核 → 快照与授权 → 闭环（fork 由 `/v1/replay` 的临时重放承担）→ 分发。统计口径已剪除，见 09。每加一步先问 00 的「是否让闭环更可信或覆盖更广」。

## 分支细节

L5 台账原设计含 PostgreSQL 三本台账（`SKIP LOCKED` 取件、分区、租约），**该后端已于 2026-11-04 删除**。Go 主干的存储只有两样：append-only JSONL 日志（`journal.jsonl`）与内容寻址对象库（`objects/<sha256>`，zstd 载荷），没有 SQLite、没有 git 依赖。生长顺序、人类核对项、验证平面细节见历史版本（git）。

**2026-11-09**：写入可逆空间 / 实体注册目标；对象库改为 zstd 载荷 + 明文哈希寻址；HLC 指认 / `seq` 排序写入本表。
