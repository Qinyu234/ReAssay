# MyAgi：理想产品与架构设计提案

**状态：** 创造性设计提案；综合 [01-requirements.md](01-requirements.md)、[02-design.md](02-design.md) 与本轮对核心原则的澄清。本文件用于打开设计空间，**不是新需求、实现承诺或技术选型**。
**目的：** 回答“MyAgi 最终应该是什么样、如何把现有原则组织成一个连贯产品”。

---

## 1. 设计核心：优化性优先，Taste 朝 Model 演化

MyAgi 的**最高优先目标是可优化性**：以合理成本持续改进 Agent 的业务表现，并保留发现问题、比较方案、替换策略和回退的能力。产品工作台、记录、权限、快照、注册和 time travel 都是服务于这件事的机制；它们不是与可优化性并列的终极目标。

### 1.1 构成原则：Taste + Model + Scaffold

系统由 Taste、Model、Scaffold 共同构成，但三者不是永久固定的职责分工。演化方向是：**模型逐步接手原先由人类 Taste 和 Scaffold 承担的工作，最终使 Taste 在运行决策中的占比接近被 Model 取代。** Scaffold 也会被不断压缩；留下来的部分应是模型无法安全、稳定地自行承担的最小运行底座。

| 成分 | 当前作用 | 演化方向 |
|---|---|---|
| **Taste** | 人类的判断、取舍、业务感觉、工具与流程设计经验 | 逐步被表达、测量、学习，并由 Model 承担越来越多；不把人类手工经验永久神圣化 |
| **Model** | 提出方案、调用能力、执行任务；当前仍需人类经验和 Scaffold 约束 | 随 post-training / SFT 与运行反馈变强，承担过去依赖人类 Taste 或专用 Skill 的工作 |
| **Scaffold** | 工具、Skill、提示、编排、验证、权限和运行时约束 | 按 Eval 结果持续删减或替换；保留精简工具箱、权限边界、记录与评测等必要底座 |

“替代”不表示让模型获得无限权力，也不表示 Goal 或业务授权消失。这里要被替代的是**人类必须亲自做的操作性 Taste 与临时脚手架**；Goal、Eval 的版本归属和授权边界仍然是清楚、可指认的外部约束。

### 1.2 运行原则：Goal → Eval → Policy Optimization

这条结构定义 MyAgi 如何改进：

| 部分 | 角色 | 稳定性 |
|---|---|---|
| **Goal** | 最小启动条件：说明这项业务要达到什么，不预先写完所有步骤 | bootstrap；业务含义改变时显式产生新版本 |
| **Eval** | **策略优化的主要目标**：判断一个行为策略是否更好地达成 Goal | policy 实验期间固定；变更 Eval 本身必须是独立、可审计的业务决策 |
| **Policy** | 被优化对象：决定模型如何使用上下文、工具、Skill、并发、验证与升级路径 | 可产生候选版本、比较、晋级、回退 |

这条链还包含两个不同的验证对象：**设计阶段验证 Goal 与 Eval 是否合理；运行优化阶段在固定 Goal/Eval 下比较 Policy。** Eval 基础设施尚未就绪，不妨碍先做 Goal/Eval 的设计审查、反例推演与证据映射；但这些审查不能冒充 Policy 已经通过可重复 Eval 优化。

设计阶段至少要形成一份 `Goal-Eval Map`，逐项连接业务价值、Goal 条款、可观察证据、Eval 判据和未覆盖风险：

| 检查面 | 设计时要回答的问题 |
|---|---|
| Goal 合理性 | 目标来自哪个真实业务需求？足够启动且能区分成功方向吗？假设和范围是否显式？ |
| 覆盖关系 | 每个关键 Goal 条款由哪个 Eval 案例或判据检查？重要失败模式是否有反例/边界案例？ |
| 证据有效性 | 判定依赖什么产物或观察？证据是否能独立核验，而不是只依赖模型自述？ |
| 判定可信度与敏感度 | 是否允许“判不了/证据不足”？不同评估者能否按同一标准复核？Eval 能否区分有业务意义的 Policy 差异，而非只产生噪声或总是同一分？ |
| 抗迎合性 | Policy 能否只优化可见分数却损害真实目标？是否保留未用于调参的案例或人工抽查？ |
| 可执行性 | 案例、评估器和人工复核成本是否可承受？目前是否能稳定运行，还是仍属于设计假设？ |
| 版本与边界 | Goal/Eval 修改后是否可追踪；哪些业务变化必须重新确认目标，而非直接算作 Policy 改善？ |

建议的设计审查顺序是：从原始业务需求起草最小 Goal → 用 Goal-Eval Map 检查覆盖与证据 → 用反例、边界案例和指标迎合攻击 Eval → 由独立评审者对少量样例试判，检查一致性、敏感度与 `unscored` 使用 → 修订并记录理由，之后才冻结版本用于 Policy 比较。不要只用 Eval 自己来证明 Eval 完整；Goal 的业务合理性还要能追溯到需求、使用者或业务结果。

可以把运行优化的核心循环写成：

```text
minimal Goal
    ↓ defines the business outcome
versioned Eval (held constant within an experiment)
    ↓ scores candidate behavior
Policy₀ → Policy₁ → Policy₂ …
    ↓ experiment, compare, promote or roll back
```

Eval 只是对业务目标的可测表达，不保证穷尽全部 Taste。模型可以提出 Goal/Eval 修订建议，但不能在同一次 Policy 实验中自行改写 Goal 或 Eval 来证明自己更好（H4）。优化报告必须比较“同一 Goal、同一 Eval、可比输入与环境”下的候选策略，并说明业务质量、成本、权限和运行复杂度的变化；判据未覆盖的情况保留未知或人工处理。

### 1.3 Dandelion：用精简工具和最小权限守住演化空间

受 PI 从小长大的方式与 SWE-bench-mini 一类可重复任务评测的启发，MyAgi 应保持**Lean Toolbox + Least Privilege**。这是可优化性在 Agent 时代的工程必要条件，不是额外的安全装饰：

- 每增加一个工具、Skill、driver、状态源或调度机制，都会增加注册、兼容、权限、恢复、上下文和调试成本；工具间的并发、取消、超时和错误处理交互还可能令复杂度高于线性增长。
- 模型越能干，已授权能力被滥用或被攻陷后可造成的损害越大；因此能力提升不能自动换来更宽权限。
- 工具集越小，越容易评测模型、理解失败、限制爆炸半径，并判断某个 Scaffold 是否已不再需要。
- 每项新增都应指出它解决了现有能力无法解决的什么问题、预期改善哪个 Goal/Eval 条款、引入什么运行时复杂度和权限范围。Eval 未就绪时，这些只是待验证的设计依据，不能声称已证明收益；收益不成立时应能移除。
- grant 应尽量绑定具体调用、资源范围、版本、预算和有效期，而不是给 Agent 一个永久的全局工具箱。

精简 toolbox 与逐调用最小授权是互补约束：工具数量减少入口和交互组合；单项 grant 限定可达资源、版本、预算与有效期。数量、资源范围、隔离强度和副作用共同影响风险，不能把权限面简化成只看工具数量。可将风险理解为一个设计启发式，而非精确公式：

```text
潜在损害 ∝ 模型能力 × 可达权限 × 副作用不可逆度 × 并发扇出 × 发现延迟
```

因此理想的正循环是：**工具少、权限小 → 行为容易测量 → Policy 更易优化 → Model 更能承担工作 → 可移除多余 Skill/流程 → 运行时和攻击面继续变小。** 最小化不是“能力越少越好”；Eval 尚未就绪时先记录新增能力的依据、预期收益、runtime 成本和授权范围，待可评时检验是否值得保留。

### 1.4 理想产品体验

> **用户给出最小 Goal；MyAgi 用稳定 Eval 比较不同 Policy；模型逐步接管人类 Taste 和 Scaffold 原先承担的工作；工具与权限只在业务评测证明必要时扩张。**

记录、快照、证据、并发和授权的职责，是让这条优化循环可重复、可比较、可回退，并避免一次优化悄悄改变优化目标。

---

## 2. 运行时机制候选：能力效应契约

能力效应契约是服务于 Policy 优化的一种候选运行时机制，不是产品最高目标或新的“大 Agent 对象”。它的价值在于让工具的权限、版本、副作用、并发和回放语义可比较、可测量、可替换，从而支持第 1 节的优化循环。

模型、Skill、文件工具、Shell、MCP 服务、人工确认、存储模块可以采用不同实现；但凡能被运行时调度的能力，都需要让运行时理解以下事实：

| 契约面 | 必须说明什么 | 它影响什么 |
|---|---|---|
| **身份与版本** | 稳定能力 ID、实现版本、接口 schema 版本、兼容范围 | 注册、版本绑定、升级、旧调用是否仍可寻址 |
| **输入与结果** | 请求 schema、结果 schema、错误类别、结果附件引用 | 校验、记录、修订、故障分流 |
| **能力与资源** | 需要的权限种类、可能触碰的资源范围、是否可能扩展触碰范围 | 授权、隔离和提交检查 |
| **效应类型** | 纯计算、快照内读写、外部只读、可重复外部写、不可逆外部副作用等 | 能否并行、是否需要确认、如何处理恢复 |
| **并发与取消** | 可并发、按资源串行或独占；取消是即时、协作式还是不可取消 | 调度、排队、父任务取消、超时语义 |
| **重放与恢复** | 可重算、使用已记录结果、只能从新分支继续、需补偿或禁止重跑 | time travel 与故障恢复 |
| **核验方式** | 哪些输出只是观察，哪些验收规则能引用这些输出 | 幻觉隔离和完成判定 |

例如：

```text
Capability: workspace.patch@3
request_schema: PatchRequest/v2
resource_scope: workspace paths declared in request
effect: snapshot_write
concurrency: isolated_branch; merge_on_apply
replay: reuse_recorded_patch_for_inspection; re-execute only on a new branch
cancel: cooperative
result: PatchArtifact + touched_paths + base_pin
```

与之相对，一个付款、发邮件或部署的能力可能声明：

```text
effect: external_irreversible
concurrency: exclusive_by(resource_key)
replay: never_repeat_without_fresh_authorization_and_idempotency_key
cancel: cannot_cancel_after_acceptance
result: provider_receipt
```

示例仅说明语义，不规定最终字段名或枚举值。

### 为什么这个支点有用

通常 Agent 框架把工具看成“函数名 + 参数”，把权限、重试、并发、历史记录、恢复分别放进互不知情的子系统。结果是：重试可能重复付款；回放可能再次发信；并行执行可能覆盖共享工作区；注册成功却没有可执行的权限边界。

能力效应契约让注册不只是“发现一个函数”，而是先声明它的**兼容范围与副作用范围**。同一份契约可以帮助：

- **注册**：拒绝 schema 不兼容、能力声明缺失或版本冲突的实现；
- **授权**：能力声明提供申请依据，但不自动授予调用权；
- **并发**：纯计算和隔离快照写可以并行；同资源外部写按 key 串行；
- **Time travel**：知道该读取旧结果、创建新分支，还是禁止自动重执行；
- **验证**：把工具输出保存为 Observation，再由核验器判断它能否满足验收条件。

**重要边界：声明不是执行强制。** 注册清单可以帮助系统规划和拒绝不兼容实现，但若实际 driver 可以越权访问文件或网络，还需要真实的进程隔离、代理或宿主 API 边界来执行限制。Windows 驱动模型可启发统一请求、分层转发、队列与完成状态；Windows I/O manager 会跟踪 IRP，并允许多个 driver 在栈中处理同一请求。[Microsoft：I/O request packets](https://learn.microsoft.com/en-us/windows-hardware/drivers/gettingstarted/i-o-request-packets)、[Microsoft：IRP queues](https://learn.microsoft.com/en-us/windows-hardware/drivers/kernel/queuing-and-dequeuing-irps)。MyAgi 借鉴的是这些边界思想，不是内核驱动的对象模型。

---

## 3. 理想产品：Policy 优化工作台

成熟后的优化工作台应回答：**哪一个 Policy 在同一个 Goal 和 Eval 下表现更好，提升来自哪里，付出了什么成本，是否值得晋级？**过渡阶段的默认工作界面可以先呈现待处理例外与可读工作记录；Eval 运行条件未就绪时，展示 Goal-Eval Map 和未评分证据，不伪造 Policy 排名。随着 Eval 成熟，再逐步启用候选比较、晋级与回退视图。

产品的核心对象可以是一份 `PolicyExperiment`：

```text
PolicyExperiment
  goal_ref
  eval_ref                 # 实验内固定
  baseline_policy_ref
  candidate_policy_ref
  model_and_scaffold_refs  # 精确版本
  input_case_refs
  environment_snapshot_ref
  grant_profile_ref        # 实验可达权限上限
  result_refs              # 每个案例的结果、成本和证据
```

实验界面优先展示：

- Goal-Eval Map 的覆盖、证据、未决项和未覆盖风险；
- baseline 与 candidate 在同一案例集上的 Eval 变化；
- 业务结果与失败类型，而不只是总体分数；
- token/费用、延迟、工具调用次数、人工介入次数；
- Policy 使用了哪些工具、Skill 和权限；
- 当前 Scaffold 是否有被模型能力替代的证据。

适合借鉴 SWE-bench-mini 的**精简、可重复任务集**思想，但 MyAgi 的 Eval 不应只有一个公开 benchmark。可维护小型公开回归集、自己的业务样例集和不参与调参的保留集；否则 Policy 可能只学会迎合可见评测。评测集版本固定后，才比较 Policy；要修改评测集，就另开 Eval 变更记录，并重跑基线。

人在工作台里不是逐步编排 Agent，而是决定 Goal 和 Eval 的业务含义、判断评测变化是否有价值，以及是否晋级候选 Policy。随着模型承担更多 Taste，常见的技能决策可以由模型完成；人逐步从“每次告诉它怎么做”转为“定义何谓做好，并处理评测未覆盖的变化”。

### 3.1 运行一个具体工作项

用户可以在自己的自由探索界面里阅读、提问、搜索和试验；当希望 Agent 做一件可追踪的工作时，就创建一个**工作项**。工作项保存原始需求、被确认的意图配置、工作区快照、授权、运行分支、验收结果和最终产物。

用户不必先决定要启动几个 Agent、用哪种图引擎、每步如何连接。系统可以按当前模型与能力逐步推进；需要并行时，它把可隔离的子任务展开为并发分支。

### 3.2 Goal、Eval、Policy 和授权分开

运行时保留原始输入。`Goal` 保持最小，只说明需要达成的业务结果；围绕 Goal 的可测判据进入独立版本化的 `EvalSpec`。设计阶段就要验证 Goal 是否锚定真实业务价值，以及产品 Eval 是否覆盖并能有效验证 Goal。模型可以协助起草两者，但模型起草不等于业务确认。一次 Policy 实验期间，Goal 与 Eval 固定。

设计审查形成 `Goal-Eval Map`：每个关键 Goal 条款映射到业务来源、可观察证据、Eval 案例/判据和已知未覆盖风险。审查正例、反例和边界案例，检查判据能否复核、是否保留 `unscored`、以及 Policy 能否迎合指标。该映射和桌面推演可在 Eval 运行设施未就绪时先行；它们用于完善设计，不表示已经可以重复评分或声称 Policy 提升。

```text
Goal
  source_ref
  outcome
  unresolved[]

EvalSpec
  goal_ref
  goal_eval_map_ref
  cases[]
  criteria[]
  evaluator_refs[]
  held_out_cases[]

Policy
  model_route
  context_strategy
  tool_and_skill_selection
  concurrency_and_retry
  verification_and_escalation
```

系统应把模型提出的 Policy 变化和能力选择记录为候选；它们不是授权。Goal 的每项关键描述应能回到原始需求出处；不确定的假设进入 `unresolved`，不自动伪装成已确认条件。Eval 的判据、案例、评估器与版本也应可指认，以免优化过程中悄悄移动目标。

权限由另一份 grant 表达，并且受调用范围约束：

```text
Grant
  issuer
  capability_id@version_range
  resource_scope
  valid_for_work_item_or_call
  budget_or_use_limit
  expires_or_revocation_event
```

这样“Goal 已确认”“Eval 已确认”“Policy 表现更好”“本次调用获得授权”是不同状态。授权不能由 Eval 得分或 Policy 候选自动推导。人可以预先授权常见、低风险、范围清楚的动作；边界外或高影响动作才停下来请求决定，不必把每个无害读取都变成一次打断。

### 3.3 工作进行中：隔离试做，让冲突可见

每个工作项从明确的 `view_id` / `snapshot_ref` 开始。一个 Agent 需要并行拆工时，子任务继承只读基线和有限预算，各自在私有变更分支中工作；子任务不直接争抢主工作区。

运行时保留一条单调递增的事件日志，同时用 `parent_id`、`caused_by`、`branch_id` 表达因果关系。**日志序号表示落库顺序，因果链接才表示谁导致了谁**；时钟读数用于测量等待和排序参考，不冒充因果证明。

建议运行时按能力效应和资源 key 调度，而不是给所有任务一把全局锁：

- 独立模型请求可以异步并行；共享 token / 费用预算以额度分配，防止子任务各自超支。
- 已确认的两层 batch 策略可继续使用：缓冲、封批、提交；提交后的批不再被追加。
- 读请求绑定它看到的快照和接口版本。
- 快照内写入落在私有变更分支；互不冲突的 diff 可合并。
- 同一资源的冲突写入暂停并留下双方基线、读集、写集和差异，进入审计/裁决。
- 不可快照化的外部副作用使用自己的并发 key、幂等键、授权与补偿策略；“工作区可回滚”不意味着“世界状态可回滚”。

这种“分支试做、证据汇总、单独落地”的协作模式，是把并发 Agent 变成**受控的投机执行**，而不是多个 Agent 共写一份活工作区。

### 3.4 完成时：交付证据包，而不是一句完成声明

工作项最后展示：

1. 修改产物与可审阅 diff；
2. 哪些验收条件已通过、哪些未通过、哪些尚无证据；
3. 每个通过项对应的 Observation / Verification；
4. 实际使用的模型、工具与 driver 版本；
5. 未解决假设、冲突裁决和外部副作用；
6. 下一步可执行动作，例如应用 patch、继续处理缺失证据或留待人工。

只有显式的 apply/commit 请求才能把已审查补丁落到主工作区。**完成状态由 Eval 条件和证据推导，不由模型自行写入。**这与 OpenAI Agents SDK 对工具调用逐次运行 guardrail、而不是只检查最初输入和最终回答的做法有一个值得借鉴的共同点：关键检查要放在实际执行边界上。[OpenAI Agents SDK：Guardrails](https://openai.github.io/openai-agents-python/guardrails/)。MyAgi 的差异化目标可以是把“执行前阻断”进一步连到“执行后证据与 Policy 评测”。

---

## 4. Time travel：一个产品能力，多个操作语义

我建议把“time travel”对用户呈现为时间线与分支，而内部先固定语义、后选底座。至少需要分清：

| 用户动作 | 行为 | 是否产生新副作用 |
|---|---|---|
| **检查历史** | 查看某次调用当时的目标、授权、快照、工具版本、输入和输出 | 否 |
| **恢复视图** | 把工作区投影到已知快照用于查看/测试 | 对外部世界无；仅创建本地工作区视图 |
| **从此分叉** | 复制某个历史点的状态引用，在新分支继续 | 只有后续明确执行时才有 |
| **重放记录** | 按日志重建当时的运行状态，读取已记录的模型/工具结果 | 否；不重新调用外部能力 |
| **重新执行** | 从历史点再次调用模型/工具/服务 | **是或可能是**；需要新的预算、权限和副作用提示 |

成熟方案之间语义确有差异。LangGraph 将 time travel 分为 replay 与 fork；其 replay 会重新执行检查点之后的节点，包括 LLM 和 API 调用，所以结果可能不同。[LangGraph：Use time-travel](https://docs.langchain.com/oss/python/langgraph/use-time-travel)。Temporal 则把工作流事件历史作为恢复依据，重放工作流逻辑以恢复状态，并从历史事件提供已完成 Activity 的结果。[Temporal：Event History](https://docs.temporal.io/encyclopedia/event-history)。两者不是互斥的“谁更好”，它们优化的是不同执行模型。

因此理想产品不应把一个“Replay”按钮同时用于查看原结果和重新发起副作用。UI 至少应提供**查看记录 / 从此分叉 / 重新执行**三个明确动作；重新执行前显示权限、成本和不可逆效应。内部可以组合事件日志、检查点、快照与外部耐久执行引擎，但逻辑契约不要泄漏这些实现差异。

### 一个重要约束：恢复保证由能力声明决定

每条能力要声明重放语义。例如：

```text
pure calculation       → 可重算
model request          → 可读已记录回复；再次调用是新执行
snapshot file read     → 绑定历史内容 hash；可从附件恢复
snapshot file write    → 恢复为 patch/diff，不改写历史分支
external read          → 可重放记录结果；刷新读取是新观察
external irreversible → 不自动重放；再次执行需新授权
```

所以 time travel 不等于“所有东西都能倒带”。它是**知道哪些能回到过去、哪些只能开新分支、哪些必须补偿而无法撤销**。

---

## 5. 模块与接口：固定内核、丰富的动态契约

### 5.1 固定模块：浅接口，深逻辑

适合固定在核心中的职责，是框架必须长期保证的语义：

- 接受统一的结构化调用；
- 为每次操作绑定工作项、快照和已批准的 capability version；
- 写入可追溯事件，并保留来源、因果和附件引用；
- 在副作用发生前执行授权与 effect policy 检查；
- 以验收条件和证据导出完成状态。

这些模块向内部提供少数稳定操作，让复杂仲裁与状态转换留在内部。可以保留当前单入口和 Metronome 设计作为一个实现切片，但不要求所有 Agent loop 永远按某种通用 loop API 运转。

### 5.2 动态模块：深接口，浅逻辑

深接口不意味着庞大的继承类。建议拆成**小型可组合的 facet**，由 manifest 描述实现具备哪些部分：

- `invoke(request) -> result`
- 可选 `cancel(handle)`
- 可选 `inspect_effect(result) -> observed_effects`
- 可选 `verify(evidence, acceptance_rule) -> verdict`
- 可选 `compensate(receipt, grant) -> compensation_result`

契约表达得深，实际实现保持浅。实现没有声明的 facet 就不能被假定具备。例如：没有 `compensate` 不代表框架能回滚外部操作；声明有 `cancel` 也必须写清它能保证到哪个阶段。

注册生命周期可以概念化为：

```text
discover → validate manifest → approve/install implementation
         → bind exact version to call → check grant → invoke
         → record observed effect → verify → retain / supersede
```

**注册表负责身份、版本、契约兼容和可发现性；授权系统负责“这一次能不能做”；执行后记录负责“它实际做了什么”。** 三者不应合成一个 `enabled=true` 开关。

### 5.3 Skill 与可执行能力分开治理

Skill 是**上下文资产**：提示、领域约定、可选工作方法。Tool/Driver 是**执行能力**：可以读取或改变外部资源。可以让二者都被发现、版本化和跟踪，但 Skill 不应自动授予 Tool 权限，Tool 注册也不强迫模型在每次请求都加载所有说明。

理想的 skill 目录能告诉用户：它从哪里来、适用于什么任务、提供哪些模型可见说明、关联哪些 capability、上下文成本多少、是否与当前模型/harness 兼容。框架应优先兼容常见 harness 和 tool 协议；只有反复出现的真实问题才值得变成 MyAgi 自己的 Skill 约定。

---

## 6. 架构草图

```text
┌──────────────────── Workbench ───────────────────────┐
│ Goal · Eval · Policy experiments · Results/ablation │
│ Work items · Timeline · Evidence · Human decisions   │
└────────────────────────┬──────────────────────────┘
                         │ typed request / decision
┌────────────────────────▼──────────────────────────┐
│          Fixed Optimization + Work Kernel          │
│ Goal/Eval pins · Policy compare/promote/rollback   │
│ Event/evidence writer · Grant check · Effect gate  │
│ Snapshot pin · Eval outcome derivation            │
└──────────────┬───────────────────────┬────────────┘
               │                       │
┌──────────────▼──────────┐  ┌─────────▼────────────┐
│ Dynamic Policy modules  │  │ Capability registry  │
│ model / context /       │  │ tool / MCP / shell /  │
│ skill / routing /       │  │ filesystem / service │
│ concurrency / verifier  │  │ adapter / human tool │
└──────────────┬──────────┘  └─────────┬────────────┘
               └───────────┬───────────┘
                           │ effect-aware requests
┌──────────────────────────▼────────────────────────┐
│ State substrate: event history + artifacts +       │
│ immutable snapshot/diff references + branch refs   │
└────────────────────────────────────────────────────┘
```

这是**概念依赖图**，不是要求现在建四个服务。尤其在 PI 式小步生长中，内核可以先由一个进程和几个普通 Python 模块实现；当某个替换点真实出现时，再把它提升为注册边界。

---

## 7. 逐步长成理想产品的路线

当前仓库已有 Record、I/O gate、Metronome、Workspace/Registry 和 sandbox 拒绝机制。让“可优化性优先”落地，需要区分设计验证与运行时 Eval 基础设施：**Goal/Eval 的合理性现在就进入设计审查；Policy 的可重复优化环在评测条件成熟后再交付。**不从全功能架构图反推代码：

### A. 设计阶段验证 Goal 与 Eval

- 把真实业务需求映射到最小 Goal，记录成功含义、范围、来源和未决假设；最小不等于含混。
- 建立 `Goal-Eval Map`：每个关键 Goal 条款对应可观察证据、候选判据、正/反/边界案例和未覆盖风险。
- 桌面推演 Goal 是否合理、Eval 是否覆盖核心结果、证据能否独立核验、是否允许“判不了”，以及 Policy 是否可能迎合指标。
- 记录 Goal/Eval 的版本和设计理由。此阶段的审查和手工样例是设计验证，不宣称已具备可重复运行的 Eval 基础设施。

### B. 继续当前运行计划，并采集可追溯样本

- 输入自然语言与仓库/工作区快照；保留原文、Goal/Eval 草案版本和未决假设。
- 执行一个小型受控读/写/测试回合；主工作区提交由单独动作完成。
- timeline 区分 request、proposal、tool call、observation、verification、commit。
- 收集真实产物、失败案例、人工判断及判定上下文，为检查/修订 Goal-Eval Map 提供证据。
- Eval 执行尚未成立的项目显示 `ungraded`、`human_pending` 或明确标记的 `proxy`；未知状态保留，模型声称不自动计分通过。

### C. 条件成熟后交付最小 Policy 优化闭环

- 选一组可复现的小型案例与环境；确认判据、证据、版本、`pass / fail / unscored` 语义和重复评测一致性。
- 固定 Goal、Eval、Model/环境和权限上限，记录 baseline Policy 的结果、成本、失败与权限使用。
- 每次只改一个 Policy 决策形成 candidate，做 paired comparison；保留未参与调参的案例检查过拟合。
- 支持候选晋级、拒绝和回退；Policy 不可修改它正在优化的 Goal/Eval。
- 自动化范围以实际收益决定，不先建完整平台。

### D. 将工具注册升级成 effect-aware capability

- 先给现有内置工具和一个外部适配器定义 manifest。
- 绑定工具 schema 版本、driver 实现版本和每次调用的 grant。
- 声明每类工具的并发、取消、重放和副作用语义。
- 注册失败、schema 不兼容、权限不足和执行器不可用都产生不同可诊断结果。

### E. 加入 Policy 分支、time travel 与有界并发

- 在固定 Goal/Eval/输入/环境下分叉 Policy，让候选实验隔离运行并可比较。
- 子任务继承快照 pin、接口版本和预算上限，独立产出 patch/evidence。
- 单写者追加记录，多路调用并行完成；事件包含父子因果关系。
- 用真实 provider 账单与延迟数据验证两层 batch、队列水位、失败分流。
- 最后比较 WAL/event-sourcing、checkpoint/fork、COW snapshot、耐久执行系统等底座；只对 Eval 证明有收益的资源类型引入锁、合并或独占队列。

---

## 8. 明确保留为选择题的事项

本提案有意不替用户决定：

1. Time travel 底座选 LangGraph checkpoint、Temporal 类耐久执行、WAL/event log、COW 工作区，还是组合方案。
2. 任务执行采用显式 DAG、树形协作、松散事件驱动，还是仅固定一条最小主循环。
3. 动态 capability 的 manifest 使用 YAML、Python 描述符、MCP schema 扩展，还是兼容多个来源后规范化。
4. snapshot/diff 的主存储与本地 Git 的衔接方式。
5. 何种风险级别需要每次审批，何种能力可以用户预先授权。
6. bootstrap agent 的意图配置如何确认、修订和迭代。

先冻结以上**语义边界**，再拿两三个真实工作案例比较这些方案。选择标准是：哪个使替换和改进局部化，同时让错误、成本和恢复行为更容易定位；如果更改一项策略迫使相邻层共同修改，边界就值得重审（`R-4.2`）。

---

## 9. 我认为最接近你理想产品的产品画像

你打开 MyAgi，首先看到的不是工具清单或流程画布，而是**当前哪些 Policy 正在被比较、它们相对固定 Eval 的表现、成本和权限 footprint**。你给出最小 Goal；MyAgi 保留 Goal 和 Eval 版本，选一个小型可重复任务集；模型提出 Policy 改动；候选在相同输入、环境和权限上运行。你可以看见它是否更好、为什么、增加了哪些工具或复杂度，再决定晋级、继续实验或回退。

真实工作项是优化循环的运行样本。Agent 能自己选择方法、按需加载 Skill、调用已注册并版本固定的能力，也能在隔离分支中并行试做。你不用监督每个动作；系统保存足够的请求、观察、结果和证据，以便确认 Eval 结论，或从历史状态另开实验。

随着 Model 变强，MyAgi 会主动寻找哪些人类经验、Skill、提示和执行步骤已经不再贡献 Eval 增益。它可以提出移除或收窄它们，再用固定的评测和最小权限验证；有收益就晋级，没有收益就恢复。这使人类操作性 Taste 的逐步退出成为**可测的产品演化目标**，而不是一段愿景文案。

理想循环是：**最小 Goal → 稳定 Eval → 多个 Policy 候选 → 隔离评测 → 选择晋级 → 删除不再必要的 Scaffold**。Lean Toolbox 和 Least Privilege 使模型越来越能干时，系统仍保持可评、可控、可优化。
