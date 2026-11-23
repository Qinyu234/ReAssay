# Persona 与 Skill

> 本文定义 Persona、Skill 与工具的关系，以及 Configuration 如何绑定它们。
> 对象模型见 [`OBJECTS.md`](OBJECTS.md) §1.5；会话编排见 [`MCP.md`](MCP.md)；
> 用量与计费见 [`TOKENS.md`](TOKENS.md)。

## 0 一句话

**Persona 是带版本的前置提示词，加一组按顺序、按版本钉住的 Skill；Skill 是带版本的
指令加它授予的工具名。工具属于 Skill，Persona 不直接列工具。**

```
Persona revision
  prompt
  skills: [skill@revision, ...]   （有序、可重复引用但解析时按 id 去重）
        │
        ▼
  Skill revision
    instructions
    tools: [read, write, ...]     （精确工具名）
```

模型看到的 Context 是：Persona 的 `prompt` 在前，Skill 的 `instructions` 按声明顺序
紧随其后；可用的工具恰好是这些 Skill 的 `tools` 并集。没有「全局工具开关」，也没有
Persona 级工具列表。

## 1 身份与版本

| 对象 | 身份 | 版本 | 内容 |
|---|---|---|---|
| Skill | `id`，`^[a-z][a-z0-9_-]{0,63}$` | 从 1 开始的整数，不可变 | `name`、`description`、`instructions`、`tools` |
| Persona | 同上 | 从 1 开始的整数，不可变 | `name`、`description`、`prompt`、`skills` |

- 改内容产生新 revision，不原地修改旧 revision。
- 发布必须带 `expected`：创建时 `expected=0`；发布新版本时 `expected` 等于当前最新
  revision。版本数不等于 `expected` 返回冲突（HTTP 409）。
- `skills` 里的 `revision=0` 表示「解析时取最新」；发布时更推荐写死具体 revision，
  这样 Persona 的回放不随 Skill 新版本漂移。
- 目录是单个 JSON 文件：世界根下 `.reassay/personas.json`，权限 `0600`，写临时文件
  后原子替换。文件缺失或为空时写入内置种子；文件损坏时报错，不静默重建。

内置种子：

| Skill | 工具 | 用途 |
|---|---|---|
| `explore` | `read` | 先读代码与上下文 |
| `change` | `read`、`write`、`edit` | 修改文件 |
| `run` | `bash` | 运行命令 |
| `plan` | `todo` | 维护计划 |
| `delegate` | `subagent` | 派生并行的子会话 |

| Persona | Skills |
|---|---|
| `general` | `explore`、`change`、`run`、`plan`、`delegate` |
| `review` | `explore`、`plan` |
| `implement` | `explore`、`change`、`run`、`plan`、`delegate` |

种子是初始内容，不是特殊身份；发布新版本后按新版本走。

## 2 解析

`Resolve(persona, revision, extra)` 的规则：

1. `revision=0` 取该 Persona 的最新版本；否则必须存在该版本。
2. 按 Persona 的 `skills` 顺序解析每个 Skill；`revision=0` 取该 Skill 最新版本。
3. 追加 `extra` 里的 Skill（来自 Configuration 的 `kind:"skill"` 组件），顺序在后。
4. 同一个 Skill id 只保留第一次出现，后续引用跳过。
5. 工具取并集并去重；指令按解析顺序拼接；Persona `prompt` 始终在最前。
6. 计算并返回 `digest`，覆盖 Persona id/revision、prompt、每个 Skill 的
   id/revision/instructions/tools。`digest` 用于绑定审计，不替代版本号。

解析失败（未知 id、未知 revision、未知工具）必须让整次 send 失败，不能跳过该 Skill
继续。发布 Persona 时也校验被引用的 Skill 存在；不允许发布一个注定解析失败的版本。

## 3 Configuration 绑定

Configuration revision 里有两层表达：

```json
{
  "provider": "openai",
  "model": "gpt-x",
  "persona": "implement",
  "instructions": ["额外约束"],
  "components": [
    {"kind": "persona", "id": "implement", "version": 3},
    {"kind": "skill", "id": "review-extra", "version": 1}
  ]
}
```

优先级与约束：

| 情况 | 行为 |
|---|---|
| `persona` 非空，无 persona 组件 | 用 `persona` 的最新 revision |
| `persona` 非空，有一个同 id 的 persona 组件 | 用该组件的 `version` 钉住 revision |
| `persona` 为空，有一个 persona 组件 | 用该组件的 id 与 version |
| 多个 persona 组件 | 400，不猜 |
| persona 组件 id 与 `persona` 不一致 | 400 |
| `kind:"skill"` 组件 | 作为 `extra` 追加，同样必须存在 |
| `kind:"tool"` 组件 | 只在没有 persona 且没有 skill 时作为旧行为兼容；与 persona 同时出现时 400 |
| `instructions` | Instruction 标识列表，正文尚未建模；当前不进入 Context，不要当成已生效的额外提示词 |

工具边界：请求想启用的工具必须落在最终 Skill 工具并集内，否则 400。模型接口不能用
`tools` 字段绕过 Configuration 扩大工具集；它只能从已解析的工具里再收窄。

> `Revision.Instructions` 目前只是标识，Instruction 对象与正文还没建模。等这一步
> 落地后，才谈“追加在 Persona/Skill 指令之后”；在那之前它是可审计的配置字段，
> 不是提示词。

## 4 工具与子代理

- Skill 的 `tools` 是工具注册表里的精确名字，不是正则、不是通配。
- 未在注册表出现的工具名在解析时就是错误，不能等到调用时才 404。
- `subagent` 本身也是一个工具，只有包含它的 Skill 才授予派生能力。
- 子会话的工具集不能大于父会话：派生时能力按 `perm.Narrow` 衰减，深度到上限时去掉
  `delegate` 位。子会话的 Persona 可以选择同目录里的另一个 Persona，但工具仍受父能力
  与子 Persona 的交集约束。
- 子会话的用量汇总到父 `send` 的响应与最终 assistant 事件；父日志里保留子会话 id、
  深度、Persona 与能力摘要，便于审计。

## 5 审计

一次 send 的 `context` 事件与响应绑定至少记录：

- Configuration id/revision/digest；
- Persona id/revision/digest；
- 每个 Skill 的 id/revision；
- 实际启用的工具名与数量；
- 被拒绝的越界请求（作为错误，不静默裁剪）。

这样「模型当时被允许做什么」可以从日志重建，而不是靠当前目录猜。

## 6 不变量

| # | 不变量 |
|---|---|
| P1 | Persona/Skill 的 revision 不可变；改内容只能发布新 revision |
| P2 | Persona 只引用 Skill；工具只属于 Skill |
| P3 | 解析出的工具集是 Skill 工具集的并集，不额外扩张 |
| P4 | 未解析的引用、未知工具、越界工具都必须使 send 失败，不静默跳过 |
| P5 | 目录写入是 0600 的原子替换；读者每次 send 前重新加载，失败不使用旧缓存 |
| P6 | 子会话能力是父能力的子集；深度上限 2，根为 0 |
| P7 | Persona 解析 digest 与实际绑定一起入日志，支持事后核对 |
