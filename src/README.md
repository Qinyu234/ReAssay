# `src/` — 第一版代码

**版本：** 0.2（2026-10-25 行为模型重写）
**状态：** **可运行的骨架**——跑得通，但判定层仍是空的
**上游：** [`docs/architecture/module-interfaces.md`](../docs/architecture/module-interfaces.md)

---

## 一句话

**这是一台节拍器加一本账。I/O 文件变了才走下一步，走一步就是读一条指令、执行、记录。**

```
外部（人类 / 模型 / 工具 / 环境）—— 不歧视，同一扇门
    │  只能写
    ▼
 I/O 文件 ←──────────────┐
    │ 变了才推进           │ 结果写回
    ▼                     │
  tick ─ 读指令 ─ 执行（文本操作）─ 校验锁 ─ 记录
    │                                        │
    └────────────────────────────────────────┘
                        log(pending, verified)
```

---

## 这一版依据的用户原话

| 原话 | 落成了什么 |
|---|---|
| **"tick 是核心，但是准确说是根据 I/O 文件监听，如果 I/O 文件有变更，我们再下一步"** | `tick()` 无参；文件指纹没变 → `advanced=False`，不推进 |
| **"下一步考虑操作文本。有点像虚拟机的样子"** | `InstructionVerb`：read / write / edit / list；`VirtualText` 是被操作的内存区 |
| **"外部只能指令写入 I/O 文件"** | `IoFile` 是唯一外部面；节拍器的 import 里禁止 `pathlib`/`os`/`io`/`time` |
| **"权限上人类修改也是同理，不进行任意歧视"** | `Instruction.origin` **只记录不判定**；有 AST 静态检查盯着"不许出现按 origin 的分支" |
| **"内部可编辑空间和选择工作空间就冻结"** | `Workspace` 是 frozen；范围外 → `OUT_OF_SCOPE`；路径先规范化再判前缀 |
| **"如果检测到被锁的内容被更改，校验后按内部快照更新"**（确认后）**"不自动裁决，置为 pending 等人确认"** | `Conflict.LOCKED` → 条目仍写入，状态 `PENDING`，进 `pending_conflicts()` |
| **"pending。等待前端确认，只有两个选择"** | `Resolution` 只有 `ROLLBACK` / `BASELINE` 两个值 |
| **"回退到没有上一轮冲突的快照"** | `_latest_clean_tick()` 找冲突那拍**之前**的快照；拍 0 兜底 |
| **"使用等价指令，让文件夹追踪保持连贯性"** | baseline 把待确认写入按路径重放，历史只作废不删除 |
| **"高级功能可以做一个计算最小变动，但是没有必要"** | `Resolution` 里**没有** MINIMAL，测试锁住这一点 |
| **"前端交互，然后传入 I/O"** | 裁决也是 `InstructionVerb.RESOLVE`，走同一扇门 |
| **"这个节拍器很明显需要接入本地时钟"** | `tick()` 读本地时钟；`interval > 0` 时到点也推进 |
| **"内置 PI 的基础指令，再加入一些常见文件操作"** | PI bash 四指令 `read`/`write`/`edit`/`bash` + `list`/`stat`/`mkdir`/`remove`/`move`/`copy` |
| **"不是绕过锁，而是锁住不让过"** | `bash`/`remove`/`move` 先做 `check_touch`；`docs` 目录下有锁 → 整个拒 |
| **"I/O 接受的指令类型注册 PI 的这些"** | `InstructionRegistry`；**改世界却声明不过锁 → 注册当场被拒** |
| **"user_id 先保留 developer"** | `DEFAULT_USER = "developer"` |
| **"时间戳我一般认为使用的是看到内容的时间"** | `Instruction.seen_at` 由上游给，**不是到达时刻** |
| **"同文件修改如果后来的先改了就需要回滚，然后裁决冲突"** | 乱序 → 两条都 `STALE`，都 pending |
| **"记录好像不用太在意"**（确认：记录也要带时间） | `Provenance.seen_at` / `user_id` |

---

## 模块

| 文件 | 做什么 | 不做什么 |
|---|---|---|
| [`types.py`](myagi/types.py) | `Instruction` / `Outcome` / `Workspace` / `Lock` / `Entry` / `Snapshot` | 无逻辑 |
| [`io_gate.py`](myagi/io_gate.py) | I/O 文件面：`FakeIoFile`（测试）/ `FileIoFile`（真实，JSON Lines） | 不判定、不区分来源 |
| [`metronome.py`](myagi/metronome.py) | 文件变了才推进；执行指令；校验锁 | **不碰磁盘** |
| [`record.py`](myagi/record.py) | 两段式历史 pending / verified | 不判定真伪 |
| [`judgment.py`](myagi/judgment.py) | 只有一个 `raise` | **规则未定，不实现** |
| [`sandbox.py`](myagi/sandbox.py) | **第二层边界**：三种模式，没有后端就拒绝 | **没有真正的强制后端** |
| [`runners.py`](myagi/runners.py) | **唯一真正执行外部程序的模块** | 默认不放行任何命令 |

---

## 怎么跑

```powershell
uv sync
uv run pytest -q     # 87 passed, 1 xfailed
uv run mypy          # Success: no issues found in 6 source files
uv run radon cc src -s -a   # 96 块全部 A，无 B 级
```

### 一个完整回路

```python
from myagi.io_gate import FileIoFile
from myagi.metronome import Metronome, VirtualText
from myagi.record import Record
from myagi.types import Lock, Workspace

ws = Workspace(name="demo", paths=("docs/",), locks=(Lock("docs/spec.md", "冻结的规格"),))
m = Metronome(io=FileIoFile("io.jsonl"), text=VirtualText(ws), record=Record())

m.tick()          # 建立基线
# 外部往 io.jsonl 追加一条指令……
t = m.tick()      # 文件变了 → 推进
print(t.outcomes) # 执行结果
```

I/O 文件是 **JSON Lines**：

```jsonl
{"kind":"meta","workspace":"demo"}
{"kind":"instruction","seq":1,"verb":"read","target":"docs/a.md","origin":"human","arg":{}}
{"kind":"outcome","instruction_seq":1,"verb":"read","conflict":"none","body":"read docs/a.md"}
```

---

## 三条能验证的约束

| 约束 | 怎么验证的 |
|---|---|
| 节拍器不碰磁盘 | `test_no_disk_in_core.py` **静态解析 AST**，禁 `pathlib`/`os`/`io`/`time`/`socket`/`subprocess` |
| 不歧视来源 | AST 检查"`If` 的条件里不许出现 `origin`"；另有运行时测试比对四种来源结果逐字段相同 |
| 工作空间冻结 | `docs/../etc/passwd` 规范化后逃出根 → 拒绝 |
| **无保护时不执行** | `test_sandbox.py` / `test_runners.py`：默认 `read-only` + 无后端 → `SandboxUnavailableError`，且用副作用文件证明**命令一次都没跑** |

> **注意第 4 条管到哪里为止**：`check_touch` 是**进程内围栏**，
> 与 DSH 的 `fs-sandbox` 同一层级，**它不是沙箱**（DSH 原话：
> "是可信代码中检查模型控制路径的策略，而非内核边界"）。
> 真正的边界只能在真正执行的那一步——`sandbox.enforce`。
> **本机没有强制后端，所以默认不放行任何命令。** 这不是保守，是诚实。

---

## 写代码时修正的三处

### 1. 锁的比对单位不一致（真 bug）

上一版 `Lock.content` 存**原文**，`check()` 却拿 `digest(新内容)` 去比——永远不相等，"写回原样"也被判冲突。现在明确 `Lock.content` 是原文，比对时两边都算指纹。

### 2. 路径判定靠巧合（真 bug）

e2e 里 `../etc/passwd` 被拒，**那是巧合**——它不以 `docs/` 开头。危险形态是 `docs/../etc/passwd`：原样比前缀会**通过**。现在先规范化再比；`..` 逃出根直接不认；反斜杠统一成斜杠（否则同一指令在 Windows 与 Linux 上判定不同）。

### 3. 一拍内两个快照（真 bug）

记录里存的是"执行指令时"的快照，`Tick` 返回的是"执行完、`read_seq` 已推进后"的快照。现在**一拍只有一个快照**，在动手之前就定下来。

### 4. 一处不是 bug 的行为

e2e 里 `tick()` 连续两次 `advanced=True`，看着像重复执行。追下去：第 N 拍**把结果写回了文件**，文件因此变了，所以第 N+1 拍确实该推进——**但没有新指令**。

这是监听语义的直接后果，不是错误。已锁成测试 `test_outcome_write_back_causes_one_more_tick_with_no_instructions`。

---

## 冲突裁决（唯一的人类决策点）

```
冲突 → PENDING → 前端确认 → 写一条 resolve 指令进 I/O 文件
                                │
                  ┌─────────────┴─────────────┐
                  ▼                           ▼
            rollback                      baseline
     回到冲突那拍之前的快照        把待确认写入按路径重放
     （同批的正常写入也撤销）      （历史作废不删除，链不断）
```

实测两条路径（`docs/ok.md` 正常写入 + `docs/spec.md` 撞锁）：

| | rollback | baseline |
|---|---|---|
| `ok.md`（正常写入） | **撤销** → `''` | 保留 |
| `spec.md`（冲突写入） | 保留原值 | **接受** → 新内容 |
| 冲突条目 | superseded | superseded |

---

## 还没有的

| 缺什么 | 为什么 |
|---|---|
| **`verify` 的判据** | "什么叫可指认的证据"未定；与 `authorize` 是同一问题的反面 |
| **`authorize` 的判据** | `module-interfaces.md` §11：无参照，最需要从零设计 |
| **前端** | 裁决指令的格式定了，但**没有人给它做界面**；现在是手写 JSON 行 |
| `concurrency`（读锁、两层 batch） | 判据 #10 #13 |
| `model` 面 | 需要真实 provider |
| `docs` 面 | 用户明说**文本系统不需要现在实现** |

---

## 证据强度

- **一手（用户 2026-10-25）**：tick 由 I/O 文件驱动、操作文本、虚拟机类比、外部只能写 I/O 文件、不歧视、工作空间冻结、冲突置 pending 不自动裁决
- **推导**：`InstructionVerb` 的四个动词；JSON Lines 格式；`VirtualText` 与 `FileIoFile` 的分层
- **须注意**：**动词集合会变**。用户说"下一步考虑操作文本"——现在只有 read/write/edit/list，
  每加一个动词就多一条需要判定"能不能做"的路径，不该预先扩容
