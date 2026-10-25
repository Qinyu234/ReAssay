# MyAgi 设计共识（合并稿）

**合并时间：** 2026-10-24
**来源版本：** v0.1（Seed.md）、2026-10-24（其余三份）
**状态：** 持续讨论中，核心抽象尚未定稿

> 本文由以下四份归档文档合并而成，每段末尾标注原始出处：
>
> | 来源 | 原文 |
> |---|---|
> | `Seed` | `docs/archive/Seed.md` |
> | `研究` | `docs/archive/open-source-agent-research.md` |
> | `需求` | `docs/archive/constraint-first-agent-requirements.md` |
> | `设计` | `docs/archive/constraint-first-agent-design.md` |
>
> 合并只做去重、归并主题、修正交叉引用，未新增或删除实质结论。原文保留不改动。

---

## 目录

1. [项目定位与核心目标](#1-项目定位与核心目标)
2. [四份文档的关系](#2-四份文档的关系)
3. [设计原则](#3-设计原则)
4. [核心设计立场：结果必须，过程自由，逻辑清晰](#4-核心设计立场结果必须过程自由逻辑清晰)
5. [抽象候选：先观察问题，再决定是否存在一等对象](#5-抽象候选先观察问题再决定是否存在一等对象)
6. [架构审查方法：Addition + Filter + Cost](#6-架构审查方法addition--filter--cost)
7. [工程约束：上下文、Skill、数据结构、快照与审查](#7-工程约束上下文skill数据结构快照与审查)
8. [能力注册表与引用地图](#8-能力注册表与引用地图)
9. [开源 Harness 对照研究](#9-开源-harness-对照研究)
10. [逆数学 Big Five：长期状态的分级尺子](#10-逆数学-big-five长期状态的分级尺子)
11. [四条工程抱怨 × 现成机制对照](#11-四条工程抱怨--现成机制对照)
12. [约束优先 Agent 运行时：规格](#12-约束优先-agent-运行时规格)
13. [约束优先 Agent 运行时：设计](#13-约束优先-agent-运行时设计)
14. [从原则反推的落地设计](#14-从原则反推的落地设计)
15. [接下来的实践方案](#15-接下来的实践方案)
16. [当前开放问题](#16-当前开放问题)
17. [来源索引](#17-来源索引)

---

## 1. 项目定位与核心目标

MyAgi 是一个 **Wish Box with Pay**：以可优化性为设计理念，以真实任务的成本、效率、稳定性和验收结果为依据，持续改善实现愿望的能力。

不追求一次性设计完美的 Agent 框架，而是构建能够修改、替换、组合、拆解和验证的系统。

核心问题不是：

- 应该采用什么最完整的 Agent 架构？
- 应该预先定义多少种组件？
- 如何让 Agent 显得更像人？

而是：

- 如何用更低的成本实现真实业务目标？
- 如何发现当前实现的瓶颈？
- 如何自由尝试不同实现，并验证哪一种更好？
- 如何确保优化不会破坏意图、权限和正确性？
- 如何让架构本身不成为持续优化的负担？

*（出处：`Seed` §1）*

**原始问题意识（用户四条抱怨，保留原话要点）**：*（出处：`Seed` 末段、`研究` 各节开头）*

1. 反对宣传上的「人性化」：Agent 是被迫上下文连续，上下文永远够用而非连续优先；API 调用应始终在本地构建上下文。大部分抽象不需要；ML 时代最关键的是**实验、参数、框架、反馈**。受控预算的自由策略优于死路径，但业务水平（约 95 分）必须对路径剪枝。task + executor 是直观区别，但实践中耦合很强。
2. 使用上非透明软件不便：能迅速定位接口的只有自己的脚本、skill 和某些 hook；工程上无法进行流程优化，「Agent 默认不允许优化」太弱。长期意图需要的是 watchdog、lint、编译器说的 fingerprint，而非一次性 hook。对抗式审查是 Agent 工程的精髓。数据结构应被严重限制，确认与纠正器无比关键。插件式赞同但接口必须简单——开源社区是 zero trust 时代，开源的只应是思路和数据。历史与版本管理要求保留快照和可复现 LLM 行动（足够分析的内容）。Client 应按收费策略优化：prefix 不必完全相同，可调换的内容按定价与自建推理端具体计算。
3. 同会话切换上下文除了手动更应主动：手动管理上下文和切项目对人的 working set 很差；已经能忍受「不够记住」，也不需要全部记住。
4. 搜索和数据格式在现代极度重要（已处于情绪与虚假信息的洪流中）；逆数学 Big Five 是「人类认知的极限」这一观点值得继续研究。

---

## 2. 四份文档的关系

原来的四份文档是同一条论证链的不同环节。合并后按「原则 → 证据 → 规格 → 设计」排列：

```mermaid
graph LR
    A["Seed：设计共识与原则"] --> B["研究：开源对照与 Big Five 分档"]
    B --> C["需求：约束优先 Agent 运行时规格"]
    C --> D["设计：约束优先 Agent 运行时设计"]
    D -.->|需求/设计回溯| B
    D -.->|实验结论回流| A
```

- `Seed` 给出立场与候选抽象，明确「尚未确定代码基线」。
- `研究` 把四条抱怨映射到开源项目的实际机制，提供 `Seed` 中 Big Five 线索的经验支撑。
- `需求` 把立场收敛成一份可验收的运行时规格（12 条 Requirement）。
- `设计` 把规格落成模块、接口、数据模型、正确性性质、错误处理与测试策略。

> 注意：`需求` 与 `设计` 描述的运行时只是**一个候选落地形态**（constraint-first-agent），不是 MyAgi 的最终架构。`Seed` 与 `需求` 都明确「核心抽象尚未确定」「实现语言、模型供应商、编排框架不在范围内」。

---

## 3. 设计原则

*（出处：`Seed` §2；与 §4 的六条设计立场互补，此处保留最细的操作性表述）*

### 3.1 零强迫抽象

只引入当前有实际收益的抽象。抽象可以随时被合并、拆分、替换或移除。概念上重要，不代表它必须成为独立的类、接口、服务或一等对象。Task、Executor、Clock、Client 等都需要接受同样的审查。

### 3.2 E2E 优先

先保证可验证的端到端行为，再决定内部实现。优先使用真实任务建立基线，测量成功率、成本、延迟、失败模式和维护成本。不要因为某种架构看起来优雅，就默认它更好。

### 3.3 真实性与正确性

严格区分：

- 模型声称发生了什么；
- 系统实际执行了什么；
- 哪些结果已经验证；
- 哪些结果仍然未知。

LLM 的自然语言不能代替执行证据。任务完成、权限批准和验收通过都需要明确的判定依据。

### 3.4 可追溯与可纠错

保存重要的决策、执行记录、证据、快照和历史纠正。不仅记录最终结果，还应尽可能保留足以分析模型行为的输入、请求参数、工具执行结果和相关环境信息。

### 3.5 受控自由

在人类无法持续介入的任务中，允许 Agent 在预算和约束内探索不同策略，而不是预先规定所有执行路径。但业务质量必须有下限。探索自由不等于放弃验收、权限和风险控制。

### 3.6 JIT 式架构演进

假设模型会逐渐变得更智能、更便宜，避免围绕当前模型的暂时缺陷建立过度复杂的永久架构。在实际需求出现时再引入必要机制，并尽可能保留替换和回退的能力。

### 3.7 人类交互

统一交互入口，减少用户在对话、项目、工具和界面之间切换的负担。系统应主动帮助用户管理工作集和上下文，但不能为了便利隐藏关键风险、不确定性或授权边界。

---

## 4. 核心设计立场：结果必须，过程自由，逻辑清晰

*（出处：`Seed` 同名小节）*

### 4.1 不迷信单一最优指标

预算是弹性的。成本、延迟、质量、稳定性等指标之间存在权衡，不存在脱离具体业务的普遍最优解。因此 MyAgi 不应执着于把某一个指标优化到极致，而应当明确：

- 当前优化服务于什么业务理由；
- 哪些改进确实有价值；
- 哪些代价已经不值得继续承担；
- 哪些条件意味着优化必须停止、改变方向或回退。

不要求每个指标都有唯一最优值，但要求重要的优化决策有理由，明显不值得继续的路径有明确的停止依据。

### 4.2 结果必须，过程可以自由

业务目标、约束和验收结果需要明确。实现路径则可以灵活调整：Agent 可以尝试不同模型、工具、执行策略和工作流程，只要最终结果符合要求，且没有违反必要的安全与权限边界。

不应为了维持固定流程而牺牲效果，也不能用过程看似合理来代替结果验证。

### 4.3 理解比宏大更重要

让人能够理解系统正在做什么、为什么这样做，以及别人为什么作出某项决定，比单纯完成一个宏大的系统更重要。

系统应帮助人理解意图、依赖、决策、证据和变化，而不是迫使人学习越来越多的内部抽象。可追溯性不仅是保存日志，也包括让人能够重建决策过程、理解失败原因并纠正系统。

### 4.4 抽象要少，逻辑要简单

复杂逻辑可以存在，但必须有明确理由，并且由开发者负责维护。日常使用的接口、流程和操作应尽可能简单。复杂性不能仅仅从一个模块转移到另一个模块，最终让用户承担更多理解成本。

每一层设计都应说明 Addition / Filter / Cost（见 §6）。如果收益无法解释，或者代价超过实际价值，就不应仅仅因为架构看起来完整而引入它。

### 4.5 优化需要理由，也需要停止条件

MyAgi 不追求无限优化。每项重要优化都应有明确动机、可观察的收益和合理的停止条件。当收益递减、风险增加、复杂度失控，或现有方案已经足够满足业务要求时，应允许停止、回退或采用更简单的方案。

停止优化不等于证明当前方案绝对最优，而是判断继续投入已经缺乏足够的理由。

### 4.6 架构服务于理解与演进

Task、Executor、Client、引用地图、Hook 等都只是候选工具，不是必须完成的架构清单。抽象应由真实项目中的问题推动，并通过端到端实验验证其必要性。

最终目标不是建立一个拥有最多能力的 Agent 框架，而是建立一种让人和 Agent 都能理解、修改、验证和持续改进系统的工程方式。

---

## 5. 抽象候选：先观察问题，再决定是否存在一等对象

*（出处：`Seed` §3；与 `研究` §1.4 的实证结论合并）*

目前尚未确定 MyAgi 的最终核心抽象。

### 5.1 Task

Task 是一个候选概念，而不是已决定必须存在的类。需要区分三种可能含义：

- 业务意图：目标、约束和验收条件；
- 可持续推进的任务实例：拥有独立状态、历史、依赖和生命周期；
- 调度单元：被排队、执行、重试或取消的工作。

这些含义不一定需要由同一个对象承担。

**实证补充**（`研究` §1.4）：task/executor 作为概念边界有用；但作为**进程边界**，必须共享工作区、权限、预算与可复现日志。强行解耦会丢掉「世界状态」（后台任务、未提交 diff、跑着的测试）。Qwen-code 压缩后显式注入 `<background-tasks>`，正是在补这个耦合。子代理治理可分四型：继承（权限/模型从父来）、协议（wire 契约）、隔离（独立 session）、监督（omp advisor 独立盯主代理）。

### 5.2 Executor

Executor 暂时用于描述可执行的能力，但不预设所有 Executor 必须继承同一个基类。一个 Executor 可能是普通函数、工具调用、Agent Session、外部进程，或具有独立生命周期的执行服务。

真正需要验证的是：哪些行为需要统一契约，哪些只需要普通函数或现有框架机制。

### 5.3 Client

Client 的主要职责是模型 API 请求层的成本与请求策略优化，而不是 task-aware routing。候选研究方向：

- Prefix 缓存的计价与命中优化；
- 缓存断点、有效期及相关请求策略；
- 不同 API 的调用计价方式；
- Provider Batch 与本地调度的结合；
- 请求内容、模型选择和推理端能力之间的成本权衡。

具体策略需依据实际 Provider 的定价与 API 行为，通过实验验证。**不能假设语义相近的请求一定具有相同的推理结果。**

**实证补充**（`研究` §2.5）：前缀缓存工程已分三档——数据结构稳前缀（omp：StablePrefix 冻结 system+工具字节、AppendOnlyLog、改写只 trim 到最长稳定前缀、fork 继承 cache key）、协议无关断点（OpenCode CachePolicy 默认 3 断点，仅 Anthropic/Bedrock 打 wire 标记）、会话亲和（Codex/Kimi/Qwen 用 `prompt_cache_key` 或 `metadata.user_id` 钉缓存槽）。用户的判断正确：prefix 不必字节级相同，计费端只认「提供方认为可复用的前缀」。工程上要做的是：稳定段尽量不动、易变段放最后、对任意调换不敏感的内容按定价决定是否保持顺序、缓存读/写分开记账、辅助调用分角色记账。自建推理端时用 usage 锚点而非 chars/4。

### 5.4 Clock

Clock 暂时代表异步协调、等待、唤醒和并发管理这一类问题。它是否需要成为独立抽象，取决于实际任务是否需要跨时间、跨进程恢复，以及是否出现重复的协调复杂度。

### 5.5 Human

Human 可以通过工具接口参与任务，但不预设它只是一个普通的同步函数。若涉及主动请求用户输入、异步等待、响应关联和任务恢复，需要进一步研究独立请求记录与生命周期。

`user_id` 是身份标识，不等于授权。敏感操作必须由可信机制验证身份、授权范围和实际批准结果。

**落地形态参考**（`需求`/`设计`）：Human 作为 Caller 的三种取值之一，与 Model、Tool 走同一调用面；capability `human.fill` 是等待人类填回结构化 payload 的工具调用。

---

## 6. 架构审查方法：Addition + Filter + Cost

*（出处：`Seed` §5；与 §4.4 合并去重）*

这是 MyAgi 的候选架构审查原则。每增加一层，都要同时回答：

**Addition：增加了什么？** 新的能力、保证、状态、协调机制或可观察性是什么？

**Filter：舍弃或限制了什么？** 哪些信息不再进入上下文？哪些能力不再暴露？哪些策略被排除？哪些实现细节不再要求调用方理解？

**Cost：增加了什么负担？** 新增了多少实现、状态同步、接口、依赖、理解和维护成本？

进一步还需要回答：

- **Evidence**：什么实验能够证明这项设计有效？
- **Reversibility**：未来能否合并、替换或移除它？

分层不是单纯分配职责，而是重新分配能力、信息、自由度和复杂度。如果某个抽象没有隐藏重要变化、提供独立管理能力或降低实际复杂度，就应重新考虑它的存在价值。

---

## 7. 工程约束：上下文、Skill、数据结构、快照与审查

### 7.1 上下文与模型调用

*（出处：`Seed` §6；`研究` §1.1、§3）*

上下文的目标是当前任务够用，而不是尽可能保持连续。

- 每次模型请求应由系统明确构建所需上下文。
- 历史可以被检索、裁剪、压缩和重建。
- 不要求模型记住所有历史。
- 系统应主动判断何时恢复或切换上下文。
- 重要意图需要长期维护，但不意味着所有对话必须长期保留在模型输入中。

需要进一步实验的内容：上下文选择、历史快照、主动切换、检索质量，以及这些策略对成本和任务成功率的影响。

**研究结论**（`研究` §1.1）：宣传层常说「记住你、理解你、连续对话」，工程层全部在做同一件事——窗口有限，必须本地决定这一轮喂什么。「连续性」是预算决策的副作用，而非产品目标。

**主动切换的粒度是「工作集」而非「人格连续性」**（`研究` §3）。工作集包含：

1. 当前目标（1 个）
2. 打开的约束（lint 规则、接口契约、禁止改的目录）
3. 最近可验证观察（测试、诊断、diff）
4. 长期决策的指纹（架构选择，结构化，非散文）

超过这个集合就切：新 task session、新 sandbox，或把旧段变成只读快照。Agent 把窗口拿去模仿连续性，会挤掉人正在维护的那几条关系。

### 7.2 Skill、工程约束与纠错

*（出处：`Seed` §7）*

Skill 是人类直接编写、阅读和复用的能力单元，因此应具有严格规范，同时保持低成本开发。候选流程：

1. Agent 根据真实任务和已有能力生成草稿。
2. Lint 检查模板、元数据、链接和依赖。
3. 自动化测试检查行为与验收条件。
4. 人类审查意图、风险、边界和维护价值。
5. 正式发布确定版本，并保留历史与回退能力。

人类不必逐字编辑每个 Skill。理想情况是 Agent 负责起草和机械修改，人类负责审稿与关键决策。

关键状态应使用受约束的数据结构，而不是只依赖自由文本。纠正机制需要能够关联具体对象、规则、证据和历史版本。

Hook、Watchdog、Lint、Fingerprint 都是候选机制，用于维持长期意图、检测变化或验证约束；是否引入取决于实际需求。

### 7.3 快照、复现与 Zero Trust

*（出处：`Seed` §8；`研究` §2.3、§2.4）*

Git 继续用于代码版本管理，但不必承担全部历史记录职责。MyAgi 需要研究如何保留：

- 代码与相关文件的快照；
- 实际模型请求和参数；
- 工具调用及真实执行结果；
- 相关环境与依赖版本；
- 验收证据、纠正记录和重要决策。

目标是让一次 LLM 行动足以被分析，并在可能时进行重放或近似复现。不能保证远程模型在相同输入下必然返回完全相同的结果，因此需要区分**精确重放、近似复现和证据分析**。

开源组件可以提供思路、代码和数据，但不因其开源身份而自动可信。接口应当简单，权限和副作用需要通过实际机制约束。

**可复现所需最小集合**（`研究` §2.4）：

- 发给模型的完整请求（含工具 schema、system、当时的文件快照哈希）
- 模型原始响应
- 工具入参与出参（大输出落盘 + 指针）
- 环境指纹（cwd、git HEAD、依赖锁文件）
- 预算与缓存命中

聊天气泡不够。相关工程细节直接服务于「分析师能重放」：孤儿 tool_use 必须补配对结果；多进程写同一会话要租约；大输出落盘并只留定位器；格式版本不认识宁可拒绝。

### 7.4 搜索、数据与信息质量

*（出处：`Seed` §9；`研究` §4.1）*

搜索、来源追溯和结构化数据是 Agent 能力的重要基础。系统应尽可能区分：

- 事实与推断；
- 假设与已验证结论；
- 原始来源与模型生成内容；
- 当前信息与过时信息；
- 已执行行为与模型声称的行为。

数据格式上的共识：Markdown 表格、带行号的代码、枚举参数、JSON schema、事件日志。自由散文是信息洪流的载体。对抗虚假信息的工程手段是：来源指针、可复现轨迹、第二系统校验。

编码 Agent 里，搜索质量直接决定下一跳（Aider repo map、SWE-agent 搜索上限 50 条、Context Mode FTS5/BM25、Continue TF-IDF+embedding）。七家 harness 内部几乎都没有把向量 RAG 当核心，这是明确空位。

> 关于「逆数学 Big Five、博弈论与谓词逻辑之间的联系」：原 `Seed` 将其作为研究线索（从目标性质反推必要能力，用明确条件表达约束，再通过实验检验实现是否充分），并声明**属于设计启发，而非已证明的数学对应关系**。目前 `研究` 已把 Big Five 收敛为五档存在许可分级（见 §10），这是四份文档中唯一形成结论的部分；博弈论与谓词逻辑的联系仍停留在线索阶段，未展开。

---

## 8. 能力注册表与引用地图

*（出处：`Seed` §4）*

MyAgi 的候选方向是：参考注册表思路，建立一张描述能力、引用、组合和依赖关系的地图。地图不仅回答「有哪些能力」，还要回答：

- A Executor 使用了哪些 Executor？
- 为什么需要这些依赖？
- 哪些契约和文档解释了依赖关系？
- 修改 B 后，哪些上层能力需要重新检查？
- 哪些关系是组合、调用、实现或真正的继承？

Bash、Human、Model 是最初值得研究的基础能力节点。但它们不一定需要共享相同的实现基类。地图负责表达关系，节点保留独立演化的自由。

**初始原则：**

1. 关系必须可定位、可检查。
2. Wiki 文档通过链接连接相关能力、实现、决策和测试。
3. 依赖关系与继承关系必须区分。
4. 不预先建设复杂图数据库；先用文件、链接和少量结构化元数据验证价值。
5. 当关系能够支持变更影响分析、复用和纠错时，再考虑扩展。

> 本节采用「文件 + 链接」而非图数据库，符合 §3.1 零强迫抽象：注册表本身也必须先证明收益。

---

## 9. 开源 Harness 对照研究

*（出处：`研究` §0–§4，来源清单见 §17）*

### 9.1 研究范围与方法

按「能看见源码、能对照机制」筛选对照对象：

| 层 | 项目 | 角色 |
|---|---|---|
| 终端 harness | Codex CLI、OpenCode、oh-my-pi (omp)、DeepSeek Harness (dsh)、Kimi Code、Qwen Code、Gemini CLI | 主循环、压缩、插件、缓存 |
| 结对 / IDE | Aider、Cline、Goose、Continue | git 快照、审批门、MCP |
| 自主工程 | OpenHands、SWE-agent、Open SWE / LangGraph Deep Agents | ACI、沙箱、task/executor |
| 记忆层 | Letta、Hermes、Context Mode、Mem0 | 跨会话、压缩抗遗忘 |
| 协议层 | Agent Skills (agentskills.io)、AGENTS.md、MCP、Open Plugins | 能力封装与发现 |

主循环在所有项目里都是同一骨架：**采样 → 批量执行工具 → 结果回灌 → 直到模型停**。分化发生在骨架下面：谁是事实源、上下文怎么本地组装、接口给模型看什么、人能不能改路径。

由三个初始约束（语言/运行时、谁是事实源、宿主数量）收成四个流派：

| 流派 | 项目 | 画像 |
|---|---|---|
| 原生内核 | Codex、omp | 热路径沉到 Rust：循环、沙箱、shell、tokenizer 编进进程 |
| 事件溯源平台 | dsh、OpenCode、Kimi v2 | 会话即事件日志，状态可重放、可审计、可投影 |
| 产品生态 | Qwen Code、Kimi Code | daemon、IM、desktop、CUA、IDE、SDK 围着自家模型 |
| 标准工程 | Gemini CLI | 策略引擎、OTel、evals、perf 基线，深度绑定 Gemini |

**God Object 样本**解释了「默认不允许流程优化」：Codex `session/mod.rs` 4273 行、Gemini `Config` 4199 行、Qwen scheduler 6496 行、omp `agent-session.ts` 9659 行。改路径等于改内核。

### 9.2 主题一：反对「宣传上的人性化」

**抱怨要点**：agent 是被迫的上下文连续性；上下文永远够用优先；API 调用应在本地构建上下文；ML 时代关键是实验、参数、框架、反馈；受控预算的自由策略优于死路径，但业务必须剪枝到约 95 分；task + executor 直观，实践中耦合很强。

**上下文组装的实际做法**：

- OpenCode 消息在 SQLite 无限堆积，真正发给模型的是 `MessageV2.toModelMessages()` 的投影。压缩两阶段：先按 `PRUNE_PROTECT = 40_000` 确定性裁掉旧工具输出（另有 `PRUNE_MINIMUM = 20_000`，可回收量不够就不剪；跳过最近 2 个 user turn；skill 永不被 prune），再让隐藏 compaction agent 按固定 Markdown 模板写摘要。两份二次研究对模板栏目不完全一致：一份记为 Goal / Instructions / Discoveries / Accomplished / Files，另一份记为 Objective / Important Details / Work State（Completed/Active/Blocked）/ Next Move / Relevant Files。共同点是强制分段、空段写 `(none)`、保留精确路径和错误串。插件钩子 `experimental.session.compacting` 可注入或整段替换摘要提示词。
- 七家源码对比（codex / gemini-cli / qwen-code / opencode / kimi-code / dsh / omp）给出同一骨架：估 token → 触发阈值（50%–85%）→ 先裁剪还是先摘要 → LLM 摘要 → 重注入尾部保留段（在 tool_call / tool_result 边界切开）。
- 阈值从 gemini-cli 的窗口 50%（早压缩、永不溢出）到 kimi/qwen 的 85%（尽量留原文，单次摘要更贵）。Codex 的 `BodyAfterPrefix` 把长 system prompt 从阈值计算里扣掉，避免开场就被推过窗口。dsh 的不变量是「模型可见 ⇔ 已记录」。omp 把历史渲染成 PNG 交给视觉模型读（snapcompact），压缩本身变成确定性渲染；默认方法链 `remote → snapcompact → handoff → shake → soft`。
- Aider 更极端：本地用 tree-sitter + PageRank 建 repo map，按 `--map-tokens` 预算塞进固定顺序的 `ChatChunks`（system → examples → readonly → repo map → done → chat files → cur → reminder）。模型看见的是本地拼好的块，不是「对话人格」。

**实验 / 参数 / 框架 / 反馈**：

- SWE-agent 的核心结论：同一模型，只改 Agent-Computer Interface（ACI），SWE-bench 从裸 bash 约 7.5% 升到定制 ACI 约 12–18%。花在工具接口上的时间，价值高于花在「更像人」的 prompt 上。
- ACI 四原则：简洁反馈（信息密度高、噪声低）；上下文管理（分页查看器，每次约 100 行带行号，禁止一次 dump 整文件）；护栏（编辑后跑 linter，非法 edit 丢弃并重试）；工具捆绑（open / scroll / goto / edit / search / submit，动作少而稳）。
- 反馈回路已产品化：Aider lint + test 失败自动回灌（最多 3 次 reflection）；OpenHands / Open SWE 在 sandbox 里跑测试，Reviewer 节点把失败当观察；Gemini-cli 压缩后用第二阶段 Probe 自校验摘要（路径、工具结果、用户约束）；Qwen-code 压缩失败熔断 3 次后 NOOP。
- 这些都是**实验装置**：阈值、保留段、摘要模板、护栏都是可调参数。人性化叙事把它们藏进「记忆」。

**受控预算的自由策略 vs 死路径**——实践中已分成三档自由度：

| 档 | 代表 | 策略 |
|---|---|---|
| 软引导 | dsh plan = log-only + guidance 提示词 | 模型仍可乱走 |
| 工具硬隔离 | OpenCode plan：edit 全 deny，只放行 `plans/*.md`；Kimi：写路径必须等于当前 plan 文件 | 路径被剪枝到文件级 |
| 图编排 | Open SWE：Manager → Planner → Programmer ↔ Reviewer，LangGraph 持久化 | 人可审 plan，循环有上限 |

「95 分业务剪枝」对应的工程手段：默认给探索预算，在业务关键点用确定性规则剪枝（破坏性命令正则、计划文件锁、lint/test 门、step budget）。OpenCode 的 plan/build 双 agent、Aider 的 architect/editor 双模型，都是把「想」和「做」拆开，同时承认二者在文件编辑处会重新耦合。

### 9.3 主题二：非透明软件、工程化、接口简单、快照与计费

**抱怨要点**：能迅速定位接口的只有自己的脚本、skill、某些 hook；默认不允许流程优化太弱；长期意图更像 watchdog / lint / fingerprint 而非一次性 hook；对抗式审查是精髓；数据结构应被限制，确认与纠正器关键；插件赞同但接口必须简单，开源社区是 zero trust，开源的应是思路和数据；历史要快照和可复现 LLM 行动；client 按收费策略优化，prefix 不必字节级相同。

**透明接口的形态**——人能「指到某一行」的扩展面，几乎都是文件系统上的小契约：

| 接口 | 形态 | 代表 |
|---|---|---|
| Skill | 目录 + `SKILL.md` YAML frontmatter | Agent Skills 标准；OpenCode / Claude Code / Goose 都吃同一布局 |
| Hook | JSON 把生命周期事件映射到本地命令，stdin 喂 JSON | Goose Open Plugins；Claude Code hooks |
| Recipe | YAML：instructions + extensions + parameters | Goose recipe，团队用数据分享工作流 |
| AGENTS.md | 就近层级 Markdown | 60k+ 仓库；Codex / Aider / Goose / OpenCode |
| MCP | JSON-RPC 工具发现 | 七家 harness 全做 client；Codex 同时做 server |
| 脚本 | 用户自己的 lint / test / watchdog | Aider auto-lint；OpenCode LSP diagnostics 入上下文 |

Goose 把 MCP 当唯一外部能力总线，Hooks 走另一方向：感知 agent 正在做什么（PreToolUse / PostToolUse / SessionStart…），退出码可阻断。这就是「零 Rust、零 MCP server、一个目录一个 JSON 一个脚本」，Zero trust 友好。DeepSeek Harness 走另一极：一切皆 Cordis 插件，模型运行时都能 `cordis_define` 装新插件——更改自由度最高，认知门槛也最高（seam / profile / bundle / patch / waterfall），「接口必须简单」在这里被打穿。

**工程化默认不允许优化的根源**：多数 harness 把流程写死在主循环里，优化入口只有压缩钩子（OpenCode）、中间件（Open SWE：`check_message_queue_before_model`、自动开 PR）、Goose 11 个生命周期 hook、dsh waterfall（提示词按 order 排序，插件横切）。主循环把策略、执行、记账揉在同一个 God Object 里。

**长期意图的现成物**（更接近 watchdog / lint / fingerprint）：

- Aider `--watch`：文件里的 `# aider:` 注释被监视并执行
- OpenCode LSP diagnostics：工具结果进上下文前先过编译器指纹
- Gemini-cli `perf-tests/baselines.json`：冷启动 927.6ms 进仓库当回归阈值
- Context Mode：重工具输出进沙箱，会话事件进 SQLite FTS5，compaction 时按 BM25 取回
- Goose scheduler：cron 表达式跑 recipe

**对抗式审查**：Cline 默认每步审批；Open SWE Reviewer 节点；Gemini 压缩 Probe；Aider 把 lint/test 当对手。精髓是第二个确定性系统盯着第一个生成系统，数据结构是测试结果、diff、诊断码，不是自由文本互夸。

**限制数据结构**——做得好的项目都在收缩自由文本：OpenCode 摘要强制五段模板，空段写 `(none)`；SWE-agent edit 用 start_line / end_line / replacement，非法则丢弃；Aider SEARCH/REPLACE 块解析失败计入 reflection 预算；Kimi plan 写路径锁死；dsh spill 超大工具结果到文件，上下文只留定位器；Agent Skills 三级披露（Level 1 只加载 name/description，Level 2 才读正文，Level 3 才跑脚本）。

确认器（人）和纠正器（lint / test / schema / 第二模型）是同一类东西：把输出从「一段话」变成「可拒收的结构」。Zero trust 含义：社区贡献 skill/recipe/数据；运行时只信本地脚本和自己的 schema。插件市场可以有，执行面必须小。

**快照与可复现**——持久化三层：

1. 快照式：gemini-cli 整段序列化当前对话；另有影子 git 三位一体回滚（文件 + 对话 + 工具参数），默认关闭。
2. 转录式：codex / qwen / kimi / omp，jsonl 或等价日志。resume/fork 已有，状态投影仍要现场重建。
3. 事件溯源：dsh / OpenCode，append-only 事件是唯一真相，UI、resume、审计都是投影。dsh 双后端 JSONL(zstd)/SQLite，格式版本不认识宁可拒绝。

工程细节：孤儿 tool_use 必须补配对结果，否则 provider 拒请求（qwen 合成错误响应；OpenCode `failUnsettledTools` 标 interrupted）；多进程写同一会话要租约（qwen 硬链接创建锁 + 进程启动身份防 PID 复用 + `O_NOFOLLOW` + 追加前 SHA-256）；omp 树形 JSONL + leaf 指针（fork 只挪指针再 append）；Codex revert 新建不可变 rollout 引用；Aider 每次成功编辑都是 git commit，`/undo` 是 git revert。

**Client 按收费策略优化 prefix** 与**可扩展性四面**（MCP、自定义工具、多 provider、SDK）见 §5.3。provider 开放性排序：omp（78 个注册文件 + owned dialect 伪造工具协议）> OpenCode > Qwen > Kimi > Gemini > dsh > Codex（只认 Responses API）。结论：**扩展面可以大，给人定位的契约必须小**。

### 9.4 主题三：同会话切换上下文应当主动

**抱怨要点**：手动管理对话上下文和切项目，对人的 working set 很差；已经能忍受不够记住，也不需要全部记住。

现有产品几乎全是手动：`/compact`、`/resume`、新开 session、手动 `/add` 文件。已经出现的「主动」苗头：

| 机制 | 谁 | 行为 |
|---|---|---|
| 主题偏移压缩 | Hermes | token 压力或 topic shift 时 compact；决策提取常驻 |
| 空闲抽取 | Gemini-cli memoryService | 会话空闲 3 小时、间隔 30 分钟、至少 10 条 user 消息才抽记忆，写入 inbox 等人审 |
| 语言感知注入 | opencode-agent-context | 按文件扩展名注入对应语言规则，Go 会话不进 TypeScript 规则 |
| 子会话隔离 | OpenCode task / Deep Agents | 探索类工作不污染主会话 |
| 工作区绑定 | Open SWE thread_id | Linear issue / Slack thread 钉死同一 sandbox |
| Fork | OpenCode / omp / Kimi | 分支探索；Kimi 还度量 fork 后缓存是否仍命中 |
| Watch | Aider | 人在 IDE 写注释，agent 自己跟过来 |

主动切换的正确粒度是「工作集」而不是「人格连续性」——定义见 §7.1。

### 9.5 主题四：搜索、数据格式与 The Big Five

搜索与格式的工程结论见 §7.4。Big Five 对 Agent 的实际含义见 §10。

---

## 10. 逆数学 Big Five：长期状态的分级尺子

*（出处：`研究` §4.2；`Seed` §9 的研究线索已在此收敛为可用结论）*

逆数学（Reverse Mathematics，Friedman 1970s，Simpson 成书）把证明方向反过来：给定定理 T，找最弱的二阶算术子系统 S，使 T 与 S 在基理论 RCA₀ 上双向等价。试验场的经验事实叫 **Big Five phenomenon**：普通数学里绝大多数教科书定理，精确落在五个线性嵌套的子系统上。

| 系统 | 核心存在许可 | 证明论序数（约） | 人在维护什么 |
|---|---|---|---|
| RCA₀ | Δ¹₀ 理解 + Σ¹₀ 归纳：只承认可计算集合 | ω^ω | 逐步算得出来的对象 |
| WKL₀ | 无限二叉树有一条无限路径 | ω^ω | 紧致性 / 「存在一条走得通的路」 |
| ACA₀ | 算术公式可打包成集合 | ε₀ | 把「对每个 n 成立」收成一个对象 |
| ATR₀ | 沿可数良序做算术超限递归 | Γ₀ | 按一个良序一层层构造 |
| Π¹₁-CA₀ | Π¹₁ 公式可定义集合 | Ψ₀(Ω_ω) | 对「所有集合」做一次理解 |

Simpson 的尺子量的是**存在性承诺的强度**：RCA₀ ⊂ WKL₀ ⊂ ACA₀ ⊂ ATR₀ ⊂ Π¹₁-CA₀。每一档多承诺一点「这类对象存在」。几百条分析、代数、拓扑定理坍缩进这五档，等于普通数学的逻辑关系只有五层骨架。人作为证明者，能同时核对、传递、反驳的，就是这五层嵌套的许可，而不是任意多条彼此无关的断言。

中间地带存在，而且正好标出**搜索爆炸区**：Ramsey RT²₂ 严格在 RCA₀ 与 ACA₀ 之间，且与 WKL₀ 不可比。组合搜索一旦离开 Big Five，人就很难再维护「这条关系等价于哪条公理」。情绪文本和虚假信息的工程含义也在这里——它们连 RCA₀ 的可计算集合都构不成，却会占满工作集，让五档许可对不齐。

**对 Agent 的用法：把长期状态按存在许可分级，而不是按散文记忆加长。**

| 档 | 人维护的关系 | harness 对应 |
|---|---|---|
| RCA₀ | 可核对、可复算 | lint / test / schema / 确定性 prune / 事件日志 |
| WKL₀ | 紧致搜索，路存在 | 有界工具搜索、plan 文件锁、50 条封顶 |
| ACA₀ | 算术观察收成一个对象 | 结构化摘要、usage 锚点、决策表 |
| ATR₀ | 沿良序迭代 | 按 plan 良序展开上下文；fork 是另起良序 |
| Π¹₁-CA₀ | 对全部痕迹做理解 | 全轨迹审计、对抗式审查、跨会话 fingerprint |

控制面也是这五档：能算的、路还在不在、观察能否收成集合、迭代有没有良序、审查是否量化了全部痕迹。人已经能维护的逻辑关系就这些；agent 多出来的自由文本是在五档之外制造不可核对的承诺。

> 在约束优先运行时中，这一分级被具体化为 `Event.rank` 字段与 Assembler 的预算截断策略（见 §13）。

---

## 11. 四条工程抱怨 × 现成机制对照

*（出处：`研究` §5）*

| 抱怨 | 现成机制 | 可抄点 | 现有缺口 |
|---|---|---|---|
| 连续性是被迫的，本地构建上下文 | OpenCode prune+模板摘要；Aider ChatChunks；dsh 可见即可重建 | 确定性裁剪先于 LLM 摘要；结构化摘要；大输出落盘 | 多数产品仍把压缩当「失忆事故」来道歉 |
| 实验/参数/反馈优先 | SWE-agent ACI；Gemini Probe；Aider lint 环 | 接口格式当实验因子；摘要失败熔断 | 少有把阈值、保留段、护栏做成第一等可调参数面板 |
| 受控自由 + 95 分剪枝 | OpenCode plan 硬隔离；Open SWE 图；step budget | 探索用预算，关键点用确定性规则 | task/executor 在 sandbox 与权限上强耦合，文档里常假装已解开 |
| 只有脚本/skill/hook 可定位 | Goose Open Plugins；Agent Skills 三层披露 | 一个目录一个 JSON 一个脚本；渐进披露 | 主循环 God Object，流程优化进不了默认路径 |
| 长期意图 = watchdog | Aider watch；LSP fingerprint；cron recipe | 编译器/测试当持续对手 | hook 仍是一次性；缺跨会话的意图对象 |
| 对抗式审查 | Cline 审批；Reviewer agent；Probe | 第二系统盯第一系统 | 审查结果常是自由文本，难当指纹 |
| 限制数据结构 | 强制模板、行区间 edit、schema | 可拒收的结构 + 纠正器 | 记忆层大量仍是散文 |
| Zero trust 插件 | Skill/Recipe 开源数据；本地执行 | 开源思路和数据，执行留本地 | 插件市场把代码当信任根 |
| 快照 + 可复现行动 | 事件溯源；git commit；fs snapshot | 请求/响应/工具/环境指纹全留 | 转录式项目 resume 语义弱 |
| 按定价优化 prefix | omp 稳前缀；CachePolicy；分角色记账 | 稳定段冻结；读/写分账 | 「任意调换不敏感」几乎没人做实验 |
| 主动切上下文 | Hermes topic shift；子 session；thread 绑定 | 按工作集切，不按人格切 | 产品层仍要求人手动 /compact /new |
| 搜索与格式 | Repo map；FTS5；50 条封顶 | 预算内检索 + 强制结构 | harness 核心缺向量/混合检索 |
| 逆数学 Big Five | RCA₀…Π¹₁-CA₀ 五档存在许可 | 长期状态按可核对强度分级 | 产品把记忆当散文堆，关系对不齐公理档 |

---

## 12. 约束优先 Agent 运行时：规格

*（出处：`需求` 全文）*

> **范围声明**：以下规格描述的运行时是**一个候选落地形态**，它把 §3–§7 的原则实现为可验收的行为。实现语言、具体模型供应商、具体编排框架**不在本规格范围内**。设计约束服从逆数学 Big Five 的五档存在许可（§10），以及既有研究中的工程立场：上下文由本地编译、连续性降为够用、长期状态结构化。

**本轮约束**（用户 2026-10-24）：API 并发；读权限；高频仓库更新；几乎无自由文本；对 human / model / tool 无歧视性调用；可优化性优先且权重落在模块而非流程；各类对抗审查为自然语言交互意图的成功性提供保险。

### 12.1 术语表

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

### 12.2 Requirements

#### Requirement 1: 统一调用面

**User Story:** AS 运行时作者, I want Human、Model、Tool 走同一 Call / Event 契约, so that 替换任一 Caller 时不必改流程骨架。

**Acceptance Criteria**

1. WHEN 任一 Caller 发出请求, THE 运行时 SHALL 只接受符合现行 Call schema 的载荷。
2. WHEN Store 追加一条记录, THE 运行时 SHALL 写入带单调 seq 的 Event，字段集合对三类 Caller 相同。
3. WHILE Assembler 编译 Model 请求, THE 运行时 SHALL 按 Event.seq 与 schema_id 选取记录，对 caller_kind 使用同一投影规则。
4. IF 某 Caller 产出无法通过现行 schema 校验的载荷, THE 运行时 SHALL 记录 typed reject Event，并允许该 Caller 用修订后的 Call 重试。

#### Requirement 2: 类型化载荷

**User Story:** AS 审查者, I want 边界上只有带 schema 的对象, so that 对抗检查可以对码而不能对散文。

**Acceptance Criteria**

1. WHEN Human 提交自然语言, THE 运行时 SHALL 把原文存为附件指针，并发起一次 Intent Compiler 的 Model Call。
2. WHEN Intent Compiler 返回 Intent 草稿, THE 运行时 SHALL 把草稿作为 Call 发给 Human，等待 typed accept 或 revise。
3. WHEN Human 对草稿发出 accept, THE 运行时 SHALL 将该 Intent 标记为当前会话有效 Intent，其后的副作用 Call 才进入审查。
4. WHEN Model 或 Tool 返回结果, THE 运行时 SHALL 按该次 Call 声明的 schema_id 校验 payload。
5. WHILE Intent 有效, THE 运行时 SHALL 让审查输入使用 Intent 字段与 Event payload，自然语言原文只作为附件指针存在。
6. IF payload 缺必填字段或类型不符, THE 运行时 SHALL 产出 mismatch 码，等待修订 Call。

#### Requirement 3: 模块可替换优先

**User Story:** AS 运行时作者, I want 每个 Module 能单独替换与计量, so that 实验落在模块参数上。

**Acceptance Criteria**

1. WHEN 替换某一个 Module 的实现, THE 运行时 SHALL 在其余 Module 实现保持不变的情况下完成一次完整 Call 回合。
2. WHEN 一次 Call 结束, THE 运行时 SHALL 按 Module 分别记录耗时、token、缓存命中、verdict。
3. WHILE 流程顺序固定, THE 运行时 SHALL 允许 Assembler、Permission、Freshness、Isolation、Merge、Apply、Reviewer、Meter、Store 各自使用独立配置与独立实现绑定。
4. IF 新 Module 实现未声明与现行 Call / Event schema 的兼容版本, THE 运行时 SHALL 拒绝装载该实现。

#### Requirement 4: API 并发

**User Story:** AS 运行时作者, I want 多路 in-flight Call 共用 Store 与预算, so that 模型与工具请求可并行而不串写日志。

**Acceptance Criteria**

1. WHEN 同一会话存在多条未完成 Call, THE 运行时 SHALL 为每条 Call 分配独立的 in-flight id，并在 Store 用单写者顺序追加 Event。
2. WHILE 多条 Model Call 并行, THE 运行时 SHALL 按会话级并发上限与供应商配额调度，超额进入队列。
3. WHEN 并行 Call 完成, THE 运行时 SHALL 按完成顺序追加 Event，parent_seq 指向发起该 Call 的记录。
4. WHEN 编排器同时发出两条 write_paths 集合相交的写 Call, THE 运行时 SHALL 在发出前追加一条 overlap_warning Event，字段包括交集路径与各自的 Version Pin。
5. WHEN 多条写 Call 并行, THE 运行时 SHALL 经 Isolation Module 在各自发起 Pin 上独立计算补丁，补丁在落地前以附件形式存在。
6. WHEN 两条已完成的 Snapshot Write 的 write_paths 集合相交, THE 运行时 SHALL 追加 Conflict Record，并交给 Merge Module 做确定性三路合并。
7. WHEN Merge 产出整份通过 schema 的 merged_patch, THE 运行时 SHALL 将该补丁作为合并结果 Event 入 Store。
8. IF Merge 留下 unmerged_hunks, THE 运行时 SHALL 只把 unmerged_hunks 与 Conflict Record 作为草稿发给 Human Tool。
9. WHEN 三条或更多 Snapshot Write 的路径集两两交叉, THE 运行时 SHALL 按完成顺序把 Conflict Record 两两交给 Merge：先完成的两条合并，其结果再与下一条合并。

#### Requirement 5: 读权限与版本钉

**User Story:** AS 仓库所有者, I want 读与写分开、读必须钉版本, so that 高频更新下模型看见的是可复述的内容。

**Acceptance Criteria**

1. WHEN Caller 读取仓库路径, THE 运行时 SHALL 校验该 Caller 持有对应读 Capability，并在 Event 中写入 Version Pin。
2. WHILE 读 Capability 有效, THE 运行时 SHALL 允许对该 Pin 的重复读取，写操作使用单独签发的写 Capability。
3. WHEN 仓库在 Pin 之后出现新的 git object, THE 运行时 SHALL 保持已发出的读 Event 仍绑定原 Pin，新的读 Call 必须重新取 Pin。
4. WHEN 读 Call 取得 Pin 上的字节, THE 运行时 SHALL 把该 blob 写入 Store 附件；后续 Isolation 与 Assembler 优先从该附件读取。
5. IF Store 中无该 Pin 的 blob, THE 运行时 SHALL 经内容寻址读取一次（git cat-file 或等价接口），并把这次读取计入 Isolation 的 git_pack_reads。
6. IF Caller 在无读 Capability 或 Pin 失效时请求读取, THE 运行时 SHALL 记录 permission_mismatch Event，并允许携带新 Pin 的重试 Call。

#### Requirement 6: 高频仓库更新下的新鲜度

**User Story:** AS 并发贡献者, I want 审查在执行前核对 Pin, so that 过期观察不能充当当前世界状态。

**Acceptance Criteria**

1. WHEN 写 Call 进入执行, THE 运行时 SHALL 在该 Call 引用的 Version Pin 上计算补丁。
2. WHILE 仓库在会话期间出现新的 git object 或工作区变更, THE 运行时 SHALL 把新读 Call 的 Pin 标到最新对象，已完成的 Snapshot Write 仍绑定其发起 Pin。
3. WHEN Freshness Module 发现两条 Snapshot Write 的 write_paths 集合相交, THE 运行时 SHALL 发出 Conflict Record，字段包括交集路径与双方 Pin。
4. IF Merge 留下 unmerged_hunks 或 merged_patch 未过 schema, THE 运行时 SHALL 把未合并部分发给 Human Tool，等待 typed hunk 结果。

#### Requirement 7: 对抗审查为 Intent 保险

**User Story:** AS Human, I want 每条对外作用的 Call 经过对照 Intent 的审查, so that 自然语言意图在类型化执行中仍然成立。

**Acceptance Criteria**

1. WHEN 一条 Call 将产生写、网络或外部副作用, THE 运行时 SHALL 依次运行已绑定的 Reviewer 集合。
2. WHILE Reviewer 运行, THE 运行时 SHALL 输入 Intent、该 Call 的 payload、相关 Event 的 Pin 与 capability，输出 typed verdict 与 mismatch 码。
3. WHEN 全部 Reviewer 给出 accept, THE 运行时 SHALL 执行该 Call 并追加结果 Event。
4. IF 任一 Reviewer 给出 reject 或 revise, THE 运行时 SHALL 把 verdict 作为 Event 回给原 Caller，等待修订后的 Call。
5. WHILE 写、网络或外部副作用 Call 尚未获得全部 Reviewer 的 accept, THE 运行时 SHALL 保持该 Call 未执行。

#### Requirement 8: Reviewer 种类与可替换

**User Story:** AS 运行时作者, I want 多类审查作为独立 Module, so that 可以增删审查而不改调用面。

**Acceptance Criteria**

1. WHEN 运行时启动, THE 运行时 SHALL 装载至少四类 Reviewer：schema、permission、freshness、intent-match。
2. WHEN 增删某一 Reviewer 实现, THE 运行时 SHALL 保持 Call / Event schema 不变。
3. WHILE intent-match Reviewer 工作, THE 运行时 SHALL 把 Call.payload 与 Intent.goal、Intent.constraints、Intent.acceptance 做字段级对照。
4. IF Reviewer 自身产出无法通过 verdict schema 的结果, THE 运行时 SHALL 将该次审查记为 reviewer_fault，并计入该 Reviewer 的连续故障次数。
5. WHEN 某一 Reviewer 连续故障次数达到该 Reviewer 配置的熔断阈值（缺省为 3）, THE 运行时 SHALL 停止自动重试该 Reviewer，并把当前 Call 草稿作为 Human Tool Call 发出。
6. WHEN Human Tool 交回通过 schema 的 payload, THE 运行时 SHALL 将该 payload 视为该次审查的 accept 等价物，并继续后续 Module。

#### Requirement 9: 本地上下文编译

**User Story:** AS 计费与推理控制者, I want 每一轮 Model Call 由 Assembler 按预算编译, so that 窗口里只有当前可核对的工作集。

**Acceptance Criteria**

1. WHEN 发起 Model Call, THE 运行时 SHALL 由 Assembler 从 Store 选取 Event，按预算与每条 Event.rank 投影为请求体。
2. WHILE 编译请求体, THE 运行时 SHALL 把稳定段（工具 schema、系统约束、Intent）放在前缀，把易变段（最新 Event、检索命中）放在尾部。
3. WHEN 投影完成, THE 运行时 SHALL 把完整请求体的哈希写入对应 Event，供重放。
4. IF 预算不足以纳入 RCA₀ 档（可算观察：测试、诊断、Pin）, THE 运行时 SHALL 优先保留 RCA₀ 档 Event，再按档位向上截断。

#### Requirement 10: 可复现轨迹

**User Story:** AS 分析者, I want 从日志重建当时 Model 可见内容, so that 审查与计费可复核。

**Acceptance Criteria**

1. WHEN 一条内容到达 Model 请求, THE 运行时 SHALL 已在 Store 中存在对应 Event。
2. WHILE 重放某一 seq 前缀, THE 运行时 SHALL 得到与当时 Assembler 输出相同的请求哈希。
3. WHEN 工具或 Model 产出超过内联限额的载荷, THE 运行时 SHALL 把全文写入内容寻址附件，Event 仅保留定位器与摘要字段。
4. IF 日志格式版本无法识别, THE 运行时 SHALL 拒绝装载该会话，并报告格式版本号。

#### Requirement 11: 隔离承压可替换

**User Story:** AS 运行时作者, I want Isolation 作为独立 Module 且默认少碰工作区, so that 文件与 git 的打开数、inode、pack、index 锁留在可计量上限内。

**Acceptance Criteria**

1. WHEN 一条写 Call 需要相对 Pin 计算补丁, THE 运行时 SHALL 只通过 Isolation Module 读取该 Pin 上的字节并写出补丁附件。
2. WHILE 默认 Isolation 实现运行, THE 运行时 SHALL 仅用内容寻址读取与进程内补丁计算完成该 Call，并把 workspace_replicas 记为 0。
3. WHEN Isolation 报告打开文件数、git pack 读取或 index 锁等待超过其配置上限, THE 运行时 SHALL 把后续写 Call 排队，已在飞的补丁计算继续完成。
4. IF 替换后的 Isolation 实现声明需要工作区副本, THE 运行时 SHALL 仍按该实现的 meter_keys 记录副本数与锁等待，Call / Event schema 保持不变。

#### Requirement 12: 主工作区仅经 Apply 落地

**User Story:** AS 运行时作者, I want 补丁默认停在附件里直到显式 commit, so that 会话期间主工作区与 git index 的打开和锁次数保持可计量。

**Acceptance Criteria**

1. WHEN Isolation 产出补丁附件, THE 运行时 SHALL 保持主工作区文件与 git index 未被该补丁改写，直到 capability 为 `workspace.commit` 的 Call 获得全部 Reviewer accept。
2. WHEN `workspace.commit` 获得 accept, THE 运行时 SHALL 把指定的非交叉补丁与已合并补丁一次性交给 Apply Module 写入主工作区。
3. WHEN Apply 写入主工作区, THE 运行时 SHALL 以主工作区当时状态为第三路，与待落地补丁再做一次 Merge；整份通过则落地，残留 hunk 发给 Human Tool。
4. WHILE 默认 Apply 实现运行, THE 运行时 SHALL 把每次落地的写入文件数与 index_lock_wait_ms 记入 Meter。
5. IF 替换后的 Apply 实现选择非交叉补丁立即落地, THE 运行时 SHALL 保持 Call / Event schema 不变，并用同一 meter_keys 记录落地次数。

---

## 13. 约束优先 Agent 运行时：设计

*（出处：`设计` 全文）*

### 13.1 描述

本地运行时。所有作用经过同一 Call / Event 契约。Human、Model、Tool 是 Caller 的三种取值，调用面无差别。自然语言只出现在两处：Human 提交的原文附件，以及熔断后 Human Tool 面对的草稿说明指针。其余边界是 schema 对象。

模块可替换是一等公民。流程是默认接线，权重低。对抗审查对照 Intent，为自然语言意图的成功性上保险。写在快照上并行；交叉路径先走确定性三路合并，仅 unmerged hunk 交给 Human Tool。Isolation 默认 workspace_replicas=0，补丁在进程内算出。Pin 字节优先读 Store blob 附件，缺失时才 git cat-file。N 路交叉按完成顺序两两折叠。补丁停在附件，直到 `workspace.commit` 经 Apply 一次落地。文件与 git 的打开数、inode、pack、index 锁由 Isolation/Apply 计量，越限则后续写排队。审查必须拿到 accept；审查模块熔断后把草稿 tool-call 给 Human。

对齐既有研究：事件即模型可见内容（dsh 不变量）；确定性审查先于生成审查；读钉版本；Assembler 按预算编译请求。

### 13.2 架构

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

### 13.3 组件与接口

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

### 13.4 数据模型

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
rank: RCA0|WKL0|ACA0|ATR0|Pi11CA0
```

rank 由产出该 Event 的 schema 声明。Assembler 只读 rank，不重算。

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

**承压计量**：

- Isolation 承压计量（写入 Meter）：open_fds、git_pack_reads、index_lock_wait_ms、workspace_replicas。默认实现把 workspace_replicas 记为 0。
- Apply 承压计量（写入 Meter）：files_written、index_lock_wait_ms、commit_count。

**Version Pin**：内容寻址 id（git object id 或 blob hash）。读 Event 必带。写补丁相对其发起 Pin。读到的 blob 写入 Store 附件，Isolation 优先读该附件。

**自然语言**：`attachment_ptr` 指向原文。审查、Assembler、Meter 读结构字段。

### 13.5 正确性性质

1. **模型可见 ⇒ 已记录。** Assembler 输出的每一段对应某条 Event。重放 seq 前缀得到同一 request_hash。
2. **副作用 ⇒ 全 Reviewer accept。** 缺 accept 的写/网络/外部 Call 保持未执行。
3. **Intent 生效 ⇒ Human typed accept。** Compiler 草稿单独不能授权副作用。
4. **读钉版本。** 同一读 Event 的内容可由 Pin 复算。新 git object 只影响新的读 Call。
5. **写并行在快照上。** 每条写的补丁在落地前只存在于附件。交叉路径先经 Merge 三路合并；N 路按完成顺序两两折叠；unmerged_hunks 才进 Human Tool。
6. **Isolation 默认 workspace_replicas=0。** Pin 字节优先读 Store blob 附件；缺失时一次 git cat-file 并回填附件。替换为 CoW 实现时，承压指标仍走同一 meter_keys。
7. **主工作区仅经 Apply。** 默认绑定下，只有 `workspace.commit` 改写主区文件与 git index。落地前以主区当时字节为第三路再 Merge。
8. **熔断终点是 Human Tool。** Reviewer 连续故障达阈值后发出 `human.fill`，Human 交回的 payload 通过该次 Call 的 schema 后视为该审查 accept 等价物。
9. **模块替换保持 Call / Event schema。** 未声明 schema_compat 的实现拒绝装载。
10. **Big Five 截断。** 预算不足时按 RCA₀ → WKL₀ → ACA₀ → ATR₀ → Π¹₁-CA₀ 从高档丢掉，RCA₀ 观察（测试、诊断、Pin）最后丢。

### 13.6 错误处理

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

失败载荷一律 typed。**禁止用自由文本当控制信号。**

### 13.7 测试策略

- **模块级**：每个 Module 用固定 Call 夹具跑 handle，断言 Event schema 与 meter_keys。替换一个 Module 的假实现，其余不动，跑通一个读回合和一个写回合。
- **调用面**：同一 Call 分别以 caller_kind=human|model|tool 发出，Assembler 投影与 Permission 判定一致。
- **Intent**：Compiler 输出缺字段则 Human 收 revise；Human accept 前副作用 Call 被拒；accept 后 intent-match 对照字段。
- **并发**：两条写路径不交叉，补丁附件入 Store，主区未改；交叉则 overlap_warning + Conflict Record + 三路合并；三条交叉按完成顺序两两折叠；仅残留 hunk 走 Human Tool。Isolation 默认实现下 workspace_replicas 为 0。第二次读同一 Pin 时 git_pack_reads 不再增加。`workspace.commit` 才改主区。
- **新鲜度**：Pin 后另写 git object，旧读 Event 仍复算；新读拿到新 Pin。
- **审查**：四类 Reviewer 任一 reject 则写未执行；伪造 Reviewer 连续故障达阈值，断言发出 `human.fill`，Human 填回后写执行。
- **重放**：对一次 Model Call 存 request_hash，从 Store 重放得到同一哈希。
- **预算**：构造五档 Event 超量窗口，断言 RCA₀ 仍在请求体中。

---

## 14. 从原则反推的落地设计

*（出处：`研究` §6，与 §3、§4 的原则对应；这是把研究结论转成可执行清单的版本）*

1. **上下文是本地编译产物。** 每一轮 API 调用由本地 assembler 按预算编译：稳定前缀、当前工作集、检索命中、结构化决策。对话历史是原料，不是产品。
2. **连续性降级为「够用」。** 默认主动切工作集。人已经接受遗忘，产品应当主动遗忘并留下指针。
3. **策略自由、路径剪枝。** 探索用 token/步数预算；业务关键点用确定性门（schema、lint、测试、路径锁）。95 分来自剪枝，不是来自更长的 system prompt。
4. **Task 与 Executor 共享世界状态，分离推理上下文。** 子会话隔离 token；sandbox、git、权限、事件日志共享。
5. **扩展面只有三种简单契约**：Skill（教怎么做）、Hook/Watchdog（盯正在做）、Recipe（可复现的一次任务）。接口小到可以 grep。
6. **默认允许优化流程。** 中间件/waterfall/compaction hook 是一等公民。God Object 主循环视为债务。
7. **所有长期状态结构化。** 决策、约束、验证结果用 schema。自由文本只作附件。确认器与纠正器成对出现。
8. **历史 = 可复现轨迹。** 事件日志 + 文件快照 + 请求原文。分析师能重放「当时模型看见了什么」。
9. **Client 对着价目表编译前缀。** 稳前缀冻结；缓存读写分账；对顺序不敏感的块按定价决定是否保持字节级相同。
10. **搜索结果必须带格式和来源。** 在情绪与虚假信息里，格式是护栏，来源是指纹。
11. **长期状态按逆数学 Big Five 的五档存在许可分级**：可算、路存在、观察可收成集合、沿良序迭代、对全部痕迹理解。人能同时维护的逻辑关系就是这五层；超出的自由文本不可核对。

---

## 15. 接下来的实践方案

*（出处：`Seed` §10、§11）*

当前代码基础尚未确定，首要任务不是开始搭建完整框架，而是选择手头项目作为研究对象。

### 15.1 每个项目的研究流程

1. **记录真实需求**：说明项目要完成什么、现有流程是什么、哪些地方难以控制或优化。
2. **绘制实际调用链**：追踪入口、模型请求、上下文构建、工具调用、状态变化、外部副作用和最终验收。
3. **识别具体痛点**：例如并发效率、失败恢复、权限、快照、意图落实、成本或上下文管理。
4. **寻找最小实验**：固定一组任务与验收条件，只修改一个主要因素，比较成本、延迟、成功率和维护负担。
5. **比较现有框架**：研究 Pi 及其他开源实现如何解决同一个具体问题，明确它们的实际机制、限制和修改成本。
6. **决定是否引入抽象**：只有当现有实现无法经济地满足需求，且实验能够证明新机制的收益时，才考虑建立新的抽象。

### 15.2 建议记录的实验信息

- 项目与代码版本；
- 真实任务和验收条件；
- 当前实现及调用链；
- 候选方案；
- Addition、Filter、Cost；
- 测试证据与结果；
- 尚未解决的问题；
- 是否值得保留、修改或移除。

---

## 16. 当前开放问题

*（出处：`Seed` §11，并补充约束优先运行时尚未验证的假设）*

**核心抽象层面：**

1. Task 与 Executor 是否需要成为一等抽象？（研究结论：概念边界有用，进程边界必须共享世界状态，见 §5.1）
2. 哪些执行行为真正需要独立生命周期？
3. 引用地图的最小数据结构是什么？（§8 初始原则 4 建议先用文件与链接验证）
4. Human 的异步请求、身份与授权如何建模？
5. Client 的成本优化如何通过真实 API 实验验证？
6. 主动上下文切换如何在减少人工管理成本的同时避免错误关联？
7. 哪些长期意图值得通过 Watchdog、Lint 或其他机制持续维护？
8. 如何衡量抽象带来的收益是否超过其维护成本？

**约束优先运行时落地层面**（规格与设计已提出，但未经 E2E 验证）：

9. Isolation 默认 `workspace_replicas=0` 的进程内补丁计算，在真实仓库规模下的性能与正确性边界在哪里？
10. N 路交叉「按完成顺序两两折叠」的实际合并质量与人工介入频率？
11. 「任意调换不敏感」的前缀块是否真能提升缓存命中，需要按各家定价实测（目前研究显示几乎没人做这个实验）。
12. Big Five 的 rank 由 schema 声明，这一声明方式在实践中是否稳定、是否会引起 schema 定义混乱？

这些问题不需要在开始实践前全部回答。

> **当前最重要的下一步，是拿出真实项目，从一个具体痛点开始追踪调用链并建立 E2E 实验。让业务需求揭示抽象，让实验决定设计，让证据支持演进。**

---

## 17. 来源索引

*（出处：`研究` §7；合并时已合并原文档中的来源列表并保留全部条目）*

### 17.1 源码级对照

- 尘中远，「7大开源Agent源码对比解读」系列（2026-08）。评估日期 2026-08-21。对象：codex、gemini-cli、qwen-code、opencode、kimi-code、dsh、omp。
  - 总述：https://blog.csdn.net/czyt1988/article/details/163975130
  - 01 架构：https://blog.csdn.net/czyt1988/article/details/164167656
  - 02 上下文（技术栈全文镜像）：https://jishuzhan.net/article/2093910565622829058
  - 03 会话（技术栈全文镜像）：https://jishuzhan.net/article/2093886310898126850
  - 08 性能：https://blog.csdn.net/czyt1988/article/details/164167968
  - 09 可扩展性：https://blog.csdn.net/czyt1988/article/details/164167981
  - CSDN 原文 07 编排页 2026-10-24 返回 521，结论改用 RSS/相关推荐摘要交叉核对
- OpenCode Context Management Research（2026-03-19）
  - https://lin-guanguo.github.io/llm-memory-research/opencode.research/
- OpenCode 官方 Plugins / Compaction：https://opencode.ai/docs/de/plugins/ 、https://opencode.ai/v2/docs/compaction/ （本次抓取超时，机制以 lin-guanguo 源码笔记为准）

### 17.2 项目与论文

- SWE-agent: Agent-Computer Interfaces Enable Automated Software Engineering, Yang et al., NeurIPS 2024, arXiv:2405.15793 / 2405.15017
- OpenHands Software Agent SDK, arXiv:2511.03690
- Open SWE / Deep Agents：https://blog.langchain.com/open-swe-an-open-source-framework-for-internal-coding-agents/
- Aider under the hood：https://dev.to/masihmoafi/how-aider-works-under-the-hood-3ik7
- Aider repo map：https://deepwiki.com/Aider-AI/aider/4.1-repository-mapping
- Goose 架构：https://xuqi2024.github.io/2026/07/07/2026-07-07-block-goose-coding-agent-harness-provider-registry-mcp-extension-hook-recipe-deep-dive/
- Goose Open Plugins / Hooks：CSDN gitblog_00694 / gitblog_01163（2026-09/10）
- Agent Skills / AGENTS.md：https://blog.csdn.net/m0_63309778/article/details/156149439
- Codex as a platform：https://developers.openai.com/blog/codex-as-a-platform
- Hermes context layer：https://github.com/RA1NCS/hermes
- Context Mode：https://dev.to/terminalchai/context-mode-cut-ai-coding-agent-context-bloat-by-98-with-sandboxed-mcp-sqlite-fts5-50j
- Aider vs Cline vs OpenHands：https://dreaming.press/posts/aider-vs-cline-vs-openhands.html

### 17.3 逆数学 Big Five

- Simpson, S. G. (2009). *Subsystems of Second Order Arithmetic*. 五子系统 RCA₀ ⊂ WKL₀ ⊂ ACA₀ ⊂ ATR₀ ⊂ Π¹₁-CA₀，Ordinary mathematics 的 Big Five phenomenon
- Friedman, H. (1970s)：逆数学纲领，从定理反推所需公理
- 中文框架综述：逆数学：从定理反推公理，用二阶算术系统给数学分类（2026-10）https://blog.csdn.net/weixin_28689507/article/details/167138914
- 五大基准子系统与强度测定：https://blog.csdn.net/weixin_30512965/article/details/167423579
- ISSAC 2026：ODE 陈述精确占据 Big Five 每一档，微分方程与逻辑原则互相可推，计算内容相同。https://dl.acm.org/doi/full/10.1145/3815436.3815454
- Ramsey / 中间地带：RT²₂ 严格位于 RCA₀ 与 ACA₀ 之间且与 WKL₀ 不可比（Seetapun–Slaman；Liu）。组合搜索离开五档后，等价关系不再能被人稳定维护
- Weihrauch 可归约性：把「∀x∃y」定理读成计算问题，与 Big Five 的存在许可对齐（arXiv:2409.19229）

### 17.4 横向指南

- Open-source coding agents 2026：Cline / Aider / Continue / OpenHands
- Harbor agent factory：22+ 真实 coding agent 的统一适配
- Agent harness benchmark（AIMultiple，固定 Sonnet 4.6 比编排差异）

### 17.5 其他理论引用

- dsh 不变量：模型可见内容必须先入日志
- SWE-agent ACI：结构化接口优于自由文本

*(来源：`设计` §References。原引用路径 `.monkeycode/docs/...`、`.monkeycode/specs/...` 已失效，合并后改为本文档内的章节引用。)*
