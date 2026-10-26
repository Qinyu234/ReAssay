# 约束优先 Agent 运行时（候选落地形态）

**状态：** 候选形态，未经验证
**对应上游原则：** [`../archive/2026-10-26-requirements-reset/02-design.md`](../archive/2026-10-26-requirements-reset/02-design.md)

> **这是候选形态，不是 MyAgi 的架构。** 主文档《设计原则与模块设计》不预设统一对象模型或执行协议（第六章）。本文描述其中一种可能的落地方式：把原则落实为可验收的行为。它是否成立，取决于真实项目中的 E2E 实验。
>
> 本文合并自 v0.1 阶段的需求规格（12 条 Requirement）与设计文档（架构、模块、数据模型、正确性性质、错误处理、测试策略）。

---

## 0. 范围与立场

本地运行时。所有作用经过同一 Call / Event 契约。Human、Model、Tool 是 Caller 的三种取值，调用面无差别。自然语言只出现在两处：Human 提交的原文附件，以及熔断后 Human Tool 面对的草稿说明指针。其余边界是 schema 对象。

模块可替换是一等公民。流程是默认接线，权重低。对抗审查对照 Intent，为自然语言意图的成功性上保险。写在快照上并行；交叉路径先走确定性三路合并，仅 unmerged hunk 交给 Human Tool。Isolation 默认 workspace_replicas=0，补丁在进程内算出。Pin 字节优先读 Store blob 附件，缺失时才 git cat-file。N 路交叉按完成顺序两两折叠。补丁停在附件，直到 `workspace.commit` 经 Apply 一次落地。文件与 git 的打开数、inode、pack、index 锁由 Isolation/Apply 计量，越限则后续写排队。审查必须拿到 accept；审查模块熔断后把草稿 tool-call 给 Human。

**本文与主文档的关系：**

- 主文档第八章的强追溯要求（模型可见 ⇒ 已记录）在本形态中体现为 Requirement 10 与正确性性质 1。
- 主文档第十二章的模块设计原则（目标 + I/O + 隐藏策略 + 验证）在本形态中体现为所有 Module 的统一绑定与 meter_keys。
- 主文档不采纳的候选（例如按收费策略优化 prefix）不属于本形态的验收范围。

**本轮约束**（用户 2026-10-24）：API 并发；读权限；高频仓库更新；几乎无自由文本；对 human / model / tool 无歧视性调用；可优化性优先且权重落在模块而非流程；各类对抗审查为自然语言交互意图的成功性提供保险。

**对齐既有研究**：事件即模型可见内容（dsh 不变量）；确定性审查先于生成审查；读钉版本；Assembler 按预算编译请求。

---

## 1. 术语表

- **Caller**：发出一次 Call 的主体。Human、Model、Tool 三类 Caller 共用同一调用面。
- **Call**：一次带类型载荷的请求。字段包括 caller_kind、capability、schema_id、payload、parent_seq、budget。
- **Event**：一次 Call 的已记录结果。到达 Model 可见上下文的内容，必须先成为 Event。字段包括 seq、schema_id、payload、attachment_ptr、pins、verdict、trust_tier。
- **trust_tier**：Event 的可核对强度分级，由产出该 Event 的 schema 声明，Assembler 只读取。取值见第 4 节。
- **Intent**：从一轮自然语言输入编译出的结构化对象。字段包括 goal、constraints、acceptance、budget。自然语言原文作为附件指针，审查对照 Intent 而非原文散文。
- **Module**：可独立替换的能力单元（Assembler、Permission、Freshness、Isolation、Merge、Apply、Reviewer、Meter、Store）。流程（把 Module 串起来的顺序）权重低于 Module 本身的可替换性。
- **Isolation**：为一条写 Call 提供相对 Version Pin 的计算环境。实现可替换。默认实现把 workspace_replicas 记为 0，补丁在进程内算出。文件与 git 的打开数、inode、pack、index 锁视为承压上限，由 Isolation 计量，越限则后续写 Call 排队。
- **Merge**：确定性三路合并。输入 base / ours / theirs 三个 Pin 上的字节与补丁，输出 merged_patch 与 unmerged_hunks。三条及以上交叉按完成顺序两两折叠。
- **Apply**：把已通过审查与合并的补丁写入主工作区的 Module。默认实现只响应 capability `workspace.commit`。
- **Capability**：读或写某一资源类的许可。读与写分开签发。读许可带资源定位器与版本钉。
- **Version Pin**：仓库路径在某一时刻的内容寻址标识（git object id 或等价 blob hash）。
- **Reviewer**：确定性或第二 Model 的对抗检查器。输出 typed verdict：accept / reject / revise，外加对照 Intent 的 mismatch 码。
- **Assembler**：按预算把 Event 投影成本地 Model 请求的编译器。
- **Store**：append-only 事件日志与内容寻址附件。
- **Intent Compiler**：专用 Model Caller。输入自然语言附件指针，输出 Intent 草稿。Human 对草稿做 accept 之后 Intent 才生效。
- **Snapshot Write**：写 Call 绑定发起时的 Version Pin，经 Isolation 在该 Pin 上独立计算补丁附件。多路写先各自完成；路径交叉时由 Merge 做三路合并。
- **Conflict Record**：两条 Snapshot Write 的路径集交叉时产生的 typed 对象。字段包括 paths、base_pin、ours_pin、theirs_pin、ours_patch_ptr、theirs_patch_ptr、merged_patch_ptr、unmerged_hunks。
- **Human Tool**：capability `human.fill`。熔断后把未完成草稿作为 Call 发给 Human，Human 填 typed payload 交回。Human 与 Model、Tool 走同一调用面。

---

## 2. 架构

```mermaid
graph TD
    Bus["CallBus: Call in, Event out"]
    Store["Store Module"]
    Meter["Meter Module"]
    Perm["Permission Module"]
    Fresh["Freshness Module"]
    Iso["Isolation Module"]
    Mer["Merge Module"]
    App["Apply Module"]
    Asm["Assembler Module"]
    RevS["Reviewer: schema"]
    RevP["Reviewer: permission"]
    RevF["Reviewer: freshness"]
    RevI["Reviewer: intent-match"]
    H["Caller Human"]
    M["Caller Model"]
    T["Caller Tool"]
    IC["Intent Compiler = Model Call"]
    HT["Human Tool = Call capability human.fill"]
    H --> Bus
    M --> Bus
    T --> Bus
    IC --> Bus
    HT --> Bus
    Bus --> Store
    Bus --> Meter
    Bus --> Perm
    Bus --> Fresh
    Bus --> Iso
    Bus --> Mer
    Bus --> App
    Bus --> Asm
    Bus --> RevS
    Bus --> RevP
    Bus --> RevF
    Bus --> RevI
```

**默认接线**（可整段替换，不是内核）：

1. 入站 Call 经 schema Reviewer。
2. Store 分配 in-flight id，单写者准备追加位。
3. 读类 Call：Permission 验读 Capability，Freshness 签发 Version Pin，Tool 执行，Event 入 Store。
4. 写/副作用 Call：Permission 验写 Capability；四类 Reviewer 全 accept 后，Isolation 相对发起 Pin 算出补丁附件；Event 入 Store。主工作区保持未改写。
5. Model Call：Assembler 从 Store 投影请求体，Meter 记账，响应按 schema 入 Store。
6. 并行写：write_paths 集合相交则发出前 overlap_warning；各写经 Isolation 在发起 Pin 上算出补丁附件；完成后 Freshness 出 Conflict Record；Merge 按完成顺序两两三路合并；仅 unmerged_hunks 发给 Human Tool。Reviewer 连续故障缺省阈值 3。
7. 落地：capability `workspace.commit` 的 Call 经全部 Reviewer accept 后，Apply 把指定补丁一次性写入主工作区；落地前以主区当时字节为第三路再 Merge 一次。

**Intent 生效路径**：Human 原文附件 → Intent Compiler（Model Call）→ Intent 草稿作为 Call 发给 Human → Human typed accept → 会话挂上有效 Intent。

---

## 3. 组件与接口

每个 Module 实现同一绑定：

- `id`、`schema_compat`
- `handle(call, ctx) -> event | fault`
- `meter_keys`：该模块写入 Meter 的字段名

CallBus 只做：校验 Call schema、按 capability 把 Call 交给绑定表、把返回值交给 Store 单写者。接线顺序是一份配置列表，替换列表等于换流程，流程优化停在这份列表上。

| Module | 输入 | 输出 | 可替换实验 |
|---|---|---|---|
| Store | Event 候选 | 单调 seq、附件定位器 | 后端 JSONL / SQLite |
| Meter | 各模块耗时、token、缓存、verdict | 分模块账本 | 价目表、缓存分档 |
| Permission | capability、path | grant / mismatch | 读/写分离策略；caller_kind 不进默认拒绝表 |
| Freshness | Pin、write_paths | Pin、stale、Conflict Record、overlap_warning | 路径相交判定、交叉窗口 |
| Isolation | Pin、write_paths、Call payload | patch 附件、open_fds、git_pack_reads | 纯补丁 / CoW 副本 / 路径锁，默认纯补丁 + Store blob |
| Merge | Conflict Record 三路字节 | merged_patch、unmerged_hunks | 按行三路 / 结构化三路；N 路两两折叠 |
| Apply | 待落地补丁列表、主区当时字节 | 落地 Event、index_lock_wait_ms、files_written | 仅 workspace.commit / 非交叉即落 |
| Assembler | Store 前缀、budget、Intent | 请求体 + 请求哈希 | 档位截断、前缀布局 |
| Reviewer.* | Intent、payload、Pin、capability | verdict + mismatch 码 | 增删审查实现 |
| Intent Compiler | 原文附件指针 | Intent 草稿 | 编译模型、模板 |
| Human Tool | 草稿 + schema_id | Human 填回的 payload | 交互面 |

Human / Model / Tool 无歧视：`caller_kind` 不进入 Assembler 的选取谓词，不进入 Permission 的默认拒绝表。Capability 按资源签发，不按物种签发。Human Tool 是 capability `human.fill` 的 Tool Caller，实现恰好是等 Human。

**与主文档模块原则的对应**：每个 Module 的“优化目标 + I/O 契约”即上表的“输出 + 可替换实验”与 meter_keys；“隐藏策略”即内部实现自由；“验证”即下文的 Test Strategy。

---

## 4. 数据模型

**Call:**

```text
call_id, caller_kind: human|model|tool
capability, schema_id, payload
parent_seq, budget, in_flight_id
read_pins: [{path, pin}]
write_paths: [path]
```

**Event:**

```text
seq, call_id, parent_seq, schema_id
payload, attachment_ptr
pins, verdict, mismatch_codes
request_hash, meter_delta
trust_tier: T1_verified|T2_bounded|T3_collected|T4_ordered|T5_audited
```

`trust_tier` 由产出该 Event 的 schema 声明。Assembler 只读该字段，不重算。

**Intent:**

```text
goal, constraints[], acceptance[], budget
source_attachment_ptr, accepted_by_human: bool
```

**Conflict Record:**

```text
paths[], base_pin, ours_pin, theirs_pin
ours_patch_ptr, theirs_patch_ptr
merged_patch_ptr, unmerged_hunks[]
```

**承压计量：**

- Isolation 承压计量（写入 Meter）：open_fds、git_pack_reads、index_lock_wait_ms、workspace_replicas。默认实现把 workspace_replicas 记为 0。
- Apply 承压计量（写入 Meter）：files_written、index_lock_wait_ms、commit_count。

**Version Pin**：内容寻址 id（git object id 或 blob hash）。读 Event 必带。写补丁相对其发起 Pin。读到的 blob 写入 Store 附件，Isolation 优先读该附件。

**自然语言**：`attachment_ptr` 指向原文。审查、Assembler、Meter 读结构字段。

**关于 `trust_tier` 的说明**：该字段原为 `rank: RCA0|WKL0|ACA0|ATR0|Pi11CA0`，命名来自逆数学 Big Five。主文档已不采纳 Big Five 作为理论依据（见 `../archive/merge-notes.md` 冲突 2），字段因此中性化：

| 取值 | 含义 |
|---|---|
| `T1_verified` | 可复算的确定性观察（测试、诊断、Pin） |
| `T2_bounded` | 有界搜索 / 有限尝试的结果 |
| `T3_collected` | 多次观察收成的结构化集合 |
| `T4_ordered` | 沿既定顺序迭代产出的结果 |
| `T5_audited` | 全轨迹审计 / 对抗审查结论 |

**该分级本身仍是待验证假设。** 若实验证明按 tier 截断没有可观察收益，应整体移除 `trust_tier`，改为简单的「关键观察永不截断」规则。

---

## 5. Requirements

### Requirement 1: 统一调用面

**User Story:** AS 运行时作者, I want Human、Model、Tool 走同一 Call / Event 契约, so that 替换任一 Caller 时不必改流程骨架。

1. WHEN 任一 Caller 发出请求, THE 运行时 SHALL 只接受符合现行 Call schema 的载荷。
2. WHEN Store 追加一条记录, THE 运行时 SHALL 写入带单调 seq 的 Event，字段集合对三类 Caller 相同。
3. WHILE Assembler 编译 Model 请求, THE 运行时 SHALL 按 Event.seq 与 schema_id 选取记录，对 caller_kind 使用同一投影规则。
4. IF 某 Caller 产出无法通过现行 schema 校验的载荷, THE 运行时 SHALL 记录 typed reject Event，并允许该 Caller 用修订后的 Call 重试。

### Requirement 2: 类型化载荷

**User Story:** AS 审查者, I want 边界上只有带 schema 的对象, so that 对抗检查可以对码而不能对散文。

1. WHEN Human 提交自然语言, THE 运行时 SHALL 把原文存为附件指针，并发起一次 Intent Compiler 的 Model Call。
2. WHEN Intent Compiler 返回 Intent 草稿, THE 运行时 SHALL 把草稿作为 Call 发给 Human，等待 typed accept 或 revise。
3. WHEN Human 对草稿发出 accept, THE 运行时 SHALL 将该 Intent 标记为当前会话有效 Intent，其后的副作用 Call 才进入审查。
4. WHEN Model 或 Tool 返回结果, THE 运行时 SHALL 按该次 Call 声明的 schema_id 校验 payload。
5. WHILE Intent 有效, THE 运行时 SHALL 让审查输入使用 Intent 字段与 Event payload，自然语言原文只作为附件指针存在。
6. IF payload 缺必填字段或类型不符, THE 运行时 SHALL 产出 mismatch 码，等待修订 Call。

### Requirement 3: 模块可替换优先

**User Story:** AS 运行时作者, I want 每个 Module 能单独替换与计量, so that 实验落在模块参数上。

1. WHEN 替换某一个 Module 的实现, THE 运行时 SHALL 在其余 Module 实现保持不变的情况下完成一次完整 Call 回合。
2. WHEN 一次 Call 结束, THE 运行时 SHALL 按 Module 分别记录耗时、token、缓存命中、verdict。
3. WHILE 流程顺序固定, THE 运行时 SHALL 允许 Assembler、Permission、Freshness、Isolation、Merge、Apply、Reviewer、Meter、Store 各自使用独立配置与独立实现绑定。
4. IF 新 Module 实现未声明与现行 Call / Event schema 的兼容版本, THE 运行时 SHALL 拒绝装载该实现。

### Requirement 4: API 并发

**User Story:** AS 运行时作者, I want 多路 in-flight Call 共用 Store 与预算, so that 模型与工具请求可并行而不串写日志。

1. WHEN 同一会话存在多条未完成 Call, THE 运行时 SHALL 为每条 Call 分配独立的 in-flight id，并在 Store 用单写者顺序追加 Event。
2. WHILE 多条 Model Call 并行, THE 运行时 SHALL 按会话级并发上限与供应商配额调度，超额进入队列。
3. WHEN 并行 Call 完成, THE 运行时 SHALL 按完成顺序追加 Event，parent_seq 指向发起该 Call 的记录。
4. WHEN 编排器同时发出两条 write_paths 集合相交的写 Call, THE 运行时 SHALL 在发出前追加一条 overlap_warning Event，字段包括交集路径与各自的 Version Pin。
5. WHEN 多条写 Call 并行, THE 运行时 SHALL 经 Isolation Module 在各自发起 Pin 上独立计算补丁，补丁在落地前以附件形式存在。
6. WHEN 两条已完成的 Snapshot Write 的 write_paths 集合相交, THE 运行时 SHALL 追加 Conflict Record，并交给 Merge Module 做确定性三路合并。
7. WHEN Merge 产出整份通过 schema 的 merged_patch, THE 运行时 SHALL 将该补丁作为合并结果 Event 入 Store。
8. IF Merge 留下 unmerged_hunks, THE 运行时 SHALL 只把 unmerged_hunks 与 Conflict Record 作为草稿发给 Human Tool。
9. WHEN 三条或更多 Snapshot Write 的路径集两两交叉, THE 运行时 SHALL 按完成顺序把 Conflict Record 两两交给 Merge：先完成的两条合并，其结果再与下一条合并。

### Requirement 5: 读权限与版本钉

1. WHEN Caller 读取仓库路径, THE 运行时 SHALL 校验该 Caller 持有对应读 Capability，并在 Event 中写入 Version Pin。
2. WHILE 读 Capability 有效, THE 运行时 SHALL 允许对该 Pin 的重复读取，写操作使用单独签发的写 Capability。
3. WHEN 仓库在 Pin 之后出现新的 git object, THE 运行时 SHALL 保持已发出的读 Event 仍绑定原 Pin，新的读 Call 必须重新取 Pin。
4. WHEN 读 Call 取得 Pin 上的字节, THE 运行时 SHALL 把该 blob 写入 Store 附件；后续 Isolation 与 Assembler 优先从该附件读取。
5. IF Store 中无该 Pin 的 blob, THE 运行时 SHALL 经内容寻址读取一次（git cat-file 或等价接口），并把这次读取计入 Isolation 的 git_pack_reads。
6. IF Caller 在无读 Capability 或 Pin 失效时请求读取, THE 运行时 SHALL 记录 permission_mismatch Event，并允许携带新 Pin 的重试 Call。

### Requirement 6: 高频仓库更新下的新鲜度

1. WHEN 写 Call 进入执行, THE 运行时 SHALL 在该 Call 引用的 Version Pin 上计算补丁。
2. WHILE 仓库在会话期间出现新的 git object 或工作区变更, THE 运行时 SHALL 把新读 Call 的 Pin 标到最新对象，已完成的 Snapshot Write 仍绑定其发起 Pin。
3. WHEN Freshness Module 发现两条 Snapshot Write 的 write_paths 集合相交, THE 运行时 SHALL 发出 Conflict Record，字段包括交集路径与双方 Pin。
4. IF Merge 留下 unmerged_hunks 或 merged_patch 未过 schema, THE 运行时 SHALL 把未合并部分发给 Human Tool，等待 typed hunk 结果。

### Requirement 7: 对抗审查为 Intent 保险

1. WHEN 一条 Call 将产生写、网络或外部副作用, THE 运行时 SHALL 依次运行已绑定的 Reviewer 集合。
2. WHILE Reviewer 运行, THE 运行时 SHALL 输入 Intent、该 Call 的 payload、相关 Event 的 Pin 与 capability，输出 typed verdict 与 mismatch 码。
3. WHEN 全部 Reviewer 给出 accept, THE 运行时 SHALL 执行该 Call 并追加结果 Event。
4. IF 任一 Reviewer 给出 reject 或 revise, THE 运行时 SHALL 把 verdict 作为 Event 回给原 Caller，等待修订后的 Call。
5. WHILE 写、网络或外部副作用 Call 尚未获得全部 Reviewer 的 accept, THE 运行时 SHALL 保持该 Call 未执行。

### Requirement 8: Reviewer 种类与可替换

1. WHEN 运行时启动, THE 运行时 SHALL 装载至少四类 Reviewer：schema、permission、freshness、intent-match。
2. WHEN 增删某一 Reviewer 实现, THE 运行时 SHALL 保持 Call / Event schema 不变。
3. WHILE intent-match Reviewer 工作, THE 运行时 SHALL 把 Call.payload 与 Intent.goal、Intent.constraints、Intent.acceptance 做字段级对照。
4. IF Reviewer 自身产出无法通过 verdict schema 的结果, THE 运行时 SHALL 将该次审查记为 reviewer_fault，并计入该 Reviewer 的连续故障次数。
5. WHEN 某一 Reviewer 连续故障次数达到该 Reviewer 配置的熔断阈值（缺省为 3）, THE 运行时 SHALL 停止自动重试该 Reviewer，并把当前 Call 草稿作为 Human Tool Call 发出。
6. WHEN Human Tool 交回通过 schema 的 payload, THE 运行时 SHALL 将该 payload 视为该次审查的 accept 等价物，并继续后续 Module。

### Requirement 9: 本地上下文编译

1. WHEN 发起 Model Call, THE 运行时 SHALL 由 Assembler 从 Store 选取 Event，按预算与每条 Event.trust_tier 投影为请求体。
2. WHILE 编译请求体, THE 运行时 SHALL 把稳定段（工具 schema、系统约束、Intent）放在前缀，把易变段（最新 Event、检索命中）放在尾部。
3. WHEN 投影完成, THE 运行时 SHALL 把完整请求体的哈希写入对应 Event，供重放。
4. IF 预算不足以纳入最高可信档（可算观察：测试、诊断、Pin）, THE 运行时 SHALL 优先保留该档 Event，再按档位向上截断。

### Requirement 10: 可复现轨迹

1. WHEN 一条内容到达 Model 请求, THE 运行时 SHALL 已在 Store 中存在对应 Event。
2. WHILE 重放某一 seq 前缀, THE 运行时 SHALL 得到与当时 Assembler 输出相同的请求哈希。
3. WHEN 工具或 Model 产出超过内联限额的载荷, THE 运行时 SHALL 把全文写入内容寻址附件，Event 仅保留定位器与摘要字段。
4. IF 日志格式版本无法识别, THE 运行时 SHALL 拒绝装载该会话，并报告格式版本号。

### Requirement 11: 隔离承压可替换

1. WHEN 一条写 Call 需要相对 Pin 计算补丁, THE 运行时 SHALL 只通过 Isolation Module 读取该 Pin 上的字节并写出补丁附件。
2. WHILE 默认 Isolation 实现运行, THE 运行时 SHALL 仅用内容寻址读取与进程内补丁计算完成该 Call，并把 workspace_replicas 记为 0。
3. WHEN Isolation 报告打开文件数、git pack 读取或 index 锁等待超过其配置上限, THE 运行时 SHALL 把后续写 Call 排队，已在飞的补丁计算继续完成。
4. IF 替换后的 Isolation 实现声明需要工作区副本, THE 运行时 SHALL 仍按该实现的 meter_keys 记录副本数与锁等待，Call / Event schema 保持不变。

### Requirement 12: 主工作区仅经 Apply 落地

1. WHEN Isolation 产出补丁附件, THE 运行时 SHALL 保持主工作区文件与 git index 未被该补丁改写，直到 capability 为 `workspace.commit` 的 Call 获得全部 Reviewer accept。
2. WHEN `workspace.commit` 获得 accept, THE 运行时 SHALL 把指定的非交叉补丁与已合并补丁一次性交给 Apply Module 写入主工作区。
3. WHEN Apply 写入主工作区, THE 运行时 SHALL 以主工作区当时状态为第三路，与待落地补丁再做一次 Merge；整份通过则落地，残留 hunk 发给 Human Tool。
4. WHILE 默认 Apply 实现运行, THE 运行时 SHALL 把每次落地的写入文件数与 index_lock_wait_ms 记入 Meter。
5. IF 替换后的 Apply 实现选择非交叉补丁立即落地, THE 运行时 SHALL 保持 Call / Event schema 不变，并用同一 meter_keys 记录落地次数。

---

## 6. 正确性性质

1. **模型可见 ⇒ 已记录。** Assembler 输出的每一段对应某条 Event。重放 seq 前缀得到同一 request_hash。
2. **副作用 ⇒ 全 Reviewer accept。** 缺 accept 的写/网络/外部 Call 保持未执行。
3. **Intent 生效 ⇒ Human typed accept。** Compiler 草稿单独不能授权副作用。
4. **读钉版本。** 同一读 Event 的内容可由 Pin 复算。新 git object 只影响新的读 Call。
5. **写并行在快照上。** 每条写的补丁在落地前只存在于附件。交叉路径先经 Merge 三路合并；N 路按完成顺序两两折叠；unmerged_hunks 才进 Human Tool。
6. **Isolation 默认 workspace_replicas=0。** Pin 字节优先读 Store blob 附件；缺失时一次 git cat-file 并回填附件。替换为 CoW 实现时，承压指标仍走同一 meter_keys。
7. **主工作区仅经 Apply。** 默认绑定下，只有 `workspace.commit` 改写主区文件与 git index。落地前以主区当时字节为第三路再 Merge。
8. **熔断终点是 Human Tool。** Reviewer 连续故障达阈值后发出 `human.fill`，Human 交回的 payload 通过该次 Call 的 schema 后视为该审查 accept 等价物。
9. **模块替换保持 Call / Event schema。** 未声明 schema_compat 的实现拒绝装载。
10. **预算分级截断。** 预算不足时从低可信档向高可信档丢弃，可算观察（测试、诊断、Pin）最后丢。

---

## 7. 错误处理

| 条件 | 行为 |
|---|---|
| Call 未过 schema | reject Event + mismatch 码，Caller 修订重试 |
| Intent 草稿 Human 未 accept | 会话无有效 Intent，副作用 Call 拒收 |
| Reviewer reject / revise | verdict Event 回原 Caller，Call 未执行 |
| Reviewer fault | 计连续故障；未达阈值可重试该 Reviewer |
| Reviewer 熔断 | `human.fill` 带草稿与 schema；Human 填回后继续 |
| overlap_warning | 仍发出并行写；完成后走 Merge |
| Merge 整份成功 | merged_patch 入 Store，主工作区仍未改写 |
| Merge 留 hunk | 仅 unmerged_hunks 发给 Human Tool |
| N 路交叉 | 按完成顺序两两折叠；任一步留 hunk 即停并给人 |
| Isolation 越限 | 新写 Call 排队；在飞补丁算完 |
| workspace.commit | Apply 以主区当时字节为第三路再 Merge；整份通过则一次写入 |
| Apply 留 hunk | 主区保持原样，hunk 发给 Human Tool |
| Pin 过期的新读 | permission_mismatch 或 stale，要求带新 Pin 重试 |
| 日志格式版本不识 | 拒绝装载会话，报告版本号 |
| 附件超内联限额 | 全文内容寻址，Event 留定位器 |

失败载荷一律 typed。禁止用自由文本当控制信号。

---

## 8. 测试策略

- **模块级**：每个 Module 用固定 Call 夹具跑 handle，断言 Event schema 与 meter_keys。替换一个 Module 的假实现，其余不动，跑通一个读回合和一个写回合。
- **调用面**：同一 Call 分别以 caller_kind=human|model|tool 发出，Assembler 投影与 Permission 判定一致。
- **Intent**：Compiler 输出缺字段则 Human 收 revise；Human accept 前副作用 Call 被拒；accept 后 intent-match 对照字段。
- **并发**：两条写路径不交叉，补丁附件入 Store，主区未改；交叉则 overlap_warning + Conflict Record + 三路合并；三条交叉按完成顺序两两折叠；仅残留 hunk 走 Human Tool。Isolation 默认实现下 workspace_replicas 为 0。第二次读同一 Pin 时 git_pack_reads 不再增加。`workspace.commit` 才改主区。
- **新鲜度**：Pin 后另写 git object，旧读 Event 仍复算；新读拿到新 Pin。
- **审查**：四类 Reviewer 任一 reject 则写未执行；伪造 Reviewer 连续故障达阈值，断言发出 `human.fill`，Human 填回后写执行。
- **重放**：对一次 Model Call 存 request_hash，从 Store 重放得到同一哈希。
- **预算**：构造各档 Event 超量窗口，断言最高可信档仍在请求体中。

### 8.5 待验证假设

以下为本形态的关键未验证假设，实验时应优先检验：

1. Isolation 默认 `workspace_replicas=0` 的进程内补丁计算，在真实仓库规模下的性能边界。
2. N 路交叉“按完成顺序两两折叠”的实际合并质量与人工介入频率。
3. `trust_tier` 预算分级是否带来可观察收益——若无，应移除。
4. 四类 Reviewer 的维护成本是否高于它们避免的错误。

---

## 9. 引用

- 上游原则：[`../archive/2026-10-26-requirements-reset/02-design.md`](../archive/2026-10-26-requirements-reset/02-design.md)
- 开源 harness 对照：`../archive/open-source-agent-research.md`（归档，v0.1 阶段研究）
- 合并与冲突处理记录：[`../archive/merge-notes.md`](../archive/merge-notes.md)
- dsh 不变量：模型可见内容必须先入日志
- SWE-agent ACI：结构化接口优于自由文本
