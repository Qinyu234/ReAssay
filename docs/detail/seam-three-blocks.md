# 三段论接缝形状表（emits / records）

更新 2026-11-16。**设计稿，不是 ADR、不排期实现、不解冻 A/B。**  
权威进度见 [`../ROADMAP.md`](../../ROADMAP.md)；排序见 [`02-priority.md`](../02-priority.md)；机制见 [`contract.md`](../contract.md)；术语见 [`reference-es.md`](reference-es.md) §0。

用户口径三段：`model server` / `context worker` / MCP（用户新义）＝ **`CommandCompiler`**。请求/工具面另称 **MCP 请求面**（≠ 第三段）。三段是 Bus `Endpoint` 标签（[`0030`](../adr/0030-kernel-meta-registry.md)），**不是**注册项。流水线地图见 [`0029`](../adr/0029-kernel-compilers-draft.md)。

**本表回答**：每一段对外 **emits** 什么、必须 **records** 什么，才能被投影的 `emits/records` **完整覆盖且连续不破**（A/B 解封前置之一；投影冷启动已过）。

## 0. 纪律

1. **真相只在 event store**；UI / 投影 / 边车缓存可丢。  
2. **叙事用标准词**：stored event / observation / denial / projection；仓内类型名 `StoredEvent` ≠ 标准 Command。  
3. **不偷决**：F15 wire（G1–G5）、Brief D1（advance 是否写世界）仍开；已裁：F08 编译门、F09 path×op、tip＝信任 OS、plan＝端口图、F15 **组装松** —— 见 [`decision-plan-build-reuse.md`](decision-plan-build-reuse.md)。  
4. **不借**：CloudEvents 信封、第二运行时、评分选优、把边车 HTTP 当链真相。  
5. **PI**：只可借「少到还能工作的契约形状」作参照；禁止把 PI/Cordis 包层次拼成本仓结构（[`research/goal-industry-alignment.md`](../research/goal-industry-alignment.md)）。

## 1. 四条接缝（三段 + 请求面）

| 段 | Endpoint 标签 | 仓内落点（线索） | 职责一句话 |
|---|---|---|---|
| **Context worker** | `ContextCompiler` | `context` / `message` / `complete::compile_dialogue` | 把对话块编成**信息等价**的发送用 message；不推理、不写受保护内容原语 |
| **Model server** | `ModelServer` | `crates/reassay-model`（冻结面可旁路）；`complete` 入站 | 组装全文 → 推理 → 返回文本/工具意图；**非** F06 投影 |
| **CommandCompiler**（MCP 用户新义） | `CommandCompiler` | `complete::apply_assistant` / `machine` / `instruction` | 模型返回后 → 已注册原语序列（stored event）；可拒 |
| **MCP 请求面**（旧义收敛） | （请求/工具面，非三段之一） | `mcp::message` / `mcp::run_script` / CLI `agent` | 人/工具触发的入口；拦截式脚本面（[`0022`](../adr/0022-light-mcp.md)） |

数据流（结构，非新协议）：

```text
MCP请求面 ──script/text──► Context worker ──messages──► Model server
                                                         │
                    ┌────────────────────────────────────┤
                    ▼                                    ▼
              observation 入链                    CommandCompiler
              (outbound/external 摘要)                   │
                                                         ▼
                                              stored event / denial
                                                         │
                                                         ▼
                                              Event store ──fold──► Projection
```

## 2. emits / records 主表

列含义：

- **emits**：该段边界上**允许出现**的对外产物（给下游或给人），不是本地私货。  
- **records（必）**：必须进入 event store（或作为受保护内容 fact 落盘）的形状；缺则接缝「破」。  
- **records（禁）**：不得冒充真相或进入比较域。  
- **投影覆盖**：F06 四字段或 verify 计数如何看见它；「连续」＝相邻段 records 用同一 `seq` 全序可追溯。

### 2.1 Context worker

| | 形状 |
|---|---|
| **emits** | 信息等价的 message 块列表（role + body 字节意图）；可选 `DialogueChoice`（Reuse/Fresh） |
| **records（必）** | 无强制单独立 kind：上下文选择若影响可复现性，须在后续 model 回合的 observation 或 dialogue fact 可解释；**不得**只留内存 |
| **records（禁）** | 把 pricing / greedy 选择写成比较域真相；第二套对话库 |
| **投影覆盖** | 不直接占四字段；连续性靠下游 model 回合的 `outbound`/`external` + dialogue `(path,bytes)` |
| **仓内实证** | `context::compile`；Fresh 时新 dialogue 名 |

### 2.2 Model server

| | 形状 |
|---|---|
| **emits** | assistant 文本（或工具调用意图字符串）；长度与 `permission_id` 可观测 |
| **records（必）** | ① observation：`outbound` contract=`model/complete` payload 含 `user_bytes` + permission；② observation：`external` 同 contract 含 `assistant_bytes` + permission（**摘要，不含全文**）；③ 塌缩 fact：assistant（及 user）全文入 dialogue 文件＝受保护内容字节（[`contract.md`](../contract.md) §5） |
| **records（禁）** | 把模型 logits / 厂商 trace 当链真相；用边车 DB 替代 append-only |
| **投影覆盖** | dialogue 路径进 `contents`；observation 进 verify 计数（`outbound_events` / `external_events`），**不进** `first_difference` 比较域 |
| **仓内实证** | `complete.rs` 先 `engine.event`×2，再 `append_block`；已知时序倒挂见 contract §5（脚本先于全文）——**归因缺口，不在本表偷修** |

### 2.3 CommandCompiler（MCP 用户新义）

| | 形状 |
|---|---|
| **emits** | 确定性脚本 / `StoredEvent` 序列（可 `plan::compile` 预览） |
| **records（必）** | 每条成功步骤：`kind=instruction` + forward/inverse；拒绝：`denial`（能力/运行期拒；**F08 语法／编译硬失败＝整段不跑、不写 denial**）；外部工具：影子合并后的 `fs.*` stored event + 必要 observation |
| **records（禁）** | 未注册原语直接写盘；把 `Unsupported` 当成功 emits |
| **投影覆盖** | `tip` / `contents` / `verbs` / `denials` 四字段；冷启动续跑只依赖投影 |
| **仓内实证** | `apply_assistant` → `machine::run_planned`；`mcp::run_script` |

### 2.4 MCP 请求面

| | 形状 |
|---|---|
| **emits** | 用户文本 → dialogue user block；或脚本字符串 → parse 后的 Step 流 |
| **records（必）** | `mcp::message`：user block 入链（FS 对话文件）；`run_script`：与 CommandCompiler 相同的 instruction/denial 规则 |
| **records（禁）** | 请求面私自持有第二真相；绕过 `Engine`/`Caps` |
| **投影覆盖** | 同 2.3；message 只增 dialogue 内容 |
| **仓内实证** | `mcp.rs`；CLI `mcp-message` / `agent` |

## 3. 「完整覆盖且连续不破」可证伪判据（设计验收，非本轮实现）

下列任一失败 ⇒ 接缝破（A/B 不得解封）：

1. **全序**：任一 model 回合的 outbound → external →（塌缩 dialogue fact）→ 衍生 instruction，在 `records` 中 `seq` 可追溯且无环。  
2. **摘要≠真相**：`assistant_bytes=N` 类 observation **不能**替代 dialogue 文件字节；缺 dialogue fact 时投影 `contents` 不得假装回合完成。  
3. **编译边界**：CommandCompiler emits 的每条写效应，都能归因到已注册 `StoredEvent` 变体；非法形状在 `admit_compiled` 入口硬失败、不写 denial（F08 已裁）。  
4. **投影闭合**：仅凭 F06 投影（+ 装回 contents）能续跑该回合之后的**确定性**后缀；不要求重放 model 抽样。  
5. **三禁**：接缝 records **不**引入分数、胜负、自动选优字段（[`0017`](../adr/0017-ab-target.md)）。

**设计闭合检查（本文交付）**：主表四段均有 emits/records（必/禁）/投影覆盖；与 `complete`/`mcp`/`projection` 实证对齐；开放冲突外置决策计划。

## 4. 与投影字段的映射

| 投影字段 | 接缝来源 |
|---|---|
| `tip` | 任一段 append 后的末条 `seq`+`hash` |
| `contents` | 受保护内容 fold＝ stored event 应用结果 + 塌缩 dialogue 文件等 `(path,bytes)` |
| `verbs` | CommandCompiler / 请求面可发表面动词（静态表） |
| `denials` | 请求面或 Compiler 运行期拒入 |

Observation（outbound/external/decision/read）**计入** verify 计数，**不**单独占四字段——「覆盖」＝能从链解释，不是四字段膨胀。

## 5. 明确不做（本设计）

- 不解冻 A/B、分叉、F14 A/A。  
- F09：`src/acl.rs` path×op 预设已 BUILD；完整 `can(op,V)` 接 Engine 仍延后。  
- 不发明 F15 task wire（组装松／注册可验；G 组未闭合）。  
- 不修 complete 时序倒挂（只点名）。  
- 不把 `reassay-model` 解冻为必选运行时。  
- 不新增 CloudEvents / 独立消息总线产品。

## 6. 修订

| 日期 | 说明 |
|---|---|
| 2026-11-16 | 初稿：响应 ROADMAP「三段论接缝形状表」；设计闭合，待实现闸另开 |
