# 产品定义（唯一权威）

更新 2026-11-09。与任何旧文档冲突时以本文件为准。

## 主干

**一句话（EN）**：ReAssay is a registration-oriented, reversible execution and experimentation system — finite registered instructions, append-only Event / Forward / Backward histories, and controlled replay across capability versions.

**一句话（ZH）**：以有限可逆指令构建执行基础，以 Registration 管理能力版本，以 Forward / Backward / Event 建立历史，以 Mock 与 Replay 支持实验；外部调用方自由组织策略，内部资源服务严格保持边界。

**首要目标**：系统本身可优化（optimisability）。长期使用是可能结果，不是设计成立的前提。两类核心产出：

1. **执行能力**：稳定、有限、受约束的基础执行。
2. **优化能力**：用历史对不同注册版本做 Replay、Mock、配对对照与比较。

**定位**：不是 Agent Framework，也不是把工作流、工具、模型、文件系统统一成一种抽象的运行时。面向需要验证「换工具 / 换策略会不会更好」的 agent 开发者时，它是给执行加「可回测性」的层；诚实形态＝单机、文字优先、最小核心。数据主权是能力的结果，不是产品名。

**三条架构原则**：

1. 内部能力有限，注册严格。
2. 外部策略自由，内部机制不感知其业务语义（Task / Composition 是调用方的事，不是内置抽象）。
3. 历史不可覆盖，系统通过历史实验持续优化。

**Registration 是版本边界**：注册定义变化 → 新的注册版本；执行实例引用明确的注册版本。不另建平行的 Instruction Version 体系，也不把每次调用抽象成新的参与者类型。

**谁是谁**：Registration 是内部特权面。除此之外**全是外部用户**（人 / Agent / 调用方）——只能走已注册指令，没有壳层特权。

**用户**：需要验证「换工具 / 换策略会不会更好」的 agent 开发者。**第一个真实用户是自己**：外部 agent 通过 fs 指令改 Reassay、编译、跑测试，内核用回放 / AB 给出证据（自举）。只想跑起来一个 agent 的人不是用户。

**跑外部代码的唯一合法路径**（不是自由 `bash -c`）：

1. 脚本作为 **FS 上的资源** 被登记进 Registration（有版本、有边界）。  
2. 调用方发出的是**注册指令**（替换任意 shell 字符串），不是「随便一句 bash」。  
3. 指令把脚本交给 **Compiler**（独立注册服务）→ 产出二进制制品（内容寻址）。  
4. **Process**（独立注册服务）按声明跑该二进制，记录退出/输出/改动；逆元如实标为不可逆或补偿。

禁止的是「指令里塞任意命令行、当场 `bash -c`」。允许的是「已注册脚本 → 注册指令 → 编译 → 跑二进制」。现状：自由 `exec` 已拒绝；合法路径为注册指令 `compile`（Compiler 制品）与 `process`（按制品跑并入史）。

**价值排序**（是排序不是愿望）：① 反事实（配对回测 + 临时重放）② 可信度（不可复现显式报出，宁可说复现不了）③ 数据主权（append-only 开放格式、可导出）④ 安全边界。①②冲突时保 ① 的机制、保 ② 的诚实；③④ 任何时候不为 ① 让步。

**边界 / 反目标**：无限插件生态、任意运行时注入、任意全局事件拦截、无限制工具集合、每个概念独立微服务、强制一切皆文件、假全局 ACID、要求所有操作严格可逆、要求所有历史实验完美复现、通用 agent 编排平台、大而全 tool 抽象——都不做或晚做。兼容现有生态，但不接受生态中的所有扩展机制。

**MVP 唯一硬指标**：快照 → fork → 换工具 → 重跑 → diff → 归因 跑通一次。闭环不通，不加任何新功能。**现状：闭环能跑通一次，但 fork 是临时的（`/v1/replay` 从检查点重放，跑完即弃），不是可以继续写下去的分支。**

**一句话风险**：滑成「日志 + 回放系统」；fork / override 一推迟就失去差异化。

**犹豫时问**：这一步是否让闭环更可信或覆盖更广？不是就停。

## 实现

演进路线以根目录 [ROADMAP.md](../ROADMAP.md) 为准（**Assay → Edit（VS Code）→ Brief**，Go 主干）；本文件只保留定位、判据与 MVP 硬指标。

**当前载体**：`go/` 单 exe、`go:embed` UI。除对象压缩外以标准库为主（唯一允许的压缩依赖见 04）。服务边界按执行责任 / 资源所有权 / 权限 / 并发 / 生命周期划分；微服务是并发与隔离的可选载体，不是项目目标。第二个独立服务尚未实现。

**fs API 只有三类**：①内部注册指令（必须可逆，帧同时维护 `forward` / `backward`）；②timetravel 只读投影（kernel 消费，输出任意逻辑时刻的 snapshot）；③外部实体（注册 + 身份核验，形式上建模，内核不代做 I/O）。

**产品面**：Assay / Edit / Brief 三脸（规格见 [`design/faces.md`](design/faces.md)）。当前实现为 Go + htmx；HTMX 是实现选择，不是与 Registration / History 同级的架构原则。

**闭环落点**：`go/store.go`（内容寻址 + append-only 日志）、`go/exec.go`（每步一条指令、一次授权、一帧）、`go/backtest.go`（同 checkpoint + pin 输入 + 换版本 → 重跑 → diff → 只归因）。HTTP：`POST /v1/backtests`、`POST /v1/commands`、`POST /v1/replay`。

**历史与可逆**：Forward / Backward / Event 只追加、不覆盖。可逆性如实区分：严格逆操作、补偿操作、可重放操作、不可逆（如 `External` exec）。写能力在注册时声明逆元，并以同一文法的指令文本记入帧。记录 id 用 **HLC** 指认；**序只用 `seq`**。

**可逆空间 ≠ 仅 Filesystem**：Filesystem 是第一个 `Module` **种类**，不是宇宙，也不是单例。必须能登记命名实体（`fs1` / `fs2` / `fs3`…）；每个实体自有状态、Forward/Backward 与 Digest；Agent/Model 跨实体沟通靠显式寻址，不靠匿名全局世界。Journal 是「记录的记录」——执行事实与 Registration 变更都入史。第二批裁决见 [`04-design.md`](04-design.md) 与 [`specs/spaces-v1.md`](specs/spaces-v1.md)。

**Mock**：根据历史 Event / Forward / Backward 生成可控实验输入，并区分历史观测、Mock、重新采集的外部输入。统计选优层已剪除（见 09）；当前机制面是配对 backtest + 反事实 replay，不做 PASS/选优结论。

**fork 的形态**：反事实重放——从检查点重放记录下来的指令，最多换掉一句，两臂逐步比较世界，差异归因到第一处不同的步。没有持久分叉树。可换的东西仍只有本仓库注册的版本；接自己的工具记在 ROADMAP。

**Filesystem（及同类资源服务）**：机制，不是策略。提供有限指令、Registration、资源状态、权限隔离、Forward/Backward/Event、可恢复与可追溯。不理解 Task / Composition / Agent 工作流 / 外部策略。外部用自己的脚本、Agent 或程序组织调用。

两条不肯让步：配对必须真的成对（同 checkpoint、同任务）；`Conclusion.claim` 拒绝 `selection`——运行时只给证据，不给「该选哪个」。

## 分支细节

**2026-11-05 晚：统计/实验层整条剪除**（路线 3 不再推进）。CIEL 的 checkpointed paired intervention 曾作为方向，但其统计口径 6 项未落地，把半成品层留在主干里比没有更坏——处置记在 09。产品当前只给闭环机制证据，不做统计选优。

两次裁决：归因 ≠ 选择；授权＝匹配版本 + 时间段 + 时间因果图（`no_grant` / `not_yet` / `expired` / `not_causal`）。replay（沿用父线输出、不许改）vs explore（重新取、可换工具）：replay 下任何差异即 `ReplayDivergence`，不许继续归因。原文见 git 历史。

**2026-11-09**：将 optimisability / Registration 版本边界 / 机制与策略分离 / 反目标写入本文件主干；实现仍以 `go/` 与临时 fork 为准，不回退到已冻结的 Python/`web/` 运行时。
