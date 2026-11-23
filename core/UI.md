# 界面

> 本文是三个视图的界面规范：它们各自是什么、怎么排、什么能出现、什么不能出现，
> 以及可检查的界面不变量 V1–V16。
>
> 产品定义在 [`DESIGN.md`](DESIGN.md) §0–§3；数据来源在 [`API.md`](API.md)。

## 0 三个视图

三个视图是同一个世界的三种视角，不是三个应用。切换不改变色相，不重载，不重建
视图；只换中栏与右栏的内容。

| 视图 | 常见用户对象 | 定义 | 人在这里的动作 | 缺了它就不成立的东西 |
|---|---|---|---|---|
| **Edit** | **Workspace** | **Direct manipulation**：直接操作文件，理解代码、文件、结构，保留古典 IDE 的阅读与编辑习惯 | 读、选、改、保存、恢复、新建、重命名、删除 | 写回、撤销、引用/被引用 |
| **Brief** | **Project** | **Session & supervision**：以 append-only 会话日志为中心，看模型看见了什么、要求做什么、执行结果是什么 | `new` / `send` / `append` / `kill`、`compact` / `clear`；看运行状态、收结果 | 会话日志、运行状态、结果接收 |
| **Assay** | **Experiment** | **Control surface**：开关、滑块、选择、参数调整；用实验比较候选配置 | 选 Provider/Model/Persona、开关 Instructions/MCP/Skills、调预算与并发、组合与认证、跑实验 | 配置可见、版本可指认、实验可比较 |

用户对象只是入口：Edit 可以不打开 Workspace 而直接看一个 File；Brief 可以只有
Session 没有 Project；Assay 可以只编辑 Configuration 不创建 Experiment。视图不因
用户对象缺失而拒绝工作。对象之间是弱联系，见 [`OBJECTS.md`](OBJECTS.md) §2。

### 0.1 Assay 不是执行审查台

执行图、时间线、因果边属于 **Brief** 与按 **Trace** 筛选，不属于 Assay。Assay 的中心
是 **Context**（当前生效的配置快照）：哪些能力开着、用的是哪一版、参数是多少。

Assay 的控件类型以 [`DESIGN.md`](DESIGN.md) §3.1 为准：开关、滑块/数字、选择、
参数、组合、实验。没有后端的控件置灰并标 `未接线`，不做能拖的假滑块。只读执行图
（`session → tool → chain → path`）不属于 Assay；重写后从这一视图移除。

## 1 布局

三个视图共用一套骨架，左右栏宽度一致，只换中栏内容：

```
┌ 顶部：RA / Workspace / Project / Experiment / 视图 / 状态 / 设置 ┐
├ 左侧导航 ─────┬ 中间工作区 ─────────────────┬ 右侧检查器 ┤
└───────────────┴─────────────────────────────┴───────────┘
```

顶栏只留三类东西：品牌、三个对象槽、视图切换；链头、事件流、补账收进状态菜单。
搜索与命令面板在接上接口之前不出现，不摆禁用按钮。

| 视图 | 左 | 中 | 右 |
|---|---|---|---|
| Edit | 文件树（256px；新建 / 重命名 / 删除） | 编辑器 / 阅读器 | 选中行 + 引用 / 被引用（320px） |
| Brief | 会话列表 + 运行状态（256px） | 会话日志：消息、工具调用、结果 | 选中事件详情、入链记录（320px） |
| Assay | Configuration 列表（256px） | 当前版本的控件面 | 版本历史与当前版本摘要（320px） |

左右两栏用固定像素，不随视口百分比伸缩。中间画布优先，右栏是检查器，不是第二主栏。
在 1200px 视口下，Edit 仍有 624px 编辑宽度；不允许为了右栏把代码压成窄条。

Edit 的文件生命周期在左栏内完成，不弹全屏表单：文件树头部有紧凑的「新建文件」，展开
一行内联路径输入；普通文件行可右键或 Shift+F10 打开「重命名 / 删除」菜单，菜单项
可用方向键、Esc 关闭。重命名用内联输入，冲突显示可读错误；删除必须确认，并说明文件
进入 `.reassay` 隐藏区、内容在对象库、可沿链恢复，不写「永久删除」。有未保存修改时把
丢弃提示并入同一次确认，不让用户连点两次；删除成功后关闭对应标签；刷新文件树保留展开
状态与焦点。除右键菜单外，文件行聚焦后还可用 F2 重命名、Delete 删除；焦点在 Edit 根内且
不在文件树行或操作菜单时，F2 重命名当前文件。这些操作不新增第二个主操作，
`[data-primary]` 仍最多一个。

**Brief 的中心是会话日志**；运行状态从事件推导（最后一个工具调用有没有结果），
放在左栏与右栏，不另造一个「执行面」。消息流不是全部，但它是日志的主视图。

### 1.1 Assay 的三栏

Assay 左栏不再重复中栏的分类树。左栏是**真实的 Configuration 对象列表**；中栏是
选中 Configuration 的**当前版本**；右栏是**不可变版本历史**。

```
左：Configurations           中：当前版本                右：版本
  ● 默认配置      rev 3        模型 / 运行 / 能力           rev 3  刚刚
  ○ 长上下文实验  rev 1        [发布版本]                   rev 2  2 小时前
  + 新建                                                   rev 1  昨天
```

- 没有 Configuration 时，中栏只放一句话、一个名称输入和一个主操作「创建」。
- 新建与编辑在同一屏完成；不弹全屏表单，不先要求填一堆空字段。
- 只有「发布版本」是主操作。保存不是按钮堆里的同等选项。
- 右栏只列版本号、时间和当前版本摘要；历史版本不可改，不提供假回滚。
- 未接线的 Experiment 运行结果不画占位图；只在需要时用一行文字说明。

### 1.2 顶部对象槽

顶栏有三个对象槽，分别对应六个概念中的用户态对象：

| 槽 | 当前视图 | 选中后 | 未选中 |
|---|---|---|---|
| Workspace | Edit | 左栏显示该世界根的文件树 | 显示 `未选择 Workspace` + 打开入口，不阻塞 File 深链 |
| Project | Brief | 左栏按 Project 过滤 Session | 显示全部 Session，不强制归属 |
| Experiment | Assay | 中栏显示该实验的候选 Configuration 与结果 | 显示 Configuration 编辑器，可直接改配置 |

三个槽**弱联系、各自可选**：可以只选 Workspace 不选 Project/Experiment；切换视图不自动
补齐对象，也不因缺少对象而禁用视图。槽的选中状态进 URL，刷新可复现。

## 2 六条原则

### ① Context follows selection

选中什么，相关信息就出现在右侧检查器里，不打开新页面。

- Edit：选中一行 → 右侧显示该行内容、它引用了谁、谁引用了它。
- Brief：选中一条工具事件 → 右侧显示调用参数、结果、入链记录。
- Assay：选中一个 Configuration → 右侧显示不可变版本历史与当前版本摘要。

### ② Progressive disclosure

默认只展示必要信息。Assay 默认只展开「模型」与「运行」，能力、Instructions 与
组件折叠；折叠标题必须带数量（`能力 · 3`），不许静默截断。

Edit 的引用、Brief 的事件详情同理：先给一行摘要，选中后才展开字段。折叠必须有
边界数字（`+148 lines`、`12 events`）。

### ③ Stable navigation

三个视图共用同一套骨架；切换只换内容，不重排顶栏。左 256px、右 320px 固定，
中栏吃掉剩余宽度；不允许横向滚动。

### ④ Audit is not decoration

审计区必须**按来源分开**，不能混成一条漂亮的 Activity Feed：

| 来源 | 定义 | 数据来源 |
|---|---|---|
| **实际发生** | 真正落盘的 | 链记录（forward/inverse、hash、seq） |
| **模型声称** | 模型说自己做了什么 | assistant 消息文本，未落盘 |
| **用户操作** | 人做的 | 审批、comment、保存、撤销 |
| **系统推导** | 由前三者算出 | undo 预览、过期读判定、指纹变化 |

四者视觉必须可区分。任何一条「声称」没有对应「实际」时，必须标出来。

链记录与会话事件现在都带 `trace_id`/`span_id`，但界面还没有任何地方显示它们，
也没有按 trace 过滤的入口；这是界面债务，见 [`TRACE.md`](TRACE.md) §8。审计区
不能先画一个假的 Trace 面板。

### ⑤ Reversibility should be visible

凡涉及修改和执行的地方，同时显示五项：

1. 修改前后差异；
2. 操作影响范围（哪些路径）；
3. 是否可逆（`可逆` / `不可逆` / `需确认`）；
4. 恢复点（链上的 seq）；
5. 是否需要人工确认。

### ⑥ Calm is subtraction

默认视图只回答一个问题：**现在该看什么、该做什么**。不承载实现进度。

- 顶栏不放开不出来的搜索、命令、密度；它们在接上接口前不存在。
- 一个视图只有一个主操作。空态最多一句话 + 一个动作，不放并列的「选择 / 新建 /
  输入路径」三件套。
- 未接线只在**区域级**说明一次，不在每一行重复 `未接线`。
- 同一时刻最多一个彩色焦点；其余用字重、明度、留白分层。

密度仍可调，但收进「设置」，不占顶栏。三档只改间距与字号，不改布局：

| 档 | 正文 | 等宽 | 行高 | 块间距 |
|---|---|---|---|---|
| Comfortable | 14px | 11px | 22px | 16px |
| Default | 13px | 11px | 20px | 12px |
| Compact | 12px | 11px | 18px | 6px |

默认 Default。切换位置：设置面板「界面」。界面本身不再出现密度按钮组。

## 3 视觉规则

### 3.1 没有框，只有层

**界面里不许有框。** 一条闭合的描边把内容装进盒子，是暗色界面上最高频的视觉
噪声，而且它撒谎：框暗示「这是一个可以拿着走的单元」，可界面里真正有语义的
单元是行、是点、是竖条。

分层只靠两件事：

1. **明度**：内容区 `--bg`（最深），两侧 chrome 用 `--surface`（略亮）。三栏
   之间没有竖线，一眼能看出哪边是画布，全靠这一点明度差。
2. **留白**：分组靠间距和字号，不靠线。面板头与滚动内容之间只在需要时用
   `--hairline` 的 1px 内阴影分开，那是影子，不是边。

例外只有两种，都是**形状**不是框：

- **2px 单边条**：Active 的灰条、Critical 的红条；只出现在一条边上。
- **1px、透明度 ≤ 0.15 的柔和分隔**：确实需要一条线时只能用它。实色 1px 线
  在任何位置都是违规。

控件默认也不穿盒子：输入框、选择器、顶栏对象槽平时是透明的一行字，只在 hover、
focus、选中时出现一层填充。把每个控件都做成灰色小方块，是第二种「框」。

可编辑值必须能被认出来：输入框与选择器默认带一条 `--hairline` 的下划线（透明度
≤ 0.15），鼠标是文本/指针；hover 与 focus 只加一层填充。只读值没有下划线。

弹出层（状态菜单、设置面板）是唯一允许用一层柔和投影离开页面的元素；它仍然不画
实色边框。

### 3.2 强调四级与两个焦点槽

| 等级 | 何时 | 视觉表达 |
|---|---|---|
| **Passive** | 常态 | 灰（三档之一），不吸引注意 |
| **Active** | 正在发生 / 刚变化 | 灰 + 左侧 2px 竖条 + 字重 500 |
| **Attention** | 需要人决策、未入链 | 琥珀小点 + 短标签（≤2 字） |
| **Critical** | 失败、安全阻断 | 红色小点 + 短标签 |

- 颜色只给 Attention 与 Critical；Active 用灰度与形状表达。
- **两个焦点槽，每槽只放一个对象**：问题槽（Critical 优先于 Attention）+ 选中
  槽（蓝）。多出来的问题收进灰色计数 `+2`。
- **Focus Decay**：Active 在 6 秒后回落；Attention / Critical 不衰减，直到解决。
- 用户选中优先：事件只能占用问题槽，不抢选中槽。
- 颜色不是唯一手段：每个等级同时有形状与文字冗余，色盲与黑白屏下仍可分辨。
- 不许同时高亮一堆活动对象；三条同时 Active 时只留最新那条。

### 3.3 颜色与对比度

底色 `#1b1916`，面板 `#23201c`。暖灰而不是蓝黑：降低蓝光与冷色眩光，长时间阅读
更稳。比值按 WCAG 相对亮度算：

| token | 色 | vs 底 | vs 面板 | 门槛 | 用途 |
|---|---|---|---|---|---|
| `--text-strong` | `#ece5d8` | 14.00 | 12.95 | 4.5 ✓ | 正文、选中行 |
| `--text` | `#c4bcae` | 9.31 | 8.61 | 4.5 ✓ | 次要值 |
| `--text-weak` | `#9b9284` | 5.71 | 5.28 | 4.5 ✓ | 标签、注释 |
| `--focus` | `#9db6d4` | 8.42 | 7.78 | 3.0 ✓ | 选中、focus 环 |
| `--attention` | `#d6a55f` | 7.86 | 7.26 | 4.5 ✓ | 待决 |
| `--critical` | `#dd7f74` | 6.15 | 5.69 | 4.5 ✓ | 失败 |
| `--line-strong` | `#928878` | 5.02 | 4.65 | 3.0 ✓ | Active 的 2px 灰条、滚动条 |
| `--line` | `#38332c` | 1.40 | 1.30 | — | 只做填充，不画框 |
| `--hairline` | `rgba(255,246,230,.06)` | — | 1.13 | — | 唯一允许的分隔 |
| `--text-disabled` | `#756d61` | 3.44 | 3.18 | 豁免 | 仅禁用态 |

- 文字色不许低于 4.5（大字 18.7px 粗体以上可到 3.0）。
- 强调色与状态色只出现在小面积：一个 6px 点、一条 2px 线、一个短标签。
- 同一时刻最多两个彩色对象：问题槽一个 + 选中槽一个；其余全灰。
- 新加任何颜色，必须在上表补一行实测比值，否则不许进 CSS。

### 3.4 字体与数字

| 用途 | 栈 | 字号 |
|---|---|---|
| UI / 正文 | `Inter, system-ui, "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif` | 13px / 20px |
| 标签与动作 | 同上，不用全大写 | 11–12px |
| 代码正文 | `"JetBrains Mono", "Cascadia Code", Consolas, "Courier New", monospace` | 12px / 20px |
| 路径 / ID / 时间戳 / 数值 | 同上 | 11px / 18px |

不下载 webfont：本地回环、可能离线，字体是外部依赖里最不值的一项。数字一律
`font-variant-numeric: tabular-nums`，行号、seq、耗时、token 数不许因位数抖动。

全大写的 9px 等宽标签只适合数据密集的监控面板，不适合长时间阅读的工作台。新界面
用正常大小写的中文/英文标签，等宽只留给路径、ID、版本号与数字。

### 3.5 动效预算

光敏性癫痫由大面积亮度突变触发。这是安全约束，不是审美：

- **禁止**：闪白闪黑、循环脉冲、`>3Hz` 变化、全屏过渡、模式切换时重排顶栏。
- 三视图共用同一套底色与面板色；切换是硬切，不加交叉淡入。
- **允许**：hover / focus 的填充明度与字重，≤150ms；折叠展开与右栏替换，≤200ms；
  Active 竖条衰减 300ms。
- `prefers-reduced-motion: reduce` 下全部归零。
- 空间连续优先于过渡：右栏换内容时保持同一容器、同一位置。

### 3.6 键盘与焦点

- 全键盘可达：`Tab` 走完顶栏、左栏树、中栏、右栏；树与列表内用 ↑↓，`Enter`
  选中，`Esc` 清选区。
- Focus 环：2px 蓝 + 2px 偏移，任何可聚焦元素都有。
- 不自动抢焦点、不自动跳转；SSE 推来新记录时不许把滚动位置或选区带走。

## 4 数据标记

为了让断言有东西可抓，视图必须打出这些属性（不加样式，只做标记）：

| 属性 | 加在哪 | 含义 |
|---|---|---|
| `data-mode` | 三个视图根元素 | `edit` / `brief` / `assay` |
| `data-panel` | 左/中/右栏 | `left` / `center` / `right` |
| `data-emphasis` | 要被强调的元素 | `passive` / `active` / `attention` / `critical` |
| `data-focus-slot` | 占用焦点槽的元素 | `problem` / `selection` |
| `data-unwired` | 未接线的控件 | 值写缺的接口，同时进 `title` |
| `data-num` | 任何数值 | 必须配 `data-source` |
| `data-source` | 数值所在元素 | 产生它的接口，例如 `chain`、`file`、`sessions`、`references` |
| `data-object-slot` | 顶栏对象槽 | `workspace` / `project` / `experiment` |
| `data-object-id` | 槽的当前值 | 选中对象 id；空串表示未选择 |

`data-num` 与 `data-source` 成对出现：**没有出处的数字不许出现在界面上**。

## 5 界面不变量 V1–V16

断言写在**渲染结果**上，不写在实现里；检查器读 DOM、读 computed style，不读源码。

| # | 断言 | 判据 | 容差 |
|---|---|---|---|
| V1 | 三视图底色相同 | 依次切视图，`body` 的 `backgroundColor` 三次相等 | 精确 |
| V2 | 彩色对象 ≤ 2 且每槽 ≤ 1 | 可见 `[data-focus-slot]` 中 attention/critical 计数；selection 槽单独计 | 0 |
| V3 | 无横向滚动 | `documentElement.scrollWidth ≤ clientWidth` | +1px |
| V4 | 栏宽符合视图 | 左 256px、右 320px（三个视图相同）；中栏吃掉剩余宽度 | ±1px |
| V5 | 未接线可解释 | 每个 `[data-unwired]` 的 `title` 非空 | — |
| V6 | 文字对比度 ≥ 4.5 | 遍历可见文本节点，取最近非透明祖先背景，算 WCAG 比值 | 4.5（大字 3.0） |
| V7 | 无整屏过渡 | `body` 与 `[data-panel]` 的 `transition-property` 不含 `background`/`color`，或时长 0 | — |
| V8 | 数字不抖 | `[data-num]` 的 `font-variant-numeric` 含 `tabular-nums` | — |
| V9 | Tab 顺序 = 视觉顺序 | 可聚焦元素按（面板序, `offsetTop`, `offsetLeft`）排序，与 DOM Tab 顺序一致 | — |
| V10 | 焦点可见 | 聚焦首个可聚焦元素，`outline-width` 或 `box-shadow` 宽度 > 0，且颜色对比 ≥ 3 | — |
| V11 | 切视图不丢状态 | 切走再切回，中栏 `scrollTop` 与选中路径不变 | 0 |
| V12 | 数字都有出处 | `[data-num]` 元素必有 `data-source`，且值不是占位符 | — |
| V13 | 没有框、没有硬线 | 可见边 ≥3 条 → 框；恰 1 条且宽 <2px 而 alpha >0.15 → 硬线 | 0 |
| V14 | 密度三档真的改间距与字号 | 三档下 `font-size` 为 14/13/12px，行高与节点高逐档严格递减 | 0 |
| V15 | 控件不重叠、标签不被截断 | `assay` 可见 `.ctl-row` / `.cfg-row` 两两不相交；`.ctl-label` 截断时必有非空 `title`；行内控件落在行盒 ±2px | 0 |
| V16 | 每个视图最多一个主操作 | 当前视图内可见 `[data-primary]` 计数 ≤1；空态的主操作也必须走这个标记 | 0 |

V15 不再测执行图。Assay 重写成控件面后，旧的 `.gnode` / `.gedge` 检查删除；
`checks.js` 与 `tools/ui-check.ps1` 要同步，不能只改一边。

V16 是「重点明确且少」的可执行版本：主操作不是颜色最亮的按钮，而是**当前视图唯一
被标记为 primary 的动作**。设置面板、错误重试、对象新建都不抢这个标记。

V4 的前提是视口 ≥ 960px（窄屏规则会接管栏宽）；检查器固定 1600×1000。

### 5.1 怎么跑

`?check=1` 时 `app.js` 动态载入 `checks.js`，跑完把结果写进 `#check-report`
（每行 `V<n> PASS` / `V<n> FAIL <原因>`），并给 `html` 加 `data-check="pass|fail"`。

`tools/ui-check.ps1`：起 `hostserver`（指向种子世界）→ 用无头 Edge
`--dump-dom` 抓 `?check=1` → 从 `#check-report` 抠 PASS/FAIL，任一 FAIL 退出 1。

```
.\tools\ui-check.ps1            # V1–V16，全 PASS 才算过
.\tools\ui-check.ps1 -Selftest  # 注入故意违规的节点，抓不到就 FAIL
```

自检不仅要「报错」，失败理由还得出现约定的词（例如 V13 必须提到「被框住」或
「硬线」）；抓到了但理由不对，一样算不过。

## 6 实现

### 6.1 选型

**无框架、无构建、无 npm。** 原生 ES modules + CSS 变量，用 `//go:embed` 打进
`hostserver`，一个二进制就有一个界面。

理由不是「轻量」这种形容词，是三条具体的：

- 构建链最先烂。Go 侧没有外部工具；前端一旦需要 node 版本、lockfile、打包器，
  三年后第一个坏的就是它。
- 三视图的状态是「选了什么 + 数据变了」，没有需要框架接管的复杂更新。
- 打包器的主要价值是模块与压缩；ES modules 已有模块，本地回环不差几十 KB。

`hostserver -static <dir>` 仍可指向磁盘目录，开发时改完刷新即可。

### 6.2 文件

```
go/web/
  index.html      骨架：顶栏 + 三栏容器 + 三个视图挂载点
  style.css       变量、栅格、密度、四色、控件外观
  app.js          入口：URL/localStorage 状态、事件流、切视图
  api.js          端点 + EventSource；错误统一成 {status, message}
  dom.js          el() / fmtBytes / fmtTime 之类，不做虚拟 DOM
  views/edit.js   edit 的三栏：文件树、编辑器/阅读器、引用检查器
  views/brief.js  brief 的中栏与右栏
  views/assay.js  assay 的三栏
  views/setup.js  注册/BYOK stub 面板
  checks.js       界面不变量检查器
  embed.go        //go:embed
```

### 6.3 视图接口

```js
export function mount(root, ctx) {
  return { update(event) { /* 数据变了 */ }, destroy() {} }
}
```

`ctx` 只有四样：

| 字段 | 是什么 |
|---|---|
| `ctx.api` | `api.js` 的函数集合 |
| `ctx.state` | 只读快照：`{mode, workspace, project, experiment, path, session, config, selection, density}` |
| `ctx.select(kind, id)` | 改选区；`workspace` / `project` / `experiment` 只改槽，不切视图 |
| `ctx.on(name, fn)` | 订阅；`name` 目前只有 `"event"` 与 `"state"` |

切换视图只切 `hidden`，不重建视图：重建会丢滚动位置、丢选区、闪一下。

### 6.4 状态放在 URL

`#edit` / `#brief` / `#assay` 三个视图，顶栏对象槽用 `?ws=`、`?project=`、
`?experiment=`，其余用 `?density=`、`?path=`、`?session=`、`?seq=`、`?config=`。
刷新后位置不变，截图可复现。`?tool=` 是 Brief 的深链选区，必须配 `?session=`。
参数写出顺序固定，否则 V11 的整串比较会误报。

### 6.5 空、缺、错

- 接口还没有 → 灰控件 + `未接线` + `title` 说明缺什么；不放假按钮、不放假数字。
- 加载中 → 灰占位，不写「暂无数据」。
- 请求失败 → 红色错误块，显示状态码与原因，不吞。
- 数字从哪来 → 一律来自接口；计数必须能追溯到某次响应。

## 7 参考

详细调研、机制映射与截图留档见 [research/UI-REFERENCES.md](research/UI-REFERENCES.md)。

| 产品 | 借鉴 | 不照搬 |
|---|---|---|
| VS Code | Workbench、Explorer、Editor、Panel 的分区 | 插件生态的复杂性 |
| macOS Finder / IDE | 侧栏比画布亮一层，用明度分层而不画分隔线 | 强边框、强阴影的面板堆叠 |
| Obsidian | Backlinks、双向引用 | 过度强调知识图谱 |
| Linear | 密度、导航、信息层级 | Issue-centric 组织方式 |
| GitHub | Review、Diff、Comment | PR 的固定工作流 |
| n8n | Canvas、节点检查 | 仅面向静态流程的思维 |
| Temporal | Event History、运行检查 | 把所有执行抽象成 Workflow |
| LangSmith | Trace、层级调用、运行观测 | 只关注 LLM Trace |

### 7.1 为什么不是 TUI，也不是 CLI

TUI 的生态位是「命令行工具自己的界面」，不是三栏工作台：

1. **宽度**：Edit 要文件树 + 代码行 + 引用检查器，Assay 要 Configuration 列表 + 控件 + 版本历史；
   80 列里没有这些的位置。
2. **可检查性**：V1–V16 全部跑在 DOM 与 computed style 上；换 TUI 等于把这一套
   删掉。
3. **分发**：界面 `//go:embed` 进同一个二进制，打开回环 URL 就是全部世界；TUI
   要特定终端、字体、键位。

人机入口只有 web 一个。`cmd/msg`、`cmd/undo`、`cmd/seed` 是运行时与运维进程，
不是给人机交互的产品界面。

## 8 这一版不做

前端路由库、图标字体（用内联 SVG 或文字）、动画、多主题、i18n、语法高亮。
这一版只有暖灰一套；浅色纸面以后再做，不先加一个半成品的主题开关。语法高亮是纯
装饰，排在数据与交互之后；真要做也只在 Edit 中栏做，且不许引入第三种颜色。

Assay 这一版做 Configuration 的版本编辑：Provider/Model、Persona、Instructions、
组件与预算；认证与 Experiment 运行结果还没有后端，不造假控件、不画占位图。执行图、
时间线、因果边回到 Brief 与 Trace 筛选，不要继续往 Assay 里加。
