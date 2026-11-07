# specs/ — 权威语义 + 早期候选

**更新：** 2026-11-08

---

## 内容

| 文件 | 内容 | 状态 |
|---|---|---|
| [registry-capability-design.md](registry-capability-design.md) | registry / 能力注册 / 谓词 / 层级 / 发射 / 核验 | **权威**：registry 语义只以这份为准 |
| [constraint-first-agent.md](constraint-first-agent.md) | 早期候选形态：Call/Event 运行时、名词注册语言、受限表达 | **不采纳**，历史 |

---

## 为什么不采纳 constraint-first-agent

| 构想 | 不采纳的理由 |
|---|---|
| **名词注册语言** | 用户 2026-10-25：**"自由语言终究是更合适的"** |
| **受限谓词/量词** | 与"意图解析撤销"同源——本质复杂度不可消除 |
| **Call/Event 运行时** | 已被 [`../archive/2026-10-26-requirements-reset/02-design.md`](../archive/2026-10-26-requirements-reset/02-design.md) 的四层分离取代 |

> **一个仍未排除的可能**：受限谓词/量词下的名词注册，**对 lint 检查可能有用**。目前不考虑。

---

## 相关

- 撤回的完整理由见 [`../archive/2026-10-26-requirements-reset/01-requirements.md`](../archive/2026-10-26-requirements-reset/01-requirements.md) 议题四
- registry 语义的代码落点见 [`../03-kernel.md`](../03-kernel.md)
