# 开源 Agent Harness 对照研究

日期：2026-10-24
范围：把四条工程抱怨映射到现有开源项目的内部逻辑、交互、知识复用、更改自由度、插件接口。
方法：公开源码解读、官方文档、论文与二次研究交叉核对。本文记录结论与来源，便于后续设计。

---

## 0. 研究范围

对照对象按「能看见源码、能对照机制」筛选：

| 层 | 项目 | 角色 |
|---|---|---|
| 终端 harness | Codex CLI、OpenCode、oh-my-pi (omp)、DeepSeek Harness (dsh)、Kimi Code、Qwen Code、Gemini CLI | 主循环、压缩、插件、缓存 |
| 结对 / IDE | Aider、Cline、Goose、Continue | git 快照、审批门、MCP |
| 自主工程 | OpenHands、SWE-agent、Open SWE / LangGraph Deep Agents | ACI、沙箱、task/executor |
| 记忆层 | Letta、Hermes、Context Mode、Mem0 | 跨会话、压缩抗遗忘 |
| 协议层 | Agent Skills (agentskills.io)、AGENTS.md、MCP、Open Plugins | 能力封装与发现 |

主循环在所有项目里都是同一骨架：采样 -> 批量执行工具 -> 结果回灌 -> 直到模型停。分化发生在骨架下面：谁是事实源、上下文怎么本地组装、接口给模型看什么、人能不能改路径。

源码对比第 01 篇把骨架下的分化收成四个流派，由三个初始约束决定（语言/运行时、谁是事实源、宿主数量）：

| 流派 | 项目 | 画像 |
|---|---|---|
| 原生内核 | Codex、omp | 热路径沉到 Rust：循环、沙箱、shell、tokenizer 编进进程 |
| 事件溯源平台 | dsh、OpenCode、Kimi v2 | 会话即事件日志，状态可重放、可审计、可投影 |
| 产品生态 | Qwen Code、Kimi Code | daemon、IM、desktop、CUA、IDE、SDK 围着自家模型 |
| 标准工程 | Gemini CLI | 策略引擎、OTel、evals、perf 基线，深度绑定 Gemini |

God Object 样本直接解释「默认不允许流程优化」：Codex `session/mod.rs` 4273 行、Gemini `Config` 4199 行、Qwen scheduler 6496 行、omp `agent-session.ts` 9659 行。改路径等于改内核。

---

## 1. 反对「宣传上的人性化」

抱怨要点：agent 是被迫的上下文连续性；上下文永远是够用优先；API 调用应在本地构建上下文；ML 时代关键是实验、参数、框架、反馈；受控预算的自由策略优于死路径，但业务必须剪枝到约 95 分；task + executor 直观，实践中耦合很强。

### 1.1 现有项目实际在做什么

宣传层常说「记住你、理解你、连续对话」。工程层全部在做同一件事：窗口有限，必须本地决定这一轮喂什么。

OpenCode 的消息在 SQLite 无限堆积，真正发给模型的是 `MessageV2.toModelMessages()` 的投影。压缩是两阶段：先按 `PRUNE_PROTECT = 40_000` 确定性裁掉旧工具输出（另有 `PRUNE_MINIMUM = 20_000`，可回收量不够就不剪；跳过最近 2 个 user turn；skill 永不被 prune），再让隐藏 compaction agent 按固定 Markdown 模板写摘要。两份二次研究对模板栏目不完全一致：lin-guanguo 记为 Goal / Instructions / Discoveries / Accomplished / Files；尘中远记为 Objective / Important Details / Work State（Completed/Active/Blocked） / Next Move / Relevant Files。共同点是强制分段、空段写 `(none)`、保留精确路径和错误串。插件钩子 `experimental.session.compacting` 可注入或整段替换摘要提示词。

七家源码对比（codex / gemini-cli / qwen-code / opencode / kimi-code / dsh / omp）给出同一骨架：

1. 估 token
2. 触发阈值（50% 到 85%）
3. 先裁剪还是先摘要
4. LLM 摘要
5. 重注入尾部保留段（在 tool_call / tool_result 边界切开）

「连续性」是预算决策的副作用。阈值从 gemini-cli 的窗口 50%（早压缩、永不溢出）到 kimi/qwen 的 85%（尽量留原文，单次摘要更贵）。Codex 的 `BodyAfterPrefix` 把长 system prompt 从阈值计算里扣掉，避免开场就被推过窗口。dsh 的不变量是「模型可见 <=> 已记录」。omp 把历史渲染成 PNG 交给视觉模型读（snapcompact），压缩本身变成确定性渲染；默认方法链 `remote → snapcompact → handoff → shake → soft`。

Aider 更极端：本地用 tree-sitter + PageRank 建 repo map，按 `--map-tokens` 预算塞进固定顺序的 `ChatChunks`（system -> examples -> readonly -> repo map -> done -> chat files -> cur -> reminder）。模型看见的是本地拼好的块，不是「对话人格」。

### 1.2 实验 / 参数 / 框架 / 反馈

SWE-agent 的核心结论：同一模型，只改 Agent-Computer Interface（ACI），SWE-bench 从裸 bash 约 7.5% 升到定制 ACI 约 12–18%。花在工具接口上的时间，价值高于花在「更像人」的 prompt 上。

ACI 四原则：

1. 简洁反馈（信息密度高、噪声低）
2. 上下文管理（分页查看器，每次约 100 行带行号，禁止一次 dump 整文件）
3. 护栏（编辑后跑 linter，非法 edit 丢弃并重试）
4. 工具捆绑（open / scroll / goto / edit / search / submit，动作少而稳）

反馈回路已经产品化：

- Aider：lint + test 失败自动回灌，最多 3 次 reflection
- OpenHands / Open SWE：sandbox 里跑测试，Reviewer 节点把失败当观察
- Gemini-cli：压缩后用第二阶段 Probe 自校验摘要是否漏了路径、工具结果、用户约束
- Qwen-code：压缩失败熔断 3 次后 NOOP，防止摘要模型挂掉时每轮烧一次 API

这些是实验装置：阈值、保留段、摘要模板、护栏都是可调参数。人性化叙事把它们藏进「记忆」。

### 1.3 受控预算的自由策略 vs 死路径

实践里已经分成三档自由度（源码对比第 07 篇把 plan 从软引导排到工具层硬隔离）：

| 档 | 代表 | 策略 |
|---|---|---|
| 软引导 | dsh plan = log-only + guidance 提示词 | 模型仍可乱走 |
| 工具硬隔离 | OpenCode plan：edit 全 deny，只放行 `plans/*.md`；Kimi：写路径必须等于当前 plan 文件 | 路径被剪枝到文件级 |
| 图编排 | Open SWE：Manager -> Planner -> Programmer <-> Reviewer，LangGraph 持久化 | 人可审 plan，循环有上限 |

子代理治理也分四型：继承（权限/模型从父来）、协议（wire 契约）、隔离（独立 session）、监督（omp advisor 独立盯主代理）。task/executor 的耦合强度按这个谱系变化。

「95 分业务剪枝」对应的工程手段是：默认给探索预算，在业务关键点用确定性规则剪枝（破坏性命令正则、计划文件锁、lint/test 门、step budget）。OpenCode 的 plan/build 双 agent、Aider 的 architect/editor 双模型，都是把「想」和「做」拆开，同时承认二者在文件编辑处会重新耦合。

### 1.4 Task + Executor 的真实耦合

OpenCode：`tool/task.ts` 给子代理独立 SQLite session，可 `task_id` 恢复。主会话只收回最后一段 `<task_result>`。隔离在会话层，耦合在权限继承和模型继承。

Open SWE / Deep Agents：`task` 工具 spawn 子代理，子上下文隔离；主图仍要 join 结果、处理 sandbox 生命周期、把 Linear/Slack 线程 ID 钉死。Planner 与 Programmer 在代码上是不同 graph node，在运行时共享 sandbox 与 repo checkout。

结论：task/executor 作为概念边界有用；作为进程边界，必须共享：工作区、权限、预算、可复现日志。强行解耦会把「世界状态」（后台任务、未提交 diff、跑着的测试）弄丢。Qwen-code 压缩后显式注入 `<background-tasks>`，就是在补这个耦合。

---

## 2. 非透明软件、工程化、接口简单、快照与计费

抱怨要点：能迅速定位接口的只有自己的脚本、skill、某些 hook；默认不允许流程优化太弱；长期意图更像 watchdog / lint / fingerprint，而不是一次性 hook；对抗式审查是精髓；数据结构应被限制，确认与纠正器关键；插件赞同但接口必须简单，开源社区是 zero trust，开源的应是思路和数据；历史要快照和可复现 LLM 行动；client 按收费策略优化，prefix 不必字节级相同。

### 2.1 透明接口长什么样

现有项目里，人能「指到某一行」的扩展面，几乎都是文件系统上的小契约：

| 接口 | 形态 | 代表 |
|---|---|---|
| Skill | 目录 + `SKILL.md` YAML frontmatter | Agent Skills 标准；OpenCode / Claude Code / Goose 都吃同一布局 |
| Hook | JSON 把生命周期事件映射到本地命令，stdin 喂 JSON | Goose Open Plugins；Claude Code hooks |
| Recipe | YAML：instructions + extensions + parameters | Goose recipe，团队用数据分享工作流 |
| AGENTS.md | 就近层级 Markdown | 60k+ 仓库；Codex / Aider / Goose / OpenCode |
| MCP | JSON-RPC 工具发现 | 七家 harness 全做 client；Codex 同时做 server |
| 脚本 | 用户自己的 lint / test / watchdog | Aider auto-lint；OpenCode LSP diagnostics 入上下文 |

Goose 把 MCP 当唯一外部能力总线，Hooks 走另一方向：感知 agent 正在做什么（PreToolUse / PostToolUse / SessionStart…），退出码可阻断。这就是「零 Rust、零 MCP server、一个目录一个 JSON 一个脚本」。Zero trust 友好：开源思路和数据，执行权留在本地命令。

DeepSeek Harness 走另一极：一切皆 Cordis 插件，模型运行时都能 `cordis_define` 装新插件。更改自由度最高，认知门槛也最高（seam / profile / bundle / patch / waterfall）。用户抱怨的「接口必须简单」在这里被打穿。

### 2.2 工程化默认不允许优化

多数 harness 把流程写死在主循环里，优化入口只有：

- 压缩钩子（OpenCode `experimental.session.compacting`）
- 中间件（Open SWE：`check_message_queue_before_model`、自动开 PR）
- Goose 11 个生命周期 hook
- dsh waterfall：提示词按 order 排序，插件横切

「Agent 默认不允许优化」的根源是：主循环把策略、执行、记账揉在同一个 God Object。源码对比里的样本：Codex `session/mod.rs` 4273 行、Qwen scheduler 6496 行、omp `agent-session.ts` 9659 行。改路径等于改内核。

对长期意图，hook 一次性触发确实不够。更接近用户说的 watchdog / lint / fingerprint 的现成物：

- Aider `--watch`：文件里的 `# aider:` 注释被监视并执行
- OpenCode LSP diagnostics：工具结果进上下文前先过编译器指纹
- Gemini-cli `perf-tests/baselines.json`：冷启动 927.6ms 进仓库当回归阈值
- Context Mode：重工具输出进沙箱，会话事件进 SQLite FTS5，compaction 时按 BM25 取回，避免「压缩失忆」
- Goose scheduler：cron 表达式跑 recipe

对抗式审查：Cline 默认每步审批；Open SWE Reviewer 节点；Gemini 压缩 Probe；Aider 把 lint/test 当对手。精髓是第二个确定性系统盯着第一个生成系统，数据结构是测试结果、diff、诊断码，不是自由文本互夸。

### 2.3 限制数据结构，确认与纠正器

做得好的项目都在收缩自由文本：

- OpenCode 摘要强制五段模板，空段写 `(none)`
- SWE-agent edit：start_line / end_line / replacement，非法则丢弃
- Aider SEARCH/REPLACE 块，解析失败计入 reflection 预算
- Kimi plan：写路径锁死
- dsh：spill 超大工具结果到文件，上下文只留定位器
- Agent Skills：Level 1 只加载 name/description，Level 2 才读正文，Level 3 才跑脚本

确认器（人）和纠正器（lint / test / schema / 第二模型）是同一类东西：把输出从「一段话」变成「可拒收的结构」。

Zero trust 含义：社区贡献 skill/recipe/数据；运行时只信本地脚本和自己的 schema。插件市场可以有，执行面必须小。

### 2.4 快照与可复现 LLM 行动

持久化三层（源码对比第 03 篇）：

1. 快照式：gemini-cli 整段序列化当前对话。另有影子 git 三位一体回滚（文件 + 对话 + 工具参数），默认关闭。
2. 转录式：codex / qwen / kimi / omp，jsonl 或等价日志。resume/fork 已有，状态投影仍要现场重建。
3. 事件溯源：dsh / OpenCode，append-only 事件是唯一真相，UI、resume、审计都是投影。dsh 双后端 JSONL(zstd)/SQLite；格式版本不认识宁可拒绝。

可复现需要的最小集合：

- 发给模型的完整请求（含工具 schema、system、当时的文件快照哈希）
- 模型原始响应
- 工具入参与出参（大输出落盘 + 指针）
- 环境指纹（cwd、git HEAD、依赖锁文件）
- 预算与缓存命中

工程细节直接服务「分析师能重放」：

- 孤儿 tool_use 必须补配对结果，否则 provider 拒请求（qwen 合成错误响应；OpenCode `failUnsettledTools` 标 interrupted）
- 多进程写同一会话要租约：qwen 硬链接创建锁 + 进程启动身份防 PID 复用 + `O_NOFOLLOW` + 追加前 SHA-256
- omp 树形 JSONL + leaf 指针：fork 只挪指针再 append，原分支零拷贝
- Codex revert：线程 ID 不变，新建不可变 rollout 引用保留前缀；冷压缩前查 `RolloutReferenceIndex`，被 fork 引用的不压
- OpenCode revert：文件系统快照 + 回滚 revert 点之后的 patch
- Aider：每次成功编辑都是 git commit，`/undo` 是 git revert

这些才是「足够分析的内容」。聊天气泡不够。

### 2.5 Client 按收费策略优化 prefix

源码对比第 08 篇把前缀缓存分成三档：

| 档 | 项目 | 做法 |
|---|---|---|
| 数据结构稳前缀 | omp | StablePrefix 冻结 system+工具字节；AppendOnlyLog 只追加；改写只 trim 到最长稳定前缀；fork 继承 cache key |
| 协议无关断点 | OpenCode | CachePolicy 默认 3 断点（末工具定义 / 末 system / 最新 user）；仅 Anthropic/Bedrock 打 wire 标记 |
| 会话亲和 | Codex / Kimi / Qwen | `prompt_cache_key` 或 `metadata.user_id` 钉缓存槽；Codex 同一 turn 增量请求 + 粘性路由 |

用户判断正确：prefix 不必字节级相同。计费端只认「提供方认为可复用的前缀」。工程上要做的是：

- 稳定段尽量不动（system、工具定义）
- 易变段放最后
- 对任意调换不敏感的内容（只读文件、repo map 的中段）按定价决定是否保持顺序
- 缓存读/写分开记账（Codex、Kimi、dsh）
- 辅助调用分角色记账（Gemini 12 个 LlmRole：主对话、压缩器、循环检测器…）

自己能调推理端时，用 usage 锚点（dsh token-meter）而不是 chars/4。中文场景下启发式会系统性偏早或偏晚压缩：gemini-cli 非 ASCII 按 1.5/字会偏早压；OpenCode `length/4`、Kimi 非 ASCII 1 字 1 token 会偏晚压。七家里只有 omp 用原生 BPE（tiktoken-rs，9 种编码器）。

可扩展性四个面（源码对比第 09 篇）：MCP、自定义工具、多 provider、SDK。七家全做 MCP client，工具命名 `mcp__server__tool`；只有 Codex 同时是 MCP server。provider 开放性排序：omp（78 个注册文件 + owned dialect 伪造工具协议）> OpenCode > Qwen > Kimi > Gemini > dsh > Codex（只认 Responses API）。用户说的「接口必须简单」站在 omp dialect 和 dsh Cordis 的对面：扩展面可以大，给人定位的契约必须小。

---

## 3. 同会话切换上下文应当主动

抱怨要点：手动管理对话上下文和切项目，对人的 working set 很差；已经能忍受不够记住，也不需要全部记住。

现有产品几乎全是手动：`/compact`、`/resume`、新开 session、手动 `/add` 文件。对人的工作集不友好。

已经出现的「主动」苗头：

| 机制 | 谁 | 行为 |
|---|---|---|
| 主题偏移压缩 | Hermes | token 压力或 topic shift 时 compact；决策提取常驻 |
| 空闲抽取 | Gemini-cli memoryService | 会话空闲 3 小时、间隔 30 分钟、至少 10 条 user 消息才抽记忆，写入 inbox 等人审 |
| 语言感知注入 | opencode-agent-context | 按文件扩展名注入对应语言规则，Go 会话不进 TypeScript 规则 |
| 子会话隔离 | OpenCode task / Deep Agents | 探索类工作不污染主会话 |
| 工作区绑定 | Open SWE thread_id | Linear issue / Slack thread 钉死同一 sandbox |
| Fork | OpenCode / omp / Kimi | 分支探索；Kimi 还度量 fork 后缓存是否仍命中 |
| Watch | Aider | 人在 IDE 写注释，agent 自己跟过来 |

主动切换的正确粒度是「工作集」而不是「人格连续性」：

1. 当前目标（1 个）
2. 打开的约束（lint 规则、接口契约、禁止改的目录）
3. 最近可验证观察（测试、诊断、diff）
4. 长期决策的指纹（架构选择，结构化，非散文）

超过这个集合就切：新 task session、新 sandbox、或把旧段变成只读快照。工作集对应的是当前能核对的逻辑关系，不是会话人格。Agent 把窗口拿去模仿连续性，会挤掉人正在维护的那几条关系。

---

## 4. 搜索、数据格式、情绪洪流、The Big Five

抱怨要点：搜索和数据格式在现代极度重要；处在情绪和虚假信息洪流中；The Big Five 是人类认知的极限，这个观点有意思。

### 4.1 搜索与格式

编码 agent 里，搜索质量直接决定下一跳：

- Aider repo map：定义/引用图 + PageRank，按 token 预算剪枝
- SWE-agent：search 最多返回 50 条，逼模型写更精确的查询
- Context Mode：工具重输出进 SQLite FTS5，compaction 后 BM25 取回
- Continue：TF-IDF + embedding，`@codebase` 按需检索
- 七家 harness 内部几乎都没有把向量 RAG 当核心，这是明确空位

数据格式上的共识：Markdown 表格、带行号的代码、枚举参数、JSON schema、事件日志。自由散文是洪流的载体。对抗虚假信息的工程手段是：来源指针、可复现轨迹、第二系统校验。Hermes 把架构决策抽成 L0 一句 / L1 结构，30+ 条决策仍 <4k token，靠的是格式而不是更长的记忆。

### 4.2 逆数学 Big Five：人能维护的逻辑关系

逆数学（Reverse Mathematics，Friedman 1970s，Simpson 成书）把证明方向反过来：给定定理 T，找最弱的二阶算术子系统 S，使 T 与 S 在基理论 RCA₀ 上双向等价。试验场的经验事实叫 Big Five phenomenon：普通数学里绝大多数教科书定理，精确落在五个线性嵌套的子系统上。

| 系统 | 核心存在许可 | 证明论序数（约） | 人在维护什么 |
|---|---|---|---|
| RCA₀ | Δ¹₀ 理解 + Σ¹₀ 归纳：只承认可计算集合 | ω^ω | 逐步算得出来的对象 |
| WKL₀ | 无限二叉树有一条无限路径 | ω^ω | 紧致性 / 「存在一条走得通的路」 |
| ACA₀ | 算术公式可打包成集合 | ε₀ | 把「对每个 n 成立」收成一个对象 |
| ATR₀ | 沿可数良序做算术超限递归 | Γ₀ | 按一个良序一层层构造 |
| Π¹₁-CA₀ | Π¹₁ 公式可定义集合 | Ψ₀(Ω_ω) | 对「所有集合」做一次理解 |

Simpson 的尺子量的是存在性承诺的强度。RCA₀ ⊂ WKL₀ ⊂ ACA₀ ⊂ ATR₀ ⊂ Π¹₁-CA₀。每一档多承诺一点「这类对象存在」。几百条分析、代数、拓扑定理坍缩进这五档，等于普通数学的逻辑关系只有五层骨架。人作为证明者，能同时核对、传递、反驳的，就是这五层嵌套的许可，而不是任意多条彼此无关的断言。

中间地带存在，而且正好标出搜索爆炸区：Ramsey RT²₂ 严格在 RCA₀ 与 ACA₀ 之间，且与 WKL₀ 不可比。组合搜索一旦离开 Big Five，人就很难再维护「这条关系等价于哪条公理」。情绪文本和虚假信息的工程含义也在这里——它们连 RCA₀ 的可计算集合都构不成，却会占满工作集，让五档许可对不齐。

对 agent 的用法是把长期状态按存在许可分级，而不是按散文记忆加长：

| 档 | 人维护的关系 | harness 对应 |
|---|---|---|
| RCA₀ | 可核对、可复算 | lint / test / schema / 确定性 prune / 事件日志 |
| WKL₀ | 紧致搜索，路存在 | 有界工具搜索、plan 文件锁、50 条封顶 |
| ACA₀ | 算术观察收成一个对象 | 结构化摘要、usage 锚点、决策表 |
| ATR₀ | 沿良序迭代 | 按 plan 良序展开上下文；fork 是另起良序 |
| Π¹₁-CA₀ | 对全部痕迹做理解 | 全轨迹审计、对抗式审查、跨会话 fingerprint |

控制面也是这五档：能算的、路还在不在、观察能否收成集合、迭代有没有良序、审查是否量化了全部痕迹。人已经能维护的逻辑关系就这些；agent 多出来的自由文本是在五档之外制造不可核对的承诺。

---

## 5. 四条抱怨 × 现成机制 对照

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

## 6. 可落地的设计原则（从抱怨反推）

1. 上下文是本地编译产物。每一轮 API 调用由本地 assembler 按预算编译：稳定前缀、当前工作集、检索命中、结构化决策。对话历史是原料，不是产品。
2. 连续性降级为「够用」。默认主动切工作集。人已经接受遗忘，产品应当主动遗忘并留下指针。
3. 策略自由、路径剪枝。探索用 token/步数预算；业务关键点用确定性门（schema、lint、测试、路径锁）。95 分来自剪枝，不是来自更长的 system prompt。
4. Task 与 Executor 共享世界状态，分离推理上下文。子会话隔离 token；sandbox、git、权限、事件日志共享。
5. 扩展面只有三种简单契约：Skill（教怎么做）、Hook/Watchdog（盯正在做）、Recipe（可复现的一次任务）。接口小到可以 grep。
6. 默认允许优化流程。中间件/waterfall/compaction hook 是一等公民。God Object 主循环视为债务。
7. 所有长期状态结构化。决策、约束、验证结果用 schema。自由文本只作附件。确认器与纠正器成对出现。
8. 历史 = 可复现轨迹。事件日志 + 文件快照 + 请求原文。分析师能重放「当时模型看见了什么」。
9. Client 对着价目表编译前缀。稳前缀冻结；缓存读写分账；对顺序不敏感的块按定价决定是否保持字节级相同。
10. 搜索结果必须带格式和来源。在情绪与虚假信息里，格式是护栏，来源是指纹。
11. 长期状态按逆数学 Big Five 的五档存在许可分级：可算、路存在、观察可收成集合、沿良序迭代、对全部痕迹理解。人能同时维护的逻辑关系就是这五层；超出的自由文本不可核对。

---

## 7. 来源

### 源码级对照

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

### 项目与论文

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

### 逆数学 Big Five（第 4 条）

- Simpson, S. G. (2009). Subsystems of Second Order Arithmetic. 五子系统 RCA₀ ⊂ WKL₀ ⊂ ACA₀ ⊂ ATR₀ ⊂ Π¹₁-CA₀，Ordinary mathematics 的 Big Five phenomenon
- Friedman, H. (1970s)：逆数学纲领，从定理反推所需公理
- 中文框架综述：逆数学：从定理反推公理，用二阶算术系统给数学分类（2026-10）https://blog.csdn.net/weixin_28689507/article/details/167138914
- 五大基准子系统与强度测定：https://blog.csdn.net/weixin_30512965/article/details/167423579
- ISSAC 2026：ODE 陈述精确占据 Big Five 每一档，微分方程与逻辑原则互相可推，计算内容相同。https://dl.acm.org/doi/full/10.1145/3815436.3815454
- Ramsey / 中间地带：RT²₂ 严格位于 RCA₀ 与 ACA₀ 之间且与 WKL₀ 不可比（Seetapun–Slaman；Liu）。组合搜索离开五档后，等价关系不再能被人稳定维护
- Weihrauch 可归约性：把「∀x∃y」定理读成计算问题，与 Big Five 的存在许可对齐（arXiv:2409.19229）

### 横向指南

- Open-source coding agents 2026：Cline / Aider / Continue / OpenHands
- Harbor agent factory：22+ 真实 coding agent 的统一适配
- Agent harness benchmark（AIMultiple，固定 Sonnet 4.6 比编排差异）
