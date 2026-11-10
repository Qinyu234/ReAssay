# Reassay 机制组装设计

更新 2026-11-09。约束全部来自 01，这里只写组装决策，不复制判据。

## 主干

目标：让「换工具会不会更好」有可复核的证据。**反目标**：把系统做成编排框架；把日志当回测；用补授权自证历史；把一切强行变成文件。

**边界**：agent 在外部，模型调用 / 编译器是外部实体；内核只负责执行、记录与实验。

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

Filesystem 是第一个可逆空间，**不是唯一空间**。细则见 [`specs/spaces-v1.md`](specs/spaces-v1.md)。

- **可逆空间** = 已注册的 `Module` 种类 + **可建立的命名实体实例**（`Name` / `Validate` / `Snapshot` / `Apply` / `Digest`，按实例隔离）。中心不解释键义、不碰磁盘、不构造逆元。`fs` 是种类；`fs1`/`fs2`/`fs3` 是实例——**禁止只有一个匿名世界**（否则扩展与模型跨实体沟通都会断）。细则见 [`specs/spaces-v1.md`](specs/spaces-v1.md)。
- **可逆性四类**（如实声明，不假装全可逆）：严格逆 · 补偿 · 可重放 · 不可逆。
- **Journal = 记录的记录**：调用、许可、帧、结论只追加。Registration 变更亦入 journal（`kind=register`）。
- **实体注册（v1 枚举）**：Capability/Manifest · **Module 实体实例** · Actor · Grant · Compiler / Process · **DB（PostgreSQL only）** · **Network event**（含 Model）。注册 ≠ 授权；版本边界是 Registration。
- **不注册为内核实体**：Task、Composition、外部工作流策略；**不设独立 Model 平面**；**不设内核 local 事件总线**（local 归 UI）。
- **外部运行（替代自由 exec）**：FS 登记脚本 → 注册指令 `compile` → 内容寻址制品 → 注册指令 `process` 跑制品并入史。中间没有「指令即 shell」。自由 `bash -c` 永不为产品门；`exec` 仍解析后拒绝。

#### 第二批空间 / 通道（2026-11-09 产品裁决）

0. **命名实体可建**：同 kind 多实例（`fs1`…）；指令与 grant 必须能寻址实体；跨实体沟通只走注册指令/事件。  
1. **DB = PostgreSQL only**。可回溯默认信任 PG（WAL / PITR）；ReAssay 做 **同步入史 + 对照所需处理**，不重做数据库时间旅行，也不接别的 SQL 方言。  
2. **Network = event**。出站效应只走注册事件模板入史；不多管协议产品化。  
3. **Local = UI**。Brief / Edit / Assay 自管；内核不管 UI 以外的 local。  
4. **Model = Network**。`model.call` 是网络事件模板的一种，不是单独服务抽象。

生长顺序：最小内核 → 快照与授权 → 闭环（fork 由 `/v1/replay` 的临时重放承担）→ **Agent 三条（可开发 · 解析 · GUI），Filesystem 足够** →（需要时）命名多 FS 实体 → Network/PG → 分发。统计口径已剪除，见 09。每加一步先问 00 的「是否让闭环更可信或覆盖更广」。

## 分支细节

L5 曾用 PostgreSQL 当**本系统台账后端**（`SKIP LOCKED` 取件等），**该用法已于 2026-11-04 删除**——journal 仍是 JSONL + objects。今日裁决中的 PG 是**对外的 DB 可逆空间**，与复活 L5 台账不是同一件事。生长顺序、人类核对项、验证平面细节见历史版本（git）。

**2026-11-09**：写入可逆空间 / 实体注册目标；对象库改为 zstd 载荷 + 明文哈希寻址；HLC 指认 / `seq` 排序写入本表；钉 DB=PG / Network=event / Local=UI / Model=Network；钉 **Kind≠单例、可建 fs1/fs2/fs3**；下一步开发裁定 **Filesystem 足够支撑 agent 三条**，PG/多通道顺延。
