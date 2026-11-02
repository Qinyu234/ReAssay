# `desktop/` — Tauri 桌面壳

**状态：** 第一版（2026-10-29）。Tauri 2 + 系统 WebView2。
它不复制前端，也不复制内核：启动 Python 的本地 HTTP 服务，然后把窗口导航到它。

```text
reassay-desktop.exe
  └─ 找仓库根（REASSAY_ROOT 或向上找 pyproject.toml）
  └─ uv run python -m reassay.kernel.server --state <state> --paths <paths>
  └─ 等 <state>/server.json
  └─ window.location.replace(http://127.0.0.1:<port>)
  └─ 退出时 taskkill /T 子进程树，删 server.json
```

## 分层

| 路径 | 作用 | 入口 |
|---|---|---|
| `loader/` | 等服务就绪时的静态占位页 | [loader/README.md](loader/README.md) |
| `src-tauri/` | Tauri 应用 crate、窗口/打包配置 | [src-tauri/README.md](src-tauri/README.md) |
| `src-tauri/src/` | Rust 进程与窗口生命周期 | [src/README.md](src-tauri/src/README.md) |
| `build.ps1` | 构建 + relabel exe | 本文件 |

## 前置

- Windows 10/11 + WebView2（Win11 自带）；
- Node.js（`npm` / `npx`；`build.ps1` 会在缺 `node_modules` 时自动 `npm install`）；
- Rust（`rustup`，MSVC target）与 VS Build Tools 的 C++ 链接器；
- `uv` 在 PATH 上（用来拉起内核）；
- 已构建的 `web/dist`（仓库里已入库）。

## 构建

```powershell
cd desktop
.\build.ps1            # debug
.\build.ps1 -Release   # release
```

第一次会先装 `@tauri-apps/cli`（`node_modules/` 不入库）。

产物：

- 构建输出：`src-tauri/target/<profile>/reassay-desktop.exe`（仍在仓库内，常为 Low IL）
- **实际运行**：`%LOCALAPPDATA%\Reassay\bin\reassay-desktop.exe`（`build.ps1` 会拷过去并标 Medium）

**为什么要拷出再 relabel**：仓库被 DSH 标成 Low 完整性（OI）（CI），在树内
`icacls … Medium` 会「拒绝访问」。拷到 `%LOCALAPPDATA%` 后再标 Medium；Low 进程
创建 WebView2 会 `E_ACCESSDENIED`。

## 运行

```powershell
# preferred: wrapper sets REASSAY_ROOT (exe is staged outside the repo)
& "$env:LOCALAPPDATA\Reassay\bin\run.cmd"

# or directly:
$env:REASSAY_ROOT = "D:\ReAssay"
$env:REASSAY_STATE = "C:\path\to\state"   # default <repo>\.reassay
$env:REASSAY_PATHS = "docs"               # multiple prefixes separated by ;
& "$env:LOCALAPPDATA\Reassay\bin\reassay-desktop.exe"
```

壳会拉 `uv run python -m reassay.kernel --bootstrap-grants`（缺 `grants.jsonl` 时为 `human:web` 写本地授权）。

状态目录里需要 `grants.jsonl` 才允许写，浏览器主体是 `human:web`。

## 它不是

- 不是安装包：`--no-bundle` 只出 exe，没有 WiX/NSIS；
- 不捆绑 Python：依赖仓库与 `uv`，打包 Python 是后续独立任务；
- 不持有语义：窗口里就是 `web/dist`，同一条 HTTP 契约。

## 已知限制

- 启动失败（`uv` 不在 PATH、找不到仓库根）会显示在加载页，并把服务日志写到
  `<state>/desktop-server.log`；
- 进程树清理靠 `taskkill /T`，Windows 上比 Unix 的信号粗；
- 单实例：命名 mutex `Local\Reassay.Desktop`；第二个实例把已有窗口提到前台后
  退出，不会拉起第二个服务。锁随进程结束由内核释放；
- High DPI 下 WebView2 的截图/PrintWindow 可能截到旧帧，实际页面以浏览器为准。
