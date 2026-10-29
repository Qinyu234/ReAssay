# Reassay

**一个以可优化性为第一约束的 Agent 工程方法。**

不是框架，不是 SDK，不是产品。是**一套判据 + 一份设计**，用来回答一个问题：

> **在模型不完全可靠的前提下，如何让整个工作系统仍然可用、可理解、可纠正、可优化？**

---

## 当前状态

| 项 | 状态 |
|---|---|
| **阶段** | 设计阶段 + **kernel v1 纵向切片**（台账 / 记录-重放 / git 存史 / 首个 L6 客户端） |
| **已定** | 三条总原则、四条硬约束、八个议题、七份模块接口 |
| **未定** | 节拍器拍间隔、`authorize` 与 `verify` 的判定规则、bootstrap agent 形态、运行时抽象 |
| **代码** | `src/reassay/kernel/`——授权/快照/事实/核验/预算可跑（287 测试）；PostgreSQL 台账、记录-重放、git 存史、naive Grant 判定、RDCW/USN 监控、证据 bundle、ReFS 原语、DuckDB 只读对账已接（可选依赖）；**最小 TUI**、**本地 HTTP + TypeScript 浏览器工作台**（`web/`，任务页/执行审计 + 历史/差异/事实/待办 + 写入 + checkpoint + 快照文件查看/载入编辑器/逐行差异 + fork）与 **Tauri 桌面壳**（`desktop/`，单实例锁）与 AppContainer 门（Low IL 拒绝并提示；Medium+ 正向通过）；另有 **纯前端预览骨架** `/preview`（project/session 对话 + 工作区 tick 时间线 + 任务追踪/发布 + IDE 模式，mock 数据）；`src/reassay/` 节拍器原型保留（411 测试）；`judgment` 仍只有拒绝 |

---

## 读什么

| 我想…… | 去 |
|---|---|
| 从零理解这个项目 | **[docs/](docs/README.md)**（文档总入口） |
| **知道要什么**（需求） | [docs/01-requirements.md](docs/01-requirements.md)（**撰写中**） |
| **知道架构** | [docs/02-architecture.md](docs/02-architecture.md)（层级与模块边界） |
| **看 kernel 实现了什么** | [docs/03-kernel.md](docs/03-kernel.md)（纵向切片、机制来源、留白） |
| **看浏览器工作台** | [docs/assets/webui.png](docs/assets/webui.png)（本地 HTTP + TypeScript） |
| **看新版预览骨架** | [docs/assets/preview.png](docs/assets/preview.png)（`/preview`，纯前端 mock）；时间线见 [preview-timeline.png](docs/assets/preview-timeline.png) |
| **看桌面壳** | [docs/assets/desktop.png](docs/assets/desktop.png)（Tauri + 系统 WebView2） |
| **看原型代码怎么跑** | [src/README.md](src/README.md) |
| **找外部依据** | [docs/research/](docs/research/README.md) |
| **看参考代码库** | [research/](research/README.md) |
| **知道我怎么和你协作** | [.dsh/skills/](.dsh/skills/README.md)（协作 skill） |

---

## 三条总原则

这三个名字是**三个时间尺度**，不是三个并列项。

| 原则 | 管什么 | 时间尺度 |
|---|---|---|
| **Taste · Intelligence · Scaffold**<br>价值判断 · 智能推断 · 可执行的工程结构 | 系统的**构成** | 同一时刻（横切） |
| **Goal Specification · Evaluation Criteria · Policy Optimization**<br>明确目标 · 定义评价 · 优化策略 | 系统的**运行** | 同一时刻（纵切） |
| **Dandelion**<br>从最小核心出发，让能力独立生长，并通过明确契约实现兼容、并行和回退 | 系统的**演化** | 跨时刻 |

**Dandelion 的职能**：给另外两条加反膨胀约束——最小核心、可回退、兼容、并行。

---

## 四条硬约束

| 约束 | 否掉什么 |
|---|---|
| **Proposal is not fact** | 模型说"这是" ≠ "这是" |
| **Goal is not authorization** | 目标正当 ≠ 有权做 |
| **Action is not evidence of success** | 做了 ≠ 做对了 |
| **Optimization cannot rewrite its own objective** | 优化不能改自己的评价标准 |

> **这四条存在的理由，是意图解析做不到。** 意图解析一旦"成功"，至少两条会松动。

---

## 目录

```text
Reassay/
├── src/reassay/     Python 代码
│   ├── kernel/           kernel v1：trace / objects / state / grants /
│   │                     policy / budget / actions / facts / attestation /
│   │                     bundle / evidence / contracts / session / persist /
│   │                     ledger_pg / git_history / time_travel / replay /
│   │                     monitor / query / refs / timeline / interface /
│   │                     render / tui / server / tasks / appcontainer / cli
│   ├── types.py          原型值类型（Ref / Snapshot / Entry / Evidence）
│   ├── record.py         原型记录面：不可变条目
│   ├── io_gate.py        原型 I/O 入口：唯一的外部接触点
│   ├── metronome.py      原型节拍器：纯时序决策器，零 I/O
│   └── judgment.py       行为判定：**只有拒绝，没有实现**
│
├── tests/         698 个测试：696 passed、2 skipped；除临时目录、显式 PG DSN 与本地回环外不碰网络
│
├── web/           浏览器客户端（TypeScript + esbuild；dist 已入库）
│   └── src/preview/  纯前端骨架（mock；/preview）
├── desktop/       Tauri 桌面壳（拉本地服务、导航窗口、清进程树）
│
├── docs/          设计文档（全部活的思考在这里）
│   ├── 01-requirements.md  需求与唯一判据来源
│   ├── 02-architecture.md  抽象层级与模块边界
│   ├── 03-kernel.md        kernel 实现记录与留白
│   └── archive/            历史版本（只读）
│
├── research/      参考代码库（只读，不参与构建）
└── .dsh/skills/   协作 skill（改善人机交互，不是产品代码）
```

---

## 关于 skill

> **不要随意创造自己的 skill。**

理由：**现有模型几乎都是基于其 harness 建立的**。默认 tools 是模型被训练预期的东西，凭空增加的 skill 与训练分布冲突。

**这不是禁止，是要求克制**——先问"模型是否已经会"，再问"是否需要加"。

### 但我们确实装了几个

项目推进的实际困难是**人与模型之间的协作**：我在不确定时倾向于往下推，而不是停下确认。装三个 skill 正是为了堵这类失败：

| Skill | 堵什么 | 来源 |
|---|---|---|
| `magi-brainstorming` | 在错误理解上推进 | 改自 superpowers `brainstorming` |
| `magi-writing-plans` | 计划不可执行 / 被偷偷改 | 改自 superpowers `writing-plans` |
| `magi-verification-before-claiming` | 没验证就说完成 | 改自 superpowers `verification-before-completion` |

**不是自创，是改装**：采用的三条都是**现成的 harness skill**，逐条处置（改了什么、没装什么、为什么）记在 [.dsh/skills/README.md](.dsh/skills/README.md) 与 [provenance.md](.dsh/skills/magi-brainstorming/references/provenance.md)。

**不冲突**：这条要求的是"不要**凭空**造"，而这里造的是**贴着真实失败**的。判据是——**每次修改都要能回答：它对应哪一次实际发生的失败？**

---

## 一个已知问题

`docs/architecture/topics.md` 曾在 2026-10-25 的一次编辑事故中**约 4% 字面丢失**（UTF-8 被按 GBK 重写）。

- **已处置**：2026-10-25 按"核对重写"重建为 v0.5，**0 处标记残留**，结构与判据保留
- **性质**：核对重写，**不是**逐字复原；损坏版本留在 git `5c712ac`
- **为什么留着这段记录**：它是本设计强调"可指认、可回溯、可回退"的一个反例——**事故本身成了判据的来源**

---

## 许可

未定。
