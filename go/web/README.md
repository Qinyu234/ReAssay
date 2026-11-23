# go/web/ —— 界面层导航

界面是**三个视图 + 一层共享壳**：原生 ES modules，无框架、无构建、无 npm。
`//go:embed` 把整个目录编进二进制，`host` 直接提供静态文件。

视图规格以 [`../../core/UI.md`](../../core/UI.md) 为准：暖石墨底色、13px 正文、
12px 代码、11px 等宽辅助、固定 256/320 侧栏。Assay 是 Configuration 的**控制面**，
不是执行审查台。

## 文件

| 文件 | 是什么 |
|---|---|
| `index.html` | 唯一页面；顶栏（品牌 + 三个对象槽 + 视图切换 + 设置 + 状态菜单）、三视图容器、设置面板、`?check=1` 报告槽 |
| `app.js` | 入口：URL/localStorage 状态、对象槽、顶栏状态菜单与补账、SSE、视图切换 |
| `api.js` | 对 `/api/*` 的唯一封装，含 Configuration 列表/读取/版本/创建/发布与 `connectEvents` |
| `dom.js` | `el` / `append` / `fmtBytes` / `fmtTime` / `middleEllipsis` |
| `checks.js` | 界面不变量 V1–V16 的浏览器实现，写 `#check-report` |
| `style.css` | 壳：暖石墨 token、密度变量、顶栏、三栏网格、焦点与通用控件 |
| `views/edit.js` + `edit.css` | Edit：文件树与新建/重命名/删除、编辑器/阅读器、选中行与引用/被引用检查器 |
| `views/brief.js` + `brief.css` | Brief：会话列表、append-only 会话日志、工具事件与对账检查器 |
| `views/assay.js` + `assay.css` | Assay：Configuration 列表、当前版本编辑面、不可变版本历史 |
| `views/setup.js` + `setup.css` | 设置面板：界面密度、本地注册、BYOK 与接口清单 |
| `embed.go` | `//go:embed` 入口 |

Assay 的图与时间线模型已随执行图一起删除；该视图不再有 `assay-model.js`，也没有
对应的 Node 单测。

链记录与会话事件已带 `trace_id`/`span_id`，但前端不渲染、不按 trace 过滤；这是
[`../../core/UI.md`](../../core/UI.md) §2 ④ 记下的界面债务，不要先加假控件。

## 布局

三个视图共用固定三栏：左 256px、右 320px、中栏吃掉剩余宽度。

| 视图 | 左 | 中 | 右 |
|---|---|---|---|
| Edit | 文件树（新建 / 重命名 / 删除） | 编辑器 / 阅读器 | 选中行、引用、被引用 |
| Brief | 会话列表 | 会话日志 | 选中事件、对账与可逆性 |
| Assay | Configuration 列表 | 当前版本控件面 | 版本历史与当前摘要 |

`<=1100px` 隐藏右栏；`<=960px` 隐藏左右栏，只留中栏。顶栏对象槽在 1200px 仍保留
Workspace / Project / Experiment 标签，仅在 960px 以下隐藏。

顶栏不放开不出来的搜索、命令与密度。链头、哈希、事件流、未入账与补账收进右侧
`<details class="status-menu">`；密度收进设置面板的「界面」分组。

Edit 的文件生命周期在左栏内联完成：头部「新建文件」展开行内路径输入；普通文件行右键或
Shift+F10 出菜单，菜单里是「重命名」与「删除」。重命名也在行内输入新路径，成功后只把当前
标签移到新路径，不打断其他标签。删除只有一次确认：说明文件移入 `.reassay` 隐藏区、内容已入
对象库、可沿链上的逆元恢复；有未保存修改时把丢弃提示并入同一次确认。操作后刷新文件树并保留
展开状态与焦点，不新增第二个 `[data-primary]`。除右键菜单外，文件行聚焦后还可用 F2 重命名、
Delete 删除；焦点在 Edit 根内且不在文件树行或操作菜单时，F2 重命名当前文件。

## 数据流

```
index.html → app.js ── api.js ── GET /api/workspace|sessions|chain|files|file|references
                    │             GET/POST /api/objects
                    │             GET /api/configurations
                    │             GET /api/configurations/{id}
                    │             GET /api/configurations/{id}/revisions[/{rev}]
                    │             POST /api/configurations
                    │             POST /api/configurations/{id}/revisions
                    │             GET /api/events (SSE)
                    └── mount(view, ctx)
                          edit  : files/file + file/rename + file/delete + references；无 Workspace 也能直接开路径
                          brief : sessions/session/events/chain
                          assay : configurations + revisions
```

Assay 的写入需要 `X-Reassay: 1`，由 `api.js` 统一加上。创建、发布、版本读取都走
真实端点；服务不可用时只说明一次，不摆禁用控件。发布携带 `expectedRevision`，
409 时保留草稿、显示冲突条并提供「重新载入」，不静默覆盖。

顶栏三个对象槽各自独立调用 `GET /api/objects?kind=workspace|project|experiment`；
某一个失败只禁用该槽，不影响另外两个。槽值进 URL：`?ws=`、`?project=`、
`?experiment=`，写入顺序固定为
`density, ws, project, experiment, path, session, seq, tool, config`。

对象槽的 `+` 用 `window.prompt` 取名称（Workspace 再取根目录），成功后刷新并选中。
Edit 无 Workspace 空态只保留一个路径输入、内联「打开」与一个安静的新建入口。

## 三条硬规矩

1. **无框架、无构建、无外链**：没有 `import` 第三方包，没有 `@font-face`，没有
   `http(s)://` 资源。加依赖会让「一个二进制拷走就能跑」失效。
2. **状态在 URL**：模式、密度、三个对象槽、选中路径/会话/seq/tool/config 都能从
   URL 还原；localStorage 只做偏好缓存，不是状态来源。
3. **不变量是自动查的**：V1–V16 由 `checks.js` 在 `?check=1` 下跑，
   `tools/ui-check.ps1` 用无头 Edge 抓 `#check-report`，任一 FAIL 退出码 1。

## 不变量（V1–V16）

| # | 断言 |
|---|---|
| V1 | 三视图底色相同 |
| V2 | 彩色对象 ≤ 2，问题槽/选中槽各 ≤ 1 |
| V3 | 无横向滚动 |
| V4 | 左 256px、右 320px（±1），中栏为余量 |
| V5 | 未接线控件都有 `title` |
| V6 | 文字对比度 ≥ AA |
| V7 | 无整屏过渡 |
| V8 | 数字不抖（`tabular-nums`） |
| V9 | Tab 顺序 = 视觉顺序 |
| V10 | 焦点可见 |
| V11 | 切视图不丢状态 |
| V12 | `data-num` 都有有效 `data-source` |
| V13 | 没有框、没有硬线（允许 ≤ 0.15 alpha 的 1px 分隔） |
| V14 | 密度三档正文 14/13/12px，行高严格递减 |
| V15 | `.ctl-row` / `.cfg-row` 不重叠，截断标签有 `title`，控件在行内 |
| V16 | 当前视图可见 `[data-primary]` ≤ 1，空态主操作也必须标记 |

**V1–V16 是界面契约，不是审美建议**；新增视图必须同时加断言或明确豁免，
并在 [core/UI.md](../../core/UI.md) §5 里写清为什么。

## 跑

```sh
# 起服务（开发）
cd go && go run ./cmd/hostserver -root ../.tmp/demo -db ../.tmp/demo.db

# 造数据
cd go && go run ./cmd/seed

# 无头检查（从仓库根）；会隔离使用 .tmp/ui-setup 并确保至少一个 Configuration
pwsh -File tools/ui-check.ps1
pwsh -File tools/ui-check.ps1 -Selftest
```

`tools/ui-check.ps1` 依次：seed → `go build ./cmd/hostserver` → 起服务 →
注册本地 profile → 需要时通过 API 创建检查用 Configuration → 无头 Edge 抓
`?check=1` → 校验 V1–V16 与 `data-check="pass"`。
`-Selftest` 会注入 11 个故意违规的节点；V16 必须因「主操作」失败才算抓到。

截图用 `tools/shot.ps1`。页面连接 SSE 时截图可能不收敛，可加 `?check=0`
（不跑检查器，也不连事件流）后再带 `#view?density=...#` 访问：

```sh
pwsh -File tools/shot.ps1 -Url 'http://127.0.0.1:8787/?check=0#assay?density=default' -Out .tmp/shots/assay.png
```

## 改一个视图的步骤

1. 先定它的**起点抽象**：Edit = File，Brief = Session，Assay = Configuration
   （见 [`../../core/DESIGN.md`](../../core/DESIGN.md) §0.1–§0.2）。放错视图比写得丑更贵。
2. 数据只从 `api.js` 拿；需要新端点先改 [`../../core/API.md`](../../core/API.md) §1.2
   的接口表。
3. 纯逻辑放独立模块并用 `node --test` 测；视图只负责摆 DOM。Assay 目前没有需要在
   浏览器外验证的纯模型。
4. 新控件三态：能用 / 未接线（灰 + `title` + `data-unwired`）/ 不可用。
   不许留「看起来能点、点了没反应」的按钮。
5. 改颜色或间距后跑 `ui-check`；改密度相关 CSS 要过 V14；改主操作要过 V16。
