# 能力注册与分层执行规范（Registry & Tiered Execution）

**版本：** 0.6.2
**日期：** 2026-11-06
**状态：** 候选设计（candidate design）。**先定契约，再写实现。**
**上游：** 用户 2026-11-06 决定——「原子能力注册 + 有限谓词注册」；dsh = deepseek harness；落设计文档。
**v5 修订：** 相对 v0.4 的关键修正（见 §11）：T1 不是"以 skill/loop/automation 等为具体动词的语言"，而是**工程抽象基底（engineering abstraction substrate）**——通用原语（组合/条件/有界迭代/引用子组合）+ 类型限制 + AOP 门控 + 重放。skill/loop/automation/system_prompt/subsystem 等是"在此基底上**可被实现**的模式"，而非我们 shipped 的具体功能；用户本就对现有工具中这些抽象的实践方式不满（即 dsh 三问题的根）。v0.2 的"T0–T3 与功能平面正交""T3=事件模板""注册表两分"保持不变。
**v6 修订：** 由用户 6 条反馈收敛未决项（§9）：① loop 改用 **for 类型**（对齐 Go/Rust 的 `for`，非 `while-true`）② automation 触发器**放开**（event 监听 / 文件监听 / 任意复杂），硬约束"**绝不污染历史可复现数据**" ③ AOP 首版**仅 I/O 鉴权** ④ T2 **首版不含**（延后至确遇基底表达不了的含状态逻辑）⑤ 新增 **base/template 规范性抽象**（推荐层，非 shipped 功能）⑥ T3 两通道**采用默认**（external/local + sql 归 fs_write，用户未裁 tradeoff）。
**v6.1 修订：** T3 强化——① T3 效应发射与 event **同机制记录**（作为 journal 中的一类 event 落盘，重放复用 event 语义，external 走 dry-run/影子不真发）② 权限系统**重点关照 external 效应**：每个 external 效应的 `auth_ref` 必须指向**用户在 user-registry 中显式注册的凭证**（禁静默注入），发射前需**用户确认**（或显式预授权记录为确认 event，范围不可静默扩大）；未注册/未确认 → 拒发并记 deny 事件。
**v6.2 修订：** T3 重放语义由"external 一律 dry-run"修正为**按回溯范围决定回不回放**：T3 是动作事件（action event），**在 task 自身回溯范围内（含 A/B 选定的该 task 时间段）不回放**（仅以"已记录"呈现、不重新执行，避免对外动作被重复触发）；**在非 task、非 A/B 选定的时间段回放**（系统级/跨 task 回溯、外部状态对账、影子重跑时随之复现）。记录始终无条件，仅重放执行按范围条件化。
**对齐：** [`../research/minimal-tools-contract.md`](../research/minimal-tools-contract.md)（T0 工具的严格 I/O 雏形）、[`../research/tool-registry-reference.md`](../research/tool-registry-reference.md)（chord / TigerFS 取舍）、[`../../ROADMAP.md`](../../ROADMAP.md)（单写者 actor + diff-first journal + time-travel 重放）。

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
所有 mutation（T1 工作流执行、T2 实例化、T3 发射、AOP 结果、automation 触发）发 `cmd` 给唯一 owner goroutine 串行处理。队列顺序即因果顺序，不需时间戳。T1 重放、T2、T3、AOP、automation 都走这条 actor（同 ROADMAP `Server.run`）。**automation 触发器（event / 文件监听 / 任意复杂）引发的执行流必须走此 actor 并入 journal，确保历史可复现数据不被污染。**

---

## 6. ③ Contract versioning 规则 + 注册表版本语义

1. 每能力有 `contract_version`（semver），`id` 的 `@vN` == major。
2. **消费者 pin major**；上游升 minor/patch 自由，不破消费者。
3. major bump（破坏性）→ 发新 `id@v2` contract，旧由 shim 续命。
4. `host_imports` 集随契约演进，旧集 shim 保可用（dsh 问题②根本解）。
5. `signature` 覆盖 `(id, contract_version, store, canonical(body))`。
6. **漏升号 = 拒绝**；**两版本规则**（current+previous，更旧→superseded）。
7. **注册表版本语义**：pre-registry 随代码不可变；user-registry append-only；解析合并 `pre ∪ user`，同名冲突报错。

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

## 9. 未决项（实现前拍板结果）

本节在 v0.6 由用户 6 条反馈收敛。除标注"默认"者，均已拍板。

| # | 原问题 | v0.6 决议 |
|---|---|---|
| 1 | 基底原语精确语法（loop） | **loop = for 类型**：for-each / 索引 for / range，带显式界（collection 或 count），语义对齐 Go/Rust 的 `for`；非 `while-true`。每轮一帧可重放（§4.2 / §5.2） |
| 2 | automation 触发器模型 | **放开**：触发器可任意复杂（event 监听 / 文件监听 / schedule / 自定义）；硬约束 = 触发流必须走 actor 并入 journal，**绝不污染历史可复现数据**（§4.2 / §5.5） |
| 3 | asset（system_prompt）注册 | 采用 `kind:"asset"` 独立条目（数据资产），版本随引用它的 workflow 走；注入经 `asset` 节点引用（§4.2 已含） |
| 4 | ref 子组合 contract 边界 | subsystem / skill 合并为单一"可复用 T1 组合"，靠 contract（`id@vN`）区分对外暴露，无额外层级 |
| 5 | AOP 切面清单 | **首版仅 I/O 鉴权**（`auth_ref` / 权限判定）；作用域 / 敏感路径 / 速率留待后续，不影响基底 |
| 6 | T2 是否首版需要 | **否**。首版只 T0 + T1(基底) + T3；T2 延后至确遇基底表达不了的含状态逻辑 |
| 7 | cost 不进契约 | 维持：trace 服务逻辑回放非 cost 归因；成本另立非契约指标 |
| 8 | 注册表存储格式 | 复用 v2 `format.json`+`journal.jsonl` 信封，加 `store` 字段区分 pre/user（§4.0 已含） |
| 9 | **T3 两通道（用户未裁 tradeoff）** | **默认**：external/local 二分 + sql 归入 `fs_write`（依据「sqlite 即文件」）；用户未参与 tradeoff 裁定，采用默认，后续可调整 |
| 10 | **template / base 规范性抽象** | 允许少量 base/template 作为**推荐模式层**（非强制 shipped 功能）；template 仍是 T1 基底声明实例，经 `ref` 引用，不引入新原语、不破坏可重放（§4.5） |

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

---

## 11. 修订记录（v0.1 → v0.5）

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

---

## 附录 A（默认关闭）：first-party 效应逃生口

仅当某效应连 T3 事件模板都描述不了（需直接 syscall、需私有进程状态）时，由 first-party 密钥签名的极薄模块兜底。默认不启用；启用即显式标注"自维护"，且仍须进 journal 保可重放。
