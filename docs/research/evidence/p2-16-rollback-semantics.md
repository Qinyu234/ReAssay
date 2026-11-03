# P2-16 回滚语义对照（验证 reverse 表）

检索日期：2026-11-03。来源：microservices.io 的 Saga 模式（Chris Richardson，一手）、SQLite "Atomic Commit In SQLite"（一手）、Git `git-revert` / `git-reset` 官方文档（一手）。

---

## 0. 结论（一句话）

**补偿动作保证"沿原路径逐步退回、历史全部保留"；恢复快照保证"状态严格等于某一时刻的完整快照、其后一切被丢弃"。我们选补偿，因为项目要求状态只追加不删、每个动作都有逆指令，且撤销本身必须留痕。**

两条保证的边界要说清，否则会误以为补偿等价于"回到过去"：

- 补偿**不能**保证"状态等于过去某一刻"：补偿步骤之间可能有并发动作插入，补偿自身也可能失败，最终状态取决于重新执行的历史。
- 快照**不能**保证"只撤销我的动作"：它会把快照之后所有人的动作一起丢掉。

---

## 1. 三种业界形状

### 1.1 Saga：补偿动作（我们选的）

定义（原文）：

> "A saga is a reliably coordinated sequence of local transactions. The coordination mechanism, which often uses asynchronous messaging, ensures that the saga finishes: either all steps complete successfully or, if a local transaction fails because it violates a business rule, the changes made by the completed steps are undone by compensating transactions."

两种协调方式：

- **Choreography**：每个本地事务发布领域事件，触发其他服务的本地事务。
- **Orchestration**：一个编排器告诉参与者执行哪些本地事务。

官方明确列出的两个缺陷，正是我们需要的"边界声明"：

> "**Lack of automatic rollback** - a developer must design compensating transactions that explicitly undo changes made earlier in a saga rather than relying on the automatic rollback feature of ACID transactions."
>
> "**Lack of isolation** (the 'I' in ACID) - the lack of isolation means that there's risk that the concurrent execution of multiple sagas and transactions can use data anomalies. consequently, a saga developer must typical use countermeasures, which are design techniques that implement isolation."

这两条直接对应我们的处境：逆指令由**我们编写**；撤销期间如果有别的动作插进来，最终状态需要靠"逆指令本身正确"来保证。

### 1.2 Undo log：物理恢复（对照项）

SQLite 的原子提交文档把机制写得很清楚：

> "SQLite first creates a separate rollback journal file and writes into the rollback journal the original content of the database pages that are to be altered. The idea behind the rollback journal is that it contains all information needed to restore the database back to its original state."

回滚时：

> "It then proceeds to read the original content of pages out of the rollback journal and write that content back to where it came from in the database file."

这是**状态恢复**：把页的原始内容写回去，结果是"这个事务从未发生"。它依赖三个前提，我们一个都没有：

1. 有独占/排他锁，回滚期间没有其他写；
2. 写的是**固定大小的页**，"原内容"有明确边界；
3. 日志是临时的，回滚完成后被删除，不进入历史。

我们的动作是对用户文件的语义修改，没有"页"的概念，也不打算删除历史。我们借鉴 undo log 的是"先记原样、再改"的顺序（P0-3 的 `before_root` 已经在做这件事），并把被撤销的历史保留下来。

### 1.3 Git：revert 与 reset 的分野

`git-revert` 文档：

> "Given one or more existing commits, revert the changes that the related patches introduce, and record some new commits that record them. This requires your working tree to be clean (no modifications from the HEAD commit)."
>
> "Note: git revert is used to record some new commits to reverse the effect of some earlier commits (often only a faulty one). If you want to throw away all uncommitted changes in your working directory, you should see git-reset[1], particularly the --hard option."

关键点：
- **revert 是补偿**：产生新提交，历史保留，撤销本身可审计。
- **reset 是状态回退**：移动分支指针，`--hard` 还会丢弃工作区改动。
- revert 要求工作树干净——因为补偿需要一个确定的起点；我们的逆指令也应当要求"目标路径自该动作以来未被外部修改"，否则拒绝并转人工。

这个对照几乎就是我们的判据：**revert 对应我们的逆序重放逆指令；reset 对应"恢复快照"**。

---

## 2. 我们的形状：补偿，而且是显式的补偿日志

```sql
reverse (
  reverse_id     TEXT PRIMARY KEY,
  action_id      TEXT NOT NULL,       -- 被撤销的动作
  inverse_of     TEXT,                -- 若这条逆指令本身又被撤销，指向它
  command_digest BLOB NOT NULL,       -- 逆指令的规范化摘要
  from_blob      BLOB,                -- [digest, start, end] 引用，见 P1-7
  state          TEXT NOT NULL,       -- pending | applied | failed | abandoned
  created_tick   INTEGER NOT NULL,
  applied_tick   INTEGER,
  failure_digest BLOB
);
```

回滚流程：

```
1. 选目标 action_id 区间
2. 按 seq 倒序取出对应 reverse 行
3. 逐条执行，每条：
   a. 检查前置条件（目标文件摘要 == 该动作的 after_digest）
   b. 幂等键 = reverse_id（P2-11）
   c. 执行，写一条新的 forward（action_kind = undo，inverse_of = 原 action_id）
   d. 状态 applied
4. 任一条失败 → 停止，剩余保持 pending，会话转"需人工介入"
```

第 3c 步是最重要的设计：**撤销也是一条动作，也进 forward 日志，也有自己的逆指令**。这让三件事自动成立：

- 审计能看到"先做了 A，后撤销了 A"；
- 撤销的撤销 = 再执行一次原动作（`inverse_of` 指回去即可，不需要第二个撤销栈）；
- 幂等键天然覆盖"重复点击撤销"。

### 2.1 前置条件检查（补偿的必要条件）

补偿本身可能破坏别人的修改。规则：

- 逆指令执行前，目标路径的当前摘要必须等于该动作的 `after_digest`。
- 不等 → **拒绝补偿**，状态 `abandoned`，转人工。绝不"强行覆盖"。
- 这条规则对应 git revert 的 "requires your working tree to be clean"。

### 2.2 失败中间态

Saga 的教训是"补偿可能失败"。我们的处理：

| 情形 | 处理 |
|---|---|
| 前置条件不满足 | `abandoned`，人工决定是覆盖还是保留 |
| 逆指令自身执行失败（权限、磁盘满） | 重试 N 次（P2-14 的退避），仍失败 → `failed`，人工 |
| 进程在补偿中途被杀 | 启动时扫描 `pending` 的 reverse 行，按 seq 倒序续做（幂等键防重复） |
| 补偿完成 | 写 `applied` + 对应 forward |

**不存在"补偿自动成功"的假设**。这是与 undo log 最大的差别：undo log 的回滚在引擎内部完成，失败即数据库损坏；我们的补偿是普通的动作，会失败，必须有人管。

---

## 3. 保证对照表

| 命题 | 补偿动作（我们的） | 恢复快照 |
|---|---|---|
| 撤销后状态等于某历史时刻 | **不保证**（取决于补偿是否全部成功、期间有无插入） | **保证**（等于快照时刻） |
| 只影响被撤销的动作 | **保证**（逐条逆指令，其他动作不动） | **不保证**（快照之后的全部丢弃） |
| 撤销过程可审计 | **保证**（撤销本身是 forward 记录） | **不保证**（快照切换通常只留一条元数据） |
| 撤销可再撤销 | **保证**（撤销的逆指令 = 原动作） | 不适用（快照切换没有"逆"的概念，除非保留旧快照） |
| 磁盘成本 | 与逆指令大小相关（P1-7 的 blob 引用让其恒定） | 与状态总量相关（全量快照） |
| 失败处理 | 显式失败、可重试、可转人工 | 引擎级原子，失败即损坏 |
| 依赖 | 每条逆指令正确 + 前置条件成立 | 快照完整 + 能独占恢复 |

---

## 4. 撤销的撤销：业界怎么处理

- **Git**：revert 一个 revert 提交，等于重新应用原改动。没有特殊机制，因为 revert 就是普通提交。
- **事件溯源**：常见做法是发一条"补偿事件"，投影把补偿当普通事件处理；"撤销补偿"就是再发一条反向事件。
- **Saga**：规范只要求"补偿事务撤销已完成步骤的效果"，没有定义"撤销补偿"；实现上把补偿实现成普通事务即可获得这层能力。
- **Undo log**：没有这个概念——回滚完成后日志即删除。

共同点：**把撤销实现成普通动作，撤销的撤销就自动成立。** 这与 P1-7 的结论一致（`inverse_of` 可推导 is_undo，不需要第二个栈）。

我们额外需要的一个字段是 `inverse_of`，用来回答"这条 undo 是在撤销哪一条"，否则审计里只能靠 `command_digest` 反推。

---

## 5. 快照仍然要有，但角色是灾难恢复

保留 `snapshot`（P0-3）不变，但它的用途明确为：

- 加速重放（从最近快照起步，避免从创世重放）；
- 灾难恢复（日志损坏、磁盘异常时回到一个已知自洽状态）；
- **不作为用户可见的"撤销"操作**。

这条边界很重要：如果把快照恢复暴露成"撤销"，用户会期望"只撤销我刚才那一步"，而快照会连带丢掉别人（或自己更早）的动作。

---

## 6. 不要抄什么

- **不要抄 2PC / 分布式事务**。Saga 文档开篇就是 "2PC is not an option"；我们连多参与者都没有，引入 prepare/commit 只会增加状态。
- **不要抄 ACID 的"自动回滚"假设**。Saga 明确缺少这个能力，我们的逆指令是手写的，必须有测试钉住（项目已有 `test_kernel_inverse.py`）。
- **不要抄 `git reset --hard` 当作撤销**。它是状态回退兼丢弃工作区，语义上更接近快照恢复，且不可审计。
- **不要抄"回滚即删除日志"**。undo log 删除日志是因为它服务于崩溃恢复；我们的日志是产品事实，删除等于销毁审计。
- **不要抄"补偿一定成功"**。任何把补偿写成 `try: undo() except: pass` 的实现都会留下不自洽状态。

---

## 7. 没有共识 / 需自定的部分

- **补偿失败后的终态**：Saga 各实现从"自动重试到成功"到"直接人工介入"都有，没有标准。我们选"有限重试 + 人工"，因为本地工具的动作失败通常需要人判断（文件被占用、权限不足）。
- **是否允许跨动作批量撤销**：git 支持多 commit revert，但那是逐个应用补丁。我们建议**限制为连续区间的逆序撤销**，非连续撤销容易破坏前置条件。
- **隔离（isolation）的补偿措施**：Saga 文档说要"design techniques that implement isolation"，但没有给具体清单。我们目前靠"前置条件检查 + 摘要比对"提供乐观隔离，没有真正的锁；并发场景下的正确性需要额外测试。
- **快照与补偿的切换点**：什么情况下放弃补偿、直接恢复快照？没有规则。建议：补偿链长度超过阈值（如 100 条）或连续失败 3 条时，提示用户"改用快照恢复"，由人决定。

---

## 8. 一手来源

| 来源 | 关键内容 | 链接 |
|---|---|---|
| microservices.io · Saga pattern（Chris Richardson） | "A saga is a reliably coordinated sequence of local transactions... undone by compensating transactions"；Choreography / Orchestration 两种协调；"Lack of automatic rollback"；"Lack of isolation" | https://microservices.io/patterns/data/saga.html |
| SQLite · Atomic Commit In SQLite | "writes into the rollback journal the original content of the database pages that are to be altered"；"contains all information needed to restore the database back to its original state"；回滚 = 读回原始页内容并写回 | https://www.sqlite.org/atomiccommit.html |
| Git · git-revert | "revert the changes that the related patches introduce, and record some new commits that record them"；"requires your working tree to be clean"；与 `git reset --hard` 的分工说明 | https://git-scm.com/docs/git-revert |
| Git · git-reset | reset 更新 index / 移动 HEAD，`--hard` 丢弃工作区改动；与 revert 的语义差异 | https://git-scm.com/docs/git-reset |

---

## 9. 判据自检

brief 要求：一句话说清"补偿动作"与"恢复快照"各自保证什么，以及我们为什么选前者。

- 一句话：§0 —— 补偿保证"沿路径退回且历史保留"，快照保证"等于某时刻且其后丢弃"。
- 为什么选补偿：§0 的三条理由（只追加不删、每动作有逆指令、撤销需留痕），以及 §3 对照表中"只影响被撤销的动作"与"撤销可审计"两行。
- 业界对照：§1 的 Saga / undo log / Git 三种形状，各自原文。
- 我们的落地：§2 的 reverse 表 + 回滚流程 + 前置条件 + 失败中间态，§4 的"撤销的撤销"。
- 明确边界：§5 说明快照仍保留但角色是灾难恢复；§6 五条"不要抄"。
- 诚实标注无共识项：§7 四条，尤其是"补偿失败的终态"与"隔离措施"。
