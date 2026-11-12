# Desktop shell (Tauri 2)

ADR-0035：桌面壳＝**Tauri**；不选 Electron / Wails。  
本包**不是** Cargo workspace member（自带空 `[workspace]`）；核心 `cargo test` 不拉 Tauri。

## 前置（Windows）

- Rust stable + MSVC Build Tools  
- [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)（本机通常已有 Edge WebView）  
- 打包另需：`cargo install tauri-cli --version "^2"`  
- **磁盘**：Tauri 编译物很大；若 C: 满，脚本会把 `TEMP`/`CARGO_TARGET_DIR` 指到仓库所在盘。

## 布局

```
desktop/
  README.md
  src-tauri/          # reassay-desktop
    capabilities/
    icons/
    binaries/         # D3 sidecar：reassay-model-<triple>.exe
    src/main.rs       # stub | tauri-shell（spawn UI + WebView）
```

## D1 / D2 — 开发开窗

一条命令（先编 `reassay-model`，再开壳；壳内 spawn UI，关窗 kill）：

```powershell
powershell -File ./scripts/desktop-dev.ps1
```

已有 UI 在 `:8787` 时：

```powershell
$env:REASSAY_UI_EXTERNAL = "1"
powershell -File ./scripts/desktop-dev.ps1
```

手动：

```powershell
cargo build -p reassay-model
$env:REASSAY_MODEL_BIN = (Resolve-Path .\target\debug\reassay-model.exe)
cd desktop\src-tauri
cargo run --features tauri-shell
```

## D3 — NSIS 安装包

```powershell
powershell -File ./scripts/desktop-bundle.ps1
```

产物：`desktop/src-tauri/target/release/bundle/nsis/*-setup.exe`  
Sidecar：`binaries/reassay-model-<host-triple>.exe`（`externalBin`）。  
本轮不做 Authenticode（ROADMAP D4）。

## 环境变量

| 变量 | 作用 |
|---|---|
| `REASSAY_MODEL_BIN` | `reassay-model` 可执行路径 |
| `REASSAY_UI_EXTERNAL=1` | 不 spawn；连接已有 UI |
| `REASSAY_UI_ADDR` | 外部 UI 地址（默认 `127.0.0.1:8787`） |
