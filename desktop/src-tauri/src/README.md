# `desktop/src-tauri/src/` — 壳的 Rust 源码

只有一个 `main.rs`：

1. 找仓库根（`REASSAY_ROOT` 或向上找 `pyproject.toml`）；
2. `uv run python -m reassay.kernel.server ...` 拉起本地服务；
3. 等 `<state>/server.json`；
4. 把窗口导航到服务 URL；
5. 退出时 `taskkill /T` 清进程树并删除发现文件；
6. 命名 mutex `Local\Reassay.Desktop` 做单实例锁。

**这里没有产品语义**：授权、快照、任务都在 Python 侧；这个文件只做进程与窗口生命周期。产物、relabel、已知限制见 [desktop/README.md](../../README.md)。

入口：[`desktop/src-tauri/`](../README.md) · [仓库 README](../../../README.md)。
