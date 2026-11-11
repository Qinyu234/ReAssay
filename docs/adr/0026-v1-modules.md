# ADR-0026 第一版模块图（七块）

状态：accepted

## 背景

G2/G3、Non-goal 5；[`0025`](0025-append-only-log-epov.md)、[`0015`](0015-build-or-reuse.md)。用户七块：Filesystem / Event Log / Snapshot / Reconstruction / External Adapter / Registry / Execution Boundary。对齐现码，不拆七 crate。

## 决定

| 模块 | 职责 | 落点 | EPOV |
|---|---|---|---|
| Filesystem | 唯一受控状态域 | `fs_workspace`；消息块（0020） | Equivalence 世界 |
| Event Log | append-only `instruction`\|`event`\|`denial` | `monitor`/`record` | Ordering |
| Snapshot | 世界物化（非第二真相） | `checkpoint`/`trial::snapshot` | 可丢 |
| Reconstruction | 由 log±快照恢复/校验 | verify/undo/replay/restore | Verification |
| External Adapter | model HTTP；日后 sql/api 方言；**无 git** | `reassay-model`；MCP 仅 FS SM | event |
| Registry | 外部能力开放（首版＝`fs` + `model`） | `Caps`；`CallBinding`＝权限 id↔API 编号 | Permission |
| Execution Boundary | 本地/外访总门；拒入流 | `Engine`+Caps+denial；context 后 `allow_model_call` | Permission |

钉死：① 本表 Registry≠冻结指令 Registry；② Snapshot 从属 Log。产品三块（0018）＝Boundary 边消费者。禁止七服务、Adapter 第二状态域、用快照代 Log。

## 后果

心智一层；缺口补在对应块，不换底座。
