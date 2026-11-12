# ADR-0030 Kernel 元注册：Log≠FS · HLC · 鉴权模板 · 可逆检测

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
2. **HLC（目标）**：入流打 HLC 戳；总序＝HLC 序；跨模块消息经 Bus 携带 HLC。  
   **现况**：HLC 已戳在 Kernel `emit_event` / Bus 信封；`Monitor`/`Engine` instruction 仍以 **seq** 为序（jsonl/`log_record`）。未宣称「每条 Engine 指令已有 HLC」。  
3. **鉴权模板**：Kernel 只定「要哪些 Cap / permission_id 形」；具体表/路径参数由 FS·SQL 等子模块提供后再实例化。  
4. **可逆性**：instruction 必须 forward+inverse；入流前/回放时检测 inverse∘forward≈id（现有 replay 校验升格为 Kernel 服务）。event/denial 不可逆，只记账。  
5. **Timetravel**：与鉴权同级，均经 Kernel；底物＝append-only log，不是 FS 快照冒充。  
6. **交流（目标）**：模块间不直连改对方状态；一律 Bus → Kernel 门（鉴权∥可逆∥HLC）→ 再入世界或 log。  
   **现况**：`Bus` 已实现并可测；主路径（`Engine::execute`、多数 MCP/machine）仍直调，**尚未**强制经 Bus。`gate_instruction` 在 Euler6 等路径使用，未包进全部 `Engine::execute`。  
7. **三层用语**（[`0031`](0031-two-worlds-event-mandatory.md) / [`0033`](0033-kernel-zones-registry.md)）：Kernel＝控制与验证；FS/SQL＝受保护基元；语言 compiler＝预替换适配器；外部＝按需（event 必、log 按需）。  
8. **Entity**：基元＝**FS + SQL**；**Agent 框架**＝预先搭建的 entity（流水线 compiler/model/mcp），默认**完全权限**且**可改**——≠ `agent.rs` 夹具，≠第二内核。  
9. **危险销毁**：须走 [`0034`](0034-dangerous-operation-auth.md) 五步；现码＝授权/审计门，销毁执行由宿主接。

## 后果

- 好处：元层与世界层分离；log 职责清晰；目标/现况可对照。  
- 代价：须维护注册表与 Bus；全流量门控未完成前双平面并存。  
- 落点：`src/kernel/`；既有 `monitor`/`record` 为 Log 实现之一。
