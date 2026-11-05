# Roadmap

更新 2026-11-05。**以 Go 重写、快速开发为主**。Python 实现、前端与 138 个契约测试冻结为语义参考，不删除、不再维护；`go/` 是唯一活跃主干。

## 主干：三个界面，按此顺序

| # | 阶段 | 完成判据 |
|---|---|---|
| 1 | **Assay（优先）** | 基础 AB 测试可跑：同 checkpoint、同输入、只换一个变量、两臂都跑、输出 diff；输入钉住；不可复现显式报出；`claim` 拒绝 `selection` —— **已完成**，见下 |
| 2 | **Edit（VS Code 形态）** | **无保存动作**；每次编辑 = 一条最小指令，forward/backward 自动落盘；逐条回退、可撤回撤销 —— **最小骨架已落地**，见下 |
| 3 | **Brief** | **无 agent 后端**：三栏只读真实数据 + 诚实 stub，见下 |

差异化只有 Assay，所以先做它。Edit 负责产生历史，Brief 最后。

**编辑骨架边界**：`/edit` 三栏（文件树 / 编辑区 / 指令轨迹）。**界面没有保存按钮**——`08-experience.md:16` 的取舍是「界面表现得像保存，底下每次都是新快照」。textarea 由 htmx `input changed delay:400ms` 自动 POST `/ui/edit/input`，服务端把变化压成一条最小指令（`insert@` / `delete@` / `replace@`，`06-interface.md:31`），自动写一帧 forward/backward；只交换 `#edit-trace` 片段，不替换编辑区、不丢光标。`/ui/edit/save` 只是同一写入逻辑的显式/批次入口（供 API 与契约），UI 不暴露。

**回退**：`/ui/edit/undo` 取最近一条 delta 帧的 Backward 作为新帧的 Forward 重放；该 undo 自己进两表、其逆元就是「重做」——`rollback.py` 纪律 3「撤回撤销天然可用」。`/ui/edit/checkpoint` 写稀疏检查点（缓存，不是事实）。

**没有**语法高亮 / 右栏对话 / 多处不连续改动拆多条指令；父线永不改写。编辑后实时世界变化，旧 checkpoint 的 replay 会按 F8 报 `diverged`——正确行为，不是回归。

**Brief 边界（阶段 3 最小骨架，2026-11-06 落地）**：三栏 = 左 `Sessions`（链上真实帧）/ 中 `Thread`+底部 composer / 右 `Reader`（真实文件）。左栏与右栏只读真实数据；composer 与 model picker 是**诚实的占位**——本构建没有 agent 后端，也按「不新增第二套方言或写入口」不发明第二个写入通道。发送指令只把一句 `not wired` 的 denial 渲染进 stream，**不写 journal、不写对象库**（与 H5/H6 stub 同一纪律）。另提供 spec 引用的只读读文件端点 `GET /v1/snapshots/{id}/files/{path}`。

**性能**：`/v1/snapshots` 列全表原本逐帧独立重放（`FrameFiles(i)` 每帧从最近检查点重放）→ O(n²)；改为 `Journal.FrameFilesAll()` 一次前向扫描（遇锚点重置、否则累积 Forward）→ O(n)。Bench：2000 帧下 62.4 ms/op → 1.40 ms/op（约 45×）。`bench_test.go` 固化该对比。

## 存储模型：diff-first（v2）

**快照基本不存**：只有 seed 锚点帧存一次全量 `files`；之后每帧只存 `forward`（做了什么）与 `backward`（执行那一刻构造的严格逆元）两列 diff + 编译后的 `instruction`。维护两列的意义就在这里；若每帧存全量再事后比较，两列就白维护了（`docs/03-kernel.md`、`commands.py` 的原设计）。

- 当前世界 = 启动时**从最近一条重放**而非链头（`Journal.Projected()`；`interface.py:871`「下次打开从最近那一条重放，而不是从链头。快照是缓存，多几条只省时间，不改变语义」）。
- **time travel 语义**：`Journal.Seek(target)` 找目标**之前**最近的检查点算 forward 步数、找**之后**最近的检查点算 backward 步数，选较短的一侧重放（backward = 逆序应用各帧的 Backward）。不是「给 id 查一张表」，也不是永远从链头走到目标。step replay 会把「哪个检查点 / 哪个方向 / 几步」显示出来。检查点是稀疏缓存，只缩短步数、不改变结果。
- 帧 id = `DeltaID(parent, forward, backward, instruction)`，**不依赖全量文件表**；逆元与指令都进指纹。
- `no_change` 不进两表：内容寻址下 `forward.before == after` 就是没变，直接拒绝、不写帧、不写任一列（`commands.py` 的硬约束）。
- step replay 的 `Changed paths` 直接读记录的 forward 列，不再比较两帧全量。
- `reassay -read` 会打印「anchors / delta frames / forward+backward 行数」，不启动运行时也能看清存了什么。
- **`FormatVersion` 1 → 2 是硬断**：v1 reader 会静默丢掉 diff，必须明确拒绝；旧状态根不能直接打开，格式不匹配一律 `ErrFormat`。
- 契约：`go/delta_test.go` 钉住「只有 1 个锚点 / 每帧两列且严格互逆 / 重开后重放结果一致 / 逆元往返 / DeltaID 对父帧与两列都敏感」。

## 并发模型：单写者命令循环（Temporal 启发）

**问题**：`net/http` 每请求一个 goroutine，htmx 的 `input` 又高频触发。原先 `appendEditFrame`/`appendDelta` 是「读最新帧 → 算 delta → 追加」三段，但**不是原子的**——两个并发请求可能都读到同一个 `latest`，各自以它为父追加，链被 fork；更糟的是后到的 undo 会按**过时的 before** 还原，丢掉中间编辑。这正是用户早先「naive 因果逻辑 + 时序批处理」想避开却没避开的并发错误类。

**解法（借鉴 temporalio/sdk-go，MIT，© Temporal Technologies）**：所有 mutation 不直接写，而是发一条 `editCmd` 给**唯一所有者 goroutine**（`Server.run`），由它串行地做「读投影 → 算 delta → 追加」。队列顺序即因果顺序，**不需要时间戳排序**（这正是被替换的 naive 方案）。

- 映射：`run()` ↔ Temporal 的 **deterministic runner**（一次只跑一个 workflow task，按序决定哪个线程，`docs/develop/go/best-practices/multithreading`）；journal ↔ **Event History**（"This history is the source of truth"，`docs/queries`）；forward delta ↔ Workflow 发出的 **Command**（`docs/encyclopedia/event-history/event-history-go`）。
- **底层分歧（刻意保留）**：Temporal 存完整命令历史并全量重放、面向分布式多 actor、带 activity/timer/signal；我们刻意只存 diff、单用户、不要那套。
- `Server` 加 `cmdCh chan *editCmd`（缓冲 64）+ `quit`；`OpenServer` 末尾 `go server.run()`；4 个 mutating handler（input/undo/checkpoint/save）全部改走 `dispatch(op,path,body)` → `applyEdit` → 核心写函数，不再直接调 `appendEditFrame`/`appendDelta`/`journal.Append`。`*editCmd` 用指针传递，使 `result` 字段能从 owner 回传。
- 契约：`go/concurrency_test.go` 的 `TestConcurrentEditsStayLinear` 并发 24 次同路径编辑，断言链严格线性（每帧 parent == 前一帧 id、无父有多个子）、无丢帧、最终世界 == 最后一帧的 blob。注：本工具链是无 cgo 的便携 Go，`-race` 跑不了；该测试以确定性线性不变量捕捉 fork/丢更新。

**接缝约束**：新帧没有事实臂（baseline run），因此 UI 的配对测试固定绑到「有事实臂的基线帧」（`assayView.Checkpoint`），而不是跟随 latest；否则会得到 `missing_pinned_input`。`/v1/backtests` 的 API 默认语义不变。要让新帧也能做配对实验，需先为它建立事实臂——这是阶段 2 后续的一块真实功能，不是已实现。

## 实现约束

| 项 | 处置 |
|---|---|
| 界面 | 只有 Edit / Brief / Assay；其余脸与 legacy 台退场 |
| 内核 | 指令文本进、执行记录出；不新增第二套方言或写入口 |
| time travel | **找最近检查点 + 双向就近重放**（见下），只读，不产生拍、不写世界 |
| 搜索 / 回滚 / 撤销 / 从历史继续写 | 追加功能，后置 |
| 统计选优 / PASS / 多 seed / CIEL | 不做。架构只提供**基础 AB 测试**，不给结论 |
| 本地优先 | 工程约束，不强调、不作为差异化 |
| 读取鉴权 / 机密带（H5 / H6） | **留空 stub**，显式标注，不假装已实现 |
| 出网 | 当前确无出网操作；不写成硬判据 |
| 数据可带走 | 工程事实：快照与记录有版本号、可独立读出；不写进价值排序 |
| 交付 | 单 exe / 一条命令，运行时依赖最少 |

## 阶段 1 现状（2026-11-05 完成）

`go/` 为纯标准库，单 exe + `go:embed` UI，`bash go/build.sh` 构建。

| 要求的四块 | 落点 | 怎么验 |
|---|---|---|
| **F4 输入钉住** | `backtest.go` 的 `InputSet.Origin` + `Mode.Origin()`；`PinnedInputs` 只从事实臂记录取，`World.Acquire` 只现取 | `Origin` 与 `Mode` 不符即 `mixed_input`；`-smoke` 两模式各跑一次 |
| **F8 不可复现显式报出** | `Backtest.reproduce()` 逐条查四种 `Divergence`：`world_drift` / `output_mismatch` / `missing_input` / `missing_recorded_output` | replay 一旦有差异：`reproducibility=diverged`、`conclusion` 为空、`warning` 写明不归因 |
| **持久化 + 格式版本号** | `store.go`：`format.json`（v2）+ `journal.jsonl`（锚点 1 帧 + 每帧 forward/backward 两列 diff，每行自带 `v`/`kind`）+ `objects/<sha256>` | `reassay -read <state>` 只用 `encoding/json` 读，不启动运行时 |
| **变体表** | `variants.go`：代码常量闭表 `read@1` / `read@2` / `read@3` | 表外名字 → `unknown_variant`；HTTP 只收名字，不收实现 |

阶段 1 的完成判据（同 checkpoint / 同输入 / 只换一个变量 / 两臂都跑 / 输出 diff / 输入钉住 / 不可复现报出 / `claim` 拒绝 `selection`）由 `reassay -smoke` 一次跑完，任一不成立即非零退出。

三处刻意的取舍：

- **replay 的事实臂不重跑**：它直接沿用记录里的产出，报告里 `executed=false` 是明示，不是遗漏。
- **explore 不声称可复现**：`reproducibility` 是三态，explore 落到 `not_claimed`——把它写成 `true` 等于在一件没检查的事情上点头。
- **H5 / H6 是显式 stub**：`stub.go` 里那两条会出现在 `/v1/health`，`H5Redact` 一律报错而不是原样返回。

## UI 栈（全 Go）

**Go + htmx**：没有 TypeScript、没有 npm、没有构建步骤。htmx 2.0.11（0BSD，许可证见 `go/static/htmx.LICENSE`）vendored 在 `go/static/htmx.min.js`，随 `go:embed` 进单 exe。服务端 `html/template` 只渲染 `report` / `state` / `step` 片段，`hx-post` / `hx-get` 做异步局部交换，`hx-boost` 管三张脸导航；零手写 JS。

- **Assay**：三栏 composition —— 左 checkpoint chain / **Task set / Dimensions / Policy 空态骨架** / 闭变体表 / stubs，中只读逐步回放 + 配对测试 + 报告，右状态 inspector + **Eval / Approvals 空态骨架**。骨架面板只声明位置，不填假数据（与 H5/H6 stub 同一纪律）。
- **只读逐步回放**：`/ui/step?i=N` 返回片段；`STEP i / N`、`CHANGED PATHS`（与父帧按 blob id 真实比较）、`EVIDENCE`（该帧的 run / grant / conclusion）、scrubber（◀ ▶ / range / step strip / ←→ 键）。全部是 htmx 异步片段交换，**不写历史**。
- **Edit**：阶段 2 最小骨架已可用；**Brief** 仍是明示的阶段 3 占位页。

时间轴的帧数由 Edit 的保存次数决定，不为了填满 scrubber 造假帧。

**视觉设计系统是既有资产，不是随手写 CSS**：唯一来源是 `docs/design/assets/tokens/tokens.json`（2026-11-02 验收，light-first warm paper、signal 深青绿 `#0E6B5C`、禁紫/靛渐变、禁 chrome 用 pill），组件参考 `web/src/assay/style.css` 与 `docs/design/prototypes/assay.html`。`go/static/style.css` 是这套系统在 Go + htmx 下的移植，改用系统字体栈以免单 exe 依赖 CDN。改动视觉前先读 token；`go/ui_test.go:TestUIHonoursDesignSystem` 钉住不该退化的 token。

## 展示层 fixture（默认开，可关）

`go/fixtures.go` 造的是**「要研究什么」的规划面**：Task set / Dimensions / Policy / Eval / Approvals。目的是骨架阶段就能判断信息架构，不必等内核长出这些概念。

**硬边界**：fixture 绝不写 `journal.jsonl`、不写对象库、不被内核读取。快照 / run / diff / 结论 / 授权 / 可复现状态属于「发生了什么」的证据面，**永不造假**——证据可以编造的产品没有存在理由。每个面板带 `fixture` chip 与 `FixtureNotice`，topbar 有全局 `FIXTURES ON`；`REASSAY_FIXTURES=off` 一键回到诚实空态。契约 `TestFixturesNeverEnterTheJournal` 逐字检查落盘文件不含任何假值。

真实数据到位后，替换 `FixtureData` 的来源即可，模板的 `{{if .Fixtures}}` 分支不用改。

**旧三张脸前端没有丢**：完整 TS 实现在 `web/src/{assay,edit,brief}/` 与 `web/src/style.css`，成品截图在 `.screenshots/{assay,edit,brief,picker}.png`（2026-11-03/04），是上述 composition 与逐步回放的参照。`.trae-html-share-packages/docs/design-space.html.zip` 与 `docs/design-space.html` 是更早的**设计空间文档页**（深色、中文），不是三张脸界面；`docs/design/assets/` 是验收过的 token 设计包。

桌面壳已从 Electron 换成 **Wails v3**（`desktop/wails/`，独立 Go module、18MB exe；Windows WebView2、无 CGO / npm）。`web/`（TS）、旧 Electron 文件与 Python `src/` 冻结保留，**不删除、不再维护**；交付与验证只走 `bash go/build.sh` / `bash scripts/go_quality.sh`，桌面版另走 `bash desktop/wails/build.sh`，均不依赖 Node / npm / uv。

## 分支细节

- `docs/00-product.md` 保留定位、用户、价值排序、MVP 硬指标与「犹豫时问一句」；演进路线以本文件为准。
- `docs/09-eval-contract.md` 记统计层为何剪除；基础 AB 测试的边界见本文件阶段 1。
- `src/reassay/`、`web/`、`tests/` 冻结保留，**不删除**；等 Go 侧覆盖到同等能力再决定处置。
- 测试由另一路协作方维护，均不碰主代码：`go/contract_test.go`（不变量）、`go/fuzz_test.go`（5 个原生 fuzz）、`go/http_test.go`（10 个 HTTP 黑盒）。验证入口：`bash scripts/go_quality.sh`（契约 + fuzz + 9 个变异体 + CC 报告）、`bash go/build.sh`（测试门禁 + 单 exe）。已实测：`-smoke` 全通过、真实进程 HTTP 全端点、`-read` 纯 JSON 读取、`go:embed` UI 在 exe 内。
