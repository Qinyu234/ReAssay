# ReAssay 定位 / 口味 / 流程审计（只读）

> 读法：`docs/research/*.md`(7)、`docs/features/*.md`(31)、`docs/archive/*.md`(3)、`docs/README.md`、`README.md`、`ROADMAP.md`、`desktop/README.md`、`.agents/skills/fret-requirements/SKILL.md`、`docs/detail/feedback-form.md`，并交叉抽查 `docs/contract.md`、`docs/00-goal.md`、`docs/02-priority.md`、`docs/views.md`、`docs/adr/*`、`docs/requirements/README.md`。标注「声称」= 只在文档里写下；「证据」= 能在代码/测试/文件数上对上。

## 1. 定位

- 对谁：做"工作系统实验"的单个开发者；`docs/00-goal.md` 原话 "a lightweight single-machine work-system experiment"。
- 替代什么：替代"会话日志 / trace→dataset→scorer"式工作流——真相换成 append-only 链，比较换成第一差异（`docs/research/warp-factories.md`）。
- 与通用 Agent Framework：`docs/00-goal.md` Non-goal 1 "Not a general Agent Framework: no all-scenario coverage or feature race"；同页 "not bound by the Agent Framework ecosystem"。
- 与 Claude Code：全仓只出现一次，且是反面参照——`docs/adr/0038-delete-render-layer.md` "aligning with Claude Code's surface language"，等于 "handing the facade to another product's palette"。
- 与 Cursor：诚实说明——文档通篇未点名 Cursor；`docs/research/warp-factories.md` 的 nine-vendor 列表与 Non-goal 1 是唯一间接覆盖。
- 一句话自我定义：`README.md` "真相＝append-only 链；视图＝纯派生投影"。
- 唯一自认的发明：`docs/00-goal.md` "sole invention = `denial` + permission judgment"；`docs/detail/reference-es.md` §0 再收窄为 "`denial` entering the chain + `can(op,V)` as a first-class projection"。
- 目标框架：G1 A/B 优先 / G3 最小内核 / G4 受控扩展，G2 明写是约束不是目标（`docs/00-goal.md`）。
- 反面自称：`docs/detail/12-evaluation-criteria.md` 三条第一原理 "Fast · Trial and Error · From Zero"。

## 2. 行业对照结论：别人已有 → 不复刻 vs 自家唯一

- 已有→不复刻（内核）：ES+CQRS 的 `fold/apply`、可丢弃投影、revision（ZedToken 式）、expected-version（`docs/detail/reference-es.md` §2）。
- 已有→不复刻（记录与比较）：trace JSONL（Penguin）、逐步状态哈希（TigerBeetle）、A/A 保真（Kitaru）、"first divergence"（Shadow）、中点 fork（Burr/Rewind）（`docs/research/warp-factories.md`）。
- 已有→不复刻（需求侧）：FRETish/ANTLR 解析、四种形式化、Kind2 可满足性/可实现性、诊断引擎（`docs/research/fret-pipeline.md`）。
- 已有→不复刻（语言侧）：SBVR/STE/ACE、grammar-constrained decoding（`docs/research/cnl-and-formal-methods.md` §2）。
- 已有→不复刻（记忆）：小摘要注入 + 检索，25KB/200 行与 2500 token 上限（`docs/archive/04c-memory-survey.md`）。
- 自家唯一：`denial` 进链 + `can(op,V)`；`docs/adr/0045-projection-first.md` §8 "Only one cell has no standard"。
- 护城河不是单点而是合取：历史事件流 × 同起点双臂 × 只报第一差异零评分 × 语法可从头替换 × `(path,bytes)` 内容模型（`docs/research/warp-factories.md` §precise gap）。
- 必须自建的 11 项：`docs/detail/features-build-reuse.md` §2.3 B1–B11，每项都写了"为何现成的不够"。
- 反向证据也在：Warp 自认 "only support retroactive measurements"、"don't provide true A/B testing"（同上，grade A 引文）。
- 「声称」与「证据」分界：合取护城河是文档自我评价（研究档案，非决策）；11 项中 B4/B5/B8/B9 标注 delivered，其余 frozen 或 design only。

## 3. 明确拒绝的路线

- 不做通用 Agent Framework、不做功能竞赛：`docs/00-goal.md` Non-goal 1、6。
- 不做插件生态、不养第三方依赖与长期兼容：Non-goal 2。
- 不做企业协作 / 多租户 / 部署优先：Non-goal 3。
- 不做全自治平台："human judgment, control and experimentation still matter"（Non-goal 4）。
- 不抽象先行："no View/Workflow/Task ahead of need; no infrastructure without a consumer"（Non-goal 5）。
- 不自研 ES/CQRS 内核（Non-goal 7）。
- 不引 CloudEvents/Aggregate/Saga/Process Manager/物理读写分离/消息中间件（Non-goal 8）。
- 不做评分 / 胜负 / 自动选优——但只在 A/B 靶心层禁止，明写"不得外推"（`docs/adr/0017-ab-target.md` + `docs/detail/12-evaluation-criteria.md`）。
- 不做多设备 / 随身云，且 "no reserved interface"（Non-goal 11、ADR-0049）。
- 不做渲染层：`docs/adr/0038-delete-render-layer.md` 一次删 41 个文件；2026-11-16 为目标解封，但 "no restore of 40ea10b"。
- 不做第二运行时：Electron/TS、YoloFS 内核模块、多语言端口、AMSP 第二协议（`docs/adr/0015-build-or-reuse.md`、`0006-rust.md`）。
- 不拉 Warp 代码：MIT vs AGPLv3 + 专有控制面（`docs/adr/0045-projection-first.md` §7）。
- 不做程序级 backtest："program equivalence is undecidable"（`docs/adr/0047`）。
- 不做 diff/trace 仪表盘、cross-framework schema、orchestration/HITL、VM fork（`features-build-reuse.md` §2.4）。
- 不把成本归因写进链（同上）；不给某些词一等名（`world`、"把 observation 叫 Event"）（`docs/detail/reference-es.md` §0）。
- 默认不建：A1 把"系统必须拒绝什么"当第一问，"BUILD 必须证明现成的守不住哪条约束"（`docs/detail/12-evaluation-criteria.md`）。

## 4. 口味与工程观（每条一句）

- 删除优先：默认删而非重构，删前留可恢复快照（`12-evaluation-criteria.md` "Deletion first"）。
- 能重写就不打补丁：`docs/adr/0050-sed-only-line-edits.md` 直接删掉 `edit`/`insert`/`truncate`，只留 `sed -i`。
- 同一口味用在逆元上：`docs/features/F31-edit-revert-anchored.md` 把"行号逆元"重写成"内容锚定块还原"，而不是给行号打补丁。
- less is more：表面积单调（surface monotonicity）是六准则之一，增长须拿双臂证据换（`12-evaluation-criteria.md`）。
- 正确性先于效率：F31 "exactness first, then speed on top of it"，优化目标另登记为 W11 而不牺牲锚点。
- 借用而非发明：只借格式/契约/单向导入（"From Zero"、`docs/adr/0006-rust.md`）；"borrow the structure, not the noun" 后被撤销为直接用行业词（`reference-es.md` §0/§5）。
- ZFS 式心智模型：`README.md` "日志等价保留了全部信息，FS 实体只是它的 cache"；快照可丢、真相不丢。
- 单机：内核不依赖外部 crate（P14）、无 C/C++ 翻译单元（P15），单机是目标级约束而非权宜。
- 不做渲染层：先有可比较的实验，再谈可视化（`docs/adr/0038-delete-render-layer.md` Consequences）。
- 观察≠判断：投影是 observation，不能当 comparator（`docs/adr/0045` §1、`docs/features/F06-readonly-projection.md` Boundary）。
- 模糊即缺陷：禁 `should/may/尽量/通常`，含糊词直接编译失败（`FRET-002/003`，`docs/requirements/README.md`）。
- 只承认可复现：门里只用可复现项；不装 FRET 是因为四层依赖会让"门红"变成"某个二进制没装好"（`docs/research/fret-pipeline.md` §5）。
- 承认边界：`docs/requirements/README.md` §12 自评 17 条 P 中 6 条真证明、10 条部分、1 条不成立（已修）。
- 拒绝假 UI：`docs/research/ui-feature-audit.md` 把"假阻塞"判为 🔥，用户裁决是"不显示"。

## 5. 工作流程

**需求账本（FRET / P 表 / R 表）**
- 两张表同一句型、同一 parser、ID 各自连续：R 表管运行时（kernel/interface），P 表管产物与流程（project）（`docs/requirements/README.md` §10）。
- 九列含 `时序`（必须人声明，机器猜不出）、V&V、Feature、代码符号、见证测试（同上 §3）。
- 命令 `req formalize|record|check --record|status`；`skip` 不算通过，`passed=n/m` 是覆盖率（同上 §5/§7、`docs/features/F20-requirement-ledger.md`）。
- 需求表 `include_str!` 编进二进制，文档改了不重编译就会出现两套说法（同上 §6）。
- 账本自检 R20 不写进自己的检查——"写自己失败"没有意义（`F20`）。
- 证据：`tests/requirements_fret.rs`、`tests/doc_code.rs` 存在；`src/requirement.rs` 有 10 个 monitor（r01–r20 子集）；P 表 17 行、F 页 31 个与索引一致。

**反馈 spec 表单**
- 12 字段一块一事，`?` 合法且"只会变成反问，不会变成我的猜测"（`docs/detail/feedback-form.md`）。
- `promise` 字段决定分类：`promise: none` + `class: defect` 被判为矛盾——没有承诺就没有可违反的东西。
- `defect` 车道：先写红见证再改代码，产出 1 条 `[R##]` + 1 个在当前构建上失败的测试。
- 拒绝的形状写清楚了：没有 `did` 的"优化一下"、把修复方案写进 `actual`、一块多事（同上 §Shapes rejected）。

**ADR**
- 事后记录（after-the-fact）、一题一 ADR，不写机制、不写排序、不写未排期设计（`docs/adr/README.md`）。
- 历史正文不重写，只加横幅与术语注；机制真相只在 `docs/contract.md`。

**验收与门禁**
- 三道硬门：需求 → 设计 → 交付，过不了不进下一阶段，设计门必须留 ADR（`docs/adr/0001-three-gates.md`）。
- `scripts/check.ps1`：fmt → build → 默认门，`-Slow`/`-Full`/`-Mutants` 逐级加；门是串行的（两个 cargo test 抢锁会挂）。
- 证据：`tests/` 19 个测试文件（含 `projection_cold_start.rs`、`replay_undo_equiv.rs`、`permission_table.rs`）。

**承诺分期（alpha/beta/rc）**
- channel ≠ stage：`dist/alpha` 只是发布槽，stage 才是承诺；"the folder name is not a claim"（`desktop/README.md`）。
- 四档承诺：pre-alpha 无承诺 / alpha 沙箱可丢 / beta 重启与原地升级存活 / rc 冻结且不许新事件类型。
- 反馈表的 `promise` 直接决定"什么算缺陷"——把承诺变成可判定分类器，而不是口号。
- 冻结也写清解冻条件：A/B 的解冻前提是投影冷启动续跑验收（`docs/adr/0045-projection-first.md` §5/§6）。

## 6. 「我的特色」候选清单

1. 负空间入链：拒绝也是记录，`docs/features/F03-denial-in-chain.md`（重放能复现同一次拒绝）。
2. `can(op,V)`：权限是投影上的纯函数，因而可 replay/diff/A/B；且"权限跟人走，不跟视图走"（`docs/contract.md` §1、`docs/research/ui-feature-audit.md` §0）。
3. 需求账本上链：`requirement/1` + `requirement-check/1`，"已验收"是链上事实而非自述（`F20`）。
4. 干净验收臂：验收臂只收到"验收标准 + 链"，结构体里没有日志字段——"clean is not an adjective but a type"（`docs/features/F27-clean-verify.md`）。
5. 内容锚定逆元：行号只作 tie-break 提示，找不到内容就拒绝，而不是猜（`F31`）。
6. 语法层不可表达 = 编译失败，且不写 denial（`docs/features/F08-syntax-admission.md`）——与"事后拦截"相反。
7. 承诺分期 × 反馈 spec：stage 直接变成缺陷判据（`desktop/README.md` + `docs/detail/feedback-form.md`）。
8. 护城河按"合取"定义而非单点，并自认单点会被侵蚀（`docs/research/warp-factories.md`）。

## 7. 文档自身的毛病（诚实，5 条）

1. 重复：禁词表与"三禁令只在 0017 层生效"至少在 `00-goal`、`01-prd`、`contract`、`reference-es`、`adr/README`、`12-evaluation-criteria` 六处重述。
2. 过期一：`docs/views.md` §2 的 "Allowed ops" 列已被 `docs/research/ui-feature-audit.md` §0 判为设计错误（"features are not restricted by the view"），该表至今未改，只写 "pending"。
3. 过期二：`docs/archive/desktop-gap.md` 自称历史快照，却仍被 `desktop/README.md` 当"usage gap"入口；`docs/features/F18-brief.md` 仍写 "run state can mark the blocked nodes"，与 audit B3"假阻塞已删"冲突。
4. 文档/代码比：`docs/` 120 个 md、4656 行 vs `src`+`crates` 81 个 rs、30801 行（行数约 1:6.6，但文件数近 1.5:1），且 P01–P17 有一半在约束文档自己（元文档）。
5. 版本靠横幅叠加、未决项不收敛：0015/0017/0038/0045 顶部叠 2–3 层 Amended/Supplemented/Unsealed；`ROADMAP.md` 写 "Scheduled: Empty"，而 `docs/detail/open-questions.md` 有 10 条 W 加 A–V 共 12 组未决。
