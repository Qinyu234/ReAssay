# `web/` — 浏览器客户端

TypeScript + esbuild，无运行时框架；构建产物 `dist/` 入库，所以只跑 Python 也能起页面。

## Faces

| 路径 | 是什么 | 数据 |
|---|---|---|
| `/assay` | **Assay face**：监视器式回放——任务集 / 维度 / 证据 / 评估占位；拖时间轴看每一步真实改了什么 | live `/v1/*` |
| `/edit` | **Edit face**：VS Code 结构的编辑器（48 活动栏 / 300 侧栏 / 35 标签条 / 22 状态栏）+ 右侧 dialog；人类编辑 → 指令，撤销 = 发逆指令 | live `/v1/*` |
| `/brief` | **Brief face**：Workspace + Sessions（task）+ 真实 instruction stream + composer；模型选择是明确占位 | live `/v1/*` |
| `/search` | **Search face**：查所有曾经存在过的内容，命中带 tick/path/snapshot | live `/v1/*` |
| `/authority` | **Access face**：审批 / 授权 / 令牌 | live `/v1/*` |
| `/` | legacy ops workbench（历史参考，不是任何一个 face 的方向） | live `/v1/*` |
| `/preview` | heavier Brief-shaped mock | fixtures only |

VS Code 的布局结构来源记录在 `docs/design/vscode-reference.md`；参考源码在
`research/vscode/`（gitignored，不参与构建）。

## 构建

```powershell
cd web
npm install
npm run typecheck
npm run build      # -> dist/app.* / preview.* / edit.* / brief.* / authority.*
```

`npm install` 只用于构建；运行不需要 Node。`dist/` 是生成物，不手改。

## 运行

```powershell
uv run python -m reassay.kernel.server --state .state --paths docs --open
```

服务只绑 `127.0.0.1`，URL/token 写在 `.state/server.json`；`/preview` 由静态服务提供别名，不需要 token。

## 真实工作台做什么

- 快照历史、文件查看、与父快照的逐行差异；
- 事实 / 待办只读视图；
- 把「路径 + 内容」编译成 `Instruction`（主体 `human:web`），写入需要 `grants.jsonl` 的 write grant；
- 任务页：全部 task 及其 execution，点开审计完整 instruction；
- 显式 checkpoint（WAL 批量提交成 git commit），以及 fork 到 `<state>/forks`。

**不持有权威状态**：每次渲染来自 `/v1/view`，每 2 秒轮询。**不做**任务收件箱/挂起模型、前端路由、多标签并发写。

## 预览骨架做什么

纯前端 mock，用来先定布局与交互：左栏 project/session + 时间线，中间消息流 + provider/model/思考/附件，右侧浏览器/任务/发布，顶部切 IDE。稳定边界是 `src/preview/types.ts` 的 `PreviewState` / `PreviewAction` / `PreviewStore`；接后端时只换 store 实现。详见 [`src/preview/README.md`](src/preview/README.md)。

## 文件

| 文件 | 作用 |
|---|---|
| `src/types.ts` | 与 Python 侧 `Instruction` / `ViewState` / `Result` 对齐的 JSON 形状 |
| `src/api.ts` | `fetch` + Bearer token；错误分 4xx/5xx 与语义结果 |
| `src/render.ts` | 真实工作台的纯字符串渲染 |
| `src/main.ts` | 真实工作台的轮询、指令提交、反馈与重试 |
| `src/diff.ts` | 逐行差异 |
| `src/preview/` | 新 UI 骨架（types / fixtures / store / render / main / style） |
| `build.mjs` | esbuild 双入口打包 + 复制静态文件 |

入口：[`src/`](src/README.md) · [preview](src/preview/README.md) · [仓库 README](../README.md)。
