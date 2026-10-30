# 可以复用 / 可以参考的沙箱

**版本：** 0.1
**日期：** 2026-10-26
**状态：** 选型记录，**不是设计**
**问题来源：** 用户 **"市面上的沙箱有没有可以直接复用的，或者可以参考"**
**上游：** [`external-practice.md`](external-practice.md) §9.5、[`module-mapping.md`](module-mapping.md) §9.5
**下游：** `src/reassay/sandbox.py` 的 `Backend` 接口
（**2026-10-30 已删**：沙箱原型随精简一起下线，见 [05 §2](../05-module-map.md)；现在 OS 兜底在 `kernel/appcontainer.py`）

---

## 0. 先说结论

| 结论 | 内容 |
|---|---|
| **本机（Windows）没有任何现成可复用的** | 见 §4 |
| **能直接复用的是"命令前缀"，不是库** | 所有跨平台方案最终都归结为**把 argv 包一层** |
| **我们的 `Backend.confine` 正好就是这个形状** | §1 那张表可以直接照着填 |
| **最值得抄的是 Anthropic 的 `sandbox-runtime`** | 因为它和我们的处境一样：**Python/TS 侧包一层，不是内核开发者** |

---

## 1. 通用形状：它们**全都是** `confine(command) -> argv`

这是本次调研最有用的发现——**没有例外**。

| 方案 | 平台 | 强制手段 | 形态 |
|---|---|---|---|
| **[bubblewrap](https://manpages.debian.org/trixie/bubblewrap/bwrap.1.en.html) `bwrap`** | Linux | mount / user / pid / net namespace + pivot_root | `bwrap [opts] -- <cmd>` |
| **[Landlock](https://origin.kernel.org/doc/html/v7.0/userspace-api/landlock.html)** | Linux ≥5.13 | LSM 规则集（`landlock_restrict_self`） | 需一个应用规则的**小 runner** |
| **[sandbox-exec](https://developer.apple.com/documentation/security/app_sandbox)** | macOS | Seatbelt profile | `sandbox-exec -p <profile> <cmd>` |
| **firejail** | Linux | namespace + seccomp + 黑/白名单 | `firejail [opts] <cmd>` |
| **Windows 受限令牌** | Windows | `WRITE_RESTRICTED` + 能力 SID + Low 完整性标签 | 需**自己写 runner**（无官方 CLI） |
| **[gVisor](https://gvisor.dev/) `runsc`** | Linux | 用户态内核 | 换整个 `ctx.shell`，**不是包一层** |
| **Firecracker / E2B** | Linux | microVM | 同上，**换执行环境** |

**前五种是"包一层"，后两种是"换环境"。**

我们的 `Backend.confine(command, mode, root) -> str` **正好对应前五种**——
而 DSH 的 `confine()` 也是这样设计的：

> "`confine()` 异步返回用于强制执行限制的 argv，或以 `SandboxUnavailableError` 拒绝。"

**这条是本次调研唯一一条"可以直接照做"的结论。**

---

## 2. 逐项评分（对着我们的三条判据）

判据：**能包一层吗**（对上 `Backend`）/ **有没有官方 CLI**（不用写原生代码）/ **本机可用吗**

### 2.1 Linux：**bubblewrap 是首选**

**一手**（Debian manpage）：

> "**bwrap** is an unprivileged low-level sandboxing tool."
> "It works by creating a new, completely empty, filesystem namespace where the root is on a tmpfs…"

| 我们的模式 | bwrap 对应 |
|---|---|
| `read-only` | `--ro-bind / /` |
| `workspace-write` | `--ro-bind / /` + `--bind <root> <root>` |
| `danger-full-access` | 不调用 bwrap |

**优点**：成熟（Flatpak 的生产基础）、有 CLI、不需要写 C。
**缺点**：不支持 overlayfs 之外的**写隔离粒度**；`--overlay` 需要内核 ≥4.0。

### 2.2 Linux 备选：**Landlock**——更轻，但要自己写 runner

**一手**（kernel doc）：

> "Landlock empowers any process, including unprivileged ones, to securely restrict themselves."
> "Once a thread is landlocked, **there is no way to remove its security policy**; only adding more restrictions is allowed."

**这一条最合我们的口味**：**不可撤销**——正是"锁住不让过"。
但它是**系统调用**，不是 CLI，需要一个小程序（内核自带样例 `samples/landlock/sandboxer.c`）。

**DSH 的 `sandbox-local` 同时提供 bwrap 与 Landlock 两种 runner**——这提示：**两个都要**，
bwrap 覆盖老内核，Landlock 覆盖新内核无依赖场景。

**已知缺口**（一手，同一页）：

> "It is currently not possible to restrict some file-related actions: `chdir`, `stat`, `flock`, `chmod`, `chown`, `setxattr`, `utime`, `fcntl`, `access`."

**`chmod` / `chown` / `utime` 管不住**——意味着"改元数据"这类操作要另想。

### 2.3 macOS：**sandbox-exec + Seatbelt**

**Deprecated 但仍在用**——Claude Code 的 `sandbox-runtime` 就是这么做的。

### 2.4 Windows：**没有可复用的，只能自己写 runner**

| 候选 | 判断 |
|---|---|
| **AppContainer** | Chromium 用它，但要**写 C++**（[Chromium sandbox 文档](https://chromium.googlesource.com/chromium/src/+/main/docs/design/sandbox.md)）。且 AppContainer 对文件系统有它自己的怪癖 |
| **Job Object** | 只限制**进程**，不限制**文件**——不满足判据 |
| **受限令牌 `WRITE_RESTRICTED`** | **唯一可行的**，但需要 ~几百行 Win32 原语（`CreateRestrictedToken` + `SetNamedSecurityInfoW` + 完整性标签） |
| **WSL2 + bwrap** | **绕过**而不是解决——它换了一整台机器。可以作为**过渡**，但它让"工作区"变成 `/mnt/c/...`，与我们的指纹指认冲突 |

**DSH 自己走的是受限令牌**，并且**明说了它是"部分强制"**（一手）：

> "该保证仍为**部分强制**：硬链接是文件对象别名，而被其他 AppContainer 工具 ACL 过的文件不可读。"

**注意这句话的分量**：连做了几千行 Win32 的实现都自称 partial。
**我们在 Windows 上得不到 full。** 这应该是设计前提，不是遗憾。

### 2.5 完全隔离类：**换环境，不是包一层**

| 方案 | 何时用 |
|---|---|
| **[gVisor](https://gvisor.dev/) `runsc`** | 需要 syscall 级隔离 |
| **Firecracker / [E2B](https://e2b.dev/)** | 需要机器级隔离、或要跑不可信代码 |

**这两类与我们 `Backend` 的接口不匹配**——它们替换整个执行环境，不是给 argv 加前缀。
TomasuLLM 用的正是 **E2B + Riker**。

**判断：我们不需要。** 我们的边界是"工作区里的文本"，不是"跑任意不可信代码"。

---

## 3. 最值得参考的一份：**Anthropic `sandbox-runtime`**

**理由：它的处境和我们一样**——不是内核开发者，要在一层 Python/TS 代码里把命令关起来。

**一手**（[PyPI 镜像](https://pypi.org/project/sandbox-runtime/)，镜像的是
[anthropic-experimental/sandbox-runtime](https://github.com/anthropic-experimental/sandbox-runtime)）：

### 3.1 它的架构就是一张 `confine` 表

| 文件 | 做什么 |
|---|---|
| `linux_sandbox.py` | bubblewrap 命令行拼装 |
| `macos_sandbox.py` | `sandbox-exec` profile 生成 |
| `manager.py` | `wrap_with_sandbox(command) -> str` |
| `http_proxy.py` / `socks_proxy.py` | **网络**过滤（文件系统之外的另一半） |

**`SandboxManager.wrap_with_sandbox(command) -> str` 与我们的
`enforce(command, mode, root, backend) -> str` 是同一个签名。**

### 3.2 它的两条判据我们可以直接取

**判据一：读和写的默认值**相反**。

> "**Read** (deny-only pattern): By default, read access is allowed everywhere. You can deny specific paths."
> "**Write** (allow-only pattern): By default, write access is denied everywhere. You must explicitly allow paths."

**我们的 `WORKSPACE_WRITE` 正是 allow-only 的写**，而读**没有建模**。
这是一处**真实的缺口**：`read` 动词现在对工作区外没有任何限制。

**判据二：文件系统与网络必须一起做。**

> "**Both filesystem and network isolation are required for effective sandboxing.**"

**我们没有网络这一维。** `bash curl ...` 现在（如果放开）不受任何限制。
`SandboxMode` 的词汇里**根本没有网络**——DSH 也一样（"该 seam 不表达网络、进程……"）。

### 3.3 它明说的局限（我们要跟着承认）

> "**Network Sandboxing**: The network filtering operates by restricting domains. **It does not inspect traffic content.**"
> "**Platform Support**: Windows — Not supported."

**两条都适用于我们**：域名白名单不等于内容安全；Windows 上它直接放弃。

---

## 4. 对当前仓库的**实际**建议

**本机是 Windows，所以 §1 那张表里没有一行现在能用。**
这不是"再找找"，这是**平台事实**：Windows 上不存在"装一个 CLI 就有文件系统沙箱"的东西。

于是有三个选项，按代价排：

### 选项 A：**保持现状**（推荐，现在）

`NoBackend` + 默认 `read-only` → **默认不放行任何命令**。

| 好处 | 代价 |
|---|---|
| 判据诚实：没有边界就不跑 | Windows 上不能跑 `bash` |
| 测试完全确定（`test_sandbox.py` 100% 覆盖） | 需要在别的平台验证真实路径 |

**理由**：我们现在的用例是**操作文本**（`read`/`write`/`edit`/`move`），
它们全部走 `VirtualText`，**根本不需要 `bash`**。
`bash` 是"常见文件操作"之外的补充，不是主路径。

### 选项 B：**WSL + bwrap**（需要时）

在 WSL 里跑，用 `bwrap`。代价：工作区路径变成 `/mnt/c/...`，指纹/指认要对齐。

### 选项 C：**写 Windows 受限令牌 runner**（不推荐现在做）

几百行 Win32，且**已知是 partial**（硬链接逃逸）。**收益/代价最差**。

---

## 5. 可以直接抄进 `sandbox.py` 的三样

| 抄什么 | 从哪 | 怎么落地 |
|---|---|---|
| **`wrap_with_sandbox(command) -> str` 的形状** | `sandbox-runtime` | 我们的 `Backend.confine` **已经是**这个形状，不用改 |
| **读 deny-only / 写 allow-only** | `sandbox-runtime` | 加一层 `read_allowed(target)` 判定，**与 `check_touch` 并列** |
| **"强制执行完整度"是数据不是文档** | DSH `sandbox` | `Backend.full` **已经是**，不用改 |

---

## 6. 证据强度

| 项 | 等级 |
|---|---|
| bwrap manpage | **一手**（Debian trixie） |
| Landlock kernel doc | **一手**（kernel.org v7.0） |
| `sandbox-runtime` 架构与判据 | **一手**（PyPI 描述，镜像 Anthropic 官方 TS 实现） |
| DSH 沙箱栈 | **一手**（本机 ASAR） |
| gVisor / Firecracker / E2B | **二手**，只查了定位，未读实现 |
| firejail | **二手**，只查到 manpage 存在，未读 |
| **AppContainer 具体能力** | **未核对**；Chromium 文档只读了定位 |
| **Windows 上有没有第三方受限令牌 CLI** | **未查到**；判断为"没有"是基于搜索结果，不是穷举 |

---

## 7. 待补

| 项 | 状态 |
|---|---|
| WSL2 下 bwrap 的实测 | **未做** |
| `sandbox-runtime` 源码（`linux_sandbox.py`） | **未读** |
| Landlock 的 Python 绑定（有没有现成 wheel） | **未查** |
| 网络维度要不要进 `SandboxMode` | **未定**，属设计决策，不是选型 |
