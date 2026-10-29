# Windows 机制实证：02 §8 候选的转正材料

**版本：** 0.1
**日期：** 2026-10-28
**状态：** 证据核对，**不是设计**；核对结论不等于选型决定
**对应判据：** [02-architecture.md](../02-architecture.md) §8 登记规则 #2——"照搬"需要 research/ 里有一条实证核对（版本、许可证、平台差异）才转正
**范围：** 当前建设范围（01 §2.7）是本机 Windows，所以优先核对 Windows 侧的机制；Linux/macOS 候选仍以 [sandbox-options.md](sandbox-options.md) 为准

---

## 0. 本机事实（2026-10-28 实测）

| 项 | 值 | 含义 |
|---|---|---|
| Windows build | **26300**（Windows 11 25H2） | 已过 Moment 5（KB5034848），block cloning 已进入系统原生复制路径 |
| Edition | **CoreCountrySpecific（Home 中国版）** | ReFS 建卷能力待实测（Dev Drive 页称 22621.2338+ 全 SKU，但 Home 版历史上 ReFS 建卷受限） |
| `C:\Windows\System32\processmodel.dll` | **存在** | 实验性的 `Experimental_CreateProcessInSandbox` API 在本机可用 |
| 卷文件系统 | C: NTFS；另有一个 FAT32 ESP | **本机没有 ReFS 卷**——block cloning 需要先建 ReFS（Dev Drive） |
| USN 读取权限 | **非管理员可读**（实测 `fsutil usn queryjournal C:` 成功，2026-10-28） | 关闭 §6"USN 读取权限待实测" |
| 本机 Python（venv） | CPython 3.12.14 | pytest-pglite（PGlite 的 Python 形态）要求 ≥3.14——用 PGlite 需升级解释器 |

---

## 1. 执行隔离（02 §8 L4 行"执行隔离（授权 OS 兜底）"）

### 1.1 两条路线并存，形态不同

| 路线 | 状态 | 表达方式 | 权限粒度 |
|---|---|---|---|
| **原始 AppContainer**（CreateAppContainerProfile + SECURITY_CAPABILITIES） | 成熟（Windows 8+） | 代码：ACL + capability SID + CreateProcessW 属性列表 | 每进程自组 |
| **CreateProcessInSandbox**（processmodel.dll） | **实验性**（Windows 11；官方标注 subject to change） | **声明式**：FlatBuffer 规格（`SandboxSpec.fbs`，file identifier `"SBOX"`） | 规格即权限：capability 名字符串 + 路径数组 |

**原始 AppContainer 的关键事实**（一手：[MS Learn AppContainer isolation](https://learn.microsoft.com/en-us/windows/win32/secauthz/appcontainer-isolation)；对照 [QwenPaw 源码](https://github.com/agentscope-ai/QwenPaw/blob/main/src/qwenpaw/sandbox/windows_appcontainer_sandbox.py)）：

- 文件系统访问模型 = **对 container SID 打 ACL**。只有显式授了 ACE 的路径可达，其余全拒——"只能写某路径"（01 §6.3）的语义直接对应。
- 网络 = capability SID：`S-1-15-3-1`（internetClient，出站）、`S-1-15-3-2`（internetClientServer）、`S-1-15-3-3`（privateNetworkClientServer）。**不给 capability = 默认无网络**——"这一次可以联网"（01 §6.3）就是"这一次带 internetClient capability"。
- **纯 Python ctypes 可行**：QwenPaw 的 `windows_appcontainer_sandbox.py`（44 KB）完整实现了 profile 创建/复用/ACL 应用/带 capability 启动/Job Object 兜底/清理，自述要求 Windows 10 1507+ 与 ctypes。它按配置指纹复用 profile（同一约束同一容器名），并持久化 ACL manifest 供清理。
- **已知代价**：profile 创建可能需要管理员（QwenPaw 在非管理员时打印 "Sandbox ACL setup may fail"）；DSH 自己声明其受限令牌实现是"部分强制"（硬链接等别名逃逸，见 [sandbox-options.md](sandbox-options.md) §2.4）——**Windows 上拿不到 full 是设计前提，不是遗憾**（沿用 sandbox-options §2.4 的结论）。

**CreateProcessInSandbox 的关键事实**（一手：[MS Learn Create Process in Sandbox](https://learn.microsoft.com/en-us/windows/win32/secauthz/createprocessinsandbox)，本页更新于 2026-06-01）：

- 规格字段：`app_container`（bool，开启才生效）、`integrity`（untrusted/low/medium/high，不允许高过调用者）、`capabilities`（逗号分隔名字符串，经 `DeriveCapabilitySidsFromName` 解析，**解析失败整体失败，不静默降级**）、`fs_read_write` / `fs_read_only`（路径数组，BFS 策略，递归生效；盘根不递归）、`network_policy`（含代理）、`disallow_win32k_system_calls`、`ui_restrictions`（JOB_OBJECT_UILIMIT_* 位掩码）。
- **对我们最要紧的三条语义**：①"解析不出 capability 就整个调用失败"——不静默降级，正是 01 §6.3"缺策略不能被解释成已获授权"的 OS 级对应物；②fs 路径授权是声明式的；③identity 复用同一个 AppContainer profile（两次相同 identity 共享同一权限面）。
- **代价**：实验性、subject to change；无公开头文件（GetProcAddress）；FlatBuffer 规格 schema **已定位**：microsoft/mxc 仓库 `external/windows-sdk/BaseContainerSpecification.fbs`（commit 895738db，文件头 Copyright Microsoft Corporation；正文两次抓取失败，字段名待核）；另有 Rust 参考实现 kranz-engine 的 `sandbox_windows.rs`（docs.rs 可见）；AppContainer 进程不能再嵌套创建沙箱。

**对 02 §8 该行的更新**：`Job Object + restricted token + AppContainer` 可以保持，但应补一行："或实验性 `CreateProcessInSandbox`（声明式规格，本机存在，实验性）"。**不构成选型决定**——只是核对后的事实进登记表。

---

## 2. 被动监控（02 §8 L4 行"文件 I/O 拦截/感知"）

**一手**（[MS Learn Change Journals](https://learn.microsoft.com/en-us/windows/win32/fileio/change-journals)，2021-01-07）：

- **USN change journal**：NTFS 卷级、每卷一条流、记录所有变更；设计目的就是"恢复索引/审计，不扫全盘"；**持久**——"recover file system indexing for example after a computer or volume failure"。
- **ReadDirectoryChangesW / FindFirstChangeNotification**：目录句柄注册通知，要求应用**始终运行**、目录多时开销线性增长。
- 两者的分工与 02 §8 的表述一致：**RDCW 做在线低延迟事件，USN 做重启后补齐**。管理员可创建/删除/重建 journal；**读取 USN 的权限要求待本机实测**（通常需要卷句柄）。

**候选实现（待核对）**：Python 侧 watchdog 的 win32 后端用 ReadDirectoryChangesW；USN 读取无主流 Python 库（pywin32 可裸调 DeviceIoControl）。——不核对就不进设计。

---

## 3. 文件级 COW / 快照（02 §8 L5 行"增量快照（高频写）"）

**一手**（[MS Learn Block Cloning](https://learn.microsoft.com/en-us/windows/win32/fileio/block-cloning)，2025-10-15）：

- Block cloning **只存在 ReFS**：NTFS 没有等价物。Windows Server 2016 起可用；**Windows 11 Moment 5 起系统原生复制操作自动使用**。
- 语义：重映射 VCN→LCN 元数据级复制，写时分配（allocate-on-write）按簇隔离——**正是 01 §6.2"不复制，维护不可修改的 diff"的 OS 现役形态**。
- 约束：源与目标同一 ReFS 卷；单次克隆 < 4 GB；起止须簇对齐（默认 4 KB）；两端 Integrity Streams 设置须一致。
- **本机无 ReFS 卷**（§0）。建 ReFS 的成熟路径是 **Dev Drive**（VHDX 挂载的 ReFS 卷，专为开发工作负载）；其版本/发行版要求与默认设置**待核对**（[windows-dev-docs Dev Drive](https://github.com/MicrosoftDocs/windows-dev-docs/blob/docs/hub/dev-drive/index.md) 本次抓取失败）。

**结论（证据级）**：文件级 COW 快照在 Windows 上存在成熟机制，但以"换文件系统"为前提；在 NTFS 上只能靠复制或 VHD 差分盘（VHD differencing 未在本轮核对）。这是 02 §8 该行"btrfs/zfs/overlayfs"缺的 Windows 列。

---

## 4. git 对象库（02 §8 L5 行"不可变寻址、diff 存史"）

**一手**（[PyPI dulwich 1.2.20](https://pypi.org/project/dulwich/)，2026-10-26 发布）：

- 纯 Python，**不依赖 git 安装**（对比 GitPython）、不要求原生代码（对比 pygit2；有可选 Rust 加速）。
- 许可证 **`Apache-2.0 OR GPL-2.0-or-later`**（SPDX），与仓库现状无冲突。
- Production/Stable；Windows x86-64/x86-32 轮子覆盖 CPython 3.10–3.15。
- kernel v0 的 loose object 已经过 `git cat-file -p` 互读测试（03 §4.1）；**dulwich 是后续引入 packfile/tree/commit 而不换存储语义的候选**。pygit2 / libgit2 的许可证本轮未核对，暂不列入。

---

## 5. 进程级 time travel（02 §8 L5 行"time travel（进程级复现）"）

- CRIU / DeltaBox / Planarian statepoints 全部是 **Linux 机制**；Windows 容器 checkpoint 依赖 CRIU，docker 对 Windows 容器**不支持** checkpoint（[Stack Overflow 一手问答](https://stackoverflow.com/questions/48628666/is-docker-checkpoint-supported-for-windows-containers-or-does-it-rely-on-criu)，二手引用，仅作"无等价物"的旁证）。
- **二轮修正（2026-10-28，见 §7.1）**：Windows 有**专有**的进程级 record/replay（WinDbg TTD），但**没有 checkpoint/restore**。精确表述应为："有 record/replay、无 C/R；无**开源**机制可照搬"。
- **含义（证据级，不是设计）**：在 Windows 上，"进程级 checkpoint 复现"没有成熟开源机制可照搬；01 §8.9 的 time travel 若落在本机，候选机制面是**文件级**（§3 的 ReFS block cloning / git 对象库），不是进程级。Planarian/CRIU 仍可作**语义参考**（本地状态 + 补偿日志 + fork 的三原语拆分），与 02 §8 现有标注一致。

---

## 6. 证据强度与待核对

| 项 | 等级 |
|---|---|
| CreateProcessInSandbox 规格与错误语义 | 一手（MS Learn）+ 本机实测（dll 存在、build 26300） |
| Block cloning / change journals | 一手（MS Learn） |
| QwenPaw AppContainer 纯 Python 实现 | 一手源码（GitHub API 读取）；**其许可证未核对** |
| dulwich 版本/许可证/轮子 | 一手（PyPI 元数据） |
| CRIU 在 Windows 无等价物 | 二手（SO），仅旁证 |
| USN 读取权限要求、AppContainer profile 创建是否需要管理员 | USN：**已实测非管理员可读**（§0）；AppContainer profile 创建：待实测 |
| CreateProcessInSandbox 的 FlatBuffer schema | **已定位**（microsoft/mxc external/windows-sdk/BaseContainerSpecification.fbs）；正文待核 |
| Dev Drive / ReFS 建卷的版本要求与默认设置 | **待核对**（抓取失败，下次补） |
| watchdog（win32 后端）作为 RDCW 的 Python 实现 | **待核对** |
| TTD 的 CLI/SDK/限制 | 一手（MS Learn TTD 页 2026-06-11 + WinDbg-Samples README） |
| ETW 内核会话与 pywintrace | 一手（MS Learn ETW 页 + pywintrace repo/PyPI） |
| ProjFS / Scalar 转向 git sparse-checkout | 一手（MS Learn ProjFS + microsoft/scalar README） |
| Dev Drive 要求与默认设置 | 一手（windows/dev-drive 页，2024-08-27） |
| VSS 客户端 64 副本/卷上限 | **二手**（未坐实） |
| pywintrace 对 NT Kernel Logger 的直接支持 | **未坐实** |
| ProjFS 版本门槛 / ProjFS-Managed-API 许可证 | **未核对** |

> **规则提醒**：本文件的核对结论只能支持"候选转正"的论证；哪一行真正进入设计，还要过 02 §8 登记规则 #1（"现有基础能力为什么做不到"）与人类批准。

---

## 7. 二轮补缺（2026-10-28）：TTD / ETW / ProjFS / Dev Drive

### 7.1 WinDbg TTD — "有 record/replay、无 C/R"

- **是什么**：进程级指令流录制 + 确定性只读重放 + trace 索引查询。
- **成熟度**：TTD.exe 独立 CLI（MSIX 包 Microsoft.TimeTravelDebugging，aka.ms/ttd/download）；WinDbg 免费（Store/winget/SDK 三渠道）；**本体专有免费 EULA（-accepteula），非开源**；官方 WinDbg-Samples 仓库的 TTD SDK（ReplayApi C++ / LiveRecorderApi，实验性 major 0）**样例 MIT**。一手：[TTD.exe 命令行页](https://learn.microsoft.com/en-us/windows-hardware/drivers/debuggercmds/time-travel-debugging-ttd-exe-command-line-util)（2026-06-11）、[overview](https://learn.microsoft.com/en-us/windows-hardware/drivers/debuggercmds/time-travel-debugging-overview)、[WinDbg-Samples](https://github.com/microsoft/WinDbg-Samples/blob/master/TTD/README.md)。
- **限制（一手）**：只用户态、重放只读、录制需管理员、5–20x 减速、注入后进程须终止。
- **调用面**：TTD.exe CLI 全自动（-launch/-attach/-monitor/-noUI/-accepteula/-ring/-timestampFilename/-passThroughExit）；WinDbg `-c` 脚本 + JavaScript 自动化（SeekTo、TTD.Events/Calls）+ dx LINQ 查询；C++ Replay API 实验性。**无官方 Python/COM 面**。
- **可照搬/不照搬**：录制+索引+只读重放+按 trace 查询 = 取证时间线；**不照搬为 time travel 底座**（管理员 + 减速 + 只读，与"从历史继续工作"不符）。
- **归类**：OS 原生（专有）；可生长配件。

### 7.2 ETW + NT Kernel Logger（被动监控补强）

- 系统级单一内核会话，EnableFlags 出 FileIO/进程/网络事件；**内核订阅需管理员**（未官方坐实，标二手/待实测）。
- Python：**pywintrace**（FireEye，Apache-2.0，纯 ctypes；维护停滞：PyPI 最后版 0.2.0/2019，last push 2023-08）。FileIO 字段解析需 TDH，纯 ctypes 可做、工作量中等。
- 分工：**USN/RDCW 主路径不变**（重启补齐 / 低延迟）；ETW 是 FileIO 语义字段更全的只感知补强（只感知不拦截）。
- **归类**：OS 原生；可生长配件。

### 7.3 ProjFS / Scalar（稀疏检出）

- ProjFS：用户态 provider 按需投影；可选组件 Client-ProjFS（Enable-WindowsOptionalFeature 需提升）；**provider 必须 C++/.NET，Python 无绑定**；官方 C# 托管 API 许可证"Other"未坐实。
- **领域专家的继任者 Scalar 已主动去掉虚拟化层**，改 partial clone + sparse-checkout + fsmonitor，并入 microsoft/git——"稀疏检出"有更便宜的 git 原生路径；ProjFS 只在"必须骗过非 git 工具"时才值得。
- **Dev Drive 默认关 PrjFlt**（默认只挂 WdFilter）——两机制默认互斥；要同用需 `fsutil devdrv setfiltersallowed PrjFlt`。
- **归类**：OS 原生；可生长配件。

### 7.4 Dev Drive / ReFS 事实包（补 §3 的抓取失败）

- 一手（[windows/dev-drive](https://learn.microsoft.com/en-us/windows/dev-drive/)，2024-08-27）：**Win11 build 22621.2338+（全 SKU）、管理员、≥50GB 空闲、8/16GB 内存**；推荐新 VHDX；`Format D: /DevDrv /Q`；默认 trusted→Defender 性能模式；默认只挂 WdFilter。
- **版本口径冲突（记录，不裁决）**：FileIO 页说 Moment 5 (KB5034848) 起原生复制用 block cloning；Dev Drive 页与 ReFS 服务器页说 24H2。本机 26300（25H2）两个口径都满足；显式 `FSCTL_DUPLICATE_EXTENTS_TO_FILE` 自 Server 2016 起的 ReFS 卷可用。
- Python/ctypes 调用难度**低**：~50–100 行 DeviceIoControl + DUPLICATE_EXTENTS_DATA，**非管理员可用**（本机无 ReFS 卷，未实测）。
- 三机制对比结论：VSS（卷级、管理员、写=回滚）与 VHD 差分（挂载需 SE_MANAGE_VOLUME_PRIVILEGE）**不照搬为底座**；**ReFS block cloning 是唯一非管理员可用的 fork 物化**。
