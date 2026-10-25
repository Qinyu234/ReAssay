# Requirements Document

## Introduction

约束优先 Agent（constraint-first-agent）是一套本地组装、类型化调用的编码 Agent 运行时。设计服从逆数学 Big Five 的五档存在许可，以及既有研究中的工程立场：上下文由本地编译、连续性降为够用、长期状态结构化。本规格描述该运行时必须满足的行为。实现语言、具体模型供应商、具体编排框架不在本文件范围内。

本轮约束（用户 2026-10-24）：API 并发；读权限；高频仓库更新；几乎无自由文本；对 human / model / tool 无歧视性调用；可优化性优先且权重落在模块而非流程；各类对抗审查为自然语言交互意图的成功性提供保险。

## Glossary

- **Caller**：发出一次 Call 的主体。Human、Model、Tool 三类 Caller 共用同一调用面。
- **Call**：一次带类型载荷的请求。字段包括 caller_kind、capability、schema_id、payload、parent_seq、budget。
- **Event**：一次 Call 的已记录结果。到达 Model 可见上下文的内容，必须先成为 Event。字段包括 seq、schema_id、payload、attachment_ptr、pins、verdict、rank。
- **rank**：Event 的 Big Five 档，由产出该 Event 的 schema 声明，Assembler 只读取。取值 RCA0、WKL0、ACA0、ATR0、Pi11CA0。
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
- **Big Five 档**：RCA₀ 可算、WKL₀ 路存在、ACA₀ 观察可收成集合、ATR₀ 沿良序迭代、Π¹₁-CA₀ 对全部痕迹理解。

## Requirements

### Requirement 1: 统一调用面

**User Story:** AS 运行时作者, I want Human、Model、Tool 走同一 Call / Event 契约, so that 替换任一 Caller 时不必改流程骨架。

#### Acceptance Criteria

1. WHEN 任一 Caller 发出请求, THE 运行时 SHALL 只接受符合现行 Call schema 的载荷。
2. WHEN Store 追加一条记录, THE 运行时 SHALL 写入带单调 seq 的 Event，字段集合对三类 Caller 相同。
3. WHILE Assembler 编译 Model 请求, THE 运行时 SHALL 按 Event.seq 与 schema_id 选取记录，对 caller_kind 使用同一投影规则。
4. IF 某 Caller 产出无法通过现行 schema 校验的载荷, THE 运行时 SHALL 记录 typed reject Event，并允许该 Caller 用修订后的 Call 重试。

### Requirement 2: 类型化载荷

**User Story:** AS 审查者, I want 边界上只有带 schema 的对象, so that 对抗检查可以对码而不能对散文。

#### Acceptance Criteria

1. WHEN Human 提交自然语言, THE 运行时 SHALL 把原文存为附件指针，并发起一次 Intent Compiler 的 Model Call。
2. WHEN Intent Compiler 返回 Intent 草稿, THE 运行时 SHALL 把草稿作为 Call 发给 Human，等待 typed accept 或 revise。
3. WHEN Human 对草稿发出 accept, THE 运行时 SHALL 将该 Intent 标记为当前会话有效 Intent，其后的副作用 Call 才进入审查。
4. WHEN Model 或 Tool 返回结果, THE 运行时 SHALL 按该次 Call 声明的 schema_id 校验 payload。
5. WHILE Intent 有效, THE 运行时 SHALL 让审查输入使用 Intent 字段与 Event payload，自然语言原文只作为附件指针存在。
6. IF payload 缺必填字段或类型不符, THE 运行时 SHALL 产出 mismatch 码，等待修订 Call。

### Requirement 3: 模块可替换优先

**User Story:** AS 运行时作者, I want 每个 Module 能单独替换与计量, so that 实验落在模块参数上。

#### Acceptance Criteria

1. WHEN 替换某一个 Module 的实现, THE 运行时 SHALL 在其余 Module 实现保持不变的情况下完成一次完整 Call 回合。
2. WHEN 一次 Call 结束, THE 运行时 SHALL 按 Module 分别记录耗时、token、缓存命中、verdict。
3. WHILE 流程顺序固定, THE 运行时 SHALL 允许 Assembler、Permission、Freshness、Isolation、Merge、Apply、Reviewer、Meter、Store 各自使用独立配置与独立实现绑定。
4. IF 新 Module 实现未声明与现行 Call / Event schema 的兼容版本, THE 运行时 SHALL 拒绝装载该实现。

### Requirement 4: API 并发

**User Story:** AS 运行时作者, I want 多路 in-flight Call 共用 Store 与预算, so that 模型与工具请求可并行而不串写日志。

#### Acceptance Criteria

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

**User Story:** AS 仓库所有者, I want 读与写分开、读必须钉版本, so that 高频更新下模型看见的是可复述的内容。

#### Acceptance Criteria

1. WHEN Caller 读取仓库路径, THE 运行时 SHALL 校验该 Caller 持有对应读 Capability，并在 Event 中写入 Version Pin。
2. WHILE 读 Capability 有效, THE 运行时 SHALL 允许对该 Pin 的重复读取，写操作使用单独签发的写 Capability。
3. WHEN 仓库在 Pin 之后出现新的 git object, THE 运行时 SHALL 保持已发出的读 Event 仍绑定原 Pin，新的读 Call 必须重新取 Pin。
4. WHEN 读 Call 取得 Pin 上的字节, THE 运行时 SHALL 把该 blob 写入 Store 附件；后续 Isolation 与 Assembler 优先从该附件读取。
5. IF Store 中无该 Pin 的 blob, THE 运行时 SHALL 经内容寻址读取一次（git cat-file 或等价接口），并把这次读取计入 Isolation 的 git_pack_reads。
6. IF Caller 在无读 Capability 或 Pin 失效时请求读取, THE 运行时 SHALL 记录 permission_mismatch Event，并允许携带新 Pin 的重试 Call。

### Requirement 6: 高频仓库更新下的新鲜度

**User Story:** AS 并发贡献者, I want 审查在执行前核对 Pin, so that 过期观察不能充当当前世界状态。

#### Acceptance Criteria

1. WHEN 写 Call 进入执行, THE 运行时 SHALL 在该 Call 引用的 Version Pin 上计算补丁。
2. WHILE 仓库在会话期间出现新的 git object 或工作区变更, THE 运行时 SHALL 把新读 Call 的 Pin 标到最新对象，已完成的 Snapshot Write 仍绑定其发起 Pin。
3. WHEN Freshness Module 发现两条 Snapshot Write 的 write_paths 集合相交, THE 运行时 SHALL 发出 Conflict Record，字段包括交集路径与双方 Pin。
4. IF Merge 留下 unmerged_hunks 或 merged_patch 未过 schema, THE 运行时 SHALL 把未合并部分发给 Human Tool，等待 typed hunk 结果。

### Requirement 7: 对抗审查为 Intent 保险

**User Story:** AS Human, I want 每条对外作用的 Call 经过对照 Intent 的审查, so that 自然语言意图在类型化执行中仍然成立。

#### Acceptance Criteria

1. WHEN 一条 Call 将产生写、网络或外部副作用, THE 运行时 SHALL 依次运行已绑定的 Reviewer 集合。
2. WHILE Reviewer 运行, THE 运行时 SHALL 输入 Intent、该 Call 的 payload、相关 Event 的 Pin 与 capability，输出 typed verdict 与 mismatch 码。
3. WHEN 全部 Reviewer 给出 accept, THE 运行时 SHALL 执行该 Call 并追加结果 Event。
4. IF 任一 Reviewer 给出 reject 或 revise, THE 运行时 SHALL 把 verdict 作为 Event 回给原 Caller，等待修订后的 Call。
5. WHILE 写、网络或外部副作用 Call 尚未获得全部 Reviewer 的 accept, THE 运行时 SHALL 保持该 Call 未执行。

### Requirement 8: Reviewer 种类与可替换

**User Story:** AS 运行时作者, I want 多类审查作为独立 Module, so that 可以增删审查而不改调用面。

#### Acceptance Criteria

1. WHEN 运行时启动, THE 运行时 SHALL 装载至少四类 Reviewer：schema、permission、freshness、intent-match。
2. WHEN 增删某一 Reviewer 实现, THE 运行时 SHALL 保持 Call / Event schema 不变。
3. WHILE intent-match Reviewer 工作, THE 运行时 SHALL 把 Call.payload 与 Intent.goal、Intent.constraints、Intent.acceptance 做字段级对照。
4. IF Reviewer 自身产出无法通过 verdict schema 的结果, THE 运行时 SHALL 将该次审查记为 reviewer_fault，并计入该 Reviewer 的连续故障次数。
5. WHEN 某一 Reviewer 连续故障次数达到该 Reviewer 配置的熔断阈值（缺省为 3）, THE 运行时 SHALL 停止自动重试该 Reviewer，并把当前 Call 草稿作为 Human Tool Call 发出。
6. WHEN Human Tool 交回通过 schema 的 payload, THE 运行时 SHALL 将该 payload 视为该次审查的 accept 等价物，并继续后续 Module。

### Requirement 9: 本地上下文编译

**User Story:** AS 计费与推理控制者, I want 每一轮 Model Call 由 Assembler 按预算编译, so that 窗口里只有当前可核对的工作集。

#### Acceptance Criteria

1. WHEN 发起 Model Call, THE 运行时 SHALL 由 Assembler 从 Store 选取 Event，按预算与每条 Event.rank 投影为请求体。
2. WHILE 编译请求体, THE 运行时 SHALL 把稳定段（工具 schema、系统约束、Intent）放在前缀，把易变段（最新 Event、检索命中）放在尾部。
3. WHEN 投影完成, THE 运行时 SHALL 把完整请求体的哈希写入对应 Event，供重放。
4. IF 预算不足以纳入 RCA₀ 档（可算观察：测试、诊断、Pin）, THE 运行时 SHALL 优先保留 RCA₀ 档 Event，再按档位向上截断。

### Requirement 10: 可复现轨迹

**User Story:** AS 分析者, I want 从日志重建当时 Model 可见内容, so that 审查与计费可复核。

#### Acceptance Criteria

1. WHEN 一条内容到达 Model 请求, THE 运行时 SHALL 已在 Store 中存在对应 Event。
2. WHILE 重放某一 seq 前缀, THE 运行时 SHALL 得到与当时 Assembler 输出相同的请求哈希。
3. WHEN 工具或 Model 产出超过内联限额的载荷, THE 运行时 SHALL 把全文写入内容寻址附件，Event 仅保留定位器与摘要字段。
4. IF 日志格式版本无法识别, THE 运行时 SHALL 拒绝装载该会话，并报告格式版本号。

### Requirement 11: 隔离承压可替换

**User Story:** AS 运行时作者, I want Isolation 作为独立 Module 且默认少碰工作区, so that 文件与 git 的打开数、inode、pack、index 锁留在可计量上限内。

#### Acceptance Criteria

1. WHEN 一条写 Call 需要相对 Pin 计算补丁, THE 运行时 SHALL 只通过 Isolation Module 读取该 Pin 上的字节并写出补丁附件。
2. WHILE 默认 Isolation 实现运行, THE 运行时 SHALL 仅用内容寻址读取与进程内补丁计算完成该 Call，并把 workspace_replicas 记为 0。
3. WHEN Isolation 报告打开文件数、git pack 读取或 index 锁等待超过其配置上限, THE 运行时 SHALL 把后续写 Call 排队，已在飞的补丁计算继续完成。
4. IF 替换后的 Isolation 实现声明需要工作区副本, THE 运行时 SHALL 仍按该实现的 meter_keys 记录副本数与锁等待，Call / Event schema 保持不变。

### Requirement 12: 主工作区仅经 Apply 落地

**User Story:** AS 运行时作者, I want 补丁默认停在附件里直到显式 commit, so that 会话期间主工作区与 git index 的打开和锁次数保持可计量。

#### Acceptance Criteria

1. WHEN Isolation 产出补丁附件, THE 运行时 SHALL 保持主工作区文件与 git index 未被该补丁改写，直到 capability 为 `workspace.commit` 的 Call 获得全部 Reviewer accept。
2. WHEN `workspace.commit` 获得 accept, THE 运行时 SHALL 把指定的非交叉补丁与已合并补丁一次性交给 Apply Module 写入主工作区。
3. WHEN Apply 写入主工作区, THE 运行时 SHALL 以主工作区当时状态为第三路，与待落地补丁再做一次 Merge；整份通过则落地，残留 hunk 发给 Human Tool。
4. WHILE 默认 Apply 实现运行, THE 运行时 SHALL 把每次落地的写入文件数与 index_lock_wait_ms 记入 Meter。
5. IF 替换后的 Apply 实现选择非交叉补丁立即落地, THE 运行时 SHALL 保持 Call / Event schema 不变，并用同一 meter_keys 记录落地次数。
