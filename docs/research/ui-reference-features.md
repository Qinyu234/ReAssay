# UI 参照站点 feature 清单与核对

更新 2026-11-17。**外部调研归档，不是决定、不排期、不引入依赖。** 用户要求把 [`../views.md`](../views.md) §2.1 登记的两个参照站点 feature 逐条展开并与偏好核对。截图（无头 Chrome 1440×900）：`.tmp/shadcn.png`、`.tmp/marginalia.png`（本机，不入库）。**具体设计基准只有 `views.md`**；本文只是参照素材。

## 1. shadcn.io（页面自述，一手自述页）

| 项 | 数字 / 自述 |
|---|---|
| 独立性 | built on shadcn/ui，**非官方站** |
| blocks | 6,231，56 类；hero 150 / features 170 / pricing 108 / testimonials 100 / login 100 / settings 100 / command menu 100 / tables 100 |
| templates | 14（Next.js 整站） |
| components | 175 React（Base UI / Radix / React Aria / Ark UI）；Vue / Svelte / Solid 各 169 |
| examples / charts / hooks / icons | 1,033 / 331（bklit charts on TanStack Charts）/ 35 / 294k+（222 库） |
| DESIGN.md | 500 品牌（Stripe / Linear / Apple…），含 colors/typography/components |
| theme builder | 8 styles × 7 grays × 18 colors × 5 radii |
| 交付 | *code lives in your repo*，源码进仓非 npm 依赖 |
| MCP | 38 AI client、22 tools（Pro） |
| 视觉（截图实看） | 近黑背景 + 白字、巨型无衬线标题、灰阶副文、克制胶囊按钮、大留白、细网格线；sticky 促销条 + 分节「大标题+一句+CTA」节奏 |

动态效果（Pro，本仓不引入）：35 动画按钮 / 97 文字效果 / 100 背景 / 100 WebGPU shader。

**本仓边界**（`views.md` §2.1 已裁）：只借「源码进仓」形态与表格/命令菜单/对话框积木；不借四套框架（破第二运行时 STOP）、不借 Pro/MCP 自动安装链、不借促销条。charts 的**数据类型**可借，但只能展示一条臂的世界差异，不可评分/排名（0017）。

## 2. Marginalia（页面自述 + 截图实看）

一句话：*distraction-free editor with a dual-layer layout for prose and margin notes*；*cloning puts the source in your workspace*。

| 组 | 四个 feature |
|---|---|
| Sentence-level anchoring | 动态滚动重定位 / 活动行高亮 / 上下文批注显隐 / 句子感知标记 |
| Dual-layer workspace | 隐藏批注开关 / 独立 margin rail / 专注模式编辑器 / cream paper 美学 |
| Smart export engine | 带批注 PDF / Markdown / 纯文本手稿 / 元数据排除开关 |

**关键边界**：默认 **local device saving**、跨设备同步是付费功能——与「UI 零本地真相 / 全部记录」正面冲突，**不借**。*When to skip* 明写不适合实时多人协作、短内容、**data-heavy dashboarding**、**kanban 式项目管理**——**不套到 Assay / Brief**。视觉：奶油纸 + 衬线大字 + 右墨水瓶摄影 + 双层稿纸/margin rail——**只借双栏+锚定形状，不借配色**（与 `ui-user-preferences` §3「不要奶油底」一致）。

**粒度差异**：`views.md` §2.1 取「逻辑行锚定」是对源句子级的**有意偏离**；锚点由链上行级记录给出，不由 DOM 给出。引用不得混谈。

## 3. 与 ui-user-preferences 核对（仅参照，不进设计核对）

| 偏好 | shadcn.io | Marginalia |
|---|---|---|
| 布局克制 | 大留白单焦点 ✅ | 双层 ✅ |
| 页面柔和 / 色克制 | 灰阶不过曝 ✅ | cream 温和 ✅ |
| 焦点极少 | 一 headline + 一 CTA ✅ | 一主张 + 一主按钮 ✅ |
| 光标选中 / 动效指路 | 营销页不展示 | 未展示 |

两站都不提供光标/动效的可核对实现——那由 MWG `focus-visible` 等指南落地，不从这两站借。

## 4. 边界

只列外部 feature 与核对，不新增决定、不排期、不改 `views.md`/`ui-user-preferences.md`/`contract.md`、不引入依赖或组件、不把截图入库。逐 feature 与**具体设计**（`views.md`）的核对见 [`ui-feature-audit.md`](ui-feature-audit.md)。
