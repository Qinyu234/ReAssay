# ADR-0030 Kernel 元注册：Log≠FS · HLC · 鉴权模板 · 可逆检测

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

状态：accepted

## 背景

[`0025`](0025-append-only-log-epov.md)、[`0029`](0029-kernel-compilers-draft.md)。用户裁定：① **Kernel＝元注册**，拥有 timetravel、**HLC 中枢**、微服务/模块间通信管理、可逆性检测（事件流 forward/backward）、**鉴权模块模板**（参数由子模块提供）；② 须明示模块交流与层级——Kernel 默认 **log＝append-only**，**log 本身不归 FS 管理**，且为 timetravel 底物。

## 决定

### 层级

```
Kernel（元注册）
├── Append-only Log + HLC 中枢          ← 非 FS；排序·回放·timetravel
├── Auth 模板（Caps/Permission 形）    ← 参数由子模块注入
├── Danger 授权（销毁五步；见 [`0034`](0034-dangerous-operation-auth.md)）
├── Bus（模块/微服务交流）
├── Reversibility（instruction 正逆检测）
├── Worlds / Entities
│   ├── 基元：FS · SQL          ← entity 的操作基元（data/fs · data/sql）
│   └── 预搭建：Agent 框架       ← 用基元预先搭好的 entity；默认真全权，可改
└── Compilers（侧路，经 Bus 进 Kernel；非世界）
    ├── context · model · command
```

### 钉死

1. **Log ⊥ FS**：状态根 `.reassay` / SQL `log_record` 属 Kernel Log 面；不得用 FS 指令改写 log 真身；FS 只是可 rewind 的**世界**之一。  
2. **HLC**：跨模块消息与 Kernel event 带 HLC；**instruction 总序仍以 Monitor seq**（jsonl/`log_record`）为准——HLC 在 Bus 信封上并存，不取代 seq 回放。  
3. **鉴权模板**：Kernel 只定「要哪些 Cap / permission_id 形」；具体表/路径参数由 FS·SQL 等子模块提供后再实例化。  
4. **可逆性**：instruction 必须 forward+inverse；入流前/回放时检测 inverse∘forward≈id（现有 replay 校验升格为 Kernel 服务）。event/denial 不可逆，只记账。  
5. **Timetravel**：与鉴权同级，均经 Kernel；底物＝append-only log，不是 FS 快照冒充。  
6. **交流**：`Engine` 内嵌 `Kernel`；`execute` / `exec_safe_sql` 先 `gate_instruction`（fs/sql）再 `Bus.send`（带 HLC），然后入世界与 log（ROADMAP P4）。machine/MCP 经 `Engine::execute` 即走同一门。独立 `Kernel`（如 Euler6）仍可另开。  
7. **三层用语**（[`0031`](0031-two-worlds-event-mandatory.md) / [`0033`](0033-kernel-zones-registry.md)）：Kernel＝控制与验证；FS/SQL＝受保护基元；语言 compiler＝预替换适配器；外部＝按需（event 必、log 按需）。  
8. **Entity**：基元＝**FS + SQL**；**Agent 框架**＝预先搭建的 entity（流水线 compiler/model/mcp），默认**完全权限**且**可改**——≠ 两臂脚本面，≠第二内核。  
9. **危险销毁**：须走 [`0034`](0034-dangerous-operation-auth.md) 五步；现码＝`Kernel::danger_execute`（wipe + 审计 event）。

## 后果

- 元层与世界层分离；Engine 主路径已经 Kernel 门（P4）。  
- 落点：`src/kernel/`；`monitor`/`record`＝Log 实现之一。
