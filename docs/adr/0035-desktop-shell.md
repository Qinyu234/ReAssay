# ADR-0035 桌面壳：Tauri 包本地 UI，不选 Electron/Wails

状态：accepted

## 背景

G3/G4、Non-goal 1/6；[`0006`](0006-rust.md)、[`0015`](0015-build-or-reuse.md)（STOP **Wails**）、现行 UI＝`web/` 极简单 session + `reassay-model ui`（本地 HTTP）。用户裁定：**按桌面程序开发**，问 Electron 或其他。

历史：曾 Electron → Wails → 删壳。产品面＝**Assay / Edit / Brief**（git `d5f4cf9` IA，用户裁定仍有效）+ Session（Reset/Branch/Compact）。壳只包同一 `web/`，不另起会话状态。

## 决定

1. **桌面壳＝Tauri 2**（系统 WebView + Rust 侧）。窗口只加载本机 UI（默认 `http://127.0.0.1:8787` 或 Tauri 内嵌静态 `web/` + 同进程拉起 model/ui）。  
2. **不选 Electron**：第二运行时（Node/Chromium）违 0006 / Feature Restraint；曾用过且已弃。  
3. **不选 Wails**：0015 STOP 仍有效（Go 壳 + 第二语言面）。  
4. **UI 真相**仍在 `web/` + Kernel/model API；壳不实现业务、不另起会话状态。  
5. **未装壳前**：继续 `cargo run -p reassay-model -- ui` 用浏览器开发——桌面与浏览器共用同一套面。

## 后果

- 好处：与 Rust 核心同语言；壳薄；复用现有 session UI。  
- 代价：须维护 Tauri 工程与签名/发布；WebView 平台差要测。  
- 落点：脚手架在 [`desktop/`](../../desktop/)（`src-tauri`，**不在** workspace members）；`--features tauri-shell` 启用真窗。默认 stub。
