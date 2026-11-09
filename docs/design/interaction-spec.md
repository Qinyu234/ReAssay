# 交互实现规格：Edit · Brief · Assay（2026-11-03）

> **Status (2026-11-09):** Historical handoff for the frozen `web/` TypeScript faces
> (`archive/web-prototype.tar.gz`). The living product UI is Go + htmx in `go/static/`.
> Product stance: [`../00-product.md`](../00-product.md). Do not treat paths like
> `web/src/**` below as the active implementation.

**这份不是新设计，是把 [brief.md](brief.md) 与 [faces.md](faces.md) 收敛成可以开工的规格。**
产品语言仍是英文；品牌与三张脸的语义不改。区别只有一条：**每个区域写清它读哪个真实接口、
哪些是诚实的空状态**——本文件里没有"假数据当真的"这种选项。

> 用户 2026-11-03：**"我比较在意 Assay 模式的交互。对于抄袭 VS Code 的 Edit 和 Brief 模式
> 也先把源码下载，或者骨架搭建，总之双向逼近一个最小必要 GUI。"**
>
> 拆成三条执行原则：
>
> 1. **Assay 先做，做深**：它是差异化所在，交互（回放）比装饰重要。
> 2. **Edit/Brief 抄结构，不抄皮肤**：从 VS Code 源码里取**布局骨架与交互约定**，
>    视觉仍用我们的 token；这就是"先把源码下载"的用途。
> 3. **双向逼近**：一边按规格从设计往下做，一边先用骨架跑起来（真实接口 + 空状态），
>    两边在"最小必要 GUI"处汇合。

---

## 0. 共享外壳（三张脸都一样）

| 件 | 规格 |
|---|---|
| 顶栏 | 48 px；品牌 · 面切换（Assay / Edit / Brief / Search / Access）· Human tasks 收件箱 · 右侧连接状态 |
| 面切换 | 三个主面固定顺序 **Assay · Edit · Brief**；Search/Access 是工具面，放主面之后 |
| 收件箱 | 现有 `inboxMarkup`；点开列出 `status=open/hangup` 的任务 |
| 连接状态 | `GET /v1/health` 成功 = 绿点；失败 = 灰点 + "offline"，不弹窗 |
| 英文 | 所有可见字符串英文；代码注释可以中文（沿用仓库现状） |

**共同纪律**：任何区域如果对应能力还没实现，显示**明确的空状态**（一句话说明"还没有"），
不画假曲线、不编数字。已经在仓库里的两处"未实现"要显式出现：评测运行（Eval runs）、
模型选择（没有模型后端）。

---

## 1. Assay —— 监视器式回放（最高优先级）

**核心感觉**（faces.md）：像看监控回放——拖动时间轴，看**每一步真实发生了什么**；
同时能选"优化什么"（维度）、"在哪些任务上"（任务集）、以及"按什么评"（Eval）与
"允许什么"（Policy）。

### 1.1 布局

```text
┌ top bar ─────────────────────────────────────────────────────────────┐
├ rail 264px ──────────┬ stage 1fr ────────────────────┬ right 320px ──┤
│ TASK SET             │ step header (tick · time · id)│ EVIDENCE      │
│  task list (search)  │ ┌───────────────────────────┐ │  facts @ step │
│ DIMENSIONS           │ │ changed paths (step diff) │ │  executions   │
│  axis toggles        │ │  + before/after text      │ │  decisions    │
│ POLICY (grants)      │ └───────────────────────────┘ │ EVAL          │
│                      │ scrubber: ◀ ▶ ⏯ ─────●─────  │  derived only │
│                      │ step strip (ticks)            │  (no runs yet)│
└──────────────────────┴───────────────────────────────┴───────────────┘
```

### 1.2 每个区域读什么（全部真实接口）

| 区域 | 数据 | 交互 |
|---|---|---|
| Task set | `GET /v1/view` 的 `tasks` | 搜索框过滤；点一条 = 过滤回放到该任务相关的执行（按 `task_id` 匹配 `executions`） |
| Dimensions | **只读展示**当前可变的轴：capability 集合（`GET /v1/tools` 里 `mutates=true`）、路径前缀（`view.paths`）、grant 预算（`GET /v1/grants`） | 勾选 = 只在 diff 里高亮该能力/路径相关的步；不写任何状态 |
| Policy | `GET /v1/grants` + `GET /v1/approvals?state=open` | 只读；"Open Access" 链接到 `/authority`（授权入口只有一个，不复制） |
| Step header | 选中快照的 `ordinal` / `at` / `snapshot_id` 前 10 位 | 形如 `tick 12 · 12:41:02 · 8e3ab596…` |
| Changed paths | 选中快照的 `changes`（`added/modified/removed` + before/after blob） | 点一条路径 → 取该快照与父快照的文件文本，行级 diff（复用 `web/src/diff.ts` 的 `lineDiff`） |
| Evidence | `view.facts` 里 `at <= 该快照时间` 的最近 8 条；`view.executions` 里同一时段的 | 只读；kind 着色（execution/authorization/denial/failure/verification） |
| Scrubber | `view.snapshots` 全序列 | `◀ ▶` 单步；`⏯` 每 600 ms 前进一格；拖到底 = follow latest；空格播放/暂停 |
| Eval | **没有运行记录**（P2-13 的三件套未实现） | 显示派生统计：`executions` 按 status 计数、`denial` 按 refusal 计数；下面一行小字："No evaluation runs yet — the frozen case table + result table are not implemented." 一个 disabled 的 "Run eval" 按钮（`title` 说明缺什么） |

### 1.3 回放必须真实的点

1. **"每一步变了什么"来自快照 `changes`**，不是再算一遍整个仓库；点开看的是
   `GET /v1/snapshots/{id}/files/{path}` 的真实文本（父快照同路径对比）。
2. **时间轴是快照序列**，不是拿执行记录排出来的（执行可能没有产生快照——被拒的那些）。
3. 选中某步时，`facts` 按时间戳对齐到 `snapshot.at`；没有 `at` 的老快照显示 "—"。
4. 播放到最新一格自动停，不循环。

### 1.4 验收（Assay）

- [ ] 空状态：没有任务、没有事实、没有授权时，三栏各自有一句英文空状态，不崩。
- [ ] 拖时间轴时，中间区域在 100 ms 内更新（本地已取到的快照数据，不发请求）。
- [ ] 点一条 changed path → 看到真实行级 diff；被拒/失败的事实出现在右栏。
- [ ] 播放/暂停/单步/跳最新四个动作都能用键盘（空格、←/→、End）。
- [ ] 页面上**没有**假数字；Eval 区域明确写"no runs yet"。
- [ ] `node build.mjs` 与 `tsc --noEmit` 通过；`/assay` 由内核服务返回且带 token meta。

---

## 2. Edit —— 抄 VS Code 的**结构**

### 2.1 从源码里取什么（"先把源码下载"）

参考清单（MIT，下载到 `research/vscode/`，**不进版本库**，只作对照）：

| 文件 | 取什么 |
|---|---|
| `src/vs/workbench/browser/parts/activitybar/activitybarPart.ts` | 活动栏宽度（48 px）、图标 + 徽标的布局约定 |
| `src/vs/workbench/browser/parts/sidebar/sidebarPart.ts` | 侧栏默认宽度、可折叠/可拖动 |
| `src/vs/workbench/browser/parts/editor/editorPart.ts` | 编辑器组、标签条、分栏的最小契约 |
| `src/vs/workbench/browser/parts/statusbar/statusbarPart.ts` | 状态栏高度（22 px）、左右分区 |
| `src/vs/base/browser/ui/iconLabel/iconLabel.ts` | 图标 + 文字的紧凑排布 |
| `src/vs/workbench/contrib/files/browser/views/explorerView.ts` | 树的展开/选中/多选心智 |

**只抄这五件事**：活动栏 48 px、侧栏可折叠 + 默认 300 px、标签条 35 px、状态栏 22 px、
"选中行 + 键盘导航"的心智。**不抄**：主题、图标字体、命令面板、扩展系统、多根工作区。

### 2.2 布局

```text
┌ top bar ─────────────────────────────────────────────────────────────┐
├ activity 48 ┬ side 300 ┬ tabs 35 + editor 1fr ──────┬ dialog 320 ───┤
│ Files      │ tree     │ [app.py ●] [docs/a.md ×]   │ conversation  │
│ Search     │          │ 1  def …                   │ message list  │
│ History    │          │ 2  …                       │ composer      │
├────────────┴──────────┴─────────────────────────────┴───────────────┤
│ status 22: synced · 3 pending · Ln 12, Col 4 · UTF-8 · human:web     │
└──────────────────────────────────────────────────────────────────────┘
```

### 2.3 必须保留的既有行为（不许在重构里丢）

- 选区 → 删除/替换编译成 `edit` 指令；光标行 → `insert`；
- **撤销 = 发逆指令**（`web/src/edit/humanEdit.ts` 的 `EditSession`）；
- 未同步的编辑进 pending 队列，"Sync (n)" 才发；
- 读取器打开快照内文件（只读）；
- 竞争反馈（`stale_snapshot` / `superseded`）显示在编辑区上方并可重试。

新增：标签条（多文件）、活动栏切换（Files / Search / History 三个面板，Search 面板调
`/v1/search`，History 面板调 `/v1/view` 的快照列表并支持"Open snapshot"只读）。

### 2.4 验收（Edit）

- [ ] VS Code 心智可用：活动栏切换面板、点击文件在标签条打开、标签可关闭、未保存有 ●。
- [ ] 选区替换/删除、光标插行、撤销/重做各跑通一次并落到 forward 表。
- [ ] 状态栏显示同步状态、pending 数、光标位置、主体。
- [ ] 三栏在 1280 px 宽下不溢出；900 px 以下侧栏折叠成图标。

---

## 3. Brief —— 只保留最小结构

### 3.1 布局

```text
┌ top bar ─────────────────────────────────────────────────────────────┐
├ rail 240 ┬ thread 1fr ──────────────────────────────┬ browser 340 ──┤
│ Projects │ session header (task id · status)       │ Reader        │
│  list    │ message stream (human/model/tool)       │  snapshot file│
│ Sessions │ …                                       │ Files         │
│  list    │ composer (bottom, textarea + send)      │  readable list│
└──────────┴─────────────────────────────────────────┴───────────────┘
```

- **Projects**：`view.paths` 的顶层前缀（真实数据）；没有项目概念，就叫 "Workspace"。
- **Sessions**：`view.tasks`（task 就是会话；点开显示它的 executions）。
- **Composer**：一段指令文本 → `POST /v1/commands`（`user_id` 由令牌决定）；
  发送后把结果（ok/denied/approval）以一条消息追加到 stream。
- **Model picker**：**占位**——没有模型后端。显示 "Human (this build)" 并 `title` 说明。
- **Browser**：`/v1/snapshots/{id}/files/{path}` 只读；文件列表来自 `view.paths`。
- 消息 stream 里的"人/模型"标签来自 `executions` 的 subject 前缀，不发明第三方。

### 3.2 验收（Brief）

- [ ] 左栏 Projects/Sessions 来自真实数据，点会话切换右侧执行列表。
- [ ] 底部 composer 发一条 `write` 能成功（有授权时）或被拒（显示原因），并把结果写进 stream。
- [ ] Model picker 是可点的占位，明确写"not wired"。
- [ ] 右栏能打开当前快照里的文件；不存在的路径显示 404 文案而不是空白。

---

## 4. 分工（subagent 任务边界）

**共享文件由维护者先改好，subagent 不许碰**：`web/build.mjs`、`web/src/chrome.ts`、
`web/src/api.ts`、`web/src/types.ts`、`web/src/diff.ts`、`src/reassay/kernel/**`。

| 任务 | 拥有 | 不许碰 |
|---|---|---|
| **A · Assay** | `web/src/assay/**`、`web/assay.html` | 上面那六个共享文件；`docs/**`（除自己的一句进度注释也不行） |
| **B · Edit** | `web/src/edit/**`、`web/edit.html` | 共享文件；`docs/**` |
| **C · Brief** | `web/src/brief/**`、`web/brief.html` | 共享文件；`docs/**` |

**完成的定义**（三个都一样）：`cd web; node build.mjs` 成功；`node node_modules/typescript/bin/tsc --noEmit`
无错；页面在 `node` 里能被构建产物引用；不新增 npm 依赖（零框架、零图标库）。

---

## 5. "双向逼近"怎么落

| 方向 | 这一轮做什么 |
|---|---|
| **设计 → 代码** | 上面 §1–§3 的规格 + 验收清单 |
| **骨架 → 设计** | 每张脸先搭出区域骨架（顶栏/三栏/状态栏），接真实接口，空状态写清楚；跑起来之后再按规格补交互深度（Assay 的回放优先） |

**不在这一轮做**：暗色主题、动效体系、命令面板、多根工作区、真实 Eval 运行、真实模型后端。
