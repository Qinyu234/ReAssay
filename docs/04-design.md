# Reassay 机制组装设计：路线 1「领域专家全席」

**更新：** 2026-10-29
**状态：** **候选设计，待人类批准。** 未批准前不是实现承诺。
**依据：** [01-requirements.md](01-requirements.md)（判据）、[02-architecture.md](02-architecture.md)（层级与映射）、[03-kernel.md](03-kernel.md)（kernel 现状）、[research/](research/README.md) 十份实证。
**路线裁决（用户，2026-10-28）**：三条组装路线中选定**路线 1（git 存史 + PostgreSQL 台账）**；确认**接受本机 PostgreSQL 服务（PGlite 作降级）**；并授权："脊柱我没有听懂，你按照你的专家意见构建，只要优化性优先即可。"
**两处补充（用户，2026-10-29）**：① **cedarpy 因社区维护与绑定层风险，可能改为 naive 自研判定引擎**（§7.1）；② **race 的默认接收者是反馈，不是人类；模型可以受理**（§4/§5.4）。
**作者裁量说明：** §2.6（最小核心）用户未确认，保持候选，本设计**按它推进**；§3.1"没有 schema/事务/索引"纪律的局部让渡范围是**作者的判断**（见 §5.2 圈定），待人类复核。凡作者判断处均标"**我的判断**"。

---

## 1. 意图与为什么

Reassay 的第一目标是**可优化性**（X-1）。优化循环（Goal / Eval / Policy，H4）本质是一台实验机：**从任意历史状态 fork 一份、换策略跑、对比、失败就回滚**。这台实验机的底座就是 time travel——所以 time travel 是第一公民，其余层是它的支撑件。

"最小内核生长"（用户对 agent 的认知）：内核 = 目标 + 授权边界 + 指认快照（01 §2.6 候选）；其余一切按真实需求生长，每长一步必须过 X-9 举证责任。

本设计回答一个问题：**用哪些成熟技术把这些东西拼起来，我们只写语义。** 搜索原则（用户 2026-10-28）：广泛搜索、不重复造轮子、开源 + OS 原生/通用能力优先、SQL 优先 PostgreSQL、选"该领域的专家"工具。证据全部在 [research/](research/README.md)，本文件不复制证据，只引用。

**一句话设计**：*git 负责"世界是什么样"，PostgreSQL 负责"发生过什么"，自研 naive 判定引擎（Cedar 形状）/AppContainer 负责"允许做什么"，sigstore/时间戳负责"凭什么信"，DuckDB 负责"随便查"——五个领域专家各管一段，Reassay 自己只写语义与编排。*

## 2. 目标、非目标、反目标

**目标**

1. 钉住 time travel 七原语各自抄哪个成熟机制、哪些语义是内核必须（§4）。
2. 三本台账（动作 / 事实 / 预算）在 PostgreSQL 上的落地方案，包括 03 §4.1 崩溃原子性留白的解法（§5）。
3. L3（pending 收敛）、L4（Grant 判定与 OS 兜底）、验证平面（H1 证据链）的机制选型（§6–§8）。
4. 给出最小内核的生长顺序与每步停止阈值（§9）。

**非目标**

- 不改 01 的任何判据；不动 02 的层级结构（L0–L6 映射不变）。
- 不设计对象模型的完整字段；不选 Eval 具体形态（01 §8.1 未定）；不设计 TUI/web（01 §6.6 留白）；不选批参数（01 §6.1 未定）。
- 不写实现细节（函数签名、表 DDL 最终版）；那是执行计划的事。

**反目标（技术上做成了，也算失败）**

1. **PG 的 schema 摊进产品语义。** 产品语义是"文件树 + 快照 + 事实文件"，必须仍可 `git cat-file`、可 grep、可编辑器直读；PG 只装台账。若某天"查事实必须连数据库"，本项目失败。
2. **任何 agent 专用框架进入运行时依赖。** Temporal/Hatchet/EventStore 等只贡献语义；装进依赖树即失败。
3. **冲突语义退化成"后写覆盖"或 CRDT 自动合并。** 01 §6.2 已确认"冲突 = 暂停 + 双方审计"，这条不能用成熟机制"顺手解决"。
4. **为完整而抽象。** 每一个引入的机制都必须对应一条可判定需求或一个真实留白；否则宁可不引入。

## 3. 约束（全部来自 01，不复制正文）

H1–H4 四条硬约束；X-1–X-12（X-12 仍候选）；§2.8 正确先于经济、成本提交前可核算；§6.2 已确认分工（I/O 拦截与授权强制是 OS 层能力；git 仅候选寻址/存史底座）；§6.3 第一性立意（守住 workplace 可逆 + 外部接口只做 event，不自建数据安全层）；§6.7 机制默认抄成熟开源；§2.4 Dandelion（工具与权限都最小，举证责任在提出者）。

**平台事实**（[windows-mechanisms.md](research/windows-mechanisms.md) §0）：本机 Windows 11 build 26300、**Home 中国版**（ReFS 建卷能力存疑）、无 ReFS 卷、venv CPython 3.12.14（PGlite 的 Python 形态需 ≥3.14）、USN 非管理员可读、`processmodel.dll` 存在（CreateProcessInSandbox 可用但实验性）。

## 4. time travel 脊柱（第一公民）

**平话版**（用户说没听懂脊柱，这里说人话）：优化循环要做实验——"回到三天前那个状态，换个策略再跑一遍，看结果好坏"。支撑这句话的一共有七件事：①指认状态（git 哈希）；②从历史 fork 一份出来干活（git worktree；物化加速用 ReFS 克隆，按需）；③每次写都能单独撤销（抄 jj 的 undo 语义）；④**重放**——把模型当时的原始回复存下来，重跑时直接回放，不再花推理费（与推理确定性无关，Windows 短板不阻碍）；⑤**重算**——真要用新策略重新推理时的确定性（仅自托管模型可控，留白）；⑥补偿——外部副作用的撤销（saga 三纪律 + 逆元）；⑦冲突——"暂停 + 双方审计"的编排语义，**这是全系统唯一必须自研的语义**，零件全是现成的。

**2026-10-30 方向校正（用户）**：**time travel 基本都是重算的，不会经常有快照，除非你全部操作都是不可逆。** 所以上面七件事里，④重放从"主干"降为**可选配件**（省推理费时才用），⑤重算才是主干；"不经常有快照"直接推翻了"每拍一快照"在时间维度上的默认形态——快照只为不可逆操作保留。**这条校正尚未落到代码**：`gateway.checkpoint()` 仍是手动/前端触发；更彻底的是，**`replay.py` 本身已在 2026-10-30 删掉**——"重放"现在只剩 `time_travel` 的 commit/fork/undo 与"把原始指令文本再送一次"，重算分支仍然没有。

| 原语 | 抄谁 | 内核/配件 | 证据 |
|---|---|---|---|
| 指认 | git object model（已有）+ dulwich（packfile 候选） | 语义内核；存储配件 | [windows-mechanisms](research/windows-mechanisms.md) §4 |
| fork | git worktree（`add --detach`）；物化 = ReFS block cloning（唯一非管理员、需 ReFS 卷，Home 版建卷待实测） | 语义内核；机制配件 | [vcs-and-replay](research/vcs-and-replay.md) §2、[windows-mechanisms](research/windows-mechanisms.md) §7.4 |
| 撤销 | jj op-log 语义：undo=反操作；`--at-op` 读/继续写 | 语义内核 | [vcs-and-replay](research/vcs-and-replay.md) §1、[time-travel-primitives](research/time-travel-primitives.md) §7 |
| 重放（不重算） | 存**原始 wire JSON** + vcrpy 式替换；DFAH 三粒度报告 | 记录内核（X-10）；引擎配件 | [time-travel-primitives](research/time-travel-primitives.md) §1 |
| 重算 | batch-invariance（仅自托管可控）；TTD 只读取证 | 配件；"是否允许重算"=快照显式属性 | 同上 §2 |
| 补偿 | saga 三纪律（补偿先注册/逆序/幂等）+ Planarian 补偿日志语义；**补偿动作本身也要授权**（H2，自研点） | 逆元声明内核；执行配件 | 同上 §3 |
| 差分缓存 | LangGraph DeltaChannel 语义（reducer 契约写进实现，不是文档） | 配件 | 同上 §4 |
| 冲突 | 暂停+审计**自研**；race 默认 typed feedback 回发起方（模型可受理） | 语义内核；仲裁配件 | 同上 §5 |

**关键推论（这是本设计最"惊讶"的结论）**：time travel 为第一公民，恰恰**不需要任何 time travel 专用技术**——七原语全部落在 git/jj 语义、OS 原生件、通用基础件上；进程级 C/R（CRIU/DeltaBox/Planarian/TTD）在 Windows 上或没有或不适配，但**优化循环根本不依赖它**（重放与推理确定性无关）。

## 5. L5 台账：PostgreSQL 承接"发生过什么"

### 5.1 分工

| 数据 | 存放 | 理由 |
|---|---|---|
| 文件树内容 | git 对象库（现有，dulwich 补 packfile） | 内容寻址、可 cat-file、可 grep——产品语义 |
| 快照指针链 | **git commit 链（权威）**；PG `snapshots` 表为其索引镜像 | 见下"权威方向" |
| 事实链 | PG `facts` 表（OBSERVATION / EXECUTION / VERIFICATION，哈希链字段保留） | 高频追加 + 查询 |
| 动作台账 | PG `actions` 表（三态 + **lease** 字段） | SKIP LOCKED 取件、重启对账 |
| 预算台账 | PG `budget` 表 | X-12 核算与对账 |

**权威方向（我的判断）**：**git checkpoint 是权威存史，PG 是台账与索引镜像**——快照链就是 git commit 链。这要求新增 commit/tree 写入（kernel v0 只有 loose blob；dulwich 承担），而 commit 写入也正是 §4 fork 原语（git worktree）的**前提**，无论走哪条解读都要长，不存在额外成本。权威方向单向 **git → PG**：`snapshots` 表可由对象库重放重建，PG 可整体删除重建而不丢真相。Timeline/CLI 读路径：文件 + git 对象直读**不依赖 PG**（无 PG 仍可读全部历史），PG 只为查询加速——由此守住反目标 1。

**WAL 与 checkpoint 分开（2026-10-29 用户校正）**：git commit 存的是**全量快照树**（tree/blob 对象按内容复用，但每个 commit 仍指向一条完整树），**不能按心跳逐次提交**。因此把"写入落盘"和"git 存史"拆成两层：

| 层 | 何时写 | 形态 | 作用 |
|---|---|---|---|
| **WAL** | 每次写成功 | `snapshots.jsonl` 追加一行 + fsync | 逐字快照，崩溃后能恢复到最后一次写 |
| **checkpoint** | 显式调用 / 批边界 / 空闲 | `Gateway.checkpoint()`，把 WAL 里未提交的快照**按序批量**写成 commit | 可 fork、可 cat-file 的权威历史 |

于是"每次心跳都 commit"在结构上被排除；恢复 = 最近 checkpoint + WAL 尾部。权威方向因此精确为：**checkpoint 之前，WAL 是唯一真相；checkpoint 之后，git 是唯一真相**。这不是两个真相源，而是同一链条上的"已发布/未发布"两段。

### 5.2 §3.1 纪律的圈定（**我的判断，待人类复核**）

用户未确认 §3.1 的让渡。我的圈定：**让渡只发生在台账实现层，且范围显式**——

1. **一致性单位仍是快照，不是事务**。PG 事务只保证"单条台账记录完整落盘"，不代表任何产品级事务。
2. **产品结构不进 schema**。三表的**结构字段**（id、类型、时间、快照引用、lease、状态）显式列；**载荷**一律 JSONB（对应 X-3"每条记录自带完整来源"，用 GIN 索引可查）。
3. **"文件树就是数据库"对用户可见面不变**。事实文件仍可导出为 JSONL 直读；PG 是索引与原子性的实现，不是产品语义的新主人。
4. 违例即失败：若设计过程中发现某个产品语义只能靠 PG 专属特性表达，回到本表重新圈定，而不是默默扩大。

### 5.3 崩溃原子性留白（03 §4.1）的解法

03 明写"快照落盘和事实落盘还不是一个原子操作"。本设计不做跨存储事务，而是把写入拆成一个**可恢复的顺序**，并显式承认窗口：

- **快照指针 = checkpoint commit 对象本身**（内容寻址、不可变、幂等）；
- **写入顺序固定**：先追加 WAL（fsync），再在**单个 PG 事务**内写 facts/actions 行（引用快照 id）；
- **checkpoint 独立**：之后由 `Gateway.checkpoint()` 把 WAL 里未发布的快照批量写成 commit。

崩溃只可能留下两种状态：**WAL 已写、台账未写**（台账缺一条，WAL 有快照）或 **WAL 有尾部、checkpoint 未覆盖**（git 少几个 commit，WAL 有逐字快照）。两者都能由"WAL 尾部 + 快照 id 校验"补齐；不会再出现"台账说成功、任何存储里都没有这个快照"。

**撤回一句旧判断**：先前写的"commit 即指针，指针双写不一致不存在"只在"每次写都 commit"的前提下成立；按心跳逐次 commit 不成立，所以这里改成"WAL + 批量 checkpoint + 明确窗口"。（对照 [storage-engines](research/storage-engines.md) §5 的 Redis AOF manifest：那里"一次改名"解决原子点；这里用"WAL 先行 + checkpoint 补齐"解决。）

### 5.4 pending 收敛（03 §6 留白）

- `actions` 表带 `lease_until`；取件 = `SELECT ... FOR UPDATE SKIP LOCKED` + 事务内更新 lease（[durable-execution](research/durable-execution.md) §1）。
- 重启对账 = 扫 `status=pending AND lease_until < now()` 的动作，按 Temporal start-to-close timeout 语义收敛（对账重试 / 标失败 / 留 pending，分流规则是实现细节）。
- **保留 03 §3 语义决定 6：取消不收敛、留 pending**。与 Temporal"取消最终收敛为 failure"的分歧显式保留我们的语义。
- **race 默认反馈（2026-10-29 补充，2026-10-30 降级为可选）**：CAS/租约竞争不默认升级给人类。失败的一侧拿到 typed feedback：期望值、实际值、基线快照、当前快照、是否可重试；由发起方（可以是 model）受理并重试。只有反馈无法收敛、或涉及不可逆外部效应时，才进入"暂停 + 双方审计"。

> **2026-10-30 优先级反转**（01 X-14）：**目前的做法是报错给人类，有要求再裁决。** 所以本节描述的 typed feedback 路径**不是默认**；默认是把情况报给人并等人决定。feedback 保留为"人类已授权发起方自行收敛"时的优化路径。这不是推翻上面的语义，是改默认值。

- **待裁决通道（X-14）**：需要一条"报错给人"的通道——待裁决的记录（谁在等、等什么、可选什么）与呈现面。**未设计**：现在只有 `ConflictFeedback` + 前端「重试」按钮，方向正好相反（03 §6）。

### 5.5 等待解释与归档

- `LISTEN/NOTIFY`（pg_notify）+ psycopg3 `conn.notifies()`：节拍器唤醒与"解释为什么这次等待了"（01 §6.1）。
- 声明式分区：台账按时间 RANGE 分区，旧分区 `detach` 即归档——"长间隔归档不拖慢高频写"（01 §6.2）。
- **PGlite 降级**（用户已确认接受本机 PG 服务，PGlite 作降级）：仅测试/CLI 场景；降级模式下无 pg_notify → 轮询，且需 Python ≥3.14。降级不改变任何语义。
- **PG 版本与安装方式不写死**（2026-10-30）：表结构只用 16 与 18 共有的特性，16 / 17 / 18 都跑得通，本机装哪个版本、装在哪由使用者决定；`REASSAY_TEST_PG_DSN` 一设，同一批测试就跑。18 的官方安装器在本机 `initcluster.ps1` 上有 bug（参数判空写法与安装器传参不一致），见 [03 §7](03-kernel.md)。

### 5.6 只读对账面

DuckDB v2.0（MIT）作为只读查询层：对账、timeline 批量查询直接对导出的 JSONL/Parquet 跑 SQL，**不进入写入路径**。写入层选型因此与查询层解耦（[storage-engines](research/storage-engines.md) §7）。

## 6. L3 控制协调

- **心跳：两次一组**（01 §6.1，用户 2026-10-30）——**起跳**定快照与读点，**落地**收结果并推进 `read_seq`；**每一次都看起跳**，拍内不改基线。落在本层就是"一拍两半"的调度骨架：起跳写快照、排批、落地对账；内核里还没有 tick，见 03 §6。
- 三态状态机、幂等、失败分流：抄 Temporal 5 条语义（start-to-close 超时即对账、async completion 的 task token、heartbeat 换取消、独立 ID 空间 dedup、non-retryable 分流）；持久化落 §5.4 的 PG actions 表。
- 两层批：外层冻结、内层三态；状态词汇抄 OpenAI Batch 8 态 / Anthropic 逐条 succeeded-errored-expired（[durable-execution](research/durable-execution.md) §6）。批参数（水位、大小）仍留白（01 §6.1 未定）。
- **不装任何 durable 服务**（Temporal server、Hatchet、DBOS、Restate、Inngest 全部出局——服务底座与 L5 冲突或许可证出局）。

## 7. L4 能力、授权与效应边界

### 7.1 Grant 判定引擎：naive 自研（**用户补充，2026-10-29**）

**裁决变化**：原方案"Cedar + cedarpy"撤回默认路径。理由（用户）：cedarpy 是社区维护，且绑定层有漏洞风险；判定引擎不能把安全边界押在一个维护不稳的 PyO3 绑定上。

- **默认路径**：实现 **Cedar 形状的纯 Python 子集**——principal / action / resource / context、`permit` / `forbid`、默认 deny、forbid 覆盖 permit、模板链接=可撤销授权。语义照抄，代码可审阅、可测试、无二进制绑定。
- **不追求完整 Cedar**：不实现完整表达式语言、形式化验证、批量授权、官方 corpus。schema 校验只做能力名/版本/路径前缀。
- **可替换性**：Cedar/OPA 仍可作为外部判定器接回（`opa eval` 子进程或 WASM），但**不是默认依赖**；判定引擎与策略内容分离（02 §6）。
- **风险处置**：naive 引擎的规则语法必须显式版本化；规则变更要留事实记录；不能把"判定器简单"解释成"策略安全"。
- 注意区分：**判定引擎不是授权策略**。谁在什么条件下发 grant 仍是 01 §6.3 的未定项；naive 引擎只回答"规则写出来之后怎么判"。

### 7.2 OS 兜底（01 §6.2 已确认走 OS 层）

- 主路线：**AppContainer**（成熟；纯 Python ctypes 可行，参照 QwenPaw 44KB 实现；已知 partial——硬链接等别名逃逸，DSH 同结论）。文件面 = container SID 的 ACL；网络面 = capability SID（`internetClient` = "这一次可以联网"）。
- 升级口：**实验性 `CreateProcessInSandbox`**（本机 processmodel.dll 存在；声明式 FlatBuffer 规格，schema 已定位 microsoft/mxc；"解析不出 capability 整体失败"与"缺策略≠授权"同构）。**实验性 API 不进入默认路径**，作为可选 backend 待其转正。
- AppContainer profile **实测（2026-10-29）**：`0x80070005` 的根因是**调用进程 Low 完整性**（`.venv` 带 Low 标签），不是 API 不可用。改为 Medium+ 后 `CreateAppContainerProfile` 与带 security capabilities 的 `CreateProcess` 均成功；容器内 `echo > out.txt` 与超时终止用例通过。**结论：修调用上下文，而不是维持不可用**；仍保留"不可用即拒绝"作为缺省。
- **缺省隔离（我的判断）**：步骤 7 上线前，执行缺省行为**维持现状**——无 OS 后端即拒绝执行（`SandboxUnavailableError`），唯一例外是显式 `DANGER_FULL_ACCESS`；当前建设范围（01 §2.7：TUI + web 白名单 agent 管理 + git）全部走进程内路径，不经过 shell 执行，所以"没有边界就不跑"（[sandbox-options](research/sandbox-options.md) §4 选项 A）足以覆盖。步骤 7 因此是**任何"执行外部命令"能力的前置闸门**，不是后期加固；AppContainer profile 权限实测进入其前置清单。AppContainer"部分强制"（硬链接等别名逃逸）是否可接受，属 01 §6.3 已登记的未定项（需能负责的人），本设计不代答。

### 7.3 Registry

- 抄 MCP 2025-06-18 修订的 **tool annotations**（readOnlyHint/destructiveHint/idempotentHint/openWorldHint）+ outputSchema 形状；**逆元字段必填**（saga 三纪律进注册契约：补偿先注册、失败逆序、补偿幂等）。无逆元者不注册进统一 I/O（01 §2.7 已定）。
- "请求更多权限"的交互形状参考 MCP elicitation（语义参考，不照搬）。
- **executor 等这张表**（用户，2026-10-30）：executor 的形态**不单独设计**，等注册表落地后再定。现在 task 只是 execution 索引（03 §4.17）；task/executor 的命名问题（01 §8.4）因此被推迟。
- **权限只有三类**（用户，2026-10-30）：读、写、执行。注册项的能力声明必须落到这三类之一；机密不是第四类，是读上的拒绝带（§7.4）。
- **执行能力只有最小 bash 路径**（用户，2026-10-30）：不展开命令白名单语言，不引入 exec 能力树。注册表里"执行"这一项就是最小 bash，形态与拦截环节待定（01 §8.12）。
- **`bash` 是名义工具，不是 shell**（用户，2026-10-30）：模型写的 `command` 只是**声明**，永远不到达 OS。流水线固定为 **解析（纯函数）→ 查注册表 → 授权 → 执行注册项 argv（`shell=False`）→ 入 OBSERVATION**。解析不出来即 `denied`（不兜底到 shell）；不在注册表即 `denied` + `not_registered`。注册表**静态**，随代码版本走，不做运行时动态注册（用户对"动态注册表"的反感见 [external-practice](research/external-practice.md) §2，也是 H6 的直接理由）。**这条把"执行"这一项从"权限判断"降级成"翻译 + 查表"**——模型能影响的最多只是参数值。环境变量另按 Codex 的 `shell_environment_policy` 擦（默认删名称含 `KEY`/`SECRET`/`TOKEN`），否则子进程继承的凭据就是 H5 的执行侧漏洞。
- **工具环境（"给模型包一层"）**（2026-10-30，[research/tool-environment.md](research/tool-environment.md)）：模型只看见**固定的五个工具**（`read` / `write` / `edit` / `bash` / `todo`），看不见宿主路径、真实进程与环境变量；调用是**原生 tool call**，不是文本命令。**`bash` 只认一条有限文法**（`prog arg arg…`，拒绝管道/重定向/命令替换/通配），解析失败即拒绝，执行的是注册项 argv。
  **虚与实必须分开**：**表示层可以虚**（路径、文件内容、目录树、命令语义都可由我们重新定义），**效应层必须实**（进程真的起了、字节真的写了、网络真的发出去了，就不能假装没发生）——后者是 H1 的地基。允许清单、可逆性与禁止项见该文件 §5。

### 7.4 机密不可读（H5，2026-10-30 新增）

**用户原话**："机密不可读，比如密钥，keys，内部数据等，不过这个很难做就是了。"

- **它是什么**：不是第四类权限，是**读能力上的拒绝带**。判定发生在**读的入口**，不在写入之后清洗（01 X-13）。
- **为什么难（设计必须承认的三点）**：
  1. **间接读取**——`cat`、`grep -r`、报错堆栈、`ls -la`、`git log -p` 都能把机密带出来。单文件判断挡不住组合命令。
  2. **收不回来**——机密一旦进上下文，删除也没用（§6.5 的破坏范围可枚举，但不可逆）。
  3. **范围是数据**——谁写机密清单、谁改、怎么审，和"谁发 grant"（§7.1）是同一类问题，需要能负责的人。
- **最小可执行形态**：点在读入口 + 范围是数据 + 命中留痕 + 挡不住的面显式列出。**不承诺零泄漏**（01 §7 已把"保证机密零泄漏"列为不做项）。
- **五个泄漏面各自在哪挡**：真读能力（拒绝）、bash 输出（过滤后再进记录）、快照收录（默认不收）、事实落盘（挡在哈希链之前，因为追加式删不掉）、只读文件路由（同一范围）。
- **本文件不选实现**：输出层过滤 vs 执行层沙箱，两种挡法未比较（01 §8.11）；AppContainer 的文件面/网络面也还没完整验证。**在设计层只钉"在哪挡"，不钉"怎么挡"**。

### 7.5 内核不可改（H6，2026-10-30 新增）

**用户原话**："内核不可改。"

- **不可改的五项**（01 §3 H6）：授权判定、WAL→台账→事实的写序与 checkpoint 批量语义、事实链、CAS 写入、tick 粒度。
- **合法改法只有一条**：改代码 + 人类提交 + 测试通过。运行期的 grant、配置、策略、插件都**不是**改法。
- **和可替换性的界线**：可替换的是**实现**（PG ↔ JSONL、git ↔ 其他存史后端），不可变的是**语义**。这条线与 R-4.3（粒度）不冲突：R-4.3 说的是"换一部分不动其余"，H6 说的是"换可以，语义不能变"。
- **它需要一条检查，不是一句纪律**：需要在全部入口上遍历"有没有不经过改代码就能让这五项之一变形的路径"。**这条检查还没有设计**（03 §6）。
- **为什么它算地基**：地基不是"写好了"，是"**改不动**"。一个能靠 grant 关掉默认拒绝的系统，等于没有默认拒绝。

### 7.6 编译层与 macro（用户，2026-10-30）

**用户原话**："分层，首先是对于输出进行工具解析的情况，然后 compiler 变为更原子的操作进行，只是标注上用 macro 封装。工具解析就用 bash 的同款解析技术，前缀命令，然后看参数。"

- **四层**：解析（纯函数，只分词）→ 编译（macro 展开成原子操作，只做语法映射）→ 授权（逐条原子操作判，H2）→ 执行（跑注册项 / 写快照）。
- **一套解析器管所有工具**：前缀 + 参数，与 `bash` 同一份文法。`read` / `write` / `edit` 不再是独立工具，是前缀。
- **macro 只是标注**：声明"这条命令等于哪几条原子操作"，不含代码、不含分支、不含权限判断。
- **原子操作目录只有九个**（读四、写四、执行一）：`read_file` / `list_dir` / `stat_path` / `write_file` / `delete_path` / `move_path` / `copy_path` / `run_exec` / `record_state`。**内核认识的动词就这么多。**
- **已定的归类**（用户 2026-10-30）：`ls` = 读；`todo` 编译后写进文件、可注册、权限类为"无"；**注册即默认开启**；语言只支持 **Python 3 / Rust / TypeScript / Java / Go** 的编译器与库。
- **仍未定**：`grep` 要不要注册（分层已暴露它的三种形状）；`pytest sub/` 这类调用的读权限归属；命令输出怎么过机密。
- 详见 [research/compiler-layer.md](research/compiler-layer.md)。

### 7.7 可逆 buffer（用户，2026-10-30）

**用户原话**：**"这些全部都很容易可逆，所以我们设置一个 buffer，保留参数让操作可以被可逆"**；校正两次：**"是准许的延迟，超时拒绝接受"**；**"不是，我只是说这是一个只保留一段时间的 buffer"**。
（用户原本举的名字是举例，已弃用；本设计按功能叫**可逆 buffer**。）

**这条很小，别做大**。前两版我把它写成了一整套"录取 / 超时拒绝 / 关窗提交"，那是过度设计。收回来只有一条：

- **它只保留参数，保留一段固定的时间，过期就丢。**
- 它**不判定**录取、拒绝、提交——那些是执行层的语义。
- 过期只影响"**还没执行**"的部分；**已经执行**的撤销走快照/逆元（X-6、01 §6.2），**不归它管**。
- **不进 buffer 的**：`read_file` / `list_dir` / `stat_path`（没有要撤的）、**`run_exec`**（进程起过就不可逆，保留参数也没用）。
- **期限**：**人定的常量**，不按实测延迟自适应。
- **代码命名**：用 `reversible_buffer`；**不要用 `xmin`**——那是 PostgreSQL MVCC 的事务 id 下界，而台账就在 PG 上。

**用户原话**："内核不可改。"

- **不可改的五项**（01 §3 H6）：授权判定、WAL→台账→事实的写序与 checkpoint 批量语义、事实链、CAS 写入、tick 粒度。
- **合法改法只有一条**：改代码 + 人类提交 + 测试通过。运行期的 grant、配置、策略、插件都**不是**改法。
- **和可替换性的界线**：可替换的是**实现**（PG ↔ JSONL、git ↔ 其他存史后端），不可变的是**语义**。这条线与 R-4.3（粒度）不冲突：R-4.3 说的是"换一部分不动其余"，H6 说的是"换可以，语义不能变"。
- **它需要一条检查，不是一句纪律**：需要在全部入口上遍历"有没有不经过改代码就能让这五项之一变形的路径"。**这条检查还没有设计**（03 §6）。
- **为什么它算地基**：地基不是"写好了"，是"**改不动**"。一个能靠 grant 关掉默认拒绝的系统，等于没有默认拒绝。

## 8. 验证平面：H1 证据链

**R-3.2 现状与分期（我的判断）**：01 §5 标 R-3.2"当前状态：未满足"，但 03 §5 表明 kernel v0 已有结构性判定边界（EXECUTION/VERIFICATION 分离、evidence 只返回结构结论、mutation 可杀）。据此分期：**进程内判定点已存在**，本设计把它继续钉成结构；**格式级证据**（DSSE 字段进 facts 表）随步骤 1 落；**签名 / 时间戳 / 布局验证管线**属"拿给外部看"场景，留步骤 8 阈值触发。in-toto layout/link 的语义形状（授权矩阵 + 独立证据条目 + 产物规则）作为判定点的数据结构形状**从早期采用**，不等到外部需求出现。

- **记录格式**：Record 的证据字段抄 **DSSE 信封**（PAE + payloadType + payload + signatures）+ SLSA provenance v1.2 字段语义（subject+digest、resolvedDependencies）。语义注意：H1 要求证据独立于模型陈述，对应物是"签名者 ≠ 被证明的陈述者"，不引入 SLSA 的 builder.id 信任集中点。
- **签名与验证**：sigstore-python 4.5.1（Apache-2.0，Windows CI）的 bundle 概念；本地单机用**显式密钥模式**（keyless OIDC 无 CI 身份时不可用）。
- **时间戳**：RFC 3161，Python 库 rfc3161ng（MIT，本机无系统 openssl）；只对**批量记录文件的哈希**盖一次戳（freetsa 官方推荐聚合做法）；TSA 证书 pin 后离线可验。
- **结构性判定点（R-3.2）**：抄 in-toto 的 layout/link 语义——授权矩阵 + 独立签名证据条目 + 产物规则（CREATE/DELETE/MODIFY/ALLOW/DISALLOW/REQUIRE/MATCH）。只抄语义（其 Python 实现无 Windows 支持）。
- **成本计量**：OTel metrics（Traces/Metrics Stable，Logs 未 Stable）——预算消耗 = counter + attributes，先落文件，不装 OTLP 服务端。
- 透明日志（Trillian/Tessera）**不引入**：无 Python 接口、形态过重；哈希链（现有 facts 链）已满足"改一条即断链"，时间戳满足"何时存在"。**我的判断**：在出现"第三方审计"真实需求前不碰。

## 9. 生长顺序（最小内核生长）

**2026-10-30 排序校正（用户九条决定，见 01 §6.8）**：用户重排了优先级——**地基先行，高级内容后置**。具体：

- **地基五件（当前主线）**：① 机密不可读（H5，§8 之外新增，见 §7.4）；② 内核不可改的路径检查（H6）；③ 权限收成读/写/执行三类；④ 执行收敛到**最小 bash 路径**；⑤ tick 粒度索引（heartbeat 并发按原型规则移植）。
- **后置**：Goal / Eval / Policy（01 §6.6）、executor（等注册表，§7.3）、C ABI（01 §6.7）、签名/时间戳（步骤 8 原阈值不变）。
- **方向反转**：time travel **默认重算**，快照是例外（01 §6.2）。步骤 3 的重放从"当前已知需求"降为**可选配件**；重算成为主干，但它仍缺 provider。
- **优先级反转**：竞争默认**报错给人**（01 X-14），typed feedback（§5.4）从默认降为可选优化。

内核三件套语义（目标 + 授权边界 + 指认快照）已由 kernel v0 钉住大部分；以下每步都有停止阈值——**阈值没到就不长**（X-9 举证责任）：

| 步 | 做什么 | 引入的机制 | 停止阈值（真实需求信号） |
|---|---|---|---|
| 1 | 台账迁 PG：三表 + lease + 分区；facts 表带 DSSE 证据字段（格式级，不签名） | PostgreSQL 18 + psycopg3 | kernel 三本台账出现查询/对账需求即可启动；无需求可无限期留在 JSONL |
| 2 | 重启对账：扫 lease 过期 pending | SKIP LOCKED + Temporal 超时语义 | 第一次真实崩溃留下 pending |
| 3 | 记录-重放：存 wire JSON + vcrpy 式替换 | 无新依赖（hashlib + 文件） | 第一次真实 Policy 对比实验。**前置**：先有第一个真实模型调用路径——**provider 由人类定**（涉及密钥与成本）；本设计只定 seam 与记账语义，不选 provider。**2026-10-30 降级**：重放从主干变可选配件，重算才是 time travel 主干（01 §6.2） |
| 4 | fork/撤销语义：**commit/tree 写入（dulwich）** + jj undo 语义 + git worktree | dulwich | 第一次"从历史继续"的真实用例。commit/tree 写入是 fork 前提（§5.1 权威方向的必然结果），不独立设阈值；**commit 按 checkpoint 批量，不按写逐个**。**2026-10-30 收窄**：快照只在不可逆操作处强制打，"不经常有快照"（01 §6.2） |
| **地-A** | **机密不可读（H5）** | 无新依赖，范围是数据 | 用户 2026-10-30 直接点名。阈值已到（不是等待信号）：用户要求现在就做；难点见 §7.4 |
| **地-B** | **内核不可改的路径检查（H6）** | 无新依赖 | 同上；需要一条遍历全部入口的检查，**未设计** |
| **地-C** | **tick 粒度索引（heartbeat 并发）** | 无新依赖 | 规则沿用原型（01 §6.1），移植是独立任务；kernel 现在只有 `tasks.jsonl` |
| 5 | 被动监控：RDCW 在线 + USN 重启补齐 | 无新依赖（ctypes 裸调；USN 无现成 Python 库） | 第一次真实"读后被他人修改"（X-11 感知面） |
| 6 | Grant 判定：naive 引擎（Cedar 形状子集） | 纯 Python，无新依赖 | 授权策略由能负责的人定义出来时 |
| 7 | OS 兜底：AppContainer backend（**任何"执行外部命令"能力的前置闸门**） | ctypes（无新依赖） | 第一次出现"执行外部命令"的真实需求；前置实测：profile 创建权限。**已实测**：Low IL → `0x80070005` 并提示修复；Medium+ 正向通过；不可用即拒绝 |
| 8 | 证据 bundle：sigstore + rfc3161ng | sigstore、rfc3161ng | 第一次"这条事实要拿给外部看"时 |
| 9 | 物化加速：ReFS block cloning | 无新依赖（FSCTL） | fork 物化成为实测瓶颈，且本机建卷问题解决 |
| 10 | 对账面：DuckDB | duckdb | 台账查询超出 PG 手写 SQL 的舒适区 |

步骤 1 与 3 是**当前已知需求**（03 留白 + 可优化性循环）；步骤 4 的 commit/tree 写入随 fork 需求强制到来。**2026-10-29 用户要求"完成设计内容"后**，步骤 5、6、8、9、10 的可执行部分也已提前落地（RDCW/USN、naive 判定、bundle 装配/签名 seam、ReFS 受控原语、DuckDB 只读层）；步骤 7 的原语、拒绝路径与正向验证都已落地（先报 `0x80070005`，定位为 Low IL 后修复并跑通）。

**2026-10-30 校正**：上表之外的 **地-A/地-B/地-C** 是用户点名的新地基，优先级高于表中任何一步；它们**没有停止阈值**——用户已经要求，阈值等于已到。同时 §9 开头的排序校正仍成立：Goal/Eval/Policy、executor、C ABI 都不在近期范围内。

**L6 的首个客户端（2026-10-29）不属于上表**：它不引入新机制，只把已有的 `Request`/`Result`/`Timeline` 暴露成 `Instruction` + `ViewState`，并用一个最小 TUI 验证"前端编译指令、不持有状态"。**前端语言按用户 2026-10-29 的意见走 TypeScript**；传输按用户同日决定走**本地 HTTP**（可复用性优先，stdio 作为第二传输后置）。浏览器客户端已落地（三栏：历史/快照详情/当前状态，指令写入 + checkpoint + 竞争反馈重试 + 快照内文件只读查看），Python TUI 只作参考客户端与测试夹具。**桌面 App 外壳**按用户同日选择走 Tauri，已落地为极薄壳（拉服务 → 等 `server.json` → 导航窗口 → 退出清进程树），带命名 mutex 单实例锁，复用同一 HTTP 契约；**任务索引**也已落地：task 只是人类可读的 `execution_id` 索引，execution 在授权前生成，denied 也记录，task 状态派生。executor/workflow 与收件箱模型仍按 01 §6.6 留白。

## 10. 留给后人的部分

- **跨语言边界（我的判断，待复核）**：C ABI **不作为** Python↔TS 的默认边界。两端 GC/对象模型不同，C ABI 只换传输、不消数据契约；嵌入 CPython 会把 GIL、Python 版本、崩溃域和每平台二进制带进前端；把内核改成 Rust/C 的 C ABI 是一次重写。当前保留 JSON 契约 + 进程边界（stdio/HTTP 待定）；只有出现实测吞吐瓶颈时，才考虑共享内存 / Arrow C Data 的**数据面**，而不是控制面。
- Eval 具体形态与评分流程（01 §8.1）；授权策略内容与默认值（01 §6.3，需能负责的人）；批参数（01 §6.1）；time travel 重算分支与"是否允许重算"的快照属性落地；冲突仲裁的编排细节；PG 服务部署自动化（安装/初始化/升级）；PGlite 降级路径的实测；AppContainer 的文件面/网络面完整验证（目前只验了 echo 与超时；网络 capability 未做拒绝测试）；naive 引擎的规则语法版本化与外部判定器（OPA/Cedar）的最终裁决；读守卫与被动监控的工作集范围；DuckDB 导出/同步与 Parquet 冷归档调度（`query.py` 已删，要做得重写）；**Tauri 壳的安装包与 Python 打包**（当前依赖仓库 + `uv`）、stdio 第二传输、executor/workflow 与收件箱模型（01 §6.6）。
- 02 §8 登记表建议增补（来自调研，未写入 02）：L5 行补 git worktrees/jj op-log/commit-graph Bloom/git bundle；L4 行补 CreateProcessInSandbox；登记规则 #2 补"许可证定期重核"（lakeFS 换证教训）。

## 11. 作者判断清单（交付时的人类核对项）

1. §3.1 让渡圈定（§5.2）——**待复核**。
2. **Grant 判定改为 naive 自研引擎**（Cedar 形状子集），cedarpy 撤出默认路径（§7.1）；OPA/Cedar 只作可替换外部判定器。
3. **race 默认反馈**：CAS/租约竞争默认把 typed feedback 交回发起方，模型可受理；人类不是默认裁决者（§4/§5.4）。**2026-10-30 反转**：默认改为**报错给人**（01 X-14），feedback 需人类授权才走。这条要作为**需人类复核的反转**记下来。
4. 透明日志不引入（§8）。
5. 生长顺序以"步骤 1 台账迁 PG + 步骤 3 记录-重放"为当前已知需求（§9）。
6. 本文档放置在 `docs/04-design.md` 而非 `docs/specs/`（specs/ 在 README 中标记冻结；编号续活文件序列）——**待复核**。
7. **git 权威存史裁决**（builder 预检 Q1）：快照链 = git commit 链（权威），PG snapshots 表是索引镜像，权威方向单向 git→PG，可重建。**2026-10-29 校正**：commit 是全量快照树，不能按心跳提交；改为 **WAL（每条写）→ 批量 checkpoint（`Gateway.checkpoint`）**，恢复 = 最近 checkpoint + WAL 尾部（§5.1/§5.3）。
8. **R-3.2 分期**（预检 Q2）：进程内判定点 kernel v0 已有；DSSE 字段随步骤 1；签名/时间戳/布局管线步骤 8 阈值触发（§8）。
9. **缺省隔离**（预检 Q3）：无可用 OS 后端即拒绝执行；AppContainer 在 Medium+ 下可用，Low IL 拒绝并提示修复；它仍是任何"执行外部命令"能力的前置闸门（§7.2）。
10. **被动监控入本轮范围**（预检 Q5）：RDCW + USN，阈值"第一次真实读后被他人修改"，新增为步骤 5（§9）。
11. 预检 Q4（第一家 provider）**留给人类**：涉及密钥与成本，需人类定；不阻塞本设计批准，但阻塞步骤 3 的执行计划。
12. **九条决定转写**（2026-10-30，01 §6.8）：H5 机密不可读、H6 内核不可改、Goal/Eval/Policy 后置、executor 等注册表、heartbeat 沿用原型、裁决默认给人、time travel 默认重算、权限收为读/写/执行、执行收敛到最小 bash + C ABI 冻结。**转写是否忠于是本轮主要核对项**。
