# `desktop/src-tauri/` — Tauri 应用 crate

壳的 Rust 侧与打包配置。

| 路径 | 作用 |
|---|---|
| `Cargo.toml` / `Cargo.lock` / `build.rs` | Tauri 2 应用 crate |
| `tauri.conf.json` | 窗口尺寸、`frontendDist: ../loader`、图标、CSP |
| [`src/main.rs`](src/README.md) | 进程生命周期、单实例、等 `server.json`、导航窗口 |
| `capabilities/default.json` | Tauri 2 权限声明 |
| `icons/` | 应用图标 |
| `gen/`、`target/` | **生成目录**，不手改、不入库 |

## 构建

从 `desktop/` 运行父目录的 `build.ps1`（它会构建并 relabel 成 Medium）：

```powershell
cd desktop
.\build.ps1            # debug
.\build.ps1 -Release
```

产物：`src-tauri/target/<profile>/reassay-desktop.exe`。原因与限制见 [desktop/README.md](../README.md)。

## 不是

- 不复制前端或内核；窗口里就是本地 HTTP；
- 不持有语义；单实例锁只防重复拉起；
- 不产出安装包（`bundle.active = false`）。

入口：[`desktop/`](../README.md) · [main.rs](src/README.md) · [03 §7.3](../../docs/03-kernel.md)。
