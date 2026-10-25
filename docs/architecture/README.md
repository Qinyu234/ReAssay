# architecture/ — 设计层

**更新：** 2026-10-25

> **这一层回答：设计成什么样。** 为什么这样设计见 [../MyAgi-design-principles.md](../MyAgi-design-principles.md)；凭什么这么说见 [research/](research/README.md)。

---

## 四份活文件

| 文件 | 一句话 | 什么时候读 |
|---|---|---|
| **[overview.md](overview.md)** | 架构骨架：四层怎么分、接口为什么不变 | 想动代码之前 |
| **[topics.md](topics.md)** | 八议题登记 + 术语表 | 想知道"什么不能违背" |
| **[modules.md](modules.md)** | 判据落在哪个模块 | 想知道"东西放哪" |
| **[module-interfaces.md](module-interfaces.md)** | **模块接口**：每个模块的职责与接口签名 | **写代码之前** |
| **[open-questions-and-optimization-space.md](open-questions-and-optimization-space.md)** | 还有什么可以优化、判据是什么 | 想知道"还差什么" |

---

## 它们之间怎么连

```text
topics.md        议题意：什么情形必须被纳入考量
    ↓ 提炼判据
modules.md       判据 → 数据面/行为面 → 四模块
    ↓ 定义接口
module-interfaces.md   每个模块的职责与签名（不含实现）
    ↓ 落到层
overview.md      四层分离 + 三条贯穿机制
    ↓ 剩余空间
open-questions   还没定的、还能优化的
```

| 从 | 到 | 关系 |
|---|---|---|
| topics | modules | 议题→判据→模块（modules §2、§3 的表来自 topics） |
| modules | module-interfaces | 模块→接口（一一对应） |
| modules | overview | 模块是**逻辑**划分，四层是**物理**划分 |
| overview | open-questions | overview 已定的不进 open-questions |
| research | 全部 | 只提供**参照**，不提供结构 |

---

## 三条贯穿机制（在 overview §1）

所有状态变化都用同一个形态：

> **接口不变，指纹变，log 记录。**

| 机制 | 一句话 | 段落 |
|---|---|---|
| **接口不变、指纹变** | 不用新接口表达变化，用指纹 + log | overview §1.1 |
| **全量寻址、本机有效** | 每条记录独立可 blame；指纹不跨机 | overview §1.2 |
| **工具版本绑定 = 读锁** | 可备份=能持锁；不可备份=等释放 | overview §1.3 |

---

## 当前的空白

| # | 空白 | 在哪 |
|---|---|---|
| 1 | **#1 / #3 在行为面的判定点** | modules §4.1 |
| 2 | bootstrap agent 怎么产出意图配置 | topics §4.4 |
| 3 | meta 层与核心的边界 | topics §4.4 |
| 4 | task + executor 的命名 | topics §0.2.5 |
| 5 | 运行时抽象 | topics §0.2.4（明确未定） |
| 6 | 最小核心（候选：目标 + 授权 + 快照） | principles §3·5.5 |

**第 1 条是最硬的**：数据面已经分开"提案/事实"与"操作/验证"，但**没有行为去检查**。

---

## 四条硬约束（不可推翻）

| 约束 | 数据面 | 行为面 |
|---|---|---|
| **Proposal is not fact** | ✅ | **❌ 无判定点** |
| **Goal is not authorization** | **❌ 无结构** | ✅ |
| **Action is not evidence of success** | ✅ | **❌ 无判定点** |
| **Optimization cannot rewrite its own objective** | 冻结 | ✅ |

> 详细的两面交叉见 [modules.md](modules.md) §4.2。

---

## 子目录

| 目录 | 内容 |
|---|---|
| [research/](research/README.md) | 证据层：外部参照汇总 |
