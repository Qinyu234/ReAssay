# ROADMAP

更新 2026-11-12。索引 [`docs/README.md`](docs/README.md)。

## 目标

Kernel 控验证；Protected＝FS/SQL+语言预替换；External＝event。Agent＝预搭建 entity。UI＝Assay/Edit/Brief+Session。桌面＝Tauri 包同一 `web/`。

## 已收束

P1–P10 + Penguin 调研。

## Windows 桌面（D1–D3）

| 步 | 内容 | 状态 |
|---|---|---|
| D1 | Tauri 工程面（capabilities/icons/`tauri-shell`）+ WebView 加载本地 UI | **已实现**（`desktop/`） |
| D2 | 壳内 spawn `reassay-model ui`；关窗 kill；`REASSAY_UI_EXTERNAL` | **已实现** |
| D3 | NSIS bundle + `externalBin` sidecar 约定 + `scripts/desktop-bundle.ps1` | **骨架已实现**（本机需盘空间+`tauri-cli` 跑通） |
| D4 | Authenticode / 用户数据目录产品化 | 候补 |

开发：`powershell -File ./scripts/desktop-dev.ps1`  
打包：`powershell -File ./scripts/desktop-bundle.ps1`  
说明：[`desktop/README.md`](desktop/README.md) · [`docs/adr/0035`](docs/adr/0035-desktop-shell.md)。

## 候补（非桌面）

Evidence 组件加深；HistoryRange 截断后 tip 重链。

## 质量

`powershell -File ./scripts/quality.ps1`。
