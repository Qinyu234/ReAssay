# `web/` — 浏览器客户端

TypeScript + esbuild，无运行时框架；构建产物 `dist/` 入库，所以只跑 Python 也能起页面。

## 两个入口

| 路径 | 是什么 | 数据 |
|---|---|---|
| `/search` | **Search face**：一个输入框，查**所有曾经存在过的内容**；命中带 path / tick / snapshot，可直接打开那一刻的文件 | live `/v1/*` |
| `/authority` | **Access face**：who am I（`/v1/me`）、**approvals 表**（Approve / Deny / Run once）、grants 表（发/撤）、tokens 表（铸一次、secret 只显示一次、撤） | live `/v1/*` |
| `/edit` | **Edit face**：file list, key/line human edits → `insert`/`edit`, undo=inverse, right dialog, selection chat | live `/v1/*` |
| `/` | **Ops workbench** (legacy): snapshots/facts/tasks | live `/v1/*` |
| `/preview` | **Brief-shaped shell** (mock): project/session, composer, browser | fixtures only |

**身份在令牌里，不在 body 里**：每个请求带 `Authorization: Bearer rt_…`，服务端按 sha256
查 `<state>/tokens.jsonl` 得到 subject。页面不再"自称"`human:web`——body 里的 `user_id`
只能与令牌一致，否则 403。模型要用自己的令牌（`/authority` 里铸），它不能给自己发授权。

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
