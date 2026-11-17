# ADR-0026 第一版模块图（七块）

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

状态：accepted

## 背景

G2/G3、Non-goal 5；[`0025`](0025-append-only-log-epov.md)、[`0015`](0015-build-or-reuse.md)。用户七块：Filesystem / Event Log / Snapshot / Reconstruction / External Adapter / Registry / Execution Boundary。对齐现码，不拆七 crate。

## 决定

| 模块 | 职责 | 落点 | EPOV |
|---|---|---|---|
| Filesystem | 唯一受控状态域 | `fs_workspace`；消息块（0020） | Equivalence 世界 |
| Event Log | append-only `instruction`\|`event`\|`denial`（jsonl 或 SQL `log_record`） | `monitor`/`record`；`reassay-sql` | Ordering |
| Snapshot | 世界物化（非第二真相） | `checkpoint`/`trial::snapshot` | 可丢 |
| Reconstruction | 由 log±快照恢复/校验 | verify/undo/replay/restore | Verification |
| External Adapter | model HTTP；任意 api；**无 git**；profile SQL≠任意 SQL | `reassay-model`；`reassay-sql` | event |
| Registry | 外部能力开放（`fs`/`model`/`rust`/`sql`子集） | `Caps`；permission_id≠API user_id | Permission |
| Execution Boundary | 本地/外访总门；拒入流 | `Engine`+Caps+denial；context 后 `allow_model_call` | Permission |

钉死：① 本表 Registry≠冻结指令 Registry；② Snapshot 从属 Log。产品三块（0018）＝Boundary 边消费者。禁止七服务、Adapter 第二状态域、用快照代 Log。  
布局与流水线初稿见 [`0029`](0029-kernel-compilers-draft.md)：注册世界≈FS+SQL；kernel 一门含鉴权与 timetravel。

### 与 0030–0033 的关系

本表＝**EPOV 能力图**（心智块），不是运行时分区。运行时＝Kernel · Protected(FS/SQL + 语言预替换) · External（0030/0031/0033）。两套并存：谈「缺哪块能力」看本表；谈「进哪扇门」看分区。

## 后果

心智一层；缺口补在对应块，不换底座。
