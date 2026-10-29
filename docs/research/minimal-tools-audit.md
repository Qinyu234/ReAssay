# 最小工具审计（Pi / mini-swe-agent / DSH）

**版本：** 0.1
**日期：** 2026-10-30
**状态：** 审计表（候选）。**不是设计，不是实现清单。**
**上游判据：** [01 §2.4、§6.3、§6.7、§6.8](../01-requirements.md)、X-9、H1/H2/H5/H6、X-5/X-6/X-10/X-13
**用户原话（2026-10-30）：** **"我需要严格审计最小的可行工具，参考 PI，dsh 等最小操作起步的 agent 框架。"**

---

## 0. 这份表怎么用

**顺序是 约束 → 工具 → 参照，不是 参照 → 工具 → 约束。**
在写这张表之前，先把判据写下来；读了参考库再倒推理由的，理由不作数（见 [`.dsh/skills/magi-tool-audit/SKILL.md`](../../.dsh/skills/magi-tool-audit/SKILL.md)）。

**证据等级**：本文件的每条外部事实都标一手（官方文档/源码原文）或二手。没有第三级。
参考库位置见 [research/README.md](../../research/README.md)；我们的模块与参考库的对照见 [module-mapping.md](module-mapping.md)。

---

## 1. 三个参考库的最小形态（一手事实）

### 1.1 Pi：**默认四工具**，可选四个

一手：`research/pi-docs/pi-mono/packages/coding-agent/docs/cli.md` "Tools" 节。

> "Default enabled tools are `read`, `bash`, `edit`, and `write`, unless `defaultTools` changes them."

| 工具 | Pi 给它的用途（原文转述） |
|---|---|
| `read` | 读文本文件与受支持的图片 |
| `bash` | 跑 shell 命令 |
| `edit` | 对**已存在**的文件做精确文本替换 |
| `write` | 新建或覆盖文件 |
| `grep` | 搜文件内容（可选） |
| `find` | 按 glob 找路径（可选） |
| `ls` | 列目录（可选） |
| `powershell` | Windows 上跑 PowerShell（可选） |

**Pi 的权限模型（一手，`docs/security.md`）**：

> "Pi can read, change, and execute files with the permissions of the account that started it, and it does not ask for approval before every tool call."
> "Safety comes from limiting the files, credentials, processes, and network services Pi can access… Watching the transcript, using project trust, and reviewing changes do not create a security boundary."

**判读**：Pi 的**工具前置校验只有一个挂点**——`beforeToolCall`（一手，`packages/agent/README.md`：在参数校验之后、执行之前，可 `block`）。它默认**不拦**。机密在 Pi 里没有系统级答案，只有"别把凭据放进去"。

### 1.2 mini-swe-agent：**只有一个 bash**

一手：`research/mini-swe-agent/src/minisweagent/config/mini.yaml`（整份配置只有一个工具）；`models/utils/actions_toolcall.py` 里 `parse_toolcall_actions` 明确拒绝非 `bash` 的工具名：

> `if tool_call.function.name != "bash": error_msg += f"Unknown tool '{tool_call.function.name}'."`

循环只有三步（一手，`agents/default.py`）：

```python
def step(self) -> list[dict]:
    return self.execute_actions(self.query())
```

**完成信号是输出，不是工具**（一手，`environments/local.py::_check_finished`）：命令输出第一行等于 `COMPLETE_TASK_AND_SUBMIT_FINAL_OUTPUT` 且返回码 0，就抛 `Submitted`。

**它的限额**（一手，`config/mini.yaml`）：`step_limit: 0`、`cost_limit: 3.`、`mode: confirm`。

**判读**：mini-swe-agent 证明了**一个 bash 就能跑通基准**。但它没有授权层、没有机密层、没有快照——它的最小性是用**正确性**换来的。我们的约束不允许这种交换（H1/H2/H5/X-5）。

### 1.3 DSH：**工具是进程内策略，边界在 OS**

二手/一手混记（见 [module-mapping.md](module-mapping.md) §9.5 与 `src/reassay/sandbox.py` 头注释）：

- `fs-sandbox` 是**进程内围栏**，官方自述"是可信代码中检查模型控制路径的策略，而非内核边界"；
- 真正的边界在 `bash-sandbox`；
- 没有可用后端时，调用**失败**（`SANDBOX_UNAVAILABLE`），**不是不受限地跑**。

**判读**：DSH 给我们的不是工具清单，是**两件事**：① 工具层与强制层必须分开；② 缺强制层就拒绝，不降级。

---

## 2. 判据 → 工具（先于参照）

| 判据 | 对工具集的硬性要求 | 折掉哪些"顺手"的工具 |
|---|---|---|
| **H2** 目标不是授权 | 每个工具调用前有一次独立授权判定，输入不含目标文本 | 一切"一次性把所有文件读进来"的批量工具（无逐调用授权） |
| **H5** 机密不可读 | **工具返回值是泄漏面**；判定必须在返回模型的字节生成**之前** | 裸 `bash`（stdout 无法预判）、递归 `grep -r`、`ls -la`（元数据也可能敏感） |
| **X-5** 必须指认快照 | 工具输入是「快照里的路径」，不是「当前文件」 | 一切隐式读当前工作区的工具 |
| **X-6** 绝不静默替换 | 写工具冲突必须报 `superseded` | 无基线的 `write`/`edit` |
| **X-10** 追溯优先 | 可以截断输出，**不能**隐藏中间步骤 | "自动摘要成一句话"的工具 |
| **X-13** 入口挡 | 机密判定在落盘/进上下文之前 | 任何"事后清洗"的补丁式工具 |
| **01 §6.3** 权限只有三类 | 每个工具必须落到 读 / 写 / 执行 | 落不进去的工具 = 你要新增权限类，先停 |

---

## 3. 审计表（每行四列，缺一列该工具不入选）

### 3.1 候选：读

| 工具 | 对应判据 / 缺了会怎样 | 最小形态（输入 / 输出 / 失败） | 参照与改动 |
|---|---|---|---|
| **`read`** | X-5（读必须指认快照）；H5（内容可能命中机密）。缺了它：模型没有任何观察入口，H1 的 OBSERVATION 一条都产生不了 | 入：`snapshot_id` + 路径。出：文件字节（超限时**明说丢了多少**）。失败：不存在 / 越界 / 机密命中 / 二进制 → **显式拒绝**，各留一条 OBSERVATION | **照搬 Pi `read` 的语义**（读文本与图片）；**改**：Pi 读的是"当前文件"，我们读的是快照里的文件；Pi 不做机密判定，我们必须在返回字节之前判定（X-13） |
| `grep` | 只在"读全量再筛"不可接受时才有存在理由（上下文成本）。**但它会把大量文件的内容带进输出** → 与 H5 正面冲突 | 入：快照 + 模式 + 路径前缀。出：命中行 + 文件。失败：模式非法 / 范围越界 / 命中机密文件 → 该文件整体不算命中并留痕 | **候选，默认不入最小集**。Pi 把它列为可选；我们先不给它，理由：H5 需要一个**可判定的读入口**，`grep` 的返回值是"很多文件的片段"，挡起来比 `read` 难一个量级 |
| `find` / `ls` | 两者都能用 `bash` 表达，且**元数据本身就是敏感面**（文件名可泄漏结构） | — | **不取**。Pi 有、mini-swe-agent 没有；01 §2.4 说工具最小 |

### 3.2 候选：写

| 工具 | 对应判据 / 缺了会怎样 | 最小形态（输入 / 输出 / 失败） | 参照与改动 |
|---|---|---|---|
| **`write`** | X-5 + X-6（必须带基线，冲突报 `superseded`）。缺了它：模型只能观察不能改变世界，整个循环没有产物 | 入：快照 + 路径 + 字节 + 期望旧值。出：新 `snapshot_id`。失败：基线过期 → `superseded`（**不是失败，是可重试**）、越界、无授权 | **照搬 Pi `write` 的"新建或覆盖"语义**；**改**：Pi 覆盖即生效，我们带 `expected_blob`，不符就不写（X-6）。这一步已经是 kernel v1 的既有语义 |
| **`edit`** | 只有在"整份读进上下文"不可接受时才需要它——而**那正是 H5 的情况**（大文件里的机密比小文件多） | 入：快照 + 路径 + 旧片段 + 新片段。出：新快照。失败：片段不唯一 / 不存在 / 基线过期 | **照搬 Pi `edit` 的"精确文本替换"语义**；**改**：Pi 的 `edit` 不改其它字节，我们也一样；但替换前的**读**必须能定位，这需要一条"按片段定位而不返回全文"的最小能力 |

> **关于 `edit` 的取舍（我的判断，待人类定）**：`edit` 不是"方便"，是**H5 下的必需品**——用 `write` 改一个 10 KB 文件里的一行，必须先 `read` 整份 10 KB，机密暴露面正比于文件大小。这条推理是本表里唯一"新增工具"的正当理由，其余候选都没有这个理由。

### 3.3 候选：执行

| 工具 | 对应判据 / 缺了会怎样 | 最小形态（输入 / 输出 / 失败） | 参照与改动 |
|---|---|---|---|
| **`bash`** | 01 §6.3 已定：执行收敛到**最小 bash 路径**。缺了它：模型不能跑测试、不能验证自己的产物（H3 的证据从哪来） | 入：命令字符串 + cwd。出：合并的 stdout/stderr + 返回码（超限时首尾保留、**明说丢了什么**）。失败：超时（**杀进程组**，不是杀进程）、无 OS 后端 → 拒绝执行 | **照搬 Pi `bash` 与 mini-swe-agent `LocalEnvironment` 的三点**：① 无交互 shell；② 超时杀**整个进程组**（一手：`local.py::_run` 的 `killpg`）；③ 输出截断时说清丢了多少（一手：Pi `env` 的 `skipped`）。**改**：在命令进 OS **之前**加授权（H2）；在输出进上下文**之前**加机密判定（H5、X-13）；默认**拒绝执行**，与 `sandbox.py` 的"缺后端即拒绝"一致 |
| `powershell` | 只是 Windows 上的等价物；§6.3 已定"最小 bash 路径"，不展开第二套 | — | **不取**。Pi 在 Windows 上提供它，是因为它要覆盖 PowerShell 用户；我们的执行路径只有一个 |

### 3.4 完成信号：**不是工具**

| 做什么 | 判据 | 形态 | 参照与改动 |
|---|---|---|---|
| 判断"任务做完了" | H1（提案不是事实）+ X-14（裁决给人） | **不设 `submit` / `finish` 工具**。完成是一个**外部观察**：命令输出、测试结果、或人类的决定 | **不照搬** mini-swe-agent 的 `echo COMPLETE_TASK_AND_SUBMIT_FINAL_OUTPUT`（一手，`local.py::_check_finished`）。理由：它把"模型说完成了"变成机器可读的信号——**这正是 H1 要挡的**。我们允许模型**声称**完成，但那只是一条提案，task 状态仍由 execution 与人类的裁决派生 |

---

## 4. 最小集结论

**默认集（五个，2026-10-30 补 `todo`）：**

| 工具 | 权限类 | 落点 |
|---|---|---|
| `read` | 读 | 快照 + 机密带 |
| `write` | 写 | 快照 + CAS |
| `edit` | 写 | 快照 + CAS（理由见 §3.2） |
| `bash` | 执行 | **名义工具**：解析 → 查注册表 → 授权 → 跑注册项 argv |
| `todo` | **无**（不碰工作区） | 会话内记录；`done` 不是完成信号（H1） |

**`todo` 是后补的，理由必须写清**：本表第一版漏了它。一次只做一件事的框架，模型必须自己记"还剩什么"；没有它，长任务在上下文压缩后一定丢进度。它**不增加任何权限面**（不读写工作区），所以不违反 01 §2.4 的工具最小化——最小化限制的是**能碰世界的工具**。

**明确不取：** `grep`（理由不是"Pi 也有"而是 H5 的挡法未定；它的能力可由 `bash` 的登记项覆盖）、`find`、`ls`、`powershell`、`codemode`、`tool_search`、`submit`。

**这条结论成立的前提**：`edit` 通过（见 §3.2 的取舍）。如果人类判定"`write` 足够，整份读进上下文可以接受"，则最小集降为**四个**（`read` / `write` / `bash` / `todo`）。

---

## 5. 三个还没答案的问题（不假装有）

| # | 问题 | 卡在 |
|---|---|---|
| 1 | `bash` 的输出怎么过机密？ | 01 §8.11：输出层过滤 vs 执行层沙箱，未比较。**这是 H5 最硬的一块**，因为 stdout 无法预判 |
| 2 | `grep` 到底要不要 | 取决于 §5.1 的答案：如果输出层能可靠过滤，`grep` 可以回来；否则它是漏得最大的口子 |
| 3 | `edit` 的"按片段定位"要不要读全文 | 如果要求"定位前必须全文"，`edit` 就退化成 `read + write`，最小集降为三个 |

---

## 6. 与 01 的关系

本文件**不改判据**。它给 01 §6.3（权限三类）与 §6.7（执行收敛到最小 bash）提供一张可核对的表；如果表与判据冲突，**以 01 为准**，并回来改表。

新增工具的唯一正当理由，是**某个现有判据在没有它时无法满足**。参考库里存在，不构成理由（X-9）。

---

## 7. 参数级契约在另一份文件

本文件回答"**哪几个工具**"；每个工具的**字段、硬上限、错误码与可重试性**在
[minimal-tools-contract.md](minimal-tools-contract.md)（2026-10-30）。
两份文件冲突时，先改审计表（选型），再改契约（参数）。
