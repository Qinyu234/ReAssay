# Mutation 报告（已并入计划表）

**日期：** 2026-10-26
**状态：** **已迁移**，本文件只留指针

---

## 去哪了

本文件原有三块内容，**分别并入了更合适的位置**：

| 原有内容 | 现在在哪 |
|---|---|
| **七轮数字**（存活 / score / 测试数） | [../archive/2026-10-26-requirements-reset/03-plan.md](../archive/2026-10-26-requirements-reset/03-plan.md) §5.1 |
| **剩下的 129 个**（按函数分组的处理计划） | [../archive/2026-10-26-requirements-reset/03-plan.md](../archive/2026-10-26-requirements-reset/03-plan.md) §5.2 |
| **判决**（红，解释不能变绿） | [../archive/2026-10-26-requirements-reset/03-plan.md](../archive/2026-10-26-requirements-reset/03-plan.md) §1.1、[README.md](README.md) §四 |
| **四类系统性漏测** | [README.md](README.md) §7 |
| 三个真实 bug（`edit` 缺 `old`、`remove`/`move` 未生效、`root` 兼作 `cwd`） | [../archive/2026-10-26-requirements-reset/02-design.md](../archive/2026-10-26-requirements-reset/02-design.md) §11.3；其余见 git 历史 |
| 环复杂度的用途 | [README.md](README.md) §六 |

**为什么不直接删除**：数字有日期，引用它的人需要能找到。**但数字只留一处**——两处数字必然漂移。

---

## 当前判决（有日期，过期就重跑）

```text
2026-10-26 19:50   红
  存活 129 / 1320 变体，score 90.2%
  测试 457 passed
  next: 先显式跑一次 scripts/run_mutation.sh（见 03-plan §4.1），再重跑第 8 轮
```

> 用户判据：**"只要有存活变体就红，agent 只是解释。"**
