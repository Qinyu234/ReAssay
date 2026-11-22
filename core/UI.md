# 界面

> 本文是三个视图的界面规范：它们各自是什么、怎么排、什么能出现、什么不能出现，
> 以及可检查的界面不变量 V1–V15。
>
> 产品定义在 [`DESIGN.md`](DESIGN.md) §0–§3；数据来源在 [`API.md`](API.md)。

## 0 三个视图

三个视图是同一个世界的三种视角，不是三个应用。切换不改变色相，不重载，不重建
视图；只换中栏与右栏的内容。

| 视图 | 定义 | 人在这里的动作 | 缺了它就不成立的东西 |
|---|---|---|---|
| **Edit** | **Direct manipulation**：直接操作文件，理解代码、文件、结构，保留古典 IDE 的阅读与编辑习惯 | 读、选、改、保存、比较、恢复 | 写回、撤销、引用/被引用 |
| **Brief** | **Delegation & supervision**：管理执行主体、任务、权限、运行状态和结果接收 | 发起、追加、终止、批准/拒绝、看谁在跑、收结果 | 发起、审批、运行状态、结果接收 |
| **Assay** | **Control surface**：开关、滑块、选择、参数调整；进阶做实验 | 选 Provider/Model/Persona、开关 Instructions/MCP/Skills、调预算与并发、组合与认证、跑实验 | 配置可见、版本可指认、实验可比较 |

### 0.1 Assay 不是执行审查台

执行图、时间线、因果边属于 **Brief** 与 **Trace**，不属于 Assay。Assay 的中心
是**当前配置**：哪些能力开着、用的是哪一版、参数是多少。

当前 `assay` 视图仍是只读历史图（`session → tool → chain → path`），这是待纠正
的实现偏差，不是设计。重做时按下面的控件面来：

| 控件 | 调什么 |
|---|---|
| 开关 | Instructions 组、MCP、Skill、工具、思考 |
| 滑块 / 数字 | Context 预算、最大步数、位置数、超时、温度、最大输出 |
| 选择 | Provider、Model、Persona、组件版本、工程 |
| 组合 | 指令集 + 工具集 + Persona + MCP → Composition |
| 认证 | Composition 的证据、版本、是否可部署 |
| 实验（进阶） | 候选配置在历史场景上的 Bench 对比 |

没有后端的控件置灰并标 `未接线`，不做能拖的假滑块。

## 1 布局

三个视图共用一套骨架，允许各自重新分配左右空间：

```
┌ 顶部：Workspace / Project / 链头 / 全局搜索 / 命令面板 ┐
├ 左侧导航 ─────┬ 中间工作区 ─────────────────┬ 右侧检查器 ┤
└───────────────┴─────────────────────────────┴───────────┘
```

| 视图 | 左 | 中 | 右 |
|---|---|---|---|
| Edit | 文件树 + 反向引用（280px） | 编辑器 / 阅读器 | 选中行、引用、diff（38%） |
| Brief | 会话列表 + 执行主体（280px） | 执行面：谁在跑、跑到哪、等什么 | 审批、阻塞卡、结果（42%） |
| Assay | 配置树：Provider / Persona / Instructions / 组件（240px） | 控件面：开关、滑块、选择、参数 | 选中项的版本、来源、证据（40%） |

**Brief 的中心不是消息流，是执行面**；消息流只是输入之一。当前把消息流放中栏，
是按「聊天记录查看器」退化后的结果，属于待纠正的偏差。

## 2 六条原则

### ① Context follows selection

选中什么，相关信息就出现在右侧检查器里，不打开新页面。

- Edit：选中段落 → 右侧显示该段落的 diff、它引用了谁、谁引用了它。
- Brief：选中一条工具事件 → 右侧显示调用参数、结果、入链记录。
- Assay：选中一个配置项 → 右侧显示版本、来源、依赖、证据。

### ② Progressive disclosure

默认只展示必要信息。Assay 的配置项默认只有四项：

```
名称 · 类型 · 状态 · 版本
```

点击后才展开参数、依赖、认证证据。折叠必须有边界数字（`+148 lines`、`12 events`），
不许静默截断。

### ③ Stable navigation

三个视图共用同一套骨架；切换只换内容，不重排顶栏。左栏宽度每视图可变，右栏为
视口百分比；中栏最小宽度由右栏让出，不允许横向滚动。

### ④ Audit is not decoration

审计区必须**按来源分开**，不能混成一条漂亮的 Activity Feed：

| 来源 | 定义 | 数据来源 |
|---|---|---|
| **实际发生** | 真正落盘的 | 链记录（forward/inverse、hash、seq） |
| **模型声称** | 模型说自己做了什么 | assistant 消息文本，未落盘 |
| **用户操作** | 人做的 | 审批、comment、保存、撤销 |
| **系统推导** | 由前三者算出 | undo 预览、过期读判定、指纹变化 |

四者视觉必须可区分。任何一条「声称」没有对应「实际」时，必须标出来。

### ⑤ Reversibility should be visible

凡涉及修改和执行的地方，同时显示五项：

1. 修改前后差异；
2. 操作影响范围（哪些路径）；
3. 是否可逆（`可逆` / `不可逆` / `需确认`）；
4. 恢复点（链上的 seq）；
5. 是否需要人工确认。

### ⑥ Density is adjustable

三档，只改间距与字号，不改布局：

| 档 | 正文 | 等宽 | 行高 | 块间距 |
|---|---|---|---|---|
| Comfortable | 15px | 12px | 26px | 16px |
| Default | 14px | 11px | 24px | 12px |
| Compact | 13px | 11px | 20px | 6px |

默认 Default。切换位置：顶栏右侧，与命令面板同组。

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

底色 `#14161a`，面板 `#1a1d22`。比值按 WCAG 相对亮度算：

| token | 色 | vs 底 | vs 面板 | 门槛 | 用途 |
|---|---|---|---|---|---|
| `--text-strong` | `#d4d8dd` | 12.65 | 11.80 | 4.5 ✓ | 正文、选中行 |
| `--text` | `#9aa0a6` | 6.86 | 6.40 | 4.5 ✓ | 次要值 |
| `--text-weak` | `#808690` | 4.94 | 4.61 | 4.5 ✓ | 标签、注释 |
| `--focus` | `#7aaaff` | 7.78 | 7.26 | 3.0 ✓ | 选中、focus 环 |
| `--attention` | `#d9a441` | 8.05 | 7.51 | 4.5 ✓ | 待决 |
| `--critical` | `#f25a5a` | 5.51 | 5.14 | 4.5 ✓ | 失败 |
| `--line-strong` | `#6a6f76` | 3.58 | 3.34 | 3.0 ✓ | Active 的 2px 灰条、滚动条 |
| `--line` | `#2a2e35` | 1.33 | 1.24 | — | 只做填充，不画框 |
| `--hairline` | `rgba(255,255,255,.045)` | — | 1.10 | — | 唯一允许的分隔 |
| `--text-disabled` | `#6a6f76` | 3.58 | 3.34 | 豁免 | 仅禁用态 |

- 文字色不许低于 4.5（大字 18.7px 粗体以上可到 3.0）。
- 强调色与状态色只出现在小面积：一个 6px 点、一条 2px 线、一个短标签。
- 同一时刻最多两个彩色对象：问题槽一个 + 选中槽一个；其余全灰。
- 新加任何颜色，必须在上表补一行实测比值，否则不许进 CSS。

### 3.4 字体与数字

| 用途 | 栈 |
|---|---|
| UI / 正文 | `Inter, system-ui, "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif` |
| 代码 / 路径 / ID / 时间戳 / 数值 | `"JetBrains Mono", "Cascadia Code", Consolas, "Courier New", monospace` |

不下载 webfont：本地回环、可能离线，字体是外部依赖里最不值的一项。数字一律
`font-variant-numeric: tabular-nums`，行号、seq、耗时、token 数不许因位数抖动。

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
| `data-source` | 数值所在元素 | 产生它的接口，例如 `chain`、`file`、`sessions` |

`data-num` 与 `data-source` 成对出现：**没有出处的数字不许出现在界面上**。

## 5 界面不变量 V1–V15

断言写在**渲染结果**上，不写在实现里；检查器读 DOM、读 computed style，不读源码。

| # | 断言 | 判据 | 容差 |
|---|---|---|---|
| V1 | 三视图底色相同 | 依次切视图，`body` 的 `backgroundColor` 三次相等 | 精确 |
| V2 | 彩色对象 ≤ 2 且每槽 ≤ 1 | 可见 `[data-focus-slot]` 中 attention/critical 计数；selection 槽单独计 | 0 |
| V3 | 无横向滚动 | `documentElement.scrollWidth ≤ clientWidth` | +1px |
| V4 | 栏宽符合视图 | 左固定（edit/brief 280、assay 240），右为视口百分比（38/42/40） | ±1px |
| V5 | 未接线可解释 | 每个 `[data-unwired]` 的 `title` 非空 | — |
| V6 | 文字对比度 ≥ 4.5 | 遍历可见文本节点，取最近非透明祖先背景，算 WCAG 比值 | 4.5（大字 3.0） |
| V7 | 无整屏过渡 | `body` 与 `[data-panel]` 的 `transition-property` 不含 `background`/`color`，或时长 0 | — |
| V8 | 数字不抖 | `[data-num]` 的 `font-variant-numeric` 含 `tabular-nums` | — |
| V9 | Tab 顺序 = 视觉顺序 | 可聚焦元素按（面板序, `offsetTop`, `offsetLeft`）排序，与 DOM Tab 顺序一致 | — |
| V10 | 焦点可见 | 聚焦首个可聚焦元素，`outline-width` 或 `box-shadow` 宽度 > 0，且颜色对比 ≥ 3 | — |
| V11 | 切视图不丢状态 | 切走再切回，中栏 `scrollTop` 与选中路径不变 | 0 |
| V12 | 数字都有出处 | `[data-num]` 元素必有 `data-source`，且值不是占位符 | — |
| V13 | 没有框、没有硬线 | 可见边 ≥3 条 → 框；恰 1 条且宽 <2px 而 alpha >0.15 → 硬线 | 0 |
| V14 | 密度三档真的改间距与字号 | 三档下 `font-size` 为 15/14/13px，行高与节点高逐档严格递减 | 0 |
| V15 | 当前只读图不重叠、边贴盒子 | `assay` 可见 `.gnode` 两两不相交；`path.gedge` 端点落在节点盒 ±2px 内 | ±2px |

**V15 的过渡状态**：它测的是当前只读执行图的布局。Assay 改成控件面之后，V15
要改成「控件/分组不重叠、标签不被截断」；在重做之前保留它，避免把旧实现的检查
一起删掉。

V4 的前提是视口 ≥ 960px（窄屏规则会接管栏宽）；检查器固定 1600×1000。

### 5.1 怎么跑

`?check=1` 时 `app.js` 动态载入 `checks.js`，跑完把结果写进 `#check-report`
（每行 `V<n> PASS` / `V<n> FAIL <原因>`），并给 `html` 加 `data-check="pass|fail"`。

`tools/ui-check.ps1`：起 `hostserver`（指向种子世界）→ 用无头 Edge
`--dump-dom` 抓 `?check=1` → 从 `#check-report` 抠 PASS/FAIL，任一 FAIL 退出 1。

```
.\tools\ui-check.ps1            # V1–V15，全 PASS 才算过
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
  views/edit.js   edit 的中栏与右栏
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
| `ctx.state` | 只读快照：`{mode, path, session, selection, density}` |
| `ctx.select(kind, id)` | 改选区；视图不自己写 URL |
| `ctx.on(name, fn)` | 订阅；`name` 目前只有 `"event"` 与 `"state"` |

切换视图只切 `hidden`，不重建视图：重建会丢滚动位置、丢选区、闪一下。

### 6.4 状态放在 URL

`#edit` / `#brief` / `#assay` 三个视图，`?density=`、`?path=`、`?session=`、
`?seq=` 其余。刷新后位置不变，截图可复现。`?tool=` 是 Brief 的深链选区，必须
配 `?session=`。

### 6.5 空、缺、错

- 接口还没有 → 灰控件 + `未接线` + `title` 说明缺什么；不放假按钮、不放假数字。
- 加载中 → 灰占位，不写「暂无数据」。
- 请求失败 → 红色错误块，显示状态码与原因，不吞。
- 数字从哪来 → 一律来自接口；计数必须能追溯到某次响应。

## 7 参考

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

1. **宽度**：Edit 要文件树 + 代码行 + diff，Assay 要配置树 + 控件 + 检查器；
   80 列里没有这些的位置。
2. **可检查性**：V1–V15 全部跑在 DOM 与 computed style 上；换 TUI 等于把这一套
   删掉。
3. **分发**：界面 `//go:embed` 进同一个二进制，打开回环 URL 就是全部世界；TUI
   要特定终端、字体、键位。

人机入口只有 web 一个。`cmd/msg`、`cmd/undo`、`cmd/seed` 是运行时与运维进程，
不是给人机交互的产品界面。

## 8 这一版不做

前端路由库、图标字体（用内联 SVG 或文字）、动画、多主题、i18n、语法高亮。
语法高亮是纯装饰，排在数据与交互之后；真要做也只在 Edit 中栏做，且不许引入
第三种颜色。

Assay 这一版只做只读历史图；控件面、认证、实验都还没做。重做时按 §0.1 的控件
面来，不要继续往执行图里加东西。
