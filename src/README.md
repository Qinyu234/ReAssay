# `src/` — 代码

**版本：** 0.10（2026-10-29 新增 /preview 骨架与工作区时间线）
**状态：** 两套并存：`reassay/` 是 v0.2 原型（节拍器 + I/O 文件 + 两段式记录，411 个测试）；`reassay/kernel/` 是实现 02 纵向切片与 04 步骤 1–6、8–10 的 v1 内核（287 个测试，285 passed、2 skipped）。全仓 698 个测试（696 passed、2 skipped）。
**上游：** [docs/02-architecture.md](../docs/02-architecture.md)、[docs/03-kernel.md](../docs/03-kernel.md)、[docs/04-design.md](../docs/04-design.md)

> `reassay/` 的旧模块保留为原型，**不被 kernel 复用**，也暂不迁移。
> kernel 仍留白：授权策略内容、语义核验、评分、bootstrap、executor/workflow、stdio 第二传输、安装包与 Python 打包。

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

## kernel v1（02 纵向切片 + 04 步骤 1–6、8–10）

`reassay/kernel/` 是 02 §7 第 1、2 步的实现：**输入 → 授权 → 受控读写 → 记录 → 独立核验**。
内核默认只操作内存、不碰磁盘、不启动进程、不调用模型；需要落盘时显式用 `persist.py`。

| 文件 | 落什么 | 明确不做什么 |
|---|---|---|
| `trace.py` | W3C `traceparent` | 采样、导出 |
| `objects.py` | git blob 寻址 + 内存对象库 | packfile、tree/commit |
| `state.py` | 版本化快照、CAS 写入、读钉版本、快照 diff | 落盘、事件监听、time travel |
| `grants.py` | 能力登记（含逆元）、显式 grant、默认拒绝 | **授权策略**（谁发 grant） |
| `policy.py` | naive Grant 判定引擎：permit/forbid、默认 deny、模板链接 | 完整 Cedar、策略内容 |
| `budget.py` | 报价、预留、结算 | 供应商 usage API |
| `actions.py` | pending / succeeded / failed | 持久化、重试调度 |
| `facts.py` | 追加式哈希链事实 | 分布式共识 |
| `evidence.py` | 证据独立性 + 结构核验 | **语义核验**（目标是否达成） |
| `contracts.py` | Goal/Eval/Policy/IntentConfig、H4 钉住 | 评分、bootstrap |
| `session.py` | 统一请求 → 授权 → 执行 → 记账；race 返回 typed feedback | 两层批、超时、语义冲突仲裁 |
| `persist.py` | git loose object、快照链、事实文件、动作台账 | 崩溃事务、重启后的自动对账 |
| `ledger_pg.py` | PostgreSQL 三本台账、分区、租约、`SKIP LOCKED` 取件、快照索引镜像 | PG 服务部署、连接池、分区自动维护 |
| `git_history.py` | 快照 → git tree/commit；worktree fork；索引从 commit trailer 重建 | `--at-op`、分歧操作 |
| `time_travel.py` | 指认 → commit → fork → 撤销当前快照的最小编排 | 重算、补偿执行、冲突仲裁 |
| `replay.py` | 原始 wire 记录/回放 + exact/decision/tool 三粒度 | 真实 provider 接入、重算 |
| `attestation.py` | DSSE 信封 + in-toto Statement + SLSA 字段语义 | 签名、时间戳、布局验证 |
| `bundle.py` | 证据 bundle 整批摘要 + 注入式签名 seam | sigstore、RFC3161、布局验证 |
| `monitor.py` | RDCW 在线事件 + USN 查询/解析（Windows） | 读守卫、工作集范围、拦截 |
| `query.py` | DuckDB 只读对账（facts/actions/snapshots） | 写入、自动同步、冷归档调度 |
| `refs.py` | ReFS block cloning 受控原语 | NTFS 上的普通复制、无卷时的降级 |
| `timeline.py` | 只读时间线：历史、diff、pending、事实 | 写入、判定 |
| `interface.py` | L6 契约：`Instruction` 编解码、`Gateway`、`ViewState`、task/execution 记录 | 多客户端并发、任务收件箱模型 |
| `render.py` | 纯渲染：显示宽度、帧布局、CJK 截断 | 键盘、颜色、终端 I/O |
| `tui.py` | 最小 TUI：历史/差异/事实/待办 + `:write`/`:read`/`:diff`/`:checkpoint`/`:retry` | 多窗口、任务管理、持久前端状态 |
| `server.py` | 本地 HTTP：token / Host / Origin 校验，`dispatch` 与 socket 分离，SPA 静态文件、task/execution/fork 路由 | REST 资源树、WebSocket、TLS、多用户 |
| `appcontainer.py` | 步骤 7 的 AppContainer 门（`probe` / `AppContainerSandbox`） | 正向边界（Medium+ 通过；Low IL 拒绝并提示） |
| `cli.py` | 只读检查 CLI | 多客户端并发、任务收件箱 |

```python
from reassay.kernel import Grant, Kernel, VersionedWorkspace

ws = VersionedWorkspace(paths=("docs/",))
k = Kernel(ws)
k.issue_grant(Grant(
    grant_id="g1", subject="alice", capability="write", version=1,
    paths=("docs/",), issued_by="human:alice",
    issued_at=0.0, expires_at=1000.0,
))
k.write(subject="alice", target="docs/a.md", data=b"hi",
        base_snapshot=ws.current.snapshot_id, expected_blob=None)
```

详细语义与留白见 [docs/03-kernel.md](../docs/03-kernel.md)。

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
| [`types.py`](reassay/types.py) | `Instruction` / `Outcome` / `Workspace` / `Lock` / `Entry` / `Snapshot` | 无逻辑 |
| [`io_gate.py`](reassay/io_gate.py) | I/O 文件面：`FakeIoFile`（测试）/ `FileIoFile`（真实，JSON Lines） | 不判定、不区分来源 |
| [`metronome.py`](reassay/metronome.py) | 文件变了才推进；执行指令；校验锁 | **不碰磁盘** |
| [`record.py`](reassay/record.py) | 两段式历史 pending / verified | 不判定真伪 |
| [`judgment.py`](reassay/judgment.py) | 只有一个 `raise` | **规则未定，不实现** |
| [`sandbox.py`](reassay/sandbox.py) | **第二层边界**：三种模式，没有后端就拒绝 | **没有真正的强制后端** |
| [`runners.py`](reassay/runners.py) | **唯一真正执行外部程序的模块** | 默认不放行任何命令 |

---

## 怎么跑

```powershell
uv sync
uv run pytest -q     # 698 tests：696 passed、2 skipped（带 PG 真库）
uv run mypy          # Success: no issues found in 39 source files
uv run radon cc src -s -a   # 全部 A / B；平均 A
```

PostgreSQL 集成测试需要真实数据库；没有 DSN 时显式跳过：

```powershell
$env:REASSAY_TEST_PG_DSN = "postgresql://postgres@127.0.0.1:5432/postgres"
uv run pytest tests/test_kernel_pg.py -q
```

### 一个完整回路

```python
from reassay.io_gate import FileIoFile
from reassay.metronome import Metronome, VirtualText
from reassay.record import Record
from reassay.types import Lock, Workspace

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

> kernel v1 的留白另见 [docs/03-kernel.md](../docs/03-kernel.md) §6。下表是原型 `reassay/` 的缺口。

| 缺什么 | 为什么 |
|---|---|
| **`verify` 的判据** | "什么叫可指认的证据"未定；与 `authorize` 是同一问题的反面 |
| **`authorize` 的判据** | [01 §6.3](../docs/01-requirements.md) 未定；`judgment.py` 只拒绝，不提供占位判断 |
| **前端** | 真实工作台（`web/`）已接；裁决指令的可视化流程仍未做，冲突仍靠记录与后续指令处理 |
| `concurrency`（读锁、两层 batch） | 判据 #10 #13 |
| `model` 面 | 需要真实 provider |
| `docs` 面 | 用户明说**文本系统不需要现在实现** |

---

## 证据强度

- **一手（用户 2026-10-25）**：tick 由 I/O 文件驱动、操作文本、虚拟机类比、外部只能写 I/O 文件、不歧视、工作空间冻结、冲突置 pending 不自动裁决
- **推导**：`InstructionVerb` 的四个动词；JSON Lines 格式；`VirtualText` 与 `FileIoFile` 的分层
- **须注意**：**动词集合会变**。用户说"下一步考虑操作文本"——现在只有 read/write/edit/list，
  每加一个动词就多一条需要判定"能不能做"的路径，不该预先扩容
