# 能力注册与分层执行规范（Registry & Tiered Execution）

**版本：** 0.6.31
**日期：** 2026-11-07
**状态：** candidate design。先定契约，再写实现。#1–#6 全部落地，全量测试绿；设计状态与待办台账见 §9。
**上游：** 原子能力注册 + 有限谓词注册；dsh = deepseek harness。历次反转点见 §11，正文只保留当前立场。
**对齐：** [`../research/minimal-tools-contract.md`](../research/minimal-tools-contract.md)、[`../research/tool-registry-reference.md`](../research/tool-registry-reference.md)、[`../../ROADMAP.md`](../../ROADMAP.md)（单写者 actor + diff-first journal + time-travel 重放）。

---

## 0. 一句话定位

不禁止插件，**禁止不受信任的第三方代码执行 + 禁止任何破坏可回溯性的逻辑**。注册层把"组合逻辑"关进四层信任梯度（T0–T3）：能声明的不写码（T0），组合用**工程抽象基底**（通用原语 + 类型限制 + AOP 门控，模式可在其上实现），必须写码的进沙箱且边界由宿主定（T2），对世界产生效应走声明式事件模板（T3）。`.dsh/skills/*` 这类插件/钩子层被替换为同一套注册表——但本规范**不 ship 任何具体的 skill/automation/loop 实现**，只交付能实现它们的干净基底。

---

## 1. 动机：dsh（deepseek harness）的三问题

用户恨的不是"插件"这个词，是"执行了别人的代码" + "维护别人的代码"。`.dsh/skills/*` 当前形态（SKILL.md + 安装时复制 + 运行期加载逻辑）触发三个根因全是"执行第三方代码"的问题：

| # | dsh 问题 | 根因 | 注册层回答 |
|---|---|---|---|
| ① | **上游攻击怎么防御** | 执行了上游代码 | T0/T1 不执行任意代码（T1=工程抽象基底，通用原语+类型+AOP）；T2 关 WASM 沙箱 + 能力白名单；T3 效应由宿主执行引擎发射；从不跑上游进程代码 |
| ② | **中游因安全原因更新接口，你必须更新但上下游作者不维护** | 钉死的是实现而非契约 | 钉死**契约版本**（类型化 I/O 规约），pin 到 major；上游改内部不破你（§6） |
| ③ | **长期插件生态都是少量官方 + 大量自定义，生态意义何在** | 以为生态 = 免维护劳动力 | 价值在 (a) 你定义且验证的 lingua franca（统一语法/互操作）、(b) 标准原子能力库（可信来源提供你没写的部分）。用户注册表显式标"自维护 append"，不再假装生态替你扛维护 |

**为什么本规范不 ship 具体 skill/automation**：用户明确"我本来对于这些抽象的实践方式不满意"——现有工具把 skill/automation 做成"复制代码 / 不透明插件"，正是 dsh 三问题的直接成因。我们的答案不是"重做这些功能"，而是给一套干净的工程抽象基底，让用户在**不引入 dsh 病理**的前提下自己实现所需模式。

---

## 2. 从既有研究继承的硬约束（不可违反）

以下来自 [`tool-registry-reference.md`](../research/tool-registry-reference.md) 的"取"清单，是本规范的底层宪法：

1. **绝不静默替换**（X-6 / chord `conflict:"error"`）。任何同名/同 id 冲突 → 报错，绝不后装覆盖先装。
2. **注册表随代码版本走，不是运行时动态增删**。每代码版本一张**不可变表**，commit 一步换表，无缺失窗口。
3. **两版本规则**：运行时至多保留 `current` + `previous`；更旧版本调用 → `superseded`（可重试，绝不代跑别的版本）。
4. **契约兼容规则**：消费者按版本 M 构建，仅当 N=M 且提供方描述**覆盖**消费者时直接绑定；破坏性变更**必须升号**；**忘了升号 → 拒绝**。
5. **能力 = 可枚举命名空间，发现 = 列表**。不是动态查表；解析时静态校验，非法链 `EINVAL` + hint，不静默降级。
6. **记录面可回放**（reassay 既有）：diff-first journal + time-travel 重放是 source of truth，基底工作流重放 + T3 事件重放 + AOP 检查复跑复用同一机制。

### 2.1 注册表两分模型

- **预注册表（pre-registry）**：随代码交付，**不可改写（immutable）**。每代码版本一张不可变表，由 first-party 签名。
- **用户注册表（user-registry）**：用户追加**自己**的能力，**append-only**。不得 in-place 编辑既有条目、不得删除（删除 = 发新版本 / 墓碑，而非抹除）。
- **合并视图**：解析时 `pre ∪ user`。user 同 `id` 冲突 pre → 报错（绝不静默替换）；user 内部同名同样报错。
- 用户注册表对 pre-registry 永远只读追加，不污染系统表。

---

## 3. 两条正交的分类轴

**本规范明确：这是两条正交轴。** 轴 A 是"信任/执行层"，轴 B 是"功能平面"。

### 3.1 轴 A — 信任 / 执行层（T0–T3）

| 层 | 代码？ | 谁可注册 | 宿主保证 | 例子 |
|---|---|---|---|---|
| **T0 原子能力** | 否（纯 manifest） | 开放 | 类型+签名校验，注册表从不执行其代码 | `read` / `write` / `edit` / `bash`（名义）/ `model_call` 三组件 |
| **T1 工程抽象基底** | 否（通用组合原语，模式可其上实现） | 开放 | 类型限制静态约束 + AOP 读写门控；可重放 | graph/条件/有界迭代/引用子组合；skill·loop·automation 等可**实现**其上 |
| **T2 受限逻辑** | 是（WASM 沙箱） | 受限（签名/审计） | 内存安全 + 能力白名单，边界由 host 定 | 基底表达不了的真状态逻辑（自适应重试/退避）；**首版不含，延后** |
| **T3 事件模板（效应层）** | 否（声明式模板） | 开放 + first-party | 效应经宿主执行引擎发射，全程可重放 | `api_call` / `git_push` / `ui_render` / `fs_write`（含 sql） |

> **T3 不是 T2 之上"更自由的代码层"，而是另一条轴**——T0–T2 回答"怎么算/怎么组合"，T3 回答"算完了对世界发什么"。T3 与 T0–T2 正交。

### 3.2 轴 B — 功能平面（context compiler / model server / inference）

| 功能平面 | 职责 | 主要落地的信任层 |
|---|---|---|
| **context compiler** | 把任务 / 检索 / 状态 / 文本资产编译为模型输入上下文 | T0 的 `model_call` request 构造；T1 的组合编排 + 文本资产注入 |
| **model server** | 调用模型（传输 / 解析） | T0 的 transport / response 解析；T2 路由 / 重试 |
| **inference** | 执行推理与效应发射 | T1 基底解释器跑工作流；T3 事件模板发射效应 |

### 3.3 叠加矩阵（示例）

| | context compiler | model server | inference |
|---|---|---|---|
| **T0 原子** | `model_call.request_build` | `model_call.transport` / `.response_parse` | `read` / `write` |
| **T1 基底** | 组合编排 + 文本资产注入 | （通常 T0/T2） | graph/条件/有界迭代/子组合的执行 |
| **T2 沙箱逻辑** | （通常不需要） | 重试退避 / 备选模型（真需状态逻辑时） | （通常不需要） |
| **T3 事件模板** | — | `api_call` 出站 | `git_push` / `ui_render` / `fs_write` |

**T1 是工程抽象基底，不是特征目录**：它提供通用原语（组合 / 条件 / 有界迭代 / 引用子组合），由类型限制 + AOP 门控保障安全。真实 agent 工作流所需的 skill / loop / automation / subsystem / system_prompt 等模式，是**在此基底上可被实现的**——而非本规范枚举并 shipped 的具体功能。表达力来自基底的通用性，安全性来自原语受限 + 类型 + AOP。

---

## 4. ① Registry manifest schema

### 4.0 统一信封（envelope）

```jsonc
{
  "id": "dsh.composite.summarize@v1",    // 命名空间化 id，含契约主版本
  "tier": "T1",                         // T0 | T1 | T2 | T3
  "contract_version": "1.2.0",
  "registrant": "did:key:z6Mk...",
  "deps": ["dsh.atomic.read@v1"],
  "signature": "base64...",
  "store": "pre",                       // pre（不可改写）| user（append-only）
  "body": { /* 见各层 */ }
}
```

- `id` 含 `@vN` 主版本段，`N == contract_version` 的 major；不符 → 拒绝（漏升号拒绝）。
- `signature` 覆盖 `canonical(body)`；校验失败 → 拒绝。
- `store` 标记归属（§2.1）。写入即 append 一条带签名 artifact，绝不原地改写。

### 4.1 T0 字段（原子能力 manifest）

```jsonc
"body": {
  "kind": "atomic",
  "io": {
    "input":  { "type": "object", "properties": { "path": {"type":"string"} }, "required":["path"] },
    "output": { "type": "object", "properties": { "ok":{"type":"boolean"}, "text":{"type":"string"} }, "required":["ok"] }
  },
  "impl": { "builtin": "fs.read" },
  "determinism": "pure",
  "side_effects": [],
  "tags": ["fs","read"]
}
```

- **不执行代码**：只声明接口与实现绑定（`impl.builtin` 或 `impl.wasm_ref`）。校验器只查 schema + 签名 + 依赖可达。
- `read/write/edit/bash/todo` 的归宿：`bash` 名义工具 = T0 白名单执行范式。

### 4.2 T1 字段（工程抽象基底）—— v0.5 重定义

```jsonc
"body": {
  "kind": "composite",
  "graph": {
    "nodes": [
      {"ref":"dsh.atomic.read@v1"},
      {"ref":"dsh.composite.summarize@v1"},   // 引用已注册子组合（subsystem/skill 即此实现）
      {"asset":"dsh.asset.prompt@v1", "as":"prompt"}  // 文本资产注入（system_prompt 即此实现）
    ],
    "edges": [ {"from":0,"to":1,"type":"data","map":"$.text -> $.input"} ]
  },
  "loops": [ {"for":"item", "in":"$.items", "subgraph":[1], "max":10} ],  // for 类型有界迭代（for-each / 索引 for / range）
  "predicates": [                                                            // 条件原语：类型限制+AOP
    {"on":1, "when":{"type_guard":"$.ok == boolean","value":false}, "then":"abort","else":"continue"}
  ]
}
```

**工程抽象基底的本质（v0.5 调和）：**

真实业务需要的 agent 工作流**明显是更复杂的语言**——纯 DAG 连线 + 类型限制不足以表达。但我们**不 ship 具体的 skill / loop / automation / subsystem / system_prompt 实现**（用户原话："并不是真实的 skill 或者这类，而是能够实现即可，我本来对于这些抽象的实践方式不满意。我只需要的是，能够用工程抽象实现而已。"）。

因此 T1 交付的是一套**通用工程抽象基底**，其原语只有四类（无更低层编程原语）：

| 原语 | 语义 | 安全/稳定保证 |
|---|---|---|
| **组合（graph / node / edge）** | 把已注册 T0 原子或已注册 T1 子组合连成 DAG | 无环结构可静态校验、可重放 |
| **条件（predicate）** | 声明式布尔条件（`type_guard` + 值），作用在已注册输出的字段路径 | 类型限制 + AOP 门控，非代码 |
| **有界迭代（loop，for 类型）** | `for-each` / 索引 `for` / `range`，带显式界（collection 或 count）；语义对齐 Go/Rust 的 `for` | 每轮一帧可重放；非任意 `while-true` |
| **引用子组合（ref）** | 引用另一个已注册 T1 组合，作为可复用单元 | 子组合自带 contract，受版本管理 |

**最小子集 = 已注册能力 + 这四类通用原语**：T1 能写出的"词汇"只有注册表里的 T0 原子、已注册的 T1 子组合、以及上述原语。没有更低层编程原语——这正是"最小子集"与"复杂语言"的统一：复杂在组合，最小在基元。

**模式在基底上"可被实现"（非 shipped）**——这些是基底表达力的试金石，不是本规范的功能清单：

| 用户提及的模式 | 在基底上的实现方式 |
|---|---|
| **skill** | 一个带 contract 注册进 registry 的 T1 组合（即 `ref` 引用的子组合）；替代 `.dsh/skills/*` |
| **subsystem** | 同 skill，粒度更粗、对外只露 contract 的 T1 组合 |
| **system_prompt** | 作为 `asset`（文本资产）被节点引用注入上下文编译器，数据非代码 |
| **loop** | 直接用基底的 `loops` for 原语（for-each / 索引 / range） |
| **graph** | 基底的 `graph` 组合原语本身 |
| **automation** | T1 组合 ↔ 触发器 绑定。触发器可任意复杂：event 监听 / 文件监听（fs watch）/ schedule / 自定义复杂触发器；触发的执行流必须进入同一 actor 与 journal，**绝不污染历史可复现数据** |

**安全底座（贯穿基底）：**
1. **类型限制（type restriction）**：节点连线经 I/O 类型检查，非法组合注册期即拒；`loop.until` / `predicate.type_guard` 声明字段类型，运行期校验。
2. **AOP I/O 鉴权（门控非封禁，首版仅此一项）**：所有 `read`/`write`/`edit` 等 I/O 节点执行前，引擎编织鉴权切面（`auth_ref` / 权限判定）；未授权 → 记录 deny 事件并中止，随 journal 可重放。作用域 / 敏感路径 / 速率等切面留待后续，不纳入首版、不影响基底结构。

**校验 & 重放**：graph 无环、类型匹配、loop 有界、predicate 字段路径合法、无未声明 IO——全部静态验证。一次执行（含 loop 各轮、子组合展开、AOP 结果）录为 diff-first journal 帧，time-travel 确定性复跑。

### 4.3 T2 字段（受限逻辑 / WASM 沙箱）—— 仅基底表达不了时

```jsonc
"body": {
  "kind": "predicate",
  "wasm_ref": "sha256:abc...",
  "host_imports": ["log","kv_get","model_completion","now"],
  "determinism": "impure",
  "side_effects": ["kv_put"]
}
```

- `wasm_ref` 内容寻址；篡改即 hash 不符 → 拒绝。`host_imports` 是唯一可触达外部。
- 注册受限（签名 + 审计名单）。**T2 是极少数逃生口**：仅当基底的结构化原语仍表达不了含状态逻辑（自适应重试/退避、自定义转换）才用。v0.5 下 T2 比以往更稀有。**首版不包含 T2**——首版只交付 T0 + T1(基底) + T3；T2 延后至确遇基底表达不了的含状态逻辑时再加。

### 4.4 T3 字段（事件模板 / 效应层）

```jsonc
"body": {
  "kind": "event_template",
  "channel": "external",
  "effect": "api_call",
  "target": { "ref": "dsh.atomic.model_call@v1" },
  "payload_schema": { "type":"object", "properties": { "body":{"type":"string"} }, "required":["body"] },
  "auth_ref": "did:key:z6Mk..."
}
```

- **T3 = 事件模板机制**：能力通过声明式模板对世界产生效应，而非自由代码。T3 发射与 event **同机制记录**——作为 journal 中的一类 event 落盘。**记录无条件**；重放执行按§4.4.1 的回溯范围规则条件化。
  - **两通道**：`external`（web/api/git，经宿主收口出站，target 必引已注册 T0）/ `local`（UI/sql≈fs_write）。sql 默认归 `fs_write` 子能力。**（T3 两通道划分：用户未参与 tradeoff 裁定，采用默认——external/local 二分 + sql 归入 fs_write，依据「sqlite 即文件」；后续若有异议可调整。）**
  - **权限系统重点关照（external 效应）**：T3 对外部世界的效应是权限系统的首要管控对象，**用户注册 + 显式确认**是发射前提，系统绝不静默代发：
    - 每个 external 效应模板的 `auth_ref` 必须指向**用户在 user-registry 中显式注册的凭证**，不可由系统或上游静默注入；
    - 发射前需**用户确认**：默认每次发射请求确认；或用户在注册时显式预授权（预授权记录为一条确认 event 入 journal），但预授权范围不可被静默升级 / 扩大；
    - 未注册或未确认的 external 发射 → 拒绝，记 deny 事件（同 AOP 门控）。
  - 由宿主执行引擎发射，作为 event 入 journal，可重放。**重放执行按回溯范围条件化（见 §4.4.1）**。

#### 4.4.1 T3 重放语义：按回溯范围决定回不回放

T3 是**动作事件（action event）**——它描述"对世界做了什么"，而非"算出了什么"。因此重放时不应作为普通数据帧重建，而应依**回溯范围（retrospective scope）**决定是否重新执行：

- **task 自身回溯范围内（含 A/B 选定的该 task 时间段）——不回放**：当重放目标是某 task 自身的 time-travel，或 A/B 比较中选定的该 task 时间段时，T3 效应**以"已记录"状态呈现，不重新执行**。这是动作事件的本质要求：重放 task 自身回溯只应重建世界状态、不应把 git push / API 调用**再真发一次**。此范围内 T3 可被审计、可见，但绝不被重复触发。
- **非 task、非 A/B 选定的时间段——回放**：当重放目标是**系统级 / 跨 task 窗口**，或**未被 A/B 选定的时间段**时，T3 效应随 journal 一同**回放**。此时重放的目的不是单 task 的自身回溯，而是重建"该窗口上外部世界发生了什么"（审计重建、外部状态对账、影子重跑），重放 T3 才有意义。

记录与重放的边界：**T3 始终无条件写入 journal（作为 event）**；只有"重放是否重新执行"按上述范围条件化。该规则闭合 dsh 问题①——既保留动作事件的全量可审计记录，又杜绝在 task 自身回溯中误重发对外动作。

#### 4.4.2 授权矩阵（authorization matrix，v0.6.21 方向反转 / v0.6.22 触发统一 / v0.6.23 主体对称）

**基础：一个注册工具，多个 trigger（v0.6.22 用户裁定）。** UI 与 model 不是两类主体、更不是两套权限系统，而是**同一个注册工具的两种触发方式**——差别只在 transport（HTTP 表单 / MCP tool call）；后台 worker / automation 是第三类 trigger。统一调用契约：

`Invocation{origin, actor, thread, caps, object, action, params, pin}`，`origin ∈ {ui, mcp, worker}`、`actor ∈ {human, model}`。每个 trigger 由 adapter 归一成同一个 Invocation → 同一份工具实现 → 同一张规则矩阵 → 同一条 journal 全序。**trigger 不携带结构性特权**；`human_call` 只是 `origin / actor` 上的一个取值，不是入口、不是主体类别、不是独立授权系统。

**主体对称（v0.6.23 用户裁定）**：`actor ∈ {human, model}` 是**对称取值**，判定不得因主体类别而分叉——工具只看随 Invocation 传进来的权限 spec 是否覆盖本次 `(object, action)`，不看「是谁在调」。用户的原始动机正在于此：当初引入 `user_id` 不是要标识身份，而是**权限系统必须被传递到工具**，让每个执行单元在自身谓词边界自包含地校验（§10 核心信条），而非另立中心式权限传播引擎。**传递的是 spec（数据），不是引擎**；`caps` 即该 spec 在 Invocation 上的载荷，`child ≤ parent` 由每一跳的工具边界 fail-closed 检查。

**「只有人类能扩权」= 保守模式，不是不变量**：v0.6.9–v0.6.22 的「人在环是权限增长唯一来源 / 无人在环只减不增」是用户当前选择的**一条可替换策略行**（默认生效），不是架构地基、不是 L0 的一部分、不是 Invariant。换策略（例如带链外信任根的全自动模式）时，扩权主体可变，而矩阵结构、权限传递、journal 全序均不变。矩阵与数据库选型正是为了把这条策略从主体类别里解耦出来——**把人机歧视写进架构，等于把策略硬编码成不变量，恰好丢掉矩阵的意义**。真正不可替换的只有影响 replay 确定性的项：L0 回溯完整性、child ≤ parent、因果 pin、grant 与 effect 同序入 journal、不得 grant 掉 L0。

| trigger | transport | actor | 当前保守策略下的差别 |
|---|---|---|---|
| UI | HTTP 表单（human call） | human | 可写入新 Grant；其余动作与另两类相同 |
| MCP | model tool call | model | 增长类动作 → `require_confirm` |
| worker | automation / schedule | 无人在环 | 增长类动作 → `require_confirm` |

**机制层三者动作集合完全相同**，上表差别只来自策略行命中，不来自 `actor` 类型。当前策略：写入新 Grant（`register` / `grant` / `waive`）须由 `origin=human` 的授权 Invocation 完成；非 human origin 调用增长类动作**不 deny 调用本身**，返回 `require_confirm`，升级为一次满足策略的授权调用；命中已有 Grant 的 `emit_external` 任何 origin 可执行，未命中同样 `require_confirm`；收窄动作任何 origin 可执行。策略替换时只改这一行，不动工具与判定结构。UI 作为 transport 不自带 human 属性，origin 真实性判定（真人 / 真实键盘 / 非 SSH）是 origin 判据问题而非附加加固，按 v0.6.4 暂缓不变。

**因果冲突也落在 trigger 层**：§5.6 的 model / human 简单因果冲突 = 同一工具的两个 Invocation 各基于同一 `head` 读后改写；pin 是 Invocation 字段，与 transport 无关，工具内部无需知道调用来自 UI 还是 MCP。

**反转（v0.6.21）**：v0.6.2–v0.6.20 的「L0–L4 权限等级」不是矩阵，是一条优先级链；`Level` 只是日志 / UI 字符串，**不参与计算**。它把五类不同性质的东西压成一维：不变量、负向策略、正向授权、缺省结果、waiver。改按访问控制的经典结构拆成 **主体 × 客体 × 动作 × 谓词 → 规则行**。

| 维度 | DB 对应 | 本系统 |
|---|---|---|
| principal | role / user / session | Invocation 的 `origin` / `actor`、线程上下文（母 / 子）、`Caps` |
| object | table / row / view | capability id / T3 template id / 受保护路径 |
| action | SELECT / INSERT / GRANT | `read` `write` `register` `grant` `emit_external` `waive` `revoke` `tombstone` |
| predicate | RLS policy / VIEW / CHECK | `type_guard` / AOP 门控 / `auth_ref` / `CorePaths` / 因果 pin |
| context | session / transaction | `head` `at` `checkpointAt` `settings` `breaking` |
| effect | GRANT / DENY | `permit` / `deny` / `require_confirm` / `superseded` + deny 事件入 journal |

| 规则类 | DB 原型 | 本系统 | 合并方式 |
|---|---|---|---|
| **Grant** 正向 | `GRANT` / `WITH GRANT OPTION` | `AuthConfirm`（preauthorized / per_emission）、kernel `Grant` | 并集；**写入来源由当前策略行约束**（保守模式下须 `origin=human`），非矩阵固有属性 |
| **Veto** 负向 | `DENY`（优先于 GRANT）/ `REVOKE ... CASCADE` | `Settings.ExternalVeto`、墓碑、cap 收紧 | 一票否决，优先于 Grant |
| **Invariant** | 无对应 | L0 回溯完整性、child ≤ parent、因果 pin | **不可授予**，违反即 deny；只收影响 replay 确定性的项 |
| **Default** | deny-by-default | 无命中 → deny + 记 deny 事件 | 兜底 |

「无人在环只减不增」**不在 Invariant 内**：它是挂在 Grant 写入约束上的一条**可替换策略**（v0.6.23 降级），替换不改变判定代数。策略本身必须是矩阵中的可枚举规则行，不能是散落在 if-else 里的隐式偏好，否则「为什么这次不允许扩权」不可回放。

判定（纯函数、单次请求、只读一个快照）：`permit = default_deny ∪ {匹配 (principal, object, action) 且 context 有效、写入来源满足当前策略的 grants} − vetoes ∧ invariants`。

`breaking` 是**唯一 waiver**：只从 invariants 移除 L0 一项，**不**移除 `child ≤ parent` / 因果 pin；其开启本身是一次高摩擦授权 Invocation（当前保守策略要求 `origin=human`）——逐字键入承诺语句、校验完全一致才放行，默认关、仅会话内存、不持久不记忆，开关各记一条高严重度 `ConfirmRecord`。真人 / 真实键盘 / 非 SSH 加固按裁定暂缓。

**既有裁定映射（一条不丢）**：L2 / L3 → Grant 的 TTL 两值（持久至撤销 / 单次，统一 5min 见 §5.7）；L1 → Veto；L0 → Invariant；L4 → Default；breaking → waiver；child ≤ parent → principal 维 invariant；无人在环只减不增 → **可替换的保守策略行**（当前 = 非 human origin 不得新增、返回 `require_confirm`、禁静默扩大范围），不属 Invariant；UI = human call → `origin=ui ∧ actor=human`，**是取值不是入口**；`user_id` → 权限 spec 沿调用链传递到工具的载荷，非身份标识；`Caps` / AOP / `CorePaths` / `auth_ref` → predicate 维。

**决策记录**：`Level` 退役为 `Decision{effect, rule_id, reason, evidence}`，`rule_id` 指向命中的规则行，使「为什么放行 / 拒绝 / 需要人确认」可枚举、可回放。当前 `decideEmission` 仍按线性链产出 `Level`，属待迁移（§4.4.2.1 / §9.2 P2）。

**借什么、不借什么（v0.6.23 修正）**：借**结构**（Lampson 访问控制矩阵、RBAC role hierarchy、`DENY` 覆盖 `GRANT`、RLS 谓词、TTL grant、revoke cascade）、**授权代数**，以及最关键的一条——**授权规则与主体类别解耦**：DB 的 `GRANT` 只是表里一行，谁能给谁授权由策略决定，不写死「人 / 进程」。v0.6.21 曾把「DBA 随时可 grant、不区分人机来源」列为不可借，**这是写反了**：那正是主体对称要借的性质，也是「保守模式可替换」的前提。

真正不能借的只有 **grant 的本体论地位**：DB 里 grant 是游离于业务 world 之外的元数据，可事后改写、不参与确定性 replay；本系统 grant 必须与 effect **同序入 journal**、随调用链传到工具、且不得 grant 掉 L0。L0 近似 Biba 完整性约束而非一条可授予的权限，但 Biba 管数据状态一致，不管「决策序 ≡ 回放序」。矩阵是**判定结构**，不是信任根（§5.9）。

**运行时差距（v0.6.22 核对）**：`go/registry_ui.go:244 doRegister(r *http.Request, authConfirm string)` 直接读 HTTP 表单，注册工具尚无 Invocation 契约、无 MCP adapter；`AuthConfirm` 只在 UI handler 内产生。故「一个工具、多个 trigger」目前是**契约，不是已实现形态**；落地需先把工具主体从 transport 解耦，属独立解禁（§9.2 P3）。**用户已明确：实现机制未想好（v0.6.23），本轮只固化逻辑模式**（主体对称 + 权限 spec 传递 + 保守策略可替换），不推导、不预设具体机制，也不写运行时代码。

#### 4.4.2.1 执行化落地（#1–#6）

> 本节记录 v0.6.11–v0.6.13 的**已实现**形态：仍是线性 `decideEmission` 链，且注册工具与 HTTP 表单耦合、只有 UI 一个 trigger，与 §4.4.2 的矩阵契约与触发统一均存在差距；迁移范围见 §9.2 P2 / P3。差距不改写既有裁定，只换判定结构与调用契约。

| # | 机制 | 契约 |
|---|---|---|
| #1 | 继承收窄 | `InheritsFrom` + `Caps`；`ValidateInheritance` 在注册路径 fail-closed：`Caps ⊆ parent.effectiveCaps`，T1 `Graph.Ref` / T3 `Target ∈ effectiveCaps`。effectiveCaps = 自身 Caps，否则递归取母，否则 T1 取 Graph 引用集 |
| #2 | L1 | `settings.json → Settings.ExternalVeto`，`decideEmission` 在 L2 之前否决 |
| #3 | breaking | registry 面逐字键入 `breakingCommitment` 解锁 `Server.Breaking`（仅会话内存、不落盘）；开关各记一条 `ConfirmRecord` |
| #4 | 发射记录 | 注册授权记 `ConfirmRecord`；UI 发射经 `EmitTemplate` / `decideEmission` 记 `EmissionRecord`（level / permit / reason / scope）。记录无条件，重放按 §4.4.1 条件化 |
| #5 | 检索 | `Filter(q, tier, store)` 纯函数，空维度不过滤；`All()` 冲突时返回空（fail-closed） |
| #6 | 编辑 / 墓碑 | 编辑 = 发新版本（`bumpVersion` + `Supersedes`），旧条目置 `Tombstone` 且保留落盘；`POST /ui/registry/tombstone` 软删并记审计。pre 不可编辑 / 墓碑 |

`decideEmission(m, settings, breaking)` 为纯函数，沿 L0 → L1 → L2/L3（`AuthConfirm`）→ L4 判定；T3 external 无 `auth_ref` 由 L0 拒，除非 breaking 松开。确认卡片是 `origin=ui` 的 Invocation 呈现；当前保守策略下 `AuthConfirm` 由满足策略的授权调用写入，MCP trigger 请求授权得到 `require_confirm`，不产生 `AuthConfirm`。编辑与注册同路径，墓碑属「只减不增」的收窄动作，二者都不产生 in-place 覆盖。

### 4.5 规范性抽象：base / template（可选推荐层）

用户允许"稍微设置一些模板或 base 作为规范性抽象"。本规范据此提供**推荐层**：少量 base（基底模板）/ template（工作流模板）作为规范示例，帮助用户快速实现常见模式，而不必从零写基底声明。

- **性质**：template 仍是 T1 基底声明的实例（graph / for / predicate / ref 组合），不引入任何新原语、不突破类型限制 + AOP 门控。
- **引用方式**：template 经 `ref` 引用，作为可复用 T1 子组合注册进 registry，受 contract 版本管理（同 subsystem/skill 实现路径）。
- **非强制 shipped**：base/template 是**推荐模式**，不是本规范强制提供的功能；用户可选择不用、自行在基底上实现。它规避 dsh 病理（不复制代码、不引入不可重放状态）。
- **可重放**：template 展开后的执行流与普通 T1 组合一致，录为 journal 帧，time-travel 确定性复跑。

---

## 5. ② Tier 执行模型

### 5.1 T0 — 注册即提交 manifest，从不执行
校验 schema + 签名；实现绑定由 runtime-core 调用时解析。dsh 问题①在 T0 结构性不可能。

### 5.2 T1 — 基底解释器 + 类型限制 + AOP 检查
- 解释器遍历 `graph`；`loop` 按 `for`（for-each / 索引 / range）展开（每轮一帧）；`ref` 递归展开子组合；`predicate` 决定分支/中止/继续。
- **类型限制**在执行前静态生效：连线类型错配注册期即拒。
- **AOP 鉴权**在执行期编织：走到 I/O 节点先跑鉴权切面（`auth_ref` 判定），未授权记 deny 事件并中止路径。
- **可重放**：一次执行（含 loop 各轮、子组合展开、AOP 结果）录为 journal 帧，`Journal.Seek` 复用；基底因构造均结构化（无任意代码），重放逐字节一致。
- 用户在此基底上**自行实现** skill/loop/automation 等模式，零框架强制、零自定义代码、纯结构化声明。

### 5.3 T2 — WASM 沙箱 + 宿主安检门（罕见逃生口）
仅基底不足以表达含状态逻辑时介入。`wasm_ref` → 全新沙箱 → 只导入 `host_imports` 白名单。guest 不能 socket/读任意 FS/syscall；副作用只经 host import。

### 5.4 T3 — 宿主执行引擎发射事件模板
模板求值 + 效应发射；external 效应由权限系统重点关照——`auth_ref` 须指向用户显式注册并确认的凭证，未确认则拒发并记 deny 事件；发射作为 event 入 journal。**重放执行按回溯范围条件化（§4.4.1）：task 自身回溯 / A/B 选定时间段不回放，非 task / 非 A/B 选定时间段回放**。全代码逃逸默认不存在，仅留极薄 first-party 逃生口（附录 A，默认关闭）。

### 5.5 执行引擎：单写者 actor（复用既有）
所有 mutation（T1 工作流执行、T2 实例化、T3 发射、AOP 结果、automation 触发）发 `cmd` 给唯一 owner goroutine 串行处理。队列顺序即因果顺序，不需时间戳。**automation 触发器引发的执行流必须走此 actor 并入 journal，确保历史可复现数据不被污染。**

### 5.6 并发模型：同步单写者 + 不可变快照

| 层 | 机制 | 理由 |
|---|---|---|
| 写 | `Journal.Append`（mu 内写盘 + 索引）、`cmdCh` actor、`Registry.update`（单写者 clone-and-swap） | 队列序 = 因果序 = 回放序；L0 回溯完整性要求三者同一全序 |
| 读 | `atomic.Pointer[registryState]` 无锁快照；Journal 查询在 mu 下取拷贝 | 一次决策只读一个自洽快照；读不阻塞写 |
| breaking 开关 | `Breaking` 为 `atomic.Bool`；写入须满足当前策略的授权 Invocation | 增长类动作由**可替换策略行**限定（保守模式下 = human origin，§4.4.2）；其余 trigger 只读 |
| 落盘 | `registry.json` 稳定排序 + 原子替换 | append-only 语义不依赖数组顺序，并发写不截断 |
| 编辑写 | 请求带 `base`（读时 `latest.ID`），actor 内与当前 head 比对，不等即 `superseded`（409） | 线性化只防链 fork；「读时版本 ≠ 提交时版本」须由 OCC 打回，否则 A 静默覆盖 B |

**读-改-写竞争**：单写者只保证「同时写」的线性化，不保证「基于旧快照写」。trigger 下发的 Invocation 携带完整 frame id 作 pin（UI 为 hidden 字段、MCP 为调用参数），成功响应以 `hx-swap-oob` 刷新 pin；stale 写返回 `superseded` 并在编辑区上方提示重载后重试（H3 / X-14 不自行选边）。未带 pin 的旧 API 调用视为指认提交瞬间 head，保留兼容、不受 OCC 保护。

**适用范围（v0.6.17 用户裁定）**：上述读写因果只覆盖 **model / human 的简单因果冲突**——同一条单链、同一工具的两个 Invocation（model / human，与 UI / MCP transport 无关）各基于同一 `latest.ID` 读后改写，判据仅为「读时 head ≠ 提交时 head」。**不覆盖**：跨 run / thread 分区的因果（无全局 sequencer）、外部系统副作用引发的因果、逻辑 / 向量时钟、多副本并发、指令级因果（谁授权谁改）、帧信息自洽（属 §5.8）。§5.7 的 A / B 是方向原则，不受此范围限制；但把 pin 当全局时钟、或用它判定跨分区因果，属误用。

**不采用异步架构 / 多服务**：

1. 异步提交令记录序 ≠ 决策序 ≠ 回放序；要恢复等价性必须补全局 sequencer + 幂等键 + 逻辑时钟，等于把 §5.5 的复杂度搬回来。
2. 反事实 replay 要求确定性重放；多服务引入时钟偏移，秒级 `Now()` 不可比，Seek / checkpoint 全序失效。
3. 所有 trigger 归一为同一 Invocation 后走同一 actor；增长类动作由当前策略行限定（主体对称，非机制性歧视），后台 worker 在保守模式下只命中收窄规则。trigger 多不等于写路径多，不需要为每个 transport 各开一条队列。
4. cost 非目标，无吞吐压力驱动异步化。

扩展方向是**按 run / thread 分区**，每分区仍是单写者顺序 journal；并发只放只读侧（快照 / Seek / 渲染）。上述拒绝以 §5.7 的目标函数为前提，翻转条件见 §5.7。

已知边界：`At` 在 Journal 锁外取，**journal 物理顺序为唯一权威**，`At` 仅展示元数据；`Close()` 后不再 dispatch（关闭仅发生于进程退出 / 测试收尾）。

### 5.7 方向性权衡：超时默认无 / 延迟换正确性

并发无免费解。§5.6 的同步单写者是**当前目标函数下的选择**，不是教条。目标函数固定为：**L0 回溯完整性 ≡ replay 确定性 ≡ 权限单调收窄 > 延迟 > 吞吐**（cost 非目标，§5.6）。据此拍板两条方向原则：

| 原则 | 定义 | 作用域 | 代价 |
|---|---|---|---|
| **A 超时默认无** | 等待**不确定的外部 / 人类输入**必须有显式时间上界；超界即判定**没有**（无凭证 / 无确认 / 不发射 / 无 pin）。未响应 ≠ 同意；不无限持有写者；不 fail-open | 人类确认、外部响应、凭证与授权时效、因果 pin | 慢用户被拒，须重发一次授权 Invocation |
| **B 延迟换正确性** | **内部确定性路径**宁可增加延迟也保住全序与不丢因果：单写者排队、actor 内写盘后返回、CAS head 比对、原子替换落盘、stale 打回 | journal append、registry 提交、编辑写、落盘 | 吞吐与响应延迟；stale 时延迟转嫁为人工重试 |

**边界（禁止交叉）**：① B 只用于确定性内部操作（延迟有自然上界），A 只用于可能无限等待的输入。② **绝不在 actor 内等待人类 / 外部**：不确定延迟注入全序队列会阻塞所有写，且超时后队列状态不可判；授权 / 人类确认必须在 actor 外完成，只把已定决策作为 `cmd` 送入（与主体类别无关，属等待类别）。③ 超时 ≠ 跳过校验，缺省值一律 `deny` / `superseded` / `no emission`，与 §2.1 撞名 fail-closed 同向。④ 禁止用自动合并 / 自动重试 / last-write-wins 消掉 stale 打回的延迟——那是静默选边（H3 / X-14）。

| 层 | 判定 | 现状 |
|---|---|---|
| Journal / Registry 写 | B：同步排队 + 原子替换，写盘后才返回 | 已落地（§5.6） |
| 编辑写 pin | B：head 不符即 `superseded` + 人工重载 | 已落地（v0.6.15） |
| 授权凭证 | A：`Grant.ExpiresAt` 过期 → `DenialExpired` | 已落地（capability grant 路径） |
| T3 发射 / L2 预授权 | A：无 `AuthConfirm` 即 L4 deny；但预授权无时效 | 部分：缺确认已 fail-closed，凭证无时效 |
| breaking 会话开关 | A：仅会话内存、不落盘 | 未落地显式时限 |
| UI / 外部响应 | A：服务端无 deadline，等待无上界 | 未落地 |

**时效已裁定（v0.6.20 用户裁定）：统一 5min**。A 类等待的上界只有一个值 **5 分钟**，覆盖人类确认、外部响应、凭证与授权时效、因果 pin、breaking 会话；**按层 / 按调用点分类配置一律不做**——分类必然产生「某类可以无限等待」的例外，等于从内部拆掉 A。要求：单一常量、单一来源；超界即缺省 `deny` / `superseded` / `no emission`；取不到时钟、取不到配置同样 fail-closed，绝不按无限等待处理。B 类内部确定性路径不套 5min，其延迟由写盘完成自然定界。

因果 pin 因此**带时效**：读时 pin 满 5min 即判 `superseded`，**绝不退回「未带 pin = 提交瞬间 head」的兼容语义**——否则 A 会抵消 B 的因果保护，A 写重新静默覆盖 B。实现时还须解决「未带 pin 的旧 API 默认视为有 pin」这一反向漏洞（约 10 处既有测试依赖该兼容语义），否则 fail-closed 只在 UI 路径成立。

**当前状态：口径已裁定，运行时未落地。** `Grant.ExpiresAt` 仍由调用方自定过期、T3 预授权 / breaking / UI / 外部响应无统一上界、pin 无时效；上表「现状」列不变。实现属独立解禁，不在本轮。

**翻转条件**：目标函数若改为吞吐 / 延迟优先（多租户、跨机、秒级 SLA），§5.6 的同步单写者不再成立，须**整体切换**为分区内单写者 + 全局 sequencer + 幂等键 + 逻辑时钟，并显式重新定义或放弃「记录序 ≡ 决策序 ≡ 回放序」。**局部异步化（仅把落盘 / T3 发射改 fire-and-forget）明确禁止**：拿不到吞吐收益，却先破坏全序。

### 5.8 校验的信息模型（#2 契约）

`Forward` / `Backward` **不是初始指令集**，而是**复现所需的必要信息**：`Change{Path, Before, After}` 是状态差分及其逆元（`Invert()` = 交换 Before/After），记录「这一帧让世界从哪个 blob 变成哪个 blob」，不是「请执行某条命令」。指令信息在**帧级**：`SnapshotRecord.Instruction` 为指令原文，纯文本、不可执行，供溯源「当时看见了什么」，与 `Forward` 列并列，**不属于列**。复现所需信息 = 帧 = `{Parent 链, Instruction, Forward, Backward, Files}`。历史文档中「forward 表 = 指令日志」的措辞作废。

**Verify = 帧信息自身的自洽检查，不是指令重现**。重现是**消费**这些信息的产物，不是**校验**它们的手段；校验不执行指令、不逐帧 Seek。`Rebuild()` 仅用必要信息恢复世界作交叉比对（§5.9），仍不执行指令。检查项（三次线性遍历、纯只读）：

| 检查 | 判据 | 失败码 |
|---|---|---|
| 链 | `frames[i].Parent == frames[i-1].ID` | `parent_break` |
| 帧承诺 | `ID == SnapshotID(Parent, Files)`（checkpoint 帧）或 `ID == DeltaID(Parent, Forward, Backward, Instruction)`（delta 帧） | `id_mismatch` |
| 逆元 | 两列等长且 `Backward[i][k] == Forward[i][k].Invert()` | `inverse_mismatch` |
| 前向信息 | `Forward[i].Before` 等于前一帧累积中该路径的 blob | `forward_before_mismatch` |
| 锚一致 | `Files != nil` 且 `i > 0` 的帧，其 `Files` 等于按 `Forward` 重建到该点的世界 | `anchor_mismatch` |
| checkpoint | `Files != nil` 的帧不得携带 `Forward` / `Backward`（否则重放静默丢弃） | `checkpoint_conflict` |
| 双向闭合 | 按 checkpoint 分段，各段从段末世界按 `Backward` 逆序回退，逐帧等于前向累积；段首即该 checkpoint 的 `Files` | `replay_divergence` |
| 重建 | `Rebuild()` 的世界等于运行时 `Projected()` | `rebuild_divergence` |
| 受保护路径 | `Forward` 命中 `CorePaths`（精确路径或目录前缀） | `core_code_changed` |

`Files != nil` 的 checkpoint **不是权威重置点**（v0.6.17 的该裁定作废，见 §5.9）：它是从 `Forward` 列重建出的世界快照，`applyFrame` 的换表只是 O(m) 实现优化，语义上必须等于累积结果。它同时是双向闭合的分段边界，故段内 `Backward` 必须能逆推回它。

复杂度：三次线性遍历（前向累积 + 分段逆向回退 + `Rebuild()` 独立重建）+ 逐帧 ID 重算与比对 = **O(n·m)**（n 帧、m 状态内文件数），对帧数线性；每帧 `copyFiles` 是 m 的代价。O(n²) 只在「把重现当查询、对每帧独立 `Seek(i)`」时出现，故 Verify **不得逐帧 Seek**、不得复用 `FrameFiles(index)`。不做实现 fingerprint、不新增落盘字段：`CorePaths` 只来自 `<root>/settings.json`（键 `core_paths` / `external_veto`），是校验输入而非 journal 字段；结果挂 State 面板，不写 journal。

**与读写因果正交**：本节检查帧记录的**结构自洽**，与 §5.6 的 model/human 简单因果冲突是两件事；前者只读、不产生写，后者管写路径的 pin 打回。

### 5.9 checkpoint 的致信与重建（v0.6.18 用户裁定）

**定位**：checkpoint 不是重放缓存，而是**信任锚**。用户裁定「checkpoint 需要致信和重建机制，防篡改的简单逻辑就是这个东西的意义」——把世界钉在一个可证明的全量状态上，并允许任何时刻从它恢复世界。**由此推翻 v0.6.17「checkpoint 是权威重置点、不要求等于前向累积」**：若 checkpoint 可凭空重置世界而该重置不记在任何 delta 里，它本身就是最省事的篡改入口，防篡改无从谈起。

| 层 | 机制 | 状态 | 能防 | 不能防 |
|---|---|---|---|---|
| 对象 | blob 内容寻址，`Store.Get` 校验 sha256 | 已有 | 改 blob 内容不改名 | 改「路径 → 合法 blob」的映射 |
| 帧 | `ID ≡ SnapshotID / DeltaID(内容, Parent)`，Verify 逐帧重算 | 已落地 | 单帧内容与承诺不符、局部篡改 | 同步重算链 |
| 锚 | `Files ≡` 按 `Forward` 重建的世界，ID 把全量状态钉成承诺 | 已落地 | 伪造 checkpoint、绕过 delta 直接改世界 | 同步重算 checkpoint 及其 ID |
| 重建 | `Journal.Rebuild()` 只用 `Files` + `Forward` 恢复世界，与 `Projected()` 交叉比对 | 已落地 | 绕过 journal 改投影态、实现分叉 | 链内任何一致改写 |

**致信** = 三条链内承诺叠加：帧承诺绑定「内容 ↔ ID」、parent 链绑定「帧不可跳过的序列」、checkpoint 绑定「整段重建结果 ↔ 一个 ID」。三者同族 sha256，**无秘密**。

**重建** = 消费最小必要信息（`Files` + `Forward`）恢复世界；它不读 `Backward` / `Instruction` / `ID`，是与自洽检查正交的第二条路径。重建纯只读、不写 journal、不自动修复投影态（H3 / X-14 不自行选边），检出分歧即报错交 human call。

**能力边界（必须明示）**：链内承诺只能检出「未同步重算」的改写。持有 journal 写权限者可同时改内容并重算该帧及后续全部 ID / Parent / checkpoint.Files，校验仍全绿；`TestVerifyCannotDetectFullChainRecompute` 是该边界的回归实证。要防到整体重算，必须有**链外信任根**——把 checkpoint ID 锚到 journal 之外、且不被同一写者改写的地方。候选 ②「独立 append-only anchor 文件」经 v0.6.30 实现、v0.6.31 **否决**（仅提高改写成本、不构成密码学信任根，属无用机械）；剩余钩子 ① human-confirm 锚 / ③ 外部签名 / WORM 仍待未来。**现状（v0.6.31）**：不新增落盘字段或文件，v0.6.19「不新增落盘字段」 restrain 维持。

**与 §5.7 的关系**：若未来引入链外锚（human-confirm 锚等），其等待受 A（超时默认无）约束；`Rebuild` 是纯只读确定性路径，不属 B 的写延迟范畴。v0.6.31 否决 anchor 文件方案后，当前无链外锚。

### 5.10 实现基线的稳定边界（v0.6.19 用户裁定）

用户裁定：致信机制要求**稳定的架构**——若被承诺的实现集合持续漂移，checkpoint 锚与链外信任根都失去可判对象。据此冻结上一代实现，划出单一活跃边界：

| 区 | 内容 | 性质 |
|---|---|---|
| 活跃主干 | `go/`（唯一二进制，stdlib only，内嵌 UI） | 唯一可改、参与构建与 `go test ./...` |
| 权威设计 | `docs/specs/registry-capability-design.md` | 设计只写一处；archive / research 文档均非权威 |
| 冻结区 | `archive/*.tar.gz`（4 块，清单见 `archive/MANIFEST.md`） | 上一代 Python kernel / 前端 / 桌面 / 实验脚本；**不参与构建、不可变、非设计依据** |
| 冻结历史 / 参考 | `docs/archive/`、`docs/research/`、`research/` | 冻结历史与被引用选型参考；`research/` 为外部下载码 |
| 缓存 | `.venv/`、依赖与各类 `__pycache__` | 已 ignore，不属架构 |

边界规则：① 冻结包一旦生成不再修改，变更只能新增块并追加 MANIFEST 行（含 SHA256）；② 取回包仅为查阅，取回物不得重新成为主干或权威；③ 主干外的代码不被 `Verify` / `Rebuild()` / journal 引用。

**与 §5.9 的关系**：链内承诺无秘密，防整体重算须有链外信任根（§9.2 P1，v0.6.31 已否决 anchor 文件方案）。信任根最终要钉的是「哪个实现产出了这个世界」；活跃边界收敛为单一 `go/` 后，可承诺集合稳定且可枚举。v0.6.19 的「不新增落盘字段」 restrain 维持——v0.6.31 否决 P1 后不新增落盘字段或文件；未来钩子为 human-confirm 锚 / 外部签名 / WORM（均不在当前实现）。

### 5.11 运行时安全基线（v0.6.25 安全 / 逻辑审计落地）

审计原则：**fail-closed 判定必须落在唯一写路径上，不能只靠 UI 前置**。本轮按「代码 / 测试 / 文档三方对账」推进：先写会失败的回归测试，再改代码，最后把口径写回本节；测试红了不先改测试让它变绿，而是先判定哪一方是权威。

| # | 缺陷 | 修复 | 契约 |
|---|---|---|---|
| S1 | `confirmRegister` 不校验 `auth_ref`，可绕过 `registerManifest` 的前置检查，直接注册无凭证 external T3 | `doRegister` 作为唯一写入口，在 `ValidateInheritance` 前 fail-closed：T3 + external 且凭证为空即拒绝 | 与 §4.4 一致；L0 天花板不能被 UI 流程绕过 |
| S2 | `decideEmission` 用精确 `== "external"`，UI 用 `EqualFold`；`EXTERNAL` / `" External "` 等变体跳过 L0 天花板，落到 `preauthorized` 直接放行 | 统一 `isExternalChannel`（trim + equal-fold）；注册时把 channel 规范化为 `external`；`decideEmission` 保留第二道 L0 检查 | breaking 仍可豁免 L0，其余不变量不动（§4.4.2） |
| S3 | `Store.Get(id)` 直接用 id 拼路径，非 blob id（含 `../`、NUL、大写 hex）会触碰文件系统 | `validBlobID` 要求 64 位小写 hex，非法 id 在**任何文件访问之前**返回 `ErrCorrupt` | 内容寻址对象的 id 是承诺的一部分，不接受任意字符串 |
| S4 | 状态改变的 POST 无跨站校验，浏览器可跨站开启 breaking / 注册 / 墓碑 | `guardStateChangingRequests`：POST / PUT / PATCH / DELETE 若带 `Origin` 且 scheme 或 host 与请求不一致 → 403 | 本地 127.0.0.1 也不能把副作用交给任意来源 |
| S5 | 表单 `ParseForm` 无上界，可提交巨型 body | 同一守卫对状态改变请求套 `http.MaxBytesReader`（64 KiB） | 同步前置，不引入等待，不属 §5.7 的 A 类 |

**测试基线（Go 原生组件，无第三方依赖）**：table-driven subtests、`net/http/httptest`、`t.TempDir()`、`testing.Fuzz`（新增 `FuzzStoreGetRejectsInvalidIDs`，连同既有 8 个 fuzz 目标各实跑 5–6s 全通过）、`-cover`、`-shuffle=on -count=3`、`go vet` / `gofmt`。`go.mod` 的 `go 1.22` → **`go 1.25`**，仅为启用官方 `testing/synctest`（确定性并发 bubble，验证单写者帧链与 `Verify` 自洽），替代本环境因 `CGO_ENABLED=0` / 无 gcc 不可用的 `-race`；工具链 Go 1.27.3、零第三方依赖，无功能风险。Fuzz 需把 `TMP` / `TEMP` 指向 `go/.fuzztmp/`（沙箱拒绝系统 Temp）。

**三方对账：过时测试清单（本轮未改，解禁时须同步改）**

| 测试 | 断言 | 与当前 spec 的关系 |
|---|---|---|
| `registry_skel_test.go` 的 `TestEmissionL0Ceiling...` / `TestEmissionBreakingLoosensL0` / `TestEmissionL1SettingsVetoOverridesL2`、`http_test.go` 的 L2 断言 | `Level ∈ {L0,L1,L2,breaking}` | §4.4.2 已把 `Level` 退役为 `rule_id`（**契约**），但运行时仍是线性 `decideEmission`（§4.4.2.1 已注明差距）。这些测试**正确反映运行时现状，不是 bug**；解禁 I3 时必须同时改代码 + 测试 + spec |
| `causal_test.go` 未带 pin 兼容用例 | 无 base 视为提交瞬间 head | 与 §5.7 / I2 裁定冲突（过期一律 `superseded`，绝不退回兼容语义）。运行时现状，I2 解禁时同步改 |
| `contract_test.go` 的 `Denial*` 5 类契约 | 5 种拒绝码 | 与 P2 ① 合并授权表冲突，属契约差距，P2 拍板后同步改 |
| `http_test.go` 既有 T3 用例 | 全部自带 `auth_ref` | 未覆盖绕过路径，本轮补 4 组凭证门控回归 |

**对账判定顺序**：测试红时 ① 代码是否违反当前 spec 口径 → 改代码；② 测试是否断言已废弃口径 → 改测试并同步文档；③ 文档是否滞后 → 改文档。本轮 5 个红项全部落在 ①，既有测试无一失败，因此不改既有断言，只补新契约与本节。

**审计发现但未修的逻辑差距（需拍板，不擅自改）**：`AuthConfirm == "per_emission"` 目前是 manifest 上的静态标记，`EmitTemplate` 每次读到的都是同一个值 → 注册一次后**每次发射都自动 permit**，与「L3 = 每次确认」语义不符。修复须为每次发射引入确认记录 / 时效 / `require_confirm`，会动 journal 契约与 `EmissionRecord`，属 I3（前置 P2，§9.2），本轮只记录不改。`breaking` 会话无显式时限、统一 5min 与 pin 时效未落地属 I1 / I2，不在此重复。

#### 5.11.1 变异测试（v0.6.26，定向 · 零依赖）

**mut 不是 Go 内置的**：Go 1.27.3 的 `go test` 无 `-mut`，`go tool` 列表无 mutator（`-mutexprofile` 与 mutation 无关）；`go-mutesting` / `gremlins` 均为第三方且本机未装。`.gitignore` 里的 `mutants/` / `.mutmut-cache` 是上一代 Python `mutmut` 残留，已随冻结区失效，对 `go/` 无意义。

**做法**：不引入依赖，直接用官方成熟组件 `go/ast` + `go/format` 解析并校验源码、精确锚点替换生成变异体，`os/exec` 在独立副本里跑 `go test`。关闭某检查统一用 `false && <原条件>`，保留变量引用以避免「编译失败被误判为杀死」；每个变异体先跑定向 `-run`，存活者再跑全量复核；报告记录 `killed_by`（具体 `--- FAIL` 测试名）与 AST 中 `false` 标识符增量，证明变异确实生效。工具源码在 `.tools/mut/main.go`（本机工具链，被 ignore、不入库、不参与构建），算子与结论**以本节为准**。

| 组 | 变异体 | 结果 |
|---|---|---|
| 安全防线 | S1–S8：凭证门控 / channel 判定 / blob id / 跨站 / body 上界 / breaking 逐字承诺 / L1 veto / append-only 撞名 | 8/8 KILLED |
| 因果 | C1 CAS stale 打回、C2 `Invert()` 不交换、C3 编辑不写墓碑 | 3/3 KILLED |
| 致信与重放 | T1–T8：帧承诺 / anchor / Rebuild 交叉比对 / 逆元 / parent / CorePaths / `Rebuilt` 标志 / 跳过交叉比对；R1 T3 条件化重放 | 9/9 KILLED |
| 阴性对照 | E0 `1<<16` → `65536`（等价字面量） | **SURVIVED**（证明工具不会见谁都报 KILLED） |
| 等价措辞 | E1 deny reason 文案改写 | **SURVIVED**（文案不属契约，有意不锁） |
| 边界盲点 | B1 允许 >64 位小写 hex、B2 目录前缀退化为裸字符串前缀 | 初跑 SURVIVED → 补测试后 **2/2 KILLED** |
| 能力边界 | A1 原子 rename 退化为原地写 | **SURVIVED**（登记，见下） |

合计 25 个变异体：22 个非等价语义变异全部被杀死，2 个等价 / 有意不锁存活，1 个能力边界存活。代表守卫：`TestConfirmPathCannotRegisterExternalWithoutCredential`、`TestCrossOriginPostIsRejected`、`TestStaleWriteIsRejected`、`TestVerifyFrameCommitment`、`TestRebuildMatchesProjectedState`、`TestRegistryBreakingRequiresVerbatimCommitment`、`TestT3ReplayScopeConditional`。

**三方对账结论**：B1 / B2 的代码本身正确（`len != 64`、目录边界 `TrimSuffix+"/"`），缺的是测试边界负例 → **只改测试**：`fuzz_test.go` 的 `TestStoreGetRejectsNonBlobIDs` 与 `FuzzStoreGetRejectsInvalidIDs` 增 `strings.Repeat("0", 65)` 种子；`invariant_test.go` 增 `TestProtectedPathRequiresDirectoryBoundary`（`gopher.md` / `goose/store.go` 不命中 `go`，`go/store.go` 对 `go`、`go/`、精确路径均命中）。补测后复跑 B1 / B2 由 SURVIVED 转 KILLED，闭环；既有断言无一改动。

**已知盲点 A1（不擅自补）**：`writeFileAtomic` 的 `os.Rename` 原子替换没有故障注入 / 崩溃一致性测试守卫，普通单测无法确定性区分「原子替换」与「先写临时文件再原地覆盖」；补 flaky 的并发观测测试与最小成本、低噪声的测试口径冲突。判定为**测试能力边界而非代码缺陷**：代码不动、不补 flaky 版，登记 §9.2 L6；要覆盖须先定故障注入方案。

#### 5.11.2 覆盖补齐（v0.6.27，只改测试）

用户「测试覆盖提升一下」：**不改 `go/` 产品代码、不改既有断言、不写空断言刷数字**。新增 `go/coverage_logic_test.go` / `go/coverage_http_test.go` 两个 table-driven 测试文件（零注释、零第三方依赖、统一 `TestCoverage*` 前缀便于定向跑），只补确定性可触发的分支。

| 补测面 | 覆盖的分支 |
|---|---|
| 注册表持久化 | `LoadUser` 缺文件 / 空文件 / 撞 pre / 同名重复 / 坏 JSON / 读失败；`SaveUser` 撞 pre 不落盘；pre∩user 冲突时 `Lookup` / `All` / `Filter` fail-closed |
| 决策与解析 | `decideEmission` 11 条分支（default deny / per_emission / channel 别名 / 空白凭证 / breaking / veto 优先）、`effectiveCapsIn` 5 条、`Tier.String` 默认值、`parseParams` / `parseCaps` / `validEditPath` |
| 世界与重放 | 目录世界（隐藏文件 / 子目录 / 8 键上限 / 超长 / NUL / stat 与 read 失败）、内存世界 Acquire、`reproduce()` 9 类分歧、`Report.Summary` / `diff` 错误边界 |
| 存储与 CLI | `OpenStore` 3 类坏状态、`index` / `scan` / `Append` 错误路径、原子写覆盖与 rename 失败、`loadSettings` 4 态、`readState` 正常与 3 类损坏、`runSmoke` 全闭环（捕获 stdout） |
| HTTP / handler | `writeError` 9 类错误码、Origin 守卫 8 类（含 TLS scheme / nil body / 4 种方法）、23 条 method guard、11 条畸形表单、注册表与 `doRegister` 各分支及失败路径、编辑重定向 / flash / blob 与 append 失败、brief / step / snapshot-file 边界、证据行时间窗与 8 行上限 |

**基线**：全量 `go test -cover` **70.2% → 92.5%**（`go tool cover -func` total 92.7%）；`go vet` / `gofmt` / `git diff --check` 干净，9 个 fuzz 目标各实跑 2s 全 PASS，`-shuffle=on -count=2` 307.9s 全绿。`main()` 是进程入口不测；smoke 与 `Append` / `writeFileAtomic` 的 Write / Sync / Close 错误分支需故障注入，与 L6 同类能力边界，不为凑数补 flaky 观测。

**本轮暴露的运行时差距（未改代码，登记 §9.2 E5）**：`tombstoneEntry` 与 `doRegister` 都是先改内存再 `SaveUser`，持久化失败时虽返回 `… failed to persist`，内存态已变、重启即丢失；`TestCoverageRegistryFailurePaths` / `TestCoverageDoRegisterBranches` 固化了该现状。是否改为「先落盘再提交」或失败回滚属独立解禁，本轮不擅改。

#### 5.11.3 对抗输入 + 压力负荷审计（v0.6.28）

用户「从攻击角度攻击代码，进行压力情况测试」「修复被发现的弱点，攻击并不是纯粹的攻击，而是各个情况的压力负荷」。口径：**对抗输入只是压力的一个切面**，其余切面是并发抢占、长链规模、体积边界、畸形盘文件、生命周期竞态；判定仍按 §5.11 三方对账（先写会失败的红测 → 判定代码 / 测试 / 文档哪一方权威 → 再改）。新增 `go/attack_test.go`（对抗 + 容错）与 `go/stress_test.go`（负荷 + 不变式），统一 `TestAttack*` / `TestStress*` 前缀便于定向与长跑；产品代码零注释、零第三方依赖。

**红测打穿的 5 处真实攻击面**（A1–A4 为代码缺陷，先红后绿已修；A5 曾归属 P1，v0.6.31 否决 anchor 方案后作为已知开放缺口登记，未来钩子见 §5.9 / §9.3 #13）：

| # | 攻击 / 负荷 | 后果 | 修复 |
|---|---|---|---|
| A1 | 恶意 `registry.json` 构造继承环或自引用（`LoadUser` 不校验继承图）→ `effectiveCapsIn` 无限递归 | 子进程实测 `fatal error: stack overflow`，**不可 recover 的进程级崩溃**；128 层深链亦无上界 | `effectiveCapsIn` 改迭代 + `seen` 去重 + `maxInheritanceDepth=32`；新增 `inheritanceChainError`，`ValidateInheritance` 在唯一注册入口 fail-closed 拒绝环 / 超深 / 断链 |
| A2 | `Store.Get` 已由 S3 加 `validBlobID`，但 `Has` 仍直接 `os.Stat(s.ObjectPath(id))` | 任意字符串（含 `../`、`\x00`、大写 hex、65 位）可触碰文件系统做存在性探测 | `Has` 复用同一 `validBlobID`，非法 id 在**任何文件访问之前**返回 false |
| A3 | world 目录放符号链接，`readTextFile` 用 `os.Stat` 跟随 | 读到 world 目录外文件 → 边界逃逸 / 信息泄露；目录条目则让整个 `Current()` 报错，单个畸形条目放大成全量失败 | `Keys()` 过滤 `ModeSymlink` + `worldKeyAllowed`（拒 `..` / 分隔符 / NUL / 隐藏）；`readTextFile` 改 `os.Lstat` + `Mode().IsRegular()`，非普通文件跳过而不 abort |
| A4 | `Close()` 二次调用 `close(s.quit)` panic；关闭后 `dispatchAt` 阻塞在 `cmd.done` | 生命周期竞态下 panic 或永久挂起；writer goroutine 未退出即返回，后台仍写盘（实测 `TempDir RemoveAll: directory is not empty`） | `sync.Once` 幂等；`dispatchAt` 三处 `select` 监听 `quit` 并返回 `errClosed`；`OpenServer` 用 `runWG` 托管 writer，`Close()` 等待其真正退出 |
| A5 | 同上族：被篡改 / 手工构造的 `registry.json` 注入 `AuthConfirm=preauthorized` 的 external 模板 | 可绕过注册确认流程取得预授权 external 发射 | **已知开放缺口（v0.6.31）**：曾属 §9.2 P1 链外信任根；v0.6.31 否决 anchor 文件方案（同盘同权限文件不构成密码学信任根，属无用机械）。当前为接受的风险项，防线退守**唯一写路径**（`TestAttackRegistrationPathCannotInjectUncredentialedExternal`：直接 POST `confirm` 亦无法绕过凭证门控）；未来钩子为 human-confirm 锚 / 外部签名 / WORM |

**三方对账的一处过时测试**：`coverage_logic_test.go` 的 `TestCoverageReadTextFileBranches` 断言「读目录必须 surfaced error」。该断言固化的是 v0.6.27 覆盖补齐时的实现细节，且与同函数「超长文件 / NUL 文件 → 跳过且不报错」自相矛盾；压力视角下单个非普通文件条目不应让整个世界读取失败。判定为**测试口径过时**（代码 §A3 修复为准），同步改断言为「跳过且不报错」并在此登记；既有断言除此之外无一改动。

**通过的压力切面（无需修代码，作为回归护栏）**：1200 帧长链的 `Verify` / `Seek` / `FrameFilesAll` / `Rebuild` 一致性；6 类畸形帧（parent / id / inverse 长度与内容 / before / CorePaths）均被 `Verify` 点名；32 路并发 CAS 恰好 1 胜 31 `superseded` 且只追加 1 帧；40 路注册表 COW 并发读写无丢失；同 id 24 路竞争仅 1 个赢家；64 KiB 表单精确边界（恰好 / +1 / 远超）；24 路并发 `SaveUser` 无截断且可回读；24 路并发 `Close` + `dispatch` 无 panic 无挂起；16×8 混合 HTTP 负载下 `Verify` / `Projected≡Rebuild` / 无 fork / 内存与盘一致；12×12 重复编辑帧链完整；1000 条批量注册表加载与持久化往返；畸形 journal 5 类（含 8 MiB 超长行）全 fail-closed；畸形 registry 6 类容错；manifest 字段 HTML 转义；70 KB 表单被 64 KiB 上界拒绝。

**基线**：全量 `go test -cover` 93.5%（`go tool cover -func` total 93.6%，v0.6.31 因否决并移除 `trust.go` 链外信任锚、去掉其 L6 写错分支，较 v0.6.30 的 92.8% 回升；`persistMu` 并发串行化修复保留）；`go vet` / `gofmt -l` / `git diff --check` 干净。长时脚本见 §9.2 E7。

**确定性覆盖率天花板（v0.6.29 判定）**：残余 sub-90% 全部属于「不可补」类别，非确定性可触发的分支已全部覆盖——① `main` 0%（进程入口，不可测）；② `smoke.go` 66–75%（冒烟 harness 自身，环境回退分支不可确定性触发，真实天花板）；③ L6 写盘 / fs 故障注入（按 §5.11 不补 flaky 测试）：`store.go` 的 `Append` 72.2% / `writeFileAtomic` 66.7% / `OpenStore` 87.5% / `OpenServer` 88.2%，以及 `record` 88.9% / `SeedDemo` 79.3% / `SeedDemoGrants` 87.5% / `runBaseline` 88.9% / `renderEditUndo` 88.2% / `renderEditCheckpoint` 85.7% 的写盘或 `Store.Put` 错误分支；④ `dispatchAt` 87.5% 的「关闭中」竞态分支（`<-s.quit` 在 send/receive 之间命中，属 race，不可确定性触发）；⑤ 三处冗余防御死代码（不可达，不强行覆盖）：`Emit` 430-432、`ValidateInheritance` 319-321（与 `inheritanceChainError` 293-296 同错误信息、先判，故不可达）、`readState` 的 `filepath.Glob` 错误分支（静态 pattern 永不为错）。

**soak-20261107-132942 复盘（40 全量轮，FULL=40/SHUFFLE=6/ATTACK=150/FUZZ=120s）**：轮次 1–35 全 PASS；轮次 36–38 报 `[build failed]`、39–40 报 `TestCoverageEditUndoCheckpointBranches` / `TestCoverageV1BacktestsHandler` 各 1 例失败。三方对账结论：**非产品缺陷**——该 soak 在本会话编辑 `coverage_extra_test.go` 期间并发启动，36–38 命中正在改写的编译中断态，39–40 命中尚未把「303→`ErrUseLastResponse` 不跟随重定向」「403→400」两处断言改定的旧态；冻结当前（已提交 `3d838ce`）后重跑 3 轮全量 + 攻击压力 + 9 路 fuzz 全绿。教训：**soak 必须跑在冻结 / 已提交态上，不可边改边跑**；长跑前先 `git commit` 或另开干净工作树。

---

## 6. ③ Contract versioning 规则 + 注册表版本语义

1. 每能力有 `contract_version`（semver），`id` 的 `@vN` == major。
2. **消费者 pin major**；上游升 minor/patch 自由，不破消费者。
3. major bump（破坏性）→ 发新 `id@v2` contract，旧由 shim 续命。
4. `host_imports` 集随契约演进，旧集 shim 保可用（dsh 问题②根本解）。
5. `signature` 覆盖 `(id, contract_version, store, canonical(body))`。
6. **漏升号 = 拒绝**；**两版本规则**（current+previous，更旧→superseded）。
7. **注册表版本语义**：pre-registry 随代码不可变；user-registry append-only；解析合并 `pre ∪ user`，同名冲突报错。**编辑/删除不改此条**：编辑=发新版本（`Supersedes` 指回旧 id），删除=置 `Tombstone` 软删标志，旧条目均保留落盘（§4.4.2.1）。

---

## 7. dsh 三问题 → 本规范映射

| dsh 问题 | 本规范的回答点 |
|---|---|
| ① 上游攻击 | T0/T1 不执行任意代码（T1=工程抽象基底，通用原语+类型+AOP，§5.2）；T2 沙箱（§5.3）；T3 宿主发射（§5.4） |
| ② 接口漂移 | contract versioning，钉契约而非实现，pin major + shim（§6） |
| ③ 生态幻象 | lingua franca + 标准原子库；user-registry 标"自维护 append"（§2.1）。且本规范**不 ship 具体 skill/automation**，避免重蹈 dsh"复制代码/不透明插件"的病理 |

---

## 8. 与既有代码的接缝

| 既有资产 | 在本规范中的角色 |
|---|---|
| `minimal-tools-contract.md` 的 `read/write/edit/bash/todo` | **T0** manifest（`impl.builtin`） |
| `.dsh/skills/*/SKILL.md` | 不应被"迁移为某个具体 skill 功能"；改为**在 T1 基底上由用户自行实现**的 T1 子组合（经 `ref` 引用），效应走 T3 |
| reassay diff-first journal + `Journal.Seek` | **T1 基底工作流 / T3 事件 / AOP 检查 的 source of truth**（§5.2/§5.4） |
| ROADMAP 单写者 actor（`Server.run`） | **执行引擎**（§5.5） |
| chord 不可变注册表 + 两版本 + 契约兼容 | 注册表存储与版本语义取法（§2 / §6） |

---

## 9. 设计状态与待办台账

本节是**唯一状态索引**：§9.1 已有设计地图、§9.2 当前待办、§9.3 已拍板决议存档。正文（§2–§6 / §10）只保留当前立场，不重复状态与进度；历次反转见 §11。状态口径：**已落地** = `go/` 有实现且有测试；**契约** = 口径已定、运行时未落地或部分落地；**待拍板** = 口径未定，禁止实现。

### 9.1 已有设计地图

| 主题 | 章节 | 状态 | 落点 / 差距 |
|---|---|---|---|
| 底层宪法 6 条 + pre ∪ user 两分 | §2 / §2.1 | 契约（部分落地） | `Registry` 不可变快照、撞名 fail-closed、`<root>/registry.json` 已落地；`signature` 校验、两版本规则、契约兼容判定未进运行时（→ I5） |
| 两条正交轴：T0–T3 × 功能平面 | §3 | 契约（部分落地） | manifest 与 T1 / T3 最小骨架已落地；T2 按裁定首版不含（→ L1） |
| T1 四原语 + 类型限制 + AOP 底座 | §4.2 / §5.2 | 契约（部分落地） | `RunComposite` 只跑 graph + 类型限制 + AOP deny；`Loops` / `Predicates` / `ref` 展开与逐帧 journal 未落地 |
| T0 / T2 / T3 schema 与执行 | §4.1 / §4.3 / §4.4 / §5.1 / §5.3 / §5.4 | 契约（部分落地） | T0 / T3 字段与发射记录已落地；T2 沙箱未实现（→ L1） |
| T3 事件 + 回溯范围条件化重放 | §4.4.1 / §5.4 | 已落地 | `Replay(events, scope)`：task 段不回放、nontask 段回放；`EmissionRecord` 无条件入 journal |
| 授权矩阵 / 触发统一 / 主体对称 | §4.4.2 | **契约（主要欠账）** | 运行时仍是线性 `decideEmission` + 单一 UI trigger + 三套授权系统；无 `Invocation` / `caps` / MCP adapter（→ P2 / P3、I3 / I4） |
| #1–#6 执行化落地 | §4.4.2.1 | 已落地 | 继承-cap / settings veto / breaking UI / emission journal / `Filter` / 编辑与墓碑 |
| base / template 推荐层 | §4.5 | 契约（非强制） | 按设计就不要求 shipped（→ L3） |
| 单写者 actor + 并发模型 + OCC | §5.5 / §5.6 | 已落地 | `cmdCh`、`atomic.Pointer`、`Registry.update`、CAS pin → `superseded` 409；读写因果仅覆盖 model / human 简单冲突 |
| A / B 方向权衡 + 统一 5min | §5.7 | 口径已裁定，部分未落地 | B 与 `Grant.ExpiresAt` 已落地；统一上界、pin 时效、breaking 显式时限未落地（→ I1 / I2） |
| 校验信息模型 + `Verify` + `CorePaths` | §5.8 | 已落地 | `Journal.Verify` 10 类失败码（v0.7 增 `frame_without_instruction`）+ State 面板；不重放、不执行指令 |
| checkpoint 致信与重建 | §5.9 | 链内已落地 / 链外待拍板（P1 已否决 v0.6.31） | `id_mismatch` / `anchor_mismatch` / 只读 `Rebuild()`；整体重算不可检出（→ P1） |
| 实现基线稳定边界 | §5.10 | 已落地（结构） | `go/` 唯一主干 + 4 块 `archive/*.tar.gz`；无运行时 fingerprint |
| 运行时安全基线 | §5.11 / §5.11.1 / §5.11.2 / §5.11.3 | 已落地 | 凭证门控 / channel 规范化 / blob id 校验 / 同源校验 / body 上界；含过时测试清单、三方对账判定、25 例定向变异、92.8% 覆盖补齐，以及 v0.6.28 对抗输入 + 压力负荷审计（5 处缺陷修复）、v0.6.29 确定性天花板判定、v0.6.30 并发持久化串行化修复（persistMu）、v0.6.31 否决并移除链外信任锚（P1） |
| contract versioning | §6 | 契约（部分落地） | 编辑发新版 / `Supersedes` / 墓碑已落地（§6.7）；pin major + shim、两版本规则、签名校验未落地（→ I5） |
| dsh 映射 / 既有资产接缝 | §7 / §8 | 说明性 | 无待办 |

### 9.1.1 代码模块清单（与 §9.1 主题对照，消除漂移）

§9.1 按主题列状态；下表把 `go/` 每个产品文件映射到其职责，确保权威索引覆盖全部代码（无孤儿文件、无未文档子系统）。标注「§9.1 已述」者即上表对应行；标注「此前未列入」者为 v0.6.29 reconcile 补登的真实子系统（先前 §9.1 只点名核心文件，导致代码长出子系统而 spec 滞后）；标注「v0.7」者为 2026-11-08 按 [`docs/refactor/2026-11-07-agent-runtime-v1.md`](../refactor/2026-11-07-agent-runtime-v1.md) 落地后补登。

现为 27 个产品文件（另 41 个 `*_test.go` 不列）。

| 文件 | 职责 | 状态 |
|---|---|---|
| registry_skel.go | 注册表 schema / 继承 / 重放 / Emit / #1–#6 | 已落地（§9.1 已述） |
| store.go | 存储 / Journal / Verify / 投影 / 重建 | 已落地（§9.1 已述） |
| kernel.go | ID 派生 / Tool 抽象 / Authorizer（现行线性三套之一）/ Event·Emitter | 已落地（§9.1 已述；矩阵待 P2/P3） |
| main.go | Server 装配 / runBacktest / record / readState / handler | 已落地（§9.1 已述） |
| registry_persist.go | seedPreRegistry / LoadUser / SaveUser（registry.json 原子替换） | 已落地（§2.1） |
| edit.go | 编辑 / 撤销 / checkpoint / dispatch（Server 方法） | 已落地（#1–#6） |
| ui.go | assay / step / state 视图渲染 | 已落地（§5.8 State 面板） |
| registry_ui.go | 注册 / 确认 / breaking / emit / tombstone handler + doRegister | 已落地（§4.4.2 / #1–#6） |
| backtest.go | **Backtest 引擎**：baseline/variant 双臂、divergence、report、PinnedInputs | 已落地（**§9.1 此前未列入**） |
| world.go | World 抽象（Store 之上的文件世界）+ SeedDemo / SeedDemoGrants | 已落地（**§9.1 此前未列入**） |
| variants.go | 内置工具变体注册表（read@v1·v2·v3）+ LookupVariant | 已落地（**§9.1 此前未列入**） |
| brief.go | brief / 会话视图 + compose / model（诚实 stub）handler | 已落地（**§9.1 此前未列入**） |
| stub.go | Stub 类型 + H5Redact（拒绝 redact 的诚实 stub） | 已落地（**§9.1 此前未列入**） |
| fixtures.go | UI 合成 fixture 数据集（仅布局，kernel 不记录） | 已落地（**§9.1 此前未列入**） |
| smoke.go | 闭环冒烟 harness（runSmoke / scratch / smokeSeeded / smokeWorldDrift） | 已落地（**§9.1 此前未列入**） |
| exec.go | 执行器：resolve → authorize → 记指令 → 记许可 → 执行 → 记帧 → 记结论；五态 `call` 记录 | 已落地（v0.7 §4） |
| command.go | 指令文本 → 调用的唯一解析器，外加唯一的门 `Admit`：前缀解析、引号/转义、`@key=value`、`@manifest=<id>`（选版本）、`bad_instruction`、`checkWorldPath`、`CommandHelp`（`/v1/commands` 的 GET 与 `help`） | 已落地（v0.7 §4.3；2026-11-08 加门、词表与版本选择） |
| replay.go | **反事实重放**：检查点 + 其后记录的指令 + 最多换一句，两臂各在临时 journal 上过门重跑，逐步比较世界，`reproduced` / `first_divergence` | 已落地（2026-11-08，`/v1/replay`） |
| broker.go | 投递状态（queued / in_flight / settled，由尝试链推导）、`Pending()`、死信 `Abandon`、`/v1/pending` | 已落地（v0.7 §4.5 子集） |
| version.go | 二进制身份：HLC 链接时间 + 自身 sha256 + 契约指纹（词表哈希），`-version` 与 `/v1/health` | 已落地（分发面） |
| retry.go | 失败分类（`Coded`）、指数退避 + equal jitter、永久码表 | 已落地（v0.7 §4.2） |
| hlc.go | 混合逻辑时钟：消息 id 的 `(l, c)`、定宽编码、从日志恢复 | 已落地（v0.7 §3.3） |
| cap_core.go | 能力闭表 / `Permission` / `Request` / `Job` / `Mutation` / 指令文法 / 逆元容器 | 已落地（v0.7 §5.3） |
| cap_observe.go | 4 个观察能力：`read`·`list_dir`·`stat_path`·`stat_blob` | 已落地（v0.7 §5.3） |
| cap_write.go | 5 个内容写能力：`write`·`write_blob`·`edit`·`insert`·`append` | 已落地（v0.7 §5.3） |
| cap_path.go | 4 个路径能力：`copy_path`·`move_path`·`delete_path`·`restore_path` | 已落地（v0.7 §5.3） |
| cap_edit.go | 编辑纯函数（三种形态）+ 换行规范化 | 已落地（v0.7 §5.3） |
| cap_transform.go | 3 个 read 臂的纯变换（AB 换臂用） | 已落地（v0.7 §5.3） |
| ~~trust.go~~ | 链外信任锚（P1，v0.6.30 曾新增） | **已移除（v0.6.31 否决 P1，见 §9.2 P1 / §9.3 #13）** |

### 9.2 当前待办台账

组：**P** 拍板阻塞（口径未定，禁止实现）· **I** 已裁定、待解禁实现 · **L** 明确延后（保持现状即可）· **E** 工程状态（非设计项）。

> **2026-11-08 范围收窄**：模型调用在外部；本规范里的 registry / 授权 / 执行记录仍有效，但「产品包含 agent runtime」不再作为内核实现目标。

> **2026-11-07 补充裁定（R1 / R2）**：用户裁定 ① registry 长期保留，定位为**工具注册**；② 产品承诺加入 **agent runtime**。据此，P2 / P3 的 **v0.7 子集**解禁：`Invocation` 契约、规则行 v1（`Level` → `rule_id`）、caps 逐跳自校验、执行记录（plan / decision / result）入 journal、registry 驱动工具解析。**仍未解禁**：完整授权矩阵的剩余项、MCP adapter、签名 / 两版本 shim、统一 5min 全量（I1）、pin 时效（I2）。实施范围、schema 与里程碑见 [`docs/refactor/2026-11-07-agent-runtime-v1.md`](../refactor/2026-11-07-agent-runtime-v1.md)；与本文冲突时，registry 语义以本文为准，执行记录 schema 以该重构文档为准。

| ID | 组 | 待办 | 状态 / 前置 | 落点 |
|---|---|---|---|---|
| P1 | **已否决（v0.6.31）** | 链外信任根 = 独立 append-only anchor 文件 | v0.6.30 曾落地为 `<state-root>/trust.anchor`（registry.json 哈希 + checkpoint ID，OpenServer 加载 fail-closed），闭合 v0.6.28 的 `registry.json` 注入缺口；用户 v0.6.31 裁定**否决**：同盘同权限文件只提高改写成本、不构成密码学信任根，属无用机械，按「不留无用机械」原则移除（`trust.go` / `trust_test.go` 删除，`store.go` / `main.go` / `registry_ui.go` 撤回信任接线，`persistMu` 并发修复保留）。v0.6.28 注入缺口回到开放（→ §5.11.3 A5）。未来钩子仍为 ① human-confirm 锚 / ② 外部签名 / ③ WORM | §5.9 / §5.11.3 A5 / §9.3 #13 |
| P2 | 拍板阻塞 | 授权矩阵落地范围 ①–④ | ① `kernel.Grant` 与 `AuthConfirm` 合并为一张带 TTL / 撤销 / 来源的授权表（动 `Denial*` 5 类契约测试）② `Level` 退役为 `rule_id`（动 `EmissionRecord` / UI 断言）③ waiver 是否仅限 L0 ④ `ExternalVeto` 升级为规则行 | §9.3 #14 |
| P3 | 拍板阻塞 | 触发统一 + 主体对称的实现机制 | **用户已明确「没想好」，只固化逻辑模式，勿催解禁**；`Invocation` 契约 + `caps` 逐跳自校验 + 工具与 HTTP 解耦 + MCP adapter，动 `doRegister` 签名与 UI handler | §4.4.2 / §9.3 #14 ⑤ |
| P4 | 拍板阻塞 | 保守策略的替换条件 | v0.6.23 已把「只有人类能扩权」降为可替换策略行，但**何时换 / 换成什么 / 由谁授权换**未定；当前默认 `require_confirm` 保持 | §4.4.2 |
| P5 | 拍板阻塞 | T3 两通道 tradeoff | external/local + sql 归 `fs_write` 是**默认值**，用户未参与裁定，可调整 | §9.3 #9 |
| I1 | 已裁定·待解禁 | 统一 5min 全量落地 | 口径已定、运行时未落地；单一常量覆盖人类确认 / 外部响应 / 凭证与授权 / pin / breaking 会话；超界或取不到时钟或配置一律 fail-closed；B 类不套 | §5.7 |
| I2 | 已裁定·待解禁 | pin 时效 + 收紧未带 pin 兼容语义 | 与 I1 同一解禁；过期一律 `superseded`，**绝不**退回「未带 pin = 提交瞬间 head」；约 10 处既有测试依赖该兼容语义须一并改，否则 fail-closed 只在 UI 路径成立 | §5.7 |
| I3 | 已裁定·待解禁 | 授权矩阵运行时落地 | 前置 P2；合并 `kernel.Grant` / `decideEmission` / `ValidateInheritance` 三套语义，`Level` → `Decision{effect, rule_id, reason, evidence}`，策略行须可枚举可回放 | §4.4.2 |
| I4 | 已裁定·待解禁 | 触发统一 / 主体对称代码落地 | 前置 P3；`Invocation` + adapter（UI / MCP / worker）+ `caps` 逐跳自校验 + `require_confirm` | §4.4.2 |
| I5 | 已裁定·待解禁 | contract versioning 运行时落地 | 本版整理补入：`signature` 覆盖 `canonical(body)` 的校验、pin major + shim、两版本规则（更旧 → `superseded`）、能力链静态解析校验 | §2 / §6 |
| L1 | 明确延后 | T2 WASM 沙箱 | 首版不含，仅在基底表达不了含状态逻辑时介入 | §4.3 / §9.3 #6 |
| L2 | 明确延后 | AOP 切面扩充 | 作用域 / 敏感路径 / 速率；首版仅 I/O 鉴权 | §4.2 / §9.3 #5 |
| L3 | 明确延后 | base / template 推荐层 | 非强制 shipped，按设计即不要求 | §4.5 / §9.3 #10 |
| L4 | 明确延后 | 附录 A first-party 效应逃生口 | 默认关闭 | 附录 A |
| L5 | 明确延后 | origin 真实性加固 | 真人 / 真实键盘 / 非 SSH；v0.6.4 裁定暂缓 | §4.4.2 |
| L6 | 明确延后 | 原子写故障注入 / 崩溃一致性测试 | v0.6.26 变异测试唯一存活的能力边界（A1）：普通单测无法确定性区分原子 `rename` 与原地覆盖，不补 flaky 并发观测；代码正确、保持现状，覆盖须先定故障注入方案 | §5.11.1 |
| E1 | 工程状态（已解决） | spec 改动已入库 | v0.6.21–v0.6.29 全部随 `c1e5547`…`d79ee6f` 提交推送，无遗留未入库 spec；本轮新增 §9.1.1 代码模块清单消除漂移 | — |
| E2 | 工程状态 | 构建 / 测试环境约束 | `go test -race` 不可用（CGO_ENABLED=0、无 gcc），并发靠压力测试 + 逻辑推导；构建需 `GOFLAGS=-buildvcs=false`（沙箱拒绝 git.exe 致 VCS stamping 失败） | — |
| E3 | 工程状态 | 历史文档口径滞后 | `ROADMAP.md`（checkpoint = 缓存不是事实 / 注册 = human-call）为旧口径，属冻结历史不动；`README.md` 旧句本版已同步；spec 为唯一权威 | §5.10 |
| E4 | 工程状态 | 冻结归档的历史链接 | docs 历史文档里指向 `src/` `web/` `tests/` 的相对链接已断，取回对应 `archive/*.tar.gz` 即恢复 | §5.10 |
| E5 | 工程状态 | 持久化失败时内存与盘不一致 | v0.6.27 覆盖测试暴露：`tombstoneEntry` / `doRegister` 先 commit 内存再 `SaveUser`，失败时虽返回 `… failed to persist`，内存态已变、重启丢失；测试固化现状，代码未改。是否改为「先落盘再提交」或失败回滚属独立解禁 | §5.11.2 |
| E6 | 工程状态 | 覆盖率产物 | `go/coverprofile.out` 为本地 `-coverprofile` 产物，已加入 `.gitignore`，不入库 | — |
| E7 | 工程状态 | 长时压力脚本 | `.tools/soak.sh`：本地长跑编排（重复全量 / 乱序 / 攻击压力 / fuzz / vet），被 ignore、不入库、不改主干；跑法与结论见 §5.11.3 | §5.11.3 |
| E8 | 工程状态（已修复） | 并发注册持久化丢条目 | `SaveUser` 锁内捕获状态指针、锁外写盘，并发 `Commit` 替换指针致写盘内容陈旧、偶发丢条目；`doRegister` / `tombstoneEntry` 加 `persistMu` 把 `Commit`+`SaveUser` 串行化修复（v0.6.30；v0.6.31 移除信任锚后 persistMu 保留） | — |

**依赖与可独立项**：`P2 → I3`、`P3 → I4`；I1 / I2 与 P 组正交，可单独解禁；I5 独立；P1 已否决（v0.6.31），不涉及其余项。L / E 组不进入实现排期。**I2 / P2 / I3 解禁时须同步改「断言运行时旧形态」的测试，清单与判定顺序见 §5.11**——不得只改代码让测试变绿。

### 9.3 已拍板决议存档

下表为 v0.6 起的决议存档，**编号稳定，正文引用不断链**；当前行动状态一律以 §9.2 为准，本表不再标注进度。除标注"默认"者，均已拍板。

| # | 原问题 | v0.6 决议 |
|---|---|---|
| 1 | 基底原语精确语法（loop） | **loop = for 类型**：for-each / 索引 for / range，带显式界（collection 或 count），语义对齐 Go/Rust 的 `for`；非 `while-true`。每轮一帧可重放（§4.2 / §5.2） |
| 2 | automation 触发器模型 | **放开**：触发器可任意复杂（event 监听 / 文件监听 / schedule / 自定义）；硬约束 = 触发流必须走 actor 并入 journal，**绝不污染历史可复现数据**（§4.2 / §5.5） |
| 3 | asset（system_prompt）注册 | 采用 `kind:"asset"` 独立条目（数据资产），版本随引用它的 workflow 走；注入经 `asset` 节点引用（§4.2 已含） |
| 4 | ref 子组合 contract 边界 | subsystem / skill 合并为单一"可复用 T1 组合"，靠 contract（`id@vN`）区分对外暴露，无额外层级 |
| 5 | AOP 切面清单 | **首版仅 I/O 鉴权**（`auth_ref` / 权限判定）；作用域 / 敏感路径 / 速率留待后续，不影响基底 |
| 6 | T2 是否首版需要 | **否**。首版只 T0 + T1(基底) + T3；T2 延后至确遇基底表达不了的含状态逻辑 |
| 7 | cost 不进契约 | 维持：trace 服务逻辑回放非 cost 归因；成本另立非契约指标 |
| 8 | 注册表存储格式 | **修正（v0.6.24）**：user manifests 落 `<state-root>/registry.json`，纯 JSON 数组、稳定 ID 排序 + 原子替换；pre 项随代码 seed、不落盘；`LoadUser` 跳过撞 pre / 同名项，绝不静默替换。`format.json` + `journal.jsonl` 属 journal 存储，与注册表无关（原行把两者混为一谈，与 §5.6 落盘及 `go/main.go` 实现不符） |
| 9 | **T3 两通道（用户未裁 tradeoff）** | **默认**：external/local 二分 + sql 归入 `fs_write`（依据「sqlite 即文件」）；用户未参与 tradeoff 裁定，采用默认，后续可调整 |
| 10 | **template / base 规范性抽象** | 允许少量 base/template 作为**推荐模式层**（非强制 shipped 功能）；template 仍是 T1 基底声明实例，经 `ref` 引用，不引入新原语、不破坏可重放（§4.5） |
| 11 | **权限是否按 user 绑定/隔离** | **已裁定（v0.6.5 / 方向修正 v0.6.7）**："user"=线程执行上下文（母线程/子线程），非登录人/本机全局。不变量（严格继承）：**权限规范不可能授予子线程高于母线程自身权限的权限**（子 ≤ 父，沿母→子单调收窄），由**谓词层（类型限制+AOP 门控）**在 capability 边界强制，故与谓词耦合。授权/升级范围绝不可沿母→子上浮。**动机补充（v0.6.23 用户）**：当初设 `user_id` 是因为**权限系统需要被传递到工具**，让每跳执行单元在自身谓词边界自校验；它是权限 spec 的载荷句柄，不是身份标识，也不构成中心式传播引擎。主体对称（§4.4.2）由此成立 |
| 12 | **并发方向权衡（超时 / 延迟 / 吞吐）** | **已裁定（v0.6.16）**：并发无免费解，目标函数固定为 L0 回溯完整性 ≡ replay 确定性 > 延迟 > 吞吐；A 超时默认无（超界判「没有」，未响应≠同意）+ B 延迟换正确性（内部确定性路径宁慢不丢全序）。禁止 actor 内等待人类、禁止局部异步化；目标函数翻转须整体切换架构。**数值补充（v0.6.20）**：A 类上界统一 5min、单一常量不分类配置，pin 过期判 `superseded`；口径已裁定、运行时未落地（→ §9.2 I1 / I2）。边界与翻转条件见 §5.7 |
| 13 | **链外信任根（防整体重算）** | **已否决（v0.6.31）**：v0.6.30 曾选定「独立 append-only anchor 文件」并实现为 `<state-root>/trust.anchor`（registry.json 哈希 + checkpoint ID，OpenServer 加载 fail-closed，闭合 v0.6.28 之 `registry.json` 注入缺口）。用户 v0.6.31 裁定否决：同盘同权限文件只提高改写成本、不构成密码学信任根，属无用机械，按「不留无用机械」原则移除（代码 `trust.go` / `trust_test.go` 删除，接线自 `store.go` / `main.go` / `registry_ui.go` 撤回，`persistMu` 并发修复保留）。v0.6.19「不新增落盘字段」 restrain 维持；未来钩子仍为 ① human-confirm 锚 / ② 外部签名 / ③ WORM |
| 14 | **授权矩阵落地范围** | **待拍板（v0.6.21）**：① `kernel.Grant` 与 `Manifest.AuthConfirm` 是否合并为一张带 TTL / 撤销 / `human_call` 来源的授权表（合并会动 `Denial*` 5 类契约测试）② `Level` 是否退役为 `rule_id`（影响 `EmissionRecord` / UI 断言）③ waiver 是否仅限 L0 ④ `ExternalVeto` 是否从模板 ID 列表升级为规则行；⑤ **是否解禁触发统一的代码落地**：`Invocation` 契约 + 注册工具与 HTTP 解耦 + MCP adapter（会动 `doRegister` 签名及 UI handler）。口径已定（v0.6.22 / v0.6.23）：**一个注册工具、多个 trigger（UI / MCP / worker 只是 transport）**；**human/model 主体对称**；**「只有人类能扩权」是可替换的保守策略行，非 Invariant**；借矩阵结构、授权代数与「授权规则与主体类别解耦」，不借的是「grant 为可事后改写的游离元数据」（本系统须与 effect 同序入 journal）。**用户明确：实现机制尚未想好，本轮只固化逻辑模式，不预设机制、不写运行时代码**；矩阵、触发统一、主体对称均为契约（→ §9.2 P2 / P3） |
| 15 | **registry 定位与 agent runtime** | **已裁定（2026-11-07）**：① registry 不是可选清单，是**工具注册**，长期保留并接管执行解析；② 产品承诺加入 **agent runtime**（2026-11-08 收窄：模型调用在外部，见 §9.2 顶部）。据此解禁 P2 / P3 的 v0.7 子集（见 §9.2 顶部补充裁定），完整矩阵、MCP、签名、I1 / I2 仍待办。实施依据：[`docs/refactor/2026-11-07-agent-runtime-v1.md`](../refactor/2026-11-07-agent-runtime-v1.md) |

---

## 10. 设计取舍记录

- **T1 = 工程抽象基底，非具体抽象名录（v0.5 核心）**：用户明确"并不是真实的 skill 或者这类，而是能够实现即可，我本来对于这些抽象的实践方式不满意。我只需要的是，能够用工程抽象实现而已。"故 T1 交付通用原语（组合/条件/有界迭代/引用子组合）+ 类型限制 + AOP 门控 + 重放；skill/loop/automation/subsystem/system_prompt 是**在此基底上可被实现的模式**（试金石），而非本规范 shipped 的功能。这规避了 dsh 病理——现有工具正是把这些抽象做成"复制代码/不透明插件"才引发三问题。
- **类型限制 + AOP 为安全底座（v0.3 延续）**：基底之下，连线与 `type_guard` 受类型系统约束；`read`/`write` 由 AOP 切面门控（非硬禁止）。二者是基底的安全层。
- **最小子集 = 已注册能力 + 通用原语**：T1 词汇只有注册表 T0 原子、已注册 T1 子组合、四类原语，无更低层编程原语——"最小子集"与"复杂语言"在此统一。
- **反对"全禁组合"**：若禁止组合，高阶能力只能自己写代码 → 承担讨厌的维护成本。故组合必须存在，但表达为基底（结构化声明）而非通用代码。
- **T3 = 事件模板（v0.2）**：效应发射用声明式模板 + 宿主执行引擎，保可回溯性；全代码逃逸默认不存在，仅留极薄 first-party 逃生口（附录 A）。
- **两条正交轴（v0.2）**：T0–T3 = 信任/执行层；context compiler / model server / inference = 功能平面。
- **注册表两分（v0.2）**：不可改写预注册表 + append-only 用户注册表。
- **T0/T1/T3 开放注册、T2 受限**：信任梯度越大门槛越高，把"执行别人代码"风险压到最小且可审计。
- **v0.6 收敛（用户 6 条反馈）**：① loop 改用 for 类型（对齐 Go/Rust，非 while-true）② automation 触发器放开（event/文件监听/任意复杂），硬约束"绝不污染历史可复现数据" ③ AOP 首版仅 I/O 鉴权 ④ T2 首版不含 ⑤ 允许 base/template 作为推荐性规范抽象（非 shipped 功能，仍是 T1 基底实例）⑥ T3 两通道采用默认（external/local + sql 归 fs_write）。
- **v0.6.1 T3 强化**：① T3 效应与 event 同机制记录（journal 一类 event，重放复用 event 语义，external dry-run）② 权限系统重点关照 external 效应——用户显式注册凭证（auth_ref 指向 user-registry，禁静默注入）+ 发射前用户确认（或显式预授权记录为确认 event，范围不静默扩大），未注册/未确认拒发记 deny 事件。
- **核心信条：谓词连携 + 执行单元自包含（v0.6.6 用户裁定；方向修正 v0.6.7）**：真正的关键不是权限等级表，而是**谓词层如何把每个执行单元连携起来**，且**每个执行单元内部逻辑自包含**。含义：① 执行单元（T0/T1/T3 节点）的边界由谓词界定——其 I/O、依赖、效应全部经类型限制 + AOP 读写门控在 capability 边界声明与强制，内部逻辑不外泄、不隐式越界；② 单元之间**仅靠谓词连携**（type_guard / ref / contract），不靠共享可变状态或隐式上下文串接；③ 由此，**权限单调收窄是继承模型 + 谓词边界门控的结构性结果，而非另立一套权限传播引擎**：在严格继承型线程中，permission spec 在语法 / 语义上无法表达一笔超过授予者（母线程）自身权威的授权（子 ≤ 父），父若想让子越权，必先突破某个子单元的谓词边界，而该边界由 AOP 门控 fail-closed 拦下。权限等级（L0–L4 / breaking）是这套基础的**可观测呈现**，谓词 + 自包含才是地基。**v0.6.23 补**：权限 spec 作为 Invocation 载荷沿调用链传递（**是数据，不是引擎**），每跳工具边界自校验；`user_id` 即该载荷的句柄。
- **并发目标函数（v0.6.16 用户裁定）**：并发本质是 trade-off，故 §5.6 的同步单写者不写成教条。两条方向原则固定：**时间超过上限就默认没有**（A，管不确定等待）+ **以延迟增加改进正确性**（B，管确定性写）；代价分别为「慢用户被拒」与「吞吐 + 人工重试」，均接受，因 cost 非目标。边界、按层现状与翻转条件见 §5.7。
- **读写因果的适用范围（v0.6.17 用户裁定）**：之前的读写因果**只基于 model/human 的简单因果冲突**（同链、双本地写者、判据 = 读时 head ≠ 提交时 head）；不覆盖跨分区、外部副作用、逻辑时钟、多副本、指令级因果与帧结构自洽。详见 §5.6。
- **校验的信息模型（v0.6.17 用户裁定）**：forward / backward 不是初始指令集，而是复现所需的必要信息；指令信息在帧级（`Instruction`）不在列级。Verify 检查帧信息自洽，不重放、不执行指令——重现是消费信息的产物，不是校验手段。详见 §5.8。
- **checkpoint = 防篡改锚（v0.6.18 用户裁定；推翻 v0.6.17）**：用户明确「checkpoint 需要致信和重建机制，防篡改的简单逻辑就是这个东西的意义」。据此 checkpoint 不再是可凭空重置世界的权威点：其 `Files` 必须等于按 `Forward` 重建的世界，每帧 `ID` 必须等于内容承诺，`Rebuild()` 提供与自洽检查正交的第二条路径。链内承诺的能力上限由 `TestVerifyCannotDetectFullChainRecompute` 固定，链外信任根（anchor 文件方案）v0.6.31 已否决，剩余钩子待未来。详见 §5.9。
- **稳定架构 / 冻结旧代码（v0.6.19 用户裁定）**：致信机制要求稳定的实现基线，故把 `go/` 之前的上一代实现按块打包冻结到 `archive/`（python-kernel / web-prototype / desktop-prototype / dev-scripts），原目录移走，主干只留 `go/` + 权威 spec。冻结包不可变、不参与构建、非设计依据；这是为链外信任根准备可枚举的承诺对象，**不是**运行时实现 fingerprint。详见 §5.10。
- **统一时效 5min（v0.6.20 用户裁定）**：A 类不确定等待的上界只设一个值 5 分钟，不按层分类配置，避免「某类可无限等待」的例外从内部拆掉超时默认无；pin 同享该时效且过期一律 `superseded`，不降级为未带 pin 兼容语义。B 类确定性写路径不受此时限约束。口径已裁定，运行时未落地。详见 §5.7。
- **触发统一：一个工具、多个 trigger（v0.6.22 用户裁定，修正 v0.6.21 的表述）**：用户「我不是统一了吗，UI 应该本质是对于注册工具的 trigger，model 也是，只不过一个是 UI，一个是 MCP」。据此把「UI = 权限增长唯一入口」从**结构性特权入口**降为 `Invocation.origin` 上的一个取值：UI / MCP / worker 归一为同一个注册工具的同一种调用，差别只在 transport；`human_call` 不是主体类别、不是独立授权系统。统一的是工具与调用契约，**不是权限结果**——「无人在环只减不增」保留，改写成一条 `require_confirm` 规则：model 可请求、只有 human 可授予，二者共用同一全序与同一 pin。此前 §5.6「后台不得注册」的入口禁令同步改为规则限定。**v0.6.23 再降级**：该规则本身也是可替换保守策略，且 human/model 主体对称，禁止把主体类别写成机制性歧视。详见 §4.4.2。
- **权限不是等级而是矩阵（v0.6.21 方向反转）**：用户指出「这些是数据库都有过的设计」。据此把 L0–L4 线性链重写为授权矩阵（principal × object × action × predicate → rule）：Grant / Veto / Invariant / Default 四类，`DENY` 覆盖 `GRANT`、role hierarchy ≈ child ≤ parent、RLS ≈ AOP 谓词、TTL grant ≈ 5min、revoke cascade ≈ 只减不增。**借结构，不借 grant 的本体论地位（v0.6.23 修正）**：DB 的授权规则与主体类别解耦正是要借的性质；不可借的只是「grant 为可事后改写、不参与业务 replay 的游离元数据」——本系统 grant 须与 effect 同序入 journal、随调用链传到工具、不得 grant 掉 L0。v0.6.21 原写「不借 DBA 权威模型 / grant 必须 human_call」已改判：后者降级为可替换保守策略。L0 是 Biba 式不变量而非一档权限。详见 §4.4.2。
- **主体对称 + 权限传递 + 保守策略可替换（v0.6.23 用户裁定）**：用户「之前设置 user_id 就是因为权限系统需要被传递到工具，并且 human/model 不太应该有歧视，只有人类能扩权只是我的保守模式，矩阵和数据库也是为了如此；我没有具体想好实现机制，但逻辑上是这个模式」。据此确立三层：① `user_id` 是**权限 spec 沿调用链传递到工具的载荷句柄**，非身份标识、非中心式传播引擎；每跳工具在自身谓词边界自校验，判定只依赖 spec 是否覆盖 `(object, action)`，不依赖主体类别；② `actor ∈ {human, model}` **对称**，机制层动作集合相同，差别只来自策略行命中；③ 「只有人类能扩权 / 无人在环只减不增」从 Invariant **降级为可替换策略行**（默认生效），换策略不动矩阵结构与 journal 全序。不可替换的只有影响 replay 确定性的项（L0 / child ≤ parent / pin / grant 同序入 journal）。**实现机制用户未定，只固化逻辑模式**。详见 §4.4.2 / §9 #11 / §9 #14。

---

## 11. 修订记录

| 版本 | 反转点 | 立场变化 | 落点 |
|---|---|---|---|
| v0.2 | ① 谓词子集语言 | v0.1 反对 → 改"可接受，硬约束=沙箱+可回溯" | §4.2 |
| v0.2 | ② 正交轴 | T0–T3 与功能平面澄清为正交 | §3 |
| v0.2 | ③ T3=事件模板 | "全代码逃逸" → "事件模板"两通道 | §4.4 |
| v0.2 | ④ 注册表两分 | 单表 → 不可改写 pre + append-only user | §2.1 |
| v0.3 | T1 有限谓词 | "沙箱子集语言" → "类型限制 + AOP，非语言" | §4.2 / §5.2 |
| v0.4 | T1 = CCL | v0.3 过简 → 真实工作流需更复杂语言；T1=以安全抽象为动词的结构化语言 | §3.1 / §4.2 |
| **v0.5** | **T1 = 工程抽象基底** | **v0.4 的"以 skill/loop/... 为具体动词"过实 → 这些是被实现的模式而非 shipped 功能；T1=通用原语(组合/条件/有界迭代/ref)+类型+AOP 的基底，用户自行实现所需模式** | **§1 / §3.1 / §4.2 / §5.2 / §8 / §10 / §11** |
| v0.6 | 6 条反馈收敛未决项 | loop=for 类型（非 while）；automation 触发器放开+历史可复现硬约束；AOP 首版仅 I/O 鉴权；T2 首版不含；新增 base/template 规范性抽象；T3 两通道取默认 | §4.2 / §4.3 / §4.4 / §4.5 / §5.2 / §5.5 / §9 / §10 |
| v0.6.1 | T3 强化 | T3 效应与 event 同记录（external dry-run）；权限重点关照 external，用户注册+确认凭证，禁静默代发 | §4.4 / §5.4 / §10 |
| v0.6.2 | 权限等级裁定 | 权限非扁平三选一，而是等级制：L0 回溯完整性(天花板) > L1 设置更高权限 > L2 always allow(受①②约束) > L3 allow once > L4 deny；breaking/开发者模式(回溯非完整性)为独立轴、settings 开关、默认关 | §4.4.2 |
| v0.6.3 | breaking = 完整授权 | 升级非点击切换，需手动键入短语、不持久、记审计；权限绑定列未决 | §4.4.2 / §9 |
| v0.6.4 | breaking = 线上考试式承诺 | 改为逐字键入承诺；真人/键盘/非 SSH 加固暂缓 | §4.4.2 |
| v0.6.5 | 权限绑定线程上下文 | user=线程上下文；此处误写「母 ≤ 子」，由 v0.6.7 推翻 | §4.4.2 |
| v0.6.6 | 谓词连携 + 单元自包含 | 关键在 capability 边界谓词，等级表仅呈现 | §10 |
| v0.6.7 | 方向修正：子 ≤ 父 | 继承模型的结构属性，非运行时算出；v0.6.5 作废 | §4.4.2 |
| v0.6.8 | 新模式为权威线路 | 用户确认「子 ≤ 父」为唯一线路 | §4.4.2 |
| v0.6.9 | 时间单调性 | 方向修正：人在环是权限增长唯一来源；无人在环只减不增 | §4.4.2 |
| v0.6.10 | UI = human call | 人在环判据 ≡ 是否经过 UI，无需 mode 标志 | §4.4.2 |
| v0.6.11 | 继承收窄执行化 | `InheritsFrom` / `Caps` + 注册期 `ValidateInheritance` fail-closed（child.Caps ⊆ parent.effectiveCaps） | §4.4.2.1 |
| v0.6.12 | #2 / #3 / #4 落地 | L1 `Settings.ExternalVeto` 先于 L2 否决；breaking 真实 UI（仅会话内存）；T3 授权 / 发射记 `ConfirmRecord` / `EmissionRecord` | §4.4.2.1 |
| v0.6.13 | #5 / #6 落地 | `Filter` + 编辑发新版本 `Supersedes` + 墓碑软删，旧条目保留落盘 | §4.4.2.1 / §6.7 |
| v0.6.14 | 并发模型收敛 + 精简 | **架构判定：保持同步单写者，不采用异步 / 多服务**（§5.6）。实现：Registry 改不可变快照 + 单写者 `update`（读无锁、一次决策一快照）、`Breaking` 改 `atomic.Bool`、World.Files 加 RWMutex、`registry.json` 稳定排序 + 原子替换；合并审计函数、压缩 UI 文案与文档。代码零注释 | §5.6 |
| v0.6.15 | 因果管理：读时 pin / stale 打回 | 落地 H3：编辑写带 `base`（读时 `latest.ID`），`appendEditFrame` 在 actor 内比对 head，不等即 `errSuperseded`（HTTP 409）；UI hidden pin + `hx-swap-oob` 每次成功后刷新，stale 在编辑区上方提示重载重试；未带 pin 的旧 API 兼容为提交瞬间 head。新增 6 个单测 / HTTP 契约测试，全量回归全绿 | §5.6 |
| v0.6.16 | 并发方向权衡明确化 | 用户裁定「并发本质 trade off」：新增 §5.7，明确目标函数（L0 回溯完整性 ≡ replay 确定性 > 延迟 > 吞吐）、A 超时默认无 / B 延迟换正确性、四条禁止交叉边界、按层落地状态与**翻转条件**（目标函数改吞吐优先须整体切换，禁止局部异步化）；§5.6 的「拒绝异步」改注为以此目标函数为前提。纯文档，未改产品代码 | §5.7 / §9 #12 / §10 |
| v0.6.17 | 校验信息模型 + 因果范围收窄 + #2 落地 | 用户确认口径并解禁：新增 §5.8——forward/backward = 复现所需必要信息（非初始指令集），指令信息在帧级；Verify = 帧信息自洽检查，不重放不执行指令，线性遍历 O(n·m)，`CorePaths` 仅来自 settings.json、结果挂 State 面板、不写 journal。§5.6 追加适用范围：读写因果**仅** model/human 简单因果冲突，列明不覆盖项 | §5.6 / §5.8 / §10 |
| v0.6.18 | checkpoint 致信与重建 | 用户裁定 checkpoint 的意义 = 防篡改锚，**推翻 v0.6.17「权威重置点」**：Verify 增 `id_mismatch`（逐帧重算内容承诺）/ `anchor_mismatch`（checkpoint.Files ≡ 重建世界）/ `rebuild_divergence`（独立重建 ≡ 投影态）；新增只读 `Journal.Rebuild()`；State 面板显示锚数与重建检查，checkpoint UI 文案改 trust anchor。明确链内哈希无秘密、整体重算不可检出，链外信任根待拍板。全量回归全绿 | §5.8 / §5.9 / §9 #13 / §10 |
| v0.6.19 | 实现基线的稳定边界 | 用户裁定「致信导致需要稳定架构，旧代码分块打包储存」：新增 §5.10，划出活跃主干（`go/`）/ 权威设计（spec）/ 冻结区（`archive/*.tar.gz`）/ 冻结历史 / 缓存五区；4 个不可变分块包（含 SHA256 与取回方式，见 `archive/MANIFEST.md`），原 `src/` `tests/` `web/` `desktop/` `scripts/` 与 Python 配置移走；README / .gitignore 同步。纯结构整理，未改 `go/` 产品代码 | §5.10 / §10 |
| v0.6.20 | 时效统一 5min | 用户裁定「时效目前设置是统一的 5min」：§5.7 待拍板项收口——A 类等待统一 5min、单一常量、不做分类配置，超界 / 取不到时钟或配置一律 fail-closed；因果 pin 带同一时效，过期判 `superseded`，绝不退回未带 pin 兼容语义；B 类确定性写路径不套该时限。口径已裁定、运行时未落地，实现属独立解禁。纯文档 | §5.7 / §9 #12 / §10 |
| v0.6.21 | 权限模型方向反转：等级制 → 授权矩阵 | 用户「设置更合理的权限矩阵；这些是数据库都有过的设计吧」：§4.4.2 整节重写——诊断 L0–L4 实为优先级链且 `Level` 不参与计算、三套授权系统（`kernel.Grant` / `decideEmission` / `ValidateInheritance`）互不联通；改为六维矩阵 + Grant/Veto/Invariant/Default 四类规则 + 合取判定代数 + `rule_id` 决策记录；既有裁定（child ≤ parent / human call / 单调 / breaking / 5min）逐条映射不丢；明确借 DB 结构不借 DBA 权威模型（该句由 v0.6.23 改判）。新增 §9 #14 待拍板 4 项。纯文档，运行时未落地 | §4.4.2 / §9 #14 / §10 |
| v0.6.22 | 触发统一：一个注册工具、多个 trigger | 用户纠正「我不是统一了吗，UI 应该本质是对于注册工具的 trigger，model 也是，只不过一个是 UI，一个是 MCP」：§4.4.2 重写开头为 `Invocation{origin, actor, ...}` 统一调用契约 + trigger 表；`human_call` 从「特权入口」降为 principal 维取值，「无人在环只减不增」从入口禁令降为 `require_confirm` 规则（model 可请求、human 授予、共用全序与 pin）；principal / action 维、Grant 写入约束、breaking、既有裁定映射、决策记录同步；§5.6 的 UI 开关行 / pin / 因果范围 / 拒绝异步第 3 条改写；§9 #14 增第 ⑤ 项（解禁代码落地）并写入运行时差距（`doRegister` 仍与 HTTP 耦合、无 MCP adapter）。纯文档，运行时未落地 | §4.4.2 / §4.4.2.1 / §5.6 / §9 #14 / §10 |
| v0.6.23 | 主体对称 + 权限传递 + 保守策略可替换 | 用户「之前设置 user_id 就是因为权限系统需要被传递到工具，并且 human/model 不太应该有歧视，只有人类能扩权只是我的保守模式，矩阵和数据库也是为了如此；我没有具体想好实现机制，但逻辑上是这个模式」：§4.4.2 增主体对称段——`user_id` 是权限 spec 沿调用链传到工具的载荷句柄（数据非引擎）、每跳工具边界自校验、判定不看主体类别；`actor ∈ {human, model}` 对称，机制层动作集合相同；「只有人类能扩权 / 无人在环只减不增」从 Invariant **降级为可替换策略行**（默认生效），不可替换的只剩影响 replay 确定性的项。Invariant 行、Grant 写入约束、判定代数、breaking、既有裁定映射同步；「借什么不借什么」改判——DB 授权规则与主体类别解耦是要借的性质，不可借的只是 grant 作为游离元数据。§5.6 / §5.7 / §5.9 / §4.4.2.1 去掉 human 硬编码；§9 #11 补 user_id 动机、#14 记「实现机制未定」；§10 / §11 同步并修正 changelog 版本顺序。**实现机制用户未定，本轮只固化逻辑模式**；纯文档，运行时未落地 | §4.4.2 / §4.4.2.1 / §5.6 / §5.7 / §5.9 / §9 #11 #14 / §10 |
| v0.6.24 | 设计状态与待办台账整理 | 用户「整理待办事项和已有设计」：§9 重写为**唯一状态索引**——§9.1 已有设计地图（主题 × 状态 × 落点差距）、§9.2 当前待办台账（P 拍板阻塞 5 / I 已裁定待解禁 5 / L 明确延后 5 / E 工程状态 4，含前置依赖与可独立项）、§9.3 决议存档（编号稳定、正文引用不断链）。核对 `go/` 后修正 §9 #8 存储格式（原误写 `format.json` + `journal.jsonl`，实为 `registry.json`）、统一存档表列数、补入 I5（contract versioning 运行时缺口）与 P4（保守策略替换条件）；README 旧 human-call 口径同步。纯文档，`go/` 零改动 | §9 / §11 |
| v0.6.25 | 安全 / 逻辑审计 + 测试基线加固 | 用户「进行安全、逻辑检查；之后不断测试；注意过时测试，出问题同时检查代码 / 测试 / 文档；使用 Go 成熟测试组件」：先写会失败的回归测试，确认 5 类真实缺陷后修代码——S1 确认卡片绕过 `auth_ref`、S2 external channel 别名绕过 L0、S3 `Store.Get` 非 blob id 触碰文件系统、S4 跨站 POST 可开 breaking、S5 表单无大小上界；新增 §5.11 记录契约、测试基线与**过时测试清单**（`Level` / 未带 pin / `Denial*` 断言均为运行时形态快照，解禁 I2 / P2 / I3 时须代码+测试+文档同步改）。`go.mod` `go 1.22` → `go 1.25` 以启用官方 `testing/synctest`（替代本环境不可用的 `-race`）；新增 1 个 Fuzz 目标、9 组回归测试。全量 test / 9 个 fuzz 目标实跑 / `-shuffle=on -count=3` / vet / gofmt 全绿 | §5.11 / §9.1 / §9.2 / §11 |
| v0.6.26 | 定向变异测试（mut 非内置） | 用户「mut 是内置的吗，做一下」：核实 Go 1.27.3 无内置 mutation testing（`-mutexprofile` 与之无关，`go tool` 无 mutator，`go-mutesting` / `gremlins` 未装），`.gitignore` 的 `mutmut` 残留属冻结区、对 `go/` 无效。用官方 `go/ast` + `go/format` + `go test` 子进程建零依赖定向 mutator（`.tools/mut/`，被 ignore、不入库、不改主干）。25 个变异体：20 个安全 / 因果 / 致信语义变异全 KILLED 且 `killed_by` 可点名；E0 等价字面量存活作阴性对照，E1 文案等价变异有意不锁；B1 超长 blob id、B2 目录前缀边界初跑存活，按三方对账判定代码正确、缺边界负例 → 只补测试（65 位 hex 种子、`TestProtectedPathRequiresDirectoryBoundary`），复跑转 KILLED；A1 原子写缺故障注入，判为测试能力边界、登记 L6，不补 flaky 并发观测。新增 §5.11.1，§9.1 / §9.2 / §11 同步 | §5.11.1 / §9.1 / §9.2 L6 / §11 |
| v0.6.27 | 测试覆盖补齐（只改测试） | 用户「测试覆盖提升一下」：不改产品代码 / 不改既有断言 / 不写空断言，新增 `go/coverage_logic_test.go` + `go/coverage_http_test.go`，按 §5.11 三方对账口径补确定性分支（注册表持久化容错与冲突、发射决策全分支、目录 / 内存世界、reproduce 9 类分歧、存储与 CLI 错误路径、`writeError` 全码、Origin 守卫、method guard、畸形表单、handler 失败路径、证据行时间窗）。全量 `go test -cover` **70.2% → 92.5%**；vet / gofmt / diff check 干净，9 个 fuzz 目标实跑全 PASS，`-shuffle=on -count=2` 全绿。剩余低覆盖为 `main()` 与需故障注入的写盘错误分支（不补 flaky）。暴露「先改内存再持久化，失败后内存与盘不一致」差距 → 登记 §9.2 E5，代码未改。新增 §5.11.2、§9.1 / §9.2 / §11 同步 | §5.11.2 / §9.1 / §9.2 E5 E6 / §11 |
| v0.6.28 | 对抗输入 + 压力负荷审计（修复 4 处缺陷 + 1 处归属 P1） | 用户「从攻击角度攻击代码，进行压力情况测试」「修复被发现的弱点，攻击并不是纯粹的攻击，而是各个情况的压力负荷」：新增 `go/attack_test.go` / `go/stress_test.go`，红测优先打穿 5 处真实缺陷——① 继承环 / 深链致 `effectiveCapsIn` 无限递归 **stack overflow 进程崩溃**（`effectiveCapsIn` 改迭代 + `seen` + 深度 32，新增 `inheritanceChainError` 在注册入口 fail-closed）② `Has` 缺 `validBlobID` 可路径穿越探测（复用 S3 校验）③ `os.Stat` 跟随符号链接致 world 边界逃逸（`os.Lstat` + `IsRegular` + `worldKeyAllowed` + symlink 过滤）④ `Close` 非幂等 / 关闭后 `dispatch` 永久挂起 / writer 未退出仍写盘（`sync.Once` + `errClosed` + `runWG.Wait`）⑤ 篡改 `registry.json` 可注入预授权 external 模板 → 判为 §9.2 P1 链外信任根表现，**不擅自修**，改验证唯一写路径。三方对账判定 `TestCoverageReadTextFileBranches` 的「读目录须报错」为过时口径，同步改测试与文档。通过的压力面：1200 帧长链、6 类畸形帧、32 路 CAS、40 路 COW、并发持久化 / 关闭、64 KiB 边界、混合 HTTP 负载、1000 条批量加载、畸形 journal / registry 容错。全量 cover 92.3%，vet / gofmt / diff check 干净。新增 §5.11.3、§9.1 / §9.2 P1 补充与 E7 / §11 同步 | §5.11.3 / §9.1 / §9.2 P1 E7 / §11 |
| v0.6.29 | 覆盖率确定性天花板 + soak 复盘 | 用户「保证覆盖率最高化」：将总覆盖率推至 93.9%，补齐确定性可触发分支（assayView 回退 / runBacktest 无 checkpoint + 授权门 / readState 成功路径 / ValidateInheritance 缺父拒绝）；固化残余 sub-90% 全属不可补类别（进程入口 / 冒烟 harness / L6 写盘故障注入 / 关闭中竞态 / 冗余防御死代码）。记录 soak-20261107-132942 失败系边改边跑的产物态（非产品缺陷），立规 soak 须跑冻结 / 已提交态。纯测试 + 文档，`go/` 零产品改动 | §5.11.3 / §9.1 / §11 |
| v0.6.30 | 消除 spec↔code 漂移 + 解禁信任根（P1） | 用户「消除飘逸，进行非阻塞内容；解禁信任根」：① 新增 §9.1.1 代码模块清单，把 `go/` 全部 16 个产品文件映射职责，补登先前未文档的真实子系统（backtest 引擎 / world / variants / brief / stub / fixtures / smoke），§9.2 E1 标已入库。② 解禁 P1：新增 `trust.go` 实现链外信任锚 `<state-root>/trust.anchor`（registry.json 哈希 + 最新 checkpoint ID），每次权威变更后原子重写、`OpenServer` 加载时 fail-closed；`Journal.Append` 增 `onCheckpoint` 钩子（释放锁后触发，无死锁），`Server.refreshTrust` 串行化写锚；直接闭合 v0.6.28 的 registry.json 注入缺口。③ 修复并发注册持久化丢条目：`SaveUser` 锁内捕获状态指针、锁外写盘，并发 `Commit` 替换指针致写盘陈旧；`Registry` 增 `persistMu` 把 `Commit`+`SaveUser`+`refreshTrust` 串行化（doRegister / tombstoneEntry）。全量回归 + vet + gofmt 干净；覆盖率因新增代码降至 92.8%（磁盘写错误分支属 L6 不补） | §9.1.1 / §9.2 P1 E1 E8 / §9.3 #13 / §5.9 / §5.11.3 |
| v0.6.31 | 否决并移除链外信任锚（P1） | 用户「不构成密码学信任，那么我们不设置这个得了」：推翻 v0.6.30 的 P1 落地——`trust.go` / `trust_test.go` 删除，`store.go` 撤回 `onCheckpoint` 钩子 + `isSnapshotRecord` 辅助、`main.go` 撤回 `trustMu` / `refreshTrust` / OpenServer 加载校验、`registry_ui.go` 撤回 `doRegister` / `tombstoneEntry` 中的 `refreshTrust` 调用；`Registry.persistMu` 并发持久化修复保留（真实弱点，无关信任）。理由：同盘同权限文件只提高改写成本、不构成密码学信任根，属无用机械。v0.6.28 的 `registry.json` 注入缺口回到开放（→ §5.11.3 A5）；未来钩子为 human-confirm 锚 / 外部签名 / WORM。覆盖率因移除 trust.go 回升至 93.6%（L6 写错分支不补）。§9.2 P1 改「已否决」、§9.3 #13 同步、§9.1.1 移除 trust.go 行、§5.9 / §5.10 / §5.11.3 A5 同步 | §9.1.1 / §9.2 P1 / §9.3 #13 / §5.9 / §5.10 / §5.11.3 A5 / §10 |

---

## 附录 A（默认关闭）：first-party 效应逃生口

仅当某效应连 T3 事件模板都描述不了（需直接 syscall、需私有进程状态）时，由 first-party 密钥签名的极薄模块兜底。默认不启用；启用即显式标注"自维护"，且仍须进 journal 保可重放。
