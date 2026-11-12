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
├── Bus（模块/微服务交流）
├── Reversibility（instruction 正逆检测）
├── Worlds（已注册实体）
│   ├── FS     data/fs + fs_workspace
│   └── SQL    data/sql + 预注册库
└── Compilers（侧路，经 Bus 进 Kernel；非世界）
    ├── context · model · command
```

### 钉死

1. **Log ⊥ FS**：状态根 `.reassay` / SQL `log_record` 属 Kernel Log 面；不得用 FS 指令改写 log 真身；FS 只是可 rewind 的**世界**之一。  
2. **HLC**：每条入流打 HLC 戳；总序＝HLC 序（并列物理钟+逻辑计数）；跨模块消息经 Bus 携带 HLC。  
3. **鉴权模板**：Kernel 只定「要哪些 Cap / permission_id 形」；具体表/路径参数由 FS·SQL 等子模块提供后再实例化。  
4. **可逆性**：instruction 必须 forward+inverse；入流前/回放时检测 inverse∘forward≈id（现有 replay 校验升格为 Kernel 服务）。event/denial 不可逆，只记账。  
5. **Timetravel**：与鉴权同级，均经 Kernel；底物＝append-only log，不是 FS 快照冒充。  
6. **交流**：模块间不直连改对方状态；一律 Bus → Kernel 门（鉴权∥可逆∥HLC）→ 再入世界或 log。  
7. **三层用语**（[`0031`](0031-two-worlds-event-mandatory.md)）：Kernel＝工作区状态变化的统一控制与验证；FS/SQL＝独立操作语义、统一事件/恢复协议的受保护服务；外部＝按需扩展（event 必、log 按需）。

## 后果

- 好处：元层与世界层分离；log 职责清晰；跨服务可共 HLC。  
- 代价：须维护注册表与 Bus；HLC 节点 id 要稳定配置。  
- 落点：`src/kernel/`；既有 `monitor`/`record` 为 Log 实现之一。
