# `.dsh/skills/` — 协作 skill

**这不是产品代码，也不是 `research/` 里的参考库。**
在这里存放的是**改善人类与模型之间协作**的 skill 文件：
它们运行在 DSH 宿主里，通过 `skill` 工具装载，用来减少误读。

---

## 为什么有这个目录

这个项目此前的实际困难**不在设计本身**，而在于：

> 我在不确定时倾向于**继续往下推**，而不是停下确认。

证据就在本仓库里：术语被当设计依据、否定句被读反、
问题被问到文档里已经回答过的、以及一次把 UTF-8 文件按 GBK 重写导致的**不可逆字面丢失**。

所以装三个 skill 堵这三类失败。**它们改自现成的东西，不是自创。**
（人类原话："不要随意创造自己的 skill"。）

---

## 装了哪三个（加一个工具审计）

| Skill | 什么时候触发 | 堵哪个失败 |
|---|---|---|
| **[magi-brainstorming](magi-brainstorming/SKILL.md)** | 设计讨论、人类在陈述约束或纠正误读 | **在错误理解上推进** |
| **[magi-writing-plans](magi-writing-plans/SKILL.md)** | 设计已批准，要排出可执行步骤 | **计划交给别人执行不了 / 自己执行时偷偷改了计划** |
| **[magi-verification-before-claiming](magi-verification-before-claiming/SKILL.md)** | 任何"做好了 / 合并完了 / 没问题"之前 | **没验证就说完成** |
| **[magi-tool-audit](magi-tool-audit/SKILL.md)** | 审计最小工具集、决定哪些工具进 agent 之前（参考 Pi / mini-swe-agent / DSH） | **照着参考库的工具清单抄，却说不出每个工具为什么必须存在**（正对 X-9） |

**第四个的来历**（2026-10-30）：人类要求"严格审计最小的可行工具，参考 Pi、dsh 等最小操作起步的 agent 框架"。
这一次的失败风险就是 X-9 本身——拿参考库的清单当理由。它的产物是 `docs/research/minimal-tools-audit.md` 那张表。

**magi-tool-audit 是自写的**（不是改自 superpowers）。记录理由供 X-9 复核：superpowers 没有与"工具集审计"对应的 skill；而本项目需要的是一个**约束 → 工具**的强制顺序，顺序本身就是判据。

---

## 来源与处置

全部改自 [`obra/superpowers`](https://github.com/obra/superpowers)
（一手：`git clone --depth 1`，2026-10-26）。

**逐条处置（采用了什么、改了什么、**没采用什么**、为什么）记在：**

- [magi-brainstorming/references/provenance.md](magi-brainstorming/references/provenance.md)

### 没采用的，一并记着

| 没装 | 为什么 |
|---|---|
| `test-driven-development` | 本项目零代码；且 TDD 的"先写失败测试"与人类定的"先设计模块和接口，再设计具体实现"直接冲突 |
| `subagent-driven-development` · `executing-plans` | 没有代码可执行 |
| `using-git-worktrees` · `finishing-a-development-branch` | 单线设计仓库，没有并行分支需求 |
| `requesting-code-review` · `receiving-code-review` | 同上；等有代码再评估 |
| `systematic-debugging` | 同上 |
| `dispatching-parallel-agents` | 同上 |
| Brainstorming 的 **Visual Companion** | 目前没有 UI 要设计。**等 TUI/GUI 的实际设计开始再重新评估。** |
| Brainstorming 的 **Spike** | 设计阶段零代码，人类明确不要提前实现 |

---

## 怎么用

**不需要手动调用。** 它们在会话开始时出现在 skill 目录里，我按描述触发。
你也可以直接用名字叫它们。

**装载机制**：`~/.dsh/profiles/desktop/cordis.patch.yml` 里
`skill` / `skill-filesystem` / `tool-skill` 三个插件已恢复为启用
（2026-10-25 曾整体禁用，2026-10-26 因本目录而恢复）。
本目录是 DSH 的 **项目级 skill 根**（rank 100，扫 `<项目根>/.dsh/skills/<name>/SKILL.md`），
沿用仓库的版本管理。

**格式约束**（宿主规定，不是我们的）：

- 必须是 `<name>/SKILL.md` 或 `<name>.md`，**不递归**
- frontmatter 必须有 `name`（kebab-case）和 `description`
- 编辑正文即时生效；编辑 frontmatter 要等下一个会话步骤

---

## 纪律

> **每一次修改都要能回答：它对应哪一次真实发生的失败？**

答不出来就不改。这三个文件的价值在于**窄**，不在于全。
