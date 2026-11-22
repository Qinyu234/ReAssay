# 壳：把界面变成双击能开的东西

> 2026-11-22。结论先行：**默认选 1（系统浏览器 + `--app=`）**。
> 它不编 GUI、不带运行时、不引入 cgo；实测壳只让二进制多 140 KiB（0.66%）。
> 选项 3（`webview/webview`）是最薄的**原生窗口**，留作以后的可选构建，
> 不做默认，理由见 §3。
>
> 所有体积都是本机实测（Windows amd64、Go 1.25.0、纯 Go），命令与数字在 §1。
> 没在本机复现的第三方数字都标了「未验」。

## 0 一句话

**壳不是重量所在。** `reassay.exe` 20.72 MiB，其中壳占 140 KiB；
界面资源 179.8 KiB；真正的大头是 host/kernel/store 和 `modernc.org/sqlite`、
`pgx` 带进来的 Go 代码与运行时元数据。换壳（Electron/Tauri/Wails）不会让
这个重量消失，只会把浏览器引擎再复制一份或者换一套工具链。

## 1 量级（本机实测）

构建命令（在 `go/` 下）：

```pwsh
go build -o .tmp/reassay.exe ./cmd/reassay
go build -o .tmp/hostserver.exe ./cmd/hostserver
go build -ldflags="-s -w" -o .tmp/reassay-strip.exe ./cmd/reassay
$env:CGO_ENABLED='0'
$env:GOOS='darwin'; $env:GOARCH='arm64'; go build -o .tmp/reassay-darwin ./cmd/reassay
$env:GOOS='linux';  $env:GOARCH='amd64'; go build -o .tmp/reassay-linux ./cmd/reassay
```

| 产物 | 字节 | MiB | 说明 |
|---|---:|---:|---|
| `reassay.exe` | 21,727,232 | 20.72 | 分发入口，Windows amd64 |
| `hostserver.exe` | 21,583,872 | 20.58 | 开发入口，作对照 |
| 差值（壳） | 143,360 | 0.137（140 KiB） | `shell` 包 + 第二个 `main` |
| `reassay.exe -s -w` | 15,112,704 | 14.41 | 去掉符号/调试信息 |
| `reassay-darwin` arm64 | 21,052,530 | 20.08 | `CGO_ENABLED=0`，成功 |
| `reassay-linux` amd64 | 21,383,345 | 20.39 | `CGO_ENABLED=0`，成功 |

壳占比：`143360 / 21727232 = 0.66%`。

### 1.1 重量到底在哪

再编两个对照程序（只用于测量，源码在 `.tmp`，已删）：

| 对照 | 字节 | MiB |
|---|---:|---:|
| 只用 `net/http` 起一个返回 `ok` 的服务 | 8,099,328 | 7.72 |
| 同上 + `http.FileServer(http.FS(web.FS))` | 8,462,336 | 8.07 |
| `hostserver`（host + kernel + store + sqlite + pgx） | 21,583,872 | 20.58 |

- 嵌入界面本身：**179.8 KiB**（`go/web` 14 个文件共 184,099 字节）。
  加上 `embed` 元数据和对齐，对照程序只涨 363,008 字节（354 KiB）。
- 从「HTTP + 界面」到完整 hostserver：**+13,121,536 字节（12.51 MiB）**。
  这部分是 kernel/store/host、`modernc.org/sqlite`、`pgx` 以及它们撑大的运行时表。
- `go tool nm -size` 的近似归因（符号和小于文件大小，链接器还会合并/对齐；
  只当量级看）：`modernc.org/*` 约 2.04 MB、`pgx` 约 1.24 MB、
  `klauspost/compress` 0.27 MB、`runtime.pclntab` 4.57 MB。
- sqlite 的隐形代价是元数据：最小 HTTP 程序的 `pclntab` 是 1.66 MB，
  hostserver 是 4.57 MB；多出来的近 3 MB 主要来自 sqlite 翻译出的大量函数。

结论不变：**把界面塞进系统浏览器省掉的是 GUI 运行时，不是业务代码。**
Electron 会在这 20.7 MiB 之外再加一份 Chromium/Node；Tauri/Wails/webview
不复制引擎，但换工具链、引入 cgo 或 Rust，二进制仍是同一个 host。

## 2 六个选项

总表：

| # | 选项 | 随包带什么 | 运行时前提 | 体积 | 构建要求 | 我们写多少 |
|---|---|---|---|---|---|---|
| 1 | 系统浏览器 `--app=` | 一个 Go 二进制 | 机器上有 Edge/Chrome；没有就退回默认浏览器 | +140 KiB | 纯 Go，无 cgo，可交叉编译 | `shell` 259 行 + `cmd/reassay` 82 行 |
| 2 | PWA / 浏览器安装 | 同一个二进制 + manifest/SW | 浏览器；安装入口由浏览器给 | +几 KB~几十 KB | 纯静态文件 | manifest + service worker + 图标 |
| 3 | `webview/webview_go` | Go 二进制，动态链系统 webview | Win：WebView2 运行时；Linux：GTK3 + WebKitGTK；macOS：系统 WebKit | 宿主二进制 + 未测的 cgo 胶水 | **cgo** + C/C++ 工具链；Linux 要 `libwebkit2gtk-4.x-dev` | ~100 行包装 + 构建标签 |
| 4 | Wails v2/v3 | Go 二进制 + 前端资源 | 同 3；Windows WebView2，Linux GTK/WebKit | 未测，通常大于裸 webview | Go + NPM/Node + cgo + Wails CLI | 项目脚手架、绑定、资源管线 |
| 5 | Tauri v2 | Rust 二进制 + 前端资源 | 同 3；Windows WebView2，Linux WebKitGTK | 官方只说「小」，未给数字；第三方 ~600 KB 属未验 | Rust/Cargo + 平台开发包；Node 可选 | Rust 入口 + `tauri.conf.json` + 权限配置 |
| 6 | Electron（排除） | Chromium + Node + 你的 JS | 无（全自带） | 官方 win32-x64 压缩包 151.0 MiB；装完更大（未验） | Node/npm | 主进程 + 打包/签名 |

### 2.1 系统浏览器，应用模式

**做什么**：`reassay` 起回环 HTTP 服务，拼出 `http://127.0.0.1:<port>`，
用 `msedge --app=<url>` / `chrome --app=<url>` 打开。没有地址栏、没有标签页，
窗口大小 1280×860。找不到 Chromium 系就退回默认浏览器（普通标签页）；
再不行打印 URL，服务继续跑。

**各 OS 前提**：

| OS | 首选 | 没有首选时 |
|---|---|---|
| Windows | 系统自带 Edge（`%ProgramFiles(x86)%\Microsoft\Edge\Application\msedge.exe`），或 Chrome | `cmd /c start "" <url>`，默认浏览器普通窗口 |
| macOS | `/Applications/Microsoft Edge.app/.../Microsoft Edge`，或 Chrome | `open <url>`，落到 Safari（普通标签页） |
| Linux | PATH 上的 `microsoft-edge` / `google-chrome` / `chromium` | `xdg-open <url>`，默认浏览器普通标签页 |

**失败模式**：

- **已有浏览器进程复用默认 profile**：`msedge --app=` 被交给已运行的进程，
  `--app` / `--window-size` 可能被忽略，最后是普通标签页。用独立
  `--user-data-dir=<state>/browser-profile` 强制新进程；这是代码里不是可选项的原因。
- 独立 profile 第一次启动可能有欢迎页，用 `--no-first-run` 压掉；仍可能有
  同步/默认浏览器提示，属于浏览器行为。
- 浏览器是绿色版/装在非标准路径 → 发现不到 → 退回普通标签页。
- 企业策略禁用 `--app` 或禁止第三方传参 → 退回普通标签页，不报错。
- Linux 的 snap/flatpak Chromium 对 `--user-data-dir` 的访问受沙箱约束；
  未在本机验证。找不到命令名时退回 `xdg-open`。
- macOS 直接执行 `.app` 内的二进制通常能开窗，但 Dock/激活行为不如
  `open -na "Microsoft Edge" --args ...`；这是以后可以换的启动配方，不影响接口。
- `REASSAY_BROWSER` 指向非 Chromium 时，`--app` 可能被忽略；这是用户显式选择，
  错误信息会带上传入的命令。

### 2.2 PWA / 从浏览器「安装应用」

**买到什么**：独立窗口（`display: standalone`）、开始菜单/桌面图标、
可能离线缓存；用户仍然用同一个浏览器引擎。

**成本**：`manifest.webmanifest`（name、start_url、display、192/512 图标）、
一个 service worker（Chrome 的安装条件通常要求带 fetch handler）、图标资源；
安装动作要用户自己在浏览器菜单里点，不能由程序静默完成。状态仍在浏览器
profile 里（IndexedDB/localStorage），和 `~/.reassay` 的库是两套；
窗口身份仍是浏览器的。service worker 还会给「二进制换了、缓存没换」增加
一类版本错配的失败模式。

**结论**：不作为默认。它没有减少分发重量，也没有去掉浏览器进程；
最多作为以后「让用户把页面固定成窗口」的附加功能。真要做，manifest 和 SW
必须跟 `//go:embed` 的资源版本一起走，不能手写第二份版本号。

### 2.3 `webview/webview` Go 绑定

**随包带什么**：一个 Go 二进制，动态链接系统 webview；不复制浏览器引擎。

**各 OS 前提**（按上游 README）：

- **Windows**：cgo + 支持 C++14 的编译器（本机 `C:\msys64\clang64` 有 clang，
  但不在 PATH）；最终用户要有 **WebView2 运行时**（Win11 自带，Win10 及更早
  通常要装）。本机已装 WebView2 `157.0.4341.46`。想没有黑框要
  `-ldflags="-H windowsgui"`，代价是 stdout 没了。
- **macOS**：cgo + Xcode Command Line Tools；链接系统 WebKit，无额外运行时。
- **Linux**：cgo + 开发包（`libgtk-3-dev libwebkit2gtk-4.1-dev`，或 4.0）+
  运行期 `libwebkit2gtk`。上游 README 给了 Debian/Fedora 的包名。

**体积**：未测。宿主仍是 20.7 MiB；webview 的 C/C++ 胶水通常是几百 KB 量级，
Linux 的 WebKitGTK 是动态链接、不计入包内。**没有为测量引入这个依赖**，
所以这里只给量级，不给假数字。

**我们写多少**：约 100 行：`webview.New`、`SetTitle`、`SetSize`、`Navigate`、
`Run`，以及一个把 `host.Serve` 放到 goroutine 的生命周期。难点不在代码，在 cgo。

**失败模式**：cgo 让「一条命令交叉编译三个平台」失效，要每 OS 一个构建机；
Linux 的 WebKitGTK 4.0/4.1/6.0 版本和发行版绑定；无头/远程桌面下 GPU 与
WebKit 进程可能起不来；`alert()/confirm()` 这类浏览器交互上游明确不支持
（我们的界面不依赖，但要知道）；窗口生命周期、单实例、崩溃恢复都要自己写。

### 2.4 Wails v2/v3

**随包带什么**：Go 二进制 + 打进二进制的前端资源；窗口是系统 webview。

**前提**：Wails v2 官方要求 Go 1.21+、NPM（Node 15+）；Windows 要 WebView2
运行时；Linux 要 GTK/WebKitGTK 开发包；构建走 cgo。v3 是另一套 API 和 CLI。

**体积**：未测。官方文档没有承诺具体数字；通常比裸 `webview/webview`
多一层运行时/绑定代码。

**我们写多少**：`wails.json`、`main.go`、前端构建配置、绑定生成物；
如果沿用现在的原生 ES modules，还要把「无打包器」这条坚持让位给 Wails 的
资源管线。对一个只有 4.7k 行前端、没有 node_modules 的项目，这是净增复杂度。

**失败模式**：多一个 NPM 工具链；绑定代码与 Go 方法签名漂移；v2→v3
迁移；Linux 打包仍要处理 WebKitGTK；cgo 交叉编译同样麻烦。

### 2.5 Tauri v2

**随包带什么**：Rust 二进制 + 前端资源，窗口用系统 webview。

**前提**（官方 Prerequisites）：Rust 工具链；Linux 要
`libwebkit2gtk-4.1-dev`、`build-essential`、`libxdo-dev` 等；Windows 要
WebView2 运行时（官方支持 Win7+）；macOS 用系统 WKWebView；Node 只在
前端用打包器时需要。本机有 `cargo`/`rustc`/`node`，但没有建 Tauri 工程。

**体积**：官方只说默认二进制很小，没有给数字；第三方「~600 KB」的说法
**未验**。Windows 上还要算 WebView2 运行时的存在性，不是纯单文件。

**我们写多少**：`src-tauri` 的 Rust `main`、`tauri.conf.json`、capabilities/
权限、图标集；前端可以原样，但要接受 Tauri 的 asset 协议和 CSP。

**失败模式**：第二个语言工具链；每 OS 的 WebKit 差异；权限/capability
配置写错时是运行时才报；签名/公证/安装包仍是另一套工作；Rust 编译时间
和产物体积都远大于 `go build`。

### 2.6 Electron（只用来排除）

**成本**：官方 v45.4.1 的 `electron-v45.4.1-win32-x64.zip` 是
**158,296,013 字节（151.0 MiB）**，还只是压缩包；解压安装通常 200 MB 以上
（未在本机安装，标未验）。包内是 Chromium + Node + V8，每个应用一份。

**为什么排除**：用户已经否掉；它把「浏览器」变成分发物的一部分，
和本项目「薄壳、无框架、无打包器」的基调相反。它换来的是渲染一致性和
成熟的自动更新/安装器，这两样我们现在都不需要。

## 3 决定

**默认：选项 1。以后可选：选项 3。**

理由按重要性：

1. **它已经是可分发的程序**：一个 20.7 MiB 的 `reassay.exe`，双击即用；
   没有安装器、没有运行时、没有 cgo。三个平台都能从一台 Windows 机器
   交叉编出来（§1 已证）。
2. **它符合「几乎不做图形操作」**：我们只需要一个能显示 HTML 的窗口。
   地址栏和标签页用 `--app` 去掉；其余窗口管理交给浏览器，这是用户已经
   装好、会更新、会做无障碍和 HiDPI 的现成实现。
3. **失败是软的**：找不到浏览器时服务照跑，URL 打印出来，用户手动打开；
   不会因为壳起不来而丢数据。
4. **回退成本最低**：壳和 host 之间只有一个 `shell.Open(ctx, url)`；
   以后换原生窗口不需要动 `host/`、`web/`、`kernel/`。

**不选 3 作默认**：它确实是「最薄的原生窗口」，但薄在代码、贵在构建。
cgo 一进来，`GOOS=darwin go build` 这种一键交叉编译就没了；Linux 还要
WebKitGTK 开发包；Windows 要 C++ 工具链和 WebView2。为一个「几乎不做
图形操作」的产品付这套 CI 成本，不划算。等出现下面任一需求再切：

- 要有自己的 Dock/任务栏身份和图标，而不是浏览器的；
- 要菜单栏/托盘/全局快捷键；
- 要「关窗即退出」的确定生命周期；
- 要在没有浏览器的机器上保证能开（kiosk/受控环境）。

切换的形状（刻意做小）：

1. 新增 `go/shell/native_webview.go`，`//go:build native`，用
   `webview_go` 实现 `shell.Open` 的原生版本；默认构建走现在的文件。
2. 加一个 `-native` 标志；`reassay` 在 native 模式下把 `host.Serve` 放
   goroutine，主 goroutine 跑窗口循环，窗口关掉后取消 ctx。
3. `host/`、`web/`、`kernel/` 一行不改；cgo 只在 `-tags native` 的构建里出现。

## 4 「跨平台可分发」在这里指什么

- **一个 GOOS/GOARCH 一个二进制**。Windows `reassay.exe`、macOS 可执行文件
  （要双击得像应用，需要外面套一个几 KB 的 `.app`：`Info.plist` + 这个二进制；
  裸 Unix 可执行文件在 Finder 里会开 Terminal）、Linux 可执行文件。
- **没有安装器**。解压/拷贝即可运行；卸载就是删文件。
- **不需要管理员权限**。只监听 `127.0.0.1`，不写系统目录，不注册服务。
- **状态在用户目录**：`$REASSAY_HOME`，默认 `~/.reassay`；
  家目录不可写时退到 `<cwd>/.reassay`。库是 `~/.reassay/reassay.db`，
  浏览器独立 profile 是 `~/.reassay/browser-profile`。
- **工作区由 `-root` 指定**，默认当前目录。双击启动时当前目录是安装目录；
  还没有文件选择器，这是产品层缺口，不是壳的。
- **签名/公证**仍要做：Windows SmartScreen、macOS Gatekeeper 会拦未签名二进制。
  这跟选哪个壳无关，选 Electron 也一样。
- **更新 = 换二进制**。没有自动更新器；版本号目前也没有单独的 `-version`，
  以后再加。

## 5 浏览器查找失败与回退

查找顺序（`go/shell/shell.go`）：

1. `REASSAY_BROWSER`：绝对路径或命令名，最高优先级。命令名先 `LookPath`，
   找不到也照用（用户显式点名，由用户承担）。
2. 平台候选：
   - Windows：`ProgramFiles(x86)`、`ProgramFiles`、`LOCALAPPDATA` 下的
     Edge / Chrome；Edge 优先（系统自带）。
   - macOS：`/Applications` 与 `~/Applications` 下的 Edge / Chrome / Chromium
     的 `.app/Contents/MacOS/...`。
   - Linux：`microsoft-edge`、`google-chrome`、`chromium` 及其 `-stable` 变体。
3. 系统默认浏览器：Windows `cmd /c start "" <url>`、macOS `open <url>`、
   Linux `xdg-open <url>`。这一步是普通标签页，不是应用窗口。
4. 都没有：`Open` 返回非空 `how` + 带 URL 的错误；`reassay` 打印
   「请手动打开 <url>」并继续 `host.Serve`。

不会因为浏览器找不到而退出，也不会 panic；测试里专门覆盖了这条。

## 6 可测性（没有测试会启动浏览器）

- `shell.launch` 是包级接缝：默认真的 `Start` 进程；测试换成记录 argv 的
  假函数，只断言「会执行什么」。
- `shell.browserCandidates` / `shell.fallbackOpener` 也是接缝，测试可以
  模拟「这台机器什么都没装」，不受本机 Edge/Chrome 影响。
- `reassay` 有 `-no-browser`；另有 `REASSAY_NO_BROWSER`（非空即生效）。
- `main` 拆成 `run(args, out)` 与 `runContext(parent, args, out)`；测试用
  `127.0.0.1:0` 起服务，从输出里读实际 URL，请求 `/`、`/index.html`、
  `/api/workspace`，取消 context 停服务。
- 端口 0 必须先 `net.Listen` 再用 `listener.Addr()` 拼 URL；固定端口只是
  调用方显式传 `-addr` 时的回退。

测试清单：

| 测试 | 断言 |
|---|---|
| `TestOpenPrefersEnvBrowser` | `REASSAY_BROWSER` 赢过已装浏览器；argv[0] 是它；含 `--app=<url>` |
| `TestOpenFallsBackWhenNoBrowser` | 无候选无 opener：返回可打印的 `how` + 错误，不 panic，不启动任何进程 |
| `TestOpenUsesSeparateProfile` | argv 含 `--user-data-dir=<state>/browser-profile` |
| `TestOpenFallsBackToOpener` | 退回默认浏览器时 argv 只有 URL，并说明是普通标签页 |
| `TestOpenRejectsEmptyURL` | 空 URL 拒绝 |
| `TestPlatformBrowsersFindsInstalled` | 本机发现逻辑只读文件系统；没装就 skip |
| `TestReassayServesEmbeddedUIWithoutBrowser` | `-no-browser` 下 `/`、`/index.html` 200 + HTML，`/api/workspace` 200 + JSON，再停 |

## 7 选项 1 的诚实缺点

- 它是**浏览器的窗口**，不是我们的应用：进程、Dock/任务栏归属、默认图标
  都是浏览器的；窗口标题是页面标题，但没有独立的应用注册。没有自己的图标。
- **没有菜单栏/托盘/全局快捷键**。这些不是「以后加几行」的事，
  是换壳才能有的能力。
- **关窗不等于退出**：用户关掉应用窗口后 `reassay` 还在跑，要回终端 Ctrl-C。
  现在没有单实例/心跳/窗口进程等待。这是最该先补的体验缺口（可以在
  `launch` 返回子进程后等它退出，再取消 ctx；但 `cmd /c start` 回退拿不到进程）。
- Windows 双击会**多一个控制台窗口**（当前构建没加 `-H windowsgui`）。
  好处是能看到 URL、能 Ctrl-C；坏处是不像应用。加 `-H windowsgui` 后
  URL 和错误要改写到日志文件。
- macOS 裸二进制不是 `.app`；Finder 双击体验需要外面套几 KB 的 bundle。
- 窗口的身份、历史、密码、扩展都是浏览器的；独立 profile 把它们关在
  `~/.reassay/browser-profile`，用户日常浏览器不受影响，但也意味着
  书签/登录态不会共享（对本产品是好事）。
- 浏览器升级可能改变 `--app` 行为；这是外部依赖，不受我们控制。
- 自动更新只有「替换二进制」，没有增量/回滚/签名校验。
- Linux 桌面千差万别：`xdg-open` 可能不存在，Chromium 可能是 snap/flatpak。

## 8 来源

- `webview/webview` README（平台依赖、WebView2、Linux 包名）：
  <https://github.com/webview/webview>
- `webview/webview_go`（Go 绑定、`-H windowsgui`）：
  <https://github.com/webview/webview_go>
- Wails v2 安装要求（Go/NPM、WebView2、平台支持）：
  <https://v2.wails.io/docs/gettingstarted/installation>
- Tauri v2 前置条件（Rust、Linux 包、WebView2）：
  <https://v2.tauri.app/start/prerequisites/>
- Tauri v2 体积说明（只谈「小」，未给数字）：
  <https://v2.tauri.app/concept/size/>
- Electron 打包说明（包内是 Chromium + Node）：
  <https://www.electronjs.org/docs/latest/tutorial/application-distribution>
- Electron v45.4.1 发布物（win32-x64 zip 158,296,013 字节）：
  <https://github.com/electron/electron/releases/tag/v45.4.1>
- PWA 安装条件（manifest、service worker）：
  <https://web.dev/articles/install-criteria>
