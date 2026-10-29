# 工具/能力注册机制参考：TigerFS 与 Pi

**版本：** 0.1
**日期：** 2026-10-29
**状态：** 检索记录，**不是设计**
**上游：** 用户 2026-10-29：**"原始工具注册选型可综合参考 tigerfs 和 PI"**

---

## 1. 方法与证据等级

每个事实标证据等级，沿用 [`external-practice.md`](./external-practice.md) §0 的等级定义：

| 等级 | 含义 | 本文件中的例子 |
|---|---|---|
| **一手** | 官方文档、规范、源码原文 | Pi `chord/docs/spec.md`（本机 pi-mono）；TigerFS 仓库 `README.md` / `docs/spec.md` / `CHANGELOG.md`（从 `raw.githubusercontent.com/timescale/tigerfs/main/` 直接抓取原文） |
| **二手** | 官方文档 + 剖析/镜像的混合 | TigerFS 的 grok-wiki 文档镜像（页面声明生成自仓库 `docs/` 与 `internal/` 源码，但未逐条与仓库核对；已对 README/spec/CHANGELOG 三处抽查核对） |
| **未验证** | 单一来源、未见方法 | aegisfleet/tool-survey-report 的 TigerFS 第三方调查报告（发布时间线、HN 反响） |

**TigerFS 抓取说明**：`web_fetch` 对 `github.com` / `raw.githubusercontent.com` 域名全部失败（网络层 TypeError），改用 pwsh `Invoke-WebRequest` 成功抓取 raw 原文；grok-wiki 镜像页经 `web_fetch` 正常获取。deepwiki 核心架构页返回 429（Vercel 验证墙），未读。

**Pi 抓取说明**：本机 `research/pi-docs/pi-mono/` 是 139 个文件的文档快照（只读，未做任何修改），**不含源码**；"源码级"断言均来自文档自述，见 §5。

---

## 2. TigerFS

### 2.1 是什么（身份澄清）

**TigerFS = [timescale/tigerfs](https://github.com/timescale/tigerfs)，Timescale 公司的开源项目（一手）。** 不是 agent 框架，不是插件系统，是：

> "A versioned filesystem backed by PostgreSQL, and a filesystem interface to PostgreSQL. Built for agents. Every file is a real PostgreSQL row. Directories are tables. File contents are columns. ... **The filesystem is the API.**"
> —— [README.md](https://github.com/timescale/tigerfs#readme)（一手，2026-10-29 抓取）

| 事实 | 出处 |
|---|---|
| 两种用法：**File-first**（markdown/frontmatter 工作区，history/savepoint/undo）与 **Data-first**（挂载任意 PG 库，`ls/cat/grep` + 路径链式查询下推 SQL） | README（一手） |
| 挂载后端：Linux FUSE（`hanwen/go-fuse/v2`），macOS 进程内 NFS v3（`go-nfs`），Windows 走 WinFsp（spec 声称在 MVP 内；第三方报告称尚未支持，见 §5） | [docs/spec.md v1.2](https://github.com/timescale/tigerfs/blob/main/docs/spec.md)（一手，2026-02-25）、[grok-wiki 09-platform-backends](https://grok-wiki.com/public/docs/timescale-tigerfs-60719456a5c3/pages/09-platform-backends.md)（二手） |
| 版本时间线：v0.6.0（2026-03-27，技能自动安装）、v0.7.0（2026-06-02，事务工作区 + `.log/.undo/.savepoint`）（二手/未验证，单一第三方来源） | [aegisfleet 调查报告](https://raw.githubusercontent.com/aegisfleet/tool-survey-report/main/_reports/tigerfs.md) |
| "No sync protocols. No coordination layer."——多 agent/人并发靠 PG 的 ACID，任务协调 = `todo/doing/done` 目录间 `mv` | README（一手） |

### 2.2 注册机制：**没有**插件/工具注册表

- 官方 `docs/spec.md` 全文 `plugin` **0 命中**；`registry` 只出现在一处——**mount registry**（挂载簿记，见 2.3.5），不是能力注册表（一手，对 spec.md 全文 grep）。
- 它的"能力机制"是 **capability directories（dot-directory 路径语法）**：`.by/ .filter/ .order/ .columns/ .first/ .last/ .sample/ .export/ .import/ .info/ .history/ .log/ .savepoint/ .undo/ .build/ .create/ .modify/ .delete/ .indexes/` 等能力**就是路径段**，能力清单静态声明在 `internal/tigerfs/fs/constants.go`，路径解析在 `internal/tigerfs/fs/path.go`（[grok-wiki 06-capability-directories](https://grok-wiki.com/public/docs/timescale-tigerfs-60719456a5c3/pages/06-capability-directories.md)，二手；[spec.md](https://github.com/timescale/tigerfs/blob/main/docs/spec.md) L580、L1069-1082，一手）。
- 对 agent 的"注册"只有一种形态：**技能文件复制**——一个纯文件的 `skills/tigerfs/` 包（`SKILL.md` + files/data/ops/recipes.md），安装脚本把文件复制进各 agent 的技能目录；**没有运行时注册、没有服务端目录**（[grok-wiki 13-agent-skills](https://grok-wiki.com/public/docs/timescale-tigerfs-60719456a5c3/pages/13-agent-skills.md)，二手）。

**结论：TigerFS 没有注册机制。** 用户点名它不是因为它有注册表，而是因为它提供了一个"**能力面 = 静态命名空间、发现 = 目录列表、零运行时注册表**"的极端完整形态——正是"动态注册表式设计"的对立面。

### 2.3 可作注册选型参考的设计（逐条带出处）

1. **能力 = 路径名，发现 = 列表，无注册表。** 能力目录是固定语法，`ls` 看到什么就是可用什么；`IsCapabilityDirectory` 保留名集合防止能力名被当普通列名解析，冲突在解析时直接报错。出处：06 页（二手）、spec.md（一手）。
2. **链式规则静态校验。** `FSContext` 不可变（每步 clone），非法链（`.first/.first`、`.order` 后再 `.filter`、二次 `.columns` 等）在 **parse-time 拒绝并带 Hint**，映射为 POSIX `EINVAL`——不静默降级、不隐式纠错。出处：06 页（二手）。
3. **发现显式限界。** `AvailableCapabilities()` 决定 `ls` 里广告哪些能力；`max_pipeline_depth`（默认 10）超出后隐藏能力目录；分页目录空占位，防 `find`/agent 递归爆走——**发现即受控，广告面随上下文收缩**。出处：06 页（二手）。
4. **能力变更 = 追加记录，绝不静默覆盖。** history 开启后每次 create/edit/rename/delete/undo 都写 `_log` 行（谁、何时、before-state `version_id`）；`.undo/` 是 **preview-then-apply**（先看 `.info/summary` 与预览树，再 `touch .apply` 单事务执行）；undo 本身也被记录（undo-of-undo 可再撤销）；历史格式迁移后设 **undo 边界**，跨界 undo 直接 `EPERM` 拒绝。**局限**（官方 Limitations 表）：并发 **last writer wins**，undo 可能覆盖他人并发编辑。出处：[grok-wiki 12-history-savepoints-undo](https://grok-wiki.com/public/docs/timescale-tigerfs-60719456a5c3/pages/12-history-savepoints-and-undo.md)（二手）、README（一手）。
5. **mount registry——唯一叫 registry 的东西，是文件簿记。** `~/.config/tigerfs/mounts.json`（0600）记录 mountpoint/pid/库名等；`Register` 替换重复挂载点，`Unregister` 优雅退出时执行，活性靠 signal 0 探测，僵尸 PID 由 Cleanup 清理。它只服务 `unmount/status/list/info/fork` 的发现，**不承载能力**。出处：[grok-wiki 09](https://grok-wiki.com/public/docs/timescale-tigerfs-60719456a5c3/pages/09-platform-backends.md)（二手）、spec.md L2105-2157（一手）。
6. **技能包 = 纯文件 + 安装时复制，SKILL.md frontmatter 即注册。** `name`/`description` frontmatter 是给 agent loader 的"注册声明"；`install.sh` 在**二进制安装时**检测 agent 目录并 `cp -r`（非交互则暂存到 `~/.config/tigerfs/skills/` 并打印复制提示）；升级时 `rm -rf` 旧包再全量复制。**注意两点**：①这是**静默全量替换**（对我们"绝不静默替换"是反例）；②README 与 CHANGELOG 声称技能"**mount 时自动安装**"（README 原文；CHANGELOG L60），但镜像文档（引用 `internal/tigerfs/cmd/mount.go`）断言 mount 命令**没有**技能复制钩子、只有 install.sh 做——**上游自身文档与实现不符**。出处：[13-agent-skills](https://grok-wiki.com/public/docs/timescale-tigerfs-60719456a5c3/pages/13-agent-skills.md)（二手）、README、[CHANGELOG.md](https://github.com/timescale/tigerfs/blob/main/CHANGELOG.md)（一手）。

### 2.4 为什么用户会点名它（**我的推断，未向用户确认**）

TigerFS 对"工具注册选型"的价值不在注册机制本身，而在它是**"动态注册表"的极端反面**：

- 能力面是**静态、可枚举、解析时校验**的命名空间（路径语法），发现靠列表而非查表——与 Pi codemode 的"能力 = 导入表"、Anthropic"目录结构本身是设计"（external-practice.md §7.1）同族；
- 它的记录面（everything is a row、全量历史、preview-then-apply、undo-of-undo、迁移边界）与我们的"绝不静默替换 / 任何改动可回放"同向，是"**版本化能力面**"的现成形态；
- 它的 mount registry 说明：连"挂载"这种真实需要注册的东西，也可以只用一个 JSON 文件 + 活性探测完成，不必上运行时注册表。

---

## 3. Pi（本机 `research/pi-docs/pi-mono/`，只读参考）

范围：pi-mono 文档快照（一手）。路径用工作区相对路径，行号以本机快照为准。

### 3.1 chord：契约 + 注册表 + 两版本规则 + reload 生命周期

**注册机制分三层，全在 `packages/chord/docs/spec.md`：**

| 层 | 机制 | 出处（spec.md 行号） |
|---|---|---|
| **契约（contract）** | 对象类型 = 名字 + 版本号 + 描述（remote 带 wire schema / local 列全部成员）。指纹 = canonical description 的 hash；每个 bundle 内嵌自己构建时的契约副本，绑定时刻双方副本比对 | :29-58 |
| **注册（registry）** | `defineRegistry<RouteHandler>("http.routes", { conflict: "error" })`；`self.register(R, { "GET /download": handler })`——**只有 `lifetime: "host"` 对象可注册**；**每个 code version 一张不可变表**，commit 时整体换表；顺序 = 首注册顺序，替换时保留 | §8 :221-230；:109（register 行）；:149（`not_host_lifetime` 拒绝） |
| **发现/消费** | `host.registry(R).get(key, ctx)` 取 `ctx.codeVersion` 对应的表；`subscribe((table, codeVersion) => ...)` 给命令式消费者（如 Durable）搭桥 | :226-230 |

**两版本规则（原文，核对 external-practice.md §1.4）：**

> "A host retains at most `current` and `previous` code versions (two-version rule). A call for a code version the host doesn't have (older than previous, or host started later) is rejected `superseded` (retryable by starting a new root). **Never substitute another code version.**"
> —— spec.md :198；另见 :279（新对象只有新代码；旧版本 root 调用它得 `superseded`）、guide.md :796（errors 表）

**契约兼容规则（破坏性变更的守门）：** 消费者按版本 M 构建，只在 **N = M 且提供方描述覆盖消费者** 时直接绑定；否则只能走提供方声明的 `accepts[M]` 适配器；再不行 `contract_mismatch`。加性变更不升号；删除/改名/改型/新必填/**同形变义**必须升号；**忘了升号 → 拒绝**（"forgotten bump, refused"）。检查点：`get` 绑定、reload prepare、远端 hold。spec.md :60-68；guide.md :147-153。

**reload 生命周期（六阶段，spec.md §7 :201-215）：**

1. **Build/type-check gate**（Chord 之外的工具链）：依赖闭包；破坏性契约变更未升号 → 拒绝；
2. **Load**：每台受影响 host 重新 import facet 模块（cache-busting）；
3. **Prepare（记录模式）**：对每个存活对象跑新 factory——现有 cell 可读、**写抛错**；listener/task/注册只记录不启动；校验 key、variant、**registry 冲突**；新资源作为候选打开（abort 即关）；任何失败 → 全部丢弃，投票；
4. **Gate（只门控必要对象）**：cell 升版或独占资源被换的对象才门控。准入截断后未碰过该对象的旧版本 root 得 `upgrade_conflict`（可重试）；已持激活租约的 root **祖父条款**放行；等祖父激活结束（默认 5 s，超时中止 reload 并报告阻塞 root）；独占资源关旧开新（失败则重开旧的并中止）；`migrate` 跑在私副本上并校验；
5. **Commit**：同步一步装新实现（code version E'）、**换注册表**、重启 task、重绑 listener、推送 shape/reset；E' 为 current、E 为 previous；
6. **Retire**：previous 的 root 全部结束后丢实现；下一次 reload 先等 `retireDeadline`，超时则中止这些 root（ctx signal）再退休。

补充：**兼容性变更免 Gate**（无等待，:217）；状态兼容规则——schema 变了不升版 → **拒绝 reload**；降版 → 拒绝（:219）。guide.md :638-640 的简表同样写明"bug 修复、新方法、新 cell、新资源、**注册变更**全部立即切换"。**注册表无缺失窗口**："A reload never leaves a moment where an entry is missing."（guide.md :575）。

**权限解析（核对 external-practice.md §1.4 的"组装时权限解析"）：** chord 的权限面是 principal/variant——`get` 时按 principal 在 factory 里选 variant（不同 principal 得到不同对象、不同方法集），guide.md :364-394；同时规范明说 **"variants are not complete authorization"**，方法内还要查参数（spec.md :181；guide.md :389-392）。即权限判定发生在**对象组装那一刻 + 每次方法调用**，不是一层独立门控。与 external-practice.md 的记载**方向一致**；"上下文组装"字面表述在 chord 文档中未出现，最接近的一手表述是 durable 的 context derivation（§3.6），已在核对表中注明。

### 3.2 agent-core：工具定义与声明位置

`packages/agent/README.md`：

| 事实 | 行号 |
|---|---|
| `AgentTool` = `{ name, label, description, parameters: TypeBox, execute(...), executionMode? }`，报错靠 throw（不把错误当 content 返回） | :458-507 |
| 工具是**显式数组**（`initialState.tools: AgentTool<any>[]` / `agent.state.tools = [...]`），**无自动发现** | :212, :291, :490 |
| **工具声明与首条 system 消息同在**：`systemPrompt and tools become the leading system message`；"the prompt and tools are in the transcript's system messages" | :206-207, :228-230 |
| **transcript 拥有工具声明**：可执行 loadout 与 transcript 声明不一致时，循环 **diff 后追加一条 system 消息宣布变更**（不静默改写） | :304 |

与 external-practice.md §1.3 结论二（工具定义必须与首条 system 消息同在，否则 prompt cache 失效）互证；其规范级理由在 durable spec：**"Providers treat only a leading system message as the initial prompt and tool set; without one, a later tool change rewrites the request's tool list and invalidates the whole prompt cache."**（`packages/durable/docs/spec.md` :295-297）。

### 3.3 coding-agent：扩展注册、exposure 与激活

`packages/coding-agent/docs/extensions.md`：

| 事实 | 行号 |
|---|---|
| 扩展 = TS 模块，默认导出 factory，"The factory registers capabilities for the current extension runtime" | :15 |
| 注册点清单：`registerTool / registerCommand / registerShortcut / registerFlag / registerProvider / registerMcpServer / registerVirtualModel` | :173-186 |
| 事件 handler 按**加载与注册顺序**执行；`pi.on()` 返回退订函数 | :197 |
| **exposure 五档**：`direct`（默认，声明给模型）/ `model-only` / `codemode` / `deferred`（`tool_search` 可搜到并激活）/ `hidden`（已注册但不可达）。**工具不可注销**——"Re-register a tool with `exposure: "hidden"` to withdraw it" | :267-275 |
| **激活是显式的**：`pi.setActiveTools()`，未注册名忽略；`direct/model-only` 注册即激活，其余不自动激活 | :277, :297-299 |
| 首条 system 消息记录初始 prompt 与工具集，变更**追加**进 transcript，provider 无法表达迁移时给完整 checkpoint（可能废缓存前缀——与 3.2 的约束同源） | :301 |
| 同名语义（**三种**）：MCP server——同扩展重复注册**替换**、**别的扩展**注册同名**抛错**、`mcp.json` 同名优先且 `/mcp` 显示覆盖 | :316 |
| skills——同名冲突 **first-wins + 警告**（`packages/coding-agent/docs/skills.md` :85）；内置 `codemode`/`tool_search` 可被扩展注册同名**替换**（`docs/mcp.md` :268） | 见左 |

### 3.4 durable：registry 与替换语义

`packages/durable/README.md`（配套 `packages/durable/docs/spec.md`）：

| 事实 | 行号 |
|---|---|
| 扩展 = 具名 bundle：tools / sections / hooks / wraps / tasks；`createRegistry()` → `registry.install(...)` | :226-243 |
| **"Nothing in the registry is stored; conversations store extension names."**——注册表不持久化，会话按名引用，运行时每次解析 | :243 |
| **同名 install 原地替换，一步完成**（`registry.install` 同名 → replaces in place）；uninstall 按名移除 | :464-470 |
| **同名工具后装替换先装**（both selected 时），`wrapTool()` 装饰"赢家" | :297-305 |
| 运行时一致性：已开始的工作**保留它取走的代码**——运行中的工具调用按旧实现跑完；每个 task phase 从注册表解析一次 hooks/agent；下一个 phase/请求/调用用新代码 | :472 |
| 工具定义 `defineTool`：name/description/TypeBox parameters/execute；`replay: "safe"` 声明崩溃重放策略（不声明则中断后模型得 `interrupted` 错误结果） | :262-277 |
| 授权面：`callers`（model/tools/both）、`modelTools` 收窄、`deferred: true` + `tool_search` + `control.addTools` 按需装载 | :333-349 |
| 名称外存语义：扩展/工具按名存，卸载后会话**停止得到它**直到重装（缺席，不是替换） | :400-401 |

### 3.5 模块清单与 skills 发现

- **Pi 包清单**（`packages/coding-agent/docs/packages.md`）：约定目录（`extensions/ skills/ prompts/ themes/`）或 `package.json` 里 `pi` 键的**显式清单**（glob + 排除）；settings 过滤器**只收窄包清单**，"Filters narrow the package manifest. They do not expose resources that the package itself did not declare"（:121）；包身份去重（npm 按名、git 按仓库 URL、本地按绝对路径）防同包双载（:127-129）。
- **skills 发现**（`packages/coding-agent/docs/skills.md`）：目录递归扫描 `SKILL.md`，启动时只把 **name/description/path** 进 system prompt（渐进披露），正文按需加载（:3, :43）；frontmatter 字段规范（name ≤64 字符、description ≤1024 等，:71-81）；**malformed 或缺 description 不加载；同名 first-wins + 警告**（:85）。

### 3.6 与 external-practice.md 核对（出入检查）

| external-practice.md 记载 | 原始文档核实 | 判定 |
|---|---|---|
| §1.4 两版本规则：当前 + 上一版本共存；绝不静默替换；报 `superseded` 可重试 | chord spec.md :198（"at most current and previous"、`superseded` retryable、"Never substitute another code version"）、:279、guide.md :796 | **一致，无出入**。补充：`superseded` 还覆盖"host 后来才启动"与跨 host 旧版本 root 上叫的情况 |
| §1.4 六个阶段的 reload：Prepare（记录模式）、Gate（只门控必要对象）、祖父条款 | spec.md :201-215（Build→Load→Prepare→Gate→Commit→Retire；:209 祖父条款；:208 门控对象范围） | **一致，无出入** |
| §1.4 "组装时权限解析"（用户更正：chord 只是上下文组装时特地进行权限解析） | chord：principal/variant，factory 组装时选 variant（guide :364-394），"variants are not complete authorization"+方法内查参（spec :181）；durable：上下文每次请求从条目推导（spec :267-302） | **方向一致，字面表述未找到**："上下文组装"在 chord 文档中没有原词；chord 的一手表述是"对象组装（factory 按 principal）时选 variant + 调用时查参"。不构成事实出入，属措辞差异 |
| §1.4 "两个都在 chord 里，但它们是两件事" | 两版本规则在 §6/§12；权限解析在 §4（principals/variants） | **一致** |
| §1.2 durable 八条不变量 + 10 条推导规则 | durable spec.md :63-78（八条 required invariants，逐条对应）、:267-302（10 条 Context derivation） | **一致，无出入**（已核对到行号） |
| §1.3 结论二：工具定义必须与首条 system 消息同在，否则 prompt cache 失效 | agent README :206-207/:304；durable spec :295-297（规范级理由原文） | **一致，且拿到规范原文** |
| **未记载的出入（本次新发现）** | durable 注册表层（同名 install/tool **静默替换**，durable README :297/:464-472）与 chord 层（每 code version 不可变表、绝不替换、`superseded`）**语义相反**；coding-agent 层介于两者之间（skills first-wins+警告；MCP 同扩展替换、跨扩展抛错） | **需补记**：external-practice.md §1.7 把"两版本规则、绝不静默替换"整体记为 Pi 的"取"，但"绝不静默替换"是 **chord 层**的性质；Pi 的 durable/coding-agent 注册表层存在同名静默替换。取的时候要取 chord 的语义，不能照抄 Pi 注册表 API 的冲突语义 |

---

## 4. 可取/不取对照表

对照约束：① 模块化、用注册机制接能力；② 绝不静默替换 / 两版本规则；③ 用户对动态注册表式设计的厌恶；④ God Object 判据是粒度不是大小。

| # | 机制 | 出处（证据） | 对照我们的约束 | 裁决 |
|---|---|---|---|---|
| 1 | chord：每 code version 一张**不可变注册表**，commit 一步换表，注册仅 `lifetime:"host"` 对象可做，同名冲突 `conflict:"error"` | chord spec :221-230, :109, :149；guide :575-578 | ①✓（注册入口收窄到宿主级对象）；②✓（无缺失窗口、冲突报错）；③✓（表随代码版本走，**不是**运行时任意增删的动态注册表） | **取（核心参照）** |
| 2 | chord：两版本规则（至多 current+previous；更旧 → `superseded` 可重试；绝不代跑别的版本） | chord spec :198, :279；guide :796 | ②✓③✓ | **取** |
| 3 | chord：契约兼容规则（N=M 且覆盖；`accepts[M]` 适配器；破坏性必须升号；**漏升号拒绝**） | chord spec :60-68；guide :147-153 | ②✓（"忘了升号=拒绝"是静默替换的对偶） | **取** |
| 4 | chord：reload 六阶段——Prepare 记录模式（写抛错、注册冲突校验）→ Gate（只门控必要对象、祖父条款、5s 期限）→ Commit 同步换表 → Retire（旧 root 跑完才丢） | chord spec :201-215 | ②✓（任何失败=全部丢弃=无中间态） | **取（注册生命周期形态）** |
| 5 | agent-core：工具 = 显式数组；**transcript 拥有工具声明**；loadout 变化 diff 后追加 system 消息宣布 | agent README :206-207, :228-230, :304, :490 | ①✓②✓（变更追加宣布，不静默改写）；与"工具定义必须在首条 system 消息"互证 | **取** |
| 6 | durable：上下文从不可变条目**推导**（10 条规则），head/edits 表示改动 | durable spec :262-302 | ②✓；与 external-practice §1.2 一致 | **取（已记录，不重复展开）** |
| 7 | coding-agent：exposure 五档（direct/model-only/codemode/deferred/hidden）+ **显式** `setActiveTools`；工具不可注销、hidden 撤回 | extensions.md :267-275, :297-299 | ①✓③✓（显式激活面，vs external-practice §7.5 已弃的"自动模糊激活"） | **取（显式激活面）** |
| 8 | coding-agent skills：渐进披露 + 冲突 first-wins + 警告；malformed 不加载 | skills.md :3, :43, :85 | ②✓（冲突不静默）；发现机制 ✓ | **部分取**：渐进披露与冲突语义取；"name/description 广告式自动激活"不取（external-practice §7.5 已弃） |
| 9 | **durable 同名 install/tool 后装替换先装（静默替换）** | durable README :297, :464-472 | ②**✗ 违反** | **不取（Pi 内部反例）**——见 §3.6 出入 |
| 10 | coding-agent 同名三态语义（skills first-wins+警告 / MCP 同扩展替换、跨扩展抛错 / 内置可被替换） | extensions.md :316；skills.md :85；mcp.md :268 | ②部分✓（跨扩展抛错可取；同扩展替换不可取） | **取冲突语义，不取替换** |
| 11 | TigerFS：能力 = dot-directory 路径命名空间；发现 = 目录列表；**零运行时注册表** | README；spec.md L580/L1069-1082；06 页 | ③✓——"动态注册表厌恶"的极端反面形态；与"能力=导入表"（external-practice §1.6）同族 | **取（形态参照）** |
| 12 | TigerFS：链式规则 parse-time 校验，非法链 `EINVAL` + hint，保留名冲突直接拒绝 | 06 页（constants.go/path.go 引文） | ②✓（不静默降级）；静态可核对 | **取（静态校验思想）** |
| 13 | TigerFS：history/log/savepoint/undo——preview-then-apply 单事务、undo-of-undo、迁移边界 EPERM | README；12 页 | ②✓（可回退、记录 who/when） | **取（记录面参照）**；注意官方 Limitations：last-writer-wins、undo 可覆盖并发编辑 |
| 14 | **TigerFS 技能安装：升级 `rm -rf` + 全量复制（静默替换）** | 13 页 | ②**✗ 违反** | **不取（反例）** |
| 15 | TigerFS mount registry：JSON 文件簿记 + 活性探测 + 优雅注销 | 09 页；spec.md L2105-2157 | ③✓（文件即注册表的最小形态） | **参考**其簿记形态；不取"Register 替换重复挂载点"的替换语义 |
| 16 | Pi 包清单：约定目录 + `pi` 键显式清单 + glob 过滤只收窄 + 身份去重 | packages.md :46-129 | ①✓（模块清单形态） | **取** |
| 17 | durable：扩展按名存储、卸载后"缺席"（停止提供直到重装） | durable README :400-401 | ②✓（缺席 ≠ 替换，语义透明） | **参考**（名称外存 + 缺席语义） |

---

## 5. 未核对项

| 项 | 状态 |
|---|---|
| TigerFS **Windows 支持现状** | spec v1.2（2026-02-25）列 WinFsp 在 MVP 内；aegisfleet 报告（2026-04/08）称"未支持、路线图中"——**互相矛盾，未核对当前代码** |
| TigerFS deepwiki 核心架构页 | **429 被拦**，未读 |
| TigerFS ADR 原文（001-fuse-library / 007-pipeline-query-architecture / 016-undo-and-recovery / 017 parent-pointer） | 只见过 grok-wiki 页面的引文，未读仓库原文 |
| grok-wiki 镜像与仓库的逐条一致性 | 只抽查核对了 README / spec.md / CHANGELOG 三份；其余页面（06/09/12/13）的"Source Files"映射未逐条核对 |
| TigerFS license、HN 讨论、发布节奏 | license 未确认；HN 与发布时间线仅 aegisfleet 单一来源（未验证） |
| **Pi 源码** | 本机 pi-mono **无源码**，所有"实现级"断言（loader cache-busting、注册表实现、mount 无技能钩子等）来自文档自述；chord spec.md :7 自标 `TODO(loader)` 泄漏旧模块副本，说明文档自己也标注了实现缺陷 |
| external-practice.md §1.4"组装时权限解析"的原字面出处 | chord 文档无此原词，已按 guide :364-394 + spec :181 解读为"组装时选 variant + 调用时查参"；如要逐字溯源需读 chord 源码（本机没有） |
| Pi 与"两版本规则"在**记录面**的对接（chord code version ↔ durable entry/head） | chord guide.md :756-782（Durable 桥）已读，但两套版本机制如何统一表述未深入 |
