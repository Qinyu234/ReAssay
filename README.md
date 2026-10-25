# MyAgi

**一个以可优化性为第一约束的 Agent 工程方法。**

不是框架，不是 SDK，不是产品。是**一套判据 + 一份设计**，用来回答一个问题：

> **在模型不完全可靠的前提下，如何让整个工作系统仍然可用、可理解、可纠正、可优化？**

---

## 当前状态

| 项 | 状态 |
|---|---|
| **阶段** | 设计阶段——**尚未开始代码** |
| **已定** | 三条总原则、四条硬约束、八个议题、七份模块接口 |
| **未定** | 节拍器拍间隔、`authorize` 判定规则、bootstrap agent 形态、运行时抽象 |
| **代码** | **零**——先设计模块与接口，再设计实现 |

---

## 读什么

| 我想…… | 去 |
|---|---|
| 从零理解这个项目 | **[docs/](docs/README.md)**（文档总入口） |
| **知道判据**（不能违背什么） | [docs/MyAgi-design-principles.md](docs/MyAgi-design-principles.md) §三·五、§一 |
| **知道架构** | [docs/architecture/](docs/architecture/README.md) |
| **准备写代码** | [docs/architecture/module-interfaces.md](docs/architecture/module-interfaces.md) |
| **找外部依据** | [docs/architecture/research/](docs/architecture/research/README.md) |
| **看参考代码库** | [research/](research/README.md) |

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
MyAgi/
├── docs/          设计文档（全部活的思考在这里）
│   ├── README.md              ← 文档总入口
│   ├── MyAgi-design-principles.md   原则层
│   ├── architecture/         设计层
│   ├── specs/                早期候选（不采纳）
│   └── archive/              历史版本（只读）
│
├── research/      参考代码库（只读，不参与构建）
│   ├── pi-docs/          Pi 的设计文档
│   ├── cordis/           可逆副作用的插件框架
│   └── mini-swe-agent/   最小形态的 agent
│
└── （代码目录尚未建立）
```

---

## 关于 skill

> **不要随意创造自己的 skill。**

理由：**现有模型几乎都是基于其 harness 建立的**。默认 tools 是模型被训练预期的东西，凭空增加的 skill 与训练分布冲突。

**这不是禁止，是要求克制**——先问"模型是否已经会"，再问"是否需要加"。

---

## 一个已知问题

`docs/architecture/topics.md` **约 4% 内容在 2026-10-25 的一次编辑事故中丢失**（UTF-8 被按 GBK 重写）。已恢复 96%，剩余 1129 处标记为 `【】`。

- **结构完整**（90 个标题、1088 行全在）
- **语义可读**
- **逐字不准确**

文件顶部已标注。**不隐瞒这件事**——它也是本设计强调"可指认、可回溯"的一个反例。

---

## 许可

未定。
