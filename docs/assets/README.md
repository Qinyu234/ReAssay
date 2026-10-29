# `docs/assets/` — 截图

文档引用的静态图片。**不是判据来源**；截图会落后于代码，以当前页面为准。

| 文件 | 拍的是什么 |
|---|---|
| [`tasks.png`](tasks.png) | 真实工作台的任务页 / 执行审计 |
| [`webui.png`](webui.png) | 真实工作台的快照三栏（早期版本） |
| [`preview.png`](preview.png) | `/preview` 对话骨架（mock） |
| [`preview-timeline.png`](preview-timeline.png) | `/preview` 左栏工作区 tick 时间线 |
| [`preview-tick.png`](preview-tick.png) | 单个 tick 的改动/读取详情 |
| [`preview-ide.png`](preview-ide.png) | `/preview` 的 IDE 模式 |
| [`desktop.png`](desktop.png) | Tauri 桌面壳 |

## 规矩

- 图片只由对应页面重新截图后覆盖，不手工改内容；
- 新增图片时同步 [03-kernel.md](../03-kernel.md) 或对应文档的引用；
- 预览骨架是 mock，截图不代表后端已接通。

入口：[`docs/`](../README.md) · [仓库 README](../../README.md)。
