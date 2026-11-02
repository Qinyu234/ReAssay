# `web/src/` — 前端源码

多个入口，**共用同一套 TypeScript + esbuild，没有运行时框架**：

| 入口 | 目录/文件 | 说明 |
|---|---|---|
| 真实工作台 | `main.ts`、`render.ts`、`api.ts`、`types.ts`、`diff.ts`、`style.css` | 读 `/v1/view`，提交 `Instruction`；三栏快照工作台（legacy ops，非 Assay 设计目标） |
| **Edit** | [`edit/`](edit/) + `chrome.ts` | `/edit` 工程切片：人编 ops → `edit`/`insert`、逆元 undo、inbox |
| **Brief** | [`brief/`](brief/) + `chrome.ts` | `/brief` 工程切片：project/session、composer、model、browser、readable files |
| 预览骨架 | [`preview/`](preview/README.md) | `/preview`，mock 数据；更重的 Brief 形参考 |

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

产物在 `web/dist/`（`app.*` + `edit.*` + `brief.*` + `preview.*`），由 [build.mjs](../build.mjs) 生成并入库。**不要手改 `dist/`。**

入口：[`web/`](../README.md) · [preview](preview/README.md) · [仓库 README](../../README.md) · [design brief](../../docs/design/README.md)。
