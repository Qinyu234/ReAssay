# ADR-0032 复用边界：YoloFS · DB WAL · FS 快照 · OS sandbox

状态：accepted

## 背景

0015（REUSE/BUILD）、0030–0031。调查四类既有机制与 ReAssay 三层（Kernel 控制验证 · FS/SQL 受保护服务 · 外部按需）的**复用边界**——能借什么、不能替什么。依据：YoloFS 公开材料（[站点](https://yolofs.github.io/)、[论文](https://arxiv.org/html/2604.13536)）；PostgreSQL WAL / 事件源实践；ZFS·Btrfs·APFS 快照文档；bubblewrap 等 sandbox 说明。

## 决定（边界表）

| 机制 | 官方/实测承诺（摘要） | **可 REUSE** | **不可替代（须自有协议）** | 落点建议 |
|---|---|---|---|---|
| **YoloFS** | Linux 可堆叠 FS：staging、每命令 snapshot/travel、path allow/deny/ask；完整中介 agent 的真实 syscall | 设计灵感：staging≠commit、journal 与当前态分离、按路径门控；**不**引入其内核模块作第二运行时（违 0006/0015 STOP 精神） | Kernel 的 instruction 正逆、跨服务 HLC、SQL 同协议、Windows 主开发面 | 借概念；实现仍 `fs_workspace`+图 SM |
| **DB WAL**（PG/SQLite） | 崩溃恢复、复制、PITR/CDC 的**存储引擎**日志；非稳定业务事件契约 | 耐久与库内恢复；可选 CDC→外部 event；表级 event store 可建在 PG 上 | **不能**当 Kernel 真相：无 forward/inverse 语义、无跨 FS+SQL 统一协议、格式/保留策略属引擎私有 | SQL 服务用库 WAL 保命；Kernel Log / `event` 仍自管 |
| **FS 快照**（ZFS/Btrfs/APFS） | 块级时间点；ZFS rollback 常需卸载且可毁新快照；APFS revert 权限极严；**非**应用一致（库/缓冲另说） | 运维备份、trial 粗粒度对照、灾备 | **不能**当 instruction 级 timetravel；无 bash/SQL 安全指令集；跨平台能力不齐 | `checkpoint`/`trial::snapshot` 可丢物化；真相在 append-only |
| **OS sandbox**（bwrap/seccomp/Landlock/Seatbelt…） | 隔离可见面与 syscall；bubblewrap **是否安全边界取决于参数**；防逃逸≠可逆 | 外部/危险执行的**围栏**（rustc/./NAME、按需外部） | **不**产生 event/instruction；不验证正逆；不替代路径级受保护语义 | Execution Boundary 可选加固；协议仍在 Kernel |

### 对齐 0031

1. **Kernel**：统一控制与验证 → 自有 append-only + HLC + 可逆检测；可**借鉴** YoloFS journal/staging 叙事，不复用其内核。  
2. **FS / SQL**：独立操作语义 + **统一事件/恢复协议** → 协议自建；WAL/OS 快照只作服务内部耐久或围栏。  
3. **外部**：按需；**event 必**；sandbox/WAL/快照皆不能免除 event。

### 明确 STOP（相对四机制）

嵌入 YoloFS 内核模块、以 PG WAL 当产品 event store、以 ZFS/APFS rollback 当 agent undo、以「进了 sandbox」代替鉴权模板。

## 后果

- 好处：0015 举证有落点；避免把运维原语误当成受保护服务协议。  
- 代价：跨平台仍靠自有 FS/SQL 指令集，不能「装一个 YoloFS 就结束」。  
- 升级：若某平台强制依赖一种快照/sandbox，单开 ADR 写适配，不抬升为真相层。
