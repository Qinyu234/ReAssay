# 扩展：注册指令、实体与复合指令

> 本文回答一个工程问题：**要加一种新能力，最少改哪里、哪些东西不能动。**
> 它不重新定义对象与机制；那些在 [`OBJECTS.md`](OBJECTS.md) 与
> [`FILESYSTEM.md`](FILESYSTEM.md)。本文只给扩展契约、当前实现边界和验收清单。
>
> 这里的「注册」是**开发者时**的代码注册，不是模型运行时注册。根
> [`../design.md`](../design.md) 明确禁止模型注册指令或组件：模型只能调用已注册、
> 已鉴权的能力。

## 0 三个扩展单位

| 单位 | 回答什么 | 现有落点 | 现在能不能只靠注册 |
|---|---|---|---|
| 指令 | 世界的一次原子改动，正逆成对入链 | `world.Op` + `world.Kind` + `Op.Apply/Inverse` | 部分：词表与测试卡口集中，但 `Apply/Inverse` 仍是 switch，生产注册表未建 |
| 实体 | 一个可被引用、可版本化的对象 | `objects` 的三种用户态对象；`store` / `configuration` / `persona` 的内核对象 | 否：每种对象的字段、校验、API 都是手写的 |
| 复合指令 | 多个原子指令作为一个撤销单位 | `filesystem` / `kernel` 的 `group`：同一组多 atom，链上逐条记录、撤销按组 | 是：复合不是新指令种类，是既有原子的分组 |

这张表是现状，不是愿望。下面的「最小改动」按它写；没有落地的部分明确标
「未实现」，不包装成已有。

## 1 注册一种指令

### 1.1 契约

一条指令必须同时具备：

1. **名字**：`fs.*` 或 `ext.*`，进入 `world.Kinds()` 的封闭词表；
2. **参数**：`world.Op` 上的字段；不另建旁路 payload；
3. **前置条件**：在执行前可检查；不满足就拒绝，世界不动；
4. **正向**：`Op.Apply(w)`；
5. **逆元**：`Op.Inverse(w)`，必须能在执行前算出；算不出就不执行；
6. **粒度与残留**：`bytes` / `lines` / `paths` / `tree`，以及粒度外不恢复的东西；
7. **证据**：Dafny 引理（可证的部分）与兜底测试；世界外效果显式不证。

没有 3–7 的名字不能进词表。模型不能新增名字，视图不能新增名字。

### 1.2 最小改动

| 步骤 | 文件 | 说明 |
|---|---|---|
| 1 | `go/world/instruction.go` | 加 `Kind` 常量、`Kinds()` 条目、`Apply` 分支、`Inverse` 分支 |
| 2 | `go/cases/ops.go` | 加 `opLaws` 条目：Law / Granularity / Anchor / Residual / Proof / Test / Why |
| 3 | `go/world/instruction_test.go` 或同包测试 | 正逆往返、前置拒绝、残留显式 |
| 4 | `spec/*.dfy` | 只有在模型能表达时才加 lemma；不能表达就写「不证」及原因 |
| 5 | `core/FILESYSTEM.md` §3.3 | 参数、语义、逆元、粒度、残留 |
| 6 | `go/reversibility` | 分类：`reversible` / `conditional` / `irreversible` |

跑：`go test ./world ./cases ./reversibility ./gate`。`go/cases` 的
`checkOpRegistry` / `checkOpLaws` / `checkSpecReferences` / `checkTestReferences`
会把「词表有、注册表没有」「声称已证但 spec 找不到」「测试函数不存在」变成红灯。

### 1.3 当前缺口

- `cases/opLaws` 是**测试卡口**，不是生产注册表；`world` 没有 `OpSpec` 表。
  加指令仍要改 `Apply` / `Inverse` 的 switch。
- 链记录只有 `pairs[].forward.kind`，没有 `version`。改一条指令的逆元含义时，
  旧记录不会自动拒绝；这是 R3 的缺口。
- 目标形态（`OpSpec` 带 `Check` / `Inverse` / `Proof` / `Test` / `Version`）写在
  [`FILESYSTEM.md`](FILESYSTEM.md) §3.1，尚未实现。实现前不要把「注册表」当成
  现成机制。

## 2 注册一种实体

实体分两类，扩展方式不同：

| 类 | 例子 | 身份 | 版本 | 现状 |
|---|---|---|---|---|
| 用户态对象 | Workspace / Project / Experiment | `id` | `version` CAS | `go/objects` 固定三种，字段与校验手写 |
| 内核对象 | File / Session / Configuration / Persona / Skill | 路径 / `session_id` / `id` + revision | 链 / 事件 / 不可变 revision | 各有自己的包与存储 |

### 2.1 用户态对象

最小改动：

1. `go/objects` 加 `Kind` 常量、字段校验、创建/更新规则；
2. `go/host` 加读端点与写端点（写要 `X-Reassay: 1` + 同源）；
3. `core/API.md` 接口表先写，再写 handler；
4. `core/OBJECTS.md` 的弱联系表加一行：它引用谁、删除时不级联什么；
5. 前端只在对应视图加卡片；不在 Assay 画执行图。

规则：引用可选、显式、非包含、非级联、可悬空；删除用户态对象不删除内核对象。
新增对象不能靠「最近一次」推断关联。

### 2.2 内核对象

内核对象不是「加一张表」：它要有唯一状态主人、可重放或可校验的历史、明确的
并发规则。最小改动必须先回答：

1. 谁能写它？唯一入口是什么？
2. 它的事件/版本是否只追加？冲突如何返回？
3. 它和 File / Session / Configuration 的弱联系是什么？
4. 它的密钥/权限边界在哪里？
5. 它进不进 Trace、链或会话？不进就说明理由。

回答不了就不要新增内核对象；先做成用户态对象或配置字段。

### 2.3 当前缺口

没有通用的实体 schema 注册表：`objects` 的三种对象是手写 switch，新增一种仍要
改校验、API、UI。把「实体」做成纯数据注册（JSON Schema + 通用 CRUD）是 P1，
不是现状。

## 3 复合指令

复合指令不是新的 `Op.Kind`。它是**一组原子指令 + 一个 group**：

```
一次工具调用 / 脚本
  → 解析成 N 条 Op
  → 同一个 group id
  → 逐条：算逆元 → Checkpoint → Apply → 入链
  → 失败：整组按已入链的逆元回滚，或留 pending 记号
  → 撤销：按 group 逆序重放逆元
```

契约：

- 组内每条 atom 仍有自己的正逆对与 `seq`；不存在「一条记录代表整个脚本」。
- 撤销单位是 group；跨 group 的撤销顺序由链尾决定。
- 组失败不能留下「世界改了、链没记」的半截；`pending.json` 是中断记号，不是事务。
- 复合不获得额外权限：每条 atom 仍要过鉴权与可逆性门。
- 复合不改变 `ext.effect` 的语义：世界外效果只记欠条，不假装字节可逆。

### 3.1 最小改动

新增一种「复合」通常不需要改 `world`：在 `filesystem` 或 `kernel` 里把输入解析成
多条既有 `Op`，用同一个 `group` 执行。只有需要新原子语义时才走 §1。

如果要注册**可复用的复合模板**（例如「安全重命名」「批量替换」），当前没有模板
注册表；可行做法是先落在 `go/filesystem` 的解析层，把模板展开成 atom，再用
`cases` 加往返测试。不要为模板新增 `Op.Kind`。

### 3.2 当前缺口

- 没有声明式复合模板表；宏/模板在代码里展开。
- 组级回滚的失败路径已有测试，但「组执行中途崩溃后如何续跑」仍靠 `pending.json`
  的人工/启动检查，不是自动恢复。

## 4 一次任务怎样变成「只注册」

目标不是让模型自由扩展，而是让开发者加能力时只动注册面：

1. **新文件操作**：注册一种指令（§1），加测试与证明；工具层只调用它。
2. **新对象**：先判断用户态还是内核态（§2）；用户态走 objects + API，内核态先
   回答状态主人与并发。
3. **新工作流**：把步骤展开成既有原子，用 group 包起来（§3）；不要新造一种
   「脚本指令」绕过鉴权。
4. **新工具**：在 `agent/tools.go` 注册工具名与参数，`executor.Tools()` 暴露；
   Persona 的 Skill 用精确工具名引用它。工具只负责解析与调用，不自己写链。
5. **新 Provider**：走 `llm` 的 wire 编解码与 `modelserver` 的厂商表；不要绕过
   `modelserver` 直接出网。

这五条都要求先改文档/契约，再改代码；反过来会让「模型当时能做什么」无法从日志
重建。

## 5 验收清单

| # | 检查 | 命令/证据 |
|---|---|---|
| E1 | 新指令在词表、注册卡口、测试三处一致 | `go test ./world ./cases` |
| E2 | 新指令的逆元有粒度、残留、证明或明确不证 | `cases/ops.go` 对应条目 + `core/FILESYSTEM.md` |
| E3 | 新实体有显式弱联系，删除不级联 | `core/OBJECTS.md` 表 + `go/objects` 测试 |
| E4 | 复合只由既有 atom 组成，权限不放大 | `filesystem` / `kernel` 组测试 |
| E5 | 新工具名进入 Persona/Skill 解析，越界 400 | `go/persona`、`go/mcpserver` 测试 |
| E6 | 新端点先写进 `core/API.md`，gate 能对上 | `go test ./gate` |
| E7 | 没有注释（除编译指令/shebang） | `go test ./commentlint` |

## 6 不做什么

- 不做模型运行时注册指令/组件；根设计禁止。
- 不把「注册表」当成已实现：生产 `OpSpec` 表、实体 schema 表、复合模板表都还是
  P1。
- 不为扩展方便绕过写门、鉴权或可逆性门。
- 不把 `ext.effect` 包装成可逆；世界外发生的事只能记欠条。
- 不在界面画一个「注册新指令」的按钮；注册是开发者动作。
