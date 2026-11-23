# ReAssay — 设计定义

> 本文是仓库根 [`../design.md`](../design.md) 的规范化版本。根文件是原始设计，
> 本文把其中的名词、边界和义务写死，供实现与检查引用。两者冲突时以根文件为准，
> 并立刻修本文；不要用实现去反推设计。
>
> 本文只写「应该是什么」。代码现在长什么样，在 [`../go/README.md`](../go/README.md)；
> 两者的差距只在 [`../go/README.md`](../go/README.md) 的「结构债」一节列一次，
> 不在这里重复。

## 0 产品结构

ReAssay 是一个由人和模型共同使用的工作环境。它有两层概念：用户态的
**Workspace / Project / Experiment**，内核态的 **File / Session / Configuration**。

完整定义、弱联系与机制推导见 [`OBJECTS.md`](OBJECTS.md)。本节只给读者一张地图。

### 0.1 三个视图与三个用户概念

| 视图 | 用户概念 | 人在这里做什么 |
|---|---|---|
| **Edit** | **Workspace** | 打开一个世界根，读、选、改、保存、恢复文件 |
| **Brief** | **Project** | 在项目里发起、追加、终止会话；看执行到哪、结果是什么 |
| **Assay** | **Experiment** | 开关、滑块、选择、调整配置；用实验比较候选配置 |

视图名仍是 Edit / Brief / Assay；Workspace / Project / Experiment 是它们常见的
用户态对象。三个视图是同一个系统的三种视角，不是三个应用。切换视图不改变系统
状态，不重载数据，不重建进程。视图不持有状态、不加锁、不直接碰磁盘；它们通过
命令面说话。

### 0.2 三个内核对象

内核不是「更快的用户态」，是**绕不过去的那一层**。判断标准只有一句：

> 绕过它，这件事还能不能完成？

| 对象 | 建立什么 | 为什么绕不过去 |
|---|---|---|
| **File** | 世界、路径、指令、链、逆元 | 没有文件就没有工作；没有链就没有可核对的历史 |
| **Session** | append-only 会话日志、位置、模型调用 | 没有日志就没有「发生过什么」，也没有可回放的第一人称 |
| **Configuration** | 密钥、Persona、Instructions、组件与版本 | 没登记的组件不能被使用；密钥不能交给模型 |

`Configuration` 是内核对象；它某一版的持久内容也叫 Configuration。对象有稳定
身份，版本有不可变内容。

### 0.3 六个概念是弱联系的

六个概念互相是**弱联系**：各自有身份和生命周期，可以显式引用，但引用是可选的、
非包含的、非级联的，也不继承权限。常见的搭配是：

```
Edit    ──常用──▶ Workspace ──常用──▶ File
Brief   ──常用──▶ Project   ──常用──▶ Session
Assay   ──常用──▶ Experiment ──常用──▶ Configuration
```

这不是外键，不是生命周期绑定，也不是权限继承。可以只打开 Workspace 读文件而
不创建 Project；可以直接对 Session 追加而不挂 Project；可以只比较 Configuration 而
不创建 Experiment；一个 Project 也可以暂时不关联 Workspace。

**删除用户态对象不删除内核态对象。** 删 Workspace 不删 File，归档 Project 不删
Session，放弃 Experiment 不删 Configuration 版本。目标被删除后，引用可以悬空，
但必须标成「未解析」，不能静默改写或自动补建。

### 0.4 机制是推导出来的

功能不直接写进代码，先推导机制：

| 功能 / 需求 | 机制 |
|---|---|
| 多用户、多人机协作 | 并发控制 |
| 数据安全与隔离 | Permission System |
| 历史保留与实验复现 | Event Sourcing |
| 控制历史存储成本 | Checkpoints |
| 用户脚本与模型操作等价 | 统一操作接口与执行语义 |
| 文件及外部操作的恢复 | Reversibility Analysis |
| 运行过程可追 | Trace |
| 模型接口与上下文组织 | MCP Server |
| 厂商出网、能力目录与用量 | Model Server |
| 模型输出到受控操作 | Executor |

机制细节、统一 `Operation` 信封与对象不变量 O1–O9 见 [`OBJECTS.md`](OBJECTS.md)
§3、§6。

### 0.5 两个必须特别处理的问题

**A. 可逆性不是所有操作都能保证。** 操作分三类：

| 类别 | 含义 | 恢复手段 |
|---|---|---|
| 可逆 | 能算出逆操作 | 逆元重放 |
| 条件可逆 | 需要前像、隐藏集或前置条件 | 前像 / 锁内逆元校验 / 条件检查 |
| 不可逆 | 信息损失或外部副作用 | 补偿、或明确接受不可恢复 |

Event Sourcing 只保证「记录过」，不保证「能回滚」。`ext.*` 的外部效果尤其不能
假装字节可逆。这里的「前置条件」由写门在锁内用 `world.Checkpoint` 校验逆元对是否
可恢复，不是拍一张快照；细则见 [`OBJECTS.md`](OBJECTS.md) §4 与 [`TOOLS.md`](TOOLS.md)。

**B. 模型接口不是 API 转发器，出网进程也不是执行器。** 模型要能拿到组织好的
Context 和真实可用的工具目录，但模型输出只能变成受控操作；实际执行仍必须过权限
与门。分工是：

```
MCP Server：Session 四操作与 compact/clear、Context 编译、模型调用编排、结果 append
Model Server：Provider 适配、能力目录、用量；不编译 Context、不写世界
Executor：工具调用解析 → 鉴权 → 可逆性分析 → Operation → 门
门：只认权限与操作语义，不信任模型
```

细则见 [`OBJECTS.md`](OBJECTS.md) §5、[`MCP.md`](MCP.md) 与
[`MODELSERVER.md`](MODELSERVER.md)。

### 0.6 两条禁令

1. **模型不能注册指令，也不能注册组件。** 注册表只能由内核的构建/认证过程扩充。
2. **模型不能读密钥，也不能跳过已生效的 Context。** 密钥只在内核侧存在；模型只
   能看到 Context 编译后的结果，看不到 Provider 的凭据。

## 1 Edit — Workspace / File

### 1.1 基本对象

Edit 常见的用户态对象是 **Workspace**：一个被命名的世界根，以及围绕它的阅读与
编辑位置。它的内核对象是 **File**。文件系统以 **Path、File、Line** 组织内容：

- `Path` 是世界里的一条相对路径；世界根是用户选定的真实工程目录。
- `File` 是 `Path` 上的字节；同一条 `Path` 在一个时刻只有一份可见字节。
- `Line` 是 `File` 的行视图，供选择、引用、行级指令使用；行号不是身份，内容才是。

路径规则（伪装根、大小写、符号链接、保留名）见 [`NAMESPACE.md`](NAMESPACE.md)
和 [`FILESYSTEM.md`](FILESYSTEM.md) §1。链、快照、错误消息里只记世界相对路径，
不记宿主绝对路径。

### 1.2 文件操作层

文件操作没有被合并成一个独立服务，而是分三层：

- `go/executor`：把模型工具调用解析成 Operation，鉴权、判可逆性、执行；
- `go/filesystem`：解析受控脚本，每个 atom 在链锁内写世界并追加链；
- `go/world`：持有唯一的写门 `Chain.WithWriteLock`（进程互斥 + 跨进程文件锁）；
- `go/kernel`：`host` 保存、重命名、删除与补账，是同一个门的客户端。

Edit 的文件生命周期不绕过这条门：新建文件是 `POST /api/file` 配空 `base`；重命名
由 `Kernel.RenameFile` 生成一对 `fs.mv`；删除由 `Kernel.DeleteFile` 生成一对
`fs.rm` / `fs.rm_undo`。`host` 不直接调用 `os.Remove` / `os.Rename`，文件锁、逆元
校验和链追加由 `go/world` 的链负责，`go/kernel` 只负责把操作翻译成指令。

不管入口是界面、脚本还是模型工具调用，都走同一条管线：

```
用户操作 / bash 脚本
        │  解析
        ▼
解析结果（raw command、参数、cwd、读写集）
        │  对应关系落关系数据库
        ▼
原子指令（fs.* / ext.*）
        │  链锁内：验旧链 → 算逆元 → Checkpoint → 应用 → 入链 → fsync
        ▼
世界 + 链（记录带 trace_id/span_id）
```

**解析结果与原子指令必须有可查询的对应关系，并存进关系数据库。** 这不是日志：
- 一条 raw command 可以展开成多条原子指令；一条原子指令也可能来自宏/模板。
- 对应关系要能回答「这条链记录是哪条用户操作产生的」「这条操作展开成了哪些原子」。
- 关系表与链通过 `atom_id` / `record.seq` 关联；链本身仍是只追加的哈希链，不承担
  关系查询。

当前代码里，`go/filesystem` 解析并执行受控脚本，`go/executor` 负责模型工具调用的
鉴权与执行，`go/kernel` 是 `host` 保存与补账的客户端，写门本身在 `go/world`。模型
接口是另一个进程，叫 `mcpserver`，只暴露 Session 的 `new` / `append` / `send` /
`kill` 与维护操作 `compact` / `clear`，见 [`MCP.md`](MCP.md)。它不做文件指令解析，
也不直接执行；执行由
`go/executor` 承担。

### 1.3 指令与可逆

文件修改必须能够追踪和复现。做法不是「备份整个目录」，而是：

1. 每个世界改动都表示成一条**原子指令**（`fs.*`），或者一条**世界外效果**
   （`ext.*`）。
2. 指令在执行**之前**算出逆元；算不出逆元就不执行。逆元对还要在锁内过
   `world.Checkpoint`，恢复不了的整组拒绝入链。
3. 正向与逆元成对入链；链是只追加的哈希链。
4. 撤销是对链尾的逆元重放；撤销本身也是一条新记录，且与写共用同一把链锁。
5. 世界之外的效果（`git push`、`docker run`、`curl`）只记欠条，不假装字节可逆。
6. `cmd/undo` 是这把锁的命令行客户端，不是第三个写入口；HTTP 没有 `/api/undo`。

删除不是擦除：`fs.rm` 把文件移入世界根的 `.reassay` 隐藏区，内容进入对象库，逆元
`fs.rm_undo` 带前像摘要；恢复仍走逆元重放。重命名是一条 `fs.mv`，逆元交换源与目标，
不复制字节。

指令词表是封闭的，当前 17 种；注册、语义、逆元、证据见
[`FILESYSTEM.md`](FILESYSTEM.md) §3–§4。

### 1.4 历史、引用、恢复

- **历史**：按路径查链记录，得到每次改动的正元、逆元、时刻、actor、group。
- **引用**：静态扫描世界内的文本，回答「这个文件引用了谁、谁引用了它」；只认
  可解析到世界内真实文件的目标，不把标准库、外链或缺失路径算进来。
- **恢复**：目标能力是「恢复到指定状态」。当前实现只支持**链尾撤销**（`undo -n`、
  `undo -last`、`undo -g`），不支持跳到任意历史点。任意点恢复需要前缀快照或从
  创世重放，属于未实现能力，见 §7 Q3。

## 2 Brief — Project / Session

### 2.1 Session 是 append-only 的

Session 表示一次模型交互及其上下文历史。它只有追加，没有修改、没有删除、
没有重写：

- 任何看起来像「改会话」的动作，都是一次新的 `append`。
- `kill` 也是一条事件，杀的是执行，不是历史。
- fork 只能产生新 id，老会话一个字节不动。
- 运行态由事件推导（最后一个工具调用有没有结果），不写死一个 `running` 字段。

### 2.2 四个基础操作

| 操作 | 做什么 | 硬约束 |
|---|---|---|
| `new` | 创建 Session | 只创建元数据与空日志；不预写消息 |
| `send` | 把当前 Context 发给指定 Provider / Model | 必须有可用的 Provider、模型、密钥与位置；不许绕过 Context |
| `append` | 向 Session 追加内容 | 只增；`seq` 稠密；没有 update / delete |
| `kill` | 终止 Session | 只追加一条 kill 事件；不删除历史，不释放历史 |

模型响应通过 `receive` **自动追加**到 Session，不作为独立基础操作。工具、MCP
和其他执行结果也通过 `append` 写入。`receive` 不是用户可调用的第五个操作。

`compact` 与 `clear` 不是第五、第六个会话操作，而是维护入口：`compact` 追加一条
摘要边界事件、保留尾部；`clear` 就是 kill，名为清空上下文，实为终止。两者都不
删除、不改写历史。区别与请求形状见 [`MCP.md`](MCP.md) §4 与 [`API.md`](API.md) §2。

### 2.3 并发与位置

Session 必须支持并发操作，并遵守 Provider 的 API 限制。系统用有限个**可复用的
位置（seat）**管理活动状态：

- 位置是内部并发位置，不是 Session 的身份，不出现在链或会话事件里；`/v1/health`
  只暴露 `seats` / `in_use` 计数，不暴露哪个会话占哪个位置。
- 位置被释放后可以重新分配；历史记录不删除。
- 位置不足时，优先复用**已终止的空闲位置**。
- 需要回收仍在用的位置时，优先回收**上次启用时间最早**的位置。
- 位置数可配；它是 Provider 并发上限的表达，不是从会话数推导出来的。

当前实现用「每个厂商一个信号量，默认 4」，还没有按「已终止优先 / 最早启用优先」
做会话级复用；这是设计已定、实现未完成的部分，见 [`MODELSERVER.md`](MODELSERVER.md)
§4。

## 3 Assay — Experiment / Configuration

### 3.1 Assay 是控制面

Assay 常见的用户态对象是 **Experiment**：一次配置比较，候选 Configuration 在指定
场景上的运行与结果。它的内核对象是 **Configuration**：Provider、Persona、
Instructions、MCP、Skill 与组件版本的持久配置。Configuration 有稳定身份和不可变
版本；经选择与编译后，在某一轮生效为 **Context**。Configuration 是内核对象，
Context 是生效快照。Assay 调整 Configuration，用 Experiment 比较结果。

Assay 不是执行审查台，也不是历史浏览器。它本质上是**开关、滑块、选择、参数调整**
的界面：让人决定模型在什么配置下工作。进阶形态才是实验（Bench）。

| 控件类型 | 调什么 | 例子 |
|---|---|---|
| 开关 | 某项能力是否启用 | 某组 Instructions、某个 MCP、某个 Skill、某个工具 |
| 滑块 / 数字 | 预算与并发 | Context 预算、最大步数、位置数、超时 |
| 选择 | 离散对象 | Provider、Model、Persona、组件版本、工程 |
| 参数 | 模型与运行时参数 | 温度、最大输出、思考开关/强度 |
| 组合 | 把组件装成一个 Composition | 指令集 + 工具集 + Persona + MCP |
| 实验（进阶） | 在历史场景上比较配置 | Bench |

Assay 不显示执行图、时间线、因果边；那些属于 Brief 与 Trace。重写后只读执行图
从 Assay 移除；如果实现里还留着，按偏差处理，不往图里继续加东西。

### 3.2 Persona 与 Skill

Persona 是**预设（Preset）**：带版本的前置提示词，加一组有序、按版本钉住的
Skill。Skill 是带版本的指令加它授予的工具名；**工具只属于 Skill，Persona 不直接
列工具**。Persona 不是运行时状态，不是会话，也不是权限；subagent 用它决定
「以什么身份、带哪些 Skill」开始工作。版本必须可指认；改提示词、Skill 顺序或
工具授予就是新版本。解析与绑定见 [`PERSONA.md`](PERSONA.md)。

### 3.3 Instructions

Instructions 是 Assay 的**配置对象**，不是可执行指令的词表：

- 一条 Instruction 有名字、版本、作用域、内容、适用 Persona/工程。
- 它回答「让模型遵循哪些规则、启用哪些工具/能力」，可以包含自然语言规则。
- 自然语言规则不能被伪装成可执行指令，也不能直接进链。

可执行指令是另一层：`fs.*` / `ext.*` 的 17 种原子，注册在
[`FILESYSTEM.md`](FILESYSTEM.md) §3。两层共用同一条规矩——**没登记的东西不能
被使用**——但不是同一张表。当前 Instruction 对象的存储 schema 尚未实现；
Configuration 里的 `instructions` 只是标识列表，正文不进入 Context。

### 3.4 Runtime 与 Tribal Knowledge

Persona 是预设；其他配置属于 **Runtime**，或者遵循具体项目的**本地规则**。
本地规则是需要显式管理的 Tribal Knowledge：

- 不假设存在统一规范；
- 不把某个工程的惯例提升成全局默认；
- 规则要能指出它属于哪个工程、哪个版本、谁改的。

### 3.5 工程隔离

各 Project 可以独立组织自己的 Context、Instructions、MCP 和 Skills。一个工程的
配置不能静默作用到另一个工程；跨工程共享必须显式复制或引用，并留下版本。

### 3.6 Composition 与 Certified Component

组件可以通过组合形成新的能力：

| 对象 | 定义 |
|---|---|
| **Composition** | 尚未完成认证的组合：一组组件版本的引用 |
| **Certified Component** | 经过规定的验证、形式化检查和编译流程后，允许正式注册的组件 |

规则：

1. 未经认证的 Composition 不能作为 Certified Component 注册。
2. 组件必须有明确版本；版本不可变。
3. 认证结果不能无条件继承到修改后的版本；只有在声明的继承条件下才可复用证据，
   否则必须重新认证。
4. 认证绑定证据（形式化证明 / 测试 / 人签署，具体哪些算数见 §7 Q4）。
5. 编译产物必须可指认（哈希），否则「模型当时看到了什么」无法回放。

流水线只保留四个词：**Component Version → Composition → Certification →
Compiled Artifact**。部署/应用到工程是使用动作，不是新的认证对象；不引入额外的
发布/署名/实验对象，需要时再裁决。

### 3.7 Assay 显示什么

- 当前选中的 Configuration：Provider、Model、Persona、Instructions、MCP、Skills。
- 每个配置项的状态：启用/禁用、版本、来源、是否已认证。
- 运行成本线索：Provider/Model 对应的价格是否已知；未知模型明确标「未计价」，见
  [`TOKENS.md`](TOKENS.md)。这里只给配置级线索，会话级用量在 Brief。
- 版本历史：不可变 revision、发布时间与当前生效版本；历史只读，不提供假回滚。
- 组合与认证：哪些是 Composition，哪些已认证，证据是什么。
- 实验（进阶）：候选配置在历史场景上的结果对比。
- 不显示：执行图、链记录详情、会话消息流——那些在 Edit / Brief，或按 Trace 筛。

## 4 Trace

Trace 是横穿三个视图的系统能力，不属于任何一个视图。它记录系统运行时的**实际
过程**：

| 来源 | 记什么 | 现状 |
|---|---|---|
| 链 | 世界改动：正逆对、路径、group、call、actor、HLC 戳、哈希，以及 `trace_id`/`span_id` | 已实现；trace 字段进摘要 |
| 会话 | 模型看见/说出的、工具调用与结果、读凭据、todo、notice | 已实现；事件带 `trace_id`/`span_id` |
| 操作 | `executor.Operation`、`kernel.Receipt` 与 `store.Operation` 的 `trace_id`/`span_id` | 已实现；`storeOperation` 把 Executor 的标识写进库 |
| 轨迹文件 | 每进程一个 `traces/*.jsonl`：Span 名、父子、属性、状态 | 已实现；`host` / `mcpserver` / `modelserver` 启动时 `telemetry.Open`，生产产出 |
| 效果 | 世界外发生了什么、补偿命令、能补到什么程度 | 已实现（采样观察） |
| 配置 | 哪一版 Context/Artifact 在某次调用里生效 | 未实现 |

join 键是 `(trace_id, span_id)`：链记录指向产生它的 Span，Span 的父子由 context
决定。Trace 不替代链的顺序——`seq`/`prev` 才决定谁先写；Trace 也不替代权限。
细则见 [`TRACE.md`](TRACE.md)。

Trace 的第一原则是**分源**：实际发生、模型声称、用户操作、系统推导必须能分开。
一条「模型声称改了」没有对应的链记录时，Trace 必须标出来，而不是拼成一条漂亮的
Activity Feed。

## 5 Bench

Bench 使用历史场景或指定场景重新执行实验，评估不同配置和能力的实际表现：

- 输入：一个或多个历史 Session、一个候选 Composition/Artifact、判定标准。
- 过程：用候选配置重放场景；记录行为、成本、失败点。
- 输出：可比较的结果，不是一段自然语言总结。
- 判定：行为一致、成本、还是人工审阅，尚未裁决（§7 Q5）。在有模型的系统里，
  「等价」很难自动定义，不能假装有一个万能分数。

Bench 依赖 Trace 和版本化的 Context；没有这两样，回测只是重新聊天。

## 6 设计原则

1. **用户控制权**：用户能够管理自己的模型、Provider、凭据、上下文和执行能力。
2. **版本化**：重要配置、组件和实验结果具有明确版本。
3. **可追溯**：系统操作和运行结果具有可检查的历史记录，可以回溯被承诺区域任意
   时间的状态。
4. **可验证**：正式组件必须通过规定的认证流程。
5. **可组合**：能力可以组合，但组合不自动获得认证。

这五条是产品原则。实现它们所用的机制（门、链、注册表、并发控制）是推论，不是
另外五条原则；机制细节见 [`FILESYSTEM.md`](FILESYSTEM.md) 与
[`MODELSERVER.md`](MODELSERVER.md)。

## 7 未决

| # | 问题 | 现在的处理 |
|---|---|---|
| Q1 | Configuration 的内核边界：哪些配置必须由门强制，哪些只是 Assay 状态 | 只把密钥、组件注册、版本与认证写成内核义务；其余留白 |
| Q2 | 文件操作与模型接口的命名 | 已解决：文件操作不再作为服务命名，由 `executor` / `filesystem` / `kernel` 分担；模型接口是 `mcpserver`，Session 四操作，另有 `compact` / `clear` 维护入口；执行独立为 `executor` |
| Q3 | 「恢复到任意历史状态」怎么实现 | 当前只支持链尾撤销；任意点恢复需要快照/重放，未设计 |
| Q4 | 认证证据哪些算数、谁签 | 形式化证明、测试、人签署都列为候选；未定权重 |
| Q5 | Bench 的判定标准 | 未定；不先造一个分数 |
| Q6 | subagent 的文件写入形状 | 只读 / 独立 worktree / OS 沙箱，未定 |
| Q7 | Persona 的粒度：工程级还是会话级 | 已按工程级 Configuration 落地：Persona 挂在 Configuration revision 上，不是每个 Session 单独切换；会话级临时人格仍未做 |

## 8 文档关系

| 想知道 | 读 |
|---|---|
| 六个对象、弱联系、十种机制、可逆三类 | [`OBJECTS.md`](OBJECTS.md) |
| 文件、指令、逆元、链、并发 | [`FILESYSTEM.md`](FILESYSTEM.md) |
| Trace、Span、`traceparent`、轨迹文件 | [`TRACE.md`](TRACE.md) |
| 六种语言的支持边界 | [`LANGUAGES.md`](LANGUAGES.md) |
| git / cargo / docker / curl 怎么跑、怎么记 | [`TOOLS.md`](TOOLS.md) |
| 模型服务、Provider、座位、用量 | [`MODELSERVER.md`](MODELSERVER.md) |
| Persona、Skill、版本与绑定 | [`PERSONA.md`](PERSONA.md) |
| Token 分类、成本、TPS、价格表 | [`TOKENS.md`](TOKENS.md) |
| MCP / 模型接口、Session 四操作、Executor 边界 | [`MCP.md`](MCP.md) |
| 界面三视图、视觉规则、V1–V16 | [`UI.md`](UI.md) |
| 扩展场景、session/文件第一视角、P0/P1 | [`UX.md`](UX.md) |
| Host / Setup / MCP 的端点 | [`API.md`](API.md) |
| 伪装根与路径规则 | [`NAMESPACE.md`](NAMESPACE.md) |
| 代码结构 | [`../go/README.md`](../go/README.md) |
| 形式化证明 | [`../spec/README.md`](../spec/README.md) |
