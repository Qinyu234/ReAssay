# `src/` — 代码

**版本：** 0.12（2026-10-30 十个前缀落地 + 三类权限占位）
**状态：** `reassay/kernel/` 是**唯一**的实现：37 个文件、11,615 行、484 个测试（473 passed、11 skipped）。
**上游：** [docs/02-architecture.md](../docs/02-architecture.md)、[docs/03-kernel.md](../docs/03-kernel.md)、[docs/04-design.md](../docs/04-design.md)、[docs/06-interface.md](../docs/06-interface.md)

> 2026-10-26 的上一版原型（`metronome` / `record` / `io_gate` / `types` / `runners` / `sandbox` / `judgment`）
> 已删。现在没有"两套"，见 [05 §4.13](../docs/05-module-map.md)。
> kernel 仍留白：授权策略内容、语义核验、评分、bootstrap、执行能力、stdio 第二传输、安装包与 Python 打包。

---

## 一句话

**前端把动作写成一行指令文本，后端接住它：解析 → 翻译 → 钉基线 → 授权 → 执行 → 记账。**

2026-10-30 之前这里写的是"一台节拍器加一本账"——那是原型的话。现在的边界是
[06-interface.md](../docs/06-interface.md) 定义的两个接口：`write docs/a.md "hi"` 进去，
一条执行记录出来，**每一步都能按那行文本 + 它的基线快照复原**。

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
| `command.py` | 指令文本：解析（前缀文法）/ 写回 / `@名字=值` 元数据 | 授权、执行、读盘 |
| `tools/` | **注册表目录**：`fixed/` + `append/`，一个前缀一个文件；写工具**自带 `inverse()`**（逆元是一条命令文本），注册期强制"改世界必须有逆元" | 授权判定（那是 `grants.py`） |
| `commands.py` | **forward / reverse 两张表**：指令原文与执行时构造的逆指令，同 `action_id`；落盘 `forward.jsonl` / `reverse.jsonl` | 重放（只记账，不执行撤销） |
| `rollback.py` | **回滚引擎**：逆序重放 reverse 表，每条逆指令走同一个 `accept()`（授权照判） | 特权通道（它没有）、差异合并 |
| `editing.py` | 三种改法（string replace / insert line / line offset）+ CRLF→LF 归一 | 读盘、写盘、判定 |
| `paths.py` | **目录投影**：`list_dir` / `stat_path` 的纯函数；目录不是快照条目 | 授权、机密判定 |
| `replay.py` | **最小重放指令**：把一次改变压成能重做它的最短指令（可能多条） | 执行、授权（只算指令，不动世界） |
| `tick.py` | 心跳：两次一组（起跳定基线 / 落地推读点） | 谁来推拍（没有调度器） |
| `rows.py` | `ViewState` 与各行的形状、到线上 JSON 的编码 | 判定、网络 |
| `api.py` | 路由表 `dispatch(method, target, body) → Response` | socket、鉴权 |
| `serve.py` | 命令行入口（`python -m reassay.kernel.server` 转给它） | 路由、传输 |
| `objects.py` | git blob 寻址 + 内存对象库 | packfile、tree/commit |
| `state.py` | 版本化快照、CAS 写入、读钉版本、快照 diff、删 / 改名原语 | 落盘、事件监听、time travel、**授权**（原语不判 grant） |
| `grants.py` | 能力登记（含逆元）、显式 grant、默认拒绝 | **授权策略**（谁发 grant） |
| `permissions.py` | 读 / 写 / 执行三类各一个策略类 | **判据内容**（读/写判据已接进 `submit`；执行类没有工具，`run_exec` 不做） |
| `budget.py` | 报价、预留、结算 | 供应商 usage API |
| `actions.py` | pending / succeeded / failed | 持久化、重试调度 |
| `facts.py` | 追加式哈希链事实 | 分布式共识 |
| `evidence.py` | 证据独立性 + 结构核验 | **语义核验**（目标是否达成） |
| `session.py` | 统一请求 → 授权 → 执行 → 记账；race 返回 typed feedback | 两层批、超时、语义冲突仲裁 |
| `persist.py` | git loose object、快照链、事实文件、动作台账 | 崩溃事务、重启后的自动对账 |
| `ledger_pg.py` | PostgreSQL 三本台账、分区、租约、`SKIP LOCKED` 取件、快照索引镜像 | PG 服务部署、连接池、分区自动维护 |
| `git_history.py` | 快照 → git tree/commit；worktree fork；索引从 commit trailer 重建 | `--at-op`、分歧操作 |
| `time_travel.py` | 指认 → commit → fork → 撤销当前快照的最小编排 | 重算、补偿执行、冲突仲裁 |
| `attestation.py` | DSSE 信封 + in-toto Statement + SLSA 字段语义 | 签名、时间戳、布局验证 |
| `bundle.py` | 证据 bundle 整批摘要 + 注入式签名 seam | sigstore、RFC3161、布局验证 |
| `monitor.py` | RDCW 在线事件 + USN 查询/解析（Windows） | 读守卫、工作集范围、拦截 |
| `refs.py` | ReFS block cloning 受控原语 | NTFS 上的普通复制、无卷时的降级 |
| `timeline.py` | 只读时间线：历史、diff、pending、事实 | 写入、判定 |
| `interface.py` | L6 装配：`Instruction` 编解码 + `Gateway`（`accept` 五步、心跳、fork、checkpoint） | 多客户端并发、任务收件箱模型（行与 `ViewState` 在 `rows.py`） |
| `render.py` | 纯渲染：显示宽度、帧布局、CJK 截断 | 键盘、颜色、终端 I/O |
| `tui.py` | 最小 TUI：历史/差异/事实/待办 + `:write`/`:read`/`:diff`/`:checkpoint`/`:retry` | 多窗口、任务管理、持久前端状态 |
| `server.py` | 传输壳：token / Host / Origin 校验、慢客户端、SPA 静态文件、`server.json` | REST 资源树、WebSocket、TLS、多用户（路由在 `api.py`） |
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


## 上一版原型：**已删除**（2026-10-30）

`metronome` / `record` / `io_gate` / `types` / `runners` / `sandbox` / `judgment` 七个文件
连同约 4,164 行测试一起删掉了（提交 `fd0cfa9`）。它们是 2026-10-26 的上一版内核，
01 写明"不被新内核复用"；唯一有独有能力的是 tick 语义，已经搬进 `kernel/tick.py`。
`EvidenceRuleMissing` 搬进了 `kernel/evidence.py`。理由与墓碑见
[05 §4.13](../docs/05-module-map.md)。


## 怎么跑

```powershell
uv sync
uv run pytest -q     # 484 tests：473 passed、11 skipped
uv run mypy          # Success: no issues found in 37 source files
```

11 个 skipped 是条件性跳过：10 个 PostgreSQL 台账测试（没有 DSN）、1 个 ReFS 正向测试（本机没有卷）。
真库要一条 DSN：

```powershell
$env:REASSAY_TEST_PG_DSN = "postgresql://postgres@127.0.0.1:5432/postgres"
uv run pytest tests/test_kernel_pg.py -q
```

### 一个完整回路（指令文本进，执行记录出）

```python
from reassay.kernel import Gateway, Grant, Source

gateway = Gateway.open(state_dir=".reassay", paths=("docs/",))
gateway.kernel.issue_grant(Grant(
    grant_id="g1", subject="alice", capability="write", version=1,
    paths=("docs/",), issued_by="human:alice",
    issued_at=0.0, expires_at=1e12,
))

gateway.liftoff()                                     # 起跳：把当前快照定成这一拍的基线
result = gateway.accept(                              # **唯一入口**：一段指令文本
    'write docs/a.md "hi"', user_id="alice", source=Source.HUMAN,
)
print(result.status, result.snapshot)                 # ok <snapshot>
gateway.land()                                        # 落地：read_seq 从这里才前进
```

线上形态只有一对字段：`{ "user_id": "alice", "command": "write docs/a.md \"hi\"" }`
（`POST /v1/commands`）。审计记录里存的是**那行文本本身**，复原一条指令 = 它的文本 + 它的基线快照。
文法、五个步骤与十个前缀见 [06-interface.md](../docs/06-interface.md)。

---

## 三条能验证的约束

| 约束 | 怎么验证的 |
|---|---|
| 拆开的层不许粘回去 | `test_module_boundaries.py` **静态解析 AST**：`api` 不碰 socket、`server` 没有 `main`、`rows` 不认识 `Gateway`、`command` 只依赖标准库、`panel.ts` 不 import `api.ts` |
| 界面不持有权威状态 | `ViewState` 每次从 Kernel/Timeline 重读；TUI 不写状态目录（`test_kernel_interface`） |
| 每一步能复原 | `tasks.jsonl` 存原始指令文本 + 快照；重放是同一入口再送一次（`test_kernel_session`、`test_kernel_tick`） |

---

## 证据强度

- **一手（用户 2026-10-25 / 10-30）**：tick 由 I/O 变更或到点驱动；指令文本是接口；心跳两次一组、每次看起跳；`edit` 三种形态（唯一匹配 / 插行 / 改行）；大内容只带引用（`@from`，**目前只认工作区路径**）；**权限只有读 / 写 / 执行，三类各一个模块（现在是 stub）**；`run_exec` **不实际存在**，是他个人的分类。
- **推导**：`@名字=值` 元数据的键；`rows.py` 的拆分；`api` / `server` / `serve` 的切法；**目录是投影而不是条目**（用户没说过，是从"快照只存路径 → blob"推出来的，代价写在 06 §3.6.1）。
- **须注意**：**十一个前缀真能跑，执行类一个都没有。** `run_exec` 不是"还没写"（用户明说它不算数），
  执行那一格是**空的**；`@from` 的 `blob:` 与字面段也明确不做。
  `permissions.py` 是**占位**，恒放行且没有任何调用点——别把它当成"权限已经做了"。
