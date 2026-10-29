# `.dsh/` — 协作层

**不是产品代码。** 这里放的是人机协作的 harness 配置，不参与 Reassay 的运行时。

## 里面有什么

| 路径 | 作用 |
|---|---|
| [`skills/`](skills/README.md) | 三个改装过的协作 skill：brainstorming / writing-plans / verification-before-claiming |
| `skills/*/SKILL.md` | skill 的固定入口（harness 按这个名字加载，不另设 README） |
| `skills/*/references/` | 改装的来源与处置记录，不是产品文档 |

## 规矩

- **不要随意创造自己的 skill。** 先问“模型是否已经会”，再问“是否需要加”；新增必须对应一次真实发生的失败。
- skill 只改协作方式，不改需求、架构或代码语义。
- 产品代码不放在 `.dsh/`；`src/`、`web/`、`desktop/` 才是产品层。

入口：[仓库 README](../README.md) · [文档总目录](../docs/README.md) · [skill 说明](skills/README.md)。
