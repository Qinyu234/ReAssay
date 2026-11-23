# 对象与机制总览

> 本文回答两个问题：ReAssay 里到底有哪几个**概念**，以及这些概念推导出了哪些
> **系统机制**。产品视图与交互在 [`DESIGN.md`](DESIGN.md)、[`UI.md`](UI.md)；
> 文件语义在 [`FILESYSTEM.md`](FILESYSTEM.md)；模型侧在 [`MODELSERVER.md`](MODELSERVER.md)。
>
> 本文是对象模型的唯一权威。其他文档只引用这里的概念名，不再另造同义词。

## 0 六个概念，弱联系

ReAssay 有六个概念，分属两层：

| 层 | 概念 | 回答的问题 |
|---|---|---|
| 用户态 | **Workspace / Project / Experiment** | 人现在在哪个工作环境里、推进哪件事、验证哪套配置 |
| 内核态 | **File / Session / Configuration** | 系统最少要维护哪三种状态，才能让人和模型一起工作 |

六个概念**互相是弱联系**：

- 每个概念有自己的身份和生命周期，不因另一个概念存在而自动存在。
- 概念之间可以有显式引用，但引用是可选的、非包含的、非级联的。
- 常见使用场景有习惯性搭配，但搭配不是外键，不是强制映射，也不是权限继承。

常见的搭配是：

```
Edit    ──常用──▶ Workspace ──常用──▶ File
Brief   ──常用──▶ Project   ──常用──▶ Session
Assay   ──常用──▶ Experiment ──常用──▶ Configuration
```

这张图只描述**常见用法**。可以只打开一个 Workspace 读文件，不创建 Project；
可以直接对一个 Session 追加内容，不把它挂到任何 Project；可以只比较两份
Configuration，不创建 Experiment。反过来，一个 Project 也可以暂时不关联
Workspace，一个 Experiment 也可以只引用历史 Session 而不关联 Project。

## 1 六个概念

### 1.1 用户态

| 概念 | 定义 | 身份 | 生命周期 | 最小存在条件 |
|---|---|---|---|---|
| **Workspace** | 一个被命名的世界根，以及围绕它的一组阅读/编辑位置 | `workspace_id` | 可创建、可重命名、可移除；移除不删除 File | 一个存在的目录 + 一个显示名 |
| **Project** | 一组 Session 的协作容器，可带自己的规则与默认 Context | `project_id` | 可创建、可归档；归档不删除 Session | 一个显示名；可以不绑定 Workspace |
| **Experiment** | 一次配置比较：候选 Configuration 在指定场景上的运行与结果 | `experiment_id` | 可创建、可完成、可放弃；不修改被引用的 Configuration | 至少一个候选 Configuration + 一个场景来源 |

三者的共同点：它们是**用户组织工作的方式**，不是内核状态的唯一入口。删除一个
Workspace 不会删除磁盘上的文件；删除一个 Project 不会删除会话日志；删除一个
Experiment 不会删除它引用过的配置版本。

### 1.2 内核态

| 概念 | 定义 | 身份 | 什么不能被绕过 |
|---|---|---|---|
| **File** | 世界根下的一条路径及其字节；`Line` 是它的行视图 | 世界相对路径 + 内容摘要 | 没有文件就没有工作对象；没有链就无法核对改动 |
| **Session** | append-only 的事件日志，记录模型看见、说过、调用过、收到什么 | `session_id` + 稠密 `seq` | 没有日志就没有「发生过什么」，也无法回放第一人称 |
| **Configuration** | 一组带版本的 Provider / Persona / Instructions / 组件绑定 | `configuration_id` + `revision` | 没登记的组件不能被使用；密钥不能交给模型 |

`Configuration` 是内核对象，它某一版的持久内容也叫 Configuration；对象有稳定
身份，版本有不可变内容。不要把 Configuration 写成「配置界面」或「设置」。

### 1.3 File 的最小语义

- `Path` 是世界相对路径；宿主绝对路径不进链、不进错误消息、不进模型 Context。
- `File` 是路径上的字节；同一路径同一时刻只有一份可见字节。
- `Line` 是阅读视图，不是身份；行号会变，内容摘要才用于判断「读的是不是同一版」。
- 一次改动是一条**原子指令**；正元与逆元成对入链。细则见
  [`FILESYSTEM.md`](FILESYSTEM.md) §3–§4。

### 1.4 Session 的最小语义

- 只有 `new` / `send` / `append` / `kill` 四个基础操作；模型响应通过 `receive`
  自动追加，不是第五个用户操作。
- `compact` 与 `clear` 是维护入口，不是新的基础操作：前者追加摘要边界，后者就是
  kill。两者都不删除、不改写历史。
- 只追加，不修改、不删除、不重写；`kill` 也是一条事件。
- 运行态由事件推导，不写死一个 `running` 字段。
- 细则见 [`DESIGN.md`](DESIGN.md) §2 与 [`MODELSERVER.md`](MODELSERVER.md)。

### 1.5 Configuration 的最小语义

- 一个 Configuration 有稳定身份和不可变版本；改内容产生新版本。
- 版本至少包含：Provider 与模型、Persona、Instructions 启用集、工具/MCP/Skill
  组件引用、预算与并发参数。
- Persona 指向一组按版本钉住的 Skill；工具只属于 Skill。Configuration 的
  `kind:"tool"` 组件只能在 Persona/Skill 并集内收窄，不能扩大；细则见
  [`PERSONA.md`](PERSONA.md)。
- 未认证的 Composition 不能注册为 Certified Component；认证不自动继承到新版本。
- 密钥只在内核侧存在；模型只能看到编译后的 Context。
- 细则见 [`DESIGN.md`](DESIGN.md) §3。

## 2 弱联系的约束

弱联系不是「随便连」，也不是「没有约束」。准确说法是：

| 约束 | 含义 |
|---|---|
| 可选 | 关联可以不存在；不关联时对象仍然可用 |
| 显式 | 关联必须写出来，不能靠命名、目录位置或「最近一次」推断 |
| 非包含 | A 引用 B，不表示 A 拥有 B，也不表示删除 A 要删除 B |
| 非级联 | 删除任何用户态对象，都不删除被引用的内核态对象或其他用户态对象 |
| 可悬空 | 目标被删除后，引用保留并标为「未解析」，不静默改写、不自动补建 |
| 不继承权限 | 引用一个对象不自动获得它的读写/执行能力 |

| 关联 | 弱联系表现 | 不能做的事 |
|---|---|---|
| Workspace ↔ File | Workspace 指向一个世界根；File 属于该根 | 一个 File 同时属于两个 Workspace 的同一个写域 |
| Project ↔ Session | Project 可以引用多个 Session | Project 归档时改写或删除 Session |
| Experiment ↔ Configuration | Experiment 引用不可变版本 | Experiment 原地修改被引用的 Configuration |
| Workspace ↔ Project | 可以声明「常用 Workspace」 | 把 Workspace 的删除级联成 Project 删除 |
| Project ↔ Configuration | Project 可以声明默认 Configuration | 一个工程的配置静默作用到另一个工程 |
| Experiment ↔ Session | Experiment 可以引用历史 Session 作为场景 | 为了实验而改写历史 Session |

**核心不变量 O1：删除用户态对象，不删除内核态对象。** 用户态对象只是索引和
视图；内核对象才是状态主人。

**核心不变量 O2：跨对象引用必须显式、可指认；目标消失时保留悬空引用并标出。**
不允许隐式继承，不允许「最近一次」这种无法回放的默认值，也不允许用级联删除把
弱联系变成强包含。

## 3 从功能到机制

功能不是直接写成代码，而是先推导出机制。下表是当前设计接受的推导：

| 功能 / 需求 | 机制 | 机制保护什么 | 主要落点 |
|---|---|---|---|
| 多用户、多人机协作 | **并发控制** | 不丢失更新；同一对象只有一个写者 | 单一链锁 + `base` 摘要 CAS；Session 追加序号；Configuration 版本 CAS |
| 数据安全与隔离 | **Permission System** | 模型与脚本不能越权；工程之间不串数据 | 能力令牌 + 衰减；操作前检查；Context 编译时裁剪 |
| 历史保留与实验复现 | **Event Sourcing** | 发生过什么可重放；结果可解释 | 文件链；Session 日志；Configuration 版本事件 |
| 控制历史存储成本 | **Checkpoints** | 不必从创世重放；旧日志可归档 | 文件快照 + 链前缀；Session 的 compact 边界与摘要；配置编译产物 |
| 用户脚本与模型操作等价 | **统一操作接口与执行语义** | 两条路径不能有两套权限/两套写门 | `Operation` 信封 → 解析 → 原子指令 → 门 |
| 文件及外部操作的恢复 | **Reversibility Analysis** | 不把「记录过」冒充「能回滚」 | 逆元 / 补偿 / 锁内校验 / 明确不可逆 |
| 运行过程可追 | **Trace** | 一次运行的因果可 join；不冒充写顺序 | Span + `traceparent` + 记录里的 `trace_id`/`span_id` |
| 模型接口与上下文组织 | **MCP Server** | Context 可组装、可预算、可指认；Session 是唯一入口 | Session 四操作 + compact/clear + Context 编译 + 模型调用编排 |
| 厂商出网、能力目录与用量 | **Model Server** | 密钥只留在唯一出网进程；目录按 Configuration 过滤 | Provider 适配 + 能力目录 + 座位/用量 |
| 成本、吞吐与预算可解释 | **Token / TPS / 价格表** | 不把缓存读混进输入，不伪造吞吐，不猜未知模型价格 | Provider 归一化 + 本地版本化价格表 + 会话聚合 |
| Context 到实际操作 | **Executor** | 模型输出只能变成受控操作 | 解析工具调用 → 鉴权 → 可逆性门 → 执行 |

### 3.1 统一操作接口

用户脚本、界面按钮、模型工具调用，最终都必须落到同一个信封：

```
Operation {
  actor,        // user / model / system
  session,      // 可选：来自哪个 Session
  intent,       // 原始命令或工具名
  args,         // 结构化参数
  scope,        // 作用对象：file / session / configuration
  expected,     // 可选：调用方期望的版本或摘要；文件写就是 base 摘要
  permission,   // 这次操作持有的能力
  trace,        // 可选：trace_id / span_id，从执行 context 带出
}
```

`expected` 只表达调用方的期望，用来做乐观 CAS（不匹配返回 409）。链的 `prev`
**不在信封里**：它由链在锁内读链尾自己算、自己验，调用方不能指定，否则等于让调用方
决定历史顺序。

执行链固定为：

```
Operation → 解析为原子指令 → 权限检查 → 可逆性分析 → 门 → 事件
```

模型不能跳过任何一段；用户脚本也不能。区别只在 `actor` 和权限来源，不在执行
语义。写世界只有一个门：`world.Chain.WithWriteLock`。`kernel` 与 `filesystem` 都是
它的客户端；`cmd/undo` 也是同一把锁上的命令行客户端，不是第三个门。HTTP 没有
`/api/undo` 端点。

### 3.2 并发控制

| 对象 | 并发单位 | 规则 |
|---|---|---|
| File | 路径 / 组 | 写者过同一条链锁（进程互斥 + 跨进程文件锁）；保存用 `expected`（`base` 摘要）CAS，冲突 409；读者不取写锁，可能读到别的组的中途状态 |
| Session | `session_id` | 追加按 `seq` 稠密；并发追加由存储层定序；不更新旧事件 |
| Configuration | `configuration_id` | 版本不可变；发布新版本用 CAS，冲突返回 409，不自动合并 |
| Experiment | `experiment_id` | 运行是追加结果；取消是事件，不删除已产生的数据 |
| Trace | `(trace_id, span_id)` | 只追加；父由 context 决定，不由记录自报；不参与写顺序判定 |

并发正确性不能只靠「测试跑过」。文件写门用锁 + 锁内逆元校验 + 入链后 `fsync`；
Session 用 append-only + 序号；Configuration 用不可变版本。三者的共同不变量是：
**任何时刻，一个对象只有一个可解释的当前版本。**

### 3.3 Checkpoints

Event Sourcing 不等于「永远只存事件」。需要 checkpoint 的三个位置：

1. **文件**：按链前缀拍快照，恢复时从最近快照重放；快照必须带链头哈希。
2. **Session**：按事件数分段，段头记录前一段的哈希；归档不改变可回放性。
3. **Configuration**：编译产物带哈希；重放配置时用产物，不重新猜模型行为。

Checkpoint 是**加速手段**，不是第二本账。删掉 checkpoint 后，系统仍应能从事件
重建；做不到，就说明事件记漏了。

「checkpoint」在代码里还有另一个含义：写门内的 `world.Checkpoint(pairs)`，检查逆元对
是否可恢复（kind 配对、路径一致、`rm` 的前像摘要长度）。它是**入链前的结构校验**，
不拍快照、不读旧字节；两者不要混为一谈。

### 3.4 Permission System

权限是**能力**，不是角色字符串：

- 能力至少区分 `read` / `write` / `execute` / `configure` / `delegate`。
- 能力绑定范围：某个 Workspace、某个路径前缀、某个 Session、某个 Configuration。
- 能力可衰减，不可自行扩张；委派给 subagent 的能力必须是父能力的子集。
- 模型永远拿不到密钥能力；它只能拿到「使用某个 Provider」的受限能力。
- 权限检查在**门**上执行，不在界面上执行；界面置灰只是提示。

`perm` 已接在 `executor` 的工具执行路径上；对**世界**的写（`kernel`、`filesystem`）
都过 `Chain.WithWriteLock`，但权限检查目前是执行侧的入口检查，不是写门内部的检查。
写门只保证串行与记录，不判断「这个 actor 有没有权限」。这两件事必须分开说。

## 4 可逆性不是二元

### 4.1 三类操作

| 类别 | 定义 | 例子 | 恢复手段 |
|---|---|---|---|
| **可逆** | 执行前能算出逆操作，且逆操作不依赖外部状态 | 写文件、改一行、创建目录 | 逆元重放 |
| **条件可逆** | 需要保留额外信息或满足前置条件才能逆 | 删除文件（要保留旧字节）、重命名（要保留旧路径）、批量替换 | 前像 / 隐藏集 / 锁内逆元校验 |
| **不可逆** | 信息损失或外部副作用无法撤销 | `git push`、`docker run`、外部 HTTP 写、覆盖未备份的二进制 | checkpoint、补偿操作、或明确接受不可恢复 |

### 4.2 四条规则

1. **执行前分析，不是失败后补救。** 算不出逆元、或逆元对在锁内校验
   （`world.Checkpoint`）不通过的操作，必须拒绝或要求确认；不满足 `conditional`
   就不入链。
2. **Event Sourcing 只保证「记录过」，不保证「能回滚」。** 一条 `ext.push` 事件
   记录得再完整，也不能把远端提交撤回来。
3. **逆元有粒度。** `bytes` / `lines` / `paths` / `tree` 各自声明恢复范围；
   粒度外的东西是残留（residual），必须显式列出，不许说「已完全恢复」。
4. **补偿不是逆元。** 补偿是「再做一个操作，让外部状态接近原状」；它可能失败，
   必须记录补偿结果，不能伪装成精确回滚。

### 4.3 界面义务

任何修改或执行，界面必须同时给出：影响范围、可逆类别、恢复点、是否需要确认，以及
**这次操作对应的 `trace_id`/`span_id`**（有记录可查时）。没有这些信息，不允许提供
「撤销」按钮。当前界面一项都没显示 trace 标识，属债务；细则见 [`UI.md`](UI.md) §2 ⑤。

## 5 模型接口不是 API 转发器

模型接口拆成两段，各自只做一件事：

**MCP Server（模型接口）**

1. **Context 组织**：从 Session 事件、File 读凭据、todo、链头编译这一轮的
   Context；按预算裁剪，并报告裁掉了什么。
2. **会话编排**：只暴露 `new` / `append` / `send` / `kill`；模型输出里的结构化
   `tool_calls` 转给 Executor，结果再 append 回 Session。

**Model Server（厂商出网）**

3. **能力目录**：按 Configuration 绑定的 `components` 列出工具；Permission 不在这里
   收窄，由 Executor 在每次调用时检查。
4. **Provider 适配**：把统一消息形状翻译成厂商 wire；处理流式、重试、限流、
   用量与错误。它不编译 Context，也不碰世界文件。

### 5.1 从 Context 到 Operation

```
Session 事件 ─┐
File 读凭据  ─┼─▶ MCP Server：Context 编译 ─▶ Model Server ─▶ 模型输出
todo / 链头  ─┘                                      │
                                                     ▼
                                        MCP Server：转发 tool_calls
                                                     │
                                                     ▼
                                        Executor：解析 + 鉴权 + 可逆性分析
                                                     │
                                                     ▼
                                        统一 Operation → 门 → 事件
                                                     │
                                                     ▼
                                        MCP Server：结果 append 回 Session
```

关键边界：

- Model Server **不编译 Context、不写世界**；它只负责出网与规范化输出。
- MCP Server **不执行操作、不做权限判断**；它只编排与记录。
- Executor **不写 Session**；它只解析、鉴权、过门、执行。
- 门 **不信任模型**；它只认权限与操作语义。
- Context 编译结果必须可指认（Configuration 版本 + 编译产物哈希），否则「模型
  当时看到了什么」无法回放。
- 模型声称做了什么，与链上实际发生了什么，必须分源记录；没有对应链记录的声称
  要被标出来。
- **Trace 随调用传播。** MCP Server 调 Model Server、Executor 调外部服务时注入
  `traceparent`；入站缺失或非法就新开根，不报错、不继承。链记录、`kernel.Receipt`、
  `Operation` 与会话事件都带 `trace_id`/`span_id`；`session.send`、`model.chat`、
  `tool.execute` 的 Span 都已落地。仍缺的是按 trace 查询的端点、界面显示，以及
  `cmd/undo` 这类 CLI 不产轨迹。
- **Trace 不是权限。** 有合法 `trace_id` 只说明「同一次运行」，不说明这次调用被允许；
  权限、可逆性、`base` CAS 各自独立判定。

## 6 对象不变量

这些不变量供实现与检查引用，后续可以逐条变成测试或形式化命题：

| # | 不变量 |
|---|---|
| O1 | 删除用户态对象（Workspace/Project/Experiment）不删除内核态对象（File/Session/Configuration） |
| O2 | 跨对象引用显式、带版本或摘要、可悬空但不静默改写；没有隐式继承与级联删除 |
| O3 | 同一 File 路径同一时刻只有一个写者；保存必须带 `expected` 或明确的覆盖意图 |
| O4 | Session 事件只追加，`seq` 稠密；`kill` 不删除历史 |
| O5 | Configuration 版本不可变；新版本用 CAS 发布；认证不自动继承 |
| O6 | 用户脚本与模型操作走同一个 Operation 信封和同一个门 |
| O7 | 不可逆操作必须 checkpoint、补偿或明确拒绝；不得声称可回滚 |
| O8 | 模型看不到密钥；模型输出不能绕过权限与门 |
| O9 | 链记录、执行操作与会话事件带 `trace_id`/`span_id`，可 join 到产生它的 Span；缺失时明说，不伪造父 |

## 7 与其他文档

| 想知道 | 读 |
|---|---|
| 三个视图怎么排、V1–V16 | [`UI.md`](UI.md) |
| 文件、指令、逆元、链、并发细节 | [`FILESYSTEM.md`](FILESYSTEM.md) |
| Trace、Span、`traceparent`、轨迹文件 | [`TRACE.md`](TRACE.md) |
| 六种语言的支持边界 | [`LANGUAGES.md`](LANGUAGES.md) |
| 外部程序与效果账 | [`TOOLS.md`](TOOLS.md) |
| Provider、Session、位置、用量 | [`MODELSERVER.md`](MODELSERVER.md) |
| HTTP 端点 | [`API.md`](API.md) |
| 命名空间与伪装根 | [`NAMESPACE.md`](NAMESPACE.md) |
| 代码结构 | [`../go/README.md`](../go/README.md) |
