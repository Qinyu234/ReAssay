# MyAgi 文档

**更新：** 2026-10-26

> **规则**：活文件在 `docs/`；`archive/` 只放历史版本，**不再修改**。
>
> **关于 skill**：**不要随意创造自己的 skill**（模型是 harness 产物，默认 tools 才关键）。这不是禁止，是要求克制。
> 已装载的三个协作 skill 在 [`.dsh/skills/`](../.dsh/skills/README.md)。

---

## 三份主文档

| 文件 | 回答什么 | 稳定性 |
|---|---|---|
| **[01-requirements.md](01-requirements.md)** | **必须**满足什么。四条硬约束、八议题、横切约束、术语。**判据的定义处** | **最高**——改了就推翻一批设计 |
| **[02-design.md](02-design.md)** | 设计成**什么样**。三层架构、模块、接口、取舍理由 | 中——随实现演进 |
| **[03-plan.md](03-plan.md)** | **什么时候**做，**怎么算做完**。里程碑、待办、块项 | 最低——每次都改 |

**判据只写在 01 里。** 另外两份引用编号（`H1`、`R-5.3`、`X-5`），不重述——重述会导致两处漂移，这个仓库已经因为漂移丢过内容。

---

## 从这里开始

| 我想…… | 读 |
|---|---|
| 知道这东西要干什么 | [01](01-requirements.md) §1 |
| 知道哪些不能违反 | [01](01-requirements.md) §3 四条硬约束 |
| 知道拿什么评判一个方案 | [01](01-requirements.md) §2、§4 |
| 知道架构怎么分 | [02](02-design.md) §2 |
| 知道某个模块为什么这么写 | [02](02-design.md) §4–§11 |
| 知道下一步做什么 | [03](03-plan.md) §12 |
| 找外部依据 | [research/](research/README.md) |
| 知道测试方法 | [testing/](testing/README.md) |
| 追溯早期构想 | [archive/](archive/)、[specs/](specs/) |

---

## 结构

```text
docs/
├── 01-requirements.md   需求：为什么 / 必须满足什么
├── 02-design.md         设计：设计成什么样 / 为什么这么设计
├── 03-plan.md           计划：什么时候做 / 怎么算做完
│
├── research/            证据层：凭什么这么说（3 份）
│   ├── external-practice.md    外部参照汇总
│   ├── module-mapping.md       我们的模块 ← 参照了谁
│   └── sandbox-options.md      沙箱选型
│
├── testing/             测试方法：fuzz + 环复杂度 + mutation
├── specs/               早期候选形态（**不采纳**，只作追溯）
└── archive/             历史版本（只读）
```

| 层 | 回答什么 | 稳定性 |
|---|---|---|
| **需求层** | **为什么**这样设计 / **必须**满足什么 | 最高 |
| **设计层** | 设计成**什么样** | 中 |
| **计划层** | **什么时候**做 / 怎么验收 | 最低 |
| **证据层** | **凭什么**这么说 | 低——外部事实会过期 |

---

## 维护约定

1. **判据只写一处**（`01-requirements.md`）。其他地方**引用编号**，不复制内容。
2. **设计必须对得上需求编号**。对不上的设计，要么没想清楚，要么需求漏了一条——先补需求。
3. **计划写不出"怎么算做完"的项，不是计划，是愿望。**
4. **实际状态不明就写 `[未知]`**，不要猜。
5. `archive/` **只读**。要修原文观点，改活文件，并在 `archive/README.md` 里注明它已被取代。
6. **参考库的包名不构成我们的结构**（`X-8`）。
7. 新增文档前先问：**能不能并进这三份之一？** 这个仓库曾经有 12 份架构文档，其中 6 份在讲同一件事。

---

## 本次收敛的记录（2026-10-26）

**四份活文件 → 三份主文档**，另有 5 份并入后被删除：

| 旧文件 | 去向 |
|---|---|
| `MyAgi-design-principles.md` | 02 §1、§13、§14 + 01 §1–§4 |
| `architecture/overview.md` | 02 §2、§3、§12、§15 + 01 §6 |
| `architecture/modules.md` | 02 §2.3、§16 + 01 §3.1 |
| `architecture/module-interfaces.md` | 02 §5–§11 |
| `architecture/topics.md` | 01 §5、§7 |
| `architecture/open-questions-and-optimization-space.md` | 01 §2、§5.5、§4；优化空间 → 03 §11 |
| `architecture/open-questions-2026-10-26.md` | 03 |
| `architecture/README.md` | 删除（本文承担导航） |
| `architecture/research/` | 移到 `research/`（相对链接已修） |
| `testing/mutation-survivors.md` | 数字 → 03 §5；四类漏测 → testing §7 |

**合并时一并修掉的漂移**（旧文档里有、代码里已经不是那样了）：

| 处 | 旧文档说 | 实际 |
|---|---|---|
| 节拍器签名 | `tick(now)`，`request` / `deliver` 分离 | **`tick()` 无参数**，双触发（文件变 / 到点） |
| 模块清单 | model / environment / concurrency / docs 四模块 | 这四者在代码里**不存在**；实际是 types / record / io_gate / metronome / sandbox / runners / judgment |
| 工具权限 | 只写"四类权限" | **两层已实现**：`Workspace.contains` + `InstructionRegistry.permits` |
| 沙箱 | 架构图里没有 | `sandbox.py` 已实现"没有后端就拒绝" |
| 阶段表 | 阶段 2「抽象设计」未开始 | 已做过（见 02 §2–§11） |
