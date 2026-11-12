# Desktop shell (Tauri 2)

ADR-0035：桌面壳＝**Tauri**；不选 Electron / Wails。

本目录是**脚手架**，**不在** Cargo workspace `members` 里——核心 `cargo test` 不依赖 Tauri 工具链。

## 布局

```
desktop/
  README.md
  src-tauri/
    Cargo.toml      # package: reassay-desktop
    tauri.conf.json
    src/main.rs     # 打开本机 UI（默认 127.0.0.1:8787）
```

## 开发

1. 另开终端：`cargo run -p reassay-model -- ui`（浏览器面真相源）。
2. 装 [Tauri 2 前置](https://v2.tauri.app/start/prerequisites/)，再：

```powershell
cd desktop/src-tauri
cargo run --features tauri-shell
# or: cargo tauri dev
```

默认无 feature 时二进制只打印脚手架说明，避免核心仓被迫拉 Tauri。  
窗口只加载本机 UI；不另起会话状态。发布签名后续切片。
