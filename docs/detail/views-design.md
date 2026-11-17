# 三视图设计细节（从 views 下沉）

从 [`../views.md`](../views.md) §2.1–§4 拆出。三视图表与边界仍在 views 主文档；本文存参考源、全部记录契约、任务/端口图形状。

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

任务＝**有 entry point(s) 与 endpoint(s) 的 pipeline**，类比 HDL。端口含义见 [`contract.md`](../contract.md) §6（触发／结束条件，不拥有数据；连线＝控制流条件边）。

**已裁（2026-11-16）**：**plan 本质就是端口图**。现有 `plan::compile` 线性 ordinal 只是过渡实现，**不得**再当作最终形状；新工作按端口图演进。线性表与端口图曾冲突——裁决是端口图赢。类型落点：[`src/plan.rs`](../../src/plan.rs) `PortGraph`／`compile_port_graph`（不写盘；Brief D1 仍开）。

**现成零件**：`session_ops` 状态机（阻塞／重试候选）；`order()` 对条件图给的依赖边做交换性／保序判定——仍是端口图执行层的输入源。

