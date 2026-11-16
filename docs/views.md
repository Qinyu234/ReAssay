# 三视图设计稿（Edit / Assay / Brief）

更新 2026-11-16。**设计稿 + 交付依据**（用户 goal：桌面 GUI）。从 [`0046`](adr/0046-three-views.md) 分化而来。[`0038`](adr/0038-delete-render-layer.md) STOP 已对本目标解除；实现落在 `desktop/`，不恢复 `40ea10b`。三层机制见 [`contract.md`](contract.md)。

## 1. 旧 UI 设计舍弃

`ADR-0015` 的撤回项 曾「撤回 Assay/Edit/Brief+Session 与桌面 Tauri 脚手架」；`ADR-0038` 删除 `web/`＋`desktop/`＋设计快照 41 文件（`style.css` 1059 行、静态稿 885 行、实际被服务的三脸 187 行、演示截图来自静态稿而非应用），废止 0035/0036/0037。**不恢复** git `40ea10b`，**不沿用** 0037「对齐 Claude Code 表面语言」的视觉口径。三视图是全新设计，不是旧稿演化。

舍弃的根由不是风格，是架构：旧层的真相在 CSS 与设计稿里（独立状态、可与应用不符）；新三视图的真相只在链里。

**设计开发文档（2026-11-16 已入库）**：用户偏好 → [`ui-user-preferences.md`](ui-user-preferences.md)；现代前端（Modern Web Guidance）→ [`ui-modern-web.md`](ui-modern-web.md)。仍是人拍板的 fact（可换版本、可当 A/B 臂），**不得**做成自动 scorer（[`0017`](adr/0017-ab-target.md)）。不恢复 `40ea10b`、不沿用 0035/0036/0037。见 [`contract.md`](contract.md) §8。

## 2. 三个视图＝三个 fold_id

`V = fold(chain, fold_id)`：纯派生、可丢、可重算、**不落自身状态**。UI 一律零本地真相。

| 视图 | 定位 | UI 参照 | fold 消费 | 允许的操作 |
|---|---|---|---|---|
| **Edit** | 沉浸生产，人类主动操作 | Marginalia 式双栏＋**逻辑行锚定**；主编辑区左/中＋右边缘批注栏；主区无边框、无工具栏、无行号栏背景色 | 当前受保护内容 的路径字节、`can(op,V)`、逆元清单、行级坐标、批注 fact | 写受保护内容（唯一 command 入口） |
| **Assay** | 审计、实验、讨论方向 | Nord + SMUI 证据审计面板；图标、文本；浏览器渲染大致中置 | 两条链的同名 fold、`first_difference`、`Incomparable(Missing[])`、denial、tip | 只读＋判定，不写受保护内容 |
| **Brief** | **构建态**：瓶装／模块／架构／硬件感设计；**运行态**：看阻塞落点 | **中央** n8n **点状网格**画布＋**左右外围**（调参／操作）；构建与运行可切换 | 任务／模块端口图、条件边、阻塞与重试、plan/call/τ（plan＝端口图） | 构建态画结构；运行态标阻塞；调参不写链；推进写盘与否见 open-questions D1 |

三视图的差别是**消费的可复原信息子集＋允许的操作**，不是「谁在看」。

### 2.1 UI 参考源（2026-11-15 用户给出，已核实页面内容）

用户给出两个网址作为设计参照。以下按**页面自述**登记，不含推测；本稿仍是未排期设计稿，两站都只是**形态参照**，不是依赖、不是真相来源、不进 feature（[`features.md`](features.md) §1）。

| 来源 | 页面实际是什么 | 对应 | 借 | 不借 |
|---|---|---|---|---|
| [shadcn.io](https://www.shadcn.io/) | **独立**项目，自述 *built on shadcn/ui*，**不是 shadcn/ui 官方站**；6,231 blocks / 14 templates / 175 组件，覆盖 React / Vue / Svelte / Solid，Tailwind CSS v4；React 可跑 Base UI / Radix / React Aria / Ark UI，其余跑 Ark UI；500 份品牌 `DESIGN.md`；自述 *code lives in your repo*（组件源码复制进仓库归自己所有，非 npm 依赖）；带 MCP server 让 AI agent 安装组件；组件免费、blocks/templates 属 Pro | **Assay** 的证据面板积木（表格 / 对话框 / 命令菜单 / 设置页），以及 §1「外部设计资产」的落地形态 | 组件**源码进仓库**这一形态（渲染资产 ≠ 状态真相，与「UI 零本地真相」不冲突）；`DESIGN.md` 作为**可换版本的外部 fact**（版本可换、可直接当 A/B 臂，仍不得做成自动 scorer） | Pro 付费 blocks/templates；MCP server 与 agent 自动安装链（外部运行时，不是本仓机制）；同时引入四套框架（破「第二运行时 / 多语言端口」STOP）；把它当 UI 真相来源或决定性审美 |
| [automatio.ai / Marginalia](https://automatio.ai/templates/marginalia) | 长文写作 App 模板：双层布局（正文手稿 ＋ 独立 margin rail）；**sentence-level anchoring**（句子级锚定：动态滚动重定位、活动行高亮、上下文注记可见性、句子感知标记）；隐藏批注开关、focus mode、cream paper 美学；smart export engine（带批注 PDF / Markdown / 纯文本 / **metadata exclusion toggle**）；页面明写**默认本地设备保存**、跨设备同步是付费功能；«When to skip» 明写不适合实时多人协作、短内容、**data-heavy dashboarding 与 kanban 式项目管理** | **Edit** 的双栏与锚定形状 | 双栏＋锚定、隐藏批注开关、导出时元数据可排除（**导出的是派生面，不是真相**） | **默认本地保存**（与「全部记录 / UI 零本地真相」正面冲突）；付费跨设备同步（第 4 类不排期、不预留接口）；把导出当真相出口；套用到 Assay / Brief（源自己排除了 dashboard 与项目管理画布） |

**一处粒度差异须记住**：§2 表写 Edit 为「Marginalia 式双栏＋**逻辑行锚定**」，而源模板是 **sentence-level anchoring（句子级）**。两者粒度不同；本仓取「逻辑行」属**有意偏离**，不是对源模板的忠实复述，引用时不得混为一谈。锚定坐标最终由链上的行级记录给出（§3「全部记录」），不由模板的 DOM 结构给出。

## 3. 「全部记录」的契约

pipeline 域内一切可观察状态变换都入链，不留 UI 本地状态：节点、触发条件与结束条件的增删改、条件边（上游结束 ⇒ 触发下游）的增删改、任务定义版本、阻塞起止、每次重试（带前次尝试 id 与原因）、执行证据、Marginalia 批注。

- 画布不是编辑器状态，是 `fold(chain)` 的投影；**图从不落盘，只有产生图的记录落盘**。
- 批注入链是 Edit→Assay 的数据契约；否则「为什么改这几行」属 C 类不可复现信息（`ADR-0039`「`sed -i` 命中了哪几行」的决策点例子），Assay 审不到。
- 重试是**新记录**不是覆盖；不带前次 id 会让 Assay 无法区分「同一任务跑两次」与「两个任务」。
- 与 `ADR-0045` 生长法则一致：新记录形状须先回答「写受保护内容吗？逆元是什么？」

## 4. Brief 的双态与任务定义形状

### 4.1 构建态 vs 运行态（用户 2026-11-16）

| 态 | 做什么 | UI |
|---|---|---|
| **构建** | 像瓶装／模块／架构／硬件设计：摆模块、定端口与条件边 | n8n **点状网格**上绘制；左右栏调参与检查 |
| **运行** | 看**阻塞位置**（卡在哪一模块／哪条边上） | 同一画布高亮阻塞；不靠第二真相 |

### 4.2 任务／plan＝端口图

任务＝**有 entry point(s) 与 endpoint(s) 的 pipeline**，类比 HDL。端口含义见 [`contract.md`](contract.md) §6（触发／结束条件，不拥有数据；连线＝控制流条件边）。

**已裁（2026-11-16）**：**plan 本质就是端口图**。现有 `plan::compile` 线性 ordinal 只是过渡实现，**不得**再当作最终形状；新工作按端口图演进。线性表与端口图曾冲突——裁决是端口图赢。类型落点：[`src/plan.rs`](../src/plan.rs) `PortGraph`／`compile_port_graph`（不写盘；Brief D1 仍开）。

**现成零件**：`session_ops` 状态机（阻塞／重试候选）；`order()` 对条件图给的依赖边做交换性／保序判定——仍是端口图执行层的输入源。

## 5. 边界不变

- `ADR-0017` 三禁仍守：不评分、不判胜负、不自动选优。Assay 的中置单列证据流（图标＋文本）自动满足；`incomparable` 是流中一等状态行，不是错误弹窗。
- `ADR-0038` 第 2 条的 STOP **未解除**：任何渲染层在出现符合 0017 的两臂记录之前不得进入主干；其后果段允许「以两臂举证为前提」重开。解封前置仍是 `ADR-0045` 的投影冷启动续跑验收。
- `ADR-0029` 流水线三 compiler 仍在冻结组，本稿不解冻。

未决条目（Brief 推进是否写受保护内容、臂序列引用、行级 `Edit` 同名消歧、`Incomparable` 与四字段投影合并）已从本稿移出，见 [`open-questions.md`](open-questions.md)。
