# `web/` — 浏览器客户端

**状态：** 第一个浏览器客户端（2026-10-29）。TypeScript + esbuild，无运行时框架。
构建产物 `dist/` 入库，所以只跑 Python 也能直接起页面。

## 构建

```powershell
cd web
npm install
npm run build      # -> dist/app.js + dist/app.css + dist/index.html
npm run typecheck  # tsc --noEmit
```

`npm install` 只用于构建；运行不需要 Node。

## 运行

在仓库根目录：

```powershell
uv run python -m reassay.kernel.server --state .state --paths docs --open
```

服务只绑 `127.0.0.1`，端口由系统分配；URL 与 token 写在 `.state/server.json`。
首页的 token 由服务端注入到 `<meta name="reassay-token">`，浏览器不需要手工配置。

## 它是什么

- **历史**：快照链，点一条看它的文件、与父快照的差异。
- **事实 / 待办**：`FactLog` 与 `Journal` 的只读视图。
- **写入**：把「路径 + 内容」编译成一条 `Instruction`，主体 `human:web`；
  写入需要 `grants.jsonl` 里对应的 write grant。
- **反馈**：`stale_snapshot` / `superseded` 会显示基线与当前值，
  「基于当前快照重试」用当前快照和当前 blob 重编译同一条指令。
- **checkpoint**：显式把 WAL 批量提交成 git commit；不是每条写自动提交。

## 它不是什么

- 不持有权威状态：每次渲染都来自 `/v1/view`，每 2 秒轮询一次。
- 不是任务/收件箱模型：01 §6.6 仍未定，这一版只呈现已有的快照、事实、待办。
- 不做前端路由、不做多标签页并发写；单页面、单工作区。

## 文件

| 文件 | 作用 |
|---|---|
| `src/types.ts` | 与 Python 侧 `Instruction` / `ViewState` / `Result` 对齐的 JSON 形状 |
| `src/api.ts` | `fetch` + Bearer token；错误分 4xx/5xx 与语义结果 |
| `src/render.ts` | 纯字符串渲染；所有动态文本先 `esc()` |
| `src/main.ts` | 状态、轮询、指令提交、反馈与重试 |
| `src/style.css` | 三栏布局；视觉语言取自 `docs/executor-workbench.html` |
| `build.mjs` | esbuild 打包 + 复制静态文件 |
