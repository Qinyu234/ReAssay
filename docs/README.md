# Reassay 文档

**更新：** 2026-11-03

> **规则**：活文件在 `docs/`；`archive/` 只放历史，**不再修改**。
>
> **关于 skill**：**不要随意创造自己的 skill**（模型是 harness 产物，默认 tools 才关键）。这不是禁止，是要求克制。
> 已装载的协作 skill 在 [`.dsh/skills/`](../.dsh/skills/README.md)。

---

## 现在的状态

2026-11-05（续）：**定位钉到 CIEL，统计口径换成抄成熟实现。**

人类两句定调：「**我的架构准确来说就是 CIEL 的 Checkpointed Paired
Intervention，这个基本就是我要做的东西了。**」「**这种微服务架构……基本
都是有人做过的，所以抄代码然后按照我的思路改就好了。**」

两份新的权威文件：

- [`00-product.md`](00-product.md) **§0**：CIEL 的概念 ↔ 本仓库代码的逐条对照
  （checkpoint ↔ 快照 id、factual workflow ↔ baseline 臂、paired
  intervention ↔ 变体臂、$w_{t,\omega}$ ↔ `Pair.reliability`）。同时写明
  **三件不肯让步的事**：配对必须真的成对、不可复现要让 $w$ 掉下去、
  "哪个更好"不出自这个运行时。
- [`09-eval-contract.md`](09-eval-contract.md)：**统计口径的权威**，逐条写明
  抄自哪个实现、抄什么。

**统计层**（`experiments.py`）现在给的是**配对记录**，不是"结论"：

| 落点 | 内容 |
|---|---|
| `replicates=k` | 同一份输入跑 k 次；**基线也跑 k 次**（配对要求成对） |
| `Sample` / `Summary` | 每次的统计量 + **内容指纹**；k 次的分布（min/median/max/stdev/CI） |
| `Pair` | `checkpoint` + 逐指标配对效应 + $w$ + 三态门控 |
| `Gate` | **`PASS` / `UNDERPOWERED` / `ERROR`**（抄 `abproof`） |
| `_two_sided_p` + `_benjamini_hochberg` | 配对 t 检验 + **FDR 校正**（抄 `agentic-trader`） |
| `replicability` | k 次**按内容**判同异，不按统计量判 |

`Gate` 的纪律是这一层的全部意义：**`UNDERPOWERED` 绝不升格成 `PASS`**；
而 `ERROR`（某条臂 k 次自己对不上）**不许降级成 `UNDERPOWERED`**——那会让
"实验坏了"看起来像"样本不够"。途中测试抓到两个真 bug：`cutoff=-1` 时
`usable[:-1]` 把"一个都不显著"读成"几乎全部显著"；以及 `unproven`（k=1）
被错判成 `ERROR`。

**模型侧** 新增 [`modelwire.py`](../src/reassay/kernel/modelwire.py)：wire
记录 / 回放的 seam。**不接任何真 provider**（密钥与成本由人类定）。记录键是
`(checkpoint, request_fingerprint)`，所以两条不同历史上的同名调用不会撞；
`ReplayMismatch("checkpoint_mismatch")` 把"这条历史没录过"与"录过但换了世界"
分开报。配对记录（`Pairing`）会**把无效的也导出来**（`valid=false`）——
对应 CIEL 里"不可复现要让 $w$ 掉下去"，而不是悄悄丢掉。

**前端**：`/assay` 多了两块——**Variants**（勾一条变体就多一条臂，附
"换上它什么会变"）与 **Pending approvals**（带证据的审批：checkpoint、
subject、capability、target、理由；删除类危险操作视觉分离且理由为空时
不给批）。`/authority` 一行未动。

验证：全仓 **1272 passed、1 skipped**，`mypy --strict` **64 文件无错**，
`npm run typecheck` / `build` 通过，真 `serve` 端到端 11 项核对全过。

---

2026-11-05：**实验闭环。** 人类："**实验面板需要的是彻底的对比，历史回测，模拟测试
(拟合数据接入 mock 发射器)和效果统计评估等模块的抽象化，一键化。**"

新增两个模块，**不改任何既有语义**：

- [`experiment.py`](../src/reassay/kernel/experiment.py)：**mock 发射器**——把
  **拟合数据**（JSONL 行 / 爬来的 benchmark / 代码里的脚本）编成一份
  `Emitter`，喂进同一个回测。它存在的理由是 human 的原话：
  **"回测数据和服务器承压不一定是一致的"**，所以要能自己构造输入。
  时间用**真实 diff**（相邻两条的 `at` 相减），不是平均分摊。
- [`experiments.py`](../src/reassay/kernel/experiments.py)：**实验闭环**——
  `数据集 × 起点 × 变量 → 跑 → 统计 → 对比`。基线是必经的第一条臂；
  `diverged` 按**内容**（改后内容的 blob）判，不是按"改了哪个文件"判；
  统计只算**能客观算的**（改了哪些文件、增删几行、几步、几次被拒），
  不下"好/坏"结论（`Conclusion` 拒绝 `Claim.SELECTION`）。

**tick 默认开启**（人类："tick 是默认开启，因为不写 tick 的并发逻辑很麻烦"），
但**一条动作一拍**：`Kernel.accept` 对拍开始时快照做 CAS，同一拍第二条写必然
`stale_snapshot`（实测过）。拍本身不是核心概念——它只为并发批处理而存在
（同一人："批并不是很核心的概念，因为我只是为了并发批处理做的"）。

**筛选粒度是 task，不是拍**：`dataset.tasks` / `since` / `until` 收窄要重放
的那一段。`forward.jsonl` 不带 `task_id`，所以靠 `action_id` 到
`tasks.jsonl` 的 execution 行上对。按拍筛会把横跨多拍的同一项工作切碎。

HTTP：`POST /v1/experiments`（一键跑，返回带内容级 diff）。

2026-11-05（续）：**变体表 —— "换掉一个实现"这句话落地了。**

上一版 `variables` 是**明确 400**：HTTP 不认识 Python 函数，宁可不跑
也不拿一个原样透传的假实现顶替（那样"换工具"的结论两种都是假的）。
但拒绝不是终点，"彻底的对比"要求真的能换。

[`variants.py`](../src/reassay/kernel/variants.py) 把"能换什么"变成一张
**代码里写死的表**：`变体名 → (能力, 实现)`。请求里只给名字，
**表外的名字一律 400 `unknown_variant`**——绕过这张表就等于远程代码执行。

- `GET /v1/experiments/variants`：列出变体 + 每个变体的 `documented`
  （一句话说清"换上它之后什么可观察地为真"）。写不出这句话的变体不该存在，
  因为对比结果会无从解释。
- 变体不是覆盖而是**新版本**：拿到该能力**当前**的实现，叠一层改动。
  于是"换两次工具"不会悄悄撤销第一次。
- 同一个变体出现两次直接拒：两条臂会落到同一个 fork 目录，
  与其让第二条覆盖第一条，不如说清楚。

已有的两个变体故意选成**行数与内容相反**的一对：`write-uppercase` 只改内容
（净行数变化 0），`write-suffix` 只加一行。面板据此能分辨"行数差不多但内容
不一样"和"真的多了一行"。

顺手修了一个真 bug：`_line_delta` 原先用 `splitlines()` 切行，会把**末尾那个
换行吃掉**，于是同一份内容在"有没有以换行结尾"上数出不同行数。现在按 `"\n"`
切再丢掉末尾空串，口径与 `git diff --numstat` 一致（空行**照样算一行**：
插入一个空行是真的加了一行，把它跳过才是更坏的错）。

前端 `/assay` 的 Eval 面板多了 **Variants** 一节：勾选即多一条臂，
每条显示名字、换掉哪个能力、以及它能证明什么。

---

2026-11-04（续三十六）：**剔除无关代码 + 闭环接到 HTTP + 测试环境换成成熟工具。** 人类两句：**"1，剔除无关代码。2，建议使用成熟测试环境，不然使用有成熟测试语言。"**

**剔除。** 做法不是凭感觉删，而是先写扫描再判：列出每个模块的**真实消费方**（排除 `__init__` 重导出），结果六条链**只有重导出、没有产品路径**——`attestation` → `bundle`、`ledger_pg` → `time_travel`、`monitor`、`refs`。按人类的选择（**"删五条，留 appcontainer"**：它刚修过崩进程的 bug，且执行类迟早要边界），删掉 **6 个模块 + 6 个测试文件**，`__init__` 的导出从 210 降到 168；PostgreSQL 后端（`ledger_pg` 是唯一实现）连同 `postgres` 可选依赖与 `REASSAY_TEST_PG_DSN` 一起移除。**跳过的 PG 测试从 11 个降到 1 个。**

**闭环接到 HTTP。** 扫描还发现：`fork` / `backtest` / `emitter` **没有任何产品调用路径**，闭环只能在测试里跑——而一条只能从测试跑通的闭环既不可信也没被使用（[00-product](00-product.md) §9）。所以新增 **`POST /v1/backtests`**（快照 → fork → 换工具 → 重跑 → diff → 归因，一次交齐）与 **`GET /v1/backtests`**。同时做了一次**改名**：旧的 `POST /v1/snapshots/{id}/forks` 其实是**导出**（git worktree 铺文件、不能继续执行），现在叫 `/exports`；`fork` 只指能重跑的那种（H7）。

新入口**不收可执行代码**：`swap` 只收 `capability` 与 `replaces`（前缀改写），新实现是"同能力的下一个登记版本 + 留痕"，真正的自定义实现走 Python——否则这个路由就是远程代码执行。

途中抓到一个真问题：`fork_grants` 用**真实时钟**签发授权，而回测依据的快照在**仓库时钟**上更早，于是被判 `not_causal`、回测全被拒——看起来像"换的工具不行"。现在授权签在分叉点之前（`not_before`），也就是真正的"先批后做"。

**测试环境换成成熟工具。** 人类："**最好使用成熟测试工具而不是纯粹自己写案例。**"这条是**减法**：手写的 `dead_code.py` 换成 **vulture**（它当场报出一个只有静态分析才能看见的未使用参数 `replay_of_delete(content=…)`，已删）；`mutation_scope.py` 交给 **radon** 自带输出；`survivors.py` 一族交给 **`mutmut results --all true`**（默认结果**不列被杀死项**，不汇总会把"总数变少"误读成"变异体变少"）。`scripts/` 从 **14 个脚本减到 4 个**。顺手修掉 `appcontainer.py` 的 `SyntaxWarning`（文档字符串含 `\S`）。

验证：全仓 **892 passed、1 skipped**，`mypy` 60 文件无错，`vulture --min-confidence 80` 干净。

2026-11-04（续三十五）：**定位重置 + MVP 闭环落地。** 人类："**重置现有设计，明确产品定位，从最小开始。**" 一句话目标：**做一个 event-sourced、支持 time travel 与反事实回测的 agent 运行时——让 agent 的历史执行可以被 fork、换工具、重跑、归因，且数据完全可导出。**

- **新权威**：[00-product.md](00-product.md)。定位（不是框架，是给 agent 加"可回测性"的运行时层）、用户（要验证"换工具会不会更好"的开发者，不是做 demo 的人）、四条价值排序、六条不做、**MVP 唯一硬指标**（快照→fork→换工具→重跑→diff→归因）、六阶段路线、一句话风险。**与任何旧文档冲突时以它为准。**
- **两次裁决**（人类原话记在 00-product §10）：① **归因 ≠ 选择**——`01` §8.9 原写"分叉结果被用于选择算不满足"，把 fork 本身一起挡掉了；改成 fork 用于归因与诊断，替换决策仍要整轮重跑 k 次。代码里是 `Conclusion.claim` 字段，`selection` 直接拒绝。② **授权是匹配版本，准确来说是匹配授权的时间段和时间因果图**——三个判据分开判：版本（`write@1` 不覆盖 `write@2`）、时间段（`[issued_at, expires_at)`，新增 `not_yet`）、时间因果图（授权必须**先于**它解释的状态产生，新增 `not_causal`）。
- **fork 落地**（`kernel/fork.py`）：**内容寻址 + manifest 引用**，不复制父线全量，不共享可写目录。`StackedObjectStore` 先读自己的 `objects/` 再读父线、**只写自己那份**；`SnapshotLog.anchor()` 让 fork 链从分叉点起（父线仍强制从 ordinal 0 起）；`restore_fork_workspace` 从 manifest 的 base 恢复。
- **虚拟事件发射器**（`kernel/emitter.py`）：**起点 0 + 相对增量**，`Axis.TICK/TIME/SIGNAL` 只是驱动轴、**语义等价**；模式事件化（`raise`/`act`/`refuse`/`settle`，**空拍与被拒都是一等事件**）；`compare_schedules` 把**调度差异**（同事件不同增量）与**内容差异**（对方没有的事件）分开报。
- **闭环**（`kernel/backtest.py`）：`open_fork` → `swap_tool`（登记新版本，**必须带批准人**，并同时为新版本发授权）→ `rerun`（每条 act 都走 `Gateway.accept`，授权照判）→ `diff` → `attribute`。**父线一个字节不改**。
- **顺手修的真 bug**：三处读 `ticks.jsonl` 的代码把字段名当成 `index`/`started_at`/`landed_at`，而那张表是**每次心跳一行**（`tick`/`phase`/`at`）——`Emitter` 里统一收进 `_tick_spans`，一次心跳不等于一拍。

验证：全仓 **804 passed、11 skipped**（新增 `test_kernel_backtest.py` 23 个 + `test_kernel_emitter.py` 10 个），`mypy` 64 文件无错。

2026-11-03（续三十四）：**文档对齐 + remote 同步。** 人类："**全部完成后文档对齐，git，和remote同步。**" 这一轮不动代码，只把"文档说的"和"仓库里实际的"对齐：

- **根 README** 的 Three faces 表还是"Assay v0.1 design proto"的旧口径，改成现在的五张脸（Assay/Edit/Brief + Search/Access 两个工具面 + legacy `/`），并把 Assay 的"焦点"从 graph 叙事改成 2026-11-02 就定下的**回放/证据**叙事（图只作支撑）。
- **规格**：`docs/design/faces.md` 与 `brief.md` 的 Assay 段落加了 2026-11-03 实现状态（kernel-backed）；`docs/design/questions.md` 把 11-02 的五个 v0.1 假设逐条标了**已解 / 仍开**（布局默认=快照链不是画布、滑块未沿用、promote/拖拽未做、peek 换成步内 diff），并答了"回放粒度 = 快照步"。
- **规模与模块图**：05 的行数表、07 的 `web/src` 节点与规模快照从 10-30 的旧数（32 文件/9,794 行、12 文件/3,521 行、317 用例）更新为当天实测（kernel 61 文件/16,356 行；web/src 23 文件/8,688 行；tests 53 文件/9,414 行、782 个用例）；07 的 L6 行补上五张脸。
- **03 §4.12** 原来写"首页做成三栏（历史/快照详情/当前状态）"，那是 legacy `/`；改成六个入口的表格，并指向 [design/interaction-spec.md](design/interaction-spec.md)。
- **08 U-1** 的 Edit 描述改成 VS Code 结构（多标签/搜索/历史/状态栏），窄口如实写：整行粒度、无语法高亮、无 split、深色未做。
- 顺手清掉上一轮误提交的空的 `.msg8.txt`（`git add -A` 把提交信息文件也带进去了）。

验证：`node build.mjs` + `tsc --noEmit` 通过；mermaid 校验 05/07/08 全过；全仓 **771 passed、11 skipped**，`mypy` 62 文件；`main` 与 `origin/main` 同步。

2026-11-03（续三十三）：**三张脸同时推进：Assay 真了，Edit 像 VS Code，Brief 只留最小结构。** 人类："**完成设计之后安排subagent完成任务，如果没有就自己完成。我比较在意Assay模式的交互。对于抄袭VS code的Edit和Brief模式也先把源码下载，或者骨架搭建，总之双向逼近一个最小必要GUI。**"

先出规格再动手：[interaction-spec.md](design/interaction-spec.md) 把既有 [brief.md](design/brief.md)/[faces.md](design/faces.md) 收敛成"每个区域读哪个真实接口、空状态写什么、验收怎么判"，并定下三条执行原则——**Assay 先做且做深**、**Edit/Brief 抄结构不抄皮肤**、**双向逼近（设计往下、骨架往上）**。

**Assay（`web/src/assay/`，新，~1340 行）**：264 侧栏（任务集 + 只读维度 + 策略摘要）/ 中间舞台（步头、变更路径、父→子行级 diff、◀▶⏯ + 时间轴 + 步带）/ 320 右栏（证据：事实与执行按步对齐；评估：只给派生计数）。数据全部真实：`/v1/view` 的快照链与 `changes`、`/v1/snapshots/{id}/files/{path}` 的原文 + `lineDiff`、`/v1/tools` 的可变能力、`/v1/grants` 与 `/v1/approvals`。**没有编造的数字**：Eval 明确写 "No evaluation runs yet — the frozen case table and result table are not implemented."，Run eval 是禁用按钮。键盘 ←/→/空格/End，600 ms 播放到最新自停。

**Edit（`web/src/edit/`，重写外壳）**：48 活动栏（Files/Search/History）+ 300 可折叠侧栏（Ctrl+B）+ 35 标签条 + 22 状态栏 + 320 dialog。**先下载源码再抄结构**：VS Code 的 `activitybarPart.ts`（48）、`sidebarPart.ts`（`Math.max(width,300)`）、`statusbarPart.ts`（22）、`iconLabel.ts`（单行 icon+name）、`explorerView.ts`（focus/selection 分离、双击打开）——来源与取走的那一条事实记在 [design/vscode-reference.md](design/vscode-reference.md)，源码留在 `research/vscode/`（gitignored，不参与构建）。既有行为全部保留并实测：replace/delete/insert 编译出的指令文本、撤销=发逆指令、redo、pending-before-Sync、只读 reader、`stale_snapshot` 横幅与重试。顺手把 `humanEdit.ts` 的三处逆指令改精确：单空行插入 → `insert`、多行删除 → 改前全文的 `write`、无行形态的 diff → 显式 `write` 对。

**Brief（`web/src/brief/`，重写）**：Workspace（`view.paths` 的根）+ Sessions（`view.tasks`）+ 真实 instruction stream（`executions` + 逐条 `GET /v1/executions/{id}` 取 subject/command）+ composer（`POST /v1/commands`，带 `task_id`）+ 右侧 Model 占位（"Human (this build)"，明确未接）+ Browser/Reader（当前快照文件，404 有人话）。

**顺手修了一个真 bug（接口层）**：`interface.view` 过去把**完整版本表**（含墓碑）塞进 `SnapshotRow.versions`，于是 Brief/Edit 的浏览器把已删除的文件当现存文件列出来。现在只暴露 `visible_versions()`——`paths` 本来就是这个口径，`versions` 漏了。这是实现时被两个 subagent 同时撞出来的。

**验证**：三个 subagent 各自跑了 `node build.mjs` + `tsc --noEmit`，并各自启动真实内核 + 无头 Edge 做了端到端（Assay 6 快照/11 事实/一次拒绝与审批；Edit 的四种人类操作与冲突横幅；Brief 的真实发送/拒绝/404）。我这边总验：**771 passed、11 skipped**，`mypy` 62 文件，`tsc --noEmit` 通过；另用真实内核 + 无头 Edge 截了三张 1440×900 的图（`.screenshots/`，gitignored）。

2026-11-03（续三十二）：**拍号全局化：`(wall_ms, logical)` + UUIDv7。** 人类："**P0-4我赞同。**" 这是 H6 锁着的那类改动（"拍号语义没有授权路径可改"），所以方案先落在证据里（[p0-4](research/evidence/p0-4-tick-globalization.md)），人点头之后才动代码。

落地 `tick.py`：`TickClock` 分配 HLC 对——物理钟前进就 `(now, 0)`，没前进就 `(last.wall, last.logical+1)`；高水位写 `<state>/clock.json`，重启时再与 `ticks.jsonl` 里见过的最大对合并（换过 clock.json 也不倒流）。`tick_id` 是 **UUIDv7**（48 位毫秒 + 版本 7 + 12 位计数器），词典序即时间序，前缀 `12:41:02` 人能读。回退分两档：2 s 内继续用高水位（NTP 会拨钟），超过 5 min **主动失败**——不写，也不回拨。

**`index` 保留不动**：它仍是"本目录第几拍"，显示与排序用它；跨目录/跨进程的先后看 `(wall_ms, logical)`。两者分开写进文档，免得以后又混。老记录没有这三个字段，读出来是 `None`，不补默认值。

测试：`test_kernel_tick_clock.py`（9）；全仓 **770 passed、11 skipped**，`mypy` 62 文件。

**P0 四条至此全部实现**（审批队列 / 搜索 / 重建 / 拍号全局）。下一步回到产品面：回滚的界面按钮（U-2 的最后一段）、以及"待批准"在 `/authority` 之外的入口。

2026-11-03（续三十一）：**重建落地：写只进 forward 表，打开时重放。** P0-3（证据 p0-3）：**日志是唯一真源，快照只是重放起点**。之前 `Gateway.open` 每写一次都往 `snapshots.jsonl` 追加一整张"路径 → blob"表（是 manifest 不是正文，但仍是 O(路径数) × 写次数），就是因为重建没写。

落地：写**只进 `forward.jsonl`**（+ reverse）；`checkpoint` 把 WAL 里还没有的快照**按链序整段补齐**（只补当前会让 parent 指向没落盘的快照、链验不过），再提交 git；`Gateway.open` 从最后一条快照起，**按 forward 表逐条重放**，每条比对 `snapshot_after`，不等即 `ReplayDivergence`。重放走 `submit(..., replay=True)`：跳过 grant / journal / 事实 / 快照 / 两张表写入——**重放不是授权**，授权后来撤销不该让状态回不来。`checkpoint` 因此第一次真正限制了重放长度（之前 WAL 只有链头）。

**顺手修掉一个真 bug**：`JSONLCommandLog._load()` 调的是 `self.record`，而子类 `record` 会往文件追加——**每重开一次状态目录，两张表翻一倍**。以前没有"重开"这条路径，所以没人发现；重放需要重开，它立刻炸了。修法是加载走父类的内存版。

测试：`test_kernel_rebuild.py`（7）+ `test_kernel_checkpoint.py` 改成新契约（写不再落快照）；全仓 **761 passed、11 skipped**，`mypy` 62 文件。

**P0-4（拍号全局）已获人类批准**（"我赞同"）：拍号存 `(wall_ms, logical)`（HLC）、对外标识用 UUIDv7、单机分配；这是 H6 允许的唯一改法（人类提交 + 测试），下一步实现。

2026-11-03（续三十）：**检索落地（U-3 不再是零）。** 人类两句定了方向：「**sqlite 我建议搬入 postgresql，除非证明总体量不会大**」「**缓存成熟形式，只要符合需求就用**」。两句都照办，但被一条现实卡住：**本机装不上 PostgreSQL**（10-30 已记录"pgsql16-18 全军覆没"），只做 PG 的话这一层在本机既跑不了也验不了。先按"两个后端同一个协议"写（SQLite + PG），随后人类定了方向：「**先用 sqlite 做全部开发，以后再迁徙**」——于是**把 PG 实现删掉**，只留 `SearchIndex` 协议与 `open_index()` 这一个构造点当迁徙接缝（留一段跑不了、也验不了的代码没有价值）。**量级实测**（这就是"证明"）：本仓库全部历史 **2,063 个对象 / 4.59 MB**，trigram 索引按证据的 3× 估约 14 MB；10 万次提交外推约 4 GB 语料，那时再迁。

落地 `kernel/search.py`：`blob`（digest → 正文）与 `occurrence`（digest × tick × path × snapshot）两张表，**同一内容只索引一次，出现几次记几行坐标**；索引是**可丢弃缓存**（删了重建，不影响历史）。一个实打实的坑：FTS5 trigram 的**最小匹配长度是 3 个码点**，而中文两字词（"回滚"、"授权"）遍地都是——所以正文另存一份，**短查询（<3 字符）走 `LIKE`**。写路径上挂在 `Gateway._submit`：写成功后 diff 出变化的路径、按 blob 索引，**索引失败不影响写成功**（索引坏了 = 搜不到，不是写不进去）。墓碑内容照样可搜（"曾经存在过"就是 U-3 的判据）。

接口与界面：`GET /v1/search?q=&limit=&tick_from=&tick_to=` 回 `{query,count,hits[{digest,path,tick,snapshot,snippet}]}`，`POST /v1/search/rebuild` 丢缓存后重建（只给每拍变了的路径记坐标，与实时写入同一口径）；`tick` 统一是**快照序号**（重建时也只有它可拿）；新 **`/search` 页**（faces 导航第一个），一个输入框 + 命中表，点 Open 打开那一刻的文件。`limit` 上限 50，越界/非整数一律 400。

测试：`test_kernel_search.py`（12：索引派生物、短查询、墓碑、坐标=快照序号、删库重建）+ server 3 条（HTTP 检索、空查询 400、页面带 token）；全仓 **754 passed、11 skipped**，`mypy` 62 文件，`tsc --noEmit` 通过。**P0 现在只剩两条**：重建（P0-3，动 `Gateway.open` 的逐写快照）与拍号全局（P0-4，**要人拍板**）。

2026-11-03（续二十九）：**检索回来了，先落「待批准队列」。** 人类把 16 份一手材料放进 `docs/research/evidence.zip`（已解到 [research/evidence/](research/evidence/README.md)，逐条结论与「采用 / 推迟 / 等拍板」写在那个 README 里）。P0 四条里，**P0-1 待批准队列当天落地**——它是我自己判的「不做就谈不上产品」那件：

**形状照 Kubernetes CSR**（证据比了 polkit / K8s / GitHub Environments / GCP Access Approval / Temporal 五处）：**请求是持久对象，决定不可撤销且互斥，过期在读取时判定**。不抄 Temporal/LangGraph 的「进程内挂起」——它们的恢复靠重跑节点，我们的恢复必须靠重放**已存盘的指令**。

落地：`kernel/approvals.py`（`Approval` + `ApprovalLog`：`approvals.jsonl` 只有 `requested` / `decided` / `consumed` 三个事件，**状态是投影**：`state_at(now)`，过期不落盘）；未授权时 `Kernel._request_approval` 开单并把 `approval_id` 放进 `Result`（同一主体对同一指令不重复开单，模型重试拿到同一张）；`POST /v1/approvals/<id>/decide` 只允许 `human:`、**不能批自己的**、已批准只能 `revoked` 不能改判；`POST /v1/approvals/<id>/resume` 用**审批记录里的原文**、以**申请人的身份**再交一次，执行前比对 `command_digest`（批了 A 不能跑 B），**成功才消费一次**，第二次 400。**批准 ≠ 发 grant**：`resume` 绕过 `GrantLedger` 一次，`AUTHORIZATION` 事实里 `grant_id=null`、`approval_id` 有值。`/authority` 页加了 Approvals 面板（Approve / Deny / Run once）。

**其余 P0 按证据排了顺序**：P0-2 搜索（SQLite FTS5 contentless + `blob_id` 桥 + 独立 `occurrence` 表；索引可丢弃重建；要在 Windows 上重测 FTS5）、P0-3 重建（快照 = manifest，`before_root`/`after_root` 两个摘要，先落快照再截断）、P0-4 拍号（HLC `(wall_ms, logical)` + UUIDv7——**这步等人拍板**，它改的是 H6 锁住的 `Tick.index` 语义）。P1/P2 的 12 份只记决定，暂不动代码。

测试：新增 `test_kernel_approvals.py`（17）+ `test_kernel_authority_api.py` 5 条审批用例；全仓 **739 passed、11 skipped**，`mypy` 61 文件，`tsc --noEmit` 通过。

2026-11-03（续二十八）：**身份与授权管理：把"权限"从能判做成能管。** 用户："**不是 sandbox，说白了就是权限**"，随后："开始制作，把前后端打通。代码优先选择搜索成熟实践或者开源实践然后抄代码修改。"先做的不是界面，是把一个结构缺陷补掉：`POST /v1/commands` 的 `user_id` 一直是**请求体里的自称**，而服务端只有一个共享 bearer token——模型把 `user_id` 写成 `human:web` 就拿到了人类那条 grant，判定层从 2026-10-30 起一直假设 `subject` 可信。落地两件：

**① 身份（`kernel/access.py`，新）**：`Authorization: Bearer rt_…` → sha256 → `tokens.jsonl` → subject，**在传输层换一次**，`Api.dispatch(..., subject=…)` 只认它；body 里的 `user_id` 若与它不同是**冒充**，`403 subject_mismatch`（不静默忽略——静默忽略会让"我写了 human:web"看起来有效果）。抄的是成熟形状：明文只显示一次、库里只存哈希（GitHub PAT）、`rt_` 前缀便于识别（`ghp_` / `sk_live_`）、撤销追加事件而不删行、令牌自带过期。明文落 `<state>/web-token.txt`（0600）而不是 `server.json`——后者是发现文件，`shutdown()` 会删，令牌跟着消失会让浏览器里已打开的页面突然 401、且每次重启多一行。

**② 发放（`GET/POST /v1/grants`、`POST /v1/grants/<id>/revoke`、`GET/POST /v1/tokens`、`/v1/me`）**：`grants.jsonl` 追加授权、`revocations.jsonl` 追加撤销（**不改写授权行**），加载时先装授权再盖撤销；发与撤各写一条 `FactKind.AUTHORIZATION` 事实（`trace_id = authority:<grant_id>`），因为文件是**输入**、谁都能改，事实链才是记录。**管理权只有一条判据：`human:` 可以，`model:` 403 `not_an_administrator`**——这是 01 §6.3"谁可以发 grant"在本机场景的局部回答，通用策略仍留白。顺序是"文件 → 台账 → 事实"：先落文件再让内存认，两者之间崩掉最坏是"文件里有、内存没有"（重启即恢复）；反过来就是**权限凭空出现**。回滚也没有第二个身份了：`POST /v1/rollback` 以发起者身份跑，原来的 `human:rollback` 默认值已删。

**③ 前端（`web/src/authority/`、`/authority`）**：新 Access face——我是谁（`/v1/me`）、授权表（subject / capability / paths / 到期 / active，可撤）、令牌表（可撤）、发授权与铸令牌表单（secret 只显示一次，带"我已复制"）。非管理员只读，并写明"模型不能给自己扩权"。`api.ts` 加了 7 个方法，`chrome.ts` 的 face 导航加了 Access。

**测试**：新增 `test_kernel_access.py`（13：明文不入库、摘要可重载、过期/撤销不认、撤销是追加、只有 human 能管、发/撤落文件并重载、`AUTHORIZATION` 事实两条）、`test_kernel_authority_api.py`（14：`/v1/me`、模型 403、发/撤/列表、未知能力 404、发完 grant 模型真的能写、令牌只显示一次、撤销后失效、无台账 503、冒充 403）；`test_kernel_server.py` 加 6 条（重启复用 web token、模型令牌端到端、撤销后 401、冒充 403、`/authority` 带 token 的静态页、grant 的 HTTP 往返）。全仓 **717 passed、11 skipped**，`mypy` 60 文件，`tsc --noEmit` 通过。

**还没做的**（下一步）：待批准队列——被拒即终止，没有"请求挂起、人点允许"这条交互。

2026-11-03（续二十七）：**产品面只留网页：删掉 TUI 与它的渲染器。** 人类："TUI 没有必要，因为 terminal 我发现也几乎没人看。只做 app，web 的 GUI 就好了。"这不是"先不做新功能"，是**砍掉一个已经能用的面**——所以连带删的不只是入口：`kernel/tui.py`（510 行：`:write`/`:read`/`:diff`/`:checkpoint`/`:retry` 循环、`--once` 单帧、`human:tui` 的 bootstrap）与 `kernel/render.py`（232 行：显示宽度、CJK 截断、帧布局——只为它写）一起删除，`kernel/__init__` 的 `render`/`clip`/`pad`/`display_width` 四个导出跟着撤。**留下的东西一件没少**：指令文本、`Gateway`、`ViewState`、`ConflictFeedback` 都在 `interface.py`/`rows.py`，网页从来只用这些。`tests/test_kernel_interface.py` 里靠 TUI `execute()` 的 5 个用例改写成**直接打 `Gateway`**（stale→`Result.feedback.retryable`→重提交成功、`read` 的字节在 `Result.data`、未知前缀仍是 `UnknownCommand`），覆盖没减、少了一层中间人。全仓 **684 passed、11 skipped**，`mypy` 59 文件（原 687 / 61）。CLI 保留，但定位改成排障脚本（`cli.py` 头部注明"产品面只有网页"）。文档同步：01 §2.7 建设范围收窄为"人类网页 + web 白名单 agent 管理 + git"、03 §4.10/§7.1 改写成网页与 grants、05 两张依赖图去掉 `tui`/`render` 节点并把"两套视图清单"这条差异标为**已消**、07 的 L6 模块列与"人"入口、08 的 U-1（编辑页 `76407c4` 其实早就有，旧的"没有编辑文件的地方"是错的）/U-6 与起步清单，以及 `src/README.md`、`kernel/README.md`、`rows.py`/`timeline.py`/`secrets.py`/`permissions.py`/`interface.py` 的注释。

2026-11-03（续二十六）：**复核：forward/backward 与 sandbox 到底有没有？** 人类：「我的 forward, backward 体系应该早就有了，你稍微搜索一下吧，而且我个人觉得 sandbox 这种说不定早就有了。」逐条翻过历史（`git grep` / `git log -S` / 原型代码）之后，两条结论都要分开说：

**① forward/backward：有过，但不是同一件东西。** 它只出现在已删原型 `metronome.py`（`VirtualText._overlap`）与 `tests/test_metronome.py` 里，指的是**同一对指令的两种执行顺序**——`forward` 跑 `a 再 b`、`backward` 跑 `b 再 a`，比两份副本的最终状态，不同就是冲突（可交换性判据，archive 02 §10.1）。**那不是撤销体系**：原型里没有逆指令、没有 reverse 表，`inverse` 一词只出现在 `Capability.inverse` 的声明上，撤销靠 `time_travel.undo` / `VirtualText.restore`（状态回退）。现行代码把"往回走"分成三处：`VersionedWorkspace.diff/rewind_to`（状态）、`TimeTravel.undo`（新快照 + commit）、`replay.py`（最小重做指令）。**所以 2026-11-03 新做的 forward/reverse 两张表不是重复建设**：那三处回答"回到哪个状态"，两张表回答"每一步怎么抵消"（逆指令是数据，可以逐条重放）。已经在 06 §1「逆元」里加了一句"别和原型的 forward/backward 混起来"，免得后人也把两个词当一件事。

**② sandbox：有，但只剩一层。** 现行 `kernel/appcontainer.py`（`AppContainerSandbox.run(argv)` / `probe()` / `AppContainerUnavailable`）是**执行边界**——真起进程，不可用就拒绝、不降级裸跑；`tests/test_kernel_appcontainer.py` 钉住。被 2026-10-30 精简删掉的 `src/reassay/sandbox.py`（132 行）是**策略层**：三种 `SandboxMode` + `Backend` 协议 + `SandboxUnavailableError`。所以"没有沙箱"不准确，"沙箱已完整"也不准确：**能强制，但没有模式与后端选择**。05 §4.13 的墓碑行已写清差在哪，以及恢复它的触发条件——做 `run_exec` 的时候：先过 `SandboxMode` 判定，再走 `AppContainerSandbox`。
2026-11-03（续二十五）：**回滚 API 与引擎。** 人类：「完成回滚 api 和引擎。U-3 现在估计还是搞不了。」新增 `kernel/rollback.py`：**回滚 = 把 reverse 表按写反过来的顺序、逐条重新提交**。三条纪律——**逆序**（后来的先撤）、**走同一个入口**（每条逆指令都经 `Gateway.accept`，所以范围 / 权限 / 授权照判，回滚**没有特权**；被拒就停在那一步，剩下的明确标 `skipped` 并报告 `blocked_at`）、**回滚自己也是动作**（逆指令进了两张表，它的逆就是重做，所以"撤回撤销"不需要新机制）。两个入口：`GET /v1/rollback/plan?up_to=` 只读看计划，`POST /v1/rollback {user_id?, up_to?, dry_run?}` 执行或预演；`up_to` 的语义是**撤到这一条为止（含）**。`Gateway.rollback()` / `rollback_plan()` 是同一层的Python 入口。`tests/test_kernel_rollback.py` 8 个：计划逆序且不动世界、一次撤到底、撤到某条为止、`dry_run` 不写表、被拒停住、撤回撤销、API 两条路由 + 未知 action 404。全仓 **687 passed、11 skipped**，`mypy` 61 文件。**U-3 搜索按人类判断暂不做**（它是唯一彻底没有的一条，缺的是索引，不是接口）。
2026-11-03（续二十四）：**撤销落成两张表：forward 与 reverse。** 人类两句话定形状：「**是记录 forward 和 reverse 两张表**」「**snapshot 功能保留，但不是每一步必须储存**」。落地：新增 `kernel/commands.py`——`Forward`（指令**原文** + 能力 + 目标 + 变更前后快照）与 `Reverse`（**执行时构造的逆指令文本** + 没有时的理由），两张只增表用同一个 `action_id` 对齐，各落一个 JSONL（`forward.jsonl` / `reverse.jsonl`，`StatePaths.forward/reverse`）。**接进 `Kernel.submit`**：处理器在 `HandlerResult.mutation` 里交出"这次改动实际留下的事实"（前后正文、路径原本存不存在、`copy_path` 的目标旧内容），成功路径上立刻 `Tool.inverse(...)` 构造逆指令——**不是回滚时再反推**；`Result.inverse` / `inverse_reason` 一并回给调用方。**随后收紧（同日第二句）**：「**inverse 不允许缺失，多指令选择一个容器包起来，no_change 会在前面都处理掉。因此 inverse 的任何缺失都是错误而非特性。**」据此删掉 `reason` 列：① `no_change` 在**处理器**里就处理掉（没改世界的指令根本不进两张表，`Result.inverse=None` 只剩这一种含义）；② 正文同时含两种引号时引号串装不下，逆元改用**内容地址容器** `write_blob <path> <blob>`（新工具，第 13 个前缀；blob id 是十六进制，永远装得下）——这是「多指令选一个容器包起来」的落点，比拼接多条命令更窄：它只能恢复内容，不能顺手做别的事；③ 真构造不出来是 `InverseMissing`：动作台账记 failed、写失败事实、抛给调用方，**不留撤不掉的记录**。回滚的定义因此变得很硬：**把 reverse 表按写反过来的顺序读一遍、逐条再走 `accept()`**，所以逆指令同样过范围、权限与授权——`tests/test_kernel_commands.py`（9 个）真的把逆指令重新提交了一次，断言正文回到改之前（写覆盖、新建→删名、append 三轮）。**快照降级为可选**：`open_kernel(..., snapshot_every_write=False)` 是默认，`snapshots.jsonl` 只在检查点写；`Gateway.open` 因为**重建引擎（从两张表重放）还没写**，显式要了逐写快照，并在代码里写明这是临时选择。测试改了两条：默认不逐写落盘（并断言两张表已有那一对），显式要才落。全仓 **679 passed、11 skipped**，`mypy` 59 文件。

2026-11-03（续二十三）：**工具拆成目录，一个工具一个文件，逆元写在同一个文件里。** 人类："1，将修改实现。2，branch merge 掉。"以及更早的四句定调：**「不要统一 replay！未来一定会加工具，因此我们需要的是 inversible 文件。」「是每个工具一个文件，edit.py，内置 inverse 方法。」「顺指令是 A 到 B，逆指令就是逆算 B 到 A。」「exec 不是指令，不需要在意。」** 落地：`kernel/tools.py`（608 行单文件）→ **`kernel/tools/` 目录**——`fixed/` 11 个文件（一个前缀一个）+ `append/` 1 个（追加形态，效果由 heartbeat 统一监听）+ `base.py`（`Tool` / `Mutation` / `Permission` / 引号与行号小工具）+ `__init__.py`（`pkgutil` 扫目录即登记，**加一个文件就够了**）。**每个写工具自带 `inverse(Mutation)`**，返回**一条命令文本**（或 `None` = 正指令没改世界），注册期强制"改世界必须有逆元、只读不许有"，`tests/test_kernel_inverse.py` 用往返测试钉住：逆元**重新过一遍文法**再执行，还原字节与原字节**完全相等**。四类真相：① `write` 的逆是**反向写**（尾部换行天然保住）；② `edit` 行区间的逆要按**改之后**的行号算（`line..line+produced-1`），纯删除 / 空行 / string replace 三种退成整份写回（`edit p 2 2 ""` 的 `""` 是"删掉"不是"换成空行"）；③ `append` 整行追加就删尾行、续写就换回末行；④ `delete↔restore`、`move` 反向、`copy` 删目标（目标原本有内容时写回旧正文，靠 `Mutation.destination_before`）。**`exec_append` 改名 `append`** 并归入写权限——它一直是普通写指令，`run_exec` 才是执行类（仍不做，执行权限下现在**零个工具**）。**没接的一步**：`Kernel.submit` 还没把构造出的逆元存到指令旁边，"逆序重放逆指令"这条链未接（06 §1「逆元」小节已写明）。文档对着代码改了错处：06 §1 的 `insert` 曾写成"插在第 line 行**之后**"（实现是"**成为**第 line 行"）、注册表少 `append` 一行、07 说 `engine.py` "没接上"（实际 `server.py` 默认就建）、05/07 的 `tools.py` 节点、03 的模块表缺 `editing/paths/replay/permissions/secrets/changes/engine/pulse` 九个文件。全仓 **669 passed、11 skipped**，`mypy` 58 文件。

2026-11-01（续二十一）：**engine 随应用启动，一直 loop，直到被杀掉。** 人类："在这个程序，或者说这个应用启动时，engine 会进行启动和不断的 loop，直到这个被杀掉。" 这条给 01 §6.1 自 10-30 起悬着的"**谁起跳/落地**"定了答案：**不是外部 cron，也不是某个调用方，是应用自己的常驻循环**。落地 `kernel/engine.py`（`Engine`：`watch()` 说有没有变化 → 起跳（+1）→ 干活 → 落地（+1）→ 再转），生命周期挂在 `KernelServer.start()` / `shutdown()` 上（先停 engine 再停 HTTP）。**空转不写日志**（这是上一轮"极端堆积"的落点：`watch()` 说没有就直接跳过，一行不记）；**干活抛了也要落地**（半拍留着会让下一次 `raise_` 撞上 `PulseBusy`，一拍失败卡死整个循环——有用例钉住"抛了之后 `busy` 是 `False`、两个 +1 都在"）。**三处踩出来的**：① `Signal.engine()` 里 `Engine` 只在 `TYPE_CHECKING` 里导，**运行时 `NameError`**——改成调用时真导入；② `watch` 一开是"默认永远 `True`"，探针实测 **0.2 秒 67 拍**，证明默认值不能是忙等——改成**必填**，`KernelServer.start(serve=…)` 不给 `watch` 就不起 engine（宁可不转，不假装在转）；③ `watch()` 若返回 `True` 却不**消费**（比如一个一直亮着的 `Event`），每圈都算有变化——实测 0.2 秒 52 拍、115 行日志，正是要挡的形状。所以契约是"**取一个**，不是看一眼"；引擎不替你 `clear()`（看不见你的同步原语，代替清理等于猜），并留了一条反例用例把这个形状钉住。新增 `tests/test_kernel_engine.py`（16 个）；全仓 **614 passed、11 skipped**，`mypy` 41 文件。
2026-11-01（续二十）：**去重与空拍：两条判断都放在起跳之前，省得堆日志。** 人类："去重，或者空回应参数化也要做一下，因为空状态会导致极端堆积。"追问后定了两条：**空拍不进日志**（内核自己判断，没活就不开拍）、**"只要外部事件没有变化就不要写"**。落地 `Signal.raise_()` 的两个出口：`REPEATED`（与上一次完全相同）与 `IDLE`（变了但没活）——都不写 `ticks.jsonl`。**两条都判在起跳之前**：放到之后日志已经多了一行，而它只追加、不删行，"撤销"只能是再写一行说明作废，堆得更多。实测：空闲监听器连发 1000 次只写 2 行（一拍 = 起跳 + 落地），再连发 1000 次一行不增。**一条踩出来的教训**（两次都错）：① 第一版让 `Signal` 自己取"当前快照 id"当指纹——可判重在**起跳之前**、处理在那之后，现取的永远是上一次处理完的样子，同一路径连发两次就把**真变更判成重复吞掉**；② 改成 `beat_seq()` 又反了——每次起跳拍序都变，永远判不出重复，空转 1000 次写 2000 行，正是要挡的东西。结论：去重需要的知识**只属于监听器**，内核拿不到；判据由调用方通过 `observation.digest` 交进来，**不给就不去重**（宁可多跳一拍，不吞真变更）。`Observation.work=False` 是"我知道没事干"，`None` 是"不知道"——不知道就按有事处理。`tests/test_kernel_pulse.py` 25 个；全仓 **598 passed、11 skipped**，`mypy` 40 文件。
2026-11-01（续十九）：**中央处理：收到任何转变就跳一拍，不分辨来源。** 人类："watchdog 不需要太复杂，只要中央的处理去发监听信号检测到转变，不论是指针还是读写锁变化。" 这句把监听器的范围收窄了三处，每处砍掉一类实现：**一个中央处理**而不是每个文件一个观察者；**只认"有转变"**而不是分辨读/写锁归谁（"写锁→开锁"只是例子，前一版把它当成了要求，等于要监听器维护每个句柄的锁状态表）；**不合并、不去抖**。落地 `kernel/pulse.py`（`Signal`：`raise_()` = 第一个 +1、`settle()` = 第二个 +1，经 `gateway.pulse()` 拿到），它不是第二套 tick 语义——`raise_/settle` 就是 `liftoff/land`，只是把"一个信号开一拍"收进一个对象。**去抖从设计里消失了**：多跳一拍的代价是空的（那一拍没有指令，落地就结束），少跳一拍是丢事实、补不回来；连续触发用 `PulseBusy` 显式挡住，不用时间窗。触发字符串只是留痕，任何来源（`pointer` / `write→read` / 什么都没有）完全等价——有用例钉住。**仍未答**：谁来调 `raise_()`。`monitor.py` 能产 `FileEvent`，接上去是一行循环，但那要一个常驻进程，而"谁起跳/落地"这条留白（01 §6.1）从来没被答过，这一层没有偷偷把它答掉。新增 `tests/test_kernel_pulse.py`（12 个）；全仓 **585 passed、11 skipped**，`mypy` 40 文件。
2026-11-01（续十八）：**心跳推进机制：外部监听器 + 指针 + 两个 +1，按现成机制做而不是自己发明。** 人类先说清了机制（"对于外部事件流的监听器……维护指针，选择处理新增事件，处理完成进入下一轮监听响应。tick 不断 +1"），随后纠正了我的做法：「**其实这种事件模型应该有更成熟的机制和方案，建议找已有事件模型代码而不是自己直接写。**」这条意见是对的。落地内核侧三件：**两个 +1**（`Tick.beat`：起跳 = 1、落地 = 2，"凑满两次一组"；**拍号仍是 `index`**，两者别混）、**触发归因**（`Tick.trigger` 记"是什么外部变更开了这一拍"，如 `docs/a.md:write→open`；只留痕不判定）、**拍序**（`beat_seq()`）。**更正自己发明的东西**：第一版把指针做成 `{started, landed, open, pending, beat}` 五字段派生表——五个数全都能从 `self._ticks` 算出来，却要求每个消费者理解它们的相对关系。改成**一个单调序号**后，三个参照一致：Pi `durable` 的 `scanEntries(…, cursor)`（游标由调用方持有，存储不记谁读到哪儿；CHANGELOG #10546 "a cursor continues in its scan's order"）、Temporal 的事件序号（历史长度即进度）、Cordis 的 `EventsService`（只有 `_hooks` 监听器表，**没有任何消费者进度字段**）——"已处理到第几条"是消费者的状态，不该由被消费的日志维护。新增 [research/beat-mechanism.md](research/beat-mechanism.md) 记参照与取舍；01 §6.2 补"心跳由外部事件流监听器推动"（四位置表 + 推论；"谁起跳/落地"这条留白**仍然留着**——这里定的是形状，不是谁来写监听器）。途中一个真 bug：`_with_notes()` 是手抄重建 `Tick`，漏了 `trigger` 一行——`_ticks` 里存的是对的，**返回给调用方的却是缺字段的**，只有直接比对返回值才暴露。新增 `tests/test_kernel_tick_pulse.py`（16 个）；全仓 **573 passed、11 skipped**，`mypy` 39 文件。
2026-11-01（续十七）：**核对 A1/A3 的落点，更正四处实现层面的错误。** 人类："我把文档进行了更新，查看更新，并修改设计和内容。"逐条比对**文档写的**与**代码实际长的样子**，发现四条不是措辞问题、而是落到了错的地方：① **冻结加在了快照上，可快照是"昂贵例外"**——01 §6.2 自己写着"快照是昂贵例外，不是每拍/每步的常态"，同一节又说"每个快照都带冻结窗"，两条互相矛盾。冻结的判定锚本来就是心跳：`Tick.started_at` / `landed_at` 就是窗的两端，**判定所需的数据已经在**。改为**窗属于拍**：k 次重试 = k 拍，各自起跳、各自冻结；跨拍比较的合法性归 **X-11（读版本一致）**，不靠档位标签。02/04 里"给快照索引加冻结字段"随之撤回。② **"步数控制"里没有步数**——`Tick` 只有 `index`（第几拍），没有拍内步数，拍只靠落地结束；所以 03 号称缺的"冻结窗字段"是错的，真缺的是"没有任何代码把已落地的拍当过期基线去拒"（`Gateway.accept` 没打开拍时**退回当前快照，不拒绝**）。③ **"k 次必须落在同一个冻结窗内"是自相矛盾的**——窗就是一拍，k 次重试不可能在一拍里。改为"k 次各自起跳、期间环境条件不漂移"。④ 04 §9 步骤 3 的"跨拍比较的合法性"同样改指 X-11。**只改文档（01 §6.2/§2.9/§8.9/§9、02 §4 两行、03 §6 留白行、04 头部与 §4/§5.1/§9）**，代码没有可改的地方——这四条全都是"文档让代码去做一件它不该做的事"。未定项更正：不是"冻结窗的步数/时长"，是**重试批的拍数 k 与每拍的步数/时长**（后者要先把拍内步数定义出来）。
2026-11-01（续十六）：**A1 二次重述：冻结由 heartbeat 步数控制。** 人类："A1 我的解决方案是 heartbeat 的步数控制，因此我认为只要时间还在，就算 hard。" 落点：01 §6.2 冻结条款重写（**起跳即冻结、窗内 hard、窗过降级须重新起跳**；不做内容哈希档位——托管模型权重本来就不可哈希，时间窗代替档位标注；k 次重试必须落在同一冻结窗内）；§2.9 补实现锚；§8.9 剩余未定改为"冻结窗参数取值"；§9"冻结档位"改为**冻结窗**；02 两处措辞；04 §4 行、§5.1 字段、§9 步骤 3、§11-13 同步 v2；03 §6 留白行重写。评审文件 A1 补 v2 状态。**只改文档，代码未动**。（**续十七已更正其中"快照缺冻结窗字段"一句——冻结的单位是拍，不是快照。**）
2026-11-01（续十五）：**A1 冻结/指认与 A3 三种重试形态落地，外加概率系统立场。** 人类："先落地 A1 和 A3，A1 的冻结或者指认是关键的……现代系统是概率系统，因此只能进行蒙特卡洛和置信区间估计"，并明确代理指标不是当前重点、"并没有做 RSI 的意思"。落点：01 新增 **§2.9 现代系统是概率系统**（比较只走蒙特卡洛 + CI、冻结的目标是**分布稳定**而非确定性、k 先于 n）、§6.2 补**冻结档位**三档（硬/软/浮，浮动 `open` 即拒；不做 freeze_ratio 数字门禁）、§8.9 收窄成**三种重试形态**（整轮 = 接受决策唯一合法形态 / 分叉 = 诊断、样本相关不得用于选择 / 反事实 = 归因）、§7 新增不做项（代理指标体系不建）、§9 术语五条；02 §4 映射补 §2.9 行；04 头部"三处吸收" + §4 冻结档位行与重算三形态 + §5.1 快照镜像字段 + §9 步骤 3 阈值 + §11 核对项 13；03 §6 留白表补两行。评审文件 [research/external-design-dandelion.md](research/external-design-dandelion.md) 的 A1/A3 条目标"已落地"。**本轮只改文档，代码未动**。
2026-11-01（续十四）：**外部设计对照——dandelion（docs/A.md）。** 人类把另一条线（kimi 2.6 + opencode）的设计报告放进 [A.md](A.md)，要求分别出哪些能参考、哪些能加入我们的设计。新增 [research/external-design-dandelion.md](research/external-design-dandelion.md)：1255 行逐条分类为**已同构 / 建议吸收 / 仅参考 / 不取 / 我们独有**。建议吸收九条（A1–A9）：**冻结分级 hard/soft/float + `freeze_ratio`**（快照必须指认外部依赖档位，浮动引用 `open` 即拒）、**统计纪律五条**（预注册/留出集复用上限/效应量/反例归档/分叉样本不参与选择——H4 的续篇）、**三种重试形态分工**（整轮=决策、分叉=诊断、反事实=归因——落在"time travel 默认重算"上）、冻结环境边界与 `agreement` 指标、写类工具后置状态 write_set、副作用对账闸、删除路径（一删）、语义步身份 step_id、两个轻量纪律（冻结负责人 + 事实带日期等级）。不取的有三条大的：纯文件系统内核（路线 1 已裁决）、Wasm 组件体系（Windows 现实 + C ABI 冻结）、O3 自演化（H6）。反向核对确认我们独有而它整篇没有的：H5/H6/X-14、pending 三态、逆元必填、tick、event-only、提交前可核算。**判据层一行没改**——要进 01 的条目仍标"待确认"，等人类拍板后逐条落。配套：research/README 使用规则补第 6 条（外部事实带日期与等级），并修正第 5 条的判据链接。A.md 本身保持原样。
2026-11-01（续十三）：**明确不做"真删"，因为它就是供给面。** 我上一轮收尾时提了一句"将来可能需要 GDPR 式的确定擦除"，人类的回答是：「**GDPR我不支持的，加上就是供给面。**」这句话是**判据**，不是情绪：一个"把内容真的抹掉"的动作，等于承诺"只要能让系统执行它，内容就从历史里消失"——想翻供的人不需要改历史，只需要调用一次擦除；想毁证的人也一样；而"这条指令被谁、在什么时候执行过"必须留下，那正是这套系统存在的理由。这不是新加的限制，而是把**本来就有的规矩**延伸到内容层：快照链只追加（乱序或断链直接拒绝）、事实链是哈希链（改一条即断链）、对象库只增不改（地址与内容对不上即 `ObjectCorruption`）。所以 `rm` 是**视图层**的操作——它改的是"这个快照里什么看得见"，**不动任何一个字节**；"删了"在这套系统里从来说的是"看不见了"，不是"灰飞烟灭"。落地只是文档（06 §3.6.8 + §7.1 第 24 条）：**不给它留参数位**，不留 `@purge=true` 之类的口子。全仓 557 passed、11 skipped。
2026-11-01（续十二）：**删除改成墓碑：看不见 + 锁住，不是真删。** 人类："不对，让rm语义变更，只是看不到并且锁住，而不是真正删除"，追问后选了「路径占着：普通读写都碰不到，写入报错」。这是**表示**的改动，不是措辞：`delete_path` 以前把那条路径从版本表里**抹掉**，现在留下一个墓碑（`Version.deleted=True`，blob 原样不动）。**看不见**（`read` / `list_dir` / `stat_path` 与以前一致地看不到它）、**锁住**（`write` / `move_path` 到它报 `path_locked`——只隐藏不锁的话，一条 rm 会被下一次写悄无声息地覆盖，"删过"就没留下痕迹）、**可逆**（新增 `restore_path`，内容不用重新提供）。三处判断跟着改：`snapshot_id` 算**完整表**（含墓碑，否则"锁着"与"没这条路径"会是同一个快照）、`paths` / `diff` / 投影只看看得见的（一次删除在 diff 里是 `removed`）、`move_path` 的源**也留墓碑**（否则 `mv a b` 等于把 `a` 悄悄解放了）。**代价不回避**：删掉的路径还占着名字，同名新建必须先 `restore_path`。途中两个真问题：① 我给 `VersionedWorkspace` 加的实例方法叫 `restore`，**遮蔽了类方法 `restore`**（从快照链重建），`persist.open_kernel` 整个挂掉——改名 `restore_path`；② `PathLocked` 一开始落到 `failed`，对外说"执行坏了"，而实际是"这条路径现在不接受写"——补进 `denied + invalid_request` 并给 `path_locked` / `not_deleted` 两个码。新增 `test_kernel_tombstone.py`（23 个）；全仓 **557 passed、11 skipped**，`mypy` 39 文件。
2026-10-31（续十一）：**快照带时间戳，两边能互相换算。** 人类："所以需要时间戳进行定位"，并选了「两者的定位方式要能互相换算」+「先加字段（审计）」但没选时间窗——**时间窗也还是做了**，因为"换算"本来就包含区间。落地：`StateSnapshot.at`（**进 `to_json`，不进 `snapshot_id`**——内容寻址的意义就是同一个 id ↔ 同一份内容；id 里掺时间，同一份内容在两次写入里就会给出两个 id）、`VersionedWorkspace` 收 `clock` 并在**抬高 `ordinal` 的那一下**打点（四个改世界原语都走它，没人能"忘了打点"；`open_kernel` 把**同一个** clock 既给工作区又给内核）、三个定位函数 `at_time`（时刻→快照，空档给前一条）/ `moments`（时间窗，两端含）/ `first_at_or_after`（时刻之后的第一条）。**老记录 `at=None`，不拿文件时间也不拿恢复时刻去补**——那会造出看起来像真的假时间。线上加 `GET /v1/snapshots/at?when=`（参数叫 `when` 不叫 `at`：`at` 在快照行里是结果，在这里是输入）与 `GET /v1/snapshots?since=&until=`；CLI 加 `at` / `between`，`history` 每行带时间。**一条事故**：加 `at` 后 `restore()` 里 `snapshots[0] != workspace.current` 立刻挂了——链头那条空快照的 `at` 是当时的、刚构造的是现在的，改成比 `snapshot_id` 才对；这正是给整个对象做相等比较的代价。新增 `test_kernel_snapshot_time.py`（14 个）+ HTTP 5 个 + CLI 4 个；全仓 **534 passed、11 skipped**，`mypy` 39 文件。
2026-10-30（续十）：**`@from` 落地，只认工作区路径。** 人类两句话定死了范围：「run_exec并不实际存在，只是我的个人存在分类」「@from目前只确定路径文件」。落地 `kernel/content_ref.py`（多段拼接 `@from1=` … `@from10=`、1-based **含两端**的行范围 `a.md:10-20`、段间**直接粘不插分隔符**）+ 注册表新增一列 `Tool.content_meta`（"哪些参数名是正文引用"是**表的知识**，不是 `session.py` 里的硬编码）+ `write` 的解析器改成收元数据（正文与 `@from` **二选一**，同时给是 `conflicting_content`）。**`blob:` 与字面段明确不做**，不是没想好——`@from1=blob:…` 会落到 `path_out_of_scope`，有用例钉住"将来认了 blob 必须改测试"。失败分两层：语法毛病（缺号 / `@from0` / 超 10 段 / 空值 / 二选一）在 `accept()` 里就是 `400 invalid_command`；要与快照对照的毛病（`path_not_found` / `path_out_of_scope` / `line_out_of_range` / `content_not_text`）走 `200 denied` + `reason`，并且**在 `journal.begin` 之前**落定——放到处理器里会让"账上有动作"与"什么都没发生"同时成立。`run_exec` 在 06 里从"设计稿"改成**"不做"**：表里留着它，是为了让"执行类一个工具都没有"看得见。二进制源文件**不用 `errors="replace"`**——那会把二进制悄悄变成一串 U+FFFD。前端补上一直是缺的 `reason` / `replay` 字段并显示"`refusal · reason`"。新增 `tests/test_kernel_content_ref.py`（32 个）+ HTTP 层 6 个；全仓 **505 passed、11 skipped**，`mypy` 39 个源文件，`tsc --noEmit` 通过。

2026-10-30（续九）：**删除落地 + 接口契约写全。** 人类："精简代码，之前的代码删除进行实施"→ 删掉原型 7 个模块（`metronome` / `record` / `io_gate` / `types` / `runners` / `sandbox` / `judgment`，2,467 行、约 4,164 行测试）与四个零调用方模块（`policy` / `replay` / `contracts` / `query`，1,033 行），Python 文件 44 → 33、用例 759 → 317（**306 passed、11 skipped**），提交 `fd0cfa9`。`EvidenceRuleMissing` 留下并搬进 `kernel/evidence.py`。随后人类："按照新接口进行设计"，并选了**只改文档、代码等下一轮**：06 新增 **§3 `edit` 三种形态**（1 唯一匹配替换（Claude Code 式）／2 `insert <path> <line>`，`line=0` 即文件头／3 `edit <path> <line> "text"`）、**§4 大内容只带引用**（`write <path> @from=exec_… | blob:…`，正文不出现在 HTTP body 里）、§1 前缀表补上"设计稿"一列（`list_dir` / `stat_path` / `delete_path` / `move_path` / `copy_path` / `run_exec`）。**代码里一个都还没有**——表里标"设计稿"的行就是证据。文档同步：05 重画成"一套内核"并把删掉的模块写成墓碑（§4.12 / §4.13），§5.1 / §5.2 清空；03 的 L1/L4/L5 行、模块表、§5 判据落点跟着改；01 §6.1 与 04 §4 / §7 里"沿用原型"的说法改成"已搬进 kernel"。

2026-10-30（续八）：**精简：只做零行为变化的减法。** 人类说"pgsql16-18全军覆没，无法下载。先把之前的代码精简任务做完吧"，并在三个选项里选了**只做零行为变化的减法**（契约与返回形状一律不变，测试只增不减）。删掉的东西：`command.to_instruction()`（死代码，还让 `command ⇄ interface` 成环）、`POST /v1/instructions`（兼容别名 = 第二种形状，现在 404 有测试钉住）、`reassay.__init__` 的 16 个 `types` 重导出（同一个 `Tick` / `Instruction` 名字在两处指两个类）、`session.submit` 里手抄三遍的失败处理（收成 `_abort()` 一处）。拆开的东西：`interface.py`（779 → 582）把行与 `to_json` 搬进 `rows.py`（239），于是 `render`/`tui` 不再依赖 `Gateway`；`server.py`（634）拆成 `api.py`（257，路由，无 socket）+ `server.py`（329，传输壳）+ `serve.py`（49，入口，`python -m reassay.kernel.server` 仍可用）；`web/src/main.ts`（652）拆出 `panel.ts`（207，纯 DOM）+ `command.ts`（12，唯一拼指令文本的地方）。新增 `tests/test_module_boundaries.py`（7 条静态约束）。提交 `e46ef64`。

2026-10-30（续七）：**心跳落进 kernel。** 在续六的语义之后落了代码：新增 `kernel/tick.py`（两次一组：**起跳**定快照与读点、**落地**收结果并推 `read_seq`，存储 `ticks.jsonl`，崩溃留下的半拍**如实重建**）；`Gateway` 有了 `liftoff()/land()/current_tick()`，`accept()` 有打开的拍就用**拍初快照**做基线——于是**同一拍里第二次写拿到 `stale_snapshot`**，这就是"每次看起跳"的可测形态；落地后新起跳读到上一拍的读点，可以继续写。HTTP 加 `POST /v1/ticks/liftoff` 与 `/v1/ticks/land`，`GET /v1/view` 多一个 `tick` 字段。全仓 **750 passed、2 skipped**（新增 `test_kernel_tick` 14 个、`test_kernel_tick_server` 6 个），`mypy` 41 个源文件。仍留白：**谁来推拍**（没有调度器）、**中途崩溃是续拍还是作废重跳**（未定，倾向作废重跳）、`read_seq` 还没有可数的对象。

2026-10-30（续六）：**心跳语义写死：两次一组，每次看起跳。** 用户："心跳是两次一组，因此每次都看起跳。"落点：01 §6.1 新增该条（起跳定快照与读点、落地收结果并推 `read_seq`、拍内不改基线、每次取拍初快照），H6 第 5 项与术语表（新增**起跳 / 落地**）同步；02 L3、04 §6、03 留白表跟着改口径。

2026-10-30（续五）：**本机 PostgreSQL 起来过，PG 集成测试全绿；随后连同安装残留一起删掉。** 人类说"postgreSQL 我下载完毕了"。检查发现**官方安装器没有装完**——`initcluster.ps1` 那一步失败，`data/` 没生成、服务也没注册，只剩 `bin/` 与 pgAdmin。后来用它的 `bin/` 在用户态 `initdb` 出 `%USERPROFILE%\pgdata`（18.6、5432、`scram-sha-256`），`tests/test_kernel_pg.py` **10 个全过**（此前一直是 skip）。**安装器失败的真实原因已定位**：它用 `-not $CheckACL` 判空，而安装器传的最后一个参数是 `"0"`，非空字符串取反为假 → 直接 `exit 1`；与空格、中文路径无关（`C:\PostgreSQL\18` 同样失败）。人类决定换 17，于是按"将现有记录全部删除"清掉了 `%USERPROFILE%\pgdata`、`C:\Program Files\PostgreSQL`、`C:\PostgreSQL`、临时安装目录、开始菜单与卸载项。**PG 测试现在回到"无 DSN 即跳过"**，换装好之后设 `REASSAY_TEST_PG_DSN` 即可。

2026-10-30（续四）：**接口收成两个。** 人类要求"对代码进行精简。以及 API 现在可能还是太深了……接口只有：1，前端，将限定操作解析为指令文本。2，后端接入指令文本执行，储存，保证每一步能够复原。"新增 [`06-interface.md`](06-interface.md) 并把实现落地：新增 `kernel/command.py`（与 `bash` **同一份**前缀文法的解析器 + `@名字=值` 元数据）、`session.command_arguments`（前缀表：`read` / `write`）、`Gateway.accept(text, user_id=…)`（**后端五步**：解析 → 翻译 → 钉基线 → 授权 → 记账）。线上只剩 `{user_id, command}`；`POST /v1/commands` 当时是旧 `/v1/instructions` 的别名（**续八已删掉旧路径**）。**前端不再送快照与 CAS 基线**——`web/src/main.ts` 只拼 `write <path> "<content>"`，重试就是把同一段文本再送一次。审计记录多存一个 `command` 字段，**复原一条指令只需那行文本 + 它的快照**。按人类"先不删，只改 API"的要求，§05 的散装清单**一个模块都没删**。全仓 721 个测试（710 passed、11 skipped），`mypy` 40 个源文件，`tsc --noEmit` 与前端构建通过。

2026-10-30（续三）：**模块地图。** 人类要求"按照模块，层级绘制图表。现有散装代码很难受"。新增 [`05-module-map.md`](05-module-map.md)：24 张 Mermaid 图，分五部分——① 总览（三个执行体、两套内核、各层规模）；② 按 02 层级摆放现有模块（**L0 与 L2 是空的，L4 的两个大头不在主路径**）；③ 真实 import 图与一条指令的完整调用链；④ **每个模块内部实现**（kernel 18 处、原型 5 处、web 2 处、桌面壳 1 处）；⑤ 散装清单。**三条要人类看的结论**：`policy` / `replay` / `contracts` / `query` 共 1,233 行没有调用方；`metronome` 那一套 2,469 行仍是"另一套内核"，01 §6.1 的 tick 语义**只存在于其中**；H5 / H6 / X-14 三条现在**没有任何代码在强制**。图全部用真实 Mermaid 11 解析器校验并逐张渲染检查过。**本轮只出图与清单，不改目录**。全仓 698 个测试（696 passed、2 skipped）。

2026-10-30（续二）：**最小工具参数级契约。** 人类要求"给出 read, write, edit 等工具的全部参数，比如 `edit fileA.md line 1-50 "BBB"`"。新增 [`research/minimal-tools-contract.md`](research/minimal-tools-contract.md)：从 Pi 的 `core/tools/*.ts` 与 `truncate.ts` 取一手 schema，给出四个工具的全量字段、硬上限（2000 行 / 50 KiB，与 Pi 同值）、错误码与可重试性。**结论一条需要人类拍板**：`edit` **不加行号参数**——行号在上游截断时会漂移，`old_text` 的唯一性才能判"这段内容确实是我以为的那段"；Pi 也不做，任务分类里把"fuzzy edit matching"列为 "Usually not worth opening"。另记一处会分叉的取舍：契约的 `expected_sha256` 与内核现有的 `expected_blob` 语义不同源，落地前必须二选一。

2026-10-30（续）：**最小工具审计。** 人类要求"严格审计最小的可行工具，参考 PI，dsh 等最小操作起步的 agent 框架"。新增 [`research/minimal-tools-audit.md`](research/minimal-tools-audit.md)：先列判据（H2/H5/H6、X-5/X-6/X-10/X-13 对工具的要求），再取三个参考库的一手事实（Pi 默认 `read`/`bash`/`edit`/`write` 且不逐调用审批；mini-swe-agent 全程只有一个 `bash`、用输出判完成；DSH 的进程内围栏 + 缺后端即拒绝），最后得到四个工具的默认集与三个不取项。同时新增协作 skill [`.dsh/skills/magi-tool-audit`](../.dsh/skills/magi-tool-audit/SKILL.md) 把"约束 → 工具 → 参照"的顺序固定下来。**本轮只出表，不写实现**；三条未答问题（bash 输出怎么过机密、`grep` 要不要、`edit` 要不要读全文）原样留着。

2026-10-30：**九条用户决定落进判据层（不写代码）。** 用户补发九条：机密不可读、内核不可改、Goal/Eval/Policy 后置、executor 等注册表、heartbeat 并发沿用原型、裁决默认给人、time travel 默认重算、权限只有读/写/执行、执行收敛到最小 bash 且 C ABI 冻结。落点：01 新增硬约束 **H5 机密不可读**、**H6 内核不可改**，新增横切 **X-13 / X-14**，新增 **§6.8 议题九** 作为九条的索引表，§8 补 4 条未定（机密范围与维护者、间接读取挡法、最小 bash 形态、tick 粒度索引）；02 补映射行与 L3/L4/L5/L6 的收窄；03 §6 新增 H5/H6/X-14/tick/最小 bash 五行留白；04 补 §7.4（机密）与 §7.5（内核不可改），并把 time travel 方向改成"默认重算"、把 race 反馈降为可选。**kernel 代码本轮未改**；测试仍是 698 个（696 passed、2 skipped）。

2026-10-29（续八）：**纯前端预览骨架 `/preview`。** 左侧 project/session/新建会话，并可切到**工作区时间线**：按 metronome tick 显示当前 project 最近 20 拍，支持 task/intent/标题搜索、今天/7 天/日期/类型筛选，选中看改动文件与读取记录；中间消息流与 composer（provider/model/思考强度/附件），右侧浏览器/任务追踪/任务发布，顶部可切 IDE 模式（文件树/编辑器/终端）。全部是 `web/src/preview/` 里的 mock 数据，不调用后端 API；渲染只读 `PreviewState`、只发 `PreviewAction`，`PreviewStore` 作为以后接后端的稳定边界。现有 `/` 工作台不动，顶栏新增一个预览入口；`/preview` 由静态服务提供别名。`tsc` 与构建通过，浏览器实测覆盖时间线筛选/加载更多/切项目、新建会话、发消息、附件、发布任务、IDE 文件切换。全仓 698 个测试（696 passed、2 skipped）。

2026-10-29（续七）：**任务页 + 执行审计 + 快照 fork 入口。** 浏览器新增「任务」标签页，列出全部 task 及其**全部** execution（不再受 view 的最近 50 条限制）；点单条执行打开完整 instruction（含 arguments）的审计详情。快照文件阅读器可「载入编辑器」，把路径与内容回填 composer，写入仍走 instruction/授权；「Fork」按钮先 checkpoint，再把选中快照开成 `<state>/forks/<name>` 的 detached worktree（名字锁在 forks 目录内）。新增 `GET /v1/tasks/{id}`、`GET /v1/executions/{id}`、`POST /v1/snapshots/{id}/forks`。全仓 697 个测试（695 passed、2 skipped），`mypy` 39 个源文件无错误。

2026-10-29（续六）：**任务/执行索引打通 UI 到执行。** 浏览器顶部可建任务，写入指令带 `task_id`；`Gateway.submit` 在授权之前生成 `execution_id`，denied 也记一条 execution，task 状态由 execution 派生（denied/failed = 失败，hangup = 挂起）。存储是 `<state>/tasks.jsonl` 的 append-only 文本，保留完整 instruction，右栏「执行」显示当前任务记录。executor/workflow 仍未建表。全仓 690 个测试（688 passed、2 skipped），`mypy` 39 个源文件无错误。

2026-10-29（续五）：**功能测试 + 文件/差异查看 + 桌面单实例。** 对真实 HTTP 服务、浏览器 UI（Edge CDP 驱动写入）、TUI 与桌面壳做了端到端功能测试，修了两处传输层缺陷：声明 `Content-Length` 却不发 body 的慢客户端会永久占住线程（现在 30 s 超时 → `408` 并关连接）；未知快照/不存在文件被当成 500（现在 `404`）。浏览器工作台新增**快照内文件只读查看**与**差异逐行对比**（当前与历史快照都走 `/v1/snapshots/{id}/files/{path}`），桌面壳新增**命名 mutex 单实例锁**（第二个实例把已有窗口提到前台后退出）。全仓 684 个测试（682 passed、2 skipped），`mypy` 38 个源文件无错误。

2026-10-29（续四）：**定名 Reassay，全仓改名。** 用户确认采用 `reassay`（查重与定名记录见 [research/naming-candidates.md](research/naming-candidates.md) §8）：PyPI/GitHub/商标三空；语义 = assay（对照标准测定）+ re-（再来一次），对应"固定评测对比 + time travel"。改名按 §6 波及面执行：包 `src/myagi/` → `src/reassay/`、import 全部替换、`MYAGI_*` → `REASSAY_*` 环境变量、`.myagi` → `.reassay` 状态目录（破坏性切换，本机旧目录手工 rename 一次即可）、桌面壳与 web 品牌名、活文档；git trailer 新键 `Reassay-Snapshot:`，**旧键 `MyAgi-Snapshot:` 双读**（改名前的 commit 历史不丢），旧索引文件 `myagi-commits.jsonl` 存在时继续读。`docs/archive/` 与 `docs/specs/` 冻结不动。全仓 670 个测试（670 passed、11 skipped），`mypy` 38 个源文件无错误。

2026-11-02：**Electron 桌面壳替换 Tauri。** `desktop/main.mjs` 用 Electron 拉起 `uv run python -m reassay.kernel --bootstrap-grants`，等 `<state>/server.json` 后 `loadURL`；单实例锁 + 退出 `taskkill /T`。动机：与日后 VS Code / 内嵌浏览器同族 Chromium，并避开 DSH Low IL × WebView2。旧 Tauri/`src-tauri` 已删除。

2026-10-29（续三）：**Tauri 桌面壳（已替换）。** 原用 Tauri 2 + WebView2；见上条 2026-11-02。

2026-10-29（续二）：**本地 HTTP + 浏览器客户端。** 新增 `server.py`（只绑 `127.0.0.1`、Bearer token、Host/Origin 校验、语义结果 200、`dispatch` 与 socket 分离）与 `web/` TypeScript 客户端（历史/差异/事实/待办 + 写入指令 + checkpoint + 竞争反馈重试），视觉沿用 [executor-workbench.html](executor-workbench.html)，截图见 [assets/webui.png](assets/webui.png)。传输按用户决定走本地 HTTP，stdio 后置。kernel 268 个测试（266 passed、2 skipped），全仓 679 个（677 passed、2 skipped），`mypy` 38 个源文件无错误。

2026-10-29（续）：**L6 首个客户端、WAL/checkpoint 分离。** 新增 `Instruction` 线上契约（严格解析，未知字段整体失败）、`Gateway`（装 `grants.jsonl`，默认拒绝）、`ViewState` 与纯渲染器、最小 TUI（`--once` 可测试；`:write`/`:read`/`:diff`/`:checkpoint`/`:retry`）；`Kernel.submit` 改为**先写 WAL、再写台账**，写不进 WAL 抛 `SnapshotPersistFailed`；git commit 改为 `Gateway.checkpoint()` **批量**提交，不按心跳逐个 commit（git commit 存全量快照树）。前端语言按用户意见走 **TypeScript**，Python TUI 只作参考客户端。步骤 7 的 AppContainer 先报 `0x80070005`，定位为 `.venv` 的 Low 完整性标签；改为 Medium 后 profile 与容器进程正向通过，Low IL 仍拒绝并提示修复。kernel 257 个测试（255 passed、2 skipped），全仓 668 个测试（666 passed、2 skipped），`mypy` 37 个源文件无错误。

2026-10-29：**按 04 §9 的步骤 1–6、8–10 落了实现，并补上 race 默认反馈。** kernel 新增 PostgreSQL 三本台账（分区、租约、`SKIP LOCKED` 取件、重启对账）、DSSE/SLSA 证据格式与 bundle 装配、记录-重放、git commit/tree + worktree fork、`TimeTravel` 编排、Cedar 形状的纯 Python 判定引擎（cedarpy 撤出默认路径）、RDCW + USN 被动监控原语、ReFS 块克隆受控原语、DuckDB 只读对账层；CAS/租约竞争返回 typed feedback，模型可受理，不默认升级人类。详细语义与**仍未做**的部分见 [`03-kernel.md`](03-kernel.md) §4/§6/§8。

2026-10-27：**本层级架构设计完成；kernel v0 落地。** 01 新增 §2.8（正确先于经济）、X-12 候选（成本提交前可核算）、§6.1 pending 三态、§6.2 已确认分工（拦截/授权走 OS 层，git 仅候选存史底座）、§6.7 立意（机制默认抄成熟开源实现）、§6.3 第一性立意（不自建数据安全层；守 workplace 可逆 + 外部接口只做 event）、X-1 现实对照（开源框架为推广牺牲可回溯，我们反向）、§2.7 当前建设范围（TUI + web 白名单 agent 管理 + git）；02 新增 §3.1（文件数据库 / GraphQL 半编译两个形态类比及其纪律）、§8（机制选型候选登记表）、L6 收编统一 instruction 入口、映射表去重为"每条来源一次主责"。代码侧新增 [`03-kernel.md`](03-kernel.md) 所描述的纵向切片（`src/reassay/kernel/`）。

2026-10-26：**整套设计文档重来，从需求重新明确开始。**当前先维护独立可读的需求与一份从需求推导的候选架构层级图。

旧的六份（需求 / 设计 / 计划 / 两份设计提案 / 讨论）整体移入
[`archive/2026-10-26-requirements-reset/`](archive/2026-10-26-requirements-reset/)。原因是三件事，不是"写多了"：

1. **四份文档互为依赖。** 需求的每一处实质都指向设计，设计的每一处都指向计划——想读懂一条需求，得开三个文件。
2. **需求是用设计词汇写的。** "数据面 / 行为面"、"两层权限"、"读锁"这些词在需求里没有定义，只在设计里有。于是需求文档**不能单独读通**，作者本人也因此维护不动它。
3. **维护成本落在一个人身上，而这个人不整理文档。** 一份维护不动的文档会漂，然后开始说谎。

重写的验收标准只有一条：**`01-requirements.md` 单独读得通，并且不出现只在设计里才有定义的词。**

---

## 活文件

| 文件 | 是什么 | 稳定性 |
|---|---|---|
| **[01-requirements.md](01-requirements.md)** | **需求**。要什么、凭什么判定、明确不做什么。**判据只写在这里** | 最高；v0.2 草案 |
| [02-architecture.md](02-architecture.md) | **抽象层级与模块边界**。完整需求索引 → 层级映射 → 覆盖缺口检查 → 再决定是否加模块；引用 01，不复制判据 | 候选；随需求修订 |
| [03-kernel.md](03-kernel.md) | **kernel 实现记录**。纵向切片的范围、机制来源、语义决定与留白（v1：PG 台账 / 记录-重放 / git 存史 / naive 判定 / 监控 / 只读对账）；判据仍引用 01 | 实现中；留白见文内 |
| [04-design.md](04-design.md) | **机制组装设计（路线 1：git 存史 + PostgreSQL 台账）**。time travel 七原语的机制选型、台账落地方案、生长顺序；引用 01/02 与 research/ 证据，不复制判据 | 候选；路线已由用户批准（2026-10-28），文档待人类批准 |
| [05-module-map.md](05-module-map.md) | **模块地图**。按层摆放现有模块、真实 import 图、每个模块内部实现、散装清单；**只描述现状，不承诺方向** | 低——会随代码过期；§7 写了怎么自查 |
| [06-interface.md](06-interface.md) | **接口**。只有两个：前端产指令文本、后端接指令文本。文法、前缀参数表、后端五步、可复原的依据 | 高——接口变了先改这里 |
| [executor-workbench.html](executor-workbench.html) | **桌面开发者工作区 + 任务对话原型**。log 搜索、time travel、代码 blame、组件回测与 step fork；窄屏默认进入待办/任务界面 | 设计提案；不是需求判据或已定交互语义 |
| [design-space.html](design-space.html) | **交互式视觉入口**。Mermaid 层级图、按层需求映射、确认/候选/未决过滤 | **暂落后于 02**（2026-10-27 的增量未入），待重新生成；不是判据来源 |
| [REFERENCE.md](REFERENCE.md) | **外部调研报告**。组件化 vs 插件、快照复现的证据基础 | 低——外部事实会过期；与 research/ 同类，只是未移入 |
| [A.md](A.md) | **外部设计报告**（kimi 2.6 + opencode 的 dandelion 设计，2026-10-28）。评审与吸收建议见 [research/external-design-dandelion.md](research/external-design-dandelion.md)；文件本身保持原样 | 低——外部输入，只作评审对象 |
| [assets/](assets/README.md) | **截图索引**。工作台、预览骨架、桌面壳 | 低——截图会落后于代码 |
| **[design/](design/README.md)** | **外包 UI/UX 协作工作区**（brief / faces / constraints / deliverables）。产品界面英文；**Assay 禁止沿用 legacy `/` ops 视觉** | 外包协作；与 01 判据正交 |
| [research/](research/README.md) | **证据**。外部实践、模块对照、沙箱选型、**最小工具审计** | 低——外部事实会过期 |
| [testing/](testing/README.md) | **方法**。fuzz + 环复杂度 + mutation | 中 |
| [specs/](specs/README.md) | 早期候选形态，**不采纳**，只作追溯 | 冻结 |
| [archive/](archive/README.md) | 历史版本，**只读** | 冻结 |

执行计划当前**没有活文件**。`02-architecture.md` 只建立从需求到抽象职责的可讨论映射，不冻结对象模型、接口、实现或技术选型；机制组装与选型见 `04-design.md`（2026-10-28 用户授权先行写出，01 判据稳定后仍需回头复核其映射）。
`03-kernel.md` 是**实现记录**，不是需求判据，也不是冻结的详细设计：它只说明 kernel 落了 02 的哪一小块、04 的哪几步、哪些地方明确留白。
`05-module-map.md` 是**代码现状的图**，不是设计：它按 02 的层级摆放**现在已经存在的文件**，并列出散装之处；目录重排尚未发生，§5 的清单等人类拍板（2026-10-30 的减法已在 §5.4 / §5.5 标"已处理"，并重测了全部规模数字）。
`06-interface.md` 是**接口契约**：文字层只有两个接口（前端产指令文本、后端接指令文本），前端不送快照、不送来源；旧 `/v1/instructions` 已于 2026-10-30 删除，§5 记了那一轮精简删了什么。

---

## 规矩

1. **判据只写一处**（`01-requirements.md`）。其他地方引用编号，不复制内容——这个仓库因为两处重述漂移丢过内容。
2. **`archive/` 只读。** 要改观点改活文件；引用归档内容时必须说明它**已被取代**。
3. **活文件不引用归档文件的章节号。** 归档已冻结，章节号迟早对不上；要么引用文件，要么把需要的内容重新写清楚。
4. 新增文档前先问：**能不能并进 `01`？** 需求判据留在 `01`；只有当内容回答的是不同问题（如职责层级，而非“要什么”）才单独成文。这个仓库曾经有 12 份架构文档，其中 6 份在讲同一件事。
