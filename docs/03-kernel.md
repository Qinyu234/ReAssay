# Kernel v0：一条可运行的纵向切片

**更新：** 2026-10-27
**状态：** 实现设计（候选）。判据仍只在 [01-requirements.md](01-requirements.md)；层级仍以 [02-architecture.md](02-architecture.md) 为准。
**目的：** 把 02 §7 的生长顺序第 1、2 步落成代码：先钉住语义，再跑通
`输入 → 授权 → 受控读写 → 记录 → 独立核验`。**没有设计的地方留白，不补默认值。**

**实现状态（2026-10-27）：** `src/myagi/kernel/` 可导入；kernel 测试 160 个通过；
全仓 571 个测试通过；`mypy` 在 23 个源文件上无错误。具体命令见 §7。

---

## 1. 范围

这一版只做 02 的 L1/L3/L4/L5/L6 各取一小块。**内核本身在内存中运行；
持久化是显式选择**（`persist.py`），开关不在内核里偷偷打开。

| 层 | 这一版落什么 | 不落什么 |
|---|---|---|
| L1 工作契约 | `Goal` / `EvalCriterion` / `Policy` / `IntentConfig` 作为**数据**；Goal-Eval 覆盖检查；H4 的评价契约钉住 | 评分流程、自动评审、bootstrap 生成 |
| L3 控制协调 | 动作三态 `PENDING / SUCCEEDED / FAILED`；同 id 幂等；取消后仍是 pending；预算预留/结算 | 两层批、超时、并发调度 |
| L4 能力与效应 | 能力登记（含逆元声明）、显式 `Grant`、默认拒绝、路径/有效期/预算/快照校验 | 授权策略（谁在什么条件下发 grant）、OS 强制后端 |
| L5 状态与证据 | git blob 寻址、不可变对象库、版本化快照、CAS 写入、快照 diff、追加式事实链、执行事实与核验事实分开；git 兼容的 loose object、快照链与事实文件 | 被动监控、time travel 执行语义、崩溃事务 |
| L6 交互接入 | 统一请求信封（来源、能力、目标、trace、所依据快照） | TUI、web、session 管理界面 |

旧的 `metronome` / `record` / `io_gate` 保留为上一版原型，**不被新内核复用**。
新内核在 `src/myagi/kernel/`，两条路径暂不互通；迁移是后续独立任务。

---

## 2. 机制来源（按 01 §6.7 / 02 §8）

只采用**协议与语义**，不引入运行时依赖。每一条都写明抄了什么、砍了什么。

| 需求 | 采用的开源机制 | 处置 | 抄了什么 | 没抄什么 |
|---|---|---|---|---|
| 因果标识 | W3C Trace Context（`traceparent`） | 照搬格式 | `00-<32hex>-<16hex>-<2hex>`、全零非法 | 采样、tracestate、导出器 |
| 不可变寻址 | git object model（blob 哈希） | 照搬寻址 | `sha1("blob <len>\0" + data)`、内容即 id | packfile、tree/commit、工作区 |
| 快照与替换 | git 的不可变对象 + CAS | 参考 | 旧值不符即 `superseded`，不原地覆盖 | 分支、合并、垃圾回收 |
| 动作三态 | durable execution 的 activity 状态机（Temporal 等） | 参考语义 | pending 可查询、终态不可回退、取消留 pending | 持久化引擎、重试调度 |
| 成本核算 | 供应商报价 + 预算台账 | 参考接口 | 先报价后提交、超限显式失败、结算记录 | usage API、OTel 导出 |
| 能力声明 | MCP manifest / driver manifest | 参考 | 稳定名字 + 版本 + 范围 + 逆元声明；注册期静态校验 | 传输协议、工具发现 |
| 事实链 | append-only log + 哈希链 | 参考 | 单序、可重放、改一条即断链 | 分布式共识 |

---

## 3. 语义决定

这些是本实现**自己定下**的、02 没有逐字写出的细节。都是实现决定，不是需求。

1. **授权是数据，不是推断。** `Grant` 由调用方显式构造；没有 grant 就是拒绝。
   `GrantLedger` 不提供"根据目标/来源自动发 grant"的入口。**谁有权发 grant 仍未定**。
2. **快照是读与写的共同前提。** 读返回 `snapshot_id`；写必须带 `expected_blob`
   （`None` 表示"应当不存在"）。当前内容不符 → `Superseded`，不覆盖、不合并。
3. **事实分三类落链**：`OBSERVATION`（看到什么）、`EXECUTION`（做了什么）、
   `VERIFICATION`（独立证据核验了什么）。`EXECUTION` 永远不写成"成功"。
4. **核验只做结构核验。** `ArtifactVerifier` 只能证明"产物字节与证据里的哈希一致"；
   "这个产物是否达成 Goal"没有判定规则，返回 `SEMANTIC_UNRESOLVED`。
5. **预算以整数微单位计。** 报价是上限；结算超过报价是报价违约，显式失败并记账。
6. **取消不收敛。** `cancel` 只把原因写进 pending 记录；动作不会因此变成失败。
7. **路径规范化不碰盘。** 反斜杠统一、`..` 逃出根即拒绝；工作区前缀在规范化后比较。

---

## 4. 模块

```text
src/myagi/kernel/
├── trace.py      W3C traceparent
├── objects.py    git blob 哈希 + 内存对象库
├── state.py      版本化工作区、快照、CAS 写入
├── grants.py     能力登记、Grant、默认拒绝
├── budget.py     报价、预留、结算
├── actions.py    pending / succeeded / failed 状态机
├── facts.py      追加式、哈希链事实
├── evidence.py   证据独立性 + 结构核验（语义核验留白）
├── contracts.py  Goal / Eval / Policy / IntentConfig / H4
├── session.py    统一请求 → 授权 → 执行 → 记账
├── persist.py    git loose object / 快照链 / 事实文件 / 动作台账
├── timeline.py   只读时间线（快照 + 动作 + 事实）
└── cli.py        只读检查 CLI（`python -m myagi.kernel.cli`）
```

依赖方向：`session` 依赖其余模块；`persist` 依赖 `objects`/`state`/`facts`/`session`；
`timeline` 依赖 `persist`/`state`/`actions`/`facts`；`cli` 依赖 `timeline`；
`evidence` 依赖 `facts` 与 `objects`；其余模块互不依赖（`trace`/`objects` 是叶子）。

### 4.1 持久化（`persist.py`）

只做"重启后还能指认同一段历史"，不做并发与崩溃事务：

| 类 | 落盘形态 | 加载时校验 |
|---|---|---|
| `LooseObjectStore` | git loose object：`objects/ab/cdef…`，zlib，`blob <len>\0` 头 | 解压、头、长度、重算哈希 |
| `SnapshotLog` | 每条快照一行 JSONL | 序号从 0 连续、父链、重算 snapshot id |
| `PersistentFactLog` | 每条事实一行 JSONL，追加后 fsync | 重放并验哈希链 |
| `PersistentActionJournal` | 每次动作状态转移一行 JSONL | 重放、不可变字段一致、终态不可改写 |

`open_kernel(...)` 是组合入口，返回 `(kernel, snapshot_log)`。**写成功后要显式
`snapshot_log.append(kernel.snapshot)`**——这一版不把快照追加藏进 Kernel，
因为"状态落盘"和"事实落盘"还不是一个原子操作。动作台账通过
`actions_path=` 接入，pending 重启后仍可查询。

`LooseObjectStore.at_git_dir(<repo>/.git)` 的对象可被 `git cat-file -p` 直接读出，
测试 `test_kernel_persist.py::test_loose_store_is_git_compatible` 用 git CLI 核对过。

**边界：** 崩溃可能留下"快照已写、事实未写"或反之；pending 动作会留下来，
但**重启后的对账/收敛还没有实现**。这是下一层的恢复问题，不在 v0 里假装解决。

### 4.2 只读时间线与 CLI（`timeline.py` / `cli.py`）

`Timeline.open(state_dir=..., paths=...)` 只读加载状态目录，提供
`history()` / `diff()` / `latest_diff()` / `pending()` / `recent_facts()` / `summary()`。
它**不创建文件、不追加、不修改**；空目录只会得到内存里的空基线。

```powershell
python -m myagi.kernel.cli --state .myagi --paths docs status
python -m myagi.kernel.cli --state .myagi --paths docs history
python -m myagi.kernel.cli --state .myagi --paths docs diff <before> <after>
python -m myagi.kernel.cli --state .myagi --paths docs pending
```

这不是 TUI，也不是最终交互面。它只是让"现在在哪、历史是什么、谁还没收敛"
在终端里可读；TUI 的形态仍按 01 §6.6 留白。

---

## 5. 对判据的落点

| 判据 | 代码位置 | 测试 |
|---|---|---|
| H1 提案不是事实 | `facts.record_execution` 与 `facts.record_verification` 分开；`evidence` 只返回结构结论 | `test_kernel_evidence.py` |
| H2 目标不是授权 | `grants.GrantLedger.authorize` 默认拒绝；`contracts.IntentConfig` 明确"确认不是授权" | `test_kernel_grants.py` |
| H3 做了不是做对了 | `actions.ActionState` 终态 + `VERIFICATION` 独立事实 | `test_kernel_actions.py`、`test_kernel_session.py` |
| H4 优化不能改判据 | `contracts.EvaluationContract.pin` + `OptimizationRun` 拒改 | `test_kernel_contracts.py` |
| X-3 全量寻址 | `objects` 的 blob id；`facts.Fact.previous` 链 | `test_kernel_objects.py`、`test_kernel_facts.py` |
| X-5 指认快照 | `state.ReadResult.snapshot_id`；写请求必须带 `expected_blob` | `test_kernel_state.py` |
| X-6 不静默替换 | `state.VersionedWorkspace.write` 抛 `Superseded` | `test_kernel_state.py` |
| X-2/X-11 差异只读 | `state.diff` 只描述 added/modified/removed，不改历史 | `test_kernel_state.py` |
| X-11 读版本 | 读可钉住任意历史快照；写拒绝过期快照 | `test_kernel_state.py` |
| X-12 成本先核算 | `budget.reserve` 必须带 `Quote`；无报价/超限显式失败 | `test_kernel_budget.py` |
| X-3/X-11 持久历史 | `persist` 的快照链与事实链可重启恢复，历史快照仍可读 | `test_kernel_persist.py` |
| 只读检查 | `timeline`/`cli` 不创建、不追加、不修改状态目录 | `test_kernel_timeline.py`、`test_kernel_cli.py` |
| R-3.2 结构性判定点 | `actions` 与 `evidence` 的类型边界，可被 mutation 杀掉 | 全部 kernel 测试 |

---

## 6. 留白（明确不实现）

| 留白 | 卡在 | 现在的行为 |
|---|---|---|
| 授权策略：谁、在什么条件下发 grant | 01 §6.3 未定；需能负责的人 | `GrantLedger` 只校验已发出的 grant，不产生 grant |
| 语义核验：产物是否达成 Goal/Eval | 01 §2.3、§6.5；评测基础设施未就绪 | `VerificationStatus.SEMANTIC_UNRESOLVED` |
| Eval 评分与 Policy 比较 | 01 §8.1、§8.2 | 只有数据结构与覆盖检查 |
| Bootstrap / IntentConfig 生成 | 01 §6.4、§8.5 | 只有 `IntentConfig` 数据与确认状态 |
| time travel 的继续/重放语义 | 01 §8.9 | 只能按快照只读，不能从历史继续 |
| OS 强制边界 | 01 §6.2 已确认归 OS 层 | 内核只做进程内策略；`sandbox.py` 仍独立 |
| 两层批、超时、并发仲裁 | 01 §6.1 未定 | 单线程、同步调用 |
| 快照与事实的崩溃原子性 | 需要事务/对账设计 | 两写顺序执行；崩溃可能只落一边 |
| pending 动作的重启对账 | 已有落盘，尚无收敛规则 | 重启后 pending 可查，但不会自动判定成功/失败 |
| TUI / web | 01 §2.7、§6.6 | 无 |

---

## 7. 怎么跑

```powershell
.\.venv\Scripts\python.exe -m pytest tests -k kernel -q
.\.venv\Scripts\python.exe -m pytest -q
.\.venv\Scripts\python.exe -m mypy
```

没有新增第三方依赖；`pyproject.toml` 不变。
