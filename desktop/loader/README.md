# `desktop/loader/` — 启动占位页

Tauri 启动后、Python 服务就绪前显示的静态页面。

- `index.html` 是唯一入口，`tauri.conf.json` 的 `build.frontendDist` 指向这里；
- 它不做业务：等 `server.json` 出现后，Rust 侧把窗口导航到 `http://127.0.0.1:<port>`；
- 没有构建步骤，也不需要 Node；改文案直接改 HTML。

入口：[`desktop/`](../README.md) · [Tauri crate](../src-tauri/README.md) · [桌面壳说明](../../docs/03-kernel.md)。
