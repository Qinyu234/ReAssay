# ADR-0034 危险操作授权（Dangerous Operation Authorization）

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

状态：accepted

## 背景

G2 Permission / 够用可逆；[`0025`](0025-append-only-log-epov.md)、[`0030`](0030-kernel-meta-registry.md)。销毁 Workspace、历史范围或数据对象会越过普通 Caps：不可恢复、可牵连关联世界。用户裁定须经 **Kernel 五步授权**，且审计**不得**再携带被销毁内容。

## 决定

适用于：销毁指定 **Workspace**、**历史范围**（seq/时间窗）、或 **数据对象**（路径/表行等）。一律经 Kernel，禁止旁路。

1. **提出请求**  
   调用方提交销毁意图：目标类型 + 标识（workspace id / seq 窗 / 对象键）+ 请求方 `permission_id`。
2. **风险展示**  
   Kernel 产出风险清单（只描述范围，不回灌待毁正文）：影响范围、不可恢复项、关联 Workspace、依赖关系。未展示风险不得进入承诺。
3. **主动承诺**  
   用户经 **语音 / 手写 / 打字** 作出明确授权（模态记入承诺记录）。沉默、默认勾选、代理代点不构成承诺。
4. **验证授权**  
   Kernel 校验：授权来源、目标范围与请求一致、有效期、与本操作绑定（不得复用他次授权）。失败＝拒入并记 denial。
5. **执行并留痕**  
   执行销毁；append **授权 + 执行审计**（目标标识、风险摘要哈希、承诺模态、验证结果、HLC/seq）。**审计正文不得包含被销毁内容**。

## 钉死

- 普通 `AuthTemplate::admit`（Caps）**不足以**放行危险销毁；必须完成本五步。  
- 审计在 Kernel Log / `log_record` 侧；属 event/denial 或专用 `danger_audit` kind——**不是**把残骸写回 FS 冒充证据。  
- 承诺通道（语音/手写/打字）由宿主采集；Kernel 只验证已声明的承诺记录形，不内置 ASR/笔迹引擎。

## 现况（对齐代码）

`src/kernel/danger.rs` + `Kernel::danger_execute`：请求 · 风险 · 承诺校验 · **执行销毁** · 审计 event（无残骸）。  
Workspace＝清空目录；DataObject(fs)＝删路径；HistoryRange＝截断 `events.jsonl`（保留 `seq < from`，丢弃范围内及之后行）。宿主仍须采集承诺模态。

## 后果

- 好处：不可逆销毁有主动承诺与可核验绑定；审计不二次泄漏残骸。  
- 宿主仍须接承诺 UI；风险清单先于执行。落点：`danger.rs` / `Kernel::danger_execute`。
