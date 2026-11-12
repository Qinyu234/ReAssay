# ADR-0035 桌面壳：Tauri 包本地 UI，不选 Electron/Wails

状态：accepted

## 背景

G3/G4；[`0006`](0006-rust.md)、[`0015`](0015-build-or-reuse.md) STOP Wails/Electron。用户裁定按桌面程序开发。历史：Electron→Wails→删壳。面＝Assay/Edit/Brief+Session；壳只包同一 `web/`。

## 决定

1. **壳＝Tauri 2**（系统 WebView）。加载本机 UI（`:8787` 或壳内 spawn 的端口）。  
2. **不选 Electron / Wails**。  
3. **UI 真相**在 `web/`+`reassay-model ui`；壳不做业务、不另起会话。  
4. 未开壳时继续浏览器开发（共面）。

## 现况

[`desktop/`](../../desktop/)：capabilities、icons、`tauri-shell` feature；D2 spawn/kill；D3 `bundle.targets=["nsis"]` + `externalBin=binaries/reassay-model`。  
脚本：`scripts/desktop-dev.ps1` / `desktop-bundle.ps1`。默认 stub；`--features tauri-shell` 真窗。不在 workspace members。

## 后果

Rust 同语言、壳薄；须自维打包/签名与 WebView2；编译物大，注意磁盘。
