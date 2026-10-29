# `web/src/` — 前端源码

两个入口，**共用同一套 TypeScript + esbuild，没有运行时框架**：

| 入口 | 目录/文件 | 说明 |
|---|---|---|
| 真实工作台 | `main.ts`、`render.ts`、`api.ts`、`types.ts`、`diff.ts`、`style.css` | 读 `/v1/view`，提交 `Instruction`；三栏快照工作台 |
| 新 UI 骨架 | [`preview/`](preview/README.md) | `/preview`，mock 数据；project/session、tick 时间线、任务、IDE |

## 稳定边界

- 真实工作台只认 Python 侧 `ViewState` / `Instruction`；前端不持有权威状态。
- 预览骨架只认 [`preview/types.ts`](preview/types.ts) 的 `PreviewState` / `PreviewAction` / `PreviewStore`；
  以后接后端只替换 `createPreviewStore()`，渲染层不改。
- `preview/` 不发 API 请求；它和 `tasks.jsonl` / `Instruction` 没有关系。

## 构建

在 `web/` 下运行：

```powershell
npm run typecheck
npm run build
```

产物在 `web/dist/`（`app.*` + `preview.*`），由 [build.mjs](../build.mjs) 生成并入库。**不要手改 `dist/`。**

入口：[`web/`](../README.md) · [preview](preview/README.md) · [仓库 README](../../README.md)。
