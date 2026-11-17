# 形式化工具链与业务语言（CNL）核实归档

更新 2026-11-15。**外部调研归档，不是决定、不排期、不引入依赖、不进构建。** 用户 2026-11-15 给出四层工具映射并提出「对我们的操作而言需要更明确的业务语言，CNL 的发展不容小觑，工程实践上开始思考 agent 输出的 CNL 化」。本文只做**逐条核实 + 与本仓对位**，不替用户选工具、不写机制。现行机制见 [`../contract.md`](../contract.md) §7，未决登记见 [`../open-questions.md`](../detail/open-questions.md) I 组，实现框架见 [`../features.md`](../detail/features.md)。

证据等级沿用 [`../../research/README.md`](../../research/README.md)：**一手**＝官方规范 / 源码 / 论文；**二手**＝技术剖析 / 百科 / 博客转述。外部事实会过期，发现矛盾先改我们的文档，不迁就参考库。

## 1. 四层映射逐条核实

| 层 | 用户表述 | 核实结论（证据等级） | 修正 / 补充 |
|---|---|---|---|
| **Agent 工作流 / 检查点协议** | TLA+（设计规约 **+ 运行时守护**）+ 确定性模拟 → 定义「什么是一个合法的状态转换序列」，作为运行时检查点**放行判据** | **一手**：TLA+ 主流定位是**设计期**规约语言，TLC 是显式状态模型检查器（穷举有限模型的可达状态图，违规时给出 error trace），TLAPS 才做机械证明。所谓「运行时」用法确实存在，但叫 **trace checking**：插桩取执行轨迹 → 重建 → 用 TLA+ spec 检查（[ZooKeeper/Zab 2022, ACM](https://dl.acm.org/doi/fullHtml/10.1145/3558819.3558822)；[K8s 多租户 2026, EPTCS/arXiv](https://arxiv.org/pdf/2609.34881)） | ① **「运行时守护」不是 TLA+ 自带能力**，需另建插桩 + trace 重建 + 检查管道，且其形态是**旁路 / 事后**，与 [`../contract.md`](../contract.md) §7「对内部产物做事后检查＝最差」「不得做成事后门禁」正面冲突。② 若要「检查点放行判据」，落点应是 **append 前的准入层**（`can(op,V)` 一侧），不是 trace checking。③ **本仓的 append-only 链本身就是一条完整 trace**：别处需要 code instrumentation 才能拿到执行轨迹，本仓天然有 ⇒ 对应物是「对链前缀做规约符合性检查」，设计期 / 准入期即可，不必新增运行时面 |
| **关键安全 / 性能代码（Rust）** | Kani（轻量、CI 集成）或 Verus（深度功能正确性，按需），作为检查点内部的「证据」 | **准确**（下列两条均为**二手**：论文摘要经镜像站转述 + 工具对比博客）：[Kani, arXiv:2607.01504 摘要](https://www.alphaxiv.org/abs/2607.01504v1)＝Rust MIR → CBMC 的**有界**模型检查、零注解起步、生产 CI 常驻（Rust std 验证每次改动 >16 000 harness）；Verus＝auto-active 演绎验证，支持 `unsafe` 与并发的模块化推理（[2026 工具对比](https://dbggr.dev/articles/formal-verification-rust)） | 两条限制须同写：**Kani 是有界的**（超出 bound、并发、不支持构造不覆盖，除非无循环或用了 loop contracts）；**Verus 要求代码写在受支持子集内**。另：「证据」一词不可直接落链——证明产物是链外编译期物还是链内 fact，仍是 [`../open-questions.md`](../detail/open-questions.md) **A2 未决** |
| **策略与规则** | Cedar（或类似可验证策略语言）+ Lean（模型验证），把 A/B 准入规则与工具调用权限形式化成可验证工件 | **真实且是本表最硬的一层**（[AWS 官方](https://aws.amazon.com/blogs/opensource/introducing-cedar-analysis-open-source-tools-for-verifying-authorization-policies)、[Lean 官网用例](https://lean-lang.org/use-cases/cedar)、[Cedar 安全文档](http://docs.cedarpolicy.com/other/security.html)、[CNCF Sandbox 公告](https://aws.amazon.com/blogs/opensource/cedar-joins-cncf-as-a-sandbox-project)，均一手）：Cedar 语言规范有 **Lean 可执行形式模型 + 属性证明**，Rust 实现做 differential testing，「模型 / 证明 / 差分测试不同步则不发新版」；Cedar Analysis 的 Symbolic Compiler 用 Lean 实现并证 soundness / completeness（SMT、CVC5），可判策略集 Equivalent / More Permissive / Less Permissive / **Incomparable** | ① Cedar 官方把优势写成 *careful balance between **expressiveness and analyzability*** —— 与 [`../contract.md`](../contract.md) §7「故意限制表达力换可判定性」是同一裁决的工业先例。② **两处不照搬**：Cedar 把策略放在应用外的**静态策略集**，而本仓唯一自造一格是「`denial` 入链 + `can(op,V)` 判定本身作一等投影」——判定必须可从链重算，静态策略集会变成链外第二真相；Cedar Analysis 的 `Incomparable`（两策略集各允许一些对方不允许的请求）与本仓 `Incomparable(Missing[])`（缺失字段致不可比）**同名不同物**，须消歧（I7） |
| **证明生成与维护** | LLM 辅助（**APOLLO 式**）+ 人类审计 → 降低**形式化规约**维护成本，使「对每个新任务注册其检查点属性」可行 | **APOLLO 核实**（[arXiv:2505.05758](https://arxiv.org/html/2505.05758v1)，NeurIPS'25，一手）：*Automated PrOof repair via LLM and Lean cOllaboration*，用 **Lean 编译器诊断反馈**迭代修 LLM 生成的**数学定理全证明**（语法修正 / sorrifier / 自动求解器 / 递归子引理），miniF2F 84.9%（<100 采样预算） | **本层有一处错位**：APOLLO 降低的是**证明生成的采样成本**，不生成也不维护**规约**。「对每个新任务注册其检查点属性」属**规约工程**，那条线的近期工作是 [Doc2Spec](https://arxiv.org/html/2602.04892v1)（一手预印本：LLM 从自然语言规则**归纳文法**，再用文法约束生成规约）、CLOVER、以及 Garanina 等「Developing controlled natural language for formal specification patterns using AI assistants」（arXiv:2512.24159，经[二手转述](https://cognaptus.com/blog/2026-01-03-ai-writes-the-rules-when-formal-logic-teaches-language-discipline)）。**可借的是 APOLLO 的范式**（验证器反馈闭环驱动修复），不是它的产物。人类审计也有实证清单（二手对比）：agent 写的证明常 2–3 倍长、可能不完整、单函数耗费数百美元；须查 `assume` / `admit` / `external_body` / `axioms` 与被改过的 spec |

> **一句话**：四层的定位大体成立，但「运行时守护」是另一套管道、「APOLLO 式」覆盖的是证明而非规约，而**四层之间缺了一层中介**（见 §3）。

## 2. CNL 一手 / 二手实践（「更明确的业务语言」落在哪）

| 实践 | 形态（证据等级） | 给本仓什么 | 不借什么 |
|---|---|---|---|
| **SBVR 1.5**（OMG, 2019-12，[规范](https://www.omg.org/spec/SBVR/1.5/PDF) / [版本页](https://www.omg.org/spec/SBVR/1.5/About-SBVR)，一手） | 「业务词汇与业务规则语义」标准；可用**谓词逻辑 + 少量模态算子**解释；RuleSpeak / Structured English 记法；MOF/XMI 交换；明确 *conceptualized optimally for business people rather than automated processing*，且 *linguistic analysis itself is outside the scope* | **「业务语言」的标准答案**：业务词汇 / 规则语义、术语与含义分离、可逻辑解释、可机械查不一致与缺口 | ① 它给**语义与词汇**，**不给解析器**——文法与 parser 要另建（I2）。② 它自述业务语言「独立于信息系统设计」；照搬会在链外造一份静态稿式真相，正是 [`0038`](../adr/0038-delete-render-layer.md) 删掉的东西（I5） |
| **ASD-STE100 Simplified Technical English**（1983 起，Issue 9 / 2025-01；[skill 自述页 1](https://www.typingmind.com/skills/danyuchn-asd-ste100)、[skill 自述页 2](https://www.skill4agent.com/en/skill/aminblg-simpleenglish/simple-english) 为一手自述；[实测报道](https://provenbrief.com/story/a-1983-aerospace-standard-for-unambiguous-writing-is-becoming-the-unlikely-weapo)、[独立聚合](https://agentlenshq.com/blogs/38b30e50-87dd-44ea-b7d0-71ce32d746c8) 为二手） | 约 900 词受控词表、53 条规则、指令≤20 词 / 描述≤25 词、主动语态、禁 `should/would/may/might`。做成 agent skill 后，项目自测在 **6 个模型 × 8 个写作任务**（96 次生成）上降低 72.9% 违规且输出更短；独立聚合给出逐模型 41%–82% 降幅 | 「结构性约束优于 prompt-nag / post-process」的工程实证：*The constraint is structural, not advisory*；约束在**生成 token 之前**收窄输出空间。**但适用范围窄**（见不借列） | ① 只是写作规范，**不带形式语义、不编译到逻辑**，不能当检查点属性的载体。② **skill 自述明确排除** `code / identifiers / commands / quoted errors`，并写明「不适用于 voice / nuance / persuasion 是重点的文本」「创意与营销文案不用」⇒ **不能外推为「agent 全部输出 CNL 化」**。③ 该数字是项目自测（96 次生成、regex linter 自评）、非独立复现；独立聚合只是转述同一 benchmark |
| **ACE**（Attempto Controlled English，苏黎世大学 1997 起；[概览](https://aiwiki.page/en/controlled-natural-language)，二手） | 严格文法 + 受控词汇，每句**恰好一种逻辑解释**，自动译成一阶逻辑 / OWL / SWRL | 「受限文法 ⇒ 确定语义 ⇒ 可自动推理」这条链路的原型 | 一阶逻辑表达力超出本仓所需；CNL 是一族方法，**没有单一标准语言**可直接采用 |
| **FRET / FRETISH**（NASA；[应用论文实例](https://starlibrary.org/opencontents/api/link/002563a0db24c1c3d4537b2c7dc38988)，二手） | 结构化自然语言需求，**自动生成 LTL 时序逻辑语义**，带 realisability checker；需求常须拆成多条 FRETISH | 证明「业务可读声明 → 可形式验证命题」的编译链是成熟的；对位 [`../open-questions.md`](../detail/open-questions.md) **A1**「语法层如何产出可证命题」 | 时序逻辑与航天需求语境；引入即引入新规约语言，不排期 |
| **Grammar-constrained decoding**（Outlines / XGrammar / Guidance-llguidance / GBNF，[概览](https://aiwiki.ai/wiki/structured_output)，二手） | token 级 mask **阻止非法 token 生成**，而非生成后校验重试；`prevents invalid tokens from being generated in the first place` | 与 [`../features.md`](../detail/features.md) **F08 / B8** 的缺口同形：现仓是「替换在**执行期**、非法形状仍落 denial」，语法层验收要求「不可表达且**不产生拒绝记录**」 | 属**生成期约束**，不等于仓内 `Command` 形状约束；**不据此回写 §1–§4 的设计**（[`../features.md`](../detail/features.md) §5.4 纪律） |
| **Doc2Spec / CLOVER**（[arXiv:2602.04892](https://arxiv.org/html/2602.04892v1)，预印本一手） | 多 agent 从自然语言编程规则**归纳领域文法**，再用文法约束生成形式规约；Rust / Solidity / Java 七个基准，precision +0.27 / recall +0.11 | 「LLM 辅助**文法归纳**」比「LLM 直接写规约」更可靠，是「降低规约维护成本」的实际落点候选 | 面向 API 使用规则与符号执行，不是检查点协议；预印本、未独立复现 |

## 3. CNL 化的准确含义，以及四层里缺的那一层

**CNL 化不是「让 agent 写得更规范」。** 是把自然语言收敛成**受限文法 + 确定语义 + 可编译到逻辑/规约**的中间表示。CNL 的四类检查（[概览](https://aiwiki.page/en/controlled-natural-language)，二手）恰好给出分界：

| 检查 | 判什么 | 对应本仓 |
|---|---|---|
| 词汇合规 | 词与义项是否获准 | 语法层：受控词典 / 动词表 |
| 语法合规 | 结构是否符合文法 | 语法层：形状 |
| **可解释性** | 软件能否赋予**唯一合法表示** | 语法层：不可表达即拒绝 |
| **领域验证** | 内容是否真的正确 | **形式化证明 / 可达性**，语法层管不了 |

> 一个句子可以符合全部语言规则，却包含错误的测量值或不安全的操作信息。⇒ **CNL 只封可表达性与可解释性，不封可达性**——与 [`../contract.md`](../contract.md) §7「语法封可表达性、形式化验证封可达性」是同一条分界在自然语言侧的重现，也回答了为什么二者必须互补。

**缺的那一层**：四层映射里，TLA+ / Kani / Cedar / Lean 全都要求输入是**形式化工件**，而 agent 输出是自然语言；第 4 层的目标「对每个新任务注册其检查点属性」没有说明自然语言如何变成那个工件。**CNL 是两者之间唯一的可编译中介层**：agent 写 CNL 声明 → 编译成受控文法内的检查点属性 → 各工具消费。没有它，第 4 层「降低规约维护成本」没有落点；有了它，CNL 同时是 [`../open-questions.md`](../detail/open-questions.md) **G1**（检查点声明载体与格式）的一个候选答案（**但本轮不消解 G1**）。

**代价不能省**：CNL 降低的是**每条声明的审计成本**，新增的是**文法 / 词典 / 检查工具本身的持续维护成本**（表达受限：例外、时序、不确定性难写；残余歧义与语境依赖只能减少不能消除）。APOLLO 式修复不覆盖这块。故「CNL 降低维护成本」不是无条件成立，记为 I6 未决。

### 3.1 对象范围收口（建议，待用户确认）

用户说的是「agent 输出的 CNL 化」，但「agent 输出」跨三类性质不同的文本，必须分开判。外部核实后**没有任何一手实践支持「agent 全部输出 CNL 化」**；可用的证据全部落在窄范围内。

| 候选范围 | 外部证据 | 对本仓的判定 |
|---|---|---|
| **① agent 全部输出**（对话 / 推理 / 工具调用 / 落链声明一律 CNL） | **无一手支撑**。唯一近邻 STE 的 skill 自述页明确排除 `code / identifiers / commands / quoted errors`，并声明不适用于 voice / nuance / persuasion 为重点的文本；实测只覆盖 8 类**技术写作任务** | **不采纳**。① 与 `contract.md` §1「human / model 同为 intelligence、不歧视」冲突：把人读解释也压成受限文法，损害的是 intelligence 输出本身。② 与 F08／B8 语法层重复：命令形状由已注册原语封，不是 CNL 的活。③ 无编译目标：对话正文没有要编译成的检查点属性 |
| **② 声明性输出**：task 检查点声明 + A/B 准入规则 | **最硬的一手对位**：四层映射第 4 层原话即「对每个新任务注册其检查点属性」；FRETISH（→LTL）、Doc2Spec（→形式规约）都是「业务可读声明 → 可验证命题」的成熟编译链 | **推荐作为首选且唯一在议对象**。直接对位 F15 的 G1「声明载体与格式」与 I2–I3 编译目标；范围小、可证伪、是四层缺的那层中介 |
| **③ 工具调用 / 命令参数的结构化** | 有大量二手报道（如 [structured outputs 工程实践](https://quantumflowautomation.ai/blog/structured-outputs-ai-agents-production)，二手转述 LangChain 2026 报告 41%） | **不归入 CNL**——那是 schema / typed tool call，属 F08 语法层；把它算进 CNL 会混淆两个不同机制。分层做法（自由输入 → 语义映射成受控消息 → agent 执行）见[中文社区整理](https://www.hqwc.cn/a/1396556.html)（二手），其「受控英语不取代自由文本、只在需要确定性处约束」与本节一致 |

**收口建议（不是决定，待用户确认）**：CNL 化的对象 = **② 声明性输出（task 检查点声明 + A/B 准入规则）**；① 全部输出不采纳、③ 结构化工具调用归语法层不归 CNL。这样「业务语言」才落到四层缺的中介层上，而不是变成一套覆盖所有文本的第二语言。**本建议不消解 G1**：检查点声明的载体与 wire 形状仍按 G1 未决；不改变 F15 验收、不新增 feature、不排期、不选工具。

### 3.2 feature 设计工件作为 CNL 落点，与「CNL 率」的形态修正

用户 2026-11-16 提出：**feature 用 CNL 写**（方便测试、记录、长期维护）；并附带前提「如果这不是单纯的 fastfood / slop project」⇒ **CNL 率是 feature 设计的健康度审查**。本节只核实与对位，不改 feature 判据、不写文法。

**① feature 用 CNL 写——成立，且有成熟先例，但只是轻量 CNL。** 最接近的一手实践形态是 **Gherkin / BDD**（下列均为**二手**文档站／博客：[Gherkin 概念](https://asdlc.io/concepts/gherkin)、[Given-When-Then 作为思维结构](https://speclr.dev/blog/gherkin-basics-given-when-then-is-not-a-template-it-s-a-thinking-structure)、[BDD 实践](https://qapractices.com/documentation/behavior-driven-development-practical-guide)、[TDD/BDD 手册](https://themissingmanual.dev/guides/tdd-and-bdd-no-nonsense/2)、[中文 BDD 实务](https://blog.waterballsa.tw/ai-bdd-2-executable-spec)）：Given＝**已为真的状态**、When＝**单个触发动作**、Then＝**外部可观察结果**，三段顺序被解释为「状态 → 事件 → 状态转移」（speclr 转述 Uncle Bob）；Cucumber / behave 把它接成可执行规格与 living documentation。这逐条对应用户的三条收益——可测试（step definitions 绑定真实断言）、可记录（规格即文档）、可长期维护（规格随 feature 演进）。

**与 §3.1 对位**：feature 的「可证伪验收」列本质是**声明性输出**，落在 §3.1 的 ② 范围内，且是最上游的一种——先于 task 检查点声明（G1）与 A/B 准入规则，正好补上四层第 4 层「注册检查点属性」之前的那一格。对位 [`../features.md`](../detail/features.md) §0 第 3 条「验收判据唯一且可证伪」与第 5 条「开发与测试同粒度」：**CNL 化是这两条的受控化加强，不是新 feature、不改 wire 形状**。

**但必须拆开**：Gherkin 只有**步骤形状**的约束，形式语义靠 step definitions 胶水绑定，解析器和文法不自足（二手）；它是轻量 CNL，不提供可达性证明。⇒ 支撑「可测试性 / 可审计性」，**不等于正确性**，与 §3 的「语法封可表达性、证明封可达性」一致。ISO/IEC 25010 把 testability 归入 maintainability（[二手解读](https://www.irc-coding.de/en/iso-25010-software-quality-characteristics)）可作「维护性是公认质量属性」的背景，但**不作本仓依据**：它评的是软件产品质量而非 feature 设计质量，且 Quamoco 把它加权成 [0,1] utility（[二手](https://emergentmind.com/topics/iso-iec-25010-quality-model)）——正是本仓不要的分数形态。

**② 「CNL 率」作为健康度审查——意图保留，形态必须改。** 两个反对把「率」做成阈值 / KPI 的理由：

| 风险 | 依据 |
|---|---|
| **Goodhart**：measure 一旦变 target 就失去测量价值，理性主体会优化指标而非被指标代表的目标。原始表述 Goodhart 1975「any observed statistical regularity will tend to collapse once pressure is placed upon it for control purposes」，通称 Strathern 1997「when a measure becomes a target, it ceases to be a good measure」（[Gresham College 讲座](https://www.gresham.ac.uk/lectures-and-events/the-perverse-and-the-reverse-how-bad-measures-skew-markets)、[PubMed 社论](https://pmc.ncbi.nlm.nih.gov/articles/PMC7901608/)，均二手转述；未直接引用 1975 原文） | 若设「CNL 率 ≥ X%」为准入门槛，最优策略是把判据改写成**看似受控**的句式——得到合规的数字、失去真正的可证伪性，与 §3「合规句子仍可能内容错误」同形 |
| **与本仓形态冲突**：F07 输出 `Incomparable(Missing[])`＝列缺失、不近似；[`../features.md`](../detail/features.md) F13 零分数、零胜负、零自动动作。连续「率」＋排名会把「健康度」变成比较器，落进 `0017` 三禁的语义邻域（三禁作用域只在 A/B 靶心层，此处**不直接违反**，但方向相悖） | 健康度审查应与 F07 同形：**列出哪些 feature 的验收判据尚未成为受控声明，逐条列 ID 与缺口**，不给总分、不排名、不自动动作 |

**修正建议（不是决定，待用户确认）**：保留「feature 设计健康度审查」这个意图，形态取**二值判定 + 缺失清单**——每条 feature 的验收判据「是 / 否」为受控声明，未通过者列具体缺口（如「未给出严格相等判据」「触发条件不可观察」），**不计算连续率、不设阈值、不做准入门槛、不排名**。用户「不是 fastfood / slop project」的前提恰好支持：长期维护才值得付 §3 / I6 的文法与词典维护成本；但成本只在声明面支付，不是把全部输出压成 CNL。本建议**不新增 feature、不改 §1 判据、不写文法、不排期、不选工具**，登记为 [`../open-questions.md`](../detail/open-questions.md) I8 / I9。

### 3.3 feature 作为 spec 链中枢：SBVR 类型 CNL，与「表达 × 验证」张力

用户 2026-11-16 06:43：feature 设计「承载很重」，含 PRD 提案、ADR 设计；feature 本身是**开发 / 验证 / 测试都需要的 roadmap（大致）**，可视为某种 **spec 驱动**；「表达和验证都是很有张力的需求」，正在思考 **SBVR 类型的 CNL**。本节只核实与对位，不改文档分工、不改判据。

**① SBVR 的机制真的存在，且比 §2 写的更具体（一手规范 + 二手转述）。** 一手：[OMG SBVR 1.5 规范](https://www.omg.org/spec/SBVR/1.5/PDF)（§2 已引）；二手转述：[Wikiwand](https://www.wikiwand.com/en/SBVR)、[wiki2](https://wiki2.org/en/Semantics_of_Business_Vocabulary_and_Rules)、[MDPI ID2SBVR](https://www.mdpi.com/2504-2289/6/4/119/html)（论文一手）、[SciTePress NL2UMLviaSBVR](https://www.scitepress.org/PublishedPapers/2011/35098/35098.pdf)（论文一手）。核心：**事实类型**＝名词概念 + 动词概念（动词短语）；规则两类——**结构规则**用真势模态 `it is necessary that` / `it is possible that`，**操作规则**用道义模态 `it is obligatory that` / `it is permitted that`；模型是**声明式而非过程式**，经 semantic formulations 落到带类型的谓词逻辑 + 受限模态逻辑，基于模型论解释。这给「业务可读 → 可机械判定」提供了比 STE 强得多的语义骨架：§2 的「SBVR 只给词汇不给解析器」要补一句——**它给语义与逻辑形式，不给具体语言的解析器**（RuleSpeak / Structured English 是记法）。

**② 但「表达力最强」恰好是本仓的反向。** 二手转述称 SBVR *has the greatest expressivity of any OMG modeling language*，支持带类型一阶谓词 + 等式、受限高阶（Henkin）、受限真势/道义模态、集合与数学。**本仓 `contract.md` §7 的裁决是「故意限制表达力换可判定性」**（`0049`、`0045` §7；Cedar 官方 *balance between expressiveness and analyzability* 是同向工业先例）。⇒ **SBVR 类型 CNL 在本仓只能借语义骨架（事实类型 + 两类模态 + 声明式 + 逻辑形式），不能借「最大表达力」**——这正是 §3.1「语法封可表达性、形式化封可达性」的分界：把模态逻辑的强表达力当特征引进来，等于把不可判定性引进来。用户「表达和验证很有张力」的直觉对位准确，但**本仓已经选边**：验证优先于表达，靠限制形状换可判定性。

**③ spec 驱动的工件链有外部形态，但证据全二手，且会撞本仓两处。** Gherkin（§3.2）、[Spec Kit / Kiro / OpenSpec 综述](https://www.stride.page/learn/ai-coding-agents/spec-driven-development)、[SDD 指南](https://www.augmentcode.com/guides/what-is-spec-driven-development)、[SQLI 洞察](https://www.sqli.com/int-en/insights/specification-ai-agentic)、[SDD 评论](https://www.dainemawer.com/spec-driven-development)（均二手；Kiro 用 EARS 记法 `WHEN … THE SYSTEM SHALL …` 属二手转述）。可借的形态：工件链（PRD → spec / 验收判据 → plan → 测试）、「spec 先于实现、实现偏离时先改 spec」、spec-anchored（spec 与 code 共同演进、自动测试校验）成熟度。**两处撞车**：
- **ADR 会被前置化**：SDD 把 ADR / design decision 放进 spec 的组成部分（前置契约），而本仓 `adr/README.md` 明定 ADR 是**事后决定记录**、「ADR 不是唯一真相」是用户口径。把 ADR 塞进前置 spec 链会改变它的性质——这与 0045–0049 分化时「决定记录不承载机制 / 未决 / 设计稿」是同一条纪律。**正确对位**：PRD＝提案（意图，前置）；ADR＝决定记录（事后，可修正）；feature＝开发 / 验证 / 测试的**共同索引**（§0 规则）；测试＝判据执行（§5 测试 enum）。feature 是中枢**索引**，不是把 PRD / ADR 吞并成一份前置规约。
- **「roadmap（大致）」≠ 进度**：`features.md` §0 第 6 条明定「本文是设计基线，不是进度；进度只在 `ROADMAP.md`」。用户说的 roadmap 按「共同索引 / 路线」理解，不按排期理解；功能排序仍只在 `02-priority.md`，本文不解冻、不排期。

**④ 落点与边界**：登记为 [`../open-questions.md`](../detail/open-questions.md) **I10**（spec 链边界：feature 作为中枢索引的形状、ADR 不前置、PRD/feature/测试三者的绑定方式）、**I11**（SBVR 类型 CNL 借语义骨架不借最大表达力；模态子集与可判定性边界）。不写文法、不建 `specs/`、不改 `features.md` §1 判据、不改 ADR 正文与权威链、不改文档职责表、不新增 feature、不排期、不选工具。

## 4. 与本仓的边界（不可越）

1. **不得成为链外第二真相。** 任何 CNL 声明、形式规约或策略集都只能是**派生 / 投影 / 编译中间物**；判定仍须回到 `can(op, V)` 与链，版本与编译结果须可绑链（与 **A2**、**B1**、[`0038`](../adr/0038-delete-render-layer.md) 同形）。Cedar 的静态策略集、SBVR 的「独立于信息系统设计」都是本仓不能照搬的形态。
2. **chain 即 trace**，不为「运行时守护」另建插桩 / 第二运行时；规约符合性检查落在设计期或 append 前，**不做成事后门禁**。
3. **不新增 feature、不改 wire 形状**：三视图的先例是「未排期设计稿不登记为 feature」；CNL 化同理。[`../features.md`](../detail/features.md) §1 的 15 项、§2.3 的 B1–B11、§4 的 S1–S12、§5 的一次性盘点计数与结论，**均不因本轮改动**；F15 的 G 组未决不被消解。
4. **不解封任何冻结**：A/B 策略性冻结、[`0017`](../adr/0017-ab-target.md) 三禁、[`0038`](../adr/0038-delete-render-layer.md) STOP、[`0045`](../adr/0045-projection-first.md) 投影验收前置不变；**A6**「形式化正确性证明」仍是不排期；**A5** 的 TLA+/Lean 最小切口只是观点，不升格为方案，不建 `specs/`。
5. **不引入依赖**：本文列出的工具、语言与库都是外部核实对象，不是仓内依赖、不是选型结论、不进构建、不排期。

未决逐条见 [`../open-questions.md`](../detail/open-questions.md) **I 组**。
