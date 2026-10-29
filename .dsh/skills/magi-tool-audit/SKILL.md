---
name: magi-tool-audit
description: Use when auditing the minimal tool set before implementing it — deciding which tools (read/write/edit/bash…) enter the agent, against Pi, mini-swe-agent and DSH as evidence. Produces a per-tool table with the constraint each tool violates if built naively. Skip when the question is only "does this tool exist in reference X".
---

# 最小工具审计

本项目的失败模式不是"工具不够"，是**照着参考库的清单抄工具，却没人说得出每个工具为什么必须存在**。
01 §6.7 已定：**先设计模块，再找最接近的开源实现**；01 X-9 要求举证。
所以审计的顺序永远是 **约束 → 工具 → 参照**，不是 **参照 → 工具 → 约束**。

---

## 第一步：先写判据，不要先读代码

在读任何参考库之前，把这几条写在纸的最上面（全部来自 `docs/01-requirements.md`）：

| 编号 | 一句话 | 对工具意味着什么 |
|---|---|---|
| H1 | 提案不是事实 | 工具结果只能进 OBSERVATION，不能进 EXECUTION/VERIFICATION 以外的事实；"跑完了"≠"跑对了" |
| H2 | 目标不是授权 | 工具可发现 ≠ 可调用；每个调用都要过一次独立授权 |
| H5 | 机密不可读 | **工具的返回值就是泄漏面**；bash 的 stdout、read 的内容都要先过机密范围 |
| H6 | 内核不可改 | 工具不能自己改授权判定、写序、事实链、CAS、tick |
| X-5 | 必须指认快照 | 工具的输入不是"当前文件"，是"某个快照里的文件" |
| X-6 | 绝不静默替换 | 写工具遇到冲突必须报 `superseded`，不能覆盖 |
| X-10 | 追溯优先于成本 | 能截断输出，不能把中间步骤省掉 |
| X-13 | 入口挡，不事后清洗 | 机密判定在工具返回之前，不在落盘之后 |

**没把这张表写下来就开始读参考库，这次审计就作废。**

---

## 第二步：给候选工具建行

一个工具只有同时通过下面三问才留下：

1. **它对应的判据缺了它就无法满足吗？**（不是"有用"，是"缺了 H5 就做不了"）
2. **它的返回值和副作用能不能被现有约束表达？**（如果表达不了，先改约束）
3. **它的失败形态能不能被枚举？**（枚举不了就不能进最小集）

在三问之外，一律不留。**参考库有它，不构成理由。**

---

## 第三步：读参考库，只读"最小形态"

参考库在这个项目里**只出现在"我们参照了什么"的位置**（X-8）。三个库各自只取一样东西：

| 参考库 | 只取这一样 | 具体位置 |
|---|---|---|
| **Pi** | 内置工具清单与**默认集边界** | `research/pi-docs/pi-mono/packages/coding-agent/docs/cli.md` "Tools" 节：默认 `read` / `bash` / `edit` / `write`；可选 `grep` / `find` / `ls` / `powershell` |
| **Pi** | 工具前置校验的位置 | `packages/agent/README.md` 的 `beforeToolCall`（校验后、执行前，可阻断）与 `afterToolCall`（结果落地前） |
| **Pi** | 输出截断**明说丢了多少** | `docs/research/external-practice.md` §1.5（`env` 的 `skipped{bytes,newlines,endsWithNewline}`） |
| **mini-swe-agent** | 最小可行下限：**一个工具** | `research/mini-swe-agent/src/minisweagent/config/mini.yaml`（全程只有一个 bash 工具）；`agents/default.py` 的 `step = query → execute_actions` |
| **mini-swe-agent** | 提交信号 | 同上文件：`echo COMPLETE_TASK_AND_SUBMIT_FINAL_OUTPUT` —— 用**输出**判断完成，不是用工具名 |
| **DSH** | 三层权限与"缺后端即拒绝" | `docs/research/module-mapping.md` §9.5；`src/reassay/sandbox.py` 头注释（`SANDBOX_UNAVAILABLE`，不静默降级） |

**不要读的**：参考库的包结构、目录名、API 命名。包名不构成我们的模块（X-8）。

---

## 第四步：输出格式（固定）

每个工具一行，四列，**四列都必须有内容，缺一列就说明这个工具不该进**：

| 工具 | 对应判据 / 缺了会怎样 | 最小形态（输入 / 输出 / 失败） | 参照与改动 |
|---|---|---|---|
| `read` | … | … | … |

规则：

- "对应判据"里必须出现 `H*` / `X-*` 编号，或写明"缺了它 H5 无法满足"这类因果；
- "最小形态"必须写**失败形态**：不存在的文件、越界路径、机密命中、二进制；
- "参照与改动"必须写**改了什么**。照搬也必须写"照搬，因为判据相同"。

---

## 第五步：三问收尾（缺一不可）

1. **如果不实现它，用现有工具怎么凑出来？** 凑不出来才留。
   （例：`edit` 能不能用 `write` 做？能，但要**先 read 整份文件**——这会把整份文件送进上下文，可能与 H5 冲突。这就是留下 `edit` 的理由，不是"方便"。）
2. **它用哪个权限类？** 只有读 / 写 / 执行三类（01 §6.3）。落不到三类里的，说明你要新增权限类，先停。
3. **它的输出进哪个事实？** 只能进 OBSERVATION；任何"因此任务完成了"的结论必须另有一条证据（H1）。

---

## 常见误读（出现即停）

| 误读 | 实际 |
|---|---|
| "Pi 默认四个工具，我们就抄四个" | Pi 的默认集是**它的**编辑循环的默认；我们的编辑循环还没设计 |
| "mini-swe-agent 只有一个 bash，所以最小集是一个 bash" | 它的目标是**基准分数**，不是可理解性；它没有授权层，也没有机密层 |
| "工具越多越灵活" | 01 §2.4 说工具与权限都最小；每加一个都要过 X-9 |
| "先实现再审计" | 审计的产物是**表**，不是代码。表没过，不写实现 |
