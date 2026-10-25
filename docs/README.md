# MyAgi 文档

**更新：** 2026-10-25
**规则：** 活文件在 `docs/`；`archive/` 只放历史版本，不再修改。
**关于 skill：** **不要随意创造自己的 skill**（模型是 harness 产物，默认 tools 才关键）。这不是禁止，是要求克制。
已装载的三个协作 skill 在 [`.dsh/skills/`](../.dsh/skills/README.md)，逐条处置在 [provenance.md](../.dsh/skills/magi-brainstorming/references/provenance.md)。

---

## 从这里开始

| 我想…… | 读 |
|---|---|
| 知道这个设计要做什么 | [MyAgi-design-principles.md](MyAgi-design-principles.md) §一、§二 |
| 知道判据是什么 | [MyAgi-design-principles.md](MyAgi-design-principles.md) §三·五 三条总原则 |
| 知道架构怎么分 | [architecture/](architecture/README.md) |
| 知道判据落在哪个模块 | [architecture/modules.md](architecture/modules.md) |
| 找外部依据 | [architecture/research/](architecture/research/README.md) |
| 追溯早期构想 | [archive/](archive/)、[specs/](specs/) |

---

## 三层结构

```text
docs/
├── MyAgi-design-principles.md   原则层：为什么这样设计
│
├── architecture/                设计层：设计成什么样
│   ├── overview.md              架构骨架
│   ├── topics.md                议题与术语
│   ├── modules.md               模块划分
│   └── open-questions-...md     待优化清单
│
├── architecture/research/       证据层：凭什么这么说
│   └── external-practice.md     外部参照汇总
│
├── specs/                       早期构想（不采纳）
└── archive/                     历史版本（只读）
```

| 层 | 回答什么 | 稳定性 |
|---|---|---|
| **原则层** | **为什么**这样设计 | 最高——三条总原则、四条硬约束 |
| **设计层** | 设计成**什么样** | 中——会随讨论演进 |
| **证据层** | **凭什么**这么说 | 低——外部事实会过期 |

---

## 活文件清单

### 原则层

| 文件 | 内容 | 版本 |
|---|---|---|
| [MyAgi-design-principles.md](MyAgi-design-principles.md) | 主文档。**§三·五 三条总原则**（构成/运行/演化）；三驱动因素；抽象边界；追溯；研究方法；停止条件；模块设计原则。 | v0.5 |

### 设计层

| 文件 | 内容 | 状态 |
|---|---|---|
| [architecture/topics.md](architecture/topics.md) | **议题登记**（八议题 + 权重）+ **§0.2 术语登记**。议题四已由"意图解析"改为"意图配置"。 | v0.4 |
| [architecture/modules.md](architecture/modules.md) | **模块划分**：三个交互面（用户 TS / 模型 / 环境）× 数据面/行为面 → 四模块。 | v0.1 草案 |
| [architecture/overview.md](architecture/overview.md) | **架构骨架**：四层分离（API / 调用 / 请求 / 组装）、§1.1 接口不变指纹变、§1.2 全量寻址、§1.3 读锁。 | 草案 |
| [architecture/open-questions-and-optimization-space.md](architecture/open-questions-and-optimization-space.md) | **待优化清单**：判据 + 端到端各环节的可优化空间。**不是设计定稿**。 | v0.4 |

### 证据层

| 文件 | 内容 | 证据等级 |
|---|---|---|
| [architecture/research/external-practice.md](architecture/research/external-practice.md) | **外部参照汇总**（合并原五份调研）：Pi / Cordis / Scion / C 端框架 / CC-OpenCode-AMP / SWE 明星 / 议题四五文献。 | 混合，已标 |

### 归档

[archive/](archive/) 为只读历史区，用于追溯决策来由，**不作为当前依据**。

[s - 早期候选形态](specs/constraint-first-agent.md)：名词注册与受限表达，**本轮不采纳**。

---

## 维护约定

1. **新讨论写对应层的文档**；未定内容标 `[待定]` 并注明日期。
2. **判据只写一处**，其他地方引用而不重复——重复会导致两处漂移。
3. **参考库的包名不构成我们的结构**。
4. `archive/` 只读。要修原文观点，改活文件。
5. **每层有 README** 做导航，长文档必须能从这里两步到达。
