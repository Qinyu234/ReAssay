# P1-5 bash 最小执行路径

检索日期：2026-11-03。来源：Python `subprocess` / `shlex` 官方文档、Microsoft Job Objects、git 官方 `alias` 文档，全部一手。

---

## 0. 结论

**执行面只暴露一个函数 `run(argv: list[str], …)`，全程不经过任何 shell；可执行文件在"登记程序"时就解析成绝对路径；子进程放进 Job Object 以便整树终止；无法给出逆操作的程序一律标记 `reversible: false`。**

三条决定性事实：

1. Python 文档明说：`subprocess` "will not implicitly choose to call a system shell. This means that all characters, including shell metacharacters, can safely be passed to child processes."
   只要传列表，引号、管道、`;` 全是普通字符。这是"最小路径"的地基。
2. Windows 上 `shell=False` 时，**`cwd` 与 `env` 的 `PATH` 都不参与可执行文件解析**
   （"when resolving or searching for the executable path with shell=False, cwd does not override the current working directory and env cannot override the PATH"），文档给的解法是 "Using a full path avoids all of these variations."
3. **Windows 会无视参数、用系统 shell 启动 `.bat` / `.cmd`**
   （"batch files (*.bat or *.cmd) may be launched by the operating system in a system shell regardless of the arguments passed to this library"）。
   目标环境正是 Windows，这条必须硬拦。

---

## 1. 接口形状

```python
@dataclass(frozen=True)
class Program:
    name: str           # 对外名字，如 "git"
    abspath: str        # 解析后的绝对路径，登记时固定
    sha256: str         # 登记时文件摘要，执行前校验
    subcommands: tuple  # 允许的子命令，如 ("status","diff","log")
    reversible: bool    # 是否可能给出逆操作

def run(program: Program, args: list[str], *,
        cwd: str, timeout_ms: int,
        env_allow: dict[str, str],
        stdout_cap: int = 256 * 1024) -> ExecResult
```

调用的持久化形状（进 forward 日志的 `command` 字段）：

```jsonc
{
  "program": "git",
  "abspath": "C:\\Program Files\\Git\\cmd\\git.exe",
  "args": ["status", "--porcelain=v1"],
  "cwd": "C:\\work\\ws",
  "timeout_ms": 30000,
  "env_keys": ["PATH", "SystemRoot", "TEMP", "LANG"],
  "stdin": "closed"
}
```

**`args` 一律是数组。** UI 里如果让人输入命令行，解析发生在 UI 层并明确称为"命令解析"，其产物是数组；内核只接受数组。

---

## 2. `run()` 的固定步骤

```python
def run(program, args, *, cwd, timeout_ms, env_allow, stdout_cap):
    exe = program.abspath
    if os.path.splitext(exe)[1].lower() in (".bat", ".cmd", ".ps1", ".vbs"):
        raise Rejected("shell-hosted script")
    if sha256_file(exe) != program.sha256:
        raise Rejected("binary changed since registration")
    if args and args[0] not in program.subcommands:
        raise Rejected(f"subcommand not allowed: {args[0]}")

    job = new_job(kill_on_close=True)          # Windows：Job Object
    p = subprocess.Popen(
        [exe, *args],                          # 列表；无 shell
        cwd=cwd,
        env=build_env(env_allow),              # 白名单，非继承
        stdin=subprocess.DEVNULL,              # 子进程读不到终端
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        creationflags=CREATE_SUSPENDED,        # 先挂起，分配进 job 后再跑
        close_fds=True,
    )
    assign_to_job(job, p)                      # 之后 resume
    try:
        out, err = p.communicate(timeout=timeout_ms / 1000)
    except subprocess.TimeoutExpired:
        terminate_job(job)                     # 整棵进程树
        out, err = p.communicate()
        timed_out = True
    ...
```

顺序上的三个要点：

- **`CREATE_SUSPENDED` → 分配进 Job → 恢复执行**。反过来的话，进程可能在进入 job 之前就 fork 出子进程，那些孙进程逃出终止范围。
- **`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`**：Microsoft 文档："closing the last job object handle terminates all associated processes and then destroys the job object itself"。
  这是 Windows 上唯一可靠的"整树终止"，因为 `Popen.terminate()` 只是 `TerminateProcess()`，只杀一个 pid。
- **`stdin=DEVNULL`**：避免子进程阻塞在交互提示（`git` 的凭据提示、`ssh` 的主机指纹确认）上，把超时变成挂起。

---

## 3. 白名单要按"子命令 + 参数模式"做，程序级不够

`git` 官方文档给出的是活生生的反例：别名以 `!` 开头会被"treated as a shell command"，
而且 `git -c alias.new='!任意命令' new` 就能在"只调用 git"的前提下执行任意命令；
别名还可以来自仓库内的 `.git/config`。

所以登记项要写成：

| 字段 | 例子 | 拦什么 |
|---|---|---|
| `abspath` + `sha256` | `git.exe` | 被同名程序替换、PATH 劫持 |
| `subcommands` | `status`, `diff`, `log`, `show` | `git -c ...`（`-c` 不在列表里直接拒） |
| 参数模式 | 拒 `-c`、`--exec-path`、`--upload-pack`、`--git-dir` | 通过全局选项改变行为 |
| 位置参数约束 | 路径必须落在 workspace 内且 realpath 校验 | `git -C ..`、符号链接逃逸 |
| 环境变量 | `GIT_CONFIG_NOSYSTEM=1`、`GIT_CONFIG_GLOBAL=/dev/null`（Windows 用空文件） | 读用户/系统级配置里的别名与 hook |

同理，`find -exec`、`tar --to-command`、`ssh ProxyCommand` 都属于"单个程序能拉起别的程序"这一族。
白名单机制必须能表达"这个程序会再执行东西"，并对这类程序给出更严格的参数约束或直接归入不可逆集合。

---

## 4. 环境与工作目录

- **env 用白名单重建，不用 `os.environ` 继承**。理由：继承意味着用户的任意环境变量（含各种 `*_TOKEN`）会流进子进程。
- Windows 上至少保留 `SystemRoot`（缺失会让大量程序初始化失败）、`TEMP`、`PATH`、`LANG`/`LC_ALL`。
- `PATH` 只用来让子进程找它自己的依赖，**不用于解析我们要执行的那个程序**（见 §0 第 2 条）。
- `cwd` 固定为工作区根或工作区内的子目录，并做 `realpath` 校验，防止符号链接/junction 指到工作区外。
- 明确不接受：`preexec_fn`（POSIX 专有，在 Windows 上无意义，且在线程化程序里有死锁风险）。

---

## 5. 输出与记录

| 项 | 做法 | 理由 |
|---|---|---|
| stdout/stderr | 分开捕获，各自设字节上限 | 混在一起会让"错误信息"无法识别 |
| 超限 | 截断并写 `truncated: true` + 原始长度 | 静默截断会让审计误判 |
| 编码 | 按字节保存，UI 层再按 UTF-8 解码（Windows 需处理 GBK/UTF-16） | 在存储层做解码会丢字节 |
| 记录 | argv 数组、解析后 abspath、pid、起止 tick、exit code、stdout/stderr 摘要 | 重放与审计需要 |
| 大输出 | 正文进 blob store（内容寻址），日志里只放摘要 | 与 P0-2/P0-3 一致 |

`communicate()` 同时读两个管道，避免"只读 stdout、stderr 写满缓冲区导致死锁"这个问题——这是 Python 文档推荐的做法，也是 `run(timeout=...)` 能生效的前提。

输出还要过一道机密带，见 P1-6；本节只保证"输出完整、有界、可寻址"，判定留给那一层。

---

## 5.5 bash 文法解析：三个现成方案都不能直接借

brief 的现状里写的是"一套前缀解析器 + 只跑注册表里的 argv"。是否值得换成正经的 bash AST，先看三个候选的实际约束：

| 方案 | 语言/形态 | 能直接用吗 |
|---|---|---|
| **bashlex** | Python 纯实现，bash 解析器的移植，"it does not execute anything / generates a complete AST" | 形态最合适，但**许可证是 GPLv3+**（PyPI 元数据），且最后一次发布是 0.18（2023-01-18） |
| **mvdan/sh `syntax`** | Go 包：`NewParser().Parse(r, "")` 返回 `*File` AST | 需要一个 Go 编译产物或 sidecar 进程，破坏"单机、零依赖、纯 Python" |
| **tree-sitter-bash** | C 语法 + 各语言绑定 | 需要 tree-sitter 运行时（C 扩展），同样引入二进制依赖 |

**结论：继续用自研前缀解析器 + 只接受 argv 数组。**

理由是三条外部约束同时成立：GPLv3 不能进闭源分发、Go/C 运行时违反零依赖、
而完整 bash 文法里绝大部分能力（`$()`、`${}`、`<( )`、here-doc、函数、循环）我们本来就要拒绝。
借一套完整 AST 的目的是"接受更多语法再筛选"，与"最小执行路径"的方向相反。

只有一种情况值得重新评估：产品明确要支持带管道的命令。那时参照 bashlex 的**语法定义**（独立重写实现，不复制其代码）
重写一个"只识别 `|` 与重定向"的子集解析器，是成本最低的路径；许可证问题只需不复制其实现即可。

allowlist 的判定位置：**解析之后、`Popen` 之前**。解析后才知道真实 argv（前缀解析器只做拆分，不做展开）；
`Popen` 之后再判就晚了，进程已经起来了。执行时再做一次 abspath + sha256 校验，防的是"判定与执行之间文件被替换"。

---

## 5.6 与 AppContainer 的接入点

AppContainer 的模型是"双主体"：访问权限取**用户 SID 与 AppContainer SID 授予的交集**
（文档原文：effective access "is the intersection of that granted by the user/group SIDs and AppContainer SIDs"），
并且 AppContainer 进程运行在 Low IL。这意味着"能不能读某个文件"由文件 DACL 是否给 Package SID/Capability SID 授权决定，
是内核在 `open()` 时判的，与我们自己的路径检查相互独立。

接入点只有一个：**创建进程时**。流程是

1. `CreateAppContainerProfile(moniker, …)` 得到 Package SID（首次）；
2. 给工作区子树的 ACL 加上该 SID 的读/写权限——**只加工作区，不给用户目录**；
3. `InitializeProcThreadAttributeList` + `UpdateProcThreadAttribute(PROC_THREAD_ATTRIBUTE_SECURITY_CAPABILITIES, …)`；
4. 用 `STARTUPINFOEX` 调 `CreateProcessW`。

第 4 步是代价所在：`subprocess.Popen` 没有参数可以传 attribute list，必须用 `ctypes` 直接调 `CreateProcessW`。
这属于"零第三方依赖"下的可接受成本（`ctypes` 是标准库），但要把这条路径单独封装、单独测试，不要让它渗进 `run()` 的主干。

`ctypes` 调 Win32 的量级参考：`CreateProcessW` 需要 `STARTUPINFOW`、`PROCESS_INFORMATION`、
`SECURITY_CAPABILITIES` 三个结构体，都是定长结构，手写 `ctypes.Structure` 即可，无需额外包。

---

## 5.7 例：`pytest sub/` 的读权限归属

一条命令会读一堆文件，这些读权限算谁的？分两步回答。

**第一步：谁发起了动作。** 是调用者（某个 subject），能力是 `exec`，程序是登记过的 `pytest`（或 `python -m pytest`）。
这一层与 P1-8 的 grant 直接对应。

**第二步：`sub/` 下的文件读取算谁的。** 算**这条 exec grant 声明的读范围**，与调用者在文件层面的 grant 无关。
原因是子进程的文件读取不经过我们的能力层——它直接调 `open()`/`CreateFile`，我们看不到单次读取。
因此：

- exec grant 必须带 `read_scope`（路径前缀列表）与 `write_scope`（通常只有临时目录）；
- 范围由**沙箱**兑现（AppContainer ACL / Low IL），`pytest` 的具体行为不参与判定；
- 没声明 `read_scope` 时默认只能读工作区公开区，敏感路径（`.env`、凭据文件所在的隐藏目录）在 ACL 上根本不给该 SID；
- 命令实际尝试越界时，表现是 `PermissionError`，正常失败并被记录，不会读到数据。

这条规则的直接推论：**"给 pytest 授权"等于"给 `sub/` 授权"，两者是同一个动作**，
UI 上必须把 `read_scope` 显示出来，否则用户以为只是"允许跑测试"。

---

## 6. 逆操作：如实标注"没有"

对 `git status` 这类只读命令，逆操作是"无"；
对 `git commit` 是 `git reset --soft HEAD~1`（有损，且仅当没有后续操作）；
对任意外置程序（`node build.js`、`make`、`ffmpeg`），**不存在通用的逆指令**。

因此设计上要分两档：

- `reversible: true` —— 系统能给出具体逆指令，写进 `inverse_digest`。
- `reversible: false` —— 系统明确记录"不可逆"，不伪造逆指令；按 P0-1 的授权模型，这类动作需要更强的 grant。

**不能为了统一而编造一个"反向执行"的假逆指令**——那会让审计、撤销、以及"每个动作有逆指令"这条原则同时失效。

---

## 7. 不要抄什么

- **`os.system()` / `os.popen()`**：都经过系统 shell，且无法传 argv 数组。
- **`shell=True` + `shlex.quote()`**：`shlex` 文档明说 `quote()` "is not guaranteed to be correct on non-POSIX compliant shells or shells from other operating systems such as Windows"，在目标平台上直接用会引入注入面。
- **用 `shlex.split()` 复现 Windows 命令行**：它默认 POSIX 模式，与 `cmd.exe` / `CreateProcess` 的规则不同；在 Windows 上解析命令行应交给明确标注"平台相关"的解析器，或者干脆只接受数组。
- **依赖 `cwd` / `env["PATH"]` 找可执行文件**：Windows 上不生效（§0 第 2 条），最省事也最安全的做法就是绝对路径。
- **`Popen.terminate()` 当"停止任务"**：Windows 上是 `TerminateProcess()`，只杀一个进程。
- **继承父进程的 stdin / stdout / 环境 / 进程组**：这四项都是默认行为，都要显式改掉。
- **把 `.bat` / `.cmd` 当普通可执行文件**：Windows 会用系统 shell 启动它（§0 第 3 条）。

---

## 8. 没有共识 / 需自定的部分

- **白名单粒度没有标准**：从"允许 `bash`（等于全开）"到"只允许固定 argv 的固定程序"之间是连续谱。
  本文建议"程序 + 子命令 + 参数模式"三档，理由是 §3 的 git 反例说明程序级白名单可被绕过，而全 argv 白名单会让工具变成只能做几件固定事。
- **"不可逆动作"的授权门槛**也没有标准。本文只给出结构（`reversible` 字段 + 更强 grant），具体阈值需要在 P1-8 里定。
- **是否提供"受控 shell"**（一个只支持管道与重定向的自研解释器）：没有权威做法可抄。
  若日后确实需要管道，建议实现一个**只做 argv 拼接、不做变量展开、不做命令替换**的极小解释器，并把每段管道都登记成独立程序。

---

## 9. 一手来源

| 来源 | 关键内容 | 链接 |
|---|---|---|
| Python 文档 · `subprocess` | 不隐式调用 shell，"all characters, including shell metacharacters, can safely be passed to child processes"；`.bat`/`.cmd` 会被系统 shell 启动（gh-114539）；Windows 上 `cwd`/`env` 不参与可执行解析，建议用全路径；`terminate()` 在 Windows 上调 `TerminateProcess()`；`CREATE_NEW_PROCESS_GROUP` 与信号限制 | https://docs.python.org/3/library/subprocess.html |
| Python 文档 · `shlex` | `quote()` "not guaranteed to be correct on non-POSIX compliant shells or shells from other operating systems such as Windows"；默认 POSIX 模式 | https://docs.python.org/3/library/shlex.html |
| Microsoft Learn · Job Objects | job 是进程组的管理单元；子进程默认加入父进程的 job；`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` 关闭最后一个句柄即终止全部关联进程 | https://learn.microsoft.com/en-us/windows/win32/procthread/job-objects |
| git 文档 · `alias` | 以 `!` 开头的别名"will be treated as a shell command"；别名可由 `-c` 一次性传入；别名可来自仓库配置 | https://git-scm.com/docs/git-config#Documentation/git-config.txt-alias |
| bashlex · PyPI 元数据 | "Python port of the parser used internally by GNU bash"；许可证 GNU GPLv3+；最新发布 0.18（2023-01-18） | https://pypi.org/project/bashlex/ |
| mvdan/sh · `syntax` 包 | `NewParser().Parse(r, "")` 返回 `*File`；Printer 输出；Go 包 | https://pkg.go.dev/mvdan.cc/sh/v3/syntax |
| tree-sitter-bash | 官方 README 指向 bash man page 的 SHELL GRAMMAR；作为 tree-sitter 语法需要 C 运行时 | https://github.com/tree-sitter/tree-sitter-bash |
| Microsoft Learn · AppContainer isolation | 文件/注册表/网络/进程/窗口隔离；只读访问"less restricted"，读写需显式授权 | https://learn.microsoft.com/en-us/windows/win32/secauthz/appcontainer-isolation |
| Microsoft Learn · Implementing an AppContainer | 双主体模型，有效权限 = 用户 SID 与 AppContainer SID 授权的交集；AppContainer 运行于 Low IL；启动需 Package SID、`PROC_THREAD_ATTRIBUTE_SECURITY_CAPABILITIES`；LPAC 更严格 | https://learn.microsoft.com/en-us/windows/win32/secauthz/implementing-an-appcontainer |

---

## 10. 判据自检

brief 要求：执行面如果只允许一种最小方式，具体是什么形状。

- 形状：§1 的 `run(program, argv, cwd, timeout, env_allow)`，日志字段见 §1 的 JSON。
- 不经过 shell：§0 第 1 条 + §7 明确排除 `shell=True`、`os.system`、`shlex.quote`。
- Windows 专有坑：§0 第 2/3 条（路径解析、`.bat`/`.cmd`）+ §2 的 Job Object 顺序。
- 白名单：§3，程序级不够，需子命令 + 参数模式，给出 git 的具体反例。
- 逆操作：§6，分可逆/不可逆两档，不伪造逆指令。
- bash 文法库：§5.5，bashlex/mvdan/tree-sitter 三个方案的硬约束（GPLv3、Go、C 运行时）与"继续自研前缀解析器"的结论。
- allowlist 判定位置：§5.5 末尾，解析后、`Popen` 前，执行时再校验 hash。
- AppContainer 接入点：§5.6，创建进程处，`ctypes` 直调 `CreateProcessW` + attribute list。
- `pytest sub/` 读权限归属：§5.7，归 exec grant 的 `read_scope`，由沙箱 ACL 兑现。
