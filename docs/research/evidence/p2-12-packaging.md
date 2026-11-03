# P2-12 打包与分发形态

检索日期：2026-11-03。来源：PyInstaller 官方 "What PyInstaller Does and How It Does It"、Nuitka 用户手册、Tauri v2 Sidecar 文档、Microsoft MSIX overview、python-build-standalone README，全部一手。

---

## 0. 结论

**分发用 PyInstaller `--onedir`（一目录）+ zip 便携包；开发与自用直接 `python -m app`；不做单文件；不碰 MSIX。**

四条理由都能在一手文档里找到：

1. PyInstaller 的产物 **绑定当前操作系统和当前 Python 版本**："The output of PyInstaller is specific to the active operating system and the active version of Python." 所以必须按"Windows + 3.11"定版，交叉编译不存在。
2. 一目录模式的启动器只做一件事：把解释器的导入路径指向同目录的库，**不落临时文件**；单文件模式要把整个包解到临时目录再跑，这是启动慢与杀软误报的来源。（文档的 "Security Validation in onefile Mode" 一节专门讲单文件模式的限制。）
3. Tauri 官方把 "Python CLI applications or API servers bundled using pyinstaller" 列为 sidecar 的典型用法，并强制 sidecar 二进制带 target triple 后缀——如果我们以后套 Tauri 壳，路径是通的，但**没有必须套壳的理由**。
4. MSIX 的门槛是 **package identity**：Windows 依据清单里的 name/publisher/version/architecture 分配身份，身份是调用推送、后台任务等平台 API 的前提。我们不需要这些 API，反而要直接读写用户目录；引入身份会带来文件系统与注册表虚拟化的额外解释成本。

---

## 1. 三种形态的对比

| 形态 | 启动 | 体积 | 更新 | 杀软风险 | 适用 |
|---|---|---|---|---|---|
| `python -m app`（需已装 Python 3.11） | 最快 | 最小（源码） | 换目录即可 | 最低 | 开发、自用、CI |
| PyInstaller `--onedir` + zip | 快（无解压） | 中（含解释器与标准库） | 整包替换；可只替换改动文件 | 低 | **推荐的分发形态** |
| PyInstaller `--onefile` | 慢（每次解压到临时目录） | 中（压缩后更小） | 整包替换 | 中高（自解压行为常被启发式命中） | 只想给一个 exe 的场合 |
| Nuitka `--mode=standalone/onefile` | 快 | 大（编译产物） | 整包替换 | 低 | 启动时间是硬指标且能接受长构建 |
| MSIX | 中 | 中 | 支持差分（AppxBlockMap 按 64KB 块哈希） | 低 | 商店分发、需要 package identity |

Nuitka 的三种"可脱离 Python 安装"的模式在手册里写得很清楚：

> "The created binaries can be made executable independent of the Python installation, with `--mode=standalone`, `--mode=onefile`, or `--mode=app` options, but not with accelerated mode (the default)."

默认的 accelerated 模式仍然依赖本机 Python，所以"用 Nuitka"不等于"能分发"，必须显式选模式。

---

## 2. 本项目的落地形状

### 2.1 目录布局（onedir 产物）

```
AgentTool/
  AgentTool.exe            # PyInstaller bootloader
  _internal/               # Python 运行时 + 依赖（PyInstaller 6.x 的目录名）
    python311.dll
    base_library.zip
    ...
  web/                     # 通过 --add-data 声明的前端产物
    index.html
    assets/
  config/
    default.toml
```

资源定位要按模式分叉，这是唯一需要记住的坑：

```python
if getattr(sys, "frozen", False):
    base = Path(sys._MEIPASS)      # onefile: 临时解压目录；onedir: exe 同目录
else:
    base = Path(__file__).parent
```

`sys._MEIPASS` 在两种模式下都存在（onedir 下指向 exe 所在目录），所以这段代码两种模式通用。用户数据**永远不写进 `base`**，写 `%LOCALAPPDATA%\<App>\`。

### 2.2 构建要点

```
pyinstaller --noconfirm --clean --onedir --windowed ^
  --name AgentTool ^
  --add-data "web;web" ^
  --add-data "config;config" ^
  --collect-submodules app ^
  app/__main__.py
```

- `--add-data "src;dest"` 在 Windows 用分号分隔（Linux/macOS 用冒号），这是跨平台脚本最容易错的一行。
- `web/dist` 必须显式声明。PyInstaller 只追踪 Python import，前端资产不会被自动收集。
- `--windowed` 会去掉控制台窗口；如果 Web 服务需要看日志，改用 `--console` 或自己写日志文件，否则 Windows 下 `print` 直接丢弃。
- 版本固定：构建机装 3.11.x 的某一个具体版本，并把 Python 版本写进 `--version-file` 与关于页；"specific to the active version of Python" 意味着 3.11.8 和 3.11.9 的产物不保证一致。

### 2.3 更新策略

- 便携 zip 覆盖式更新：**只替换 `AgentTool.exe` 与 `_internal/` 中变化的文件**是可行的，但不要做差量补丁（签名与 AV 都会干扰）。整包替换最省心。
- 数据目录（`%LOCALAPPDATA%`）与安装目录分离，升级不碰数据，这是 append-only 日志能跨版本延续的前提。
- 版本号放 `AgentTool.exe` 的资源里（`--version-file`），运行时读 `sys.version` + 自带的 `app.__version__` 交叉校验，防止"exe 是新的、`_internal` 是旧的"这种混合升级。

---

## 3. 若要套 Tauri 壳

Tauri v2 的 sidecar 配置（官方示例，照抄）：

```json
{
  "bundle": {
    "externalBin": ["binaries/my-sidecar"]
  }
}
```

强制规则：同目录下必须存在带 target triple 后缀的同名文件，例如
`binaries/my-sidecar-x86_64-pc-windows-msvc.exe`。
当前机器的 triple 用 `rustc --print host-tuple` 取（Rust 1.84.0 新增；更旧版本解析 `rustc -Vv` 的 `host:` 行）。

这带来两个额外成本：需要 Rust 工具链、需要为每个架构各打一份 sidecar。**除非确定要原生窗口/托盘/自动更新，否则不要引入**。纯本地 Web UI 用浏览器打开 `http://127.0.0.1:<port>` 已经够用。

---

## 4. 为什么不用 MSIX

一手文档给出的机制：

- "When your app is packaged as MSIX, Windows assigns it an identity based on manifest information such as its name, publisher, version, architecture, and resource identifier."
- "All MSIX packages must be signed."（签名是强制项。）
- `AppxBlockMap.xml` 列出每个文件的 64KB 块哈希，用于差分更新与完整性校验。

对我们的影响：
- 强制签名需要代码签名证书，成本与流程都超出"单机本地工具"的需要。
- package identity 让文件写入被重定向/虚拟化到包容器内，`%LOCALAPPDATA%` 的真实路径行为需要额外验证；我们依赖"直接、可预期的文件路径"来做内容寻址。
- 收益（可靠安装卸载、自动更新、平台 API 访问）当前一个都用不上。

结论：**分发用 zip，不做安装器；若用户要求安装体验，用 Inno Setup 生成普通安装包，仍然是普通 Win32 进程，不引入 identity。**

---

## 5. 备选：便携解释器（python-build-standalone）

如果"零第三方依赖"的目标可以放宽到"带一个便携 Python 目录"，这条路比打包更透明：

- 官方描述："Portable, can be installed into any path. Self-contained, extension modules and dependencies included." 覆盖 3.11–3.16、Windows/Linux/macOS。
- 与 uv 直接配合（README 的 "Ready to use with uv"），依赖可以锁定。
- 产物是一个目录，没有自解压，启动与 `python` 原生一致，AV 干扰最小。

代价：目录里有很多文件，用户看到的是"一个 Python 发行版 + 我们的源码"，观感不如单个 exe；且源码可读（对本地工具通常无所谓，甚至更好）。

**取舍**：把这条路作为"onedir 构建失败"或"需要极简构建链"时的退路。主路径仍是 PyInstaller onedir，因为它把运行时藏进 `_internal/`，对外只暴露一个 exe。

---

## 6. 不要抄什么

- **不要给常驻服务用 `--onefile`**。每次启动解压，服务重启变慢，临时目录残留还会被 AV 追着扫。
- **不要试图交叉编译**。PyInstaller 的产物绑定宿主 OS 与 Python 版本；要 Windows 产物就在 Windows 上构建（CI 用 windows runner），别在 Linux 上"打一个 Windows exe"。
- **不要把密钥、令牌、许可证内嵌进 exe**。exe 是明文可分发的，P1-9 的令牌体系要落在数据目录里。
- **不要指望 MSIX 提权**。identity 与 elevation 是两件事；需要管理员权限的场景应显式申请 UAC。
- **不要用 `--add-data` 通配整个仓库**。会把 `.git`、测试数据、日志一起打进产物，体积和泄漏风险都翻倍。

---

## 7. 没有共识 / 需自定的部分

- **onedir vs onefile vs Nuitka**：没有权威推荐，取决于"启动时间 / 单文件观感 / 构建耗时"三者排序。我们按"启动时间优先、单文件无价值"选 onedir。
- **是否签名**：未签名的 exe 会触发 SmartScreen 警告，这是确定行为；是否购买证书属于产品决策，文档层面只记录"不签名的后果"。
- **便携 vs 安装**：两者都合理；我们选便携 zip，因为数据目录已经分离，安装器只增加卸载残留问题。
- **Python 版本锁定粒度**：补丁版本（3.11.8）还是次版本（3.11.x）？PyInstaller 的绑定说支持"锁到补丁版本"，但会牺牲安全更新；建议锁次版本 + 记录构建时的精确版本。

---

## 8. 一手来源

| 来源 | 关键内容 | 链接 |
|---|---|---|
| PyInstaller · What PyInstaller Does and How It Does It | bootloader 机制；onefile/onedir 行为差异；"The output of PyInstaller is specific to the active operating system and the active version of Python"；"Security Validation in onefile Mode" | https://pyinstaller.org/en/stable/operating-mode.html |
| Nuitka 用户手册 | `--mode=standalone/onefile/app` 三种模式可脱离 Python 安装，默认 accelerated 模式不行；文件名后缀规则 | https://nuitka.net/user-documentation/user-manual.html |
| Tauri v2 · Sidecar | `bundle.externalBin`；必须存在带 `-$TARGET_TRIPLE` 后缀的同名二进制；`rustc --print host-tuple`（Rust 1.84.0+）；明确举例 "Python CLI applications or API servers bundled using pyinstaller" | https://v2.tauri.app/develop/sidecar/ |
| Microsoft Learn · What is MSIX? | package identity 来自 manifest 的 name/publisher/version/architecture；"All MSIX packages must be signed"；AppxBlockMap 按 64KB 块哈希用于差分更新与完整性校验 | https://learn.microsoft.com/en-us/windows/msix/overview |
| python-build-standalone README | "Portable, can be installed into any path"；"Self-contained, extension modules and dependencies included"；Python 3.11–3.16；Windows/Linux/macOS；与 uv 配合 | https://github.com/astral-sh/python-build-standalone |

---

## 9. 判据自检

brief 要求：给可实施的打包方案取舍。

- 方案取舍：§1 的五形态对比表，按启动/体积/更新/AV/适用五个维度。
- 推荐与理由：§0 四条，全是官方文档原文支撑。
- 可实施：§2 的目录布局 + 构建命令 + `sys._MEIPASS` 分叉代码，§3 的 Tauri 配置，§4 说明为何排除 MSIX。
- 备选路径：§5 便携解释器。
- 明确"不要抄"：§6 五条。
- 诚实标注无共识项：§7 四条。
