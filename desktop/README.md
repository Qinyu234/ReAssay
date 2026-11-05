# `desktop/` — Wails v3 桌面壳（Go）

**状态**：2026-11-05 起桌面壳从 Electron/Node 换成 **Wails v3 (v3.1.0)**。旧的 `main.mjs` / `build.ps1` / `package.json` / `package-lock.json` / `loader/` 已冻结、不再维护（git 可恢复），是否物理删除待定。

## 为什么这样切

- 全栈已是 Go + htmx 单 exe（`go/reassay.exe`，14MB，纯标准库），桌面壳不该再把 Node / Electron 拉回来。
- Wails v3 在 Windows 用系统 WebView2 Runtime：**无 CGO、无 npm、无额外 DLL**；Go 1.26+ 即可。
- 桌面壳是**独立 Go module**（`desktop/wails/`），主交付 `go/` 仍是零依赖，`GOPROXY=off` 也能构建。

## 形状

```text
reassay-desktop.exe
  ├─ 启动 go/reassay.exe 子进程（-addr 127.0.0.1:<空闲端口> -state <目录>）
  ├─ 等 /v1/health 就绪
  └─ Wails assetserver.Handler = httputil.ReverseProxy → 该 server
       窗口 URL "/"；htmx 的 /ui/* 与 /static/* 相对请求原样转发
```

两个 Go 进程，等价于原 Electron 壳（Electron + Python kernel）的生命周期职责，但壳本身是 Go。要做到真正单进程，得把 `go/` 内核抽成可 import 的包——那是后续重构，不在本轮。

## 前置

- Go 1.26+（本机 `.tools/go` 为 1.27.3）
- Windows WebView2 Runtime（Win11 预装；本机 156.0.4314.58）
- Go 模块代理默认 `https://goproxy.cn,direct`（本机 `proxy.golang.org` 不通，可用 `GOPROXY` 覆盖）

## 构建 / 运行

```bash
bash desktop/wails/build.sh    # 产出 desktop/reassay-desktop.exe（约 18MB）
```

环境变量：`REASSAY_SERVER`（server exe 路径）、`REASSAY_STATE`（状态目录）、`REASSAY_ADDR`（覆盖监听地址，便于调试）、`GOPROXY`。

## 验证边界

`go build` 与 `go test ./...` 已通过；**GUI 窗口的实际运行需在有交互桌面会话的机器上确认**——当前执行环境是无桌面会话的 shell。
