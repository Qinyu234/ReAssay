# ADR-0013 桌面壳：Wails + htmx（无 SSR）

状态：accepted

## 背景

S0 闭环（12 指令 + verify）完成后，用户要求恢复桌面壳以承载 UI。前端范式明确＝**htmx（hypermedia，无 SSR）**：用户无拖拽图操作需求，htmx 的「后端渲染 HTML 片段、前端 OOB 交换」与其精神一致；用户明确厌恶 SSR（整页服务端渲染 + 水合）。桌面壳候选：Wails（Go 后端 + 原生 WebView）、Electron（Node + 捆绑 Chromium）、Tauri（Rust 后端 + 原生 WebView）。

2026 行业态势（调研）：
- Wails 3（beta，2026-08 首 beta）：Go 后端、原生 WebView、~15MB 二进制 / ~10MB 内存、内存桥 IPC 无端口、自动 Go↔JS 绑定；多窗口/菜单/托盘/原生文件框在 v3；自动更新未内置需自备；v2 稳定单窗口。
- Electron：~80–150MB 二进制 / 100MB+ 内存，生态/兼容/招聘池最大，无移动端，Chromium CVE 暴露面大，官方自动更新。
- Tauri 2（GA）：Rust 后端、原生 WebView、5–15MB、类型安全 IPC、本地优先不开 localhost、移动端稳定、桌面自更新。
- 实证：已有 Wails + HTMX + Templ 的 3MB 跨平台桌面应用案例，~95% 逻辑在 Go 后端、仅文件拖放等原生桥接用少量 Vanilla JS；htmx 在此为超媒体片段交换，非 SSR，满足约束。

## 决定

1. 桌面壳默认＝**Wails + htmx**；前端超媒体（htmx），后端用 Rust 引擎经本地 IPC/HTTP 提供 HTML 片段，**禁止 SSR**。
2. **Electron 为研究门控的 fallback**：若 htmx 不满足开发需求、或调研结论指向，可转 Electron；二者都跑 htmx、都不用 SSR。
3. **双运行时边界已决**：本引擎实现语言为 Rust（ADR-0006，不引入第二套指令逻辑）。Wails 后端为 Go，但 Go 只作**薄桥**——经 `exec` 调起 Rust `reassay` CLI（sidecar）获取 HTML 片段/JSON，自身不重实现 12 指令。这样 Wails 的 Go 运行时仅承载 UI 与 IPC，不违反 ADR-0006 的「单一指令逻辑源」。Tauri（Rust 原生）仍记为备选，若后续要求消除 Go 运行时再评估。

## 后果

- 好处：htmx 本地优先、零客户端业务状态、无 node_modules/打包管线，贴合本工具（文件树/记录时间线/verify 状态/注册）的低交互 UI。
- 代价：Wails 3 仍 beta；自动更新需自备；若选 Wails 与 Rust 引擎并存，需解决双运行时/sidecar 边界；若选 Tauri 需确认其满足开发需求。
- 约束：无论壳如何，SSR 模式禁用；前端不得承担业务状态同步。

## 实现（2026-11-10）

骨架落于 `tools/desktop/`：`go.mod`（wails v3 beta）、`main.go`（`App` 绑定 `Records/Verify/Read/Write`，经 `exec` 调 `reassay` sidecar）、`frontend/index.html`（htmx 片段、无 SSR）+ `bridge.js`（htmx 请求映射到 Wails Go 绑定）。本地需 vendor `htmx.min.js`，构建 `wails build`。Go 后端零业务状态、不重实现指令逻辑。
