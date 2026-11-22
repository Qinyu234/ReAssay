# go/web/ —— 界面层导航

界面是**三个视图 + 一层共享壳**：原生 ES modules，无框架、无构建、无 npm。
`//go:embed` 把整个目录编进二进制，`host` 直接提供静态文件。

视图规格在 [`../../core/UI.md`](../../core/UI.md)：Assay 是 Context / Configuration 的
**控制面**，不是执行审查台。当前 `views/assay.js` 还是只读的执行图，与这个目标不一致，
属于已知偏差。

## 文件

| 文件 | 行数（约） | 是什么 |
|---|---:|---|
| `index.html` | 70 | 唯一页面；顶栏 + 三视图容器 + `?check=1` 的报告槽 |
| `app.js` | 385 | 入口：URL/localStorage 状态、顶栏、SSE、模式切换、挂载视图 |
| `api.js` | 143 | 对 `/api/*` 的唯一封装 + `connectEvents`（SSE） |
| `dom.js` | 45 | `el` / `middleEllipsis` 等纯工具 |
| `checks.js` | 1050 | 界面不变量 V1–V15 的**实现**（在浏览器里跑，写 `#check-report`） |
| `style.css` | 310 | 壳：栏宽、密度变量、顶栏、焦点槽、无框规则 |
| `views/edit.js` + `edit.css` | 886 + 283 | Edit：文件树、正文、链上 diff、保存（按钮待接） |
| `views/brief.js` + `brief.css` | 1174 + 397 | Brief：会话、消息流、工具调用、对账红框 |
| `views/assay.js` + `assay.css` | 622 + 199 | Assay：当前是只读执行图 + 时间线 + 节点检查器；目标是控制面（[core/UI.md](../../core/UI.md)），属已知偏差 |
| `views/assay-model.js` | 385 | 纯模型：图、布局、时间线、影响面、`shortKind`；可在 Node 里测 |
| `embed.go` | 9 | `//go:embed` 入口 |

## 数据流

```
index.html → app.js ── api.js ── GET /api/workspace|sessions|chain|files|file
                    │             GET /api/events (SSE)
                    └── mount(view, ctx)
                          edit  : files/file/chain
                          brief : sessions/session/events/chain
                          assay : chain/session（+ 前端推导图）
```

**界面不读磁盘、不读 JSONL。** 一切经过 `host`；路径参数交给 `world` 解析，
前端不拼 `../`。

## 三条硬规矩

1. **无框架、无构建、无外链**：没有 `import` 第三方包，没有 `@font-face`，没有
   `http(s)://` 资源。加依赖会让「一个二进制拷走就能跑」失效。
2. **状态在 URL**：模式、密度、选中路径/会话/seq 都能从 URL 还原；localStorage
   只做偏好缓存，不是状态来源。
3. **不变量是自动查的**：V1–V15 由 `checks.js` 在 `?check=1` 下跑，`tools/ui-check.ps1`
   用无头 Edge 抓 `#check-report`，任一 FAIL 退出码 1。改样式必须重跑。

## 不变量（V1–V15）

| # | 断言 | 在哪实现 |
|---|---|---|
| V1 | 三模式底色相同 | `checks.js` |
| V2 | 彩色对象 ≤ 2，每槽 ≤ 1 | `checks.js` |
| V3 | 无横向滚动 | `checks.js` |
| V4 | 栏宽符合模式 | `checks.js` |
| V5 | 未接线的控件可解释（`title` + `data-unwired`） | `checks.js` |
| V6 | 文字对比度 ≥ AA | `checks.js` |
| V7 | 无整屏过渡 | `checks.js` |
| V8 | 数字不抖（等宽数字） | `checks.js` |
| V9 | Tab 顺序 = 视觉顺序 | `checks.js` |
| V10 | 焦点可见 | `checks.js` |
| V11 | 切模式不丢状态 | `checks.js` |
| V12 | 数字都有出处（`data-num` 指向来源） | `checks.js` |
| V13 | 无框：不许用线把东西框起来 | `checks.js` |
| V14 | 密度三档只改间距与字号 | `checks.js` |
| V15 | 图节点不重叠、边端点贴节点 | `checks.js` |

**V1–V15 是界面契约，不是审美建议**；新增视图必须同时加断言或明确豁免，
并在 [core/UI.md](../../core/UI.md) §5 里写清为什么。

## 跑

```sh
# 起服务（开发）
cd go && go run ./cmd/hostserver -root ../.tmp/demo -db ../.tmp/demo.db

# 造数据
cd go && go run ./cmd/seed

# 无头检查（从仓库根）
pwsh -File tools/ui-check.ps1
pwsh -File tools/ui-check.ps1 -Selftest    # 先注入故意违规，验证检查器会红

# 纯模型单测（不需要浏览器）
node --test tools/js/assay-model.test.mjs
```

## 改一个视图的步骤

1. 先定它的**起点抽象**：Edit = File，Brief = Session，Assay = Context / Configuration
   （见 [`../../core/DESIGN.md`](../../core/DESIGN.md) §0.1–§0.2）。放错视图比写得丑更贵。
2. 数据只从 `api.js` 拿；需要新端点先改 [`../../core/API.md`](../../core/API.md) §1.2
   的接口表。
3. 纯逻辑（排序、对账、图、diff）放 `*-model.js` 或独立模块，用 `node --test` 测；
   视图只负责摆 DOM。
4. 新控件三态：能用 / 未接线（灰 + `title` + `data-unwired`）/ 不可用。
   不许留「看起来能点、点了没反应」的按钮。
5. 改颜色或间距后跑 `ui-check`；改密度相关 CSS 要过 V14。
6. 截图用 `tools/shot.ps1 -Url 'http://127.0.0.1:8787/?check=1#edit'`。
