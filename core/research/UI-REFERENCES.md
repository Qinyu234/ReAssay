# 界面参考：机制、映射与截图留档

> 这份文档回答：`UI.md` §7 的八个参考产品，各自到底借什么、放到 ReAssay 的哪个视图、
> 什么不借、为什么。每一条都给出官方来源与截图，截图只作研究留档，**不进入产品资源**。
>
> 它不回答：具体 CSS、组件实现、像素级复刻。那些以 [`../UI.md`](../UI.md) 的
> V1–V16 与实现为准。

截图统一在 2026-11-22 从官方产品/文档页抓取或下载，尺寸 1600×1000；文件在
[`shots/`](shots/)。产品界面会变，截图是当时证据，不是永久规格。

## 1 VS Code：Workbench 的分区

![VS Code Workbench：Activity Bar、Primary Side Bar、Editor Groups、Panel、Status Bar](shots/vscode.png)

- **来源**：[Visual Studio Code User Interface](https://code.visualstudio.com/docs/getstarted/userinterface)，访问 2026-11-22。
- **借鉴的机制**：不是“三栏”这个形状，而是**每个区域有单一职责**：Activity Bar 只做
  全局入口，Side Bar 只做导航/树，Editor Groups 只放文档，Panel 只放问题/输出/终端，
  Status Bar 只放当前上下文。区域之间用明度与 spacing 分层，不靠粗边框。
- **映射 ReAssay**：Edit 左栏 = Explorer（文件树），中栏 = Editor，右栏 = 引用检查器；
  Brief 中栏 = 会话日志，右栏 = 选中事件；Assay 左栏 = Configuration 列表，
  中栏 = 当前版本控件面，右栏 = 版本历史。
  ReAssay 不单独造 Activity Bar，全局入口收在顶栏。
- **不照搬**：插件生态、Activity Bar 的图标堆叠、Editor Group 的任意拖拽分屏。
  这些会把“一个世界三种视角”变成“可配置 IDE”。
- **可执行结论**：任何新面板先回答“它属于哪个已有区域”；答不上来就不加。

## 2 macOS Finder：用明度分层，不用线框

![macOS 访达：侧栏比内容区亮一层，文件区没有面板边框](shots/finder.png)

- **来源**：[在 Mac 上使用访达](https://support.apple.com/zh-cn/guide/mac-help/mchlp2605/mac)，访问 2026-11-22。
- **借鉴的机制**：侧栏用**背景明度**与画布分开，内容区保持整块；分隔靠一层很轻的
  色差/留白，而不是 1px 灰线或卡片阴影。选中态用整行底色，不用描边。
- **映射 ReAssay**：左栏 `--surface` 比中栏 `--bg` 亮一层；右栏同左栏；分栏边界交给
  背景差，不画竖线。列表 hover/selected 只改填充与字重。
- **不照搬**：Finder 的彩色标签、半透明材质、图标网格。ReAssay 的彩色对象上限是 2
  （V2），标签色会直接破坏它。
- **可执行结论**：面板边界优先用背景差；新增 `border`/`box-shadow` 前先问 V13。

## 3 Obsidian：Backlinks 是列表，不是图谱

![Obsidian：左侧文件树、中间笔记、右侧关系图；Backlinks 在文档上下文中](shots/obsidian.png)

- **来源**：[Obsidian](https://obsidian.md/) 与 [Backlinks](https://help.obsidian.md/plugins/backlinks)，访问 2026-11-22。
- **借鉴的机制**：双向引用放在**当前文档的上下文**里，能回答“这篇引用了谁、谁引用了
  这篇”；引用项可点击回到来源；默认不要求用户先打开一张全局图。
- **映射 ReAssay**：Edit 右栏就是文件级 Backlinks：上半「引用」（本文件指向谁），
  下半「被引用」（谁指向本文件）。引用行显示来源行号；outgoing 只打开目标文件，
  incoming 跳到来源行。**不显示 diff。**
- **不照搬**：全局 Graph View、节点引力布局、把关系图当主界面。ReAssay 的 Assay
  是控制面，不是图；Trace 的关系由 Brief 的事件链表达。
- **可执行结论**：引用面板必须同时有「引用 / 被引用」两个方向；空方向要有空态，
  不能只显示总数。

## 4 Linear：密度、层级、键盘优先

![Linear：紧凑侧栏、问题正文、右侧上下文面板](shots/linear.png)

- **来源**：[Linear](https://linear.app/) 与 [Linear Docs](https://linear.app/docs)，访问 2026-11-22。
- **借鉴的机制**：在 14px 正文与 11px 等宽辅助信息之间建立稳定层级；行高紧、分组
  间距清楚；选中项用整行底色；右侧上下文面板与主内容同高、可滚动，不弹新页。
- **映射 ReAssay**：顶栏 46px、面板头 36px、列表行 24px 左右；数字全部等宽
  （V8）；选中行走 `data-emphasis="active"`；三视图固定左 256px / 右 320px，右栏
  检查器不覆盖中栏。
- **不照搬**：Issue-centric 的信息架构、状态机标签、把一切都塞进“issue 详情”。
  ReAssay 的中心是 File / Session / Configuration，不是工单。
- **可执行结论**：密度三档只允许改字号、行高、间距（V14），不允许改色相与层级。

## 5 GitHub：变更文件的导航与行级锚点

![GitHub Files changed：左侧变更文件树，右侧 diff，支持 split/unified](shots/github.png)

- **来源**：[Reviewing proposed changes in a pull request](https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/reviewing-changes-in-pull-requests/reviewing-proposed-changes-in-a-pull-request)，访问 2026-11-22。
- **借鉴的机制**：变更先按**文件**分组，再在文件内按**行**定位；文件树与 diff 共享
  一个选中态；行号是稳定锚点，评论/引用都挂在行上。
- **映射 ReAssay**：Edit 左栏文件树、中栏行号、右栏引用行都用同一套 `path:line`
  锚点；引用列表点击后打开文件并定位到行（incoming）。链记录仍按路径/行号查，
  但不把 diff 放进 Edit 右栏。
- **不照搬**：PR 的 review/approve 工作流、split/unified diff 视图、评论区。
  ReAssay 的可逆性由链与逆元表达，不由“批准”表达；diff 不作为 Edit 的默认面板。
- **可执行结论**：任何“跳到某处”的列表项必须带 `path` 与 `line` 两个字段；
  只给路径不给行号的引用不算完成。

## 6 n8n：画布只适合执行图，不适合 Assay

![n8n：节点画布、连线、执行按钮；节点是流程步骤](shots/n8n.png)

- **来源**：[n8n Docs](https://docs.n8n.io/) 与 [n8n](https://n8n.io/)，访问 2026-11-22。
- **借鉴的机制**：节点/边的空间布局能让人一眼看出**执行顺序与分支**；选中节点后
  在侧边看参数；执行状态（成功/失败）贴在节点上。
- **映射 ReAssay**：只映射到 **Brief/Trace** 的执行图；Assay 不采用画布。Assay 的
  中心是开关、滑块、选择、参数，不是节点编排。Edit 不采用画布。
- **不照搬**：把配置也画成节点、让用户拖线连接组件、用画布承载“实验”。那会把
  Context/Configuration 变成流程编辑器。
- **可执行结论**：画布/边只允许出现在执行图；配置面出现节点即违反 Assay 定义。

## 7 Temporal：Event History 是日志，不是流程抽象

![Temporal Event History：Compact / Timeline / Full History 三种视图](shots/temporal.png)

- **来源**：[Temporal Event History](https://docs.temporal.io/encyclopedia/event-history) 与 [Temporal Docs](https://docs.temporal.io/)，访问 2026-11-22。
- **借鉴的机制**：同一段历史提供**不同压缩级别**（Compact / Timeline / Full）；
  事件按时间排列，选中事件看字段；失败/重试是事件属性，不是另一套页面。
- **映射 ReAssay**：Brief 的会话日志就是 append-only Event History；工具调用、
  结果、链记录都作为事件追加；运行态由“最后一个调用有没有结果”推导，不写死字段。
- **不照搬**：Workflow/Activity 的编程模型、重试策略 DSL、把一切执行抽象成
  Workflow。ReAssay 的原子是文件指令与会话事件，不是 workflow。
- **可执行结论**：日志默认只显示摘要；展开才看字段；折叠必须有边界数字，不静默截断。

## 8 LangSmith：Trace 树 + 详情面板

![LangSmith Trace：左侧层级调用树，右侧 Input/Output/Attributes](shots/langsmith.png)

- **来源**：[LangSmith Observability](https://docs.smith.langchain.com/observability)，访问 2026-11-22。
- **借鉴的机制**：左侧是**层级调用树**（assistant → get_context → ChatOpenAI），
  右侧是选中节点的 Input/Output/Attributes；树与详情同屏，切换不丢上下文。
- **映射 ReAssay**：Brief 左侧会话/事件树，右侧选中事件的参数、结果、入链记录；
  链记录与模型声称**分栏显示**，不混成一条 Activity Feed。
- **不照搬**：只关注 LLM Trace、把 token/费用当主指标、厂商专属字段。ReAssay 的
  第一等对象是“实际发生的世界改动”，模型文本只是声称。
- **可执行结论**：任何“模型说做了”与“链上确实有”必须能并排对照；对不上要标红。

## 9 综合：机制 → 视图 → 约束

| 机制 | 放到哪个视图 | 变成哪条约束 |
|---|---|---|
| Workbench 区域单一职责 | 三视图 | 新面板必须归属已有区域 |
| Finder 明度分层 | 三视图 | 面板边界不用线框（V13） |
| Obsidian 双向引用 | Edit 右栏 | 引用/被引用两方向，可点击，不显示 diff |
| Linear 密度与层级 | 三视图 | 三档密度只改字号/行高/间距（V14） |
| GitHub 文件+行锚点 | Edit / Brief | 跳转必须带 `path` + `line` |
| n8n 节点画布 | Brief/Trace | 画布只用于执行图，不进 Assay |
| Temporal Event History | Brief | 会话 append-only，折叠有边界数字 |
| LangSmith Trace 树 | Brief | 声称与实际分栏，可对照 |

## 10 不采纳清单

- 不做全局 Graph View；引用只做当前文件的入/出列表。
- 不在 Edit 右栏放 diff；diff 不属于这一版的工作台。
- 不把 Assay 做成节点画布或流程编排器。
- 不做 PR 式 review/approve 工作流。
- 不用彩色标签体系；彩色对象上限仍是 2。
- 不引入第三方 UI 框架、图标字体或外链资源。
- 不把参考产品的品牌色、圆角、阴影带进来；只借信息结构。

## 11 截图索引

| 文件 | 产品 | 画面 |
|---|---|---|
| [`shots/vscode.png`](shots/vscode.png) | VS Code | Workbench 五个区域被标注 |
| [`shots/finder.png`](shots/finder.png) | macOS Finder | 访达侧栏与文件区 |
| [`shots/obsidian.png`](shots/obsidian.png) | Obsidian | 文件树、笔记、关系图 |
| [`shots/linear.png`](shots/linear.png) | Linear | 侧栏、问题正文、右侧上下文 |
| [`shots/github.png`](shots/github.png) | GitHub | Files changed 与 diff |
| [`shots/n8n.png`](shots/n8n.png) | n8n | 节点画布与连线 |
| [`shots/temporal.png`](shots/temporal.png) | Temporal | Event History 三种视图 |
| [`shots/langsmith.png`](shots/langsmith.png) | LangSmith | Trace 树与 Input/Output |
